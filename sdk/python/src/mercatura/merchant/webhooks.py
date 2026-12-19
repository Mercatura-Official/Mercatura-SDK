# SPDX-License-Identifier: MIT
"""Durable notification delivery and authenticated inbox; never financial authority."""
from dataclasses import dataclass,field
import hashlib
import json
import time
from types import MappingProxyType
import uuid
from mercatura.errors import ValidationError,FinancialSafetyError,ResourceError,CompatibilityError
from mercatura.exchange.models import canonical,identifier
from .events import MerchantEventStream
from .invoices import InvoiceReader,MAX_UTC,_utc
from .storage import _hash
from .webhook_auth import WebhookSecret,WebhookRetryPolicy,webhook_headers,verify_webhook
from .webhook_transport import WebhookEndpoint,PinnedWebhookHTTPS


class NotificationSecrets:
    """Bounded in-memory dedicated secrets. Fetch vault values outside delivery.

    No wallet handle or RPC credential is accepted, serialized or consulted.
    Construct a replacement collection explicitly to rotate a secret reference.
    """
    def __init__(self,values: dict[str,WebhookSecret]):
        if type(values) is not dict or not 1<=len(values)<=128:raise ValidationError(4005)
        for reference,secret in values.items():
            identifier(reference)
            if type(secret) is not WebhookSecret:raise ValidationError(4005)
        self.__values=MappingProxyType(dict(values))
    def get(self,reference: str) -> WebhookSecret:
        identifier(reference)
        if reference not in self.__values:raise FinancialSafetyError(8011)
        return self.__values[reference]


def _configuration(merchants,merchant,name,value,authorize):
    reader=InvoiceReader(merchants,merchant);encoded=canonical(value)
    with reader.store._atomic() as db:
        row=db.execute('SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(reader.instance,merchant,name)).fetchone()
        if row is None:
            if authorize is not True:raise FinancialSafetyError(8011)
            db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,0,?)',(reader.instance,merchant,name,encoded))
        elif row!=(0,encoded):raise FinancialSafetyError(8018)


def _later(now,seconds):
    if now>MAX_UTC-seconds:raise ResourceError(9011)
    return now+seconds


@dataclass(frozen=True)
class WebhookDeliveryOutcome:
    event_id: str
    state: str
    attempts: int
    next_at: int|None
    http_status: int|None=None


class WebhookDispatcher:
    @staticmethod
    def register(stream: MerchantEventStream,subscription: str,endpoint: WebhookEndpoint,secret_ref: str,
                 *,policy: WebhookRetryPolicy|None=None,authorize=False):
        if type(stream) is not MerchantEventStream or type(endpoint) is not WebhookEndpoint:raise ValidationError(4005)
        identifier(subscription);identifier(secret_ref);policy=WebhookRetryPolicy() if policy is None else policy
        if type(policy) is not WebhookRetryPolicy:raise ValidationError(4005)
        value=dict(version=1,subscription=subscription,endpoint=endpoint.to_dict(),secret_ref=secret_ref,policy=policy.to_dict())
        _configuration(stream.merchants,stream.merchant,'webhook-'+_hash([subscription]),value,authorize)
        stream.subscribe('webhook-'+_hash([stream.instance,stream.merchant,subscription]))

    def __init__(self,stream: MerchantEventStream,subscription: str,secrets: NotificationSecrets,*,transport=None,clock=None):
        if type(stream) is not MerchantEventStream or type(secrets) is not NotificationSecrets:raise ValidationError(4005)
        identifier(subscription);self.stream=stream;self.store=stream.store;self.instance=stream.instance;self.merchant=stream.merchant
        self.subscription=subscription;self.secrets=secrets;self.clock=(lambda:int(time.time())) if clock is None else clock
        if not callable(self.clock):raise ValidationError(4005)
        with self.store._read() as db:
            row=db.execute('SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,'webhook-'+_hash([subscription]))).fetchone()
        if row is None or row[0]!=0 or len(row[1])>16384:raise FinancialSafetyError(8011)
        try:
            value=json.loads(row[1])
            if type(value['version']) is not int or value['version']!=1 or value['subscription']!=subscription:raise ValueError()
            self.endpoint=WebhookEndpoint(value['endpoint']['url'],tuple(value['endpoint']['pinned_ips']),tuple(value['endpoint']['permitted_private_ips']))
            data=dict(value['policy']);data['delays_seconds']=tuple(data['delays_seconds']);self.policy=WebhookRetryPolicy(**data)
            self.secret_ref=identifier(value['secret_ref'])
        except (ValueError,KeyError,TypeError):raise FinancialSafetyError(8011) from None
        self.transport=PinnedWebhookHTTPS(self.endpoint) if transport is None else transport
        if type(self.transport) is not PinnedWebhookHTTPS or self.transport.endpoint!=self.endpoint:raise CompatibilityError(5001)
        self.consumer='webhook-'+_hash([self.instance,self.merchant,subscription]);stream.subscribe(self.consumer)

    def _load(self,db,event):
        row=db.execute('SELECT state,attempts,details FROM m_delivery WHERE instance=? AND merchant=? AND subscription=? AND event=?',(self.instance,self.merchant,self.subscription,event.event_id)).fetchone()
        fingerprint=hashlib.sha256(event.body).hexdigest()
        if row is None:return 'RETRY_WAIT',0,dict(version=1,sequence=event.sequence,body_sha256=fingerprint,next_at=0,lease_until=None,token=None,last_timestamp=None,http_status=None)
        if len(row[2])>16384:raise ResourceError(9011)
        try:details=json.loads(row[2])
        except (ValueError,TypeError):raise FinancialSafetyError(8011) from None
        if (type(details) is not dict or row[0] not in ('SENDING','RETRY_WAIT','ACKED','EXHAUSTED','FAILURE_ACKED') or type(row[1]) is not int or not 1<=row[1]<=self.policy.maximum_attempts
                or details.get('version')!=1 or details.get('sequence')!=event.sequence or details.get('body_sha256')!=fingerprint):raise FinancialSafetyError(8011)
        for name in ('next_at','lease_until','last_timestamp'):
            if details.get(name) is not None:_utc(details[name])
        if row[0]=='SENDING' and (details.get('lease_until') is None or type(details.get('token')) is not str or len(details['token'])!=32):raise FinancialSafetyError(8011)
        if row[0]=='RETRY_WAIT' and details.get('next_at') is None:raise FinancialSafetyError(8011)
        return row[0],row[1],details

    def _save(self,db,event,state,attempts,details):
        db.execute('INSERT INTO m_delivery VALUES (?,?,?,?,?,?,?) ON CONFLICT(instance,merchant,subscription,event) DO UPDATE SET state=excluded.state,attempts=excluded.attempts,details=excluded.details',
            (self.instance,self.merchant,self.subscription,event.event_id,state,attempts,canonical(details)))

    def step(self,*,maximum_events=1) -> tuple[WebhookDeliveryOutcome,...]:
        if type(maximum_events) is not int or not 1<=maximum_events<=16:raise ValidationError(4005)
        outcomes=[]
        for _ in range(maximum_events):
            batch=self.stream.read(self.consumer,limit=1)
            if not batch:
                self.stream.publish(maximum_rows=128);batch=self.stream.read(self.consumer,limit=1)
            if not batch:break
            event=batch[0];now=_utc(self.clock())
            with self.store._atomic() as db:
                state,attempts,details=self._load(db,event)
                if state in ('ACKED','FAILURE_ACKED'):
                    reconcile=True
                else:
                    reconcile=False
                    if state=='SENDING':
                        if details['lease_until'] is None:raise FinancialSafetyError(8011)
                        if now<details['lease_until']:
                            outcomes.append(WebhookDeliveryOutcome(event.event_id,'DEFERRED',attempts,details['lease_until']));break
                        state='EXHAUSTED' if attempts>=self.policy.maximum_attempts else 'RETRY_WAIT'
                        details.update(next_at=None if state=='EXHAUSTED' else _later(now,self.policy.delays_seconds[attempts-1]),lease_until=None,token=None)
                        self._save(db,event,state,attempts,details)
                    if state=='EXHAUSTED':
                        outcomes.append(WebhookDeliveryOutcome(event.event_id,state,attempts,None));break
                    if now<details['next_at']:
                        outcomes.append(WebhookDeliveryOutcome(event.event_id,'DEFERRED',attempts,details['next_at']));break
                    if len(event.body)>self.policy.maximum_body_bytes:raise ResourceError(9011)
                    token=uuid.uuid4().hex;attempts+=1
                    details.update(next_at=None,lease_until=_later(now,self.policy.timeout_seconds+5),token=token,last_timestamp=now,http_status=None)
                    self._save(db,event,'SENDING',attempts,details)
            if reconcile:
                self.stream.acknowledge(self.consumer,event.sequence)
                outcomes.append(WebhookDeliveryOutcome(event.event_id,state,attempts,None,details.get('http_status')));continue
            status=None
            try:
                if self.transport.endpoint!=self.endpoint:raise CompatibilityError(5001)
                headers=webhook_headers(self.secrets.get(self.secret_ref),now,event.event_id,event.body)
                status=self.transport.post(headers,event.body,self.policy).status
            except Exception:
                # Only the bounded outcome is recorded; never serialize secrets,
                # endpoint credentials, response bodies or exception arguments.
                status=None
            finished=max(_utc(self.clock()),now)
            with self.store._atomic() as db:
                actual,count,latest=self._load(db,event)
                if actual!='SENDING' or count!=attempts or latest.get('token')!=token:raise ResourceError(9011)
                success=status is not None and 200<=status<300
                state='ACKED' if success else 'EXHAUSTED' if attempts>=self.policy.maximum_attempts else 'RETRY_WAIT'
                latest.update(token=None,lease_until=None,http_status=status,next_at=None if state in ('ACKED','EXHAUSTED') else _later(finished,self.policy.delays_seconds[attempts-1]))
                self._save(db,event,state,attempts,latest)
            if state=='ACKED':self.stream.acknowledge(self.consumer,event.sequence)
            outcomes.append(WebhookDeliveryOutcome(event.event_id,state,attempts,latest['next_at'],status))
            if state!='ACKED':break
        return tuple(outcomes)

    def acknowledge_failure(self,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        batch=self.stream.read(self.consumer,limit=1)
        if not batch:raise ValidationError(4005)
        event=batch[0]
        with self.store._atomic() as db:
            state,attempts,details=self._load(db,event)
            if state not in ('EXHAUSTED','FAILURE_ACKED'):raise FinancialSafetyError(8011)
            self._save(db,event,'FAILURE_ACKED',attempts,details)
        self.stream.acknowledge(self.consumer,event.sequence)


@dataclass(frozen=True)
class InboxNotification:
    sequence: int
    event_id: str
    body: bytes=field(repr=False)
    duplicate: bool=False
    acknowledged: bool=False


class WebhookInbox(InvoiceReader):
    def __init__(self,merchants,merchant: str,sender: str,secret_ref: str,secrets: NotificationSecrets,*,authorize=False):
        super().__init__(merchants,merchant);identifier(sender);identifier(secret_ref)
        if type(secrets) is not NotificationSecrets:raise ValidationError(4005)
        self.sender=sender;self.secret_ref=secret_ref;self.secrets=secrets
        _configuration(merchants,merchant,'webhook-inbox-'+_hash([sender]),dict(version=1,sender=sender,secret_ref=secret_ref),authorize)

    def accept(self,headers,body: bytes,*,now: int|None=None) -> InboxNotification:
        now=_utc(int(time.time()) if now is None else now)
        verified=verify_webhook(self.secrets.get(self.secret_ref),headers,body,now=now)
        # Authentication is complete before any JSON interpretation. Notification
        # fields never authorize invoice, accounting, signing or spending changes.
        try:
            data=json.loads(body.decode('utf-8'))
            if (type(data) is not dict or type(data.get('schema_version')) is not int or data['schema_version']!=1
                    or data.get('event_id')!=verified.event_id or data.get('source_id')!=self.sender
                    or data.get('stream_id')!=self.merchant or data.get('genesis_hash')!=self.merchants.identity.network.genesis_hash
                    or type(data.get('payload')) is not dict or data['payload'].get('merchant_id')!=self.merchant):raise ValueError()
        except (ValueError,UnicodeError,RecursionError,TypeError):raise ValidationError(4005) from None
        with self.store._atomic() as db:
            row=db.execute('SELECT sequence,body,state,latest_timestamp FROM m_notification_inbox WHERE instance=? AND merchant=? AND sender=? AND event=?',(self.instance,self.merchant,self.sender,verified.event_id)).fetchone()
            if row is None:
                full=db.execute("SELECT 1 FROM m_notification_inbox WHERE instance=? AND merchant=? AND sender=? AND state='PENDING' ORDER BY sequence LIMIT 1 OFFSET ?",(self.instance,self.merchant,self.sender,self.store.policy.maximum_pending_events-1)).fetchone()
                if full is not None:raise ResourceError(9011)
                cursor=db.execute("INSERT INTO m_notification_inbox(instance,merchant,sender,event,body,first_seen,latest_timestamp,state) VALUES (?,?,?,?,?,?,?,'PENDING')",(self.instance,self.merchant,self.sender,verified.event_id,body,now,str(verified.timestamp)))
                return InboxNotification(cursor.lastrowid,verified.event_id,body)
            if row[1]!=body:raise FinancialSafetyError(8018)
            db.execute('UPDATE m_notification_inbox SET latest_timestamp=? WHERE sequence=?',(str(max(int(row[3]),verified.timestamp)),row[0]))
            return InboxNotification(row[0],verified.event_id,body,True,row[2]=='ACKED')

    def pending(self,*,after=0,limit=32) -> tuple[InboxNotification,...]:
        if type(after) is not int or not 0<=after<=MAX_UTC or type(limit) is not int or not 1<=limit<=128:raise ValidationError(4005)
        with self.store._read() as db:
            rows=db.execute("SELECT sequence,event,body FROM m_notification_inbox WHERE instance=? AND merchant=? AND sender=? AND state='PENDING' AND sequence>? ORDER BY sequence LIMIT ?",(self.instance,self.merchant,self.sender,after,limit)).fetchall()
            return tuple(InboxNotification(r[0],r[1],r[2],True,False) for r in rows)

    def acknowledge(self,sequence: int):
        if type(sequence) is not int or not 1<=sequence<=MAX_UTC:raise ValidationError(4005)
        with self.store._atomic() as db:
            if db.execute("UPDATE m_notification_inbox SET state='ACKED' WHERE instance=? AND merchant=? AND sender=? AND sequence=?",(self.instance,self.merchant,self.sender,sequence)).rowcount!=1:raise ValidationError(4005)
