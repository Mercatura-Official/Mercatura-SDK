# SPDX-License-Identifier: MIT
"""Ordered native unsigned wire containers; Core remains the signing authority."""
from mercatura.amounts import Amount,FeeLimits,checked_total
from mercatura.addresses import Address
from mercatura.network import NetworkParameters
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError
from .models import TransactionInput,TransactionOutput,Transaction,compact,vector,uint,MAX_RAW_BYTES


def ordered_unsigned(network,inputs,outputs,*,locktime=0):
    if type(network) is not NetworkParameters:raise ValidationError(4020)
    if type(inputs) is not tuple or len(inputs)>1000 or any(type(i) is not TransactionInput for i in inputs):raise ValidationError(4005)
    if type(outputs) is not tuple or not 1<=len(outputs)<=1000 or any(type(o) is not TransactionOutput for o in outputs):raise ValidationError(4005)
    if len({i.outpoint for i in inputs})!=len(inputs):raise FinancialSafetyError(8005)
    if any(i.coinbase or i.script_sig or i.witness for i in inputs):raise ValidationError(4005)
    if any(o.address.network!=network for o in outputs):raise CompatibilityError(5001)
    uint(locktime);checked_total(o.amount for o in outputs)
    encoded=(b'\x02\x00\x00\x00'+compact(len(inputs))+
        b''.join(bytes.fromhex(i.outpoint.txid)[::-1]+i.outpoint.index.to_bytes(4,'little')+b'\x00'+i.sequence.to_bytes(4,'little') for i in inputs)+
        compact(len(outputs))+b''.join(o.amount.units.to_bytes(8,'little')+vector(o.address.script_pub_key) for o in outputs)+locktime.to_bytes(4,'little'))
    if len(encoded)>MAX_RAW_BYTES:raise ValidationError(4005)
    return encoded.hex()


def verify_ordered_outputs(transaction,outputs,*,funded,change,limits):
    """Return exact caller-output indexes after qualified Core funding/signing.

    This checks accounting/identity, not cryptographic authorization or mempool
    acceptance. Call Core acceptance and the journal-backed broadcast separately.
    """
    from . import FundedTransaction
    if (type(transaction) is not Transaction or type(funded) is not FundedTransaction or type(change) is not Address
            or type(limits) is not FeeLimits or type(outputs) is not tuple or not 1<=len(outputs)<=1000
            or any(type(o) is not TransactionOutput for o in outputs)):raise ValidationError(4005)
    if any(o.address.network!=change.network for o in outputs):raise CompatibilityError(5001)
    original=funded.transaction;position=funded.change_position
    if (transaction.txid!=original.txid or transaction.inputs!=original.inputs or transaction.version!=original.version
            or transaction.locktime!=original.locktime):raise FinancialSafetyError(8006)
    if type(position) is not int or not -1<=position<len(transaction.outputs):raise FinancialSafetyError(8006)
    if position>=0 and transaction.outputs[position].script!=change.script_pub_key:raise FinancialSafetyError(8006)
    recipients=tuple(o for o in transaction.outputs if o.index!=position)
    if [(o.amount,o.script) for o in recipients]!=[(o.amount,o.address.script_pub_key) for o in outputs]:raise FinancialSafetyError(8006)
    limits.validate(funded.fee,transaction.metrics.serialized)
    return tuple(o.index for o in recipients)
