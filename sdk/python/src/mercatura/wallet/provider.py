# SPDX-License-Identifier: MIT
"""Public blockchain data only. No wallet custody, signing or broadcast channel."""
from dataclasses import dataclass,field
from enum import Enum
import hashlib
import heapq
from decimal import Decimal
from typing import Protocol
from mercatura.network import NetworkParameters, _supported_core_version
from mercatura.rpc import RPCClient,TypedRPC,BlockHashRequest,BlockHeaderRequest,TxOutRequest
from mercatura.rpc.models import BlockHeader,hash_identifier,field_value
from mercatura.transactions.models import Transaction,DecodedOutput
from mercatura.blockchain.utxo import OutPoint,UTXOClient,UTXOObservation
from mercatura.errors import ValidationError,CompatibilityError,WalletError,FinancialSafetyError,CoreRPCError,ResourceError


@dataclass(frozen=True)
class ProviderPolicy:
    header_batch: int=16
    maximum_header_batch: int=128
    maximum_rpc_bytes: int=67108864
    maximum_block_transactions: int=100000

    def __post_init__(self):
        for value,low,high in [(self.header_batch,1,self.maximum_header_batch),(self.maximum_header_batch,1,1024),(self.maximum_rpc_bytes,1024,1073741824),(self.maximum_block_transactions,1,1000000)]:
            if type(value) is not int or not low<=value<=high:raise ValidationError(4001)


@dataclass(frozen=True)
class ProviderStatus:
    network: NetworkParameters
    height: int
    block_hash: str
    synchronized: bool
    pruned: bool
    available_from_height: int
    core_version: int

    @property
    def financially_ready(self):return False

    def can_scan_from(self,height):
        if type(height) is not int or not 0<=height<=2147483647:raise ValidationError(4001)
        return self.synchronized and self.available_from_height<=height<=self.height+1


@dataclass(frozen=True)
class BlockCursor:
    network: NetworkParameters
    height: int
    block_hash: str

    def __post_init__(self):
        if type(self.network) is not NetworkParameters or type(self.height) is not int or not 0<=self.height<=2147483647:raise ValidationError(4001)
        if hash_identifier(self.block_hash)!=self.block_hash:raise ValidationError(4001)


@dataclass(frozen=True)
class HeaderPage:
    headers: tuple[BlockHeader,...]
    cursor: BlockCursor
    observed_tip: BlockCursor
    complete_at_observed_tip: bool


class Availability(str,Enum):
    PRESENT='PRESENT'
    UNKNOWN='UNKNOWN'
    ABSENT='ABSENT'


@dataclass(frozen=True)
class TransactionEvidence:
    availability: Availability
    transaction: Transaction|None=field(repr=False)
    reason: str


@dataclass(frozen=True)
class PreviousOutputEvidence:
    availability: Availability
    output: DecodedOutput|None
    transaction: Transaction|None=field(repr=False)
    reason: str


@dataclass(frozen=True)
class MempoolSnapshot:
    node_sequence: int
    transaction_ids: tuple[str,...]
    fingerprint: str
    tip_hash: str



class BlockchainProvider(Protocol):
    """Implementations must verify explicit identity and preserve unknown status."""
    network: NetworkParameters
    def status(self)->ProviderStatus:...
    def header(self,block_hash:str)->BlockHeader:...
    def block_hash(self,height:int)->str:...
    def block(self,block_hash:str)->'BlockData':...
    def header_page(self,cursor:BlockCursor|None=None,*,limit:int|None=None)->HeaderPage:...
    def transaction(self,txid:str,*,block_hash:str|None=None)->TransactionEvidence:...
    def previous_output(self,outpoint:OutPoint,*,block_hash:str|None=None)->PreviousOutputEvidence:...
    def unspent(self,outpoint:OutPoint)->UTXOObservation:...
    def mempool_snapshot(self,*,maximum_transactions:int=10000)->MempoolSnapshot:...


class BlockData:
    """At most one bounded RPC block response; decode individual transactions lazily.

    This is not streaming inside Core. Do not retain an entire historical sequence
    of BlockData objects. Reorganizations require a fresh active-chain check.
    """
    __slots__=('__header','__transactions')
    def __init__(self,header,transactions):self.__header=header;self.__transactions=transactions
    @property
    def header(self):return self.__header
    @property
    def transaction_count(self):return len(self.__transactions)
    def transaction(self,index):
        if type(index) is not int or not 0<=index<len(self.__transactions):raise ValidationError(4001)
        value=self.__transactions[index]
        if type(value) is not dict:raise ValidationError(4005)
        return Transaction.from_rpc(value,field_value(value,'hex',str))
    def __repr__(self):return f'BlockData(height={self.header.height}, transactions={len(self.__transactions)})'


def _bounded_header(header):
    # Preserve qualified scalar metadata without retaining arbitrary nested payloads
    # across a multi-header page. The raw SDK3 interface remains separately available.
    extra=header.additional_fields
    if len(extra)>64:raise ResourceError(9008)
    for key,value in extra.items():
        if type(key) is not str or len(key)>64:raise ResourceError(9008)
        if value is None or type(value) is bool:continue
        if type(value) is int and abs(value)<=2**256-1:continue
        if type(value) is str and len(value)<=1024:continue
        if type(value) is Decimal and value.is_finite() and len(value.as_tuple().digits)<=256 and abs(value.as_tuple().exponent)<=512:continue
        raise ResourceError(9008)
    return header


class CoreBlockchainProvider:
    """Trusted configured Core1.0.4 data, not an independent consensus verifier."""
    def __init__(self,rpc,network,*,policy=None):
        if type(rpc) is not RPCClient or type(network) is not NetworkParameters:raise ValidationError(4001)
        if rpc.endpoint.wallet is not None or rpc._root is not rpc or rpc.endpoint.network!=network:raise CompatibilityError(5001)
        self.policy=ProviderPolicy() if policy is None else policy
        if type(self.policy) is not ProviderPolicy:raise ValidationError(4001)
        if rpc.codec.response_limit>self.policy.maximum_rpc_bytes:raise ResourceError(9002)
        self.__network=network;self._rpc=rpc;self._typed=TypedRPC(rpc)

    @property
    def network(self):return self.__network

    def _context(self):
        if self._rpc.endpoint.wallet is not None or self._rpc._root is not self._rpc or self._rpc.endpoint.network!=self.network:raise CompatibilityError(5001)
        if self._rpc.codec.response_limit>self.policy.maximum_rpc_bytes:raise ResourceError(9002)

    def status(self):
        self._context()
        chain=self._typed.chain_info();node=self._typed.network_info();genesis=self._typed.block_hash(BlockHashRequest(0))
        challenge=chain.additional_fields.get('signet_challenge')
        if self.network.expected_signet_challenge is not None:
            if type(challenge) is not str or len(challenge)>20000:raise CompatibilityError(5010)
            try:challenge=bytes.fromhex(challenge)
            except ValueError:raise CompatibilityError(5010) from None
        try:self.network.verify_identity(chain.chain,genesis,signet_challenge=challenge)
        except ValueError:raise CompatibilityError(5001) from None
        if not _supported_core_version(node.version):raise CompatibilityError(5003)
        if self.block_hash(chain.blocks)!=chain.best_block_hash:raise FinancialSafetyError(8016)
        if chain.blocks>2147483647 or chain.headers>2147483647:raise ValidationError(4005)
        earliest=0
        if chain.pruned:
            earliest=chain.additional_fields.get('pruneheight')
            if type(earliest) is not int or not 0<=earliest<=chain.blocks:raise WalletError(6016)
        return ProviderStatus(self.network,chain.blocks,chain.best_block_hash,not chain.initial_block_download and chain.blocks==chain.headers,chain.pruned,earliest,node.version)

    def block_hash(self,height):
        self._context();return self._typed.block_hash(BlockHashRequest(height))

    def header(self,block_hash):
        self._context()
        requested=hash_identifier(block_hash);header=self._typed.block_header(BlockHeaderRequest(requested))
        if header.block_hash!=requested:raise ValidationError(4005)
        return _bounded_header(header)

    def header_page(self,cursor=None,*,limit=None):
        limit=self.policy.header_batch if limit is None else limit
        if type(limit) is not int or not 1<=limit<=self.policy.maximum_header_batch:raise ValidationError(4001)
        status=self.status();tip=BlockCursor(self.network,status.height,status.block_hash)
        if cursor is None:cursor=BlockCursor(self.network,0,self.network.genesis_hash)
        if type(cursor) is not BlockCursor or cursor.network!=self.network:raise CompatibilityError(5001)
        if cursor.height>tip.height or self.block_hash(cursor.height)!=cursor.block_hash:raise FinancialSafetyError(8016)
        current=cursor;headers=[]
        for height in range(cursor.height+1,min(tip.height,cursor.height+limit)+1):
            block_hash=self.block_hash(height);header=self.header(block_hash)
            if header.height!=height or header.confirmations<1 or header.previous_block_hash!=current.block_hash:raise FinancialSafetyError(8016)
            headers.append(header);current=BlockCursor(self.network,height,block_hash)
        if self.block_hash(current.height)!=current.block_hash or self.block_hash(tip.height)!=tip.block_hash:raise FinancialSafetyError(8016)
        return HeaderPage(tuple(headers),current,tip,current==tip)

    def block(self,block_hash):
        self._context()
        requested=hash_identifier(block_hash)
        try:value=self._rpc.call('getblock',[requested,2])
        except CoreRPCError as error:
            if error.core_rpc_code in (-1,-5):raise WalletError(6016) from None
            raise
        if type(value) is not dict:raise ValidationError(4005)
        transactions=field_value(value,'tx',list)
        if not 1<=len(transactions)<=self.policy.maximum_block_transactions:raise ResourceError(9008)
        header=_bounded_header(BlockHeader.from_rpc({k:v for k,v in value.items() if k not in ('tx','coinbase_tx')}))
        if header.block_hash!=requested or header.confirmations<1 or self.block_hash(header.height)!=requested:raise FinancialSafetyError(8016)
        return BlockData(header,transactions)

    def transaction(self,txid,*,block_hash=None):
        self._context()
        txid=hash_identifier(txid);params=[txid,True]
        if block_hash is not None:params.append(hash_identifier(block_hash))
        try:value=self._rpc.call('getrawtransaction',params)
        except CoreRPCError as error:
            if error.core_rpc_code in (-1,-5):return TransactionEvidence(Availability.UNKNOWN,None,'CORE_DATA_UNAVAILABLE')
            if error.core_rpc_code==-32601:raise CompatibilityError(5005) from None
            raise
        if type(value) is not dict:raise ValidationError(4005)
        transaction=Transaction.from_rpc(value,field_value(value,'hex',str))
        if transaction.txid.value!=txid:raise ValidationError(4013)
        return TransactionEvidence(Availability.PRESENT,transaction,'CORE_RAW_TRANSACTION_VALIDATED')

    def previous_output(self,outpoint,*,block_hash=None):
        if type(outpoint) is not OutPoint:raise ValidationError(4001)
        evidence=self.transaction(outpoint.txid,block_hash=block_hash)
        if evidence.availability!=Availability.PRESENT:return PreviousOutputEvidence(Availability.UNKNOWN,None,None,evidence.reason)
        if outpoint.index>=len(evidence.transaction.outputs):return PreviousOutputEvidence(Availability.ABSENT,None,evidence.transaction,'INDEX_NOT_IN_KNOWN_TRANSACTION')
        return PreviousOutputEvidence(Availability.PRESENT,evidence.transaction.outputs[outpoint.index],evidence.transaction,'HISTORICAL_OUTPUT_NOT_UNSPENT_PROOF')

    def mempool_snapshot(self,*,maximum_transactions=10000):
        self._context()
        if type(maximum_transactions) is not int or not 1<=maximum_transactions<=100000:raise ValidationError(4001)
        before=self._rpc.call('getrawmempool',[False,True])
        if type(before) is not dict or type(before.get('txids')) is not list or type(before.get('mempool_sequence')) is not int:raise ValidationError(4005)
        ids=before['txids'];sequence=before['mempool_sequence']
        if len(ids)>maximum_transactions:raise ResourceError(9008)
        if not 0<=sequence<=2**64-1:raise ValidationError(4005)
        normalized=tuple(hash_identifier(value) for value in ids)
        if len(set(normalized))!=len(normalized):raise ValidationError(4005)
        tip=self.status().block_hash
        verbose=self._rpc.call('getrawmempool',[True])
        after=self._rpc.call('getrawmempool',[False,True])
        if type(after) is not dict or after.get('mempool_sequence')!=sequence or type(after.get('txids')) is not list:raise WalletError(6007)
        if len(after['txids'])>maximum_transactions or set(hash_identifier(value) for value in after['txids'])!=set(normalized):raise WalletError(6007)
        if type(verbose) is not dict or set(verbose)!=set(normalized):raise WalletError(6007)
        dependencies={};children={value:[] for value in normalized};ready=[]
        for txid in normalized:
            value=verbose[txid]
            if type(value) is not dict or type(value.get('depends')) is not list:raise ValidationError(4005)
            parents=tuple(hash_identifier(parent) for parent in value['depends'])
            if len(parents)>maximum_transactions or len(set(parents))!=len(parents) or any(parent not in children for parent in parents):raise WalletError(6007)
            dependencies[txid]=len(parents)
            for parent in parents:children[parent].append(txid)
            if not parents:heapq.heappush(ready,txid)
        ordered=[]
        while ready:
            txid=heapq.heappop(ready);ordered.append(txid)
            for child in children[txid]:
                dependencies[child]-=1
                if dependencies[child]==0:heapq.heappush(ready,child)
        if len(ordered)!=len(normalized):raise WalletError(6007)
        if self.status().block_hash!=tip:raise FinancialSafetyError(8016)
        fingerprint=hashlib.sha256(''.join(ordered).encode('ascii')).hexdigest()
        return MempoolSnapshot(sequence,tuple(ordered),fingerprint,tip)

    def unspent(self,outpoint):
        self._context()
        if type(outpoint) is not OutPoint:raise ValidationError(4001)
        return UTXOClient(self._rpc).lookup(outpoint)

    def fee_quote(self,serialized_bytes,verification_cost,*,limits,confirmation_target=6,rate=None):
        """Reuse qualified Core fee estimates; unavailable estimates stay unavailable."""
        from mercatura.exchange.fees import FeeManager
        before=self.status()
        if not before.synchronized:raise WalletError(6007)
        result=FeeManager(self._rpc).quote(serialized_bytes,verification_cost,limits=limits,confirmation_target=confirmation_target,rate=rate)
        after=self.status()
        if not after.synchronized or after.block_hash!=before.block_hash:raise FinancialSafetyError(8016)
        return result
