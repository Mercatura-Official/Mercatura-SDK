# SPDX-License-Identifier: MIT
"""Typed application capabilities over the existing merchant controllers.

An authenticated application chooses an actor and grant. Identifiers are not
credentials. Trusted administrators retain direct SDK access; these facades are
an integration boundary, not a sandbox against code executing in their process.
"""
from dataclasses import dataclass,field
from enum import Enum
import json
from mercatura.amounts import Amount
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError,ExecutionState
from mercatura.exchange.models import canonical,identifier
from .storage import _hash
from .processor import MerchantProcessor,MerchantScope,ProcessorMode
from .invoices import Invoice,InvoiceReader,InvoiceService,InvoiceLifecycle
from .payments import PaymentReader
from .settlement import MerchantSettlementEngine
from .events import MerchantEventStream
from .addresses import WatchOnlyMerchantIssuer
from .refunds import RefundService
from .treasury import MerchantPayouts,MerchantColdTreasury
from .consolidation import MerchantConsolidation,IndependentMerchantConsolidation


class MerchantPermission(str,Enum):
    READ='READ'
    ISSUE='ISSUE'
    MUTATE_INVOICE='MUTATE_INVOICE'
    MONITOR='MONITOR'
    EVENTS='EVENTS'
    NOTIFY='NOTIFY'
    AUTHORIZE_REFUND='AUTHORIZE_REFUND'
    AUTHORIZE_TREASURY='AUTHORIZE_TREASURY'
    AUTHORIZE_CONSOLIDATION='AUTHORIZE_CONSOLIDATION'
    PREPARE='PREPARE'
    FUND='FUND'
    SIGN='SIGN'
    SUBMIT='SUBMIT'
    RECONCILE='RECONCILE'


_FINANCIAL=frozenset(p for p in MerchantPermission if p.value in ('AUTHORIZE_REFUND','AUTHORIZE_TREASURY','AUTHORIZE_CONSOLIDATION','PREPARE','FUND','SIGN','SUBMIT','RECONCILE'))

def _deny():raise FinancialSafetyError(8001,execution_state=ExecutionState.NOT_SUBMITTED)
def _name(deployment,actor,grant):return 'merchant-access-'+_hash([deployment,actor,grant])


class MerchantAccessAdmin:
    """Explicit trusted administration, immutable grants and one-way revocation."""
    def __init__(self,processor: MerchantProcessor):
        if type(processor) is not MerchantProcessor:raise ValidationError(4005)
        self.processor=processor

    def grant(self,merchant: str,actor: str,grant: str,permissions: tuple[MerchantPermission,...],*,authorize=False):
        if authorize is not True:_deny()
        identifier(actor);identifier(grant);scope=self.processor.scope(merchant)
        if (type(permissions) is not tuple or not permissions or len(permissions)>len(MerchantPermission)
                or any(type(p) is not MerchantPermission for p in permissions) or len(set(permissions))!=len(permissions)):raise ValidationError(4005)
        if set(permissions)&_FINANCIAL and not scope.policy.financial_role_available:_deny()
        if scope.policy.mode==ProcessorMode.WATCH_ONLY_GATEWAY and set(permissions)&{MerchantPermission.ISSUE,MerchantPermission.MUTATE_INVOICE}:_deny()
        value=dict(schema_version=1,deployment=scope.deployment,merchant=merchant,actor=actor,grant=grant,
            policy=scope.policy.to_dict(),permissions=sorted(p.value for p in permissions),state='ACTIVE')
        encoded=canonical(value);name=_name(scope.deployment,actor,grant)
        with scope.store._atomic() as db:
            scope.merchants._merchant(db,merchant,active=True)
            old=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(scope.instance,merchant,name)).fetchone()
            if old is not None:
                if old!=(encoded,):raise FinancialSafetyError(8018)
            else:db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,0,?)',(scope.instance,merchant,name,encoded))
        return MerchantClient(scope,actor,grant)

    def revoke(self,merchant: str,actor: str,grant: str,*,authorize=False):
        if authorize is not True:_deny()
        identifier(actor);identifier(grant);scope=self.processor.scope(merchant);name=_name(scope.deployment,actor,grant)
        with scope.store._atomic() as db:
            old=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(scope.instance,merchant,name)).fetchone()
            if old is None:_deny()
            value=json.loads(old[0]);value['state']='REVOKED'
            db.execute('UPDATE m_checkpoints SET revision=revision+1,value=? WHERE instance=? AND merchant=? AND name=?',(canonical(value),scope.instance,merchant,name))


@dataclass(frozen=True)
class MerchantClient:
    scope: MerchantScope=field(repr=False)
    actor: str
    grant: str

    def __post_init__(self):
        if type(self.scope) is not MerchantScope:raise ValidationError(4005)
        identifier(self.actor);identifier(self.grant)

    def require(self,permission: MerchantPermission,*,active=False):
        if type(permission) is not MerchantPermission:raise ValidationError(4005)
        scope=self.scope
        with scope.store._read() as db:
            scope.merchants._merchant(db,scope.merchant,active=active)
            row=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(scope.instance,scope.merchant,_name(scope.deployment,self.actor,self.grant))).fetchone()
        if row is None:_deny()
        value=json.loads(row[0])
        if (value.get('schema_version')!=1 or value.get('deployment')!=scope.deployment or value.get('merchant')!=scope.merchant
                or value.get('actor')!=self.actor or value.get('grant')!=self.grant or value.get('policy')!=scope.policy.to_dict()
                or value.get('state')!='ACTIVE' or permission.value not in value.get('permissions',[])):_deny()
        if permission in _FINANCIAL and not scope.policy.financial_role_available:_deny()

    def invoice(self,invoice: str) -> Invoice|None:
        self.require(MerchantPermission.READ);return self.scope.invoices().get(invoice)

    def invoices(self,*,after: str='',limit: int=128) -> tuple[Invoice,...]:
        self.require(MerchantPermission.READ);return self.scope.invoices().page(after=after,limit=limit)

    def payment_totals(self,invoice: str):
        self.require(MerchantPermission.READ);return self.scope.payments().totals(invoice)

    def lifecycle(self,invoice: str,*,cancel: bool=False,now: int|None=None,authorize=False):
        self.require(MerchantPermission.MUTATE_INVOICE,active=True)
        engine=InvoiceLifecycle(self.scope.merchants,self.scope.merchant)
        return engine.cancel(invoice,authorize=authorize) if cancel is True else engine.expire(invoice,now=now,authorize=authorize)

    def issuer(self,service: InvoiceService):return MerchantInvoiceAPI(self,service)
    def monitor(self,source):return MerchantMonitorAPI(self,self.scope.settlement(source))
    def events(self,event_store):return MerchantEventsAPI(self,self.scope.events(event_store))
    def finance(self,service):return MerchantFinanceAPI(self,service)


def _owned(client,service):
    scope=client.scope
    if service.store is not scope.store or getattr(service,'instance',service.merchants.instance)!=scope.instance or service.merchant!=scope.merchant:raise CompatibilityError(5001)


@dataclass(frozen=True)
class MerchantInvoiceAPI:
    client: MerchantClient=field(repr=False)
    service: InvoiceService=field(repr=False)

    def __post_init__(self):
        if type(self.service) is not InvoiceService:raise ValidationError(4005)
        _owned(self.client,self.service)
        self.client.require(MerchantPermission.ISSUE);self.client.require(MerchantPermission.MUTATE_INVOICE)
        if type(self.service.allocator.issuer) is WatchOnlyMerchantIssuer and self.client.scope.policy.mode in (ProcessorMode.NONCUSTODIAL_PROCESSOR,ProcessorMode.WATCH_ONLY_GATEWAY):_deny()

    def create(self,invoice: str,order_reference: str,amount: Amount,**kwargs) -> Invoice:
        self.client.require(MerchantPermission.ISSUE,active=True);self.client.require(MerchantPermission.MUTATE_INVOICE,active=True)
        self.client.scope.require_wallet_role(self.service.allocator.issuer.binding.wallet_id,'issue',active=True)
        return self.service.create(invoice,order_reference,amount,**kwargs)


@dataclass(frozen=True)
class MerchantMonitorAPI:
    client: MerchantClient=field(repr=False)
    engine: MerchantSettlementEngine=field(repr=False)

    def __post_init__(self):
        if type(self.engine) is not MerchantSettlementEngine:raise ValidationError(4005)
        _owned(self.client,self.engine.monitor)
        self.client.scope.monitor(self.engine.source)

    def step(self,*,maximum_rows: int=128):
        self.client.require(MerchantPermission.MONITOR)
        self.client.scope.require_wallet_role(self.engine.monitor.source.wallet_id,'monitor')
        return self.engine.step(maximum_rows=maximum_rows)

    def settlement(self,invoice: str):
        self.client.require(MerchantPermission.READ);return self.engine.settlement(invoice)


@dataclass(frozen=True)
class MerchantEventsAPI:
    client: MerchantClient=field(repr=False)
    stream: MerchantEventStream=field(repr=False)

    def __post_init__(self):
        if type(self.stream) is not MerchantEventStream:raise ValidationError(4005)
        _owned(self.client,self.stream)

    def _consumer(self,consumer):
        return 'merchant-app-'+_hash([self.client.scope.deployment,self.client.actor,self.client.grant,identifier(consumer)])

    def publish(self,*,maximum_rows: int=128):
        self.client.require(MerchantPermission.NOTIFY);return self.stream.publish(maximum_rows=maximum_rows)
    def subscribe(self,consumer: str):
        self.client.require(MerchantPermission.EVENTS);return self.stream.subscribe(self._consumer(consumer))
    def read(self,consumer: str,*,limit: int=32):
        self.client.require(MerchantPermission.EVENTS);return self.stream.read(self._consumer(consumer),limit=limit)
    def acknowledge(self,consumer: str,sequence: str):
        self.client.require(MerchantPermission.EVENTS);return self.stream.acknowledge(self._consumer(consumer),sequence)
    def close_subscription(self,consumer: str):
        # Cleanup is permitted after revocation; it grants no new event access.
        return self.stream.close_subscription(self._consumer(consumer))


def _public_finance(client,service):
    if type(service) is IndependentMerchantConsolidation:
        database=service.planner.database
        if database.identity.wallet_id!=service.wallet_id or database.identity.network!=client.scope.merchants.identity.network:raise CompatibilityError(5001)
    if client.scope.policy.mode in (ProcessorMode.NONCUSTODIAL_PROCESSOR,ProcessorMode.WATCH_ONLY_GATEWAY):
        if type(service) is not IndependentMerchantConsolidation:_deny()
        if database.identity.kind.value!='WATCH_ONLY' or database.vault() is not None or service.planner.groups.wallet is not None:_deny()


class MerchantFinanceAPI:
    """Per-call scope/grant checks; original financial authorization still required."""
    def __init__(self,client: MerchantClient,service: RefundService|MerchantPayouts|MerchantColdTreasury|MerchantConsolidation|IndependentMerchantConsolidation):
        if type(service) not in (RefundService,MerchantPayouts,MerchantColdTreasury,MerchantConsolidation,IndependentMerchantConsolidation):raise ValidationError(4005)
        _owned(client,service)
        _public_finance(client,service)
        self._client=client;self._service=service

    def _check(self,permission,*,active=True):
        _owned(self._client,self._service)
        _public_finance(self._client,self._service)
        self._client.require(permission,active=active)
        s=self._service;c=self._client
        wallet=s.finance_wallet if type(s) is RefundService else s.wallet_id
        c.scope.require_wallet_role(wallet,'monitor' if permission==MerchantPermission.READ else 'spend',active=active)
        if permission!=MerchantPermission.READ:
            if type(s) is IndependentMerchantConsolidation or s.engine._approval_id!=c.scope.policy.spending_policy_id:_deny()

    def preview(self,*args,**kwargs):
        self._check(MerchantPermission.READ,active=False);return self._service.preview(*args,**kwargs)
    def balance(self,*args,**kwargs):
        self._check(MerchantPermission.READ,active=False);return self._service.balance(*args,**kwargs)
    def get(self,local_id: str):
        self._check(MerchantPermission.READ,active=False)
        return self._service.get_refund(local_id) if type(self._service) is RefundService else self._service.get(local_id)
    def authorize_refund(self,refund: str,invoice: str,**kwargs):
        self._check(MerchantPermission.AUTHORIZE_REFUND)
        if type(self._service) is not RefundService:raise ValidationError(4005)
        return self._service.authorize(refund,invoice,**kwargs)
    def authorize_payout(self,local_id: str,**kwargs):
        self._check(MerchantPermission.AUTHORIZE_TREASURY)
        if type(self._service) is not MerchantPayouts:raise ValidationError(4005)
        return self._service.authorize_payout(local_id,**kwargs)
    def authorize_batch(self,local_id: str,payout_ids: tuple[str,...],**kwargs):
        self._check(MerchantPermission.AUTHORIZE_TREASURY)
        if type(self._service) is not MerchantPayouts:raise ValidationError(4005)
        return self._service.authorize_batch(local_id,payout_ids,**kwargs)
    def authorize_transfer(self,local_id: str,**kwargs):
        self._check(MerchantPermission.AUTHORIZE_TREASURY)
        if type(self._service) is not MerchantColdTreasury:raise ValidationError(4005)
        return self._service.authorize_transfer(local_id,**kwargs)
    def request_replenishment(self,local_id: str,**kwargs):
        self._check(MerchantPermission.AUTHORIZE_TREASURY)
        if type(self._service) is not MerchantColdTreasury:raise ValidationError(4005)
        return self._service.request_replenishment(local_id,**kwargs)
    def authorize_consolidation(self,local_id: str,**kwargs):
        self._check(MerchantPermission.AUTHORIZE_CONSOLIDATION)
        if type(self._service) is not MerchantConsolidation:raise ValidationError(4005)
        return self._service.authorize(local_id,**kwargs)
    def claim(self,local_id: str):
        self._check(MerchantPermission.PREPARE);return self._service.claim(local_id)
    def reserve(self,local_id: str,claim):
        self._check(MerchantPermission.PREPARE);return self._service.reserve(local_id,claim)
    def construct(self,local_id: str,claim):
        self._check(MerchantPermission.PREPARE);return self._service.construct(local_id,claim)
    def fund(self,local_id: str,claim,**kwargs):
        self._check(MerchantPermission.FUND);return self._service.fund(local_id,claim,**kwargs)
    def sign(self,local_id: str,claim,*,authorize=False):
        self._check(MerchantPermission.SIGN);return self._service.sign(local_id,claim,authorize=authorize)
    def validate(self,local_id: str,claim):
        self._check(MerchantPermission.PREPARE);return self._service.validate(local_id,claim)
    def broadcast(self,local_id: str,claim,*,authorize=False):
        self._check(MerchantPermission.SUBMIT);return self._service.broadcast(local_id,claim,authorize=authorize)
    def reconcile(self,local_id: str,claim):
        self._check(MerchantPermission.RECONCILE,active=False);return self._service.reconcile(local_id,claim)
    def recover_submission(self,local_id: str,*,authorize=False):
        self._check(MerchantPermission.RECONCILE,active=False);return self._service.recover_submission(local_id,authorize=authorize)
    def cancel(self,local_id: str,claim,*,authorize=False):
        self._check(MerchantPermission.RECONCILE,active=False);return self._service.cancel(local_id,claim,authorize=authorize)

    def enqueue(self,local_id: str,*,urgent=False,authorize=False):
        self._check(MerchantPermission.PREPARE);return self._service.enqueue(local_id,urgent=urgent,authorize=authorize)
    def preview_schedule(self,**kwargs):
        self._check(MerchantPermission.READ,active=False);return self._service.preview_schedule(**kwargs)
    def claim_replenishment(self,local_id: str):
        self._check(MerchantPermission.PREPARE);return self._service.claim_replenishment(local_id)
    def import_replenishment(self,local_id: str,claim,artifact,*,authorize=False):
        self._check(MerchantPermission.SIGN);return self._service.import_replenishment(local_id,claim,artifact,authorize=authorize)
    def broadcast_replenishment(self,local_id: str,claim,*,authorize=False):
        self._check(MerchantPermission.SUBMIT);return self._service.broadcast_replenishment(local_id,claim,authorize=authorize)
    def recover_replenishment(self,local_id: str,*,authorize=False):
        self._check(MerchantPermission.RECONCILE,active=False);return self._service.recover_replenishment(local_id,authorize=authorize)
