# SPDX-License-Identifier: MIT
"""SDK6 wallet identity/session foundation; persistence and spending are separate."""
from dataclasses import dataclass
from contextlib import contextmanager
from enum import Enum
from threading import RLock
import re
import uuid
import time
from mercatura.network import NetworkParameters
from mercatura.errors import ValidationError, CompatibilityError, WalletError,ResourceError,MercaturaError


class WalletKind(str, Enum):
    PRIVATE='PRIVATE'
    WATCH_ONLY='WATCH_ONLY'
    OFFLINE_SIGNER='OFFLINE_SIGNER'
    RPC_BACKED='RPC_BACKED'


@dataclass(frozen=True)
class WalletIdentity:
    wallet_id: str
    kind: WalletKind
    network: NetworkParameters
    root_commitment: str | None = None

    def __post_init__(self):
        try:
            parsed=uuid.UUID(self.wallet_id)
            valid=str(parsed)==self.wallet_id and parsed.version==4
        except (ValueError,TypeError,AttributeError):valid=False
        if not valid or type(self.kind) is not WalletKind or type(self.network) is not NetworkParameters:
            raise ValidationError(4001)
        private=self.kind in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER)
        if private:
            if type(self.root_commitment) is not str or not re.fullmatch('[0-9a-f]{64}',self.root_commitment):raise ValidationError(4001)
        elif self.root_commitment is not None:raise ValidationError(4001)


@dataclass(frozen=True)
class SessionReadiness:
    closed: bool
    private_key_loaded: bool
    can_derive: bool
    can_sign_transaction: bool
    can_broadcast: bool
    financial_ready: bool
    reason: str


def _root(seed,network,require_lock=False):
    secret,public=seed.derive_standard(network.genesis_bytes,0,0,0,require_lock=require_lock)
    with secret,public:return public.standard_commitment().hex()


class WalletSession:
    """Explicit session owns a supplied master only after successful open.

    Identity is public metadata, never a backup or synchronization proof. Financial
    execution stays closed until later SDK6 storage/readiness/signing qualification.
    """
    __slots__=('__identity','__master','__lock','__closed','__imports','__import_limit','__store','__require_lock','__custody_generation','__deadline')

    def __init__(self,identity,*,master=None,maximum_loaded_imports=64,require_lock=False):
        if type(require_lock) is not bool:raise ValidationError(4001)
        if type(maximum_loaded_imports) is not int or not 1<=maximum_loaded_imports<=4096:raise ValidationError(4001)
        if type(identity) is not WalletIdentity:raise ValidationError(4001)
        private=identity.kind in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER)
        if require_lock and not private:raise ValidationError(4001)
        if master is not None:
            if not private:raise ValidationError(4001)
            from mercatura.crypto import MasterSeed
            if type(master) is not MasterSeed:raise ValidationError(4001)
            if require_lock and not master.memory_locked:raise ResourceError(9008)
            if _root(master,identity.network,require_lock)!=identity.root_commitment:raise ValidationError(4001)
        self.__custody_generation=None;self.__deadline=None;self.__lock=RLock();self.__imports={};self.__import_limit=maximum_loaded_imports;self.__store=None;self.__require_lock=require_lock;self.__identity=identity;self.__master=master;self.__closed=False

    @classmethod
    def create(cls,kind,network,*,native=None,require_lock=False,maximum_loaded_imports=64):
        if type(kind) is not WalletKind or type(network) is not NetworkParameters or type(require_lock) is not bool:raise ValidationError(4001)
        private=kind in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER)
        if not private:
            if native is not None or require_lock:raise ValidationError(4001)
            return cls(WalletIdentity(str(uuid.uuid4()),kind,network),maximum_loaded_imports=maximum_loaded_imports)
        from mercatura.crypto import NativeLibrary
        if type(native) is not NativeLibrary:raise CompatibilityError(5004)
        master=native.master_seed(require_lock=require_lock)
        try:
            identity=WalletIdentity(str(uuid.uuid4()),kind,network,_root(master,network,require_lock))
            return cls(identity,master=master,maximum_loaded_imports=maximum_loaded_imports,require_lock=require_lock)
        except BaseException:
            master.close();raise

    @property
    def identity(self):return self.__identity

    @property
    def readiness(self):
        with self.__lock:
            loaded=self.__master is not None and not self.__closed
            durable=False
            if self.__store is not None:
                try:
                    durable=self.__store.identity==self.__identity
                    if self.__store.vault() is not None:self.__store.require_generation(self.__custody_generation)
                except MercaturaError:durable=False
            if self.__deadline is not None and time.monotonic()>=self.__deadline:loaded=False
            return SessionReadiness(self.__closed,loaded,loaded and durable,False,False,False,
                'CLOSED' if self.__closed else 'DURABLE_STORAGE_AND_CHAIN_READINESS_NOT_ESTABLISHED')

    def require_context(self,identity,network):
        with self.__lock:
            if self.__closed or type(identity) is not WalletIdentity or identity!=self.__identity:raise ValidationError(4001)
            if type(network) is not NetworkParameters or network!=self.__identity.network:raise CompatibilityError(5001)

    @contextmanager
    def _private_material(self):
        with self.__lock:
            if self.__closed:raise WalletError(6003)
            if self.__identity.kind not in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER):raise WalletError(6014)
            if self.__master is None:raise WalletError(6004)
            if self.__deadline is not None and time.monotonic()>=self.__deadline:
                self.close();raise WalletError(6004)
            if self.__store is not None:
                if self.__store.vault() is not None:self.__store.require_generation(self.__custody_generation)
            yield self.__master

    @property
    def _requires_locked_memory(self):return self.__require_lock

    def _bind_store(self,store):
        with self.__lock:
            self.require_context(store.identity,store.identity.network)
            self.__store=store

    def _bind_custody(self,generation,deadline=None):
        with self.__lock:
            if self.__store is None:raise WalletError(6008)
            self.__store.require_generation(generation)
            self.__custody_generation=generation;self.__deadline=deadline

    def _retain_import(self,commitment,seed):
        if commitment in self.__imports:return False
        if len(self.__imports)>=self.__import_limit:raise ResourceError(9008)
        self.__imports[commitment]=seed
        return True

    def _drop_import(self,commitment):
        seed=self.__imports.pop(commitment,None)
        if seed is not None:seed.close()

    def close(self):
        with self.__lock:
            if not self.__closed:
                for seed in self.__imports.values():seed.close()
                self.__imports.clear()
                if self.__master is not None:self.__master.close();self.__master=None
                self.__closed=True

    def __enter__(self):
        self.require_context(self.__identity,self.__identity.network);return self

    def __exit__(self,*unused):self.close()

    def __del__(self):
        try:self.close()
        except BaseException:pass

    def __repr__(self):return 'WalletSession(public_identity, opaque_private_state)'

    def __reduce_ex__(self,protocol):raise TypeError('Wallet sessions cannot be serialized')
