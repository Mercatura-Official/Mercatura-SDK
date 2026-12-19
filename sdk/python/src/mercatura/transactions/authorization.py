# SPDX-License-Identifier: MIT
"""Pinned Standard PQ authorization digests using SDK5 native PQH384 only.

This public context calculation grants no signing permission or previous-output
trust. Financial controllers must establish ownership and approval separately.
"""
from mercatura.crypto import NativeLibrary
from mercatura.network import NetworkParameters
from mercatura.amounts import Amount
from mercatura.errors import ValidationError,FinancialSafetyError
from .models import Transaction,TransactionInput,DecodedOutput,SpentOutput,vector

STANDARD_CONTEXT=b'Mercatura/PQAuth/v1'


def standard_auth_digest(native,network,transaction,spent_outputs,input_index):
    if type(native) is not NativeLibrary or type(network) is not NetworkParameters or type(transaction) is not Transaction:raise ValidationError(4001)
    if type(transaction.inputs) is not tuple or type(transaction.outputs) is not tuple or not 1<=len(transaction.inputs)<=1000 or not 1<=len(transaction.outputs)<=1000 or any(type(item) is not TransactionInput for item in transaction.inputs) or any(type(output) is not DecodedOutput for output in transaction.outputs):raise ValidationError(4005)
    if type(spent_outputs) is not tuple or len(spent_outputs)!=len(transaction.inputs) or not 1<=len(spent_outputs)<=1000 or any(type(output) is not SpentOutput for output in spent_outputs):raise FinancialSafetyError(8004)
    if type(input_index) is not int or not 0<=input_index<len(transaction.inputs):raise ValidationError(4005)
    if not 1<=len(transaction.outputs)<=1000 or type(transaction.version) is not int or transaction.version!=2 or type(transaction.locktime) is not int or not 0<=transaction.locktime<=4294967295:raise ValidationError(4005)
    if any(type(output.amount) is not Amount or type(output.script) is not bytes or len(output.script)!=34 or output.script[:2] not in (b'\x52\x20',b'\x53\x20') or output.outpoint!=item.outpoint or item.coinbase or item.script_sig for item,output in zip(transaction.inputs,spent_outputs)):raise FinancialSafetyError(8004)
    if spent_outputs[input_index].script[:2]!=b'\x52\x20':raise FinancialSafetyError(8004)
    if any(type(output.script) is not bytes or len(output.script)!=34 or output.script[:2] not in (b'\x52\x20',b'\x53\x20') or type(output.amount) is not Amount for output in transaction.outputs):raise ValidationError(4005)
    native.validate_protocol_context(4,STANDARD_CONTEXT)
    parts=(
        b''.join(bytes.fromhex(item.outpoint.txid)[::-1]+item.outpoint.index.to_bytes(4,'little') for item in transaction.inputs),
        b''.join(output.amount.units.to_bytes(8,'little') for output in spent_outputs),
        b''.join(vector(output.script) for output in spent_outputs),
        b''.join(item.sequence.to_bytes(4,'little') for item in transaction.inputs),
        b''.join(output.amount.units.to_bytes(8,'little')+vector(output.script) for output in transaction.outputs),
    )
    components=tuple(native.pqh384(native.domain(identifier),part) for identifier,part in zip(range(11,16),parts))
    payload=(transaction.version.to_bytes(4,'little')+transaction.locktime.to_bytes(4,'little')+
             len(transaction.inputs).to_bytes(8,'little')+len(transaction.outputs).to_bytes(8,'little')+
             network.genesis_bytes+b''.join(components)+input_index.to_bytes(4,'little'))
    if len(payload)!=300:raise ValidationError(4005)
    return native.pqh384(native.domain(16),payload)
