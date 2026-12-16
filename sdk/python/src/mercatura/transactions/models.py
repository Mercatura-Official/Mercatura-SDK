# SPDX-License-Identifier: MIT
"""Bounded transaction representations, with independent local hash correlation."""
from dataclasses import dataclass,field
from enum import Enum
import hashlib
from typing import Mapping
from mercatura.amounts import Amount,FeeSize,checked_total
from mercatura.blockchain.utxo import OutPoint
from mercatura.rpc.models import field_value,hash_identifier,hex_bytes,freeze
from mercatura.errors import ValidationError

MAX_RAW_BYTES=8*1024*1024  # Hex plus framing must fit the 16 MiB request bound.


def uint(value,maximum=2**32-1):
    if type(value) is not int or not 0<=value<=maximum:raise ValidationError(4005)
    return value


def compact(value):
    uint(value,2**64-1)
    if value<253:return bytes([value])
    if value<=65535:return b'\xfd'+value.to_bytes(2,'little')
    if value<=2**32-1:return b'\xfe'+value.to_bytes(4,'little')
    return b'\xff'+value.to_bytes(8,'little')


def vector(value):return compact(len(value))+value

def digest(value):return hashlib.sha256(hashlib.sha256(value).digest()).digest()[::-1].hex()


@dataclass(frozen=True)
class TransactionID:
    value: str
    def __post_init__(self):object.__setattr__(self,'value',hash_identifier(self.value))


@dataclass(frozen=True)
class WitnessTransactionID:
    value: str
    def __post_init__(self):object.__setattr__(self,'value',hash_identifier(self.value))


class TransactionState(str,Enum):
    DRAFT='DRAFT'
    FUNDED='FUNDED'
    SIGNED='SIGNED'
    LOCALLY_VALIDATED='LOCALLY_VALIDATED'
    BROADCAST_SUBMITTED='BROADCAST_SUBMITTED'
    MEMPOOL_OBSERVED='MEMPOOL_OBSERVED'
    CONFIRMED='CONFIRMED'
    CONFIRMATION_REQUIREMENT_MET='CONFIRMATION_REQUIREMENT_MET'
    REJECTED='REJECTED'
    AMBIGUOUS='AMBIGUOUS'
    CONFLICTED='CONFLICTED'
    REPLACED='REPLACED'
    EVICTED='EVICTED'
    REORGANIZED='REORGANIZED'
    UNKNOWN='UNKNOWN'


@dataclass(frozen=True)
class TransactionInput:
    outpoint: OutPoint
    sequence: int=2**32-1
    script_sig: bytes=field(default=b'',repr=False,compare=False)
    witness: tuple[bytes,...]=field(default=(),repr=False,compare=False)
    coinbase: bool=field(default=False,compare=False)
    def __post_init__(self):
        if type(self.outpoint) is not OutPoint:raise ValidationError(4005)
        uint(self.sequence)
        if (type(self.script_sig) is not bytes or type(self.witness) is not tuple
                or any(type(w) is not bytes for w in self.witness) or type(self.coinbase) is not bool):
            raise ValidationError(4005)
    def to_rpc(self):return dict(txid=self.outpoint.txid,vout=self.outpoint.index,sequence=self.sequence)


@dataclass(frozen=True)
class TransactionOutput:
    address: object
    amount: Amount
    def __post_init__(self):
        from mercatura.addresses import Address
        if type(self.address) is not Address or type(self.amount) is not Amount or not self.amount.units:
            raise ValidationError(4005)


@dataclass(frozen=True)
class DecodedOutput:
    index: int
    amount: Amount
    script: bytes=field(repr=False)


@dataclass(frozen=True)
class SpentOutput:
    outpoint: OutPoint
    amount: Amount
    script: bytes=field(repr=False)
    observed_tip: str | None=None


@dataclass(frozen=True)
class TransactionStatus:
    txid: TransactionID
    state: TransactionState
    confirmations: int | None
    block_hash: str | None
    observed_tip: str
    source: str


@dataclass(frozen=True)
class Transaction:
    txid: TransactionID
    wtxid: WitnessTransactionID
    version: int
    locktime: int
    inputs: tuple[TransactionInput,...]
    outputs: tuple[DecodedOutput,...]
    metrics: FeeSize
    raw: str=field(repr=False)
    additional_fields: Mapping[str,object]=field(repr=False)

    @classmethod
    def from_rpc(cls,value,raw):
        encoded=hex_bytes(raw,maximum_bytes=MAX_RAW_BYTES)
        version=uint(field_value(value,'version',int));locktime=uint(field_value(value,'locktime',int))
        vins=field_value(value,'vin',list);vouts=field_value(value,'vout',list)
        if not 0<=len(vins)<=100000 or not 1<=len(vouts)<=100000:raise ValidationError(4005)
        ins=[];outs=[];input_wire=[];output_wire=[];witnesses=[]
        # Reconstruct the exact standard wire container, without implementing consensus.
        # Core remains the decoder and authorization/transaction validator.
        for item in vins:
            sequence=uint(field_value(item,'sequence',int))
            if 'coinbase' in item:
                point=OutPoint('0'*64,2**32-1)
                script=hex_bytes(field_value(item,'coinbase',str),maximum_bytes=MAX_RAW_BYTES)
            else:
                point=OutPoint(field_value(item,'txid',str),field_value(item,'vout',int))
                script=hex_bytes(field_value(field_value(item,'scriptSig',dict),'hex',str),maximum_bytes=MAX_RAW_BYTES)
            input_wire.append(bytes.fromhex(point.txid)[::-1]+point.index.to_bytes(4,'little')+vector(script)+sequence.to_bytes(4,'little'))
            witness=item.get('txinwitness',[])
            if type(witness) is not list or len(witness)>100000:raise ValidationError(4005)
            parts=[hex_bytes(w,maximum_bytes=MAX_RAW_BYTES) for w in witness]
            ins.append(TransactionInput(point,sequence,script,tuple(parts),'coinbase' in item))
            witnesses.append(compact(len(parts))+b''.join(vector(p) for p in parts))
        if len(set(i.outpoint for i in ins))!=len(ins):raise ValidationError(4005)
        for index,item in enumerate(vouts):
            if field_value(item,'n',int)!=index:raise ValidationError(4005)
            amount=Amount.from_rpc(item.get('value'))
            script=hex_bytes(field_value(field_value(item,'scriptPubKey',dict),'hex',str),maximum_bytes=MAX_RAW_BYTES)
            outs.append(DecodedOutput(index,amount,script))
            output_wire.append(amount.units.to_bytes(8,'little')+vector(script))
        checked_total(o.amount for o in outs)
        body=compact(len(ins))+b''.join(input_wire)+compact(len(outs))+b''.join(output_wire)
        prefix=version.to_bytes(4,'little');suffix=locktime.to_bytes(4,'little')
        stripped=prefix+body+suffix
        witness=any(w!=b'\x00' for w in witnesses)
        full=prefix+b'\x00\x01'+body+b''.join(witnesses)+suffix if witness else stripped
        if full!=encoded:raise ValidationError(4005)
        txid=TransactionID(digest(stripped));wtxid=WitnessTransactionID(digest(full))
        if hash_identifier(value.get('txid'))!=txid.value or hash_identifier(value.get('hash'))!=wtxid.value:raise ValidationError(4013)
        metrics=FeeSize(len(full),len(stripped))
        for key,expected in (('size',len(full)),('vsize',len(full)),('weight',metrics.weight)):
            if field_value(value,key,int)!=expected:raise ValidationError(4005)
        return cls(txid,wtxid,version,locktime,tuple(ins),tuple(outs),metrics,encoded.hex(),freeze(value))
