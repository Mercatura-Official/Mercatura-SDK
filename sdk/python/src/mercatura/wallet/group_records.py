# SPDX-License-Identifier: MIT
"""Exact Core public group metadata and monitoring grammar; no private export."""
from dataclasses import dataclass,field
import hmac
import struct
from mercatura.crypto import NativeLibrary,MasterSeed
from mercatura.errors import ValidationError,WalletError,ResourceError
from mercatura.network import NetworkParameters
from mercatura.transactions.ordered import compact
from mercatura.transactions.wire import WireReader
from .keys import coordinate

MAX_RECORDS=4096
MAX_FILE_BYTES=8179815
MONITORING_CONTEXT=b'Mercatura/PQGroupMonitoring/v1'


@dataclass(frozen=True)
class GroupEntry:
    account: int
    purpose: int
    group: int
    position: int
    public_key: bytes=field(repr=False)
    nonce: bytes=field(repr=False)

    def __post_init__(self):
        coordinate(self.account);coordinate(self.purpose,2);coordinate(self.group);coordinate(self.position,63)
        if type(self.public_key) is not bytes or len(self.public_key)!=1952 or type(self.nonce) is not bytes or len(self.nonce)!=32:raise ValidationError(4001)

    def encode(self) -> bytes:
        return struct.pack('<IBII',self.account,self.purpose,self.group,self.position)+self.public_key+self.nonce


@dataclass(frozen=True)
class GroupRecords:
    network: NetworkParameters
    entries: tuple[GroupEntry,...]
    mac: bytes=field(repr=False)

    def __post_init__(self):
        if type(self.network) is not NetworkParameters or type(self.entries) is not tuple or not 1<=len(self.entries)<=MAX_RECORDS or any(type(row) is not GroupEntry for row in self.entries) or type(self.mac) is not bytes or len(self.mac)!=48:raise ValidationError(4001)
        next_position={};keys={};scripts=set()
        for row in self.entries:
            account=(row.account,row.purpose);position=next_position.get(account,0)
            if (row.group,row.position)!=(position//64,position%64):raise WalletError(6008)
            next_position[account]=position+1
            group=(*account,row.group)
            if group in keys and keys[group]!=row.public_key:raise WalletError(6008)
            keys[group]=row.public_key
            # Equal key/nonce means the same script on this bound network.
            identity=(row.public_key,row.nonce)
            if identity in scripts:raise WalletError(6008)
            scripts.add(identity)

    @property
    def metadata(self) -> bytes:
        return struct.pack('<II',1,1)+self.network.genesis_bytes+compact(len(self.entries))+b''.join(row.encode() for row in self.entries)

    @property
    def serialized(self) -> bytes:
        return self.metadata+self.mac

    def encode(self) -> bytes:
        return b'MCAPQGRP'+struct.pack('<I',1)+self.serialized

    @classmethod
    def parse(cls,data: bytes,network: NetworkParameters) -> 'GroupRecords':
        if type(data) is not bytes or not 2098<=len(data)<=MAX_FILE_BYTES or type(network) is not NetworkParameters:raise ValidationError(4005)
        reader=WireReader(data,maximum=MAX_FILE_BYTES)
        if reader.take(8)!=b'MCAPQGRP' or reader.integer(4)!=1 or reader.integer(4)!=1 or reader.integer(4)!=1:raise WalletError(6008)
        if reader.take(32)!=network.genesis_bytes:raise WalletError(6010)
        count=reader.compact(MAX_RECORDS)
        if not count or len(data)-reader.position!=count*1997+48:raise WalletError(6008)
        entries=tuple(GroupEntry(reader.integer(4),reader.integer(1),reader.integer(4),reader.integer(4),reader.take(1952),reader.take(32)) for _ in range(count))
        result=cls(network,entries,reader.take(48))
        if reader.position!=len(data) or result.encode()!=data:raise WalletError(6008)
        return result

    def verify_public(self,native: NativeLibrary) -> None:
        if type(native) is not NativeLibrary:raise ValidationError(4001)
        scripts=set()
        for row in self.entries:
            with native.public_key(row.public_key) as public:
                program=public.mercaweave_commitment(self.network.genesis_bytes,row.nonce)
            if program in scripts:raise WalletError(6008)
            scripts.add(program)

    def verify_private(self,master: MasterSeed,*,maximum_groups: int=64,require_lock: bool=False) -> None:
        if type(master) is not MasterSeed or type(require_lock) is not bool:raise ValidationError(4001)
        coordinate(maximum_groups,MAX_RECORDS)
        if not maximum_groups:raise ValidationError(4001)
        groups={(row.account,row.purpose,row.group) for row in self.entries}
        if len(groups)>maximum_groups:raise ResourceError(9008)
        if not hmac.compare_digest(master.group_records_mac(self.network.genesis_bytes,self.metadata),self.mac):raise WalletError(6009)
        # Bounded by the approved record-object and explicit per-operation group budget.
        expected={}
        for row in self.entries:
            coordinate_key=(row.account,row.purpose,row.group)
            if coordinate_key not in expected:
                secret,public=master.derive_mercaweave(self.network.genesis_bytes,*coordinate_key,require_lock=require_lock)
                with secret,public:expected[coordinate_key]=public.export()
            if expected[coordinate_key]!=row.public_key or master.address_nonce(self.network.genesis_bytes,*coordinate_key,row.position)!=row.nonce:raise WalletError(6008)


@dataclass(frozen=True)
class MonitoringCertificate:
    public_key: bytes=field(repr=False)
    signature: bytes=field(repr=False)

    def __post_init__(self):
        if type(self.public_key) is not bytes or len(self.public_key)!=1952 or type(self.signature) is not bytes or len(self.signature)!=3309:raise ValidationError(4001)

    def encode(self) -> bytes:
        return struct.pack('<I',1)+self.public_key+self.signature

    @classmethod
    def parse(cls,data: bytes) -> 'MonitoringCertificate':
        if type(data) is not bytes or len(data)!=5265 or data[:4]!=struct.pack('<I',1):raise WalletError(6008)
        return cls(data[4:1956],data[1956:])

    def verify(self,records: GroupRecords,native: NativeLibrary,*,trusted_commitment: bytes) -> None:
        if type(records) is not GroupRecords or type(native) is not NativeLibrary or type(trusted_commitment) is not bytes or len(trusted_commitment)!=32:raise ValidationError(4001)
        with native.public_key(self.public_key) as public:
            if not hmac.compare_digest(public.standard_commitment(),trusted_commitment):raise WalletError(6009)
            if not public.verify(records.serialized,self.signature,context=MONITORING_CONTEXT):raise WalletError(6009)
        records.verify_public(native)
