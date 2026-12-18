# SPDX-License-Identifier: MIT
"""Source-aware UTXO observations; missing outputs never prove spending."""
from dataclasses import dataclass, field
from enum import Enum
from typing import Mapping, Iterator
from mercatura.amounts import Amount, checked_total
from mercatura.addresses import Address, ScriptPubKey
from mercatura.rpc import TypedRPC, TxOutRequest
from mercatura.rpc.models import hash_identifier, field_value, freeze, hex_bytes
from mercatura.network import PROTOCOL
from mercatura.errors import ValidationError, WalletError, ResourceError, FinancialSafetyError


@dataclass(frozen=True,order=True)
class OutPoint:
    txid: str
    index: int
    def __post_init__(self):
        object.__setattr__(self,'txid',hash_identifier(self.txid))
        if type(self.index) is not int or not 0<=self.index<=2**32-1:raise ValidationError(4019)
    def __str__(self):return self.txid+':'+str(self.index)


class UTXOState(str,Enum):
    UNSPENT='UNSPENT'
    SPENT='SPENT'
    UNKNOWN='UNKNOWN'
    INCONSISTENT='INCONSISTENT'


def observation_state(found: bool | None, *, spent_evidence: bool = False) -> UTXOState:
    """Classify supplied evidence; this helper does not establish spending proof."""
    if found is not None and type(found) is not bool or type(spent_evidence) is not bool:raise ValidationError(4004)
    if found is True:return UTXOState.INCONSISTENT if spent_evidence else UTXOState.UNSPENT
    return UTXOState.SPENT if spent_evidence else UTXOState.UNKNOWN


def coinbase_mature(created_height: int,candidate_spend_height: int) -> bool:
    for value in (created_height,candidate_spend_height):
        if type(value) is not int or not 0<=value<=2**31-1:raise ValidationError(4016)
    return candidate_spend_height-created_height>=PROTOCOL['consensus']['coinbase_maturity']


@dataclass(frozen=True)
class UTXOObservation:
    outpoint: OutPoint
    state: UTXOState
    best_block_hash: str
    amount: Amount | None
    confirmations: int | None
    coinbase: bool | None
    script_pub_key: ScriptPubKey | None
    source: str = 'core_gettxout'

    @property
    def mature(self) -> bool | None:
        if self.state!=UTXOState.UNSPENT:return None
        if self.coinbase is False:return True
        return self.confirmations>=PROTOCOL['consensus']['coinbase_maturity'] if self.coinbase is True and self.confirmations is not None else None


@dataclass(frozen=True)
class WalletUTXO:
    outpoint: OutPoint
    amount: Amount
    confirmations: int
    script_pub_key: ScriptPubKey
    spendable: bool
    solvable: bool
    safe: bool
    observation: UTXOObservation
    locked: bool
    wallet_eligible: bool
    additional_fields: Mapping[str,object] = field(repr=False)

    @property
    def eligible(self) -> bool:
        return (self.wallet_eligible and not self.locked and self.spendable and self.solvable and self.safe and
                self.observation.state==UTXOState.UNSPENT and self.observation.mature is True)


@dataclass(frozen=True)
class WalletUTXOCandidates:
    outputs: tuple[WalletUTXO,...]=field(repr=False)
    complete: bool
    maximum_outputs: int


class UTXOClient:
    def __init__(self,rpc):
        self.rpc=rpc
        self.node=rpc._root

    def lookup(self,outpoint: OutPoint,*,include_mempool: bool = True) -> UTXOObservation:
        if type(outpoint) is not OutPoint:raise ValidationError(4019)
        value=TypedRPC(self.node).tx_out(TxOutRequest(outpoint.txid,outpoint.index,include_mempool))
        if value is None:
            anchor=hash_identifier(self.node.call('getbestblockhash'))
            return UTXOObservation(outpoint,UTXOState.UNKNOWN,anchor,None,None,None,None)
        return UTXOObservation(outpoint,UTXOState.UNSPENT,value.best_block,value.amount,
                               value.confirmations,value.coinbase,ScriptPubKey(hex_bytes(value.script_pub_key['hex'])))

    def _wallet_page(self,*,minimum_confirmations: int = 1,maximum_confirmations: int = 9999999,
                       maximum_outputs: int = 100,include_immature: bool = False,
                       addresses: tuple[Address,...] = (),eligible_only: bool = False,require_complete=True) -> WalletUTXOCandidates:
        if self.rpc.endpoint.wallet is None:raise WalletError(6001)
        for value in (minimum_confirmations,maximum_confirmations):
            if type(value) is not int or not 0<=value<=2**31-1:raise ValidationError(4001)
        if maximum_confirmations<minimum_confirmations or type(maximum_outputs) is not int or not 1<=maximum_outputs<=1000:raise ValidationError(4001)
        if type(include_immature) is not bool or type(eligible_only) is not bool or type(addresses) is not tuple or len(addresses)>1000:raise ValidationError(4001)
        if any(type(a) is not Address or a.network!=self.rpc.endpoint.network for a in addresses):raise ValidationError(4012)
        if len({a.text for a in addresses})!=len(addresses):raise ValidationError(4001)
        before=hash_identifier(self.node.call('getbestblockhash'))
        locked=set(self.wallet_locks())
        values=self.rpc.call('listunspent',[minimum_confirmations,maximum_confirmations,[a.text for a in addresses],True,
            {'maximumCount':maximum_outputs+1,'include_immature_coinbase':include_immature}])
        if type(values) is not list:raise ValidationError(4005)
        if len(values)>maximum_outputs+1:raise ResourceError(9008)
        more=len(values)>maximum_outputs
        if more and require_complete:raise ResourceError(9008)
        values=values[:maximum_outputs]
        selection=values
        if include_immature:
            selection=self.rpc.call('listunspent',[minimum_confirmations,maximum_confirmations,[a.text for a in addresses],True,
                {'maximumCount':maximum_outputs+1,'include_immature_coinbase':False}])
            if type(selection) is not list:raise ValidationError(4005)
            if len(selection)>maximum_outputs+1:raise ResourceError(9008)
            more=more or len(selection)>maximum_outputs
            if more and require_complete:raise ResourceError(9008)
            selection=selection[:maximum_outputs]
        selected={OutPoint(field_value(v,'txid',str),field_value(v,'vout',int)) for v in selection}
        result=[];seen=set()
        for value in values:
            outpoint=OutPoint(field_value(value,'txid',str),field_value(value,'vout',int))
            if outpoint in seen:raise ValidationError(4005)
            seen.add(outpoint)
            observation=self.lookup(outpoint)
            amount=Amount.from_rpc(value['amount']) if 'amount' in value else field_value(value,'amount',int)
            confirmations=field_value(value,'confirmations',int)
            if not minimum_confirmations<=confirmations<=maximum_confirmations:raise ValidationError(4005)
            script=ScriptPubKey(hex_bytes(field_value(value,'scriptPubKey',str)))
            if observation.state==UTXOState.UNSPENT and (observation.amount!=amount or observation.script_pub_key!=script or observation.confirmations!=confirmations):raise ValidationError(4005)
            utxo=WalletUTXO(outpoint,amount,confirmations,script,field_value(value,'spendable',bool),
                field_value(value,'solvable',bool),field_value(value,'safe',bool),observation,outpoint in locked,outpoint in selected,
                freeze({k:v for k,v in value.items() if k not in ('txid','vout','amount','confirmations','scriptPubKey','spendable','solvable','safe')}))
            if not eligible_only or utxo.eligible:result.append(utxo)
        after=hash_identifier(self.node.call('getbestblockhash'))
        if before!=after or any(u.observation.best_block_hash!=before for u in result):raise FinancialSafetyError(8016)
        return WalletUTXOCandidates(tuple(result),not more,maximum_outputs)

    def wallet_unspent(self,*,minimum_confirmations=1,maximum_confirmations=9999999,maximum_outputs=100,
            include_immature=False,addresses=(),eligible_only=False):
        return self._wallet_page(minimum_confirmations=minimum_confirmations,maximum_confirmations=maximum_confirmations,
            maximum_outputs=maximum_outputs,include_immature=include_immature,addresses=addresses,
            eligible_only=eligible_only,require_complete=True).outputs

    def wallet_candidates(self,*,minimum_confirmations=1,maximum_confirmations=9999999,maximum_outputs=100,
            include_immature=False,addresses=(),eligible_only=False):
        return self._wallet_page(minimum_confirmations=minimum_confirmations,maximum_confirmations=maximum_confirmations,
            maximum_outputs=maximum_outputs,include_immature=include_immature,addresses=addresses,
            eligible_only=eligible_only,require_complete=False)

    def wallet_locks(self) -> tuple[OutPoint,...]:
        if self.rpc.endpoint.wallet is None:raise WalletError(6001)
        values=self.rpc.call('listlockunspent')
        if type(values) is not list or len(values)>1000:raise ResourceError(9008)
        result=tuple(OutPoint(field_value(v,'txid',str),field_value(v,'vout',int)) for v in values)
        if len(set(result))!=len(result):raise ValidationError(4005)
        return result

    def utxo_set_info(self) -> Mapping[str,object]:
        value=self.node.call('gettxoutsetinfo')
        height=field_value(value,'height',int)
        if height<0 or field_value(value,'txouts',int)<0:raise ValidationError(4005)
        hash_identifier(field_value(value,'bestblock',str))
        return freeze(value)

    def scan_addresses(self,addresses: tuple[Address,...],*,authorize_scan: bool = False,maximum_outputs: int = 1000,timeout: float = 600) -> Mapping[str,object]:
        if authorize_scan is not True:raise ValidationError(4001)
        if type(addresses) is not tuple or not 1<=len(addresses)<=1000 or any(type(a) is not Address or a.network!=self.node.endpoint.network for a in addresses):raise ValidationError(4012)
        if type(maximum_outputs) is not int or not 1<=maximum_outputs<=1000:raise ValidationError(4001)
        value=self.node.call('scantxoutset',['start',[{'desc':'addr('+a.text+')'} for a in addresses]],authorize_mutation=True,timeout=timeout)
        if type(value) is not dict or value.get('success') is not True:raise ResourceError(9008)
        if field_value(value,'height',int)<0:raise ValidationError(4005)
        hash_identifier(field_value(value,'bestblock',str))
        unspent=field_value(value,'unspents',list)
        if len(unspent)>maximum_outputs:raise ResourceError(9008)
        for item in unspent:
            OutPoint(field_value(item,'txid',str),field_value(item,'vout',int))
            Amount.from_rpc(item['amount']) if 'amount' in item else field_value(item,'amount',int)
        return freeze(value)

    def scan_status(self):
        value=self.node.call('scantxoutset',['status'],authorize_mutation=True)
        if value is None:return None
        progress=field_value(value,'progress',int)
        if not 0<=progress<=100:raise ValidationError(4005)
        return freeze(value)

    def abort_scan(self,*,authorize_abort: bool = False) -> bool:
        if authorize_abort is not True:raise ValidationError(4001)
        value=self.node.call('scantxoutset',['abort'],authorize_mutation=True)
        if type(value) is not bool:raise ValidationError(4005)
        return value

    def iter_wallet_unspent(self,**filters) -> Iterator[WalletUTXO]:
        """Bounded client iteration; no invented server pagination or silent truncation."""
        yield from self.wallet_unspent(**filters)

    @staticmethod
    def total(values: tuple[WalletUTXO,...]) -> Amount:
        """Exact observed-output total; locked/immature value is not available balance."""
        if type(values) is not tuple or len(values)>1000 or any(type(v) is not WalletUTXO for v in values):raise ValidationError(4004)
        if any(v.observation.state!=UTXOState.UNSPENT for v in values):raise FinancialSafetyError(8004)
        return checked_total(v.amount for v in values)


__all__=['WalletUTXOCandidates','OutPoint','UTXOState','UTXOObservation','WalletUTXO','UTXOClient','coinbase_mature','observation_state']
