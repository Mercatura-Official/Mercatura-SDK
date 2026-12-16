# SPDX-License-Identifier: MIT
"""Core-backed blockchain inspection with explicit multi-call chain context."""
from dataclasses import dataclass, field
from decimal import Decimal
from enum import Enum
from typing import Iterator, Mapping
from mercatura.amounts import Amount
from mercatura.rpc import RPCClient, TypedRPC, BlockHashRequest, BlockHeaderRequest
from mercatura.rpc.models import field_value, freeze, hash_identifier, hex_bytes
from mercatura.errors import ValidationError, FinancialSafetyError, CoreRPCError


def _height(value):
    if type(value) is not int or not 0<=value<=2**31-1:raise ValidationError(4016)
    return value


class HistoricalAvailability(str,Enum):
    PRUNED='PRUNED'
    NOT_DOWNLOADED='NOT_DOWNLOADED'
    UNKNOWN='UNKNOWN'
    BODY_EXPECTED='BODY_EXPECTED'


@dataclass(frozen=True)
class ChainObservation:
    best_block_hash: str
    height: int
    headers: int
    initial_block_download: bool
    verification_progress: Decimal
    chainwork: int
    difficulty: Decimal
    pruned: bool
    prune_height: int | None

    @property
    def synchronized(self) -> bool:
        return not self.initial_block_download and self.height==self.headers


@dataclass(frozen=True)
class ConfirmationObservation:
    block_hash: str
    block_height: int
    tip_hash: str
    tip_height: int
    active: bool
    confirmations: int
    source: str = 'core_rpc_multi_call_checked'
    atomic: bool = False


@dataclass(frozen=True)
class DecodedBlock:
    block_hash: str
    height: int
    confirmations: int
    transactions: tuple
    additional_fields: Mapping[str,object] = field(repr=False)

    @classmethod
    def from_rpc(cls,value):
        block=hash_identifier(field_value(value,'hash',str))
        height=_height(field_value(value,'height',int))
        confirmations=field_value(value,'confirmations',int)
        transactions=field_value(value,'tx',list)
        for tx in transactions:
            if type(tx) is str:hash_identifier(tx)
            elif type(tx) is dict:hash_identifier(field_value(tx,'txid',str))
            else:raise ValidationError(4005)
        return cls(block,height,confirmations,freeze(transactions),freeze({k:v for k,v in value.items() if k not in ('hash','height','confirmations','tx')}))


@dataclass(frozen=True)
class EmissionInfo:
    height: int
    best_block_hash: str
    phase: str
    current_subsidy: Amount | None
    next_height: int
    next_subsidy: Amount
    additional_fields: Mapping[str,object] = field(repr=False)

    @classmethod
    def from_rpc(cls,value):
        height=_height(field_value(value,'height',int))
        current=field_value(value,'current',dict);following=field_value(value,'next',dict)
        phase=field_value(value,'phase',str)
        if phase not in ('genesis','bootstrap','adaptive'):raise ValidationError(4005)
        next_height=_height(field_value(following,'height',int))
        if next_height!=height+1:raise ValidationError(4005)
        # This RPC specifically returns integer base units, not MCA decimals.
        subsidy=Amount(field_value(current,'subsidy',int)) if 'subsidy' in current else None
        return cls(height,hash_identifier(field_value(value,'bestblockhash',str)),phase,
                   subsidy,next_height,Amount(field_value(following,'subsidy',int)),freeze(value))


class BlockchainClient:
    def __init__(self,rpc: RPCClient):
        if rpc.endpoint.wallet is not None:raise ValueError('root RPC client required')
        self.rpc=rpc;self.typed=TypedRPC(rpc)

    def info(self):return self.typed.chain_info()
    def height(self) -> int:return _height(self.rpc.call('getblockcount'))
    def best_block_hash(self) -> str:return hash_identifier(self.rpc.call('getbestblockhash'))
    def block_hash(self,height: int) -> str:return self.typed.block_hash(BlockHashRequest(height))
    def header(self,block_hash: str):return self.typed.block_header(BlockHeaderRequest(block_hash))
    def network_info(self):return self.typed.network_info()

    def observation(self) -> ChainObservation:
        info=self.info();extra=info.additional_fields
        progress=extra.get('verificationprogress')
        difficulty=extra.get('difficulty')
        if type(progress) not in (int,Decimal) or not 0<=progress<=1:raise ValidationError(4005)
        if type(difficulty) not in (int,Decimal) or difficulty<0:raise ValidationError(4005)
        chainwork=hash_identifier(extra.get('chainwork'))
        prune=extra.get('pruneheight')
        if info.pruned:
            if prune is not None:_height(prune)
        elif prune is not None:raise ValidationError(4005)
        return ChainObservation(info.best_block_hash,info.blocks,info.headers,info.initial_block_download,
                                Decimal(progress),int(chainwork,16),Decimal(difficulty),info.pruned,prune)

    def historical_availability(self,height: int) -> tuple[HistoricalAvailability,ChainObservation]:
        _height(height);observation=self.observation()
        if height>observation.height:state=HistoricalAvailability.NOT_DOWNLOADED
        elif observation.pruned and observation.prune_height is None:state=HistoricalAvailability.UNKNOWN
        elif observation.pruned and height<observation.prune_height:state=HistoricalAvailability.PRUNED
        else:state=HistoricalAvailability.BODY_EXPECTED
        return state,observation

    def block(self,block_hash: str,*,verbosity: int):
        block_hash=hash_identifier(block_hash)
        if type(verbosity) is not int or verbosity not in (0,1,2,3):raise ValidationError(4001)
        value=self.rpc.call('getblock',[block_hash,verbosity])
        if verbosity==0:return hex_bytes(value,maximum_bytes=self.rpc.endpoint.network.capacity_bytes(self.header(block_hash).height))
        block=DecodedBlock.from_rpc(value)
        if block.block_hash!=block_hash:raise ValidationError(4005)
        return block

    def block_statistics(self,block_hash: str,fields: tuple[str,...] = ()) -> Mapping[str,object]:
        block_hash=hash_identifier(block_hash)
        if type(fields) is not tuple or len(fields)>100 or any(type(v) is not str or not 1<=len(v)<=64 for v in fields):raise ValidationError(4001)
        value=self.rpc.call('getblockstats',[block_hash,list(fields)])
        if type(value) is not dict:raise ValidationError(4005)
        # getblockstats monetary fields are base-unit integers (method-specific).
        if 'subsidy' in value:Amount(field_value(value,'subsidy',int))
        for name in ('totalfee','total_out'):
            if name in value and field_value(value,name,int)<0:raise ValidationError(4005)
        return freeze(value)

    def confirmations(self,block_hash: str) -> ConfirmationObservation:
        block_hash=hash_identifier(block_hash)
        before=self.best_block_hash();tip=self.header(before);block=self.header(block_hash)
        active=self.block_hash(block.height)==block_hash if block.height<=tip.height else False
        after=self.best_block_hash()
        if after!=before:raise FinancialSafetyError(8016)
        count=tip.height-block.height+1 if active else 0
        return ConfirmationObservation(block_hash,block.height,before,tip.height,active,count)

    def is_active(self,block_hash: str) -> bool:return self.confirmations(block_hash).active
    def difficulty(self) -> Decimal:return self.observation().difficulty
    def chainwork(self) -> int:return self.observation().chainwork

    def _object(self,method):
        value=self.rpc.call(method)
        if type(value) is not dict:raise ValidationError(4005)
        return freeze(value)

    def peers(self) -> tuple:
        value=self.rpc.call('getpeerinfo')
        if type(value) is not list or any(type(v) is not dict for v in value):raise ValidationError(4005)
        return freeze(value)

    def mempool(self) -> Mapping[str,object]:return self._object('getmempoolinfo')
    def mining(self) -> Mapping[str,object]:return self._object('getmininginfo')
    def activations(self) -> Mapping[str,object]:return self._object('getdeploymentinfo')
    def emission(self) -> EmissionInfo:return EmissionInfo.from_rpc(self.rpc.call('getemissioninfo'))
    def capacity(self,height: int) -> int:
        """Derived from the explicitly configured profile, not an atomic node snapshot."""
        return self.rpc.endpoint.network.capacity_bytes(_height(height))

    def native_activations(self,height: int) -> Mapping[str,object]:
        _height(height)
        return freeze(dict(height=height,source='configured_network_profile',**{
            name:self.rpc.endpoint.network.activation(name,height)
            for name in ('mercahash_v2','mercaweave','witness_resource')}))

    def iter_block_hashes(self,start: int,stop: int,*,maximum_blocks: int = 100,cancel=None) -> Iterator[tuple[int,str]]:
        _height(start);_height(stop)
        if type(maximum_blocks) is not int or not 1<=maximum_blocks<=1000 or stop<start or stop-start>maximum_blocks:
            raise ValidationError(4001)
        if start==stop:return
        expected_tip=self.best_block_hash()
        for height in range(start,stop):
            if cancel is not None and cancel.is_set():
                from mercatura.errors import TransportError,ExecutionState
                raise TransportError(1007,execution_state=ExecutionState.NOT_SUBMITTED)
            value=self.block_hash(height)
            if self.best_block_hash()!=expected_tip:raise FinancialSafetyError(8016)
            yield height,value


__all__=['BlockchainClient','ChainObservation','ConfirmationObservation','DecodedBlock',
         'HistoricalAvailability','EmissionInfo']
