# SPDX-License-Identifier: MIT
"""Exact, bounded exchange foundation identities and local lifecycle observations."""
from dataclasses import dataclass,field
import json
import re
from mercatura.errors import ValidationError
from mercatura.network import NetworkParameters
from mercatura.rpc.models import freeze


def identifier(value):
    if type(value) is not str or re.fullmatch(r'[A-Za-z0-9._:-]{1,128}',value) is None:raise ValidationError(4005)
    return value


def canonical(value):
    budget=[0,0]
    def check(item,depth=0):
        budget[0]+=1
        if budget[0]>8192:raise ValidationError(4005)
        if depth>16:raise ValidationError(4005)
        if item is None or type(item) is bool:return
        if type(item) is int:
            if not -2**63<=item<2**63:raise ValidationError(4005)
            return
        if type(item) is str:
            if len(item)>4096 or '\x00' in item:raise ValidationError(4005)
            budget[1]+=len(item)
            if budget[1]>262144:raise ValidationError(4005)
            return
        if type(item) in (list,tuple):
            if len(item)>4096:raise ValidationError(4005)
            for child in item:check(child,depth+1)
            return
        if type(item) is dict:
            if len(item)>4096 or any(type(k) is not str or len(k)>128 for k in item):raise ValidationError(4005)
            for child in item.values():check(child,depth+1)
            return
        raise ValidationError(4005)  # No binary floating-point or arbitrary objects.
    check(value)
    result=json.dumps(value,ensure_ascii=True,allow_nan=False,sort_keys=True,separators=(',',':'))
    if len(result)>262144:raise ValidationError(4005)
    return result


def network_scope(network):
    if type(network) is not NetworkParameters:raise ValidationError(4020)
    return dict(network=network.network.value,genesis=network.genesis_hash,
        signet_challenge=network.expected_signet_challenge.hex() if network.expected_signet_challenge else None,
        mercahash_v2_height=network.mercahash_v2_height,mercaweave_height=network.mercaweave_height,
        witness_resource_height=network.witness_resource_height,core_version=10004)


@dataclass(frozen=True)
class ExchangeIdentity:
    instance_id: str
    network: NetworkParameters
    def __post_init__(self):identifier(self.instance_id);network_scope(self.network)


@dataclass(frozen=True)
class ExchangePolicy:
    deposit_confirmations: int=24
    enable_batching: bool=False
    automatic_sweeping: bool=False
    automatic_replenishment: bool=False
    automatic_cold_transfers: bool=False
    def __post_init__(self):
        if type(self.deposit_confirmations) is not int or not 1<=self.deposit_confirmations<=1000000:raise ValidationError(4005)
        if type(self.enable_batching) is not bool or type(self.automatic_sweeping) is not bool:raise ValidationError(4005)
        # SDK4.12 sweeping additionally requires per-source opt-in, immutable job
        # authorization and one-time claims; this flag alone executes nothing.
        if any(value is not False for value in (self.automatic_replenishment,self.automatic_cold_transfers)):raise ValidationError(4005)


@dataclass(frozen=True)
class Operation:
    operation_id: str
    node_id: str
    kind: str
    state: str
    details: object=field(repr=False)
    @classmethod
    def from_row(cls,row):return cls(row[0],row[1],row[2],row[3],freeze(json.loads(row[4])))


@dataclass(frozen=True)
class OperationClaim:
    operation_id: str
    token: str=field(repr=False)
    def __post_init__(self):
        identifier(self.operation_id)
        if type(self.token) is not str or re.fullmatch(r'[0-9a-f]{32}',self.token) is None:raise ValidationError(4005)


@dataclass(frozen=True)
class NodeObservation:
    node_id: str
    connected: bool
    synchronized: bool
    tip: str
    height: int
    financially_ready: bool=field(default=False,init=False)
