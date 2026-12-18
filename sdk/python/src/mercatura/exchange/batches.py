# SPDX-License-Identifier: MIT
"""Explicit scheduling and membership over the common withdrawal safety path."""
from dataclasses import dataclass,asdict
import hashlib
import time
from mercatura.amounts import Amount,FeeLimits,FeeRate,checked_total
from mercatura.blockchain.utxo import UTXOClient
from mercatura.errors import FinancialSafetyError,ValidationError,ResourceError
from mercatura.rpc.models import freeze
from mercatura.transactions.models import compact
from mercatura.transactions.models import MAX_RAW_BYTES
from .models import identifier,canonical
from .withdrawals import WithdrawalService
from .selection import economical_inputs,measure_authorization
from .fees import approved_fee_policy


@dataclass(frozen=True)
class BatchPolicy:
    maximum_size: int=64
    interval_seconds: int=60
    maximum_serialized_bytes: int=400000
    maximum_verification_cost: int=16000
    maximum_weight: int=400000
    def __post_init__(self):
        for value,minimum,maximum in ((self.maximum_size,1,500),(self.interval_seconds,0,3600),
                (self.maximum_serialized_bytes,1,MAX_RAW_BYTES),(self.maximum_verification_cost,1,16000),(self.maximum_weight,1,400000)):
            if type(value) is not int or not minimum<=value<=maximum:raise ValidationError(4005)


class BatchWithdrawalService(WithdrawalService):
    def __init__(self,registry,*,accounting,policy=None,limits=None,approval_policy=None):
        super().__init__(registry,accounting=accounting,limits=limits,approval_policy=approval_policy)
        self.policy=BatchPolicy() if policy is None else policy
        if type(self.policy) is not BatchPolicy:raise ValidationError(4005)
        self.store.bind_batch_policy(self.instance,asdict(self.policy))

    def _wallet(self,row,*,spending=True):
        if spending:self.store.bind_batch_policy(self.instance,asdict(self.policy))
        return super()._wallet(row,spending=spending)

    def reconfigure(self,policy,*,operation_id,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id)
        if type(policy) is not BatchPolicy:raise ValidationError(4005)
        self.store.revise_batch_policy(self.instance,self.exchange.node_id,operation_id,asdict(self.policy),asdict(policy))
        self.policy=policy

    def enqueue(self,operation_id,*,urgent=False,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id)
        if type(urgent) is not bool:raise ValidationError(4005)
        self.store.enqueue_batch(self.instance,operation_id,int(urgent))

    def preview(self,*,now=None,maximum_size=None):
        now=int(time.time()) if now is None else now
        size=self.policy.maximum_size if maximum_size is None else maximum_size
        if type(now) is not int or now<0 or type(size) is not int or not 1<=size<=self.policy.maximum_size:raise ValidationError(4005)
        values=self.store.queued_batches(self.instance,self.accounting.alias)
        if not values:return ()
        if not any(v['priority']==1 for v in values) and now-min(v['created'] for v in values)<self.policy.interval_seconds:return ()
        ids=tuple(v['operation_id'] for v in values)
        return tuple(ids[start:start+size] for start in range(0,len(ids),size))

    def authorize_batch(self,batch_id,operation_ids,*,fee_limits,approval_evidence=None,authorize=False):
        if authorize is not True or not self.exchange.policy.enable_batching:raise FinancialSafetyError(8001)
        identifier(batch_id)
        if (type(operation_ids) is not tuple or not 1<=len(operation_ids)<=self.policy.maximum_size
                or len(set(operation_ids))!=len(operation_ids) or batch_id in operation_ids or type(fee_limits) is not FeeLimits):raise ValidationError(4005)
        members=[];digests={}
        for operation in operation_ids:
            identifier(operation);row=self.store.withdrawal(self.instance,operation)
            if row is None or 'members' in row['approved']:raise FinancialSafetyError(8009)
            value=row['approved']
            if value['wallet_alias']!=self.accounting.alias or value['node']!=self.exchange.node_id:raise FinancialSafetyError(8009)
            digest=hashlib.sha256(canonical(value).encode()).hexdigest();digests[operation]=digest
            members.append(dict(operation_id=operation,units=value['units'],destination=value['destination'],script=value['script'],
                maximum_network_fee=value['maximum_network_fee'],maximum_rate=value['maximum_rate'],approval_digest=digest,fee_policy=approved_fee_policy(value).to_dict()))
        amount=checked_total(Amount(m['units']) for m in members)
        if amount>self.limits.maximum_transaction or amount+fee_limits.maximum_fee>self.limits.maximum_pending:raise FinancialSafetyError(8007)
        if fee_limits.maximum_fee>checked_total(Amount(m['maximum_network_fee']) for m in members):raise FinancialSafetyError(8007)
        if any(fee_limits.maximum_rate>FeeRate(*m['maximum_rate']) for m in members):raise FinancialSafetyError(8007)
        methods={m['fee_policy']['allocation'] for m in members}
        if len(methods)!=1:raise FinancialSafetyError(8009)
        method=next(iter(methods));payers={m['fee_policy']['payer'] for m in members}
        first=self.store.withdrawal(self.instance,operation_ids[0])['approved']
        details=dict(genesis=first['genesis'],node=first['node'],wallet_alias=first['wallet_alias'],units=amount.units,
            maximum_network_fee=fee_limits.maximum_fee.units,members=list(operation_ids))
        approved=dict(details,scope=first['scope'],change=first['change'],members=members,fee_payer=next(iter(payers)) if len(payers)==1 else 'mixed',fee_allocation=method,
            maximum_rate=[fee_limits.maximum_rate.numerator,fee_limits.maximum_rate.denominator],policy=self._approval_id)
        if any(self.store.withdrawal(self.instance,op)['approved']['change']!=first['change'] for op in operation_ids):raise FinancialSafetyError(8009)
        prior=self.store.withdrawal(self.instance,batch_id)
        if prior is not None and 'fee_allocation' not in prior['approved']:
            if method!='proportional' or payers!={'exchange'}:raise FinancialSafetyError(8009)
            approved.pop('fee_allocation')
            for member in members:member.pop('fee_policy')
        payload=canonical(approval_evidence)
        import json
        approvers=self.approval.approvers(freeze(approved),freeze(json.loads(payload)))
        if type(approvers) is not tuple or not self._minimum_approvers<=len(approvers)<=16 or len(set(approvers))!=len(approvers):raise FinancialSafetyError(8001)
        for value in approvers:identifier(value)
        approved.update(approvers=sorted(approvers),evidence_digest=hashlib.sha256(payload.encode()).hexdigest())
        self._wallet(dict(operation_id=None,approved=approved,inputs=None))
        return self._view(self.store.create_batch(self.instance,batch_id,first['wallet_alias'],details,approved,digests))

    def reserve(self,claim):
        row=self._row(claim,('CLAIMED',))
        if 'members' not in row['approved']:return super().reserve(claim)
        tx=self._wallet(row)
        values=UTXOClient(tx.rpc).wallet_candidates(minimum_confirmations=1,maximum_outputs=1000,eligible_only=True).outputs
        candidates=[dict(txid=u.outpoint.txid,vout=u.outpoint.index,units=u.amount.units,script=u.script_pub_key.raw.hex()) for u in values]
        candidates=self.store.unreserved_candidates(row['approved']['genesis'],candidates)
        required=row['approved']['units']+row['approved']['maximum_network_fee']
        wallet=self.registry.root.for_wallet(tx.rpc.endpoint.wallet)
        selected,report=economical_inputs(self.registry,wallet,candidates,required)
        output_count=len(row['approved']['members'])+1
        stripped=8+len(compact(len(selected)))+len(compact(output_count))+43*output_count+41*len(selected)
        estimated=stripped+2+report['estimated_input_bytes']-41*len(selected)
        weight=3*stripped+estimated
        if (estimated>self.policy.maximum_serialized_bytes or weight>self.policy.maximum_weight
                or report['estimated_verification_cost']>self.policy.maximum_verification_cost):raise ResourceError(9008)
        report.update(estimated_serialized_upper_bound=estimated,estimated_weight_upper_bound=weight,recipient_count=len(row['approved']['members']))
        result=self.store.reserve_withdrawal(self.instance,claim,selected,required,self.limits.maximum_pending.units)
        self.store.record_batch_selection(self.instance,claim.operation_id,dict(estimated=report))
        return self._view(result)

    def validate(self,claim):
        row=self._row(claim,('SIGNED',));tx=self._wallet(row)
        self._signed_limits(row,tx.decode(row['raw']))
        return super().validate(claim)

    def _signed_limits(self,row,transaction):
        measured=measure_authorization(transaction,{(i['txid'],i['vout']):i['script'] for i in row['inputs']})
        measured['conventional_weight']=transaction.metrics.weight
        if (measured['serialized_bytes']>self.policy.maximum_serialized_bytes or measured['conventional_weight']>self.policy.maximum_weight
                or measured['verification_cost']>self.policy.maximum_verification_cost):raise ResourceError(9008)
        evidence=self.store.batch_selection(self.instance,row['operation_id']) or {}
        self.store.record_batch_selection(self.instance,row['operation_id'],dict(evidence,actual=measured,actual_fee_units=row['fee']))

    def broadcast(self,claim,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self._row(claim,('VALIDATED',));tx=self._wallet(row)
        self._signed_limits(row,tx.decode(row['raw']))
        return super().broadcast(claim,authorize=True)

    def members(self,batch_id):
        identifier(batch_id)
        return tuple(self._view(row) for row in self.store.batch_member_rows(self.instance,batch_id))
