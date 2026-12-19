# SPDX-License-Identifier: MIT
"""Partial/excess/late disposition over exact receipt and settlement projections."""
from dataclasses import dataclass
import json
import time
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import ValidationError,FinancialSafetyError,ResourceError
from mercatura.exchange.models import canonical
from mercatura.rpc.models import hash_identifier
from .invoices import InvoiceHandlingPolicy,InvoiceState,MAX_UTC,_utc
from .payments import _total
from .settlement import MerchantSettlementEngine
from .storage import _hash


def update_activity(monitor,db,receipt,invoice,record,original):
    """Receipt transaction extension: exact deltas and stable local events."""
    late=original.get('observed_after_expiry')
    if type(late) is not bool:raise FinancialSafetyError(8011)
    prior=db.execute('SELECT source,active,late FROM m_receipt_activity WHERE receipt=?',(receipt,)).fetchone()
    if prior is not None and (prior[0]!=monitor.source.key or prior[2]!=int(late)):raise FinancialSafetyError(8011)
    before=0 if prior is None else _total(prior[1])
    active=before if record.status=='UNKNOWN' else (record.amount.units if record.status in ('CONFIRMED','UNCONFIRMED') else 0)
    row=db.execute('SELECT active,late_active,ever_late FROM m_invoice_activity WHERE instance=? AND merchant=? AND invoice=?',(monitor.instance,monitor.merchant,invoice)).fetchone()
    previous=[0,0,0] if row is None else list(map(_total,row))
    delta=active-before
    updated=[previous[0]+delta,previous[1]+delta*int(late),previous[2]+(record.amount.units if prior is None and late else 0)]
    if any(v<0 for v in updated):raise FinancialSafetyError(8011)
    db.execute('INSERT INTO m_receipt_activity VALUES (?,?,?,?) ON CONFLICT(receipt) DO UPDATE SET active=excluded.active',(receipt,monitor.source.key,str(active),int(late)))
    db.execute('INSERT INTO m_invoice_activity VALUES (?,?,?,?,?,?) ON CONFLICT(instance,merchant,invoice) DO UPDATE SET active=excluded.active,late_active=excluded.late_active,ever_late=excluded.ever_late',(monitor.instance,monitor.merchant,invoice,*map(str,updated)))
    inv=monitor._invoice(db,invoice);kinds=[]
    if inv is None:raise FinancialSafetyError(8011)
    if delta>0:
        if updated[0]<inv.amount.units:kinds.append('PARTIAL_PAYMENT')
        if previous[0]<inv.amount.units<=updated[0]:kinds.append('REQUESTED_AMOUNT_RECEIVED')
        if updated[0]>inv.amount.units:kinds.append('EXCESS_PAYMENT')
    elif delta<0:kinds.append('RECONCILIATION_REQUIRED')
    if prior is None and late:kinds.append('LATE_PAYMENT_DISCOVERED')
    revision=inv.revision
    for kind in kinds:
        if revision>=MAX_UTC:raise ResourceError(9011)
        revision+=1
        monitor.lifecycle._event(db,kind,invoice,revision,dict(receipt=receipt,txid=record.outpoint.txid,vout=record.outpoint.index,
            active_base_units=str(updated[0]),requested_base_units=inv.amount.to_json(),observed_after_expiry=late,broadcast_time_known=False),int(time.time()))
    if kinds:db.execute('UPDATE m_invoices SET revision=? WHERE instance=? AND merchant=? AND id=?',(revision,monitor.instance,monitor.merchant,invoice))


@dataclass(frozen=True)
class InvoiceFunding:
    requested: Amount
    ever_observed_units: int
    known_active_units: int
    current_active_units: int|None
    current_late_units: int|None
    ever_late_units: int
    current_settled_units: int|None
    funding: str
    timing: str
    expired: bool
    review_reasons: tuple[str,...]
    source_current: bool

    @property
    def remaining_requested_units(self):return None if self.current_active_units is None else max(0,self.requested.units-self.current_active_units)

    @property
    def excess_units(self):return None if self.current_active_units is None else max(0,self.current_active_units-self.requested.units)

    def to_dict(self):
        return dict(requested_base_units=self.requested.to_json(),ever_observed_base_units=str(self.ever_observed_units),
            known_active_base_units=str(self.known_active_units),current_active_base_units=None if self.current_active_units is None else str(self.current_active_units),
            current_late_base_units=None if self.current_late_units is None else str(self.current_late_units),ever_late_base_units=str(self.ever_late_units),
            current_settled_base_units=None if self.current_settled_units is None else str(self.current_settled_units),
            remaining_requested_base_units=None if self.remaining_requested_units is None else str(self.remaining_requested_units),
            excess_base_units=None if self.excess_units is None else str(self.excess_units),
            funding=self.funding,timing=self.timing,expired=self.expired,review_reasons=list(self.review_reasons),source_current=self.source_current,
            spending_authorized=False,refund_authorized=False,fulfillment_authorized=False)


class InvoicePaymentHandling:
    def __init__(self,settlement: MerchantSettlementEngine):
        if type(settlement) is not MerchantSettlementEngine:raise ValidationError(4005)
        self.engine=settlement;self.monitor=settlement.monitor;self.source=self.monitor.source;self.store=self.monitor.store
        self.instance=self.monitor.instance;self.merchant=self.monitor.merchant
        self.name='activity-'+_hash([self.source.key,self.source.wallet_id])

    def _progress(self,db):
        row=db.execute('SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,self.name)).fetchone()
        if row is None:return -1,dict(version=1,source=self.source.key,after=0,complete=False,stamp=None)
        if type(row[1]) is not str or len(row[1])>16384:raise ResourceError(9011)
        try:value=json.loads(row[1])
        except (ValueError,TypeError):raise FinancialSafetyError(8011) from None
        if (type(value) is not dict or value.get('version')!=1 or value.get('source')!=self.source.key
                or type(value.get('after')) is not int or not 0<=value['after']<=MAX_UTC
                or type(value.get('complete')) is not bool or 'stamp' not in value):raise FinancialSafetyError(8011)
        stamp=value['stamp']
        if stamp is not None:
            if type(stamp) is not dict or set(stamp)!=set(('height','tip','revision','high_water')):raise FinancialSafetyError(8011)
            for key in ('height','revision','high_water'):
                if type(stamp[key]) is not int or not 0<=stamp[key]<=MAX_UTC:raise FinancialSafetyError(8011)
            hash_identifier(stamp['tip'])
        return row[0],value

    def _save(self,db,revision,value):
        actual=db.execute('SELECT revision FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,self.name)).fetchone()
        if (actual!=(revision,) and not(actual is None and revision==-1)) or revision>=MAX_UTC:raise ResourceError(9011)
        db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,?,?) ON CONFLICT(instance,merchant,name) DO UPDATE SET revision=excluded.revision,value=excluded.value',(self.instance,self.merchant,self.name,revision+1,canonical(value)))

    def _ready(self,db,snapshot):
        _,settlement=self.engine._checkpoint(db)
        return bool(self.engine._ready(db,snapshot) and settlement['complete'] and settlement['stamp']==snapshot.stamp()
            and not self.engine._due(db,snapshot.height,1))

    def _hold(self):
        with self.store._atomic() as db:
            revision,value=self._progress(db);value['complete']=False;self._save(db,revision,value)

    def _policy(self,db,record):
        row=db.execute('SELECT policy FROM m_invoice_handling WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,record.invoice_id)).fetchone()
        allocation=self.monitor.merchants._allocation(db,self.merchant,record.invoice_id)
        expected=allocation.request['details']['application']['invoice_request'].get('handling_policy',InvoiceHandlingPolicy().to_dict())
        try:
            data=InvoiceHandlingPolicy().to_dict() if row is None else json.loads(row[0])
            if type(data) is not dict or set(data)!=set(('version','late_payments','excess_payments')) or data!=expected:raise FinancialSafetyError(8011)
            return InvoiceHandlingPolicy(**data)
        except (ValueError,TypeError):raise FinancialSafetyError(8011) from None

    def policy(self,invoice: str) -> InvoiceHandlingPolicy:
        with self.store._read() as db:
            record=self.monitor._invoice(db,invoice)
            if record is None or record.wallet_id!=self.source.wallet_id:raise FinancialSafetyError(8011)
            return self._policy(db,record)

    def step(self,*,maximum_rows=128):
        if type(maximum_rows) is not int or not 1<=maximum_rows<=min(1000,self.store.policy.maximum_page_size):raise ValidationError(4005)
        try:
            result=self.engine.step(maximum_rows=maximum_rows);snapshot=self.source.snapshot()
            if not result['complete'] or not snapshot.ready:
                self._hold();return dict(complete=False,processed=0)
            with self.store._read() as db:
                if not self._ready(db,snapshot):raise FinancialSafetyError(8016)
                revision,value=self._progress(db)
                keys=db.execute('SELECT receipt FROM m_receipt_projections WHERE source=? AND receipt>? ORDER BY receipt LIMIT ?',(self.source.key,value['after'],maximum_rows)).fetchall()
                rows=[]
                for (receipt,) in keys:
                    row=db.execute('SELECT sequence,invoice,units,txid,vout FROM m_receipts WHERE sequence=? AND instance=? AND merchant=?',(receipt,self.instance,self.merchant)).fetchone()
                    if row is None:raise FinancialSafetyError(8011)
                    rows.append(row)
            records=[self.source.outpoint(OutPoint(row[3],row[4]),snapshot) for row in rows]
            if any(record is None or record.status=='UNKNOWN' for record in records):raise FinancialSafetyError(8011)
            fresh=self.source.snapshot()
            if not fresh.ready or fresh.stamp()!=snapshot.stamp():raise FinancialSafetyError(8016)
            with self.store._atomic() as db:
                actual,_=self._progress(db)
                if actual!=revision or not self._ready(db,snapshot):raise ResourceError(9011)
                for row,record in zip(rows,records):
                    self.monitor._apply(db,record,existing=(row[0],row[1],row[2]));value['after']=row[0]
                complete=bool(len(rows)<maximum_rows and self._ready(db,snapshot))
                value.update(complete=complete,stamp=snapshot.stamp());self._save(db,revision,value)
            return dict(complete=complete,processed=len(rows))
        except Exception:
            self._hold();raise

    def snapshot(self,invoice: str,*,now: int|None=None) -> InvoiceFunding:
        now=_utc(int(time.time()) if now is None else now);snapshot=self.source.snapshot()
        with self.store._read() as db:
            record=self.monitor._invoice(db,invoice)
            if record is None or record.wallet_id!=self.source.wallet_id:raise FinancialSafetyError(8011)
            policy=self._policy(db,record);_,progress=self._progress(db)
            current=bool(progress['complete'] and progress['stamp']==snapshot.stamp() and self._ready(db,snapshot))
            totals=self.monitor._totals(db,invoice,current=current);current=bool(current and totals.source_current)
            row=db.execute('SELECT active,late_active,ever_late FROM m_invoice_activity WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,invoice)).fetchone()
            active,late,ever_late=[0,0,0] if row is None else list(map(_total,row))
            settled=db.execute('SELECT units FROM m_settlement_totals WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,invoice)).fetchone()
            eligible=0 if settled is None else _total(settled[0])
            funding='UNKNOWN' if not current else 'UNPAID' if active==0 else 'PARTIAL' if active<record.amount.units else 'EXACT' if active==record.amount.units else 'EXCESS'
            expired=record.expired_at(now)
            timing='LATE_DISCOVERY' if ever_late else 'EXPIRED_UNPAID' if expired and current and totals.known_observed==0 else 'EXPIRED_WITH_RECEIPTS_OR_UNKNOWN' if expired else 'ACTIVE'
            reasons=[]
            if not current:reasons.append('RECONCILIATION_REQUIRED')
            if ever_late and policy.late_payments=='REVIEW':reasons.append('LATE_DISCOVERY_REQUIRES_REVIEW')
            if current and active>record.amount.units and policy.excess_payments=='REVIEW':reasons.append('EXCESS_REQUIRES_REVIEW')
            if current and totals.known_observed>active:reasons.append('REORGANIZED_RECEIPT_HISTORY')
            if expired and current and 0<active<record.amount.units:reasons.append('EXPIRED_PARTIAL_PAYMENT')
            if current and active>0 and record.state==InvoiceState.CANCELLED:reasons.append('CANCELLED_INVOICE_RECEIVED_FUNDS')
            return InvoiceFunding(record.amount,totals.known_observed,active,active if current else None,late if current else None,
                ever_late,eligible if current else None,funding,timing,expired,tuple(reasons),current)
