# SPDX-License-Identifier: MIT
"""Public wallet identity persistence. Never stores plaintext private material."""
import json
import os
from pathlib import Path
import sqlite3
import stat
from threading import RLock
from mercatura.errors import ValidationError,WalletError,ResourceError,CompatibilityError
from mercatura.network import Network,NetworkParameters
from .independent import WalletIdentity,WalletKind,WalletSession

APPLICATION_ID=0x4d435750
SCHEMA_VERSION=1
SCHEMA=(
    'CREATE TABLE wallet_identity (singleton INTEGER PRIMARY KEY CHECK(singleton=1),id TEXT NOT NULL UNIQUE CHECK(length(id)=36),payload TEXT NOT NULL CHECK(length(payload)<=4096))',
    "CREATE TRIGGER immutable_identity_update BEFORE UPDATE ON wallet_identity BEGIN SELECT RAISE(ABORT,'immutable wallet identity'); END",
    "CREATE TRIGGER immutable_identity_delete BEFORE DELETE ON wallet_identity BEGIN SELECT RAISE(ABORT,'immutable wallet identity'); END",
)


def _path(value):
    if not isinstance(value,(str,Path)):raise ValidationError(4001)
    path=Path(value)
    if not 1<=len(str(path))<=4096 or "\x00" in str(path):raise ValidationError(4001)
    if not path.is_absolute() or path.parent.resolve()!=path.parent:raise ValidationError(4001)
    parent=path.parent.stat()
    if not stat.S_ISDIR(parent.st_mode) or parent.st_uid!=os.getuid() or stat.S_IMODE(parent.st_mode)&0o077:
        raise ValidationError(4001)
    return path


def _file(path):
    value=path.lstat()
    if not stat.S_ISREG(value.st_mode) or value.st_nlink!=1 or value.st_uid!=os.getuid() or stat.S_IMODE(value.st_mode)&0o077:
        raise ValidationError(4001)
    return value.st_dev,value.st_ino


def _encode(identity):
    network=identity.network
    value=dict(wallet_id=identity.wallet_id,kind=identity.kind.value,root_commitment=identity.root_commitment,
        network=dict(network=network.network.value,genesis_hash=network.genesis_hash,
            mercahash_v2_height=network.mercahash_v2_height,mercaweave_height=network.mercaweave_height,
            witness_resource_height=network.witness_resource_height,
            signet_challenge=None if network.signet_challenge is None else network.signet_challenge.hex()))
    return json.dumps(value,sort_keys=True,separators=(',',':'))


def _decode(value):
    try:
        if type(value) is not str or len(value)>4096:raise ValueError()
        data=json.loads(value);network=data['network'];network['network']=Network(network['network'])
        if network['signet_challenge'] is not None:network['signet_challenge']=bytes.fromhex(network['signet_challenge'])
        identity=WalletIdentity(data['wallet_id'],WalletKind(data['kind']),NetworkParameters(**network),data['root_commitment'])
        if _encode(identity)!=value:raise ValueError()
        return identity
    except (ValueError,TypeError,KeyError,ValidationError):raise WalletError(6008) from None


class WalletDatabase:
    """One immutable identity per wallet file; future financial tables are separate.

    A public identity is not a private-key backup or proof of synchronization.
    Existing files are never silently reinitialized, overwritten or reassigned.
    """
    def __init__(self,path,*,identity=None,busy_timeout_ms=5000):
        if type(busy_timeout_ms) is not int or not 0<=busy_timeout_ms<=60000:raise ValidationError(4001)
        if identity is not None and type(identity) is not WalletIdentity:raise ValidationError(4001)
        self.__lock=RLock();self.__db=None;self.__closed=True
        try:
            self.__path=_path(path)
            if identity is not None:
                fd=os.open(self.__path,os.O_CREAT|os.O_EXCL|os.O_WRONLY|os.O_NOFOLLOW,0o600)
                try:os.fsync(fd)
                finally:os.close(fd)
                parent=os.open(self.__path.parent,os.O_RDONLY|os.O_DIRECTORY)
                try:os.fsync(parent)
                finally:os.close(parent)
            before=_file(self.__path)
            db=sqlite3.connect(str(self.__path),timeout=busy_timeout_ms/1000,isolation_level=None,check_same_thread=False)
            self.__db=db
            if _file(self.__path)!=before:raise WalletError(6008)
            db.execute('PRAGMA foreign_keys=ON');db.execute('PRAGMA trusted_schema=OFF')
            db.execute('PRAGMA synchronous=FULL');db.execute('PRAGMA busy_timeout='+str(busy_timeout_ms))
            db.execute('BEGIN IMMEDIATE')
            try:
                version=db.execute('PRAGMA user_version').fetchone()[0]
                application=db.execute('PRAGMA application_id').fetchone()[0]
                if identity is not None:
                    if version or application or db.execute("SELECT 1 FROM sqlite_master LIMIT 1").fetchone():raise WalletError(6008)
                    for statement in SCHEMA:db.execute(statement)
                    db.execute('INSERT INTO wallet_identity VALUES(1,?,?)',(identity.wallet_id,_encode(identity)))
                    db.execute('PRAGMA application_id='+str(APPLICATION_ID));db.execute('PRAGMA user_version=1')
                elif version!=SCHEMA_VERSION or application!=APPLICATION_ID:raise CompatibilityError(5009)
                schema=dict(db.execute("SELECT name,sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY name LIMIT 16"))
                if schema!={statement.split()[2]:statement for statement in SCHEMA}:raise CompatibilityError(5009)
                row=db.execute("SELECT CASE WHEN length(id)=36 THEN id ELSE NULL END,CASE WHEN typeof(payload)='text' AND length(payload)<=4096 THEN payload ELSE NULL END FROM wallet_identity WHERE singleton=1").fetchone()
                if row is None:raise WalletError(6008)
                self.__identity=_decode(row[1])
                if self.__identity.wallet_id!=row[0]:raise WalletError(6008)
                db.execute('COMMIT')
            except BaseException:
                if db.in_transaction:db.execute('ROLLBACK')
                raise
            self.__closed=False
        except (OSError,sqlite3.DatabaseError):
            if self.__db is not None:self.__db.close()
            raise ResourceError(9008) from None
        except BaseException:
            if self.__db is not None:self.__db.close()
            raise

    @property
    def identity(self):
        with self.__lock:
            if self.__closed:raise WalletError(6003)
            return self.__identity

    def open_session(self,expected_identity,network,*,master=None):
        with self.__lock:
            identity=self.identity
            if type(expected_identity) is not WalletIdentity or expected_identity!=identity:raise WalletError(6011)
            if type(network) is not NetworkParameters or network!=identity.network:raise WalletError(6010)
            return WalletSession(identity,master=master)

    def close(self):
        with self.__lock:
            if self.__db is not None:self.__db.close();self.__db=None
            self.__closed=True

    def __enter__(self):
        _=self.identity;return self

    def __exit__(self,*unused):self.close()

    def __del__(self):
        try:self.close()
        except BaseException:pass
