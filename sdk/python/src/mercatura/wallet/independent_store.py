# SPDX-License-Identifier: MIT
"""Public wallet identity persistence. Never stores plaintext private material."""
import json
import uuid
from contextlib import contextmanager
import os
from pathlib import Path
import sqlite3
import stat
import shutil
import time
from threading import RLock
from mercatura.errors import ValidationError,WalletError,ResourceError,CompatibilityError
from mercatura.network import Network,NetworkParameters
from .storage_policy import WalletStoragePolicy
from .storage_schema import FINANCIAL_SCHEMA
from .sync_schema import SYNC_SCHEMA,SYNC_SCHEMA_V7
from .signing_schema import SIGNING_SCHEMA
from .psbt_schema import PSBT_SCHEMA,PSBT_SCHEMA_V12
from .submission_schema import SUBMISSION_SCHEMA
from .group_schema import ADDRESS_TABLE,GROUP_SCHEMA,GROUP_PROOF_SCHEMA,migrate_addresses
from .checkpoint_integrity import record as record_cursor_integrity
from .independent import WalletIdentity,WalletKind,WalletSession

APPLICATION_ID=0x4d435750
SCHEMA_VERSION=16
SCHEMA=(
    'CREATE TABLE wallet_identity (singleton INTEGER PRIMARY KEY CHECK(singleton=1),id TEXT NOT NULL UNIQUE CHECK(length(id)=36),payload TEXT NOT NULL CHECK(length(payload)<=4096))',
    "CREATE TRIGGER immutable_identity_update BEFORE UPDATE ON wallet_identity BEGIN SELECT RAISE(ABORT,'immutable wallet identity'); END",
    "CREATE TRIGGER immutable_identity_delete BEFORE DELETE ON wallet_identity BEGIN SELECT RAISE(ABORT,'immutable wallet identity'); END",
)

SCHEMA_V1=SCHEMA
SCHEMA=SCHEMA+(
    'CREATE TABLE key_counters (account INTEGER NOT NULL CHECK(account BETWEEN 0 AND 4294967295),branch INTEGER NOT NULL CHECK(branch IN (0,1)),next_index INTEGER NOT NULL CHECK(next_index BETWEEN 0 AND 4294967296),PRIMARY KEY(account,branch))',
    "CREATE TABLE wallet_keys (sequence INTEGER PRIMARY KEY AUTOINCREMENT,record_id TEXT NOT NULL UNIQUE CHECK(length(record_id)=36),operation TEXT NOT NULL UNIQUE CHECK(length(operation) BETWEEN 1 AND 128),origin TEXT NOT NULL CHECK(origin IN ('DERIVED','IMPORTED')),account INTEGER,branch INTEGER,child_index INTEGER,state TEXT NOT NULL CHECK(state IN ('PENDING','READY')),public_key BLOB,commitment TEXT UNIQUE,CHECK((origin='DERIVED' AND account IS NOT NULL AND branch IS NOT NULL AND child_index IS NOT NULL AND account BETWEEN 0 AND 4294967295 AND branch IN (0,1) AND child_index BETWEEN 0 AND 4294967295) OR (origin='IMPORTED' AND account IS NULL AND branch IS NULL AND child_index IS NULL)),CHECK((state='PENDING' AND public_key IS NULL AND commitment IS NULL) OR (state='READY' AND public_key IS NOT NULL AND typeof(public_key)='blob' AND commitment IS NOT NULL AND length(public_key)=1952 AND length(commitment)=64)),UNIQUE(account,branch,child_index))",
    "CREATE TRIGGER counter_no_rollback BEFORE UPDATE ON key_counters WHEN NEW.account!=OLD.account OR NEW.branch!=OLD.branch OR NEW.next_index<OLD.next_index BEGIN SELECT RAISE(ABORT,'derivation rollback'); END",
    "CREATE TRIGGER counter_no_delete BEFORE DELETE ON key_counters BEGIN SELECT RAISE(ABORT,'permanent derivation state'); END",
    "CREATE TRIGGER key_no_delete BEFORE DELETE ON wallet_keys BEGIN SELECT RAISE(ABORT,'permanent key ownership'); END",
    "CREATE TRIGGER key_immutable BEFORE UPDATE ON wallet_keys WHEN NEW.sequence!=OLD.sequence OR NEW.record_id!=OLD.record_id OR NEW.operation!=OLD.operation OR NEW.origin!=OLD.origin OR NEW.account IS NOT OLD.account OR NEW.branch IS NOT OLD.branch OR NEW.child_index IS NOT OLD.child_index OR OLD.state='READY' BEGIN SELECT RAISE(ABORT,'immutable key identity'); END",
)

SCHEMA_V2=SCHEMA
SCHEMA=SCHEMA+(
    "CREATE TABLE encrypted_vault (singleton INTEGER PRIMARY KEY CHECK(singleton=1),record_id TEXT NOT NULL UNIQUE CHECK(length(record_id)=36),generation INTEGER NOT NULL CHECK(generation BETWEEN 1 AND 9223372036854775807),wrapped_key BLOB NOT NULL CHECK(typeof(wrapped_key)='blob' AND length(wrapped_key)=124),master_cipher BLOB NOT NULL CHECK(typeof(master_cipher)='blob' AND length(master_cipher)=88))",
    "CREATE TABLE encrypted_imports (key_sequence INTEGER PRIMARY KEY REFERENCES wallet_keys(sequence),cipher BLOB NOT NULL CHECK(typeof(cipher)='blob' AND length(cipher)=88))",
    "CREATE TRIGGER vault_no_delete BEFORE DELETE ON encrypted_vault BEGIN SELECT RAISE(ABORT,'permanent encrypted custody'); END",
    "CREATE TRIGGER vault_update BEFORE UPDATE ON encrypted_vault WHEN NEW.singleton!=OLD.singleton OR NEW.record_id!=OLD.record_id OR NEW.master_cipher!=OLD.master_cipher OR NEW.generation!=OLD.generation+1 BEGIN SELECT RAISE(ABORT,'invalid vault transition'); END",
    "CREATE TRIGGER imported_cipher_no_update BEFORE UPDATE ON encrypted_imports BEGIN SELECT RAISE(ABORT,'permanent encrypted import'); END",
    "CREATE TRIGGER imported_cipher_no_delete BEFORE DELETE ON encrypted_imports BEGIN SELECT RAISE(ABORT,'permanent encrypted import'); END",
)

SCHEMA_V3=SCHEMA
SCHEMA=SCHEMA+(
    'CREATE INDEX key_origin_sequence ON wallet_keys(origin,sequence)',
    "CREATE TABLE wallet_addresses (sequence INTEGER PRIMARY KEY AUTOINCREMENT,record_id TEXT NOT NULL UNIQUE CHECK(length(record_id)=36),operation TEXT NOT NULL UNIQUE CHECK(length(operation) BETWEEN 1 AND 128),key_sequence INTEGER UNIQUE REFERENCES wallet_keys(sequence),address TEXT NOT NULL UNIQUE CHECK(length(address) BETWEEN 8 AND 90),script BLOB NOT NULL UNIQUE CHECK(typeof(script)='blob' AND length(script)=34),origin TEXT NOT NULL CHECK(origin IN ('DERIVED','IMPORTED','WATCH_ONLY')),CHECK((origin='WATCH_ONLY' AND key_sequence IS NULL) OR (origin!='WATCH_ONLY' AND key_sequence IS NOT NULL)))",
    "CREATE TRIGGER address_no_update BEFORE UPDATE ON wallet_addresses BEGIN SELECT RAISE(ABORT,'permanent address ownership'); END",
    "CREATE TRIGGER address_no_delete BEFORE DELETE ON wallet_addresses BEGIN SELECT RAISE(ABORT,'permanent address ownership'); END",
)

SCHEMA_V4=SCHEMA
SCHEMA=SCHEMA+FINANCIAL_SCHEMA
SCHEMA_V5=SCHEMA
SCHEMA=SCHEMA+SYNC_SCHEMA
SCHEMA_V6=SCHEMA
SCHEMA=SCHEMA+SYNC_SCHEMA_V7
SCHEMA_V7=SCHEMA
SCHEMA=SCHEMA+('CREATE INDEX signed_evidence_transaction ON wallet_signed_evidence(txid,operation_sequence)',)
SCHEMA_V8=SCHEMA
SCHEMA=SCHEMA+("CREATE INDEX selection_largest ON wallet_outputs(amount DESC,sequence) WHERE state='CONFIRMED'",
               "CREATE INDEX selection_oldest ON wallet_outputs(height,sequence) WHERE state='CONFIRMED'",)
SCHEMA_V9=SCHEMA
SCHEMA=SCHEMA+SIGNING_SCHEMA
SCHEMA_V10=SCHEMA
SCHEMA=SCHEMA+PSBT_SCHEMA
SCHEMA_V11=SCHEMA
SCHEMA=SCHEMA+PSBT_SCHEMA_V12
SCHEMA_V12=SCHEMA
SCHEMA=SCHEMA+SUBMISSION_SCHEMA
SCHEMA_V13=SCHEMA
SCHEMA=SCHEMA+("CREATE INDEX pending_recovery_checkpoint ON wallet_checkpoints(name) WHERE complete=0",)
SCHEMA_V14=SCHEMA
SCHEMA=tuple(ADDRESS_TABLE if statement.startswith('CREATE TABLE wallet_addresses ') else statement for statement in SCHEMA_V14)+GROUP_SCHEMA
SCHEMA_V15=SCHEMA
SCHEMA=SCHEMA+GROUP_PROOF_SCHEMA



def _schema_name(statement):
    words=statement.split()
    return words[3] if words[1]=='UNIQUE' else words[2]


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
    def __init__(self,path,*,identity=None,busy_timeout_ms=5000,storage_policy=None):
        self.storage_policy=WalletStoragePolicy() if storage_policy is None else storage_policy
        if type(self.storage_policy) is not WalletStoragePolicy:raise ValidationError(4001)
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
            db.execute('PRAGMA cache_size=-'+str(self.storage_policy.cache_kib));db.execute('PRAGMA temp_store=FILE')
            page_size=db.execute('PRAGMA page_size').fetchone()[0];page_count=db.execute('PRAGMA page_count').fetchone()[0]
            if self.storage_policy.maximum_database_bytes is not None:
                maximum=self.storage_policy.maximum_database_bytes//page_size
                if page_count>maximum:raise ResourceError(9008)
                db.execute('PRAGMA max_page_count='+str(maximum))
            old_version=db.execute('PRAGMA user_version').fetchone()[0]
            if old_version not in (0,SCHEMA_VERSION):
                # Constructor-only migration connection, never exposed to callers.
                if old_version<15:db.execute('PRAGMA foreign_keys=OFF');db.execute('PRAGMA legacy_alter_table=ON')
                deadline=time.monotonic()+self.storage_policy.migration_timeout_seconds
                db.set_progress_handler(lambda:int(time.monotonic()>deadline),1000)
            db.execute('BEGIN IMMEDIATE')
            try:
                version=db.execute('PRAGMA user_version').fetchone()[0]
                application=db.execute('PRAGMA application_id').fetchone()[0]
                if identity is not None:
                    if version or application or db.execute("SELECT 1 FROM sqlite_master LIMIT 1").fetchone():raise WalletError(6008)
                    self._space()
                    for statement in SCHEMA:db.execute(statement)
                    db.execute("INSERT INTO wallet_sync VALUES(1,'UNSYNCED',-1,NULL,0)")
                    db.execute("INSERT INTO wallet_balance_totals VALUES(1,'0','0','0','0','0','0','0',0)")
                    bootstrap=json.dumps(dict(address_after=0,address_target=0,output_after=0,output_target=0,done=True),sort_keys=True,separators=(',',':')).encode('ascii')
                    db.execute("INSERT INTO wallet_checkpoints VALUES('__sdk6_bootstrap',?,1,0)",(bootstrap,))
                    db.execute('INSERT INTO wallet_identity VALUES(1,?,?)',(identity.wallet_id,_encode(identity)))
                    db.execute('PRAGMA application_id='+str(APPLICATION_ID));db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version in (1,2,3,4,5,6,7,8,9,10,11,12,13,14,15) and application==APPLICATION_ID:
                    expected={1:SCHEMA_V1,2:SCHEMA_V2,3:SCHEMA_V3,4:SCHEMA_V4,5:SCHEMA_V5,6:SCHEMA_V6,7:SCHEMA_V7,8:SCHEMA_V8,9:SCHEMA_V9,10:SCHEMA_V10,11:SCHEMA_V11,12:SCHEMA_V12,13:SCHEMA_V13,14:SCHEMA_V14,15:SCHEMA_V15}[version]
                    old=dict(db.execute("SELECT name,sql FROM sqlite_master WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite_%' ORDER BY name LIMIT 256"))
                    if old!={_schema_name(statement):statement for statement in expected}:raise CompatibilityError(5009)
                    self._space()
                    if version<15:
                        for statement in SCHEMA_V14[len(expected):]:db.execute(statement)
                        migrate_addresses(db,SCHEMA_V14)
                        for statement in GROUP_SCHEMA:db.execute(statement)
                    for statement in GROUP_PROOF_SCHEMA:db.execute(statement)
                    if version<6:
                        if version<5:db.execute("INSERT INTO wallet_sync VALUES(1,'UNSYNCED',-1,NULL,0)")
                        db.execute("UPDATE wallet_sync SET state='UNSYNCED',revision=revision+1 WHERE singleton=1")
                        db.execute("INSERT INTO wallet_balance_totals VALUES(1,'0','0','0','0','0','0','0',0)")
                        address_target=db.execute('SELECT coalesce(max(sequence),0) FROM wallet_addresses').fetchone()[0]
                        output_target=db.execute('SELECT coalesce(max(sequence),0) FROM wallet_outputs').fetchone()[0]
                        done=address_target==0 and output_target==0
                        bootstrap=json.dumps(dict(address_after=0,address_target=address_target,output_after=0,output_target=output_target,done=done),sort_keys=True,separators=(',',':')).encode('ascii')
                        db.execute("INSERT INTO wallet_checkpoints VALUES('__sdk6_bootstrap',?,?,0)",(bootstrap,int(done)))
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version!=SCHEMA_VERSION or application!=APPLICATION_ID:raise CompatibilityError(5009)
                schema=dict(db.execute("SELECT name,sql FROM sqlite_master WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite_%' ORDER BY name LIMIT 256"))
                if schema!={_schema_name(statement):statement for statement in SCHEMA}:raise CompatibilityError(5009)
                row=db.execute("SELECT CASE WHEN length(id)=36 THEN id ELSE NULL END,CASE WHEN typeof(payload)='text' AND length(payload)<=4096 THEN payload ELSE NULL END FROM wallet_identity WHERE singleton=1").fetchone()
                if row is None:raise WalletError(6008)
                self.__identity=_decode(row[1])
                if self.__identity.wallet_id!=row[0]:raise WalletError(6008)
                if identity is not None or version<7:
                    for name in ('__sdk6_bootstrap','__sdk6_chain','__sdk6_reorg','__sdk6_mempool_transaction'):
                        if db.execute('SELECT 1 FROM wallet_checkpoints WHERE name=?',(name,)).fetchone():record_cursor_integrity(db,name)
                if version!=SCHEMA_VERSION and db.execute('PRAGMA foreign_key_check').fetchone() is not None:raise WalletError(6008)
                db.execute('COMMIT')
            except BaseException:
                db.set_progress_handler(None,0)
                if db.in_transaction:db.execute('ROLLBACK')
                raise
            db.set_progress_handler(None,0)
            db.execute('PRAGMA legacy_alter_table=OFF');db.execute('PRAGMA foreign_keys=ON')
            if db.execute('PRAGMA foreign_keys').fetchone()!=(1,):raise WalletError(6008)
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

    def open_session(self,expected_identity,network,*,master=None,require_lock=False,maximum_loaded_imports=64):
        with self.__lock:
            identity=self.identity
            if type(expected_identity) is not WalletIdentity or expected_identity!=identity:raise WalletError(6011)
            if type(network) is not NetworkParameters or network!=identity.network:raise WalletError(6010)
            return WalletSession(identity,master=master,require_lock=require_lock,maximum_loaded_imports=maximum_loaded_imports)

    @contextmanager
    def _atomic(self,*,write=True):
        with self.__lock:
            if self.__closed:raise WalletError(6003)
            try:
                if write:self._space()
                self.__db.execute('BEGIN IMMEDIATE' if write else 'BEGIN')
                try:
                    yield self.__db
                    self.__db.execute('COMMIT')
                except BaseException:
                    if self.__db.in_transaction:self.__db.execute('ROLLBACK')
                    raise
            except sqlite3.IntegrityError:raise WalletError(6011) from None
            except (sqlite3.DatabaseError,OSError):raise ResourceError(9008) from None

    def key_record(self,operation):
        from .keys import operation_id
        operation_id(operation)
        with self._atomic(write=False) as db:
            row=db.execute("SELECT sequence,record_id,operation,origin,account,branch,child_index,state,CASE WHEN typeof(public_key)='blob' AND length(public_key)=1952 THEN public_key ELSE NULL END,commitment FROM wallet_keys WHERE operation=?",(operation,)).fetchone()
            return row

    def reserve_key(self,operation,account,branch):
        from .keys import coordinate,operation_id
        operation_id(operation);coordinate(account);coordinate(branch,1)
        with self._atomic() as db:
            old=db.execute('SELECT origin,account,branch FROM wallet_keys WHERE operation=?',(operation,)).fetchone()
            if old:
                if old!=('DERIVED',account,branch):raise WalletError(6011)
                return
            db.execute('INSERT OR IGNORE INTO key_counters VALUES(?,?,0)',(account,branch))
            index=db.execute('SELECT next_index FROM key_counters WHERE account=? AND branch=?',(account,branch)).fetchone()[0]
            if index==4294967296:raise WalletError(6012)
            db.execute("INSERT INTO wallet_keys(record_id,operation,origin,account,branch,child_index,state) VALUES(?,?,'DERIVED',?,?,?,'PENDING')",(str(uuid.uuid4()),operation,account,branch,index))
            db.execute('UPDATE key_counters SET next_index=? WHERE account=? AND branch=?',(index+1,account,branch))

    def finish_key(self,operation,public_key,commitment,*,imported=False):
        from .keys import operation_id
        operation_id(operation)
        if type(public_key) is not bytes or len(public_key)!=1952 or type(commitment) is not str or len(commitment)!=64:raise ValidationError(4001)
        with self._atomic() as db:
            row=db.execute('SELECT state,public_key,commitment,origin FROM wallet_keys WHERE operation=?',(operation,)).fetchone()
            if row is None:
                if not imported:raise WalletError(6008)
                db.execute("INSERT INTO wallet_keys(record_id,operation,origin,state,public_key,commitment) VALUES(?,?,'IMPORTED','READY',?,?)",(str(uuid.uuid4()),operation,public_key,commitment))
            else:
                if (row[3]=='IMPORTED')!=imported:raise WalletError(6011)
                if row[0]=='READY':
                    if row[1]!=public_key or row[2]!=commitment:raise WalletError(6011)
                else:db.execute("UPDATE wallet_keys SET state='READY',public_key=?,commitment=? WHERE operation=?",(public_key,commitment,operation))
            if row is None or row[0]!='READY':
                from .storage import WalletStateStore
                WalletStateStore._audit(db,'KEY_PUBLIC_READY',dict(operation=operation),None)

    def key_page(self,*,after=0,limit=None):
        limit=self.storage_policy.page_size if limit is None else limit
        if type(after) is not int or not 0<=after<=9223372036854775807 or type(limit) is not int or not 1<=limit<=self.storage_policy.maximum_page_size:raise ValidationError(4001)
        with self._atomic(write=False) as db:
            return tuple(db.execute("SELECT sequence,record_id,operation,origin,account,branch,child_index,state,CASE WHEN typeof(public_key)='blob' AND length(public_key)=1952 THEN public_key ELSE NULL END,commitment FROM wallet_keys WHERE sequence>? ORDER BY sequence LIMIT ?",(after,limit)))

    def _space(self):
        if shutil.disk_usage(self.__path.parent).free<self.storage_policy.minimum_free_bytes:raise ResourceError(9008)

    def storage_status(self):
        with self._atomic(write=False) as db:
            size=db.execute('PRAGMA page_size').fetchone()[0]*db.execute('PRAGMA page_count').fetchone()[0]
            free=shutil.disk_usage(self.__path.parent).free
            maximum=self.storage_policy.maximum_database_bytes
            used=None if maximum is None else (size*100)//maximum
            state='CRITICAL' if free<self.storage_policy.minimum_free_bytes or used is not None and used>=self.storage_policy.critical_used_percent else 'WARNING' if used is not None and used>=self.storage_policy.warning_used_percent else 'OK'
            return dict(database_bytes=size,filesystem_free_bytes=free,maximum_database_bytes=maximum,status=state,cache_kib=self.storage_policy.cache_kib,page_size=self.storage_policy.page_size,maximum_page_size=self.storage_policy.maximum_page_size)

    def vault(self):
        with self._atomic(write=False) as db:
            row=db.execute("SELECT record_id,generation,CASE WHEN typeof(wrapped_key)='blob' AND length(wrapped_key)=124 THEN wrapped_key ELSE NULL END,CASE WHEN typeof(master_cipher)='blob' AND length(master_cipher)=88 THEN master_cipher ELSE NULL END FROM encrypted_vault WHERE singleton=1").fetchone()
            if row is not None and (type(row[1]) is not int or not 1<=row[1]<=9223372036854775807 or row[2] is None or row[3] is None):raise WalletError(6008)
            return row

    def initialize_vault(self,record_id,wrapped_key,master_cipher):
        if type(wrapped_key) is not bytes or len(wrapped_key)!=124 or type(master_cipher) is not bytes or len(master_cipher)!=88:raise ValidationError(4001)
        try:
            parsed=uuid.UUID(record_id)
            if str(parsed)!=record_id or parsed.version!=4:raise ValueError()
        except (ValueError,TypeError,AttributeError):raise ValidationError(4001) from None
        with self._atomic() as db:
            # Prior RAM-only imports are not silently represented as recoverable custody.
            if db.execute("SELECT 1 FROM wallet_keys WHERE origin='IMPORTED' LIMIT 1").fetchone():raise WalletError(6006)
            db.execute('INSERT INTO encrypted_vault VALUES(1,?,1,?,?)',(record_id,wrapped_key,master_cipher))

    def require_generation(self,generation):
        if type(generation) is not int or not 1<=generation<=9223372036854775807:raise WalletError(6004)
        with self._atomic(write=False) as db:
            row=db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()
            if row!=(generation,):raise WalletError(6004)

    def rewrap_vault(self,generation,old_wrapped,new_wrapped):
        if type(new_wrapped) is not bytes or len(new_wrapped)!=124:raise ValidationError(4001)
        with self._atomic() as db:
            if type(generation) is not int or not 1<=generation<9223372036854775807:raise WalletError(6012)
            changed=db.execute('UPDATE encrypted_vault SET wrapped_key=?,generation=generation+1 WHERE singleton=1 AND generation=? AND wrapped_key=?',(new_wrapped,generation,old_wrapped)).rowcount
            if changed!=1:raise WalletError(6011)

    def reserve_import(self,operation,generation):
        from .keys import operation_id
        operation_id(operation)
        with self._atomic() as db:
            if db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(generation,):raise WalletError(6004)
            old=db.execute('SELECT origin FROM wallet_keys WHERE operation=?',(operation,)).fetchone()
            if old:
                if old!=('IMPORTED',):raise WalletError(6011)
            else:db.execute("INSERT INTO wallet_keys(record_id,operation,origin,state) VALUES(?,?,'IMPORTED','PENDING')",(str(uuid.uuid4()),operation))

    def finish_encrypted_import(self,operation,public_key,commitment,cipher,generation):
        if type(public_key) is not bytes or len(public_key)!=1952 or type(commitment) is not str or len(commitment)!=64 or type(cipher) is not bytes or len(cipher)!=88:raise ValidationError(4001)
        with self._atomic() as db:
            if db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(generation,):raise WalletError(6004)
            row=db.execute('SELECT sequence,origin,state,public_key,commitment FROM wallet_keys WHERE operation=?',(operation,)).fetchone()
            if row is None or row[1]!='IMPORTED':raise WalletError(6011)
            if row[2]=='READY':
                if row[3]!=public_key or row[4]!=commitment or db.execute('SELECT 1 FROM encrypted_imports WHERE key_sequence=?',(row[0],)).fetchone() is None:raise WalletError(6011)
                return
            db.execute("UPDATE wallet_keys SET state='READY',public_key=?,commitment=? WHERE sequence=?",(public_key,commitment,row[0]))
            db.execute('INSERT INTO encrypted_imports VALUES(?,?)',(row[0],cipher))
            from .storage import WalletStateStore
            WalletStateStore._audit(db,'IMPORTED_KEY_READY',dict(operation=operation),None)

    def encrypted_import(self,sequence):
        if type(sequence) is not int or not 1<=sequence<=9223372036854775807:raise ValidationError(4001)
        with self._atomic(write=False) as db:
            row=db.execute("SELECT CASE WHEN typeof(cipher)='blob' AND length(cipher)=88 THEN cipher ELSE NULL END FROM encrypted_imports WHERE key_sequence=?",(sequence,)).fetchone()
            if row is None:raise WalletError(6006)
            if row[0] is None:raise WalletError(6008)
            return row[0]

    def register_address(self,operation,address,*,key_sequence=None,origin='WATCH_ONLY',generation=None,fresh_derivation=False):
        from .keys import operation_id
        from mercatura.addresses import Address,AddressKind
        operation_id(operation)
        if type(address) is not Address or address.network!=self.identity.network or address.kind!=AddressKind.STANDARD_PQ:raise ValidationError(4001)
        if origin not in ('WATCH_ONLY','DERIVED','IMPORTED'):raise ValidationError(4001)
        with self._atomic() as db:
            if origin=='WATCH_ONLY':
                if key_sequence is not None or self.identity.kind!=WalletKind.WATCH_ONLY:raise WalletError(6014)
            else:
                if self.identity.kind not in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER):raise WalletError(6014)
                if db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(generation,):raise WalletError(6004)
                row=db.execute('SELECT origin,state,commitment FROM wallet_keys WHERE sequence=?',(key_sequence,)).fetchone()
                if row!=(origin,'READY',address.program.hex()):raise WalletError(6011)
                if origin=='IMPORTED' and db.execute('SELECT 1 FROM encrypted_imports WHERE key_sequence=?',(key_sequence,)).fetchone() is None:raise WalletError(6006)
            prior=db.execute('SELECT key_sequence,address,script,origin FROM wallet_addresses WHERE operation=?',(operation,)).fetchone()
            approved=(key_sequence,address.text,address.script_pub_key,origin)
            if prior:
                if prior!=approved:raise WalletError(6011)
            else:db.execute('INSERT INTO wallet_addresses(record_id,operation,key_sequence,address,script,origin) VALUES(?,?,?,?,?,?)',(str(uuid.uuid4()),operation,*approved))
            record=db.execute('SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM wallet_addresses WHERE operation=?',(operation,)).fetchone()
            if not prior:
                sync=db.execute('SELECT state,height,block_hash FROM wallet_sync WHERE singleton=1').fetchone()
                height=sync[1] if fresh_derivation is True and origin=='DERIVED' and sync is not None and sync[0]!='RECONCILIATION' and sync[1]>=0 and sync[2] is not None else 0
                anchor=sync[2] if height>0 else None
                db.execute('INSERT INTO wallet_address_scan VALUES(?,?,?,1)',(record[0],height,anchor))
                db.execute("UPDATE wallet_sync SET state=CASE WHEN state='RECONCILIATION' THEN state ELSE 'UNSYNCED' END,revision=revision+1 WHERE singleton=1")
            return record

    def address_page(self,*,after=0,limit=None):
        limit=self.storage_policy.page_size if limit is None else limit
        if type(after) is not int or not 0<=after<=9223372036854775807 or type(limit) is not int or not 1<=limit<=self.storage_policy.maximum_page_size:raise ValidationError(4001)
        with self._atomic(write=False) as db:
            return tuple(db.execute('SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM wallet_addresses WHERE sequence>? ORDER BY sequence LIMIT ?',(after,limit)))

    def address_lookup(self,script):
        if type(script) is not bytes or len(script)!=34:raise ValidationError(4001)
        with self._atomic(write=False) as db:
            return db.execute('SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM wallet_addresses WHERE script=?',(script,)).fetchone()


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
