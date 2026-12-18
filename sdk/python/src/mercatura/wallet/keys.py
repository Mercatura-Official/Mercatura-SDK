# SPDX-License-Identifier: MIT
"""Durable Standard PQ key coordinates; no address distribution or private export."""
from dataclasses import dataclass,field
import re
import uuid
from mercatura.network import NetworkParameters
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError
from .independent import WalletSession
from .independent_store import WalletDatabase


def coordinate(value,maximum=4294967295):
    if type(value) is not int or not 0<=value<=maximum:raise ValidationError(4001)
    return value


def operation_id(value):
    if type(value) is not str or re.fullmatch('[A-Za-z0-9_.:-]{1,128}',value) is None:raise ValidationError(4001)


@dataclass(frozen=True)
class PublicKeyRecord:
    sequence: int
    record_id: str
    operation: str
    origin: str
    account: int|None
    branch: int|None
    index: int|None
    state: str
    public_key: bytes|None=field(repr=False)
    commitment: str|None

    @property
    def scheme(self):return 'STANDARD_PQ'

    def __post_init__(self):
        try:
            parsed=uuid.UUID(self.record_id)
            valid=str(parsed)==self.record_id and parsed.version==4
        except (ValueError,TypeError,AttributeError):valid=False
        if not valid:raise WalletError(6008)
        if type(self.sequence) is not int or self.sequence<1 or self.origin not in ('DERIVED','IMPORTED') or self.state not in ('PENDING','READY'):raise WalletError(6008)
        if self.origin=='DERIVED':
            try:coordinate(self.account);coordinate(self.branch,1);coordinate(self.index)
            except ValidationError:raise WalletError(6008) from None
        elif any(v is not None for v in (self.account,self.branch,self.index)):raise WalletError(6008)
        if self.state=='READY':
            if type(self.public_key) is not bytes or len(self.public_key)!=1952 or type(self.commitment) is not str or re.fullmatch('[0-9a-f]{64}',self.commitment) is None:raise WalletError(6008)
        elif self.public_key is not None or self.commitment is not None:raise WalletError(6008)


class KeyManager:
    def __init__(self,session,database):
        if type(session) is not WalletSession or type(database) is not WalletDatabase:raise ValidationError(4001)
        session.require_context(database.identity,database.identity.network)
        self._session=session;self._database=database;session._bind_store(database)

    def _context(self):
        identity=self._database.identity;self._session.require_context(identity,identity.network)

    def derive(self,operation,*,account=0,branch=0):
        from .recovery_state import require_issuance
        with self._database._atomic(write=False) as db:require_issuance(db)
        operation_id(operation);coordinate(account);coordinate(branch,1);self._context()
        with self._session._private_material() as master:
            self._database.reserve_key(operation,account,branch)
            record=PublicKeyRecord(*self._database.key_record(operation))
            secret,public=master.derive_standard(self._database.identity.network.genesis_bytes,account,branch,record.index,require_lock=self._session._requires_locked_memory)
            with secret,public:
                data=public.export();commitment=public.standard_commitment().hex()
            self._database.finish_key(operation,data,commitment)
            return PublicKeyRecord(*self._database.key_record(operation))

    def import_child_seed(self,operation,seed,*,network,authorize=False):
        operation_id(operation);self._context()
        if authorize is not True:raise FinancialSafetyError(8011)
        if type(network) is not NetworkParameters or network!=self._database.identity.network:raise WalletError(6010)
        if self._database.vault() is not None:raise WalletError(6014)
        with self._session._private_material() as master:
            child=master._owner.master_seed(seed,require_lock=self._session._requires_locked_memory)
            try:
                secret,public=child.keypair()
                with secret,public:data=public.export();commitment=public.standard_commitment().hex()
                retained=self._session._retain_import(commitment,child)
                if retained:child=None
                try:self._database.finish_key(operation,data,commitment,imported=True)
                except BaseException:
                    if retained:self._session._drop_import(commitment)
                    raise
                return PublicKeyRecord(*self._database.key_record(operation))
            finally:
                if child is not None:child.close()

    def page(self,*,after=0,limit=None):
        self._context()
        return tuple(PublicKeyRecord(*row) for row in self._database.key_page(after=after,limit=limit))
