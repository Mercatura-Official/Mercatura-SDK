# SPDX-License-Identifier: MIT
"""Bounded previews and explicitly authorized Core-backed deposit consolidation."""
from dataclasses import dataclass,field
import hashlib
import json
import time
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate,FeeSize,checked_total,authorization_witness_size,authorization_cost
from mercatura.blockchain.utxo import UTXOClient,OutPoint,UTXOState
from mercatura.errors import CompatibilityError,FinancialSafetyError,ValidationError,ExecutionState
from mercatura.rpc.models import freeze,hash_identifier,field_value
from mercatura.transactions.models import compact,MAX_RAW_BYTES
from .mercaweave import MercaWeaveOptimizer
from .models import identifier,canonical,network_scope
from .withdrawals import WithdrawalService
from .accounting import AccountingService
from .selection import measure_authorization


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
    automatic_sweeping: bool=False

    def __post_init__(self):
        for value,minimum,maximum in ((self.minimum_inputs,2,1000),(self.maximum_inputs,2,1000),
                (self.interval_seconds,0,31536000),(self.maximum_serialized_bytes,1,MAX_RAW_BYTES),
                (self.maximum_weight,1,400000),(self.maximum_verification_cost,1,16000)):
            if type(value) is not int or not minimum<=value<=maximum:raise ValidationError(4005)
        if self.minimum_inputs>self.maximum_inputs:raise ValidationError(4005)
        if type(self.automatic_sweeping) is not bool:raise ValidationError(4005)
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
            if group.candidate_view_complete is not True:raise FinancialSafetyError(8011)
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


class ConsolidationService(WithdrawalService):
    """Explicit internal transfers using the common durable transaction lifecycle.

    Inputs are fixed by the authorized plan. The recipient receives input total
    minus the authorized fee ceiling; any unused fee budget returns to the source
    anchor as verified change. Customer deposit credit records are never rewritten.
    Scheduled runs require explicit automation policy and a one-time durable claim.
    Automatic sweeping remains disabled by default.
    """
    _wallet_role='deposit'
    _operation_purpose='CONSOLIDATION'

    def __init__(self,registry,*,accounting,target_accounting,policy=None,limits=None,approval_policy=None):
        if type(target_accounting) is not AccountingService or target_accounting.registry is not registry:raise ValidationError(4005)
        super().__init__(registry,accounting=accounting,limits=limits,approval_policy=approval_policy)
        self.target_accounting=target_accounting
        self.planner=ConsolidationPlanner(registry,accounting.alias,target_accounting.alias,policy=policy)
        self.policy=self.planner.policy

    def _spending_ready(self,alias,mercaweave):
        binding,_,_=self.registry._binding(alias)
        health=self.registry.health(alias,mercaweave=mercaweave)
        return (binding['custody']=='online_signer' and health.monitoring_ready
            and health.core_signer_ready and health.backup_status=='HASH_VERIFIED')

    def _wallet(self,row,*,spending=True):
        approved=row['approved']
        if (approved.get('purpose')!='CONSOLIDATION' or approved.get('wallet_alias')!=self.accounting.alias
                or approved.get('target_alias')!=self.target_accounting.alias):raise FinancialSafetyError(8009)
        if spending and row.get('state') not in (None,'AUTHORIZED') and approved.get('scheduled') and int(time.time())<approved['not_before']:raise FinancialSafetyError(8001)
        return super()._wallet(row,spending=spending)

    def _fresh_inputs(self,values):
        _,_,candidates,complete=MercaWeaveOptimizer(self.registry,self.accounting.alias)._snapshot()
        if complete is not True:raise FinancialSafetyError(8011)
        by_point={(v['txid'],v['vout']):v for v in candidates}
        result=[dict(v) for v in values]
        if len({(v['txid'],v['vout']) for v in result})!=len(result):raise FinancialSafetyError(8005)
        if any(by_point.get((v['txid'],v['vout']))!=v for v in result):raise FinancialSafetyError(8008)
        return result

    def authorize(self,operation_id,*,preview,fee_limits,approval_evidence=None,not_before=None,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id)
        if type(preview) is not ConsolidationPreview or type(fee_limits) is not FeeLimits:raise ValidationError(4005)
        if preview.source_alias!=self.accounting.alias or preview.target_alias!=self.target_accounting.alias:raise CompatibilityError(5001)
        if not self.policy.minimum_inputs<=len(preview.inputs)<=self.policy.maximum_inputs:raise FinancialSafetyError(8007)
        if hash_identifier(self.exchange.rpc.call('getbestblockhash'))!=preview.observed_tip:raise FinancialSafetyError(8016)
        values=self._fresh_inputs(preview.inputs);total=checked_total(Amount(v['units']) for v in values)
        if total!=preview.input_total or total.units-fee_limits.maximum_fee.units<self.policy.minimum_output.units:raise FinancialSafetyError(8007)
        amount=total-fee_limits.maximum_fee
        if amount>self.limits.maximum_transaction or total>self.limits.maximum_pending:raise FinancialSafetyError(8007)
        source=self.registry.select('deposit',self.accounting.alias)
        target=self.registry.select('hot',self.target_accounting.alias)
        destination=Address.parse(target['anchor'],self.exchange.identity.network)
        if destination!=preview.destination:raise CompatibilityError(5001)
        if self.target_accounting.alias!=self.accounting.alias:self.target_accounting.require_ready()
        approved=dict(purpose='CONSOLIDATION',genesis=destination.network.genesis_hash,node=self.exchange.node_id,
            wallet_alias=self.accounting.alias,target_alias=self.target_accounting.alias,destination=destination.text,
            script=destination.script_pub_key.hex(),units=amount.units,maximum_network_fee=fee_limits.maximum_fee.units,
            maximum_rate=[fee_limits.maximum_rate.numerator,fee_limits.maximum_rate.denominator],scope=network_scope(destination.network),
            change=source['anchor'],customer_charge=0,policy=self._approval_id,consolidation_inputs=values,
            consolidation_limits=dict(maximum_serialized_bytes=self.policy.maximum_serialized_bytes,maximum_weight=self.policy.maximum_weight,
                maximum_verification_cost=self.policy.maximum_verification_cost))
        if not_before is not None:
            if type(not_before) is not int or not 0<=not_before<2**63:raise ValidationError(4005)
            last=self.store.consolidation_deadline(self.instance,self.accounting.alias)
            deadline=max(not_before,0 if last is None else last+self.policy.interval_seconds)
            if deadline>=2**63:raise FinancialSafetyError(8007)
            approved.update(scheduled=True,not_before=deadline,schedule_interval_seconds=self.policy.interval_seconds)
        evidence=canonical(approval_evidence);approvers=self.approval.approvers(freeze(approved),freeze(json.loads(evidence)))
        if type(approvers) is not tuple or not self._minimum_approvers<=len(approvers)<=16 or len(set(approvers))!=len(approvers):raise FinancialSafetyError(8001)
        for approver in approvers:identifier(approver)
        approved.update(approvers=sorted(approvers),evidence_digest=hashlib.sha256(evidence.encode()).hexdigest())
        self._wallet(dict(operation_id=operation_id,approved=approved,inputs=values))
        if self.exchange.rpc.call('getbestblockhash')!=preview.observed_tip:raise FinancialSafetyError(8016)
        self.store.protect_internal_destination(self.instance,self.target_accounting.alias,destination)
        return self._view(self.store.authorize_internal_transfer(self.instance,operation_id,approved))

    def claim(self,operation_id):
        row=self.store.withdrawal(self.instance,identifier(operation_id))
        if row is None:raise FinancialSafetyError(8009)
        if row['approved'].get('scheduled') and int(time.time())<row['approved']['not_before']:raise FinancialSafetyError(8001)
        return super().claim(operation_id)

    def due(self,*,limit=64):
        return self.store.due_consolidations(self.instance,self.accounting.alias,int(time.time()),limit)

    def run_scheduled(self,operation_id,*,rate,authorize=False):
        if (authorize is not True or not self.policy.automatic_sweeping
                or not getattr(getattr(self.exchange,'policy',None),'automatic_sweeping',False)):raise FinancialSafetyError(8001)
        row=self.store.withdrawal(self.instance,identifier(operation_id))
        if row is None or not row['approved'].get('scheduled') or row['state']!='AUTHORIZED':raise FinancialSafetyError(8009)
        if type(rate) is not FeeRate or rate>self._fees(row).maximum_rate:raise FinancialSafetyError(8007)
        # One durable claim per already-approved operation. Restart never resumes
        # these mutation steps automatically; operator reconciliation is mandatory.
        claim=self.claim(operation_id)
        try:
            self.reserve(claim);self.construct(claim);self.fund(claim,rate=rate,authorize=True)
            self.sign(claim,authorize=True);self.validate(claim)
            return self.broadcast(claim,authorize=True)
        except Exception:self.store.hold_withdrawal(self.instance,claim);raise

    def reserve(self,claim):
        row=self._row(claim,('CLAIMED',));self._wallet(row)
        values=self._fresh_inputs(row['approved']['consolidation_inputs'])
        required=row['approved']['units']+row['approved']['maximum_network_fee']
        if sum(v['units'] for v in values)!=required:raise FinancialSafetyError(8006)
        return self._view(self.store.reserve_withdrawal(self.instance,claim,values,required,self.limits.maximum_pending.units))

    def _verify(self,row,transaction,change_position):
        if row['approved'].get('purpose')!='CONSOLIDATION' or row['approved']['target_alias']!=self.target_accounting.alias:raise FinancialSafetyError(8009)
        expected={(v['txid'],v['vout'],v['units'],v['script']) for v in row['approved']['consolidation_inputs']}
        if {(v['txid'],v['vout'],v['units'],v['script']) for v in row['inputs']}!=expected:raise FinancialSafetyError(8006)
        return super()._verify(row,transaction,change_position)

    def _signed_limits(self,row,transaction):
        measured=measure_authorization(transaction,{(v['txid'],v['vout']):v['script'] for v in row['inputs']})
        limits=row['approved']['consolidation_limits']
        if (measured['serialized_bytes']>limits['maximum_serialized_bytes'] or transaction.metrics.weight>limits['maximum_weight']
                or measured['verification_cost']>limits['maximum_verification_cost']):raise FinancialSafetyError(8007)

    def validate(self,claim):
        row=self._row(claim,('SIGNED',));tx=self._wallet(row)
        self._signed_limits(row,tx.decode(row['raw']))
        return super().validate(claim)

    def _observe_target(self,claim):
        row=self._row(claim,('SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED'))
        if self.accounting.alias==self.target_accounting.alias:return
        tip,height,client=self.target_accounting.monitor._accounting()
        value=client.rpc.call('gettransaction',[row['txid']]);transaction=client._operations.decode(field_value(value,'hex',str))
        if value.get('txid')!=row['txid'] or transaction.raw!=row['raw'] or transaction.wtxid.value!=row['wtxid']:raise FinancialSafetyError(8008)
        mapping=self._verify(row,transaction,row['change_position'])
        count=field_value(value,'confirmations',int)
        if count<0 or value.get('walletconflicts')!=[]:raise FinancialSafetyError(8008)
        block=None
        if count:
            block=hash_identifier(value.get('blockhash'));header=client.rpc.call('getblockheader',[block])
            block_height=field_value(header,'height',int)
            if (header.get('hash')!=block or header.get('confirmations')!=count or height-block_height+1!=count
                    or client.rpc.call('getblockhash',[block_height])!=block):raise FinancialSafetyError(8008)
        else:
            # Use the existing qualified gettxout path. A positive unspent mempool
            # output proves this exact recipient; UNKNOWN is never proof of absence.
            recipient=mapping[0];utxo=UTXOClient(client.rpc).lookup(OutPoint(row['txid'],recipient['vout']))
            if (utxo.state!=UTXOState.UNSPENT or utxo.confirmations!=0 or utxo.coinbase is not False
                    or utxo.best_block_hash!=tip or utxo.amount!=Amount(recipient['units'])
                    or utxo.script_pub_key.raw!=bytes.fromhex(recipient['script'])):raise FinancialSafetyError(8008)
        if client.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8016)
        recipient=mapping[0]
        self.store.observe_internal_receipt(self.instance,claim,row['txid'],dict(
            units=recipient['units'],script=recipient['script'],vout=recipient['vout'],confirmations=count,
            status='CONFIRMED' if count else 'UNCONFIRMED',active_chain=bool(count),block_hash=block))

    def _receipt_or_hold(self,claim):
        try:self._observe_target(claim)
        except Exception:
            try:
                try:self.store.hold_withdrawal(self.instance,claim)
                finally:self.store.record_accounting_report(self.instance,self.target_accounting.alias,
                    dict(status='RECONCILIATION_REQUIRED',reasons=['internal_transfer_receipt_unavailable']))
            finally:
                # Storage failure or a concurrent claim rotation must not expose
                # a read-only/NOT_SUBMITTED error after the original send succeeded.
                raise FinancialSafetyError(8008,execution_state=ExecutionState.AMBIGUOUS,
                    reconciliation_required=True,financially_sensitive=True) from None

    def broadcast(self,claim,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self._row(claim,('VALIDATED',));tx=self._wallet(row)
        self._signed_limits(row,tx.decode(row['raw']))
        result=super().broadcast(claim,authorize=True)
        self._receipt_or_hold(claim)
        return result

    def reconcile(self,claim):
        result=super().reconcile(claim)
        if result.state in ('SUBMITTED','CONFIRMED'):self._receipt_or_hold(claim)
        return result


__all__=['ConsolidationPolicy','ConsolidationPreview','ConsolidationPlanner','ConsolidationService']
