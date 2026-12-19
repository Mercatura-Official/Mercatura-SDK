# SPDX-License-Identifier: MIT
"""Bounded receipt attribution and exact journal projections; no spending authority."""
from dataclasses import dataclass
import json
import re
import time
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import ValidationError,FinancialSafetyError,ResourceError,CompatibilityError
from mercatura.exchange.models import canonical,identifier
from mercatura.rpc.models import freeze,hash_identifier
from .invoices import InvoiceReader,InvoiceLifecycle,InvoiceState,MAX_UTC
from .payment_sources import NativeReceiptSource,CoreReceiptSource,ReceiptObservation
from .storage import MerchantStore,_hash


def _total(value):
    if type(value) is not str or re.fullmatch(r'0|[1-9][0-9]{0,127}',value) is None:raise FinancialSafetyError(8011)
    return int(value)


@dataclass(frozen=True)
class PaymentTotals:
    requested: Amount
    known_observed: int
    sdk_accounted: int
    known_confirmed: int
    current_confirmed: int|None
    settled: int|None
    refunded: int|None
    unknown_receipts: int
    source_current: bool
    recorded_tip: str|None

    def to_dict(self):
        return dict(requested_base_units=self.requested.to_json(),known_observed_base_units=str(self.known_observed),
                    sdk_accounted_base_units=str(self.sdk_accounted),known_confirmed_base_units=str(self.known_confirmed),
                    current_confirmed_base_units=None if self.current_confirmed is None else str(self.current_confirmed),
                    settled_base_units=None if self.settled is None else str(self.settled),
                    refunded_base_units=None if self.refunded is None else str(self.refunded),
                    unknown_receipts=self.unknown_receipts,source_current=self.source_current,recorded_tip=self.recorded_tip)


class PaymentReader(InvoiceReader):
    def payments(self,invoice: str,*,after: int=0,limit: int=128) -> tuple:
        if type(after) is not int or not 0<=after<=MAX_UTC or type(limit) is not int or not 1<=limit<=self.store.policy.maximum_page_size:raise ValidationError(4005)
        with self.store._read() as db:
            if self._invoice(db,invoice) is None:raise ValidationError(4005)
            rows=db.execute('SELECT sequence,genesis,txid,vout,units,script,original,observation FROM m_receipts WHERE instance=? AND merchant=? AND invoice=? AND sequence>? ORDER BY sequence LIMIT ?',(self.instance,self.merchant,invoice,after,limit)).fetchall()
            return tuple(freeze(dict(sequence=r[0],genesis=r[1],txid=r[2],vout=r[3],amount_base_units=str(r[4]),script=r[5],original=json.loads(r[6]),observation=json.loads(r[7]))) for r in rows)

    def _totals(self,db,invoice,*,current=False,tip=None):
        record=self._invoice(db,invoice)
        if record is None:raise ValidationError(4005)
        row=db.execute('SELECT observed,confirmed,accounted,unknown FROM m_totals WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,invoice)).fetchone()
        observed=confirmed=accounted=unknown=0
        if row is not None:
            observed,confirmed,accounted=map(_total,row[:3]);unknown=row[3]
            if type(unknown) is not int or unknown<0:raise FinancialSafetyError(8011)
        ready=bool(current and unknown==0)
        # Settlement/refund controllers qualify their own authoritative projections
        # in later phases. An unavailable value is never represented as zero.
        return PaymentTotals(record.amount,observed,accounted,confirmed,confirmed if ready else None,None,None,unknown,ready,tip)

    def totals(self,invoice: str) -> PaymentTotals:
        with self.store._read() as db:return self._totals(db,invoice)


class MerchantPaymentMonitor(PaymentReader):
    def __init__(self,store: MerchantStore,merchant: str,source: NativeReceiptSource|CoreReceiptSource):
        if type(source) not in (NativeReceiptSource,CoreReceiptSource):raise ValidationError(4005)
        super().__init__(store,merchant)
        binding=store.wallet(merchant,source.wallet_id)
        if (binding['source_identity']!=source.source_identity or 'monitor' not in binding['capabilities']
                or source.network!=store.identity.network):raise CompatibilityError(5001)
        self.source=source;self.wallet_id=source.wallet_id
        self.name='receipts-'+_hash([source.key,self.wallet_id])
        self.lifecycle=InvoiceLifecycle(store,merchant)

    def _checkpoint(self,db):
        row=db.execute('SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,self.name)).fetchone()
        if row is None:
            return -1,dict(format_version=1,source_key=self.source.key,event_cursor=0,event_proof=None,outbox_cursor=0,replay=None,
                           complete=False,stamp=None,reason='INITIALIZING')
        if type(row[1]) is not str or len(row[1])>262144:raise ResourceError(9011)
        try:value=json.loads(row[1])
        except (ValueError,TypeError):raise FinancialSafetyError(8011) from None
        if type(value) is not dict:raise FinancialSafetyError(8011)
        if value.get('format_version')!=1 or value.get('source_key')!=self.source.key:raise FinancialSafetyError(8011)
        for key in ('event_cursor','outbox_cursor'):
            if type(value.get(key)) is not int or not 0<=value[key]<=MAX_UTC:raise FinancialSafetyError(8011)
        if type(value.get('complete')) is not bool or 'stamp' not in value or 'replay' not in value:raise FinancialSafetyError(8011)
        proof=value.get('event_proof')
        if (value['event_cursor']==0 and proof is not None) or (value['event_cursor']>0 and (type(proof) is not str or len(proof)>256)):raise FinancialSafetyError(8011)
        stamp=value['stamp']
        if stamp is not None:
            if type(stamp) is not dict or set(stamp)!=set(('height','tip','revision','high_water')):raise FinancialSafetyError(8011)
            for key in ('height','revision','high_water'):
                if type(stamp[key]) is not int or not 0<=stamp[key]<=MAX_UTC:raise FinancialSafetyError(8011)
            hash_identifier(stamp['tip'])
        replay=value['replay']
        if replay is not None:
            if type(replay) is not dict or set(replay)!=set(('invoice','phase','after','receipt_after')) or replay['phase'] not in ('SOURCE_OUTPUTS','EXISTING_RECEIPTS'):raise FinancialSafetyError(8011)
            identifier(replay['invoice'])
            if type(replay['receipt_after']) is not int or not 0<=replay['receipt_after']<=MAX_UTC:raise FinancialSafetyError(8011)
            after=replay['after']
            if after is not None:
                if type(self.source) is NativeReceiptSource:
                    if type(after) is not int or not 0<after<=MAX_UTC:raise FinancialSafetyError(8011)
                else:
                    if type(after) is not list or len(after)!=2 or type(after[1]) is not int or not 0<=after[1]<=2**32-1:raise FinancialSafetyError(8011)
                    hash_identifier(after[0])
        return row[0],value

    def _save(self,db,revision,value):
        current=db.execute('SELECT revision FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,self.name)).fetchone()
        if current!=(revision,) and not (current is None and revision==-1):raise ResourceError(9011)
        if revision==MAX_UTC:raise ResourceError(9011)
        db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,?,?) ON CONFLICT(instance,merchant,name) DO UPDATE SET revision=excluded.revision,value=excluded.value',
                   (self.instance,self.merchant,self.name,revision+1,canonical(value)))

    def _hold(self,reason):
        with self.store._atomic() as db:
            revision,value=self._checkpoint(db);value.update(complete=False,reason=reason)
            self._save(db,revision,value)

    def _amounts(self,db,invoice,observed_delta,confirmed_delta,accounted_delta,unknown_delta):
        row=db.execute('SELECT observed,confirmed,accounted,unknown FROM m_totals WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,invoice)).fetchone()
        values=[0,0,0,0] if row is None else [*map(_total,row[:3]),row[3]]
        updated=[a+b for a,b in zip(values,[observed_delta,confirmed_delta,accounted_delta,unknown_delta])]
        if any(type(v) is not int or v<0 for v in updated):raise FinancialSafetyError(8011)
        db.execute('INSERT INTO m_totals VALUES (?,?,?,?,?,?,?) ON CONFLICT(instance,merchant,invoice) DO UPDATE SET observed=excluded.observed,confirmed=excluded.confirmed,accounted=excluded.accounted,unknown=excluded.unknown',
                   (self.instance,self.merchant,invoice,*[str(v) for v in updated[:3]],updated[3]))
        return updated

    def _apply(self,db,record: ReceiptObservation|None,*,existing=None):
        if record is None:
            if existing is None:return
            receipt,invoice,units=existing
            prior=db.execute('SELECT proven,confirmed,unknown,source FROM m_receipt_projections WHERE receipt=?',(receipt,)).fetchone()
            if prior is not None and prior[3]!=self.source.key:raise FinancialSafetyError(8011)
            proven=0 if prior is None else prior[0];old_confirmed=0 if prior is None else _total(prior[1]);old_unknown=0 if prior is None else prior[2]
            self._amounts(db,invoice,0,-old_confirmed,0,1-old_unknown)
            db.execute('INSERT INTO m_receipt_projections VALUES (?,?,?,?,?,?) ON CONFLICT(receipt) DO UPDATE SET confirmed=excluded.confirmed,unknown=excluded.unknown,tip=excluded.tip',(receipt,self.source.key,proven,'0',1,None))
            db.execute('INSERT OR IGNORE INTO m_settlement_work VALUES (?,?)',(receipt,self.source.key))
            return
        identity=db.execute('SELECT units,script,original FROM m_receipts WHERE genesis=? AND txid=? AND vout=?',(self.merchants.identity.network.genesis_hash,record.outpoint.txid,record.outpoint.index)).fetchone()
        if identity is not None and (identity[0]!=record.amount.units or identity[1]!=record.script.hex() or json.loads(identity[2]).get('coinbase') is not record.coinbase):raise FinancialSafetyError(8011)
        if record.amount.units==0:return  # Underlying wallet retains zero-value outputs.
        owner=db.execute('SELECT a.merchant,a.invoice,i.wallet FROM m_addresses a JOIN m_allocations i ON a.instance=i.instance AND a.merchant=i.merchant AND a.invoice=i.invoice WHERE a.instance=? AND a.genesis=? AND a.script=?',(self.instance,self.merchants.identity.network.genesis_hash,record.script.hex())).fetchone()
        if owner is None:
            if record.issuance_operation and record.issuance_operation.startswith('merchant-issue-'):
                pending=db.execute('SELECT 1 FROM m_allocations WHERE operation=?',(record.issuance_operation,)).fetchone()
                if pending is None:raise FinancialSafetyError(8011)
            return
        if owner[0]!=self.merchant or owner[2]!=self.wallet_id:return
        invoice=owner[1];invoice_record=self._invoice(db,invoice)
        if invoice_record is None:return  # INVOICE_CREATED replay closes the association race.
        point=record.outpoint;genesis=self.merchants.identity.network.genesis_hash
        prior=db.execute('SELECT sequence,instance,merchant,invoice,units,script,original,observation FROM m_receipts WHERE genesis=? AND txid=? AND vout=?',(genesis,point.txid,point.index)).fetchone()
        now=int(time.time());observation=canonical(record.observation())
        if prior is not None:
            if prior[1:6]!=(self.instance,self.merchant,invoice,record.amount.units,record.script.hex()):raise FinancialSafetyError(8011)
            original=json.loads(prior[6])
            if original.get('coinbase') is not record.coinbase:raise FinancialSafetyError(8011)
            receipt=prior[0]
            if prior[7]!=observation:db.execute('UPDATE m_receipts SET observation=? WHERE sequence=?',(observation,receipt))
        else:
            original=canonical(dict(coinbase=record.coinbase,first_merchant_observed_at=now,discovery_source=self.source.key,
                                    observed_after_expiry=now>=invoice_record.expires_at,broadcast_time_known=False))
            cursor=db.execute('INSERT INTO m_receipts(instance,merchant,invoice,genesis,txid,vout,units,script,original,observation) VALUES (?,?,?,?,?,?,?,?,?,?)',
                              (self.instance,self.merchant,invoice,genesis,point.txid,point.index,record.amount.units,record.script.hex(),original,observation))
            receipt=cursor.lastrowid
        projected=db.execute('SELECT proven,confirmed,unknown,source FROM m_receipt_projections WHERE receipt=?',(receipt,)).fetchone()
        if projected is not None and projected[3]!=self.source.key:raise FinancialSafetyError(8011)
        proven=0 if projected is None else projected[0];old_confirmed=0 if projected is None else _total(projected[1]);old_unknown=0 if projected is None else projected[2]
        confirmed=record.amount.units if record.status=='CONFIRMED' and record.active_chain is True else 0
        unknown=int(record.status=='UNKNOWN')
        first=not proven
        updated=self._amounts(db,invoice,record.amount.units if first else 0,confirmed-old_confirmed,record.amount.units if first else 0,unknown-old_unknown)
        db.execute('INSERT INTO m_receipt_projections VALUES (?,?,?,?,?,?) ON CONFLICT(receipt) DO UPDATE SET proven=excluded.proven,confirmed=excluded.confirmed,unknown=excluded.unknown,tip=excluded.tip',
                   (receipt,self.source.key,1,str(confirmed),unknown,record.tip))
        db.execute('INSERT OR IGNORE INTO m_settlement_work VALUES (?,?)',(receipt,self.source.key))
        if first:
            effect=_hash([self.instance,self.merchant,genesis,point.txid,point.index,'SDK_RECEIPT_RECORDED'])
            db.execute('INSERT INTO m_effects(instance,merchant,invoice,id,kind,details) VALUES (?,?,?,?,?,?)',(self.instance,self.merchant,invoice,effect,'SDK_RECEIPT_RECORDED',canonical(dict(txid=point.txid,vout=point.index,amount_base_units=record.amount.to_json()))))
            if invoice_record.revision==MAX_UTC:raise ResourceError(9011)
            revision=invoice_record.revision+1
            self.lifecycle._event(db,'PAYMENT_DETECTED',invoice,revision,dict(txid=point.txid,vout=point.index,amount_base_units=record.amount.to_json()),now)
            state=invoice_record.state
            if state in (InvoiceState.CREATED,InvoiceState.AWAITING_PAYMENT,InvoiceState.PAYMENT_DETECTED,InvoiceState.PARTIALLY_PAID,InvoiceState.CONFIRMING):
                state=InvoiceState.PARTIALLY_PAID if updated[0]<invoice_record.amount.units else InvoiceState.CONFIRMING
            db.execute('UPDATE m_invoices SET state=?,revision=? WHERE instance=? AND merchant=? AND id=?',(state.value,revision,self.instance,self.merchant,invoice))
        from .handling import update_activity
        update_activity(self,db,receipt,invoice,record,json.loads(original) if type(original) is str else original)

    def step(self,*,maximum_rows: int=128):
        if type(maximum_rows) is not int or not 1<=maximum_rows<=min(1000,self.store.policy.maximum_page_size):raise ValidationError(4005)
        try:
            self.source.advance();snapshot=self.source.snapshot()
            if not snapshot.ready:
                self._hold('SOURCE_HISTORY_OR_RECOVERY_INCOMPLETE');return dict(complete=False,processed=0)
            with self.store._read() as db:
                revision,value=self._checkpoint(db)
                replay=value['replay']
                old_rows=[] if replay is None or replay['phase']!='EXISTING_RECEIPTS' else db.execute('SELECT sequence,invoice,units,txid,vout FROM m_receipts WHERE instance=? AND merchant=? AND invoice=? AND sequence>? ORDER BY sequence LIMIT ?',(self.instance,self.merchant,replay['invoice'],replay['receipt_after'],maximum_rows)).fetchall()
                address=None if replay is None else db.execute('SELECT evidence,script FROM m_addresses WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,replay['invoice'])).fetchone()
                outbox=[] if replay is not None else db.execute('SELECT sequence,kind,body FROM m_outbox WHERE instance=? AND merchant=? AND sequence>? ORDER BY sequence LIMIT ?',(self.instance,self.merchant,value['outbox_cursor'],maximum_rows)).fetchall()
            old=[(row,self.source.outpoint(OutPoint(row[3],row[4]),snapshot)) for row in old_rows]
            replay_rows=() if replay is None or replay['phase']!='SOURCE_OUTPUTS' else self.source.invoice_page(json.loads(address[0]),replay['after'],maximum_rows,snapshot,bytes.fromhex(address[1]))
            events=self.source.events(value['event_cursor'],value['event_proof'],maximum_rows)
            observations=[(event,self.source.event_observation(event,snapshot)) for event in events]
            fresh=self.source.snapshot()
            if not fresh.ready or fresh.stamp()!=snapshot.stamp():raise FinancialSafetyError(8016)
            with self.store._atomic() as db:
                actual,_=self._checkpoint(db)
                if actual!=revision:raise ResourceError(9011)
                for row,record in old:
                    self._apply(db,record,existing=(row[0],row[1],row[2]));value['replay']['receipt_after']=row[0]
                if replay is not None and replay['phase']=='EXISTING_RECEIPTS' and len(old_rows)<maximum_rows:value['replay']=None
                for cursor,record in replay_rows:
                    self._apply(db,record);value['replay']['after']=cursor
                if replay is not None and replay['phase']=='SOURCE_OUTPUTS' and len(replay_rows)<maximum_rows:
                    value['replay'].update(phase='EXISTING_RECEIPTS',receipt_after=0)
                outbox_consumed=0
                for sequence,kind,body in outbox:
                    outbox_consumed+=1
                    value['outbox_cursor']=sequence
                    if kind=='INVOICE_CREATED':
                        invoice=json.loads(body)['payload']['invoice_id']
                        assignment=self.merchants._allocation(db,self.merchant,invoice)
                        if assignment is not None and assignment.wallet_id==self.wallet_id:
                            value['replay']=dict(invoice=invoice,phase='SOURCE_OUTPUTS',after=None,receipt_after=0);break
                for event,record in observations:
                    self._apply(db,record);self.source.acknowledge(db,event)
                    value['event_cursor']=event['sequence'];value['event_proof']=self.source.event_proof(event)
                latest=db.execute('SELECT coalesce(max(sequence),0) FROM m_outbox WHERE instance=? AND merchant=?',(self.instance,self.merchant)).fetchone()[0]
                unknown=db.execute('SELECT 1 FROM m_receipt_projections WHERE source=? AND unknown=1 LIMIT 1',(self.source.key,)).fetchone()
                complete=bool(unknown is None and value['replay'] is None and value['event_cursor']>=snapshot.high_water and value['outbox_cursor']>=latest)
                value.update(complete=complete,stamp=snapshot.stamp(),reason='READY' if complete else ('RECEIPT_DATA_UNKNOWN' if unknown is not None else 'BOUNDED_REPLAY'))
                self._save(db,revision,value)
            return dict(complete=complete,processed=len(old)+len(replay_rows)+len(events)+outbox_consumed)
        except Exception:
            self._hold('RECONCILIATION_REQUIRED');raise

    def totals(self,invoice: str) -> PaymentTotals:
        snapshot=self.source.snapshot()
        with self.store._read() as db:
            record=self._invoice(db,invoice)
            if record is None or record.wallet_id!=self.wallet_id:raise FinancialSafetyError(8011)
            _,value=self._checkpoint(db)
            latest=db.execute('SELECT coalesce(max(sequence),0) FROM m_outbox WHERE instance=? AND merchant=?',(self.instance,self.merchant)).fetchone()[0]
            current=bool(snapshot.ready and value['complete'] and value['stamp']==snapshot.stamp() and value['outbox_cursor']>=latest)
            return self._totals(db,invoice,current=current,tip=None if value['stamp'] is None else value['stamp']['tip'])
