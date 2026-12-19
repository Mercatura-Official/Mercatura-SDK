# SPDX-License-Identifier: MIT
"""Pinned MercaWeave public digest/witness protocol using qualified native crypto.

These operations do not establish ownership, previous-output trust, financial
approval or permission to submit. Mixed authorization remains an explicit gate.
"""
from dataclasses import dataclass
from mercatura.crypto import NativeLibrary
from mercatura.addresses import ScriptPubKey
from mercatura.transactions.models import TransactionOutput,vector
from mercatura.transactions.independent import TransactionResources
from mercatura.transactions.mercaweave import UnsignedGroupTransaction,AuthorizationGroup,construct_grouped,group_manifest
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError
from .authorization import standard_auth_digest,STANDARD_CONTEXT

GROUP_CONTEXT=b'Mercatura/PQGroupAuth/v1'


@dataclass(frozen=True)
class GroupDigests:
    components: tuple[bytes,...]
    transaction: bytes
    manifest: bytes
    authorization: tuple[bytes,...]


def _validated(native,prepared):
    if type(native) is not NativeLibrary or type(prepared) is not UnsignedGroupTransaction or type(prepared.groups) is not tuple or any(type(group) is not AuthorizationGroup for group in prepared.groups):raise ValidationError(4001)
    try:raw=bytes.fromhex(prepared.transaction.raw)
    except (ValueError,AttributeError,TypeError):raise ValidationError(4005) from None
    canonical=decode_transaction(raw)
    if canonical!=prepared.transaction:raise FinancialSafetyError(8006)
    recipients=tuple(TransactionOutput(ScriptPubKey(output.script).address(prepared.network),output.amount) for output in canonical.outputs)
    rebuilt=construct_grouped(native,prepared.network,canonical.inputs,recipients,spent_outputs=prepared.spent_outputs,members=tuple(member for group in prepared.groups for member in group.members),candidate_height=prepared.candidate_height,locktime=canonical.locktime)
    if rebuilt.transaction!=canonical or rebuilt.groups!=prepared.groups or rebuilt.estimated_signed_metrics!=prepared.estimated_signed_metrics or rebuilt.verification_cost!=prepared.verification_cost:raise FinancialSafetyError(8006)
    return prepared


def grouped_digests(native: NativeLibrary,prepared: UnsignedGroupTransaction) -> GroupDigests:
    prepared=_validated(native,prepared);native.validate_protocol_context(9,GROUP_CONTEXT)
    transaction=prepared.transaction;spent=prepared.spent_outputs
    parts=(b''.join(bytes.fromhex(item.outpoint.txid)[::-1]+item.outpoint.index.to_bytes(4,'little') for item in transaction.inputs),b''.join(output.amount.units.to_bytes(8,'little') for output in spent),b''.join(vector(output.script) for output in spent),b''.join(item.sequence.to_bytes(4,'little') for item in transaction.inputs),b''.join(output.amount.units.to_bytes(8,'little')+vector(output.script) for output in transaction.outputs))
    components=tuple(native.pqh384(native.domain(identifier),part) for identifier,part in zip(range(17,22),parts))
    payload=transaction.version.to_bytes(4,'little')+transaction.locktime.to_bytes(4,'little')+len(transaction.inputs).to_bytes(8,'little')+len(transaction.outputs).to_bytes(8,'little')+prepared.network.genesis_bytes+b''.join(components)
    if len(payload)!=296:raise ValidationError(4005)
    tx_hash=native.pqh384(native.domain(22),payload)
    manifest=native.pqh384(native.domain(23),group_manifest(prepared.groups))
    authorization=[]
    for group in prepared.groups:
        final=b'\x01'+prepared.network.genesis_bytes+tx_hash+manifest+group.anchor.to_bytes(4,'little')+group.public_key
        if len(final)!=2085:raise ValidationError(4005)
        authorization.append(native.pqh384(native.domain(24),final))
    return GroupDigests(components,tx_hash,manifest,tuple(authorization))


def attach_group_signatures(prepared: UnsignedGroupTransaction,signatures: tuple[bytes,...],*,standard_witnesses: tuple[tuple[bytes,...]|None,...]|None=None,resources: TransactionResources|None=None) -> bytes:
    """Assemble immutable witness bytes only after every supplied signature exists."""
    if type(prepared) is not UnsignedGroupTransaction or type(signatures) is not tuple or len(signatures)!=len(prepared.groups) or any(type(signature) is not bytes or len(signature)!=3309 for signature in signatures):raise ValidationError(4005)
    resources=TransactionResources() if resources is None else resources
    if type(resources) is not TransactionResources:raise ValidationError(4001)
    count=len(prepared.transaction.inputs)
    if standard_witnesses is not None and (type(standard_witnesses) is not tuple or len(standard_witnesses)!=count or any(witness is not None and (type(witness) is not tuple or any(type(part) is not bytes for part in witness) or tuple(map(len,witness))!=(3309,1952)) for witness in standard_witnesses)):raise ValidationError(4005)
    witnesses=[None]*count if standard_witnesses is None else list(standard_witnesses)
    for group,signature in zip(prepared.groups,signatures):
        for member in group.members:
            if member.input_index>=len(witnesses) or witnesses[member.input_index] is not None:raise ValidationError(4005)
            witnesses[member.input_index]=(signature,group.public_key,member.nonce) if member.input_index==group.anchor else (member.nonce,group.anchor.to_bytes(4,'little'))
    if any(witness is None for witness in witnesses):raise CompatibilityError(5004)
    return serialize_transaction(prepared.transaction,witnesses=tuple(witnesses),maximum_bytes=resources.maximum_bytes)


def verify_grouped(native: NativeLibrary,prepared: UnsignedGroupTransaction,raw: bytes,*,resources: TransactionResources|None=None) -> bool:
    """Verify all supported grouped inputs; absence of crypto raises, invalid sig=False.

    No caller-supplied non-v3 bypass callback or authorization flag is accepted.
    """
    digests=grouped_digests(native,prepared)
    resources=TransactionResources() if resources is None else resources
    if type(resources) is not TransactionResources:raise ValidationError(4001)
    signed=decode_transaction(raw,maximum_bytes=resources.maximum_bytes,maximum_inputs=resources.maximum_inputs,maximum_outputs=resources.maximum_outputs)
    original=prepared.transaction
    if signed.version!=original.version or signed.locktime!=original.locktime or signed.outputs!=original.outputs or [(item.outpoint,item.sequence,item.script_sig) for item in signed.inputs]!=[(item.outpoint,item.sequence,item.script_sig) for item in original.inputs]:raise FinancialSafetyError(8006)
    expected=[None]*len(signed.inputs)
    for group in prepared.groups:
        for member in group.members:
            expected[member.input_index]=(group,member)
    for index,entry in enumerate(expected):
        witness=signed.inputs[index].witness
        if entry is None:
            if tuple(map(len,witness))!=(3309,1952):raise ValidationError(4005)
            continue
        group,member=entry
        if index==group.anchor:
            if len(witness)!=3 or len(witness[0])!=3309 or witness[1:]!=(group.public_key,member.nonce):raise ValidationError(4005)
        elif witness!=(member.nonce,group.anchor.to_bytes(4,'little')):raise ValidationError(4005)
    resources.validate(prepared.estimated_signed_metrics,prepared.verification_cost)
    if signed.metrics.serialized!=prepared.estimated_signed_metrics.serialized or signed.metrics.weight!=prepared.estimated_signed_metrics.weight:raise FinancialSafetyError(8006)
    for group,digest in zip(prepared.groups,digests.authorization):
        with native.public_key(group.public_key) as public:
            if not public.verify(digest,signed.inputs[group.anchor].witness[0],context=GROUP_CONTEXT):return False
    for index,entry in enumerate(expected):
        if entry is not None:continue
        witness=signed.inputs[index].witness
        if prepared.spent_outputs[index].script[:2]!=b'\x52\x20':raise FinancialSafetyError(8004)
        with native.public_key(witness[1]) as public:
            if public.standard_commitment()!=prepared.spent_outputs[index].script[2:]:return False
            digest=standard_auth_digest(native,prepared.network,prepared.transaction,prepared.spent_outputs,index)
            if not public.verify(digest,witness[0],context=STANDARD_CONTEXT):return False
    return True
