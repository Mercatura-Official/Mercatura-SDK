# SPDX-License-Identifier: MIT
"""Independent ordered Standard PQ spending containers; no private-key or RPC use."""
from dataclasses import dataclass
from mercatura.amounts import FeeSize,authorization_witness_size,authorization_cost
from mercatura.errors import ValidationError,ResourceError,FinancialSafetyError
from mercatura.network import NetworkParameters
from .models import Transaction,TransactionInput,TransactionOutput
from .ordered import ordered_unsigned
from .wire import decode_transaction


@dataclass(frozen=True)
class TransactionResources:
    maximum_bytes: int=400000
    maximum_weight: int=400000
    maximum_verification_cost: int=16000
    maximum_inputs: int=1000
    maximum_outputs: int=1000

    def __post_init__(self):
        for value,maximum in ((self.maximum_bytes,8388608),(self.maximum_weight,400000),(self.maximum_verification_cost,16000),(self.maximum_inputs,1000),(self.maximum_outputs,1000)):
            if type(value) is not int or not 1<=value<=maximum:raise ValidationError(4001)

    def validate(self,metrics,verification_cost):
        if type(metrics) is not FeeSize or type(verification_cost) is not int or verification_cost<0:raise ValidationError(4001)
        if metrics.serialized>self.maximum_bytes or metrics.weight>self.maximum_weight or verification_cost>self.maximum_verification_cost:raise ResourceError(9008)


@dataclass(frozen=True)
class UnsignedStandardTransaction:
    network: NetworkParameters
    transaction: Transaction
    recipient_indexes: tuple[int,...]
    change_index: int|None
    estimated_signed_metrics: FeeSize
    verification_cost: int


def _ordered_container(network,inputs,recipients,*,change=None,change_position=None,locktime=0,resources=None):
    resources=TransactionResources() if resources is None else resources
    if type(resources) is not TransactionResources or type(inputs) is not tuple or not 1<=len(inputs)<=resources.maximum_inputs or any(type(item) is not TransactionInput for item in inputs):raise ValidationError(4005)
    if type(recipients) is not tuple or not recipients or any(type(item) is not TransactionOutput for item in recipients):raise ValidationError(4005)
    if change is not None and type(change) is not TransactionOutput:raise ValidationError(4005)
    if change is None and change_position is not None:raise ValidationError(4005)
    outputs=list(recipients);change_index=None
    if change is not None:
        change_index=len(outputs) if change_position is None else change_position
        if type(change_index) is not int or not 0<=change_index<=len(outputs):raise ValidationError(4005)
        outputs.insert(change_index,change)
    if len(outputs)>resources.maximum_outputs:raise ResourceError(9008)
    raw=bytes.fromhex(ordered_unsigned(network,inputs,tuple(outputs),locktime=locktime))
    transaction=decode_transaction(raw,maximum_bytes=resources.maximum_bytes,maximum_inputs=resources.maximum_inputs,maximum_outputs=resources.maximum_outputs)
    if transaction.version!=2 or any(item.coinbase or item.script_sig or item.witness for item in transaction.inputs):raise ValidationError(4005)
    resources.validate(transaction.metrics,0)
    indexes=tuple(index for index in range(len(outputs)) if index!=change_index)
    if tuple((transaction.outputs[index].amount,transaction.outputs[index].script) for index in indexes)!=tuple((item.amount,item.address.script_pub_key) for item in recipients):raise FinancialSafetyError(8006)
    return transaction,indexes,change_index


def construct_standard(network,inputs,recipients,*,change=None,change_position=None,locktime=0,resources=None):
    resources=TransactionResources() if resources is None else resources
    transaction,indexes,change_index=_ordered_container(network,inputs,recipients,change=change,change_position=change_position,locktime=locktime,resources=resources)
    count=len(inputs);cost=authorization_cost(count,0,0)
    signed=FeeSize(transaction.metrics.serialized+2+authorization_witness_size(count,0,0),transaction.metrics.serialized,cost)
    resources.validate(signed,cost)
    return UnsignedStandardTransaction(network,transaction,indexes,change_index,signed,cost)
