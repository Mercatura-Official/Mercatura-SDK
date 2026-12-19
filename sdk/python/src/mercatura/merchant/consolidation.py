# SPDX-License-Identifier: MIT
"""Merchant boundaries over SDK4 consolidation and SDK7 independent previews."""
from dataclasses import dataclass,field,asdict
import json
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError
from mercatura.exchange.consolidation import ConsolidationService,ConsolidationPreview,_metrics
from mercatura.exchange.models import canonical,identifier
from mercatura.rpc.models import freeze
from mercatura.wallet.group_consolidation import GroupConsolidationPlanner,GroupConsolidationPreview
from .storage import MerchantStore,_hash
from .treasury import _MerchantFinance


@dataclass(frozen=True)
class MerchantConsolidationPreview:
    merchant_id: str
    wallet_id: str
    target_wallet_id: str
    plan: ConsolidationPreview=field(repr=False)
    comparison: object
    financial_authorization: bool=field(default=False,init=False)
    reservation_created: bool=field(default=False,init=False)


class MerchantConsolidation(_MerchantFinance):
    """Existing SDK4 alone selects, reserves, signs, submits and reconciles."""
    purpose='consolidation'
    _registry_role='deposit'
    def __init__(self,merchants: MerchantStore,merchant: str,engine: ConsolidationService,*,configuration_id: str='default',authorize=False):
        if type(engine) is not ConsolidationService:raise ValidationError(4005)
        self.target_wallet=engine.target_accounting.alias
        super().__init__(merchants,merchant,engine)
        self.configuration=identifier(configuration_id)
        self._remember(self._name('config',self.configuration),dict(source_wallet=self.wallet_id,target_wallet=self.target_wallet,policy=asdict(engine.policy)),authorize=authorize)

    def _gate(self,*,active):
        super()._gate(active=active)
        with self.store._read() as db:binding=self.merchants._binding(db,self.merchant,self.target_wallet)
        registered=self.engine.registry.select('hot',self.target_wallet)
        source=canonical(dict(endpoint=self.engine.registry.exchange._endpoint,wallet=registered['wallet'],anchor=registered['anchor']))
        if (binding['mode']!='RPC_BACKED' or 'monitor' not in binding['capabilities']
                or binding['source_identity']!=source):raise FinancialSafetyError(8011)
        address=Address.parse(registered['anchor'],self.network)
        with self.store._read() as db:
            if db.execute('SELECT 1 FROM m_addresses WHERE genesis=? AND script=?',(self.network.genesis_hash,address.script_pub_key.hex())).fetchone():raise FinancialSafetyError(8011)

    def preview(self,*,rate: FeeRate,fee_limits: FeeLimits) -> MerchantConsolidationPreview|None:
        self._gate(active=True)
        plan=self.engine.planner.preview(rate=rate,fee_limits=fee_limits)
        if plan is None:return None
        # Reuse SDK4's same-count Standard PQ baseline. This is a hypothetical
        # comparison, never a conversion of live coins or a promise of savings.
        baseline=_metrics([dict(v) for v in plan.inputs],{},plan.destination)
        standard_fee=rate.fee(baseline['estimated_fee_size'])
        comparison=freeze(dict(grouped=dict(plan.estimates),same_count_standard=baseline,
            standard_fee_base_units=str(standard_fee.units),grouped_fee_base_units=str(plan.estimated_fee.units),
            saved_fee_base_units=str(standard_fee.units-plan.estimated_fee.units),
            saved_serialized_bytes=baseline['estimated_serialized_bytes']-plan.estimates['estimated_serialized_bytes'],
            hypothetical_standard_baseline=True,eligibility_dependent=True,globally_optimal=False))
        return MerchantConsolidationPreview(self.merchant,self.wallet_id,self.target_wallet,plan,comparison)

    def authorize(self,local_id: str,*,preview: MerchantConsolidationPreview,fee_limits: FeeLimits,approval_evidence=None,authorize=False):
        with self._authorization(authorize):
            if (type(preview) is not MerchantConsolidationPreview or preview.merchant_id!=self.merchant
                    or preview.wallet_id!=self.wallet_id or preview.target_wallet_id!=self.target_wallet
                    or type(fee_limits) is not FeeLimits):raise FinancialSafetyError(8011)
            plan=preview.plan
            terms=dict(target_wallet=self.target_wallet,destination=plan.destination.text,inputs=[dict(v) for v in plan.inputs],
                input_total_base_units=str(plan.input_total.units),observed_tip=plan.observed_tip,
                maximum_fee_base_units=str(fee_limits.maximum_fee.units),maximum_rate=[fee_limits.maximum_rate.numerator,fee_limits.maximum_rate.denominator],
                approval_digest=_hash(approval_evidence))
            operation=self._intent(local_id,'CONSOLIDATION',terms)
            if self.store.withdrawal(self.instance,operation) is None:self.engine.authorize(operation,preview=plan,fee_limits=fee_limits,approval_evidence=approval_evidence,authorize=True)
            return self.get(local_id)


class IndependentMerchantConsolidation:
    """Scoped SDK7 quote adapter, with no signing, reservation or submission API.

    An independently authorized SDK7 signer may consume the original funding
    preview. No merchant monitoring capability is promoted into spending rights.
    """
    def __init__(self,merchants: MerchantStore,merchant: str,planner: GroupConsolidationPlanner,*,
            allowed_destinations: tuple[Address,...],configuration_id: str='default',authorize=False):
        if type(merchants) is not MerchantStore or type(planner) is not GroupConsolidationPlanner:raise ValidationError(4005)
        identifier(merchant);identifier(configuration_id)
        self.merchants=merchants;self.merchant=merchant;self.planner=planner;self.store=merchants.store
        identity=planner.database.identity;self.wallet_id=identity.wallet_id
        binding=merchants.wallet(merchant,self.wallet_id)
        if (identity.network!=merchants.identity.network or binding['mode'] not in ('PRIVATE','WATCH_ONLY','OFFLINE_SIGNER')
                or binding['source_identity']!=self.wallet_id or 'monitor' not in binding['capabilities']):raise CompatibilityError(5001)
        if (type(allowed_destinations) is not tuple or not 1<=len(allowed_destinations)<=1000
                or any(type(a) is not Address or a.network!=identity.network for a in allowed_destinations)
                or len(set(allowed_destinations))!=len(allowed_destinations)):raise ValidationError(4005)
        self.allowed=allowed_destinations
        name='merchant-independent-consolidation-'+_hash([merchants.instance,merchant,self.wallet_id,configuration_id])
        config=canonical(dict(wallet=self.wallet_id,destinations=[a.text for a in self.allowed],policy=asdict(planner.policy),
            selection=asdict(planner.selection_policy),resources=asdict(planner.resources)))
        with self.store._atomic() as db:
            prior=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(merchants.instance,merchant,name)).fetchone()
            if prior is not None:
                if prior!=(config,):raise FinancialSafetyError(8018)
            else:
                if authorize is not True:raise FinancialSafetyError(8001)
                merchants._merchant(db,merchant,active=True)
                db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,0,?)',(merchants.instance,merchant,name,config))

    def preview(self,destination: Address,*,rate: FeeRate,limits: FeeLimits,explicit_inputs: tuple[OutPoint,...]|None=None) -> GroupConsolidationPreview:
        if type(destination) is not Address or destination not in self.allowed:raise FinancialSafetyError(8001)
        with self.store._read() as db:
            self.merchants._merchant(db,self.merchant,active=True)
            # An internal receipt must not be mistaken for a fresh customer payment.
            if db.execute('SELECT 1 FROM m_addresses WHERE genesis=? AND script=?',(self.merchants.identity.network.genesis_hash,destination.script_pub_key.hex())).fetchone():raise FinancialSafetyError(8011)
        return self.planner.preview(destination,rate=rate,limits=limits,explicit_inputs=explicit_inputs)
