# SPDX-License-Identifier: MIT
"""Merchant outbox bridge over the qualified SDK4 durable event store."""
from dataclasses import dataclass,field
import json
import hashlib
from mercatura.errors import ValidationError,CompatibilityError,FinancialSafetyError,ResourceError
from mercatura.events import SQLiteEventStore
from mercatura.exchange.models import canonical
from .invoices import InvoiceReader
from .storage import MerchantStore,_hash

MERCHANT_EVENT_TYPES=(
    'INVOICE_CREATED','PAYMENT_DETECTED','PARTIAL_PAYMENT','REQUESTED_AMOUNT_RECEIVED','EXCESS_PAYMENT',
    'INVOICE_EXPIRED','INVOICE_CANCELLED','LATE_PAYMENT_DISCOVERED','SETTLEMENT','CONFIRMATION_LOSS',
    'REFUND_AUTHORIZED','REFUND_SUBMITTED','REFUND_CONFIRMED','RECONCILIATION_REQUIRED',
)


def _source_proof(row):
    if type(row[3]) is not str or len(row[3].encode())>262144:raise ResourceError(9011)
    return hashlib.sha256(json.dumps(list(row),sort_keys=True,separators=(',',':'),allow_nan=False).encode()).hexdigest()


@dataclass(frozen=True)
class MerchantEvent:
    sequence: str
    event_id: str
    event_type: str
    body: bytes=field(repr=False)
    replay: bool=False


class MerchantEventStream(InvoiceReader):
    @staticmethod
    def identity(store: MerchantStore,merchant: str):
        if type(store) is not MerchantStore:raise ValidationError(4005)
        return dict(genesis_hash=store.identity.network.genesis_hash,network=store.identity.network.network.value,
            source_id='sdk8-'+_hash([store.instance,merchant]),stream_id='merchant-notifications',
            kind='MERCHANT_OUTBOX_V1',instance=store.instance,merchant=merchant)

    def __init__(self,store: MerchantStore,merchant: str,event_store: SQLiteEventStore):
        super().__init__(store,merchant)
        if type(event_store) is not SQLiteEventStore or event_store.identity!=self.identity(store,merchant):raise CompatibilityError(5001)
        self.events=event_store

    def publish(self,*,maximum_rows=128):
        if type(maximum_rows) is not int or not 1<=maximum_rows<=min(128,self.store.policy.maximum_page_size):raise ValidationError(4005)
        revision,state=self.events.snapshot()
        after=state.get('sdk8_outbox_after',0)
        if type(after) is not int or not 0<=after<=2**63-1:raise FinancialSafetyError(8011)
        with self.store._read() as db:
            if after:
                prior=db.execute('SELECT sequence,event,kind,body FROM m_outbox WHERE instance=? AND merchant=? AND sequence=?',(self.instance,self.merchant,after)).fetchone()
                if prior is None or _source_proof(prior)!=state.get('sdk8_outbox_proof'):raise FinancialSafetyError(8011)
            rows=db.execute('SELECT sequence,event,kind,body FROM m_outbox WHERE instance=? AND merchant=? AND sequence>? ORDER BY sequence LIMIT ?',(self.instance,self.merchant,after,maximum_rows)).fetchall()
        batch=[]
        for sequence,event,kind,body in rows:
            if type(body) is not str or len(body.encode())>262144:raise ResourceError(9011)
            try:value=json.loads(body)
            except (ValueError,TypeError):raise FinancialSafetyError(8011) from None
            if (canonical(value)!=body or value.get('event_id')!=event or value.get('event_type')!=kind
                    or value.get('source_id')!=self.instance or value.get('stream_id')!=self.merchant
                    or value.get('genesis_hash')!=self.merchants.identity.network.genesis_hash
                    or value.get('payload',{}).get('merchant_id')!=self.merchant):raise FinancialSafetyError(8011)
            # SDK4 owns the outer delivery sequence, consumer state and replay.
            # Its opaque payload contains the original canonical merchant event,
            # so unwrapping reproduces the exact original body and stable ID.
            batch.append(('MERCHANT_NOTIFICATION',value));after=sequence
        if batch:
            state['sdk8_outbox_after']=after
            state['sdk8_outbox_proof']=_source_proof(rows[-1])
            self.events.commit(revision,state,batch)
        # If interrupted after the event-store commit, the next call resumes
        # from that same atomic source cursor and only repeats this release.
        with self.store._atomic() as db:
            releases=db.execute('SELECT sequence FROM m_outbox WHERE instance=? AND merchant=? AND published=0 AND sequence<=? ORDER BY sequence LIMIT ?',(self.instance,self.merchant,after,maximum_rows)).fetchall()
            for (sequence,) in releases:db.execute('UPDATE m_outbox SET published=1 WHERE sequence=?',(sequence,))
        return dict(published=len(batch),released=len(releases),source_after=after,complete=len(rows)<maximum_rows and len(releases)<maximum_rows)

    def subscribe(self,consumer: str):self.events.subscribe(consumer)
    def close_subscription(self,consumer: str):self.events.close_subscription(consumer)

    def read(self,consumer: str,*,limit=32) -> tuple[MerchantEvent,...]:
        if type(limit) is not int or not 1<=limit<=128:raise ValidationError(4005)
        result=[]
        for envelope in self.events.read(consumer,limit=limit):
            value=envelope['payload']
            if (envelope['event_type']!='MERCHANT_NOTIFICATION' or value.get('source_id')!=self.instance
                    or value.get('payload',{}).get('merchant_id')!=self.merchant):raise FinancialSafetyError(8011)
            result.append(MerchantEvent(envelope['sequence'],value['event_id'],value['event_type'],canonical(value).encode(),envelope['replay']))
        return tuple(result)

    def acknowledge(self,consumer: str,sequence: str):self.events.acknowledge(consumer,sequence)

    def dispatch_callbacks(self,consumer: str,callback,*,maximum_events=32):
        if not callable(callback):raise ValidationError(4005)
        count=0
        for event in self.read(consumer,limit=maximum_events):
            try:callback(event)
            except Exception:
                self.events.delivery_failed(consumer,event.sequence);raise
            self.acknowledge(consumer,event.sequence);count+=1
        return count
