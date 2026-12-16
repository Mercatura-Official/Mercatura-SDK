# SPDX-License-Identifier: MIT
"""Explicit SQLite operation evidence; no wallet keys or automatic resubmission."""
import hashlib
import json
import os
from pathlib import Path
import re
import sqlite3
import stat
import threading
from mercatura.errors import FinancialSafetyError,ResourceError


class SubmissionJournal:
    """One process or many may claim an operation ID once using an atomic insert.

    Use a dedicated private directory on a local filesystem with working fsync.
    Signed bytes are retained as evidence, hidden from representations/diagnostics.
    Existing untrusted databases must never be opened. Durability depends on the
    filesystem honoring SQLite FULL synchronization, not on this API alone.
    """
    def __init__(self,path):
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
            self._db=sqlite3.connect(path,timeout=5,check_same_thread=False)
            self._db.execute('PRAGMA trusted_schema=OFF')
            self._db.execute('PRAGMA journal_mode=DELETE')
            self._db.execute('PRAGMA synchronous=FULL')
            self._db.execute('PRAGMA max_page_count=262144')
            version=self._db.execute('PRAGMA user_version').fetchone()[0]
            if version not in (0,1,2):raise ResourceError(9011)
            self._db.execute('CREATE TABLE IF NOT EXISTS operations (id TEXT PRIMARY KEY, kind TEXT NOT NULL, evidence TEXT NOT NULL, digest TEXT NOT NULL, state TEXT NOT NULL)')
            self._db.execute('CREATE TABLE IF NOT EXISTS wallet_recovery (scope TEXT PRIMARY KEY)')
            self._db.execute('PRAGMA user_version=2');self._db.commit()
        except (sqlite3.Error,OSError):raise ResourceError(9011) from None

    def _check(self):
        if self._closed:raise ResourceError(9011)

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
                    recovery=self._db.execute('SELECT scope FROM wallet_recovery').fetchall()
                    scope=json.dumps(evidence.get('scope'),sort_keys=True,separators=(',',':'))
                    if recovery and not (kind=='wallet_mutation' and evidence.get('method') in
                            ('walletpassphrase','walletlock','rescanblockchain') and (scope,) in recovery):
                        raise FinancialSafetyError(8011)
                    if self._db.execute("SELECT 1 FROM operations WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR') LIMIT 1").fetchone():
                        raise FinancialSafetyError(8008)
                    if self._db.execute('SELECT count(*) FROM operations').fetchone()[0]>=100000:raise ResourceError(9011)
                    self._db.execute('INSERT INTO operations VALUES (?,?,?,?,?)',(operation_id,kind,payload,digest,'PREPARED'))
                    if kind=='wallet_mutation' and evidence.get('method')=='restorewallet':
                        target=dict(evidence['scope'],wallet=evidence['wallet'])
                        self._db.execute('INSERT INTO wallet_recovery VALUES (?)',
                            (json.dumps(target,sort_keys=True,separators=(',',':')),))
            except sqlite3.IntegrityError:raise FinancialSafetyError(8009) from None
            except sqlite3.Error:raise ResourceError(9011) from None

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
