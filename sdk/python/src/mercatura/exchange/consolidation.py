# SPDX-License-Identifier: MIT
"""Bounded deposit consolidation previews; no reservation or financial execution."""
from dataclasses import dataclass,field
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate,FeeSize,checked_total,authorization_witness_size,authorization_cost
from mercatura.errors import CompatibilityError,FinancialSafetyError,ValidationError
from mercatura.rpc.models import freeze,hash_identifier
from mercatura.transactions.models import compact,MAX_RAW_BYTES
from .mercaweave import MercaWeaveOptimizer
from .models import identifier


@dataclass(frozen=True)
class ConsolidationPolicy:
    minimum_inputs: int=2
    maximum_inputs: int=100
    minimum_eligible_balance: Amount=Amount(0)
    minimum_output: Amount=Amount(1)
    interval_seconds: int=86400
    maximum_serialized_bytes: int=400000
    maximum_weight: int=400000
    maximum_verification_cost: int=16000
    automatic_sweeping: bool=field(default=False,init=False)

    def __post_init__(self):
        for value,minimum,maximum in ((self.minimum_inputs,2,1000),(self.maximum_inputs,2,1000),
                (self.interval_seconds,0,31536000),(self.maximum_serialized_bytes,1,MAX_RAW_BYTES),
                (self.maximum_weight,1,400000),(self.maximum_verification_cost,1,16000)):
            if type(value) is not int or not minimum<=value<=maximum:raise ValidationError(4005)
        if self.minimum_inputs>self.maximum_inputs:raise ValidationError(4005)
        if type(self.minimum_eligible_balance) is not Amount or type(self.minimum_output) is not Amount or not self.minimum_output.units:raise ValidationError(4005)


@dataclass(frozen=True)
class ConsolidationPreview:
    source_alias: str
    target_alias: str
    observed_tip: str
    destination: Address=field(repr=False)
    inputs: tuple=field(repr=False)
    input_total: Amount
    estimated_fee: Amount
    estimated_receive: Amount
    estimates: object=field(repr=False)
    financial_authorization: bool=field(default=False,init=False)
    reservation_created: bool=field(default=False,init=False)


def _metrics(values,group_for,destination):
    grouped=[group_for[(v['txid'],v['vout'])] for v in values if (v['txid'],v['vout']) in group_for]
    groups=len(set(grouped));pq=len(values)-len(grouped)
    # Reserve space for both recipient and Core change. Actual funding/signing must
    # independently verify bytes, weight, cost and full-byte fees before execution.
    output_size=8+len(compact(len(destination.script_pub_key)))+len(destination.script_pub_key)
    stripped=4+len(compact(len(values)))+41*len(values)+1+2*output_size+4
    serialized=stripped+2+authorization_witness_size(pq,groups,len(grouped))
    cost=authorization_cost(pq,groups,len(grouped));size=FeeSize(serialized,stripped,cost)
    return dict(pq_inputs=pq,mercaweave_inputs=len(grouped),authorization_groups=groups,
        estimated_signatures=pq+groups,estimated_serialized_bytes=serialized,
        estimated_weight=size.weight,estimated_verification_cost=cost,estimated_fee_size=size.effective,
        estimate_only=True,assumed_outputs=2,inventory_complete=True,globally_optimal=False)


class ConsolidationPlanner:
    """Read-only group-aware plans for explicitly selected registered wallets.

    Strict qualified inventory is limited to 1000 candidate UTXOs per observation;
    exceeding it fails closed rather than reporting a sampled balance as complete.
    Plans authorize no execution and never alter customer deposit accounting.
    """
    def __init__(self,registry,source_alias,target_alias,*,policy=None):
        self.registry=registry;self.source=identifier(source_alias);self.target=identifier(target_alias)
        self.policy=ConsolidationPolicy() if policy is None else policy
        if type(self.policy) is not ConsolidationPolicy:raise ValidationError(4005)
        registry.select('deposit',source_alias);registry.select('hot',target_alias)

    def preview(self,*,rate,fee_limits):
        if type(rate) is not FeeRate or type(fee_limits) is not FeeLimits:raise ValidationError(4005)
        if rate>fee_limits.maximum_rate:raise FinancialSafetyError(8007)
        exchange=self.registry.exchange
        self.registry.select('deposit',self.source);self.registry.select('hot',self.target)
        tip=hash_identifier(exchange.rpc.call('getbestblockhash'))
        binding,_,_=self.registry._binding(self.target)
        destination=Address.parse(binding['anchor'],exchange.identity.network)
        if destination.witness_version!=2:raise CompatibilityError(5001)
        target_health=self.registry.health(self.target)
        if not target_health.monitoring_ready or target_health.backup_status!='HASH_VERIFIED':raise FinancialSafetyError(8011)
        inventory=MercaWeaveOptimizer(self.registry,self.source).inventory()
        candidates=[];group_for={};seen=set();beneficial=set()
        for group in inventory:
            if group.scheme not in ('STANDARD_PQ','MERCAWEAVE'):raise CompatibilityError(5001)
            if group.scheme=='MERCAWEAVE' and (type(group.group_id) is not str or not group.group_id):raise FinancialSafetyError(8011)
            for item in group.inputs:
                value=dict(item);point=(hash_identifier(value['txid']),value['vout'])
                if point in seen or len(seen)>=1000:raise FinancialSafetyError(8005)
                seen.add(point);candidates.append(value)
                if group.scheme=='MERCAWEAVE':
                    group_for[point]=group.group_id
                    if len(group.inputs)>1 and group.estimated_authorization_bytes<5268*len(group.inputs):beneficial.add(group.group_id)
        if checked_total(Amount(v['units']) for v in candidates)<self.policy.minimum_eligible_balance:return None
        # Favor actually eligible economical groups, then small UTXOs. Preserve a
        # deterministic order; this is a bounded heuristic, not a global optimum.
        def order(value):
            group=group_for.get((value['txid'],value['vout']))
            return (0 if group in beneficial else 1,group if group in beneficial else '',value['units'],value['txid'],value['vout'])
        selected=[];estimates=None
        for value in sorted(candidates,key=order):
            if len(selected)>=self.policy.maximum_inputs:break
            proposed=selected+[value]
            if len({group_for[(v['txid'],v['vout'])] for v in proposed if (v['txid'],v['vout']) in group_for})>256:continue
            metrics=_metrics(proposed,group_for,destination)
            if (metrics['estimated_serialized_bytes']>self.policy.maximum_serialized_bytes
                    or metrics['estimated_weight']>self.policy.maximum_weight
                    or metrics['estimated_verification_cost']>self.policy.maximum_verification_cost):continue
            fee=rate.fee(metrics['estimated_fee_size'])
            if fee>fee_limits.maximum_fee:continue
            selected=proposed;estimates=metrics
        if hash_identifier(exchange.rpc.call('getbestblockhash'))!=tip:raise FinancialSafetyError(8016)
        if len(selected)<self.policy.minimum_inputs:return None
        total=checked_total(Amount(v['units']) for v in selected);fee=rate.fee(estimates['estimated_fee_size'])
        if total.units-fee.units<self.policy.minimum_output.units:return None
        estimates.update(available_candidate_count=len(candidates),selected_input_count=len(selected),
            change_script='registered Standard PQ anchor',network_fee_payer='exchange',
            customer_deposit_accounting_changed=False,selected_inputs_require_revalidation=True)
        return ConsolidationPreview(self.source,self.target,tip,destination,tuple(freeze(v) for v in selected),
            total,fee,total-fee,freeze(estimates))


__all__=['ConsolidationPolicy','ConsolidationPreview','ConsolidationPlanner']
