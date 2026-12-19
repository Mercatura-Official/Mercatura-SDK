# SPDX-License-Identifier: MIT
"""Merchant scope and policy around qualified SDK4 payouts and cold handoffs."""
from contextlib import contextmanager
from dataclasses import dataclass,field
import json
import threading
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError,ResourceError
from mercatura.exchange.models import canonical,identifier,OperationClaim
from mercatura.exchange.batches import BatchWithdrawalService
from mercatura.exchange.treasury import TreasuryService,LiquidityPolicy,LiquidityMonitor,OfflineCustodyManifest
from mercatura.rpc.models import freeze
from .storage import MerchantStore,_hash
from .settlement import MerchantSettlementEngine,MerchantSettlement


def merchant_custody_identity(instance_id: str,merchant_id: str,local_id: str) -> str:
    """Public deterministic name for offline manifest provisioning; no authority."""
    for value in (instance_id,merchant_id,local_id):identifier(value)
    return 'merchant-cold-custody-'+_hash([instance_id,merchant_id,local_id])


@dataclass(frozen=True)
class MerchantFinancialOperation:
    merchant_id: str
    local_id: str
    operation_id: str
    kind: str
    state: str
    terms: object=field(repr=False)
    txid: str|None=None
    fee: Amount|None=None


@dataclass(frozen=True)
class PayoutPreview:
    destination: Address
    amount: Amount
    maximum_fee: Amount
    available: Amount
    minimum_retained: Amount
    financial_authorization: bool=field(default=False,init=False)


class _MerchantFinance:
    """Composition boundary, not an additional financial or wallet engine."""
    purpose=''
    _registry_role='hot'
    def __init__(self,merchants,merchant,engine):
        if type(merchants) is not MerchantStore:raise ValidationError(4005)
        identifier(merchant)
        if engine.store is not merchants.store or engine.instance!=merchants.instance or engine.exchange.identity.network!=merchants.identity.network:raise CompatibilityError(5001)
        self.merchants=merchants;self.merchant=merchant;self.engine=engine;self.store=merchants.store;self.instance=merchants.instance
        self.wallet_id=engine.accounting.alias;self.network=merchants.identity.network;self._busy=threading.Lock()
        self._gate(active=False)

    def _gate(self,*,active):
        with self.store._read() as db:
            self.merchants._merchant(db,self.merchant,active=active)
            binding=self.merchants._binding(db,self.merchant,self.wallet_id)
        registered=self.engine.registry.select(self._registry_role,self.wallet_id)
        source=canonical(dict(endpoint=self.engine.registry.exchange._endpoint,wallet=registered['wallet'],anchor=registered['anchor']))
        if binding['mode']!='RPC_BACKED' or 'spend' not in binding['capabilities'] or binding['source_identity']!=source:raise FinancialSafetyError(8011)

    def _name(self,kind,value):return 'merchant-'+self.purpose+'-'+kind+'-'+_hash([self.instance,self.merchant,value])
    def operation_identity(self,local_id: str) -> str:return self._name('op',identifier(local_id))

    def settlement_preview(self,settlement: MerchantSettlementEngine,invoice_id: str) -> MerchantSettlement:
        """Invoice policy eligibility, independently of this wallet's liquidity."""
        if (type(settlement) is not MerchantSettlementEngine or settlement.store is not self.store
                or settlement.instance!=self.instance or settlement.merchant!=self.merchant):raise FinancialSafetyError(8011)
        return settlement.settlement(invoice_id)

    @contextmanager
    def _authorization(self,authorize):
        if authorize is not True:raise FinancialSafetyError(8001)
        if not self._busy.acquire(blocking=False):raise ResourceError(9011)
        try:self._gate(active=True);yield
        finally:self._busy.release()

    def _remember(self,name,value,*,authorize=False):
        encoded=canonical(value)
        with self.store._atomic() as db:
            old=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,name)).fetchone()
            if old is not None:
                if old!=(encoded,):raise FinancialSafetyError(8018)
            else:
                if authorize is not True:raise FinancialSafetyError(8001)
                self.merchants._merchant(db,self.merchant,active=True)
                db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,0,?)',(self.instance,self.merchant,name,encoded))

    def _intent(self,local_id,kind,terms):
        operation=self.operation_identity(local_id)
        value=dict(merchant=self.merchant,wallet=self.wallet_id,purpose=self.purpose,local_id=local_id,
            operation_id=operation,kind=kind,configuration=self.configuration,terms=terms)
        self._remember(self._name('intent',local_id),value,authorize=True)
        return operation

    def get(self,local_id: str) -> MerchantFinancialOperation:
        identifier(local_id)
        with self.store._read() as db:
            row=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,self._name('intent',local_id))).fetchone()
        if row is None:raise ValidationError(4005)
        value=json.loads(row[0])
        if (value['merchant']!=self.merchant or value['wallet']!=self.wallet_id or value['purpose']!=self.purpose
                or value['local_id']!=local_id or value['operation_id']!=self.operation_identity(local_id)):raise FinancialSafetyError(8011)
        original=self.store.withdrawal(self.instance,value['operation_id'])
        if original is not None and original['approved']['wallet_alias']!=self.wallet_id:raise FinancialSafetyError(8011)
        return MerchantFinancialOperation(self.merchant,local_id,value['operation_id'],value['kind'],
            'INTENT_PENDING' if original is None else original['state'],freeze(value['terms']),
            None if original is None else original['txid'],None if original is None or original['fee'] is None else Amount(original['fee']))

    def _owned(self,local_id,claim):
        original=self.get(local_id)
        if type(claim) is not OperationClaim or claim.operation_id!=original.operation_id:raise FinancialSafetyError(8009)
        return original

    def claim(self,local_id: str) -> OperationClaim:
        original=self.get(local_id);self._gate(active=True)
        return self.engine.claim(original.operation_id)

    def _check_liquidity(self,original,monitor):
        self.engine.accounting.require_ready()
        row=self.store.withdrawal(self.instance,original.operation_id)
        if row is None:raise FinancialSafetyError(8011)
        available=monitor.observe()
        # Add back only this operation's own existing reservations. Other workers'
        # inputs remain unavailable. Authorization alone reserves no liquidity.
        own=sum(v['units'] for v in (row['inputs'] or ()))
        required=row['approved']['units']+row['approved']['maximum_network_fee']
        if not available.complete or available.available is None or available.available.units+own-required<monitor.policy.minimum.units:raise FinancialSafetyError(8007)

    def _perform(self,local_id,claim,method,**kwargs):
        self._owned(local_id,claim);self._gate(active=method not in ('reconcile','cancel'))
        getattr(self.engine,method)(claim,**kwargs)
        return self.get(local_id)

    def reserve(self,local_id: str,claim: OperationClaim):return self._perform(local_id,claim,'reserve')
    def construct(self,local_id: str,claim: OperationClaim):return self._perform(local_id,claim,'construct')
    def fund(self,local_id: str,claim: OperationClaim,*,rate: FeeRate,authorize=False):return self._perform(local_id,claim,'fund',rate=rate,authorize=authorize)
    def sign(self,local_id: str,claim: OperationClaim,*,authorize=False):return self._perform(local_id,claim,'sign',authorize=authorize)
    def validate(self,local_id: str,claim: OperationClaim):return self._perform(local_id,claim,'validate')
    def broadcast(self,local_id: str,claim: OperationClaim,*,authorize=False):return self._perform(local_id,claim,'broadcast',authorize=authorize)
    def reconcile(self,local_id: str,claim: OperationClaim):return self._perform(local_id,claim,'reconcile')
    def cancel(self,local_id: str,claim: OperationClaim,*,authorize=False):return self._perform(local_id,claim,'cancel',authorize=authorize)
    def recover_submission(self,local_id: str,*,authorize=False):
        self._gate(active=False);return self.engine.recover_submission(self.get(local_id).operation_id,authorize=authorize)


class MerchantPayouts(_MerchantFinance):
    """Explicit allowed destinations, minimum liquidity and scoped batch membership."""
    purpose='payout'
    def __init__(self,merchants: MerchantStore,merchant: str,engine: BatchWithdrawalService,*,
            allowed_destinations: tuple[Address,...],liquidity_policy: LiquidityPolicy,configuration_id: str='default',authorize=False):
        if type(engine) is not BatchWithdrawalService or type(liquidity_policy) is not LiquidityPolicy:raise ValidationError(4005)
        super().__init__(merchants,merchant,engine)
        if (type(allowed_destinations) is not tuple or not 1<=len(allowed_destinations)<=1000
                or len(set(allowed_destinations))!=len(allowed_destinations)
                or any(type(a) is not Address or a.network!=self.network for a in allowed_destinations)):raise ValidationError(4005)
        self.configuration=identifier(configuration_id);self.allowed=allowed_destinations
        self.liquidity=LiquidityMonitor(engine.registry,self.wallet_id,liquidity_policy)
        config=dict(wallet=self.wallet_id,destinations=[a.text for a in self.allowed],liquidity=[liquidity_policy.minimum.units,liquidity_policy.target.units,liquidity_policy.maximum.units])
        self._remember(self._name('config',self.configuration),config,authorize=authorize)

    def balance(self):
        self.engine.accounting.require_ready()
        return self.liquidity.observe()

    def preview(self,*,destination: Address,amount: Amount,fee_limits: FeeLimits) -> PayoutPreview:
        if destination not in self.allowed or type(destination) is not Address:raise FinancialSafetyError(8001)
        if type(amount) is not Amount or not amount.units or type(fee_limits) is not FeeLimits:raise ValidationError(4005)
        available=self.balance()
        if not available.complete or available.available is None or available.available.units-amount.units-fee_limits.maximum_fee.units<self.liquidity.policy.minimum.units:raise FinancialSafetyError(8007)
        return PayoutPreview(destination,amount,fee_limits.maximum_fee,available.available,self.liquidity.policy.minimum)

    def authorize_payout(self,local_id: str,*,destination: Address,amount: Amount,fee_limits: FeeLimits,approval_evidence=None,authorize=False):
        with self._authorization(authorize):
            if type(destination) is not Address or destination not in self.allowed or type(amount) is not Amount or not amount.units or type(fee_limits) is not FeeLimits:raise ValidationError(4005)
            terms=dict(destination=destination.text,amount_base_units=str(amount.units),maximum_fee_base_units=str(fee_limits.maximum_fee.units),
                maximum_rate=[fee_limits.maximum_rate.numerator,fee_limits.maximum_rate.denominator],approval_digest=_hash(approval_evidence))
            operation=self._intent(local_id,'PAYOUT',terms)
            if self.store.withdrawal(self.instance,operation) is None:
                self.preview(destination=destination,amount=amount,fee_limits=fee_limits)
                self.engine.authorize(operation,wallet_alias=self.wallet_id,destination=destination,amount=amount,fee_limits=fee_limits,approval_evidence=approval_evidence,authorize=True)
            return self.get(local_id)

    def enqueue(self,local_id: str,*,urgent=False,authorize=False):
        with self._authorization(authorize):
            original=self.get(local_id)
            if original.kind!='PAYOUT':raise FinancialSafetyError(8009)
            self.engine.enqueue(original.operation_id,urgent=urgent,authorize=True)

    def preview_schedule(self,*,now: int|None=None,maximum_size: int|None=None):
        groups=self.engine.preview(now=now,maximum_size=maximum_size)
        # The wallet binding is permanent, but an engine can contain other kinds
        # of operation. Return only batches composed of this facade's intents.
        result=[]
        for group in groups:
            ids=[]
            for operation in group:
                with self.store._read() as db:
                    row=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,operation.replace('-op-','-intent-',1))).fetchone()
                if row is None:raise FinancialSafetyError(8011)
                value=json.loads(row[0]);owned=self.get(value['local_id'])
                if owned.kind!='PAYOUT' or owned.operation_id!=operation:raise FinancialSafetyError(8011)
                ids.append(owned.local_id)
            result.append(tuple(ids))
        return tuple(result)

    def authorize_batch(self,local_id: str,payout_ids: tuple[str,...],*,fee_limits: FeeLimits,approval_evidence=None,authorize=False):
        with self._authorization(authorize):
            if type(payout_ids) is not tuple or not 1<=len(payout_ids)<=self.engine.policy.maximum_size or len(set(payout_ids))!=len(payout_ids) or type(fee_limits) is not FeeLimits:raise ValidationError(4005)
            values=[self.get(i) for i in payout_ids]
            if any(v.kind!='PAYOUT' for v in values):raise FinancialSafetyError(8011)
            terms=dict(payout_ids=list(payout_ids),maximum_fee_base_units=str(fee_limits.maximum_fee.units),maximum_rate=[fee_limits.maximum_rate.numerator,fee_limits.maximum_rate.denominator],approval_digest=_hash(approval_evidence))
            operation=self._intent(local_id,'PAYOUT_BATCH',terms)
            if self.store.withdrawal(self.instance,operation) is None:
                total=sum(int(v.terms['amount_base_units']) for v in values)
                available=self.balance()
                if not available.complete or available.available is None or available.available.units-total-fee_limits.maximum_fee.units<self.liquidity.policy.minimum.units:raise FinancialSafetyError(8007)
                self.engine.authorize_batch(operation,tuple(v.operation_id for v in values),fee_limits=fee_limits,approval_evidence=approval_evidence,authorize=True)
            return self.get(local_id)

    def _perform(self,local_id,claim,method,**kwargs):
        original=self._owned(local_id,claim)
        if method not in ('reconcile','cancel'):
            self._gate(active=True);self._check_liquidity(original,self.liquidity)
        return super()._perform(local_id,claim,method,**kwargs)


class MerchantColdTreasury(_MerchantFinance):
    """Namespaced custody and operations; SDK4 alone verifies cold PSBT handoffs."""
    purpose='cold'
    def __init__(self,merchants: MerchantStore,merchant: str,engine: TreasuryService):
        if type(engine) is not TreasuryService:raise ValidationError(4005)
        super().__init__(merchants,merchant,engine);self.configuration='qualified-sdk4-cold-v1'

    def custody_identity(self,local_id: str) -> str:return merchant_custody_identity(self.instance,self.merchant,local_id)

    def register_custody(self,local_id: str,manifest: OfflineCustodyManifest,*,authorize=False):
        with self._authorization(authorize):
            if type(manifest) is not OfflineCustodyManifest or manifest.custody_id!=self.custody_identity(local_id):raise FinancialSafetyError(8011)
            self.engine.register_custody(manifest,authorize=True)
            self._remember(self._name('profile',local_id),dict(manifest_digest=manifest.digest,custody_id=manifest.custody_id),authorize=True)

    def _profile(self,local_id):
        with self.store._read() as db:
            row=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,self._name('profile',identifier(local_id)))).fetchone()
        if row is None:raise FinancialSafetyError(8011)
        value=json.loads(row[0]);self.engine._profile(value['custody_id'],value['manifest_digest'])
        return value

    def _terms(self,custody_id,amount,fee_limits,evidence):
        if type(amount) is not Amount or not amount.units or type(fee_limits) is not FeeLimits:raise ValidationError(4005)
        profile=self._profile(custody_id)
        return dict(custody_id=profile['custody_id'],manifest_digest=profile['manifest_digest'],amount_base_units=str(amount.units),
            maximum_fee_base_units=str(fee_limits.maximum_fee.units),maximum_rate=[fee_limits.maximum_rate.numerator,fee_limits.maximum_rate.denominator],approval_digest=_hash(evidence))

    def _perform(self,local_id,claim,method,**kwargs):
        original=self._owned(local_id,claim)
        if original.kind=='HOT_TO_COLD' and method not in ('reconcile','cancel'):
            self._gate(active=True);self._check_liquidity(original,self.engine.liquidity)
        return super()._perform(local_id,claim,method,**kwargs)

    def authorize_transfer(self,local_id: str,*,custody_id: str,destination: Address,amount: Amount,fee_limits: FeeLimits,approval_evidence=None,authorize=False):
        with self._authorization(authorize):
            if type(destination) is not Address or destination.network!=self.network:raise ValidationError(4005)
            terms=self._terms(custody_id,amount,fee_limits,approval_evidence);terms['destination']=destination.text
            operation=self._intent(local_id,'HOT_TO_COLD',terms)
            if self.store.withdrawal(self.instance,operation) is None:self.engine.authorize(operation,custody_id=terms['custody_id'],destination=destination,amount=amount,fee_limits=fee_limits,approval_evidence=approval_evidence,authorize=True)
            return self.get(local_id)

    def request_replenishment(self,local_id: str,*,custody_id: str,amount: Amount,fee_limits: FeeLimits,approval_evidence=None,authorize=False):
        with self._authorization(authorize):
            terms=self._terms(custody_id,amount,fee_limits,approval_evidence)
            operation=self._intent(local_id,'COLD_TO_HOT',terms)
            return self.engine.request_replenishment(operation,custody_id=terms['custody_id'],amount=amount,fee_limits=fee_limits,approval_evidence=approval_evidence,authorize=True)

    def claim_replenishment(self,local_id: str):
        original=self.get(local_id);self._gate(active=True)
        if original.kind!='COLD_TO_HOT':raise FinancialSafetyError(8011)
        return self.engine.claim_replenishment(original.operation_id)

    def import_replenishment(self,local_id: str,claim: OperationClaim,artifact,*,authorize=False):return self._perform(local_id,claim,'import_replenishment',artifact=artifact,authorize=authorize)
    def broadcast_replenishment(self,local_id: str,claim: OperationClaim,*,authorize=False):return self._perform(local_id,claim,'broadcast_replenishment',authorize=authorize)
    def recover_replenishment(self,local_id: str,*,authorize=False):
        original=self.get(local_id);self._gate(active=False)
        if original.kind!='COLD_TO_HOT':raise FinancialSafetyError(8011)
        return self.engine.recover_replenishment(original.operation_id,authorize=authorize)
