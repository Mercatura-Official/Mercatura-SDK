# SPDX-License-Identifier: MIT
"""Strict MercaWeave PSBTv0 extension of the qualified shared PSBT parser.

Core1.0.4 owns the proprietary namespace/semantics. Parsing is public data only;
chain trust, custody, approval and recovery readiness are separate requirements.
"""
from dataclasses import dataclass
from mercatura.amounts import Amount,FeeLimits,checked_total
from mercatura.crypto import NativeLibrary
from mercatura.network import NetworkParameters
from mercatura.errors import ValidationError,FinancialSafetyError,ResourceError
from .models import TransactionOutput,compact,vector
from .wire import WireReader,serialize_transaction
from .psbt import StandardPSBT,PUBLIC_KEY,SIGNATURE,_field,_witness
from .mercaweave import GroupMember,UnsignedGroupTransaction,construct_grouped
from .independent import TransactionResources
from .group_authorization import GROUP_CONTEXT,grouped_digests,verify_grouped
from .authorization import STANDARD_CONTEXT,standard_auth_digest
from mercatura.addresses import ScriptPubKey

IDENTIFIER=b'MercaWeave'
NONCE=b'\xfc'+vector(IDENTIFIER)+b'\x01'
REFERENCE=b'\xfc'+vector(IDENTIFIER)+b'\x02'
GROUP_PUBLIC_KEY=b'\xfc'+vector(IDENTIFIER)+b'\x03'
GROUP_SIGNATURE=b'\xfc'+vector(IDENTIFIER)+b'\x04'
GROUP_FIELDS=(NONCE,REFERENCE,GROUP_PUBLIC_KEY,GROUP_SIGNATURE)


def _property(key,value,*,input_map):
    if len(key)>4096 or len(value)>4194304:raise ResourceError(9008)
    reader=WireReader(key);kind=reader.compact(2**64-1)
    if kind==252:
        identifier=reader.blob(4096);subtype=reader.compact(2**64-1);remaining=reader.take(len(key)-reader.position)
        if identifier==IDENTIFIER:
            if not input_map or remaining or subtype not in (1,2,3,4) or len(value)!={1:32,2:4,3:1952,4:3309}[subtype]:raise ValidationError(4005)
        elif identifier==b'Mercatura' and (remaining or subtype not in (1,2)):raise ValidationError(4005)
    return kind


@dataclass(frozen=True)
class GroupPSBTInspection:
    prepared: UnsignedGroupTransaction
    complete: tuple[bool,...]
    witnesses: tuple[tuple[bytes,...],...]


class GroupPSBT(StandardPSBT):
    def __post_init__(self):
        super().__post_init__()
        total=0
        for scope,maps in (('global',(self.global_map,)),('input',self.input_maps),('output',self.output_maps)):
            for entries in maps:
                unknown=0
                for key,value in entries:
                    kind=_property(key,value,input_map=scope=='input')
                    if kind>=128 and not (scope=='global' and key==b'\xfb'):unknown+=1
                    if scope=='global' and kind<128 and kind!=0:raise ValidationError(4005)
                    if scope=='output' and kind<128:raise ValidationError(4005)
                    if scope=='input' and kind<128 and kind not in (0,1,3,7,8):raise ValidationError(4005)
                if unknown>256:raise ResourceError(9008)
                total+=unknown
                if total>32768:raise ResourceError(9008)

    def _validate_inputs(self):
        for entries in self.input_maps:
            values=dict(entries)
            for key,value in entries:
                kind,data=_field(key,value)
                _property(key,value,input_map=True)
                if kind in (0,1,3,7,8) and data:raise ValidationError(4005)
                if kind==2:raise ValidationError(4005)
            if b'\x01' not in values:raise FinancialSafetyError(8004)
            if b'\x03' in values and values[b'\x03']!=bytes(4) or values.get(b'\x07',b''):raise ValidationError(4005)
        spent=self.previous_outputs();anchors={};keys=set()
        for index,(output,entries) in enumerate(zip(spent,self.input_maps)):
            values=dict(entries)
            if type(output.script) is not bytes or len(output.script)!=34 or output.script[:2] not in (b'\x52\x20',b'\x53\x20'):raise FinancialSafetyError(8004)
            if output.script[:2]==b'\x52\x20':
                if any(key in values for key in GROUP_FIELDS) or PUBLIC_KEY not in values:raise ValidationError(4005)
                expected=(values.get(SIGNATURE,b''),values[PUBLIC_KEY]);complete=SIGNATURE in values
            else:
                if NONCE not in values or PUBLIC_KEY in values or SIGNATURE in values:raise ValidationError(4005)
                if GROUP_PUBLIC_KEY in values:
                    if REFERENCE in values or values[GROUP_PUBLIC_KEY] in keys:raise ValidationError(4005)
                    keys.add(values[GROUP_PUBLIC_KEY]);anchors[index]=values
                    expected=(values.get(GROUP_SIGNATURE,b''),values[GROUP_PUBLIC_KEY],values[NONCE]);complete=GROUP_SIGNATURE in values
                else:
                    if REFERENCE not in values or GROUP_SIGNATURE in values:raise ValidationError(4005)
                    anchor=int.from_bytes(values[REFERENCE],'little')
                    if anchor>=index or anchor not in anchors:raise ValidationError(4005)
                    expected=(values[NONCE],values[REFERENCE]);complete=GROUP_SIGNATURE in anchors[anchor]
            if b'\x08' in values and (not complete or _witness(values[b'\x08'])!=expected):raise ValidationError(4005)

    def prepared(self,native: NativeLibrary,network: NetworkParameters,*,candidate_height: int,resources: TransactionResources|None=None) -> UnsignedGroupTransaction:
        resources=TransactionResources() if resources is None else resources
        tx=self.unsigned;spent=self.previous_outputs();members=[];anchors={}
        for index,(output,entries) in enumerate(zip(spent,self.input_maps)):
            values=dict(entries)
            if output.script[:2]!=b'\x53\x20':continue
            if GROUP_PUBLIC_KEY in values:anchors[index]=values[GROUP_PUBLIC_KEY];public=values[GROUP_PUBLIC_KEY]
            else:public=anchors[int.from_bytes(values[REFERENCE],'little')]
            members.append(GroupMember(index,public,values[NONCE]))
        recipients=tuple(TransactionOutput(ScriptPubKey(output.script).address(network),output.amount) for output in tx.outputs)
        prepared=construct_grouped(native,network,tx.inputs,recipients,spent_outputs=spent,members=tuple(members),candidate_height=candidate_height,locktime=tx.locktime,resources=resources)
        # Metadata must express the canonical earliest anchor for the actual key.
        for group in prepared.groups:
            for member in group.members:
                values=dict(self.input_maps[member.input_index])
                if member.input_index==group.anchor:
                    if values.get(GROUP_PUBLIC_KEY)!=group.public_key:raise ValidationError(4005)
                elif values.get(REFERENCE)!=group.anchor.to_bytes(4,'little'):raise ValidationError(4005)
        return prepared

    def inspect(self,native: NativeLibrary,network: NetworkParameters,*,candidate_height: int,resources: TransactionResources|None=None) -> GroupPSBTInspection:
        prepared=self.prepared(native,network,candidate_height=candidate_height,resources=resources)
        digests=grouped_digests(native,prepared);complete=[False]*len(self.input_maps);witnesses=[None]*len(self.input_maps)
        for group,digest in zip(prepared.groups,digests.authorization):
            values=dict(self.input_maps[group.anchor]);signature=values.get(GROUP_SIGNATURE)
            if signature is not None:
                with native.public_key(group.public_key) as public:
                    if not public.verify(digest,signature,context=GROUP_CONTEXT):raise FinancialSafetyError(8013)
            for member in group.members:
                complete[member.input_index]=signature is not None
                witnesses[member.input_index]=(signature if signature is not None else bytes(3309),group.public_key,member.nonce) if member.input_index==group.anchor else (member.nonce,group.anchor.to_bytes(4,'little'))
        for index,(output,entries) in enumerate(zip(prepared.spent_outputs,self.input_maps)):
            if output.script[:2]!=b'\x52\x20':continue
            values=dict(entries);signature=values.get(SIGNATURE);public_bytes=values[PUBLIC_KEY]
            with native.public_key(public_bytes) as public:
                if b'\x52\x20'+public.standard_commitment()!=output.script:raise FinancialSafetyError(8004)
                if signature is not None and not public.verify(standard_auth_digest(native,network,prepared.transaction,prepared.spent_outputs,index),signature,context=STANDARD_CONTEXT):raise FinancialSafetyError(8013)
            complete[index]=signature is not None;witnesses[index]=(signature if signature is not None else bytes(3309),public_bytes)
        return GroupPSBTInspection(prepared,tuple(complete),tuple(witnesses))

    def finalize(self,native,network,*,limits,candidate_height,resources=None):
        if type(limits) is not FeeLimits:raise ValidationError(4001)
        resources=TransactionResources() if resources is None else resources
        inspection=self.inspect(native,network,candidate_height=candidate_height,resources=resources)
        if not all(inspection.complete):raise FinancialSafetyError(8004)
        prepared=inspection.prepared;raw=serialize_transaction(prepared.transaction,witnesses=inspection.witnesses,maximum_bytes=resources.maximum_bytes)
        if not verify_grouped(native,prepared,raw,resources=resources):raise FinancialSafetyError(8013)
        try:fee=Amount(checked_total(output.amount for output in prepared.spent_outputs).units-checked_total(output.amount for output in prepared.transaction.outputs).units);limits.validate(fee,prepared.estimated_signed_metrics.effective)
        except ValueError:raise FinancialSafetyError(8002) from None
        return raw


def prepare_group_psbt(unsigned_raw: bytes,previous_transactions: tuple[bytes,...],*,members: tuple[GroupMember,...],standard_public_keys: tuple[bytes|None,...]|None=None) -> GroupPSBT:
    """Public-only preparation; no native library or private custody is required."""
    from .wire import decode_transaction
    tx=decode_transaction(unsigned_raw)
    if type(previous_transactions) is not tuple or len(previous_transactions)!=len(tx.inputs) or type(members) is not tuple or any(type(member) is not GroupMember for member in members):raise ValidationError(4005)
    if standard_public_keys is not None and (type(standard_public_keys) is not tuple or len(standard_public_keys)!=len(tx.inputs) or any(value is not None and (type(value) is not bytes or len(value)!=1952) for value in standard_public_keys)):raise ValidationError(4005)
    by_index={member.input_index:member for member in members}
    if len(by_index)!=len(members) or any(index>=len(tx.inputs) for index in by_index):raise ValidationError(4005)
    maps=[];anchors={}
    for index,raw in enumerate(previous_transactions):
        previous=decode_transaction(raw,maximum_bytes=8388608,maximum_inputs=100000,maximum_outputs=100000);point=tx.inputs[index].outpoint
        if previous.txid.value!=point.txid or point.index>=len(previous.outputs):raise FinancialSafetyError(8004)
        output=previous.outputs[point.index]
        values={b'\0':serialize_transaction(previous,witnesses=tuple(() for _ in previous.inputs)),b'\x01':output.amount.units.to_bytes(8,'little')+vector(output.script)}
        if index in by_index:
            member=by_index[index];values[NONCE]=member.nonce
            if standard_public_keys is not None and standard_public_keys[index] is not None:raise ValidationError(4005)
            if member.public_key not in anchors:anchors[member.public_key]=index;values[GROUP_PUBLIC_KEY]=member.public_key
            else:values[REFERENCE]=anchors[member.public_key].to_bytes(4,'little')
        else:
            if standard_public_keys is None or standard_public_keys[index] is None:raise ValidationError(4005)
            values[PUBLIC_KEY]=standard_public_keys[index]
        maps.append(tuple(sorted(values.items())))
    return GroupPSBT(((b'\0',unsigned_raw),),tuple(maps),tuple(() for _ in tx.outputs))
