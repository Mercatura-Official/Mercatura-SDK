# SPDX-License-Identifier: MIT
"""Explicit SQLite operation evidence; no wallet keys or automatic resubmission."""
from dataclasses import dataclass
import shutil
import hashlib
import json
import os
from pathlib import Path
import re
import sqlite3
import stat
import threading
from mercatura.errors import FinancialSafetyError,ResourceError,ValidationError


@dataclass(frozen=True)
class JournalStoragePolicy:
    """Local provisioning budgets, independent of financial authorization limits."""
    maximum_operations: int|None=None
    maximum_database_bytes: int|None=None
    minimum_free_bytes: int=67108864
    busy_timeout_ms: int=5000
    cache_kib: int=8192
    warning_used_percent: int=80
    critical_used_percent: int=95
    def __post_init__(self):
        if self.maximum_operations is not None and (type(self.maximum_operations) is not int or self.maximum_operations<1):raise ValidationError(4005)
        if self.maximum_database_bytes is not None and (type(self.maximum_database_bytes) is not int or not 1048576<=self.maximum_database_bytes<=2**63-1):raise ValidationError(4005)
        if type(self.minimum_free_bytes) is not int or self.minimum_free_bytes<0:raise ValidationError(4005)
        if type(self.busy_timeout_ms) is not int or not 0<=self.busy_timeout_ms<=60000:raise ValidationError(4005)
        if type(self.cache_kib) is not int or not 256<=self.cache_kib<=1048576:raise ValidationError(4005)
        if type(self.warning_used_percent) is not int or type(self.critical_used_percent) is not int or not 0<self.warning_used_percent<self.critical_used_percent<=100:raise ValidationError(4005)


class SubmissionJournal:
    """One process or many may claim an operation ID once using an atomic insert.

    Use a dedicated private directory on a local filesystem with working fsync.
    Signed bytes are retained as evidence, hidden from representations/diagnostics.
    Existing untrusted databases must never be opened. Durability depends on the
    filesystem honoring SQLite FULL synchronization, not on this API alone.
    """
    def __init__(self,path,*,storage_policy=None):
        self.storage_policy=JournalStoragePolicy() if storage_policy is None else storage_policy
        if type(self.storage_policy) is not JournalStoragePolicy:raise ValidationError(4005)
        self._db=None;self._path=Path(path).absolute()
        self._lock=threading.RLock();self._closed=False
        path=Path(path).absolute()
        parent=path.parent
        if os.name!='posix':raise ResourceError(9011)  # ACL qualification required.
        metadata=parent.lstat()
        if not stat.S_ISDIR(metadata.st_mode) or metadata.st_uid!=os.getuid() or metadata.st_mode&0o077:
            raise ResourceError(9011)
        try:
            fd=os.open(path,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600)
        except FileExistsError:
            metadata=path.lstat()
            if not stat.S_ISREG(metadata.st_mode) or metadata.st_uid!=os.getuid() or metadata.st_mode&0o077:
                raise ResourceError(9011) from None
        else:
            os.fsync(fd);os.close(fd)
            fd=os.open(parent,os.O_RDONLY);os.fsync(fd);os.close(fd)
        try:
            self._space()
            self._db=sqlite3.connect(path,timeout=self.storage_policy.busy_timeout_ms/1000,check_same_thread=False)
            self._db.execute('PRAGMA trusted_schema=OFF')
            self._db.execute('PRAGMA journal_mode=DELETE')
            self._db.execute('PRAGMA synchronous=FULL')
            self._db.execute('PRAGMA cache_size=-'+str(self.storage_policy.cache_kib))
            size=self._db.execute('PRAGMA page_size').fetchone()[0]
            pages=self._db.execute('PRAGMA page_count').fetchone()[0]
            maximum=4294967294 if self.storage_policy.maximum_database_bytes is None else min(4294967294,self.storage_policy.maximum_database_bytes//size)
            if pages>maximum:raise ResourceError(9011)
            self._db.execute('PRAGMA max_page_count='+str(maximum))
            self._initialize()
        except (sqlite3.Error,OSError,ResourceError):
            if self._db is not None:self._db.close()
            self._closed=True
            raise ResourceError(9011) from None

    _operations_schema='CREATE TABLE operations (id TEXT PRIMARY KEY, kind TEXT NOT NULL, evidence TEXT NOT NULL, digest TEXT NOT NULL, state TEXT NOT NULL)'
    _recovery_schema='CREATE TABLE wallet_recovery (scope TEXT PRIMARY KEY)'
    _capacity_schema='CREATE TABLE journal_capacity (id INTEGER PRIMARY KEY CHECK(id=1), operations INTEGER NOT NULL CHECK(operations>=0))'
    _auxiliary=(
        "CREATE INDEX journal_unresolved ON operations(state) WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR')",
        "CREATE TRIGGER journal_keep_capacity BEFORE DELETE ON journal_capacity BEGIN SELECT RAISE(ABORT,'retained capacity metadata'); END",
        'CREATE TRIGGER journal_count_insert AFTER INSERT ON operations BEGIN UPDATE journal_capacity SET operations=operations+1 WHERE id=1; END',
        "CREATE TRIGGER journal_keep_evidence BEFORE DELETE ON operations BEGIN SELECT RAISE(ABORT,'retained submission evidence'); END",
        "CREATE TRIGGER journal_immutable_evidence BEFORE UPDATE OF id,kind,evidence,digest ON operations BEGIN SELECT RAISE(ABORT,'immutable submission evidence'); END",
    )

    def _initialize(self):
        with self._db:
            self._db.execute('BEGIN IMMEDIATE')
            version=self._db.execute('PRAGMA user_version').fetchone()[0]
            if version not in (0,1,2,3):raise ResourceError(9011)
            for name,sql in (('operations',self._operations_schema),('wallet_recovery',self._recovery_schema),('journal_capacity',self._capacity_schema)):
                existing=self._db.execute("SELECT sql FROM sqlite_master WHERE type='table' AND name=?",(name,)).fetchone()
                if existing is None:
                    if (name=='operations' and version>=1) or (name=='wallet_recovery' and version>=2) or (name=='journal_capacity' and version==3):raise ResourceError(9011)
                    self._db.execute(sql)
                elif existing!=(sql,):raise ResourceError(9011)
            if version<3:self._db.execute('INSERT INTO journal_capacity VALUES (1,(SELECT count(*) FROM operations))')
            if self._db.execute('SELECT operations FROM journal_capacity WHERE id=1').fetchone() is None:raise ResourceError(9011)
            for sql in self._auxiliary:
                kind=sql.split()[1].lower();name=sql.split()[2]
                existing=self._db.execute('SELECT sql FROM sqlite_master WHERE type=? AND name=?',(kind,name)).fetchone()
                if existing is None:self._db.execute(sql)
                elif existing!=(sql,):raise ResourceError(9011)
            self._db.execute('PRAGMA user_version=3')

    def _space(self):
        if shutil.disk_usage(self._path.parent).free<self.storage_policy.minimum_free_bytes:raise ResourceError(9011)

    def storage_status(self):
        with self._lock:
            self._check()
            try:
                count=self._db.execute('SELECT operations FROM journal_capacity WHERE id=1').fetchone()[0]
                size=self._db.execute('PRAGMA page_size').fetchone()[0]*self._db.execute('PRAGMA page_count').fetchone()[0]
                disk=shutil.disk_usage(self._path.parent)
                used=100*size//self.storage_policy.maximum_database_bytes if self.storage_policy.maximum_database_bytes else 100*(disk.total-disk.free)//disk.total
                if self.storage_policy.maximum_operations:used=max(used,100*count//self.storage_policy.maximum_operations)
                status='CRITICAL' if used>=self.storage_policy.critical_used_percent or disk.free<self.storage_policy.minimum_free_bytes else ('WARNING' if used>=self.storage_policy.warning_used_percent else 'OK')
                return dict(schema_version=3,status=status,used_percent=used,operations=count,database_bytes=size,maximum_operations=self.storage_policy.maximum_operations,
                    maximum_database_bytes=self.storage_policy.maximum_database_bytes,filesystem_free_bytes=disk.free,
                    unresolved=self.has_unresolved(),retention='RETAIN_ALL; immutable submission evidence; no archive eviction')
            except (sqlite3.Error,OSError,TypeError):raise ResourceError(9011) from None

    def _check(self):
        if self._closed:raise ResourceError(9011)
        try:
            if self._db.execute('SELECT operations FROM journal_capacity WHERE id=1').fetchone() is None:raise ResourceError(9011)
        except sqlite3.Error:raise ResourceError(9011) from None

    def prepare(self,operation_id,kind,evidence):
        if type(operation_id) is not str or re.fullmatch(r'[A-Za-z0-9._:-]{1,128}',operation_id) is None:
            raise ValueError('invalid operation identity')
        if kind not in ('fund','sign','psbt_fund','psbt_sign','broadcast','wallet_mutation'):raise ValueError('unknown journal operation')
        if type(evidence) is not dict:raise ValueError('structured evidence required')
        try:payload=json.dumps(evidence,ensure_ascii=True,allow_nan=False,sort_keys=True,separators=(',',':'))
        except (ValueError,TypeError):raise ValueError('invalid journal evidence') from None
        if len(payload)>17*1024*1024:raise ValueError('journal evidence limit exceeded')
        digest=hashlib.sha256(payload.encode('ascii')).hexdigest()
        with self._lock:
            self._check()
            try:
                with self._db:
                    self._db.execute('BEGIN IMMEDIATE')
                    self._space()
                    recovery=self._db.execute('SELECT 1 FROM wallet_recovery LIMIT 1').fetchone()
                    scope=json.dumps(evidence.get('scope'),sort_keys=True,separators=(',',':'))
                    if recovery and not (kind=='wallet_mutation' and evidence.get('method') in
                            ('walletpassphrase','walletlock','rescanblockchain') and self._db.execute('SELECT 1 FROM wallet_recovery WHERE scope=?',(scope,)).fetchone()):
                        raise FinancialSafetyError(8011)
                    if self._db.execute("SELECT 1 FROM operations WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR') LIMIT 1").fetchone():
                        raise FinancialSafetyError(8008)
                    if self._db.execute('SELECT 1 FROM operations WHERE id=?',(operation_id,)).fetchone():raise FinancialSafetyError(8009)
                    if self.storage_policy.maximum_operations is not None and self._db.execute('SELECT operations FROM journal_capacity WHERE id=1').fetchone()[0]>=self.storage_policy.maximum_operations:raise ResourceError(9011)
                    self._db.execute('INSERT INTO operations VALUES (?,?,?,?,?)',(operation_id,kind,payload,digest,'PREPARED'))
                    if kind=='wallet_mutation' and evidence.get('method')=='restorewallet':
                        target=dict(evidence['scope'],wallet=evidence['wallet'])
                        self._db.execute('INSERT INTO wallet_recovery VALUES (?)',
                            (json.dumps(target,sort_keys=True,separators=(',',':')),))
            except sqlite3.IntegrityError:raise FinancialSafetyError(8009) from None
            except (sqlite3.Error,OSError):raise ResourceError(9011) from None

    def record(self,operation_id,state):
        if state not in ('COMPLETED','AMBIGUOUS','RPC_ERROR','NOT_SUBMITTED','REJECTED'):
            raise ValueError('invalid operation state')
        with self._lock:
            self._check()
            try:
                with self._db:
                    changed=self._db.execute('UPDATE operations SET state=? WHERE id=? AND state=?',(state,operation_id,'PREPARED')).rowcount
                    if changed!=1:raise FinancialSafetyError(8009)
            except sqlite3.Error:raise ResourceError(9011) from None

    def evidence(self,operation_id):
        with self._lock:
            self._check()
            try:row=self._db.execute('SELECT kind,evidence,digest,state FROM operations WHERE id=?',(operation_id,)).fetchone()
            except sqlite3.Error:raise ResourceError(9011) from None
            if row is None:return None
            if len(row[1])>17*1024*1024 or hashlib.sha256(row[1].encode('ascii')).hexdigest()!=row[2]:raise ResourceError(9011)
            try:value=json.loads(row[1])
            except (ValueError,TypeError):raise ResourceError(9011) from None
            return dict(kind=row[0],evidence=value,state=row[3])

    def recovery_required(self,scope):
        with self._lock:
            self._check()
            try:return self._db.execute('SELECT 1 FROM wallet_recovery WHERE scope=?',
                (json.dumps(scope,sort_keys=True,separators=(',',':')),)).fetchone() is not None
            except sqlite3.Error:raise ResourceError(9011) from None

    def has_unresolved(self):
        """An open claim/uncertain RPC blocks all mutations in this journal."""
        with self._lock:
            self._check()
            try:return self._db.execute("SELECT 1 FROM operations WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR') LIMIT 1").fetchone() is not None
            except sqlite3.Error:raise ResourceError(9011) from None

    def _complete_recovery(self,scope):
        # Only the wallet API calls this after a successful full Core rescan.
        with self._lock:
            self._check()
            try:
                with self._db:self._db.execute('DELETE FROM wallet_recovery WHERE scope=?',
                    (json.dumps(scope,sort_keys=True,separators=(',',':')),))
            except sqlite3.Error:raise ResourceError(9011) from None

    def reconcile_broadcast(self,operation_id):
        """Called only after current Core evidence establishes transaction presence."""
        with self._lock:
            self._check()
            try:
                with self._db:
                    changed=self._db.execute("UPDATE operations SET state='RECONCILED' WHERE id=? AND kind='broadcast'",(operation_id,)).rowcount
                    if changed!=1:raise FinancialSafetyError(8008)
            except sqlite3.Error:raise ResourceError(9011) from None

    def _reconcile_address_issuance(self,operation_id,scope,method):
        """SDK4 calls only after durable association and unique Core-label proof.

        This cannot reconcile a signing/broadcast/backup or other wallet mutation.
        No financial mutation or automatic address recreation is performed.
        """
        if method not in ('getnewaddress','getnewmercaweaveaddress'):raise FinancialSafetyError(8008)
        with self._lock:
            evidence=self.evidence(operation_id)
            if (evidence is None or evidence['kind']!='wallet_mutation' or evidence['evidence'].get('scope')!=scope
                    or evidence['evidence'].get('method')!=method):raise FinancialSafetyError(8008)
            if evidence['state'] in ('COMPLETED','RECONCILED'):return
            if evidence['state'] not in ('PREPARED','AMBIGUOUS','RPC_ERROR'):raise FinancialSafetyError(8008)
            try:
                with self._db:self._db.execute("UPDATE operations SET state='RECONCILED' WHERE id=?",(operation_id,))
            except sqlite3.Error:raise ResourceError(9011) from None

    def close(self):
        with self._lock:
            if not self._closed:self._db.close();self._closed=True
    def __enter__(self):self._check();return self
    def __exit__(self,*args):self.close()
