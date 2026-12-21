# SPDX-License-Identifier: MIT
"""Explicit network identity and immutable pinned protocol parameters."""
from dataclasses import dataclass
from enum import Enum
import re
from types import MappingProxyType
from typing import Mapping

from ._reference import REFERENCE


def _freeze(value):
    if isinstance(value, dict):
        return MappingProxyType({k: _freeze(v) for k, v in value.items()})
    if isinstance(value, list):
        return tuple(_freeze(v) for v in value)
    return value


PROTOCOL: Mapping[str, object] = _freeze(REFERENCE)
del REFERENCE
# Additional pinned source: src/node/protocol_version.h and primitives/transaction.h.
PROTOCOL_VERSION = 70017
CURRENT_TRANSACTION_VERSION = 2


def _supported_core_version(value: object) -> bool:
    """Allow the pinned Core release and its qualified maintenance candidate."""
    return type(value) is int and value in (10004, 10005)

# Pinned Core src/kernel/chainparams.cpp, default SigNetParams authority script.
DEFAULT_SIGNET_CHALLENGE = bytes.fromhex('5220a61fde7ab59366186f3270da2f342cd7d05ea76b11c885d6711d55c2ae21a997')


class Network(str, Enum):
    MAINNET = 'mainnet'
    TESTNET = 'testnet'
    SIGNET = 'signet'
    REGTEST = 'regtest'


def _height(value):
    if type(value) is not int or not 0 <= value <= 2**63 - 1:
        raise ValueError('height must be a nonnegative signed 64-bit integer')


def _hash(value):
    if not isinstance(value, str) or re.fullmatch('[0-9a-f]{64}', value) is None:
        raise ValueError('genesis hash must be 64 lowercase hexadecimal characters')


@dataclass(frozen=True)
class NetworkParameters:
    network: Network
    genesis_hash: str
    mercahash_v2_height: int | None
    mercaweave_height: int | None
    witness_resource_height: int | None
    signet_challenge: bytes | None = None

    def __post_init__(self):
        if not isinstance(self.network, Network):
            raise ValueError('explicit Network required')
        _hash(self.genesis_hash)
        for height in (self.mercahash_v2_height, self.mercaweave_height, self.witness_resource_height):
            if height is not None:
                _height(height)
                if height >= 2**31 - 1:
                    raise ValueError('activation height exceeds Core configuration range')
        default = PROTOCOL['networks'][self.network.value]
        if self.network not in (Network.REGTEST, Network.SIGNET):
            if any(getattr(self, key) != default[key] for key in
                   ('genesis_hash', 'mercahash_v2_height', 'mercaweave_height', 'witness_resource_height')):
                raise ValueError('public network parameters cannot be overridden')
        if self.network == Network.REGTEST:
            allowed = default['alternative_genesis']
            expected = (allowed['mercahash_v2'], allowed['mining_stress']) if self.mercahash_v2_height == 0 else (default['genesis_hash'],)
            if self.genesis_hash not in expected or self.witness_resource_height is not None:
                raise ValueError('inconsistent or unsupported regtest configuration')
        if self.network == Network.SIGNET:
            if self.genesis_hash != default['genesis_hash']:
                raise ValueError('custom signet challenges retain the pinned genesis')
            if any(getattr(self, k) != default[k] for k in
                   ('mercahash_v2_height', 'mercaweave_height', 'witness_resource_height')):
                raise ValueError('signet activation overrides unsupported by pinned Core')
        if self.signet_challenge is not None:
            if self.network != Network.SIGNET or type(self.signet_challenge) is not bytes or not 1 <= len(self.signet_challenge) <= 10000:
                raise ValueError('invalid explicit signet challenge')

    @property
    def expected_signet_challenge(self) -> bytes | None:
        """Configured identity evidence; never learned from an RPC response."""
        if self.network != Network.SIGNET:return None
        return DEFAULT_SIGNET_CHALLENGE if self.signet_challenge is None else self.signet_challenge

    @property
    def defaults(self) -> Mapping[str, object]:
        """Immutable defaults; configured activations are separate dataclass fields."""
        return PROTOCOL['networks'][self.network.value]

    @property
    def rpc_chain(self) -> str:
        return self.defaults['rpc_chain']

    @property
    def rpc_port(self) -> int:
        return self.defaults['rpc_port']

    @property
    def p2p_port(self) -> int:
        return self.defaults['p2p_port']

    @property
    def bech32_hrp(self) -> str:
        return self.defaults['bech32_hrp']

    @property
    def genesis_bytes(self) -> bytes:
        """Canonical uint256 serialization, distinct from display byte order."""
        return bytes.fromhex(self.genesis_hash)[::-1]

    @property
    def message_start(self) -> bytes:
        if self.signet_challenge is not None:
            import hashlib
            n = len(self.signet_challenge)
            size = bytes([n]) if n < 253 else b'\xfd' + n.to_bytes(2, 'little')
            digest = hashlib.sha256(size + self.signet_challenge).digest()
            return hashlib.sha256(digest).digest()[:4]
        return bytes.fromhex(self.defaults['message_start_hex'])

    def verify_identity(self, rpc_chain: str, genesis_hash: str, *, signet_challenge: bytes | None = None) -> None:
        _hash(genesis_hash)
        if rpc_chain != self.rpc_chain or genesis_hash != self.genesis_hash:
            raise ValueError('node network identity mismatch')
        expected=self.expected_signet_challenge
        if expected is not None and (type(signet_challenge) is not bytes or signet_challenge != expected):
            raise ValueError('signet challenge evidence missing or inconsistent')

    def activation(self, feature: str, height: int) -> bool:
        _height(height)
        if feature not in ('mercahash_v2', 'mercaweave', 'witness_resource'):
            raise ValueError('unknown activation feature')
        at = getattr(self, feature + '_height')
        return at is not None and height >= at

    def capacity_bytes(self, height: int) -> int:
        _height(height)
        schedule = PROTOCOL['consensus']['block_capacity']
        initial = self.defaults['initial_capacity_bytes']
        transition = self.defaults['capacity_4mib_height']
        if transition is not None and height >= transition:
            initial = schedule['initial_bytes']
        doublings = min(height // schedule['doubling_interval_blocks'], schedule['maximum_legacy_schedule_doublings'])
        return min(initial << doublings, schedule['maximum_bytes'])


def network_parameters(network: Network | str) -> NetworkParameters:
    """Select a default profile explicitly; unknown identifiers never fall back."""
    selected = Network(network)
    data = PROTOCOL['networks'][selected.value]
    return NetworkParameters(selected, *(data[key] for key in
        ('genesis_hash', 'mercahash_v2_height', 'mercaweave_height', 'witness_resource_height')))


__all__ = ['Network', 'NetworkParameters', 'network_parameters', 'PROTOCOL',
           'PROTOCOL_VERSION', 'CURRENT_TRANSACTION_VERSION']
