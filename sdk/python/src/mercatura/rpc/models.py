# SPDX-License-Identifier: MIT
"""Typed Core response models; absence, null and additional fields stay distinct."""
from dataclasses import dataclass, field
from decimal import Decimal
import re
from types import MappingProxyType
from typing import Mapping
from mercatura.amounts import Amount, SignedAmount
from mercatura.errors import ValidationError

MISSING=object()


def _invalid():return ValidationError(4005)


def hash_identifier(value: str) -> str:
    if type(value) is not str or re.fullmatch(r'[0-9a-fA-F]{64}',value) is None:raise ValidationError(4013)
    return value.lower()


def hex_bytes(value: str, *, maximum_bytes: int = 16777216) -> bytes:
    if type(maximum_bytes) is not int or not 0<=maximum_bytes<=1073741824:raise ValueError('invalid binary limit')
    if type(value) is not str or len(value)>2*maximum_bytes or len(value)%2 or re.fullmatch(r'[0-9a-fA-F]*',value) is None:
        raise ValidationError(4018)
    return bytes.fromhex(value)


def field_value(value: dict, name: str, expected: type, *, required=True, nullable=False):
    if type(value) is not dict:raise _invalid()
    if name not in value:
        if required:raise ValidationError(4006)
        return MISSING
    result=value[name]
    if result is None and nullable:return None
    if type(result) is not expected:raise _invalid()
    return result


def freeze(value):
    if type(value) is dict:return MappingProxyType({k:freeze(v) for k,v in value.items()})
    if type(value) is list:return tuple(freeze(v) for v in value)
    return value


@dataclass(frozen=True)
class ChainInfo:
    chain: str
    blocks: int
    headers: int
    best_block_hash: str
    initial_block_download: bool
    pruned: bool
    additional_fields: Mapping[str,object] = field(repr=False)

    @classmethod
    def from_rpc(cls,value):
        chain=field_value(value,'chain',str)
        if chain not in ('main','test','signet','regtest'):raise _invalid()
        blocks=field_value(value,'blocks',int);headers=field_value(value,'headers',int)
        if min(blocks,headers)<0:raise _invalid()
        best=hash_identifier(field_value(value,'bestblockhash',str))
        ibd=field_value(value,'initialblockdownload',bool);pruned=field_value(value,'pruned',bool)
        known={'chain','blocks','headers','bestblockhash','initialblockdownload','pruned'}
        return cls(chain,blocks,headers,best,ibd,pruned,freeze({k:v for k,v in value.items() if k not in known}))


@dataclass(frozen=True)
class NetworkInfo:
    version: int
    subversion: str
    protocol_version: int
    network_active: bool
    connections: int
    additional_fields: Mapping[str,object] = field(repr=False)

    @classmethod
    def from_rpc(cls,value):
        fields=[field_value(value,k,t) for k,t in (('version',int),('subversion',str),('protocolversion',int),('networkactive',bool),('connections',int))]
        if fields[0]<0 or fields[2]<0 or fields[4]<0:raise _invalid()
        return cls(*fields,freeze({k:v for k,v in value.items() if k not in ('version','subversion','protocolversion','networkactive','connections')}))


@dataclass(frozen=True)
class BlockHeader:
    block_hash: str
    confirmations: int
    height: int
    previous_block_hash: str | None
    next_block_hash: str | None
    additional_fields: Mapping[str,object] = field(repr=False)

    @classmethod
    def from_rpc(cls,value):
        block=hash_identifier(field_value(value,'hash',str))
        confirmations=field_value(value,'confirmations',int);height=field_value(value,'height',int)
        if height<0 or confirmations < -1:raise _invalid()
        previous=field_value(value,'previousblockhash',str,required=False)
        following=field_value(value,'nextblockhash',str,required=False)
        return cls(block,confirmations,height,None if previous is MISSING else hash_identifier(previous),
                   None if following is MISSING else hash_identifier(following),
                   freeze({k:v for k,v in value.items() if k not in ('hash','confirmations','height','previousblockhash','nextblockhash')}))


@dataclass(frozen=True)
class UTXOInfo:
    best_block: str
    confirmations: int
    amount: Amount
    coinbase: bool
    script_pub_key: Mapping[str,object] = field(repr=False)
    additional_fields: Mapping[str,object] = field(repr=False)

    @classmethod
    def from_rpc(cls,value):
        if value is None:return None
        confirmations=field_value(value,'confirmations',int)
        if confirmations<0:raise _invalid()
        script=field_value(value,'scriptPubKey',dict)
        hex_bytes(field_value(script,'hex',str))
        return cls(hash_identifier(field_value(value,'bestblock',str)),confirmations,
                   Amount.from_rpc(value['value']) if 'value' in value else _missing(),
                   field_value(value,'coinbase',bool),freeze(script),
                   freeze({k:v for k,v in value.items() if k not in ('bestblock','confirmations','value','coinbase','scriptPubKey')}))


def _missing():raise ValidationError(4006)


@dataclass(frozen=True)
class WalletInfo:
    wallet_name: str
    wallet_version: int
    scanning: object = field(repr=False)
    additional_fields: Mapping[str,object] = field(repr=False)

    @classmethod
    def from_rpc(cls,value):
        name=field_value(value,'walletname',str);version=field_value(value,'walletversion',int)
        scanning=value.get('scanning',MISSING)
        if scanning is not MISSING and scanning is not False:
            if type(scanning) is not dict:raise _invalid()
            field_value(scanning,'duration',int)
            if type(scanning.get('progress')) not in (int,Decimal):raise _invalid()
        return cls(name,version,freeze(scanning),freeze({k:v for k,v in value.items() if k not in ('walletname','walletversion','scanning')}))


@dataclass(frozen=True)
class WalletTransaction:
    txid: str
    amount: SignedAmount
    fee: SignedAmount | None
    confirmations: int
    additional_fields: Mapping[str,object] = field(repr=False)

    @classmethod
    def from_rpc(cls,value):
        txid=hash_identifier(field_value(value,'txid',str))
        amount=SignedAmount.from_rpc(value['amount']) if 'amount' in value else _missing()
        fee=SignedAmount.from_rpc(value['fee']) if 'fee' in value else None
        return cls(txid,amount,fee,field_value(value,'confirmations',int),freeze({k:v for k,v in value.items() if k not in ('txid','amount','fee','confirmations')}))


@dataclass(frozen=True)
class PrivateBroadcastEntry:
    txid: str
    wtxid: str
    raw_hex: str
    peers: tuple[Mapping[str, object], ...]
    time_added: int | None
    status: str | None
    attempts_remaining: int | None

    @classmethod
    def from_rpc(cls, value):
        raw = field_value(value, 'hex', str)
        hex_bytes(raw)
        peers = field_value(value, 'peers', list)
        for peer in peers:
            field_value(peer, 'address', str)
            field_value(peer, 'sent', int)
            field_value(peer, 'received', int, required=False)
        added = field_value(value, 'time_added', int, required=False)
        status = field_value(value, 'status', str, required=False)
        remaining = field_value(value, 'attempts_remaining', int, required=False)
        if remaining is not MISSING and remaining < 0:
            raise _invalid()
        return cls(hash_identifier(field_value(value, 'txid', str)),
                   hash_identifier(field_value(value, 'wtxid', str)),
                   raw, freeze(peers), None if added is MISSING else added,
                   None if status is MISSING else status,
                   None if remaining is MISSING else remaining)


@dataclass(frozen=True)
class PrivateBroadcastPage:
    transactions: tuple[PrivateBroadcastEntry, ...]
    next_cursor: str | None

    @classmethod
    def from_rpc(cls, value):
        entries = field_value(value, 'transactions', list)
        cursor = field_value(value, 'next_cursor', str, required=False)
        if cursor is not MISSING and (not 1 <= len(cursor) <= 85 or not entries):
            raise _invalid()
        return cls(tuple(PrivateBroadcastEntry.from_rpc(item) for item in entries),
                   None if cursor is MISSING else cursor)
