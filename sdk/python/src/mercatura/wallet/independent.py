# SPDX-License-Identifier: MIT
"""SDK6 wallet identity/session foundation; persistence and spending are separate."""
from dataclasses import dataclass
from enum import Enum
from threading import RLock
import re
import uuid
from mercatura.network import NetworkParameters
from mercatura.errors import ValidationError, CompatibilityError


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


def _root(seed,network):
    secret,public=seed.derive_standard(network.genesis_bytes,0,0,0)
    with secret,public:return public.standard_commitment().hex()


class WalletSession:
    """Explicit session owns a supplied master only after successful open.

    Identity is public metadata, never a backup or synchronization proof. Financial
    execution stays closed until later SDK6 storage/readiness/signing qualification.
    """
    __slots__=('__identity','__master','__lock','__closed')

    def __init__(self,identity,*,master=None):
        if type(identity) is not WalletIdentity:raise ValidationError(4001)
        private=identity.kind in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER)
        if master is not None:
            if not private:raise ValidationError(4001)
            from mercatura.crypto import MasterSeed
            if type(master) is not MasterSeed:raise ValidationError(4001)
            if _root(master,identity.network)!=identity.root_commitment:raise ValidationError(4001)
        self.__lock=RLock();self.__identity=identity;self.__master=master;self.__closed=False

    @classmethod
    def create(cls,kind,network,*,native=None,require_lock=False):
        if type(kind) is not WalletKind or type(network) is not NetworkParameters or type(require_lock) is not bool:raise ValidationError(4001)
        private=kind in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER)
        if not private:
            if native is not None or require_lock:raise ValidationError(4001)
            return cls(WalletIdentity(str(uuid.uuid4()),kind,network))
        from mercatura.crypto import NativeLibrary
        if type(native) is not NativeLibrary:raise CompatibilityError(5004)
        master=native.master_seed(require_lock=require_lock)
        try:
            identity=WalletIdentity(str(uuid.uuid4()),kind,network,_root(master,network))
            return cls(identity,master=master)
        except BaseException:
            master.close();raise

    @property
    def identity(self):return self.__identity

    @property
    def readiness(self):
        with self.__lock:
            loaded=self.__master is not None and not self.__closed
            return SessionReadiness(self.__closed,loaded,False,False,False,False,
                'CLOSED' if self.__closed else 'DURABLE_STORAGE_AND_CHAIN_READINESS_NOT_ESTABLISHED')

    def require_context(self,identity,network):
        with self.__lock:
            if self.__closed or type(identity) is not WalletIdentity or identity!=self.__identity:raise ValidationError(4001)
            if type(network) is not NetworkParameters or network!=self.__identity.network:raise CompatibilityError(5001)

    def close(self):
        with self.__lock:
            if not self.__closed:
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
