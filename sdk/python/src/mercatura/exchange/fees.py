# SPDX-License-Identifier: MIT
"""Exact allocation used by batches; payout and service charges remain separate."""
from dataclasses import dataclass
from mercatura.amounts import Amount,FeeRate,FeeSize,FeeLimits,checked_total
from mercatura.errors import ValidationError,FinancialSafetyError
from .models import identifier


def proportional_allocation(total,weights):
    if type(total) is not Amount or type(weights) is not dict or not 1<=len(weights)<=1000:raise ValidationError(4005)
    for operation,amount in weights.items():
        identifier(operation)
        if type(amount) is not Amount or amount.units==0:raise ValidationError(4005)
    denominator=checked_total(weights.values()).units
    floors={operation:total.units*amount.units//denominator for operation,amount in weights.items()}
    remainders=sorted(weights,key=lambda operation:(-(total.units*weights[operation].units%denominator),operation))
    for operation in remainders[:total.units-sum(floors.values())]:floors[operation]+=1
    return {operation:Amount(floors[operation]) for operation in sorted(floors)}


@dataclass(frozen=True)
class FeePolicy:
    payer: str='exchange'
    allocation: str='proportional'
    fixed_charge: Amount=Amount(0)
    def __post_init__(self):
        if type(self.payer) is not str or type(self.allocation) is not str or self.payer not in ('exchange','customer') or self.allocation not in ('equal','proportional') or type(self.fixed_charge) is not Amount:raise ValidationError(4005)
    def to_dict(self):return dict(payer=self.payer,allocation=self.allocation,fixed_charge_units=self.fixed_charge.units,deduct_from_payout=False)


def approved_fee_policy(approved):
    value=approved.get('fee_policy')
    if value is None:return FeePolicy(fixed_charge=Amount(approved.get('customer_charge',0)))
    if value.get('deduct_from_payout') is not False:raise FinancialSafetyError(8006)
    policy=FeePolicy(value['payer'],value['allocation'],Amount(value['fixed_charge_units']))
    if policy.fixed_charge.units!=approved.get('customer_charge',0):raise FinancialSafetyError(8006)
    return policy


def allocate_network_fee(total,members,method='proportional'):
    if method not in ('equal','proportional') or type(members) not in (tuple,list):raise ValidationError(4005)
    weights={m['operation_id']:Amount(1 if method=='equal' else m['units']) for m in members}
    if len(weights)!=len(members):raise ValidationError(4005)
    return proportional_allocation(total,weights)


def customer_debit_limit(amount,maximum_network_fee,policy):
    if type(amount) is not Amount or type(maximum_network_fee) is not Amount or type(policy) is not FeePolicy:raise ValidationError(4005)
    return amount+policy.fixed_charge+(maximum_network_fee if policy.payer=='customer' else Amount(0))


def charge_summary(withdrawal,financial,*,estimated_fee=None):
    approved=withdrawal['approved'];policy=approved_fee_policy(approved)
    if financial['kind']!='WITHDRAWAL':raise ValidationError(4005)
    actual=None if financial['txid'] is None else financial['network_fee']
    if actual is not None and Amount(actual).units>approved['maximum_network_fee']:raise FinancialSafetyError(8007)
    charged=None if actual is None else (actual if policy.payer=='customer' else 0)
    payout=approved['units'];fixed=policy.fixed_charge.units
    return dict(operation_id=withdrawal['operation_id'],state=financial['state'],payer=policy.payer,allocation=policy.allocation,
        payout_units=payout,service_charge_units=fixed,estimated_network_fee_units=estimated_fee,
        actual_network_fee_units=actual,customer_network_fee_units=charged,
        maximum_customer_debit_units=customer_debit_limit(Amount(payout),Amount(approved['maximum_network_fee']),policy).units,
        total_customer_debit_units=None if charged is None or financial['state']=='RECONCILIATION_REQUIRED' else payout+fixed+charged,
        reconciliation_required=financial['state']=='RECONCILIATION_REQUIRED',deduct_from_payout=False)


@dataclass(frozen=True)
class FeeQuote:
    available: bool
    rate: FeeRate | None
    minimum_relay_rate: FeeRate
    serialized_bytes: int
    verification_cost: int
    fee_size: int
    network_fee: Amount | None
    source: str


@dataclass(frozen=True)
class FeeMeasurement:
    serialized_bytes: int
    authorization_witness_bytes: int
    verification_cost: int
    fee_size: int
    network_fee: Amount
    signatures: int
    authorization_groups: int
    source: str='Core-validated signed candidate; fee encoded, not proof of payment'


class FeeManager:
    def __init__(self,rpc):self.rpc=rpc
    def quote(self,serialized_bytes,verification_cost,*,limits,confirmation_target=6,rate=None):
        if (type(serialized_bytes) is not int or not 1<=serialized_bytes<=8*1024*1024
                or type(verification_cost) is not int or not 0<=verification_cost<=16000
                or type(limits) is not FeeLimits or type(confirmation_target) is not int or not 1<=confirmation_target<=1008
                or rate is not None and type(rate) is not FeeRate):raise ValidationError(4005)
        tip=self.rpc.call('getbestblockhash')
        relay=self.rpc.call('getnetworkinfo');mempool=self.rpc.call('getmempoolinfo')
        minimum=max(FeeRate(Amount.from_rpc(relay.get('relayfee')).units,1000),FeeRate(Amount.from_rpc(mempool.get('mempoolminfee')).units,1000))
        source='explicit rate'
        if rate is None:
            result=self.rpc.call('estimatesmartfee',[confirmation_target,'CONSERVATIVE'])
            rate=None if 'feerate' not in result else max(FeeRate(Amount.from_rpc(result['feerate']).units,1000),minimum)
            source='Core estimate; relay/mempool minimum applied' if rate is not None else 'Core estimate unavailable; no automatic fallback'
        elif rate<minimum:raise FinancialSafetyError(8007)
        size=FeeSize(serialized_bytes,serialized_bytes,sigop_cost=verification_cost).effective
        fee=None if rate is None else rate.fee(size)
        if rate is not None:
            if rate>limits.maximum_rate:raise FinancialSafetyError(8007)
            limits.validate(fee,size)
        if self.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8016)
        return FeeQuote(rate is not None,rate,minimum,serialized_bytes,verification_cost,size,fee,source)

    def measure_signed(self,client,raw,*,limits):
        from .selection import measure_authorization
        left=client.rpc.endpoint;right=self.rpc.endpoint
        if left.network!=right.network or (left.host,left.port,left.scheme)!=(right.host,right.port,right.scheme):raise FinancialSafetyError(8006)
        transaction=client.decode(raw)
        if not 1<=len(transaction.inputs)<=1000 or not 1<=len(transaction.outputs)<=1000:raise ValidationError(4005)
        prevouts=client.spent_outputs(transaction)
        measured=measure_authorization(transaction,{(p.outpoint.txid,p.outpoint.index):p.script.hex() for p in prevouts})
        acceptance=client.test_acceptance(raw,limits=limits)
        if acceptance['allowed'] is not True:raise FinancialSafetyError(8013)
        return FeeMeasurement(transaction.metrics.serialized,measured['authorization_witness_bytes'],measured['verification_cost'],
            acceptance['fee_size'],Amount.from_rpc(acceptance['fees']['base']),measured['signatures'],measured['authorization_groups'])


def compare_fee_outcomes(standard,grouped):
    if type(standard) not in (FeeQuote,FeeMeasurement) or type(grouped) is not type(standard):raise ValidationError(4005)
    if standard.network_fee is None or grouped.network_fee is None:raise FinancialSafetyError(8008)
    return dict(scope='estimated' if type(standard) is FeeQuote else 'measured Core-validated signed candidates',
        serialized_byte_savings=standard.serialized_bytes-grouped.serialized_bytes,
        verification_cost_savings=standard.verification_cost-grouped.verification_cost,
        network_fee_savings_units=standard.network_fee.units-grouped.network_fee.units,
        guaranteed_future_savings=False)
