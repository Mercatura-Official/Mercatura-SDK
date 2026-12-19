# SPDX-License-Identifier: MIT
"""Bounded merchant eligibility and immutable reversals; no spending authority."""
from dataclasses import dataclass,replace
import json
import time
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import ValidationError,FinancialSafetyError,ResourceError
from mercatura.exchange.models import canonical
from mercatura.exchange.settlement import ConfirmationPolicy
from mercatura.rpc.models import hash_identifier
from .invoices import InvoiceState,MAX_UTC
from .payments import MerchantPaymentMonitor,_total
from .storage import _hash


@dataclass(frozen=True)
class MerchantSettlement:
    known_eligible_units: int
    current_eligible_units: int|None
    required_confirmations: int
    current: bool
    recorded_tip: str|None

    def to_dict(self):
        return dict(known_eligible_base_units=str(self.known_eligible_units),
            current_eligible_base_units=None if self.current_eligible_units is None else str(self.current_eligible_units),
            required_confirmations=self.required_confirmations,current=self.current,recorded_tip=self.recorded_tip,
            finality_guaranteed=False,spending_authorized=False)


class MerchantSettlementEngine:
    def __init__(self,monitor: MerchantPaymentMonitor):
        if type(monitor) is not MerchantPaymentMonitor:raise ValidationError(4005)
        self.monitor=monitor;self.store=monitor.store;self.instance=monitor.instance;self.merchant=monitor.merchant
        self.source=monitor.source;self.name='settlement-'+_hash([self.source.key,self.source.wallet_id])

    def _checkpoint(self,db):
        row=db.execute('SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,self.name)).fetchone()
        if row is None:return -1,dict(format_version=1,source_key=self.source.key,seed_after=0,seed_complete=False,complete=False,stamp=None,reason='INITIALIZING')
        if type(row[1]) is not str or len(row[1])>16384:raise ResourceError(9011)
        try:value=json.loads(row[1])
        except (ValueError,TypeError):raise FinancialSafetyError(8011) from None
        if (type(value) is not dict or value.get('format_version')!=1 or value.get('source_key')!=self.source.key
                or type(value.get('seed_after')) is not int or not 0<=value['seed_after']<=MAX_UTC
                or type(value.get('seed_complete')) is not bool or type(value.get('complete')) is not bool
                or 'stamp' not in value):raise FinancialSafetyError(8011)
        stamp=value['stamp']
        if stamp is not None:
            if type(stamp) is not dict or set(stamp)!=set(('height','tip','revision','high_water')):raise FinancialSafetyError(8011)
            for key in ('height','revision','high_water'):
                if type(stamp[key]) is not int or not 0<=stamp[key]<=MAX_UTC:raise FinancialSafetyError(8011)
            hash_identifier(stamp['tip'])
        return row[0],value

    def _save(self,db,revision,value):
        current=db.execute('SELECT revision FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,self.name)).fetchone()
        if (current!=(revision,) and not (current is None and revision==-1)) or revision>=MAX_UTC:raise ResourceError(9011)
        db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,?,?) ON CONFLICT(instance,merchant,name) DO UPDATE SET revision=excluded.revision,value=excluded.value',
            (self.instance,self.merchant,self.name,revision+1,canonical(value)))

    def _hold(self,reason):
        with self.store._atomic() as db:
            revision,value=self._checkpoint(db);value.update(complete=False,reason=reason)
            self._save(db,revision,value)

    def _due(self,db,height,limit):
        queued=db.execute('SELECT receipt FROM m_settlement_work WHERE source=? ORDER BY receipt LIMIT ?',(self.source.key,limit)).fetchall()
        pending=db.execute('SELECT receipt FROM m_settlements WHERE source=? AND eligible=0 AND required_height<=? ORDER BY required_height,receipt LIMIT ?',(self.source.key,height,limit)).fetchall()
        # A depth decrease can revoke eligibility without disconnecting the
        # receipt's own block or producing a new output observation.
        lost=db.execute('SELECT receipt FROM m_settlements WHERE source=? AND eligible=1 AND required_height>? ORDER BY required_height,receipt LIMIT ?',(self.source.key,height,limit)).fetchall()
        return tuple(dict.fromkeys(r[0] for rows in (queued,lost,pending) for r in rows))[:limit]

    def _ready(self,db,snapshot):
        _,payment=self.monitor._checkpoint(db)
        latest=db.execute('SELECT coalesce(max(sequence),0) FROM m_outbox WHERE instance=? AND merchant=?',(self.instance,self.merchant)).fetchone()[0]
        return bool(snapshot.ready and payment['complete'] and payment['stamp']==snapshot.stamp() and payment['outbox_cursor']>=latest)

    def _apply(self,db,row,record,snapshot):
        receipt,invoice,units,script,original,txid,vout=row
        invoice_record=self.monitor._invoice(db,invoice)
        if (invoice_record is None or invoice_record.wallet_id!=self.source.wallet_id or record is None
                or record.status=='UNKNOWN' or record.tip!=snapshot.tip or record.outpoint!=OutPoint(txid,vout)
                or record.amount.units!=units or record.script.hex()!=script
                or record.coinbase is not json.loads(original).get('coinbase')):raise FinancialSafetyError(8011)
        result=ConfirmationPolicy(invoice_record.required_confirmations).evaluate(Amount(units),record.observation(),coinbase=record.coinbase,accounting_ready=True)
        if result['state'] in ('UNKNOWN','SUSPENDED'):raise FinancialSafetyError(8011)
        required=None if record.status!='CONFIRMED' else record.height+result['required_confirmations']-1
        eligible=int(result['eligible'])
        prior=db.execute('SELECT source,eligible,state,revision,evidence FROM m_settlements WHERE receipt=?',(receipt,)).fetchone()
        if prior is not None and prior[0]!=self.source.key:raise FinancialSafetyError(8011)
        previous=0 if prior is None else prior[1];revision=0 if prior is None else prior[3]
        evidence=canonical(dict(verified_tip=snapshot.tip,receipt=receipt,observation=record.observation(),policy=result))
        if prior is None or prior[4]!=evidence:
            if revision>=MAX_UTC:raise ResourceError(9011)
            revision+=1
        db.execute('INSERT INTO m_settlements VALUES (?,?,?,?,?,?,?) ON CONFLICT(receipt) DO UPDATE SET required_height=excluded.required_height,eligible=excluded.eligible,state=excluded.state,revision=excluded.revision,evidence=excluded.evidence',
            (receipt,self.source.key,required,eligible,result['state'],revision,evidence))
        db.execute('DELETE FROM m_settlement_work WHERE receipt=? AND source=?',(receipt,self.source.key))
        if previous==eligible:return
        total=db.execute('SELECT units FROM m_settlement_totals WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,invoice)).fetchone()
        delta=(eligible-previous)*units;updated=(0 if total is None else _total(total[0]))+delta
        if updated<0:raise FinancialSafetyError(8011)
        db.execute('INSERT INTO m_settlement_totals VALUES (?,?,?,?) ON CONFLICT(instance,merchant,invoice) DO UPDATE SET units=excluded.units',(self.instance,self.merchant,invoice,str(updated)))
        kind='MERCHANT_SETTLEMENT_ELIGIBLE' if eligible else 'MERCHANT_SETTLEMENT_REVERSED'
        effect=_hash([self.instance,self.merchant,receipt,revision,kind])
        details=canonical(dict(receipt=receipt,txid=txid,vout=vout,delta_base_units=str(delta),verified_tip=snapshot.tip,required_confirmations=result['required_confirmations']))
        db.execute('INSERT INTO m_effects(instance,merchant,invoice,id,kind,details) VALUES (?,?,?,?,?,?)',(self.instance,self.merchant,invoice,effect,kind,details))
        state=invoice_record.state
        if state not in (InvoiceState.EXPIRED,InvoiceState.CANCELLED):
            if updated>=invoice_record.amount.units:state=InvoiceState.PAID
            elif not eligible:state=InvoiceState.REORGANIZED
            else:state=InvoiceState.PARTIALLY_PAID
        if invoice_record.revision>=MAX_UTC:raise ResourceError(9011)
        invoice_revision=invoice_record.revision+1
        self.monitor.lifecycle._event(db,'SETTLEMENT' if eligible else 'CONFIRMATION_LOSS',invoice,invoice_revision,
            dict(receipt=receipt,txid=txid,vout=vout,delta_base_units=str(delta),settled_base_units=str(updated),verified_tip=snapshot.tip),int(time.time()))
        db.execute('UPDATE m_invoices SET state=?,revision=? WHERE instance=? AND merchant=? AND id=?',(state.value,invoice_revision,self.instance,self.merchant,invoice))

    def step(self,*,maximum_rows=128):
        if type(maximum_rows) is not int or not 1<=maximum_rows<=min(1000,self.store.policy.maximum_page_size):raise ValidationError(4005)
        try:
            incoming=self.monitor.step(maximum_rows=maximum_rows);snapshot=self.source.snapshot()
            if not incoming['complete'] or not snapshot.ready:
                self._hold('SOURCE_OR_RECEIPT_RECONCILIATION_INCOMPLETE');return dict(complete=False,processed=0)
            with self.store._read() as db:
                if not self._ready(db,snapshot):raise FinancialSafetyError(8016)
                revision,value=self._checkpoint(db)
                seed=[] if value['seed_complete'] else db.execute('SELECT receipt FROM m_receipt_projections WHERE source=? AND receipt>? ORDER BY receipt LIMIT ?',(self.source.key,value['seed_after'],maximum_rows)).fetchall()
                due=self._due(db,snapshot.height,maximum_rows)
                rows=[]
                for receipt in due:
                    row=db.execute('SELECT sequence,invoice,units,script,original,txid,vout FROM m_receipts WHERE sequence=? AND instance=? AND merchant=?',(receipt,self.instance,self.merchant)).fetchone()
                    if row is None:raise FinancialSafetyError(8011)
                    rows.append(row)
            observations=[self.source.outpoint(OutPoint(row[5],row[6]),snapshot) for row in rows]
            fresh=self.source.snapshot()
            if not fresh.ready or fresh.stamp()!=snapshot.stamp():raise FinancialSafetyError(8016)
            with self.store._atomic() as db:
                actual,_=self._checkpoint(db)
                if actual!=revision or not self._ready(db,snapshot):raise ResourceError(9011)
                for (receipt,) in seed:
                    if db.execute('SELECT 1 FROM m_settlements WHERE receipt=?',(receipt,)).fetchone() is None:
                        db.execute('INSERT OR IGNORE INTO m_settlement_work VALUES (?,?)',(receipt,self.source.key))
                    value['seed_after']=receipt
                if len(seed)<maximum_rows:value['seed_complete']=True
                for row,record in zip(rows,observations):self._apply(db,row,record,snapshot)
                complete=bool(value['seed_complete'] and not self._due(db,snapshot.height,1) and self._ready(db,snapshot))
                value.update(complete=complete,stamp=snapshot.stamp(),reason='READY' if complete else 'BOUNDED_SETTLEMENT_WORK')
                self._save(db,revision,value)
            return dict(complete=complete,processed=len(seed)+len(rows))
        except Exception:
            self._hold('RECONCILIATION_REQUIRED');raise

    def settlement(self,invoice: str) -> MerchantSettlement:
        snapshot=self.source.snapshot()
        with self.store._read() as db:
            record=self.monitor._invoice(db,invoice)
            if record is None or record.wallet_id!=self.source.wallet_id:raise FinancialSafetyError(8011)
            row=db.execute('SELECT units FROM m_settlement_totals WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,invoice)).fetchone()
            known=0 if row is None else _total(row[0]);_,value=self._checkpoint(db)
            current=bool(self._ready(db,snapshot) and value['complete'] and value['stamp']==snapshot.stamp() and not self._due(db,snapshot.height,1))
            return MerchantSettlement(known,known if current else None,record.required_confirmations,current,
                None if value['stamp'] is None else value['stamp']['tip'])

    def totals(self,invoice: str):
        settlement=self.settlement(invoice);payments=self.monitor.totals(invoice)
        return replace(payments,settled=settlement.current_eligible_units if payments.source_current else None)
