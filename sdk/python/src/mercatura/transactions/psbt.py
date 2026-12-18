# SPDX-License-Identifier: MIT
"""Bounded PSBTv0 Standard PQ containers; parsing never grants signing authority."""
from dataclasses import dataclass,field
import base64
from mercatura.crypto import NativeLibrary
from mercatura.network import NetworkParameters
from mercatura.amounts import Amount,FeeLimits,FeeSize,authorization_cost,checked_total
from mercatura.errors import ValidationError,FinancialSafetyError,ResourceError
from .models import SpentOutput,vector,compact,DecodedOutput
from .wire import WireReader,decode_transaction,serialize_transaction
from .authorization import standard_auth_digest,STANDARD_CONTEXT
from .independent import TransactionResources

PUBLIC_KEY=bytes.fromhex('fc094d657263617475726101')
SIGNATURE=bytes.fromhex('fc094d657263617475726102')
MAX_PSBT_BYTES=8388608


def _field(key,value):
    reader=WireReader(key);kind=reader.compact(2**64-1)
    if kind==252:
        identifier=reader.blob(10000);subtype=reader.compact(2**64-1);data=reader.take(len(key)-reader.position)
        if identifier==b'Mercatura' and subtype in (1,2):
            if data or len(value)!=(1952 if subtype==1 else 3309):raise ValidationError(4005)
    return kind,reader.take(len(key)-reader.position)


def _map(reader):
    entries={}
    while True:
        key=reader.blob(10000)
        if not key:break
        if key in entries:raise ValidationError(4005)
        if len(entries)>=4096:raise ResourceError(9008)
        value=reader.blob(MAX_PSBT_BYTES);_field(key,value);entries[key]=value
    return tuple(sorted(entries.items()))


def _encode_map(entries):return b''.join(vector(key)+vector(value) for key,value in entries)+b'\0'


def _witness(value):
    reader=WireReader(value);count=reader.compact(100000);parts=tuple(reader.blob(MAX_PSBT_BYTES) for _ in range(count))
    if reader.position!=len(value):raise ValidationError(4005)
    return parts


@dataclass(frozen=True)
class StandardPSBT:
    global_map: tuple=field(repr=False)
    input_maps: tuple=field(repr=False)
    output_maps: tuple=field(repr=False)

    def __post_init__(self):
        if type(self.global_map) is not tuple or type(self.input_maps) is not tuple or type(self.output_maps) is not tuple or len(self.input_maps)>1000 or len(self.output_maps)>1000:raise ValidationError(4005)
        size=5
        for entries in (self.global_map,)+self.input_maps+self.output_maps:
            if type(entries) is not tuple or len(entries)>4096:raise ResourceError(9008)
            seen=set();size+=1
            for entry in entries:
                if type(entry) is not tuple or len(entry)!=2:raise ValidationError(4005)
                key,value=entry
                if type(key) is not bytes or not 1<=len(key)<=10000 or type(value) is not bytes or key in seen:raise ValidationError(4005)
                seen.add(key);size+=len(compact(len(key)))+len(key)+len(compact(len(value)))+len(value)
                if size>MAX_PSBT_BYTES:raise ResourceError(9008)
                _field(key,value)
        global_values=dict(self.global_map)
        if b'\0' not in global_values:raise ValidationError(4005)
        for key,value in self.global_map:
            kind,data=_field(key,value)
            if kind in (0,251) and data:raise ValidationError(4005)
        if b'\xfb' in global_values and global_values[b'\xfb']!=bytes(4):raise ValidationError(4005)
        transaction=self.unsigned
        if transaction.version!=2 or any(item.script_sig or item.witness or item.coinbase for item in transaction.inputs) or len(self.input_maps)!=len(transaction.inputs) or len(self.output_maps)!=len(transaction.outputs):raise ValidationError(4005)
        self._validate_inputs()

    @classmethod
    def parse(cls,value):
        if type(value) is str:
            if len(value)>((MAX_PSBT_BYTES+2)//3)*4:raise ResourceError(9008)
            try:
                raw=base64.b64decode(value,validate=True)
                if base64.b64encode(raw).decode('ascii')!=value:raise ValueError()
            except ValueError:raise ValidationError(4005) from None
        elif type(value) is bytes:raw=value
        else:raise ValidationError(4005)
        if len(raw)>MAX_PSBT_BYTES:raise ResourceError(9008)
        reader=WireReader(raw)
        if reader.take(5)!=b'psbt\xff':raise ValidationError(4005)
        globals_=_map(reader);global_values=dict(globals_)
        if b'\0' not in global_values:raise ValidationError(4005)
        for key,_ in globals_:
            kind,data=_field(key,global_values[key])
            if kind in (0,251) and data:raise ValidationError(4005)
        if b'\xfb' in global_values and global_values[b'\xfb']!=bytes(4):raise ValidationError(4005)
        transaction=decode_transaction(global_values[b'\0'])
        if transaction.version!=2 or any(item.script_sig or item.witness or item.coinbase for item in transaction.inputs):raise ValidationError(4005)
        inputs=tuple(_map(reader) for _ in transaction.inputs);outputs=tuple(_map(reader) for _ in transaction.outputs)
        if reader.position!=len(raw):raise ValidationError(4005)
        result=cls(globals_,inputs,outputs);result._validate_inputs();return result

    @property
    def unsigned(self):return decode_transaction(dict(self.global_map)[b'\0'])

    def encode(self):
        raw=b'psbt\xff'+_encode_map(self.global_map)+b''.join(_encode_map(values) for values in self.input_maps)+b''.join(_encode_map(values) for values in self.output_maps)
        if len(raw)>MAX_PSBT_BYTES:raise ResourceError(9008)
        return base64.b64encode(raw).decode('ascii')

    def _validate_inputs(self):
        for entries in self.input_maps:
            values=dict(entries)
            for key,value in entries:
                kind,data=_field(key,value)
                if kind in (0,1,3,7,8) and data:raise ValidationError(4005)
                if kind==2:raise ValidationError(4005)  # No ECDSA partial-sig substitution.
            if b'\x03' in values and values[b'\x03']!=bytes(4):raise ValidationError(4005)
            if b'\x07' in values and values[b'\x07']:raise ValidationError(4005)
            if b'\x08' in values:
                stack=_witness(values[b'\x08'])
                if tuple(map(len,stack))!=(3309,1952):raise ValidationError(4005)
                if PUBLIC_KEY in values and values[PUBLIC_KEY]!=stack[1] or SIGNATURE in values and values[SIGNATURE]!=stack[0]:raise ValidationError(4005)

    def previous_outputs(self,*,require_full=True):
        result=[]
        for point,entries in zip((item.outpoint for item in self.unsigned.inputs),self.input_maps):
            values=dict(entries);full=None;witness=None
            if b'\0' in values:
                transaction=decode_transaction(values[b'\0'],maximum_bytes=MAX_PSBT_BYTES,maximum_inputs=100000,maximum_outputs=100000)
                if transaction.txid.value!=point.txid or not 0<=point.index<len(transaction.outputs):raise FinancialSafetyError(8004)
                full=transaction.outputs[point.index]
            if b'\x01' in values:
                reader=WireReader(values[b'\x01'])
                try:amount=Amount(reader.integer(8))
                except ValueError:raise ValidationError(4005) from None
                script=reader.blob(MAX_PSBT_BYTES)
                if reader.position!=len(reader.data):raise ValidationError(4005)
                witness=DecodedOutput(point.index,amount,script)
            if full is not None and witness is not None and full!=witness:raise FinancialSafetyError(8004)
            output=full if full is not None else witness
            if output is None or require_full and full is None:raise FinancialSafetyError(8004)
            result.append(SpentOutput(point,output.amount,output.script))
        return tuple(result)

    def merge(self,other):
        if type(other) is not StandardPSBT or dict(self.global_map)[b'\0']!=dict(other.global_map)[b'\0']:raise FinancialSafetyError(8006)
        def combine(left,right,*,previous=False):
            merged=dict(left)
            for key,value in right:
                if key in merged and merged[key]!=value:
                    if not previous or key!=b'\0':raise ValidationError(4005)
                    a=decode_transaction(merged[key],maximum_bytes=MAX_PSBT_BYTES,maximum_inputs=100000,maximum_outputs=100000);b=decode_transaction(value,maximum_bytes=MAX_PSBT_BYTES,maximum_inputs=100000,maximum_outputs=100000)
                    a_raw=serialize_transaction(a,witnesses=tuple(() for _ in a.inputs));b_raw=serialize_transaction(b,witnesses=tuple(() for _ in b.inputs))
                    if a_raw!=b_raw:raise ValidationError(4005)
                    value=a_raw
                merged[key]=value
            return tuple(sorted(merged.items()))
        candidate=StandardPSBT(combine(self.global_map,other.global_map),tuple(combine(left,right,previous=True) for left,right in zip(self.input_maps,other.input_maps)),tuple(combine(left,right) for left,right in zip(self.output_maps,other.output_maps)))
        return StandardPSBT.parse(candidate.encode())

    def finalize(self,native,network,*,limits,resources=None):
        if type(native) is not NativeLibrary or type(network) is not NetworkParameters or type(limits) is not FeeLimits:raise ValidationError(4001)
        resources=TransactionResources() if resources is None else resources
        if type(resources) is not TransactionResources:raise ValidationError(4001)
        transaction=self.unsigned;spent=self.previous_outputs();witnesses=[]
        for index,entries in enumerate(self.input_maps):
            values=dict(entries)
            stack=_witness(values[b'\x08']) if b'\x08' in values else (values.get(SIGNATURE,b''),values.get(PUBLIC_KEY,b''))
            if tuple(map(len,stack))!=(3309,1952):raise FinancialSafetyError(8004)
            with native.public_key(stack[1]) as public:
                if b'\x52\x20'+public.standard_commitment()!=spent[index].script or not public.verify(standard_auth_digest(native,network,transaction,spent,index),stack[0],context=STANDARD_CONTEXT):raise FinancialSafetyError(8013)
            witnesses.append(stack)
        raw=serialize_transaction(transaction,witnesses=tuple(witnesses),maximum_bytes=resources.maximum_bytes);signed=decode_transaction(raw,maximum_bytes=resources.maximum_bytes)
        metrics=FeeSize(len(raw),signed.metrics.stripped,authorization_cost(len(spent),0,0));resources.validate(metrics,metrics.sigop_cost)
        try:
            fee=Amount(checked_total(item.amount for item in spent).units-checked_total(item.amount for item in signed.outputs).units);limits.validate(fee,metrics.effective)
        except ValueError:raise FinancialSafetyError(8002) from None
        return raw


def verify_psbt_signatures(psbt,native,network):
    """Verify every supplied authorization before adding another private signature."""
    if type(psbt) is not StandardPSBT or type(native) is not NativeLibrary or type(network) is not NetworkParameters:raise ValidationError(4001)
    spent=psbt.previous_outputs();tx=psbt.unsigned
    for index,entries in enumerate(psbt.input_maps):
        values=dict(entries);stack=_witness(values[b'\x08']) if b'\x08' in values else (values.get(SIGNATURE),values.get(PUBLIC_KEY))
        signature,public_bytes=stack
        if public_bytes is not None:
            with native.public_key(public_bytes) as public:
                if b'\x52\x20'+public.standard_commitment()!=spent[index].script:raise FinancialSafetyError(8004)
                if signature is not None and not public.verify(standard_auth_digest(native,network,tx,spent,index),signature,context=STANDARD_CONTEXT):raise FinancialSafetyError(8013)
        elif signature is not None:raise FinancialSafetyError(8004)
