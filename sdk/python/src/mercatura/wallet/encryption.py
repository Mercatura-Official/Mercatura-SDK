# SPDX-License-Identifier: MIT
"""Authenticated native custody, explicit unlocking and generation-bound sessions."""
from contextlib import contextmanager
import hashlib
from threading import RLock,Timer
import uuid
import time
from mercatura.crypto import NativeLibrary
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError
from .independent import WalletKind,WalletSession,WalletIdentity
from .independent_store import WalletDatabase,_encode
from .keys import KeyManager,PublicKeyRecord,operation_id


def custody_context(identity,record_id,kind):
    if type(identity) is not WalletIdentity:raise ValidationError(4001)
    if type(kind) is not int or kind not in (0,1,2):raise ValidationError(4001)
    try:
        record=uuid.UUID(record_id)
        if str(record)!=record_id or record.version!=4:raise ValueError()
    except (ValueError,TypeError,AttributeError):raise ValidationError(4001) from None
    # _encode is canonical and binds the entire immutable identity/network configuration.
    network=hashlib.sha256(_encode(identity).encode('ascii')).digest()
    return b'SDK6CTX1'+uuid.UUID(identity.wallet_id).bytes+identity.network.genesis_bytes+network+record.bytes+kind.to_bytes(4,'little')+b'\x01\0\0\0'


class EncryptedWallet:
    """Open locked; explicit password unlock. No plaintext private persistence.

    Password changes lock this session; other sessions fail on their next custody
    operation through durable generation checks. Earlier backups retain their old
    password: changing a password cannot revoke independently retained snapshots.
    """
    def __init__(self,database,native,*,automatic_lock_seconds=300,require_lock=False):
        if type(database) is not WalletDatabase or type(native) is not NativeLibrary or type(require_lock) is not bool:raise ValidationError(4001)
        if type(automatic_lock_seconds) is not int or not 0<=automatic_lock_seconds<=86400:raise ValidationError(4001)
        if database.identity.kind not in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER):raise WalletError(6014)
        native._require(64|32)
        self._db=database;self._native=native;self._require_lock=require_lock;self._timeout=automatic_lock_seconds
        self._mutex=RLock();self._key=None;self._generation=None;self._timer=None;self._deadline=None;self._timer_token=None;self._closed=False
        self._session=WalletSession(database.identity,require_lock=require_lock)

    @classmethod
    def create(cls,path,network,password,*,native,kind=WalletKind.PRIVATE,automatic_lock_seconds=300,require_lock=False):
        if kind not in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER):raise WalletError(6014)
        with WalletSession.create(kind,network,native=native,require_lock=require_lock) as session:
            db=WalletDatabase(path,identity=session.identity)
            try:
                wallet=cls(db,native,automatic_lock_seconds=automatic_lock_seconds,require_lock=require_lock)
                record=str(uuid.uuid4())
                with native.wallet_key(require_lock=require_lock) as key,session._private_material() as master:
                    wrapped=key.wrap(password,custody_context(db.identity,record,0));encrypted=key.seal_seed(master,custody_context(db.identity,record,1))
                    db.initialize_vault(record,wrapped,encrypted)
                return wallet
            except BaseException:
                db.close();raise

    @property
    def identity(self):return self._db.identity

    @property
    def session(self):
        with self._mutex:
            self._check_open();return self._session

    @property
    def database(self):return self._db

    def _check_open(self):
        if self._closed:raise WalletError(6003)

    def unlock(self,password):
        with self._mutex:
            self._check_open();self.lock()
            snapshot=self._db.vault()
            if snapshot is None:raise WalletError(6006)
            record,generation,wrapped,encrypted=snapshot
            key=self._native.unwrap_wallet_key(password,custody_context(self.identity,record,0),wrapped,require_lock=self._require_lock)
            master=None;session=None
            try:
                master=key.open_seed(custody_context(self.identity,record,1),encrypted,require_lock=self._require_lock)
                session=WalletSession(self.identity,master=master,require_lock=self._require_lock);master=None
                deadline=time.monotonic()+self._timeout if self._timeout else None
                session._bind_store(self._db);session._bind_custody(generation,deadline)
                self._db.require_generation(generation)
                self._session.close();self._session=session;session=None;self._key=key;key=None;self._generation=generation;self._deadline=deadline
                if self._timeout:
                    self._timer_token=object()
                    self._timer=Timer(self._timeout,self._expire,args=(self._timer_token,));self._timer.daemon=True;self._timer.start()
            finally:
                if session is not None:session.close()
                if master is not None:master.close()
                if key is not None:key.close()

    def _expire(self,token):
        with self._mutex:
            if not self._closed and token is self._timer_token:self.lock()

    def lock(self):
        with self._mutex:
            self._check_open()
            if self._timer is not None:self._timer.cancel();self._timer=None
            self._session.close();self._session=WalletSession(self.identity,require_lock=self._require_lock)
            if self._key is not None:self._key.close();self._key=None
            self._generation=None;self._deadline=None;self._timer_token=None

    @contextmanager
    def _custody(self):
        with self._mutex:
            self._check_open()
            if self._deadline is not None and time.monotonic()>=self._deadline:self.lock()
            if self._key is None:raise WalletError(6004)
            self._db.require_generation(self._generation)
            yield self._key

    def derive(self,operation,*,account=0,branch=0):
        with self._custody():return KeyManager(self._session,self._db).derive(operation,account=account,branch=branch)

    def import_child_seed(self,operation,seed,*,authorize=False):
        operation_id(operation)
        if authorize is not True:raise FinancialSafetyError(8011)
        with self._native.master_seed(seed,require_lock=self._require_lock) as child:
            return self.import_native_child(operation,child,authorize=True)

    def import_native_child(self,operation,child,*,authorize=False):
        from mercatura.crypto import MasterSeed
        operation_id(operation)
        if authorize is not True:raise FinancialSafetyError(8011)
        if type(child) is not MasterSeed or child._owner is not self._native:raise ValidationError(4001)
        with self._custody() as key:
            secret,public=child.keypair(require_lock=self._require_lock)
            with secret,public:data=public.export();commitment=public.standard_commitment().hex()
            self._db.reserve_import(operation,self._generation)
            record=PublicKeyRecord(*self._db.key_record(operation))
            encrypted=key.seal_seed(child,custody_context(self.identity,record.record_id,2))
            self._db.finish_encrypted_import(operation,data,commitment,encrypted,self._generation)
            return PublicKeyRecord(*self._db.key_record(operation))

    @contextmanager
    def imported_seed(self,record):
        if type(record) is not PublicKeyRecord or record.origin!='IMPORTED' or record.state!='READY':raise ValidationError(4001)
        with self._custody() as key:
            if self._db.key_record(record.operation)!=tuple(getattr(record,n) for n in record.__dataclass_fields__):raise WalletError(6011)
            encrypted=self._db.encrypted_import(record.sequence)
            with key.open_seed(custody_context(self.identity,record.record_id,2),encrypted,require_lock=self._require_lock) as seed:
                secret,public=seed.keypair()
                with secret,public:
                    if public.export()!=record.public_key:raise WalletError(6008)
                yield seed

    def change_password(self,old_password,new_password,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        with self._mutex:
            self._check_open();snapshot=self._db.vault()
            if snapshot is None:raise WalletError(6006)
            record,generation,wrapped,encrypted=snapshot;context=custody_context(self.identity,record,0)
            with self._native.unwrap_wallet_key(old_password,context,wrapped,require_lock=self._require_lock) as key:
                # Verify the authenticated seed and original identity before changing custody.
                with key.open_seed(custody_context(self.identity,record,1),encrypted,require_lock=self._require_lock) as master:
                    with WalletSession(self.identity,master=master,require_lock=self._require_lock):pass
                new_wrapped=key.wrap(new_password,context)
            self._db.rewrap_vault(generation,wrapped,new_wrapped);self.lock()

    def close(self):
        with self._mutex:
            if not self._closed:
                self.lock();self._session.close();self._db.close();self._closed=True

    def __enter__(self):self._check_open();return self
    def __exit__(self,*unused):self.close()
    def __repr__(self):return 'EncryptedWallet(opaque custody)'
