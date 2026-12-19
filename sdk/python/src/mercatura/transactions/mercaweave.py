# SPDX-License-Identifier: MIT
"""Core-compatible public grouped containers, not signing authorization.

Consensus layout constants follow the frozen MercaWeave specification and pinned
Core1.0.4. The inherited1000-input SDK operation budget remains separate.
"""
from dataclasses import dataclass,field
from mercatura.crypto import NativeLibrary
from mercatura.network import NetworkParameters
from mercatura.amounts import Amount,FeeSize,authorization_witness_size,authorization_cost,checked_total
from mercatura.errors import ValidationError,FinancialSafetyError,ResourceError,CompatibilityError
from .models import Transaction,TransactionInput,TransactionOutput,SpentOutput,compact
from .independent import TransactionResources,_ordered_container

MAX_GROUPED_INPUTS=4096
MAX_GROUPS=256
MAX_GROUP_MEMBERS=1024


@dataclass(frozen=True)
class GroupMember:
    input_index: int
    public_key: bytes=field(repr=False)
    nonce: bytes=field(repr=False)

    def __post_init__(self):
        if type(self.input_index) is not int or not 0<=self.input_index<MAX_GROUPED_INPUTS or type(self.public_key) is not bytes or len(self.public_key)!=1952 or type(self.nonce) is not bytes or len(self.nonce)!=32:raise ValidationError(4005)


@dataclass(frozen=True)
class AuthorizationGroup:
    anchor: int
    public_key: bytes=field(repr=False)
    members: tuple[GroupMember,...]

    def __post_init__(self):
        if type(self.anchor) is not int or not 0<=self.anchor<MAX_GROUPED_INPUTS or type(self.public_key) is not bytes or len(self.public_key)!=1952 or type(self.members) is not tuple or not 1<=len(self.members)<=MAX_GROUP_MEMBERS or any(type(member) is not GroupMember or member.public_key!=self.public_key for member in self.members):raise ValidationError(4005)
        indexes=tuple(member.input_index for member in self.members)
        if indexes[0]!=self.anchor or tuple(sorted(set(indexes)))!=indexes:raise ValidationError(4005)


@dataclass(frozen=True)
class UnsignedGroupTransaction:
    network: NetworkParameters
    transaction: Transaction
    recipient_indexes: tuple[int,...]
    change_index: int|None
    estimated_signed_metrics: FeeSize
    verification_cost: int
    groups: tuple[AuthorizationGroup,...]
    spent_outputs: tuple[SpentOutput,...]=field(repr=False)
    candidate_height: int


def group_manifest(groups: tuple[AuthorizationGroup,...]) -> bytes:
    if type(groups) is not tuple or not 1<=len(groups)<=MAX_GROUPS or any(type(group) is not AuthorizationGroup for group in groups):raise ValidationError(4005)
    anchors=tuple(group.anchor for group in groups)
    if tuple(sorted(set(anchors)))!=anchors or len({group.public_key for group in groups})!=len(groups):raise ValidationError(4005)
    indexes=[member.input_index for group in groups for member in group.members]
    if len(indexes)>MAX_GROUPED_INPUTS or len(set(indexes))!=len(indexes):raise ResourceError(9008)
    return compact(len(groups))+b''.join(group.anchor.to_bytes(4,'little')+group.public_key+compact(len(group.members))+b''.join(member.input_index.to_bytes(4,'little')+member.nonce for member in group.members) for group in groups)


def construct_grouped(native: NativeLibrary,network: NetworkParameters,inputs: tuple[TransactionInput,...],recipients: tuple[TransactionOutput,...],*,spent_outputs: tuple[SpentOutput,...],members: tuple[GroupMember,...],candidate_height: int,change: TransactionOutput|None=None,change_position: int|None=None,locktime: int=0,resources: TransactionResources|None=None) -> UnsignedGroupTransaction:
    if type(native) is not NativeLibrary or type(network) is not NetworkParameters or type(candidate_height) is not int or not 0<=candidate_height<=2147483647:raise ValidationError(4001)
    if not network.activation('mercaweave',candidate_height):raise CompatibilityError(5004)
    resources=TransactionResources() if resources is None else resources
    transaction,indexes,change_index=_ordered_container(network,inputs,recipients,change=change,change_position=change_position,locktime=locktime,resources=resources)
    if type(spent_outputs) is not tuple or len(spent_outputs)!=len(inputs) or any(type(output) is not SpentOutput or type(output.amount) is not Amount or type(output.script) is not bytes or len(output.script)!=34 or output.script[:2] not in (b'\x52\x20',b'\x53\x20') or output.outpoint!=item.outpoint for item,output in zip(inputs,spent_outputs)):raise FinancialSafetyError(8004)
    if type(members) is not tuple or not 1<=len(members)<=min(MAX_GROUPED_INPUTS,len(inputs)) or any(type(member) is not GroupMember for member in members):raise ValidationError(4005)
    positions={member.input_index:member for member in members}
    if len(positions)!=len(members) or set(positions)!={index for index,output in enumerate(spent_outputs) if output.script[:2]==b'\x53\x20'}:raise FinancialSafetyError(8004)
    by_key={}
    for member in sorted(members,key=lambda member:member.input_index):by_key.setdefault(member.public_key,[]).append(member)
    if len(by_key)>MAX_GROUPS or any(len(group)>MAX_GROUP_MEMBERS for group in by_key.values()):raise ResourceError(9008)
    groups=tuple(AuthorizationGroup(group[0].input_index,key,tuple(group)) for key,group in by_key.items())
    for group in groups:
        with native.public_key(group.public_key) as public:
            for member in group.members:
                if public.mercaweave_commitment(network.genesis_bytes,member.nonce)!=spent_outputs[member.input_index].script[2:]:raise FinancialSafetyError(8004)
    group_manifest(groups)
    try:
        if checked_total(output.amount for output in transaction.outputs)>checked_total(output.amount for output in spent_outputs):raise FinancialSafetyError(8006)
    except ValueError:raise FinancialSafetyError(8006) from None
    count=len(inputs);cost=authorization_cost(count-len(members),len(groups),len(members))
    metrics=FeeSize(transaction.metrics.serialized+2+authorization_witness_size(count-len(members),len(groups),len(members)),transaction.metrics.serialized,cost)
    resources.validate(metrics,cost)
    return UnsignedGroupTransaction(network,transaction,indexes,change_index,metrics,cost,groups,spent_outputs,candidate_height)
