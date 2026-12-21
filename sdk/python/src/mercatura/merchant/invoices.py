# SPDX-License-Identifier: MIT
"""Immutable invoice terms, original issuance and bounded local lifecycle state."""
from dataclasses import dataclass
from enum import Enum
import json
import re
import time
from mercatura.network import _supported_core_version
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.errors import ValidationError,FinancialSafetyError,ResourceError,CompatibilityError
from mercatura.exchange.models import canonical,identifier
from mercatura.exchange.settlement import ConfirmationPolicy
from mercatura.rpc.models import hash_identifier,freeze
from mercatura.wallet.provider import ProviderStatus,BlockchainProvider
from mercatura.wallet.recovery_state import require_issuance
from .addresses import MerchantAddressAllocator,IndependentMerchantIssuer,RPCMerchantIssuer,WatchOnlyMerchantIssuer
from .storage import MerchantStore,_hash
from .uri import PaymentURI

MAX_UTC=2**63-1


def _utc(value):
    if type(value) is not int or not 0<=value<=MAX_UTC:raise ValidationError(4005)
    return value


class InvoiceState(str,Enum):
    CREATED='CREATED'
    AWAITING_PAYMENT='AWAITING_PAYMENT'
    PAYMENT_DETECTED='PAYMENT_DETECTED'
    PARTIALLY_PAID='PARTIALLY_PAID'
    CONFIRMING='CONFIRMING'
    PAID='PAID'
    COMPLETED='COMPLETED'
    EXPIRED='EXPIRED'
    CANCELLED='CANCELLED'
    REORGANIZED='REORGANIZED'
    RECONCILIATION_REQUIRED='RECONCILIATION_REQUIRED'


@dataclass(frozen=True)
class InvoicePolicy:
    lifetime_seconds: int=1800
    required_confirmations: int=6

    def __post_init__(self):
        if type(self.lifetime_seconds) is not int or not 1<=self.lifetime_seconds<=MAX_UTC:raise ValidationError(4005)
        ConfirmationPolicy(self.required_confirmations)

    @property
    def settlement_policy(self) -> ConfirmationPolicy:
        return ConfirmationPolicy(self.required_confirmations)


@dataclass(frozen=True)
class InvoiceHandlingPolicy:
    late_payments: str='REVIEW'
    excess_payments: str='REVIEW'
    version: int=1

    def __post_init__(self):
        if (type(self.version) is not int or self.version!=1 or type(self.late_payments) is not str
                or type(self.excess_payments) is not str or self.late_payments not in ('REVIEW','ACCEPT')
                or self.excess_payments not in ('REVIEW','ACCEPT')):raise ValidationError(4005)

    def to_dict(self):return dict(version=1,late_payments=self.late_payments,excess_payments=self.excess_payments)


@dataclass(frozen=True)
class Invoice:
    invoice_id: str
    merchant_id: str
    wallet_id: str
    order_reference: str
    address: Address
    amount: Amount
    created_at: int
    expires_at: int
    required_confirmations: int
    state: InvoiceState
    revision: int

    def __post_init__(self):
        for value in (self.invoice_id,self.merchant_id,self.wallet_id,self.order_reference):identifier(value)
        if type(self.address) is not Address or type(self.amount) is not Amount or self.amount.units==0:raise ValidationError(4005)
        if _utc(self.expires_at)<=_utc(self.created_at):raise ValidationError(4005)
        ConfirmationPolicy(self.required_confirmations)
        if type(self.state) is not InvoiceState or type(self.revision) is not int or not 0<=self.revision<=MAX_UTC:raise ValidationError(4005)

    @property
    def genesis_hash(self) -> str:return self.address.network.genesis_hash

    @property
    def address_scheme(self) -> str:return self.address.kind.value

    def expired_at(self,timestamp: int) -> bool:return _utc(timestamp)>=self.expires_at

    def payment_request(self,*,label: str='',message: str='') -> PaymentURI:
        return PaymentURI(self.address,self.amount,label,message)


class InvoiceReader:
    """Public-record access without an issuer, provider or spending key."""
    def __init__(self,store: MerchantStore,merchant: str):
        if type(store) is not MerchantStore:raise ValidationError(4005)
        identifier(merchant);self.merchants=store;self.store=store.store;self.merchant=merchant;self.instance=store.instance
        with self.store._read() as db:store._merchant(db,merchant)

    def _invoice(self,db,invoice):
        try:return self._validated_invoice(db,invoice)
        except (ValueError,KeyError,TypeError,OverflowError):
            raise FinancialSafetyError(8011) from None

    def _validated_invoice(self,db,invoice):
        identifier(invoice)
        row=db.execute('SELECT terms,state,revision FROM m_invoices WHERE instance=? AND merchant=? AND id=?',(self.instance,self.merchant,invoice)).fetchone()
        if row is None:return None
        if type(row[0]) is not str or len(row[0])>262144:raise ResourceError(9011)
        terms=json.loads(row[0]);allocation=self.merchants._allocation(db,self.merchant,invoice)
        if allocation is None or allocation.state!='READY' or allocation.address is None:raise FinancialSafetyError(8011)
        expected=dict(schema_version=1,invoice_id=invoice,merchant_id=self.merchant,wallet_id=allocation.wallet_id,order_reference=allocation.order_reference,
                      genesis_hash=self.merchants.identity.network.genesis_hash,address=allocation.address.text,address_scheme=allocation.address.kind.value)
        if any(terms.get(k)!=v for k,v in expected.items()):raise FinancialSafetyError(8011)
        units=terms.get('amount_base_units')
        if type(units) is not str or re.fullmatch('[1-9][0-9]{0,17}',units) is None:raise FinancialSafetyError(8011)
        amount=Amount(int(units));created=_utc(terms['created_at']);expires=_utc(terms['expires_at'])
        if expires<=created or type(row[2]) is not int or not 0<=row[2]<=MAX_UTC:raise FinancialSafetyError(8011)
        request=allocation.request['details']['application']['invoice_request']
        if (units!=request['amount_base_units'] or terms['required_confirmations']!=request['required_confirmations']
                or terms['address_scheme']!=request['scheme'] or request['wallet_id']!=allocation.wallet_id
                or created!=(allocation.reserved_at if request['created_at'] is None else request['created_at'])
                or expires-created!=request['lifetime_seconds']):raise FinancialSafetyError(8011)
        ConfirmationPolicy(terms['required_confirmations'])
        return Invoice(invoice,self.merchant,allocation.wallet_id,allocation.order_reference,allocation.address,amount,created,expires,terms['required_confirmations'],InvoiceState(row[1]),row[2])

    def get(self,invoice: str) -> Invoice|None:
        with self.store._read() as db:return self._invoice(db,invoice)

    def page(self,*,after: str='',limit: int=128) -> tuple[Invoice,...]:
        if after!='':identifier(after)
        if type(limit) is not int or not 1<=limit<=self.store.policy.maximum_page_size:raise ValidationError(4005)
        with self.store._read() as db:
            ids=[r[0] for r in db.execute('SELECT id FROM m_invoices WHERE instance=? AND merchant=? AND id>? ORDER BY id LIMIT ?',(self.instance,self.merchant,after,limit))]
            return tuple(self._invoice(db,i) for i in ids)


class InvoiceLifecycle(InvoiceReader):
    """Explicit local lifecycle mutations; never settlement or fulfillment proof."""
    def _event(self,db,kind,invoice,revision,payload,now):
        maximum=self.store.policy.maximum_pending_events
        pending=db.execute('SELECT sequence FROM m_outbox WHERE instance=? AND merchant=? AND published=0 ORDER BY sequence LIMIT ?',(self.instance,self.merchant,maximum)).fetchall()
        if len(pending)>=maximum:raise ResourceError(9011)
        event=_hash([self.instance,self.merchant,invoice,revision,kind])
        body=canonical(dict(schema_version=1,event_id=event,event_type=kind,genesis_hash=self.merchants.identity.network.genesis_hash,
                            source_id=self.instance,source_type='LOCAL_OPERATION',stream_id=self.merchant,
                            observed_at=now,payload=dict(merchant_id=self.merchant,invoice_id=invoice,**payload)))
        db.execute('INSERT INTO m_outbox(instance,merchant,event,kind,body) VALUES (?,?,?,?,?)',(self.instance,self.merchant,event,kind,body))

    def _transition(self,invoice,target,*,now):
        with self.store._atomic() as db:
            current=self._invoice(db,invoice)
            if current is None:raise ValidationError(4005)
            if current.state==target:return current
            if target==InvoiceState.EXPIRED:
                if not current.expired_at(now) or current.state not in (InvoiceState.CREATED,InvoiceState.AWAITING_PAYMENT):return current
            elif target==InvoiceState.CANCELLED:
                if current.state not in (InvoiceState.CREATED,InvoiceState.AWAITING_PAYMENT,InvoiceState.EXPIRED):raise FinancialSafetyError(8011)
                if db.execute('SELECT 1 FROM m_receipts WHERE instance=? AND merchant=? AND invoice=? LIMIT 1',(self.instance,self.merchant,invoice)).fetchone():raise FinancialSafetyError(8011)
            else:raise ValidationError(4005)
            if current.revision==MAX_UTC:raise ResourceError(9011)
            revision=current.revision+1
            self._event(db,'INVOICE_'+target.value,invoice,revision,dict(previous_state=current.state.value,state=target.value),now)
            db.execute('UPDATE m_invoices SET state=?,revision=? WHERE instance=? AND merchant=? AND id=?',(target.value,revision,self.instance,self.merchant,invoice))
            return self._invoice(db,invoice)

    def expire(self,invoice: str,*,now: int|None=None,authorize: bool=False) -> Invoice:
        if authorize is not True:raise FinancialSafetyError(8011)
        return self._transition(invoice,InvoiceState.EXPIRED,now=_utc(int(time.time()) if now is None else now))

    def cancel(self,invoice: str,*,authorize: bool=False) -> Invoice:
        if authorize is not True:raise FinancialSafetyError(8011)
        return self._transition(invoice,InvoiceState.CANCELLED,now=int(time.time()))


class InvoiceService(InvoiceLifecycle):
    def __init__(self,allocator: MerchantAddressAllocator,provider: BlockchainProvider,*,policy: InvoicePolicy|None=None):
        if type(allocator) is not MerchantAddressAllocator or not callable(getattr(provider,'status',None)):raise ValidationError(4005)
        if provider.network!=allocator.store.identity.network:raise CompatibilityError(5001)
        super().__init__(allocator.store,allocator.merchant)
        self.allocator=allocator;self.provider=provider;self.policy=InvoicePolicy() if policy is None else policy
        if type(self.policy) is not InvoicePolicy:raise ValidationError(4005)

    def _ready(self,scheme):
        status=self.provider.status();network=self.merchants.identity.network
        if (type(status) is not ProviderStatus or status.network!=network or status.synchronized is not True
                or not _supported_core_version(status.core_version) or type(status.height) is not int or not 0<=status.height<=2147483647):raise FinancialSafetyError(8011)
        hash_identifier(status.block_hash)
        if scheme=='MERCAWEAVE' and not network.activation('mercaweave',status.height):raise FinancialSafetyError(8011)
        issuer=self.allocator.issuer;issuer.check_binding()
        if type(issuer) is WatchOnlyMerchantIssuer:
            with issuer.database._atomic(write=False) as db:require_issuance(db)
            issuer=issuer.owner
        if type(issuer) is IndependentMerchantIssuer:
            with issuer.database._atomic(write=False) as db:require_issuance(db)
        elif type(issuer) is RPCMerchantIssuer:
            _,client,_=issuer.allocator.registry._binding(issuer.alias)
            if not client.readiness(mercaweave=scheme=='MERCAWEAVE').ready:raise FinancialSafetyError(8011)
        return status

    def create(self,invoice: str,order_reference: str,amount: Amount,*,scheme: str='STANDARD_PQ',
               created_at: int|None=None,lifetime_seconds: int|None=None,required_confirmations: int|None=None,
               handling_policy: 'InvoiceHandlingPolicy|None'=None,
               authorize: bool=False) -> Invoice:
        if authorize is not True:raise FinancialSafetyError(8011)
        identifier(invoice);identifier(order_reference)
        if type(amount) is not Amount or amount.units==0 or scheme not in ('STANDARD_PQ','MERCAWEAVE'):raise ValidationError(4005)
        if created_at is not None:_utc(created_at)
        policy=InvoicePolicy(self.policy.lifetime_seconds if lifetime_seconds is None else lifetime_seconds,
                             self.policy.required_confirmations if required_confirmations is None else required_confirmations)
        if created_at is not None and created_at>MAX_UTC-policy.lifetime_seconds:raise ValidationError(4005)
        request=dict(wallet_id=self.allocator.issuer.binding.wallet_id,issuer_context=self.allocator.issuer.context,
                     amount_base_units=amount.to_json(),scheme=scheme,created_at=created_at,lifetime_seconds=policy.lifetime_seconds,
                     required_confirmations=policy.required_confirmations)
        if handling_policy is not None and type(handling_policy) is not InvoiceHandlingPolicy:raise ValidationError(4005)
        handling=InvoiceHandlingPolicy() if handling_policy is None else handling_policy
        if handling_policy is not None:request['handling_policy']=handling.to_dict()
        with self.store._read() as db:
            old=self._invoice(db,invoice)
            if old is not None:
                allocation=self.merchants._allocation(db,self.merchant,invoice)
                expected=freeze(dict(invoice_request=request))
                if allocation.order_reference!=order_reference or allocation.request['details']['application']!=expected:raise FinancialSafetyError(8018)
                return old
        self._ready(scheme)
        allocation=self.allocator.allocate(invoice,order_reference,scheme=scheme,details=dict(invoice_request=request),authorize=True)
        self._ready(scheme)
        created=allocation.reserved_at if created_at is None else created_at
        if created>MAX_UTC-policy.lifetime_seconds:raise ValidationError(4005)
        expires=created+policy.lifetime_seconds;now=int(time.time())
        terms=dict(schema_version=1,invoice_id=invoice,merchant_id=self.merchant,wallet_id=allocation.wallet_id,order_reference=order_reference,
                   genesis_hash=self.merchants.identity.network.genesis_hash,address=allocation.address.text,address_scheme=scheme,
                   amount_base_units=amount.to_json(),created_at=created,expires_at=expires,required_confirmations=policy.required_confirmations)
        with self.store._atomic() as db:
            previous=self._invoice(db,invoice)
            if previous is not None:return previous
            self.merchants._merchant(db,self.merchant,active=True)
            state=InvoiceState.EXPIRED if now>=expires else InvoiceState.AWAITING_PAYMENT
            db.execute('INSERT INTO m_invoices(instance,merchant,id,terms,state) VALUES (?,?,?,?,?)',(self.instance,self.merchant,invoice,canonical(terms),state.value))
            db.execute('INSERT INTO m_invoice_handling VALUES (?,?,?,?)',(self.instance,self.merchant,invoice,canonical(handling.to_dict())))
            self._event(db,'INVOICE_CREATED',invoice,0,dict(amount_base_units=amount.to_json(),state=state.value),now)
            return self._invoice(db,invoice)
