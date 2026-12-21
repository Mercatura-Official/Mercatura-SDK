# SPDX-License-Identifier: MIT
"""Pinned RPC metadata and a small typed interface, sharing execution safety."""
from dataclasses import dataclass, field
from enum import Enum
from types import MappingProxyType
from typing import Mapping, Callable, Generic, TypeVar
from ._catalogue import PUBLIC_RPC
from .codec import RPCRequest
from .models import (ChainInfo, NetworkInfo, BlockHeader, UTXOInfo, WalletInfo,
                     WalletTransaction, PrivateBroadcastPage, hash_identifier, hex_bytes)
from mercatura.errors import (CompatibilityError, WalletError, CoreRPCError,
                             ValidationError, ExecutionState)


class ExecutionClass(str,Enum):
    READ_ONLY='read_only'
    MUTATION='mutation'
    FINANCIAL='financial'
    BROADCAST='broadcast'
    UNKNOWN='unknown'


class Capability(str,Enum):
    AVAILABLE='AVAILABLE'
    UNAVAILABLE='UNAVAILABLE'
    UNSUPPORTED='UNSUPPORTED'
    UNKNOWN='UNKNOWN'


class RPCDomain(str,Enum):
    NODE='node'
    WALLET='wallet'
    MINING='mining'
    ADMINISTRATIVE='administrative'


@dataclass(frozen=True)
class RPCMethod:
    name: str
    category: str
    wallet_scope: str
    execution_class: ExecutionClass
    source: str
    source_line: int
    typed_result: bool

    @property
    def domain(self) -> RPCDomain:
        if self.category=='wallet':return RPCDomain.WALLET
        if self.category=='mining':return RPCDomain.MINING
        if self.category=='control' or self.name in ('ping','setnetworkactive'):return RPCDomain.ADMINISTRATIVE
        return RPCDomain.NODE

    @property
    def operational(self) -> bool:
        return self.execution_class in (ExecutionClass.READ_ONLY,ExecutionClass.MUTATION)


def method_registry(read_only,admin_mutations) -> Mapping[str,RPCMethod]:
    node_wallet_methods={'listwallets','listwalletdir','createwallet','loadwallet','unloadwallet','restorewallet'}
    typed={'getprivatebroadcastinfo','getblockchaininfo','getnetworkinfo','getblockhash','getblockheader','gettxout','getwalletinfo','gettransaction'}
    financial={'signrawtransactionwithwallet','walletprocesspsbt','fundrawtransaction','walletcreatefundedpsbt',
               'sendtoaddress','sendmany','send','bumpfee','psbtbumpfee'}
    records={}
    for name,(category,wallet,source,line) in PUBLIC_RPC.items():
        kind=(ExecutionClass.READ_ONLY if name in read_only else ExecutionClass.MUTATION if name in admin_mutations
              else ExecutionClass.BROADCAST if name=='sendrawtransaction' else ExecutionClass.FINANCIAL if name in financial else ExecutionClass.UNKNOWN)
        records[name]=RPCMethod(name,category,'wallet_required' if wallet and name not in node_wallet_methods else 'node',kind,source,line,name in typed)
    return MappingProxyType(records)


@dataclass(frozen=True)
class BlockHashRequest:
    height: int
    def __post_init__(self):
        if type(self.height) is not int or not 0<=self.height<=2**31-1:raise ValidationError(4016,execution_state=ExecutionState.NOT_SUBMITTED)
    def to_rpc(self):return RPCRequest('getblockhash',{'height':self.height})


@dataclass(frozen=True)
class BlockHeaderRequest:
    block_hash: str
    def __post_init__(self):hash_identifier(self.block_hash)
    def to_rpc(self):return RPCRequest('getblockheader',{'blockhash':self.block_hash,'verbose':True})


@dataclass(frozen=True)
class TxOutRequest:
    txid: str
    vout: int
    include_mempool: bool = True
    def __post_init__(self):
        hash_identifier(self.txid)
        if type(self.vout) is not int or not 0<=self.vout<=2**32-1 or type(self.include_mempool) is not bool:
            raise ValidationError(4019,execution_state=ExecutionState.NOT_SUBMITTED)
    def to_rpc(self):return RPCRequest('gettxout',{'txid':self.txid,'n':self.vout,'include_mempool':self.include_mempool})


T = TypeVar('T')


@dataclass(frozen=True)
class TypedCall(Generic[T]):
    """Typed extension boundary; execution always passes the client's safety gate.

    A custom decoder is application code, not an SDK qualification assertion.
    It permits later interfaces to reuse the same request and execution contract.
    """
    request: RPCRequest
    decode: Callable[[object],T] = field(repr=False)

    def __post_init__(self):
        if type(self.request) is not RPCRequest or self.request.method not in PUBLIC_RPC or not callable(self.decode):
            raise CompatibilityError(5009,execution_state=ExecutionState.NOT_SUBMITTED)


class TypedRPC:
    def __init__(self,client):self.client=client

    def execute(self,call: TypedCall[T]) -> T:
        if type(call) is not TypedCall:raise ValidationError(4004)
        return self._call(call.request.method,call.request.params,call.decode)

    def _call(self,method,params,decoder):
        try:return decoder(self.client.call(method,params))
        except CoreRPCError as error:
            if error.core_rpc_code==-32601:
                raise CompatibilityError(5005,core_rpc_code=error.core_rpc_code,execution_state=ExecutionState.RPC_ERROR) from None
            if error.core_rpc_code in (-18,-19):
                raise WalletError(6002 if error.core_rpc_code==-18 else 6001,core_rpc_code=error.core_rpc_code,execution_state=ExecutionState.RPC_ERROR) from None
            raise
        except ValidationError:raise
        except (ValueError,KeyError,TypeError):raise ValidationError(4005) from None

    def chain_info(self) -> ChainInfo:return self._call('getblockchaininfo',[],ChainInfo.from_rpc)
    def network_info(self) -> NetworkInfo:return self._call('getnetworkinfo',[],NetworkInfo.from_rpc)
    def private_broadcast_info(self, *, limit: int | None = None,
                               cursor: str | None = None) -> PrivateBroadcastPage:
        """Inspect one page. An argument-free call also supports Core 1.0.4."""
        params = {}
        if limit is not None:
            if type(limit) is not int or not 1 <= limit <= 512:
                raise ValidationError(4004, execution_state=ExecutionState.NOT_SUBMITTED)
            params['limit'] = limit
        if cursor is not None:
            if type(cursor) is not str or not 1 <= len(cursor) <= 85:
                raise ValidationError(4004, execution_state=ExecutionState.NOT_SUBMITTED)
            params['cursor'] = cursor
        return self._call('getprivatebroadcastinfo', params or [], PrivateBroadcastPage.from_rpc)

    def block_hash(self,request: BlockHashRequest) -> str:
        rpc=request.to_rpc();return self._call(rpc.method,rpc.params,hash_identifier)
    def block_header(self,request: BlockHeaderRequest) -> BlockHeader:
        rpc=request.to_rpc();return self._call(rpc.method,rpc.params,BlockHeader.from_rpc)
    def tx_out(self,request: TxOutRequest) -> UTXOInfo | None:
        rpc=request.to_rpc();return self._call(rpc.method,rpc.params,UTXOInfo.from_rpc)
    def wallet_info(self) -> WalletInfo:return self._call('getwalletinfo',[],WalletInfo.from_rpc)
    def wallet_transaction(self,txid: str) -> WalletTransaction:
        return self._call('gettransaction',{'txid':hash_identifier(txid)},WalletTransaction.from_rpc)

    def capability(self,method: str) -> Capability:
        # Registration does not imply runtime enablement or wallet readiness.
        if method not in PUBLIC_RPC:return Capability.UNSUPPORTED
        try:
            help_text=self.client.call('help',[])
        except CoreRPCError as error:
            return Capability.UNSUPPORTED if error.core_rpc_code==-32601 else Capability.UNKNOWN
        if type(help_text) is not str or len(help_text)>16777216:return Capability.UNKNOWN
        import re
        names={line.split()[0].split('(')[0] for line in help_text.splitlines() if re.match(r'^[a-z][a-z0-9_]*(?:\s|\(|$)',line)}
        return Capability.AVAILABLE if method in names else Capability.UNAVAILABLE
