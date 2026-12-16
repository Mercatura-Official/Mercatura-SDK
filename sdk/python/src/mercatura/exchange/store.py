# SPDX-License-Identifier: MIT
"""Versioned exchange records, deliberately separate from customer trading ledgers."""
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import stat
import threading
import time
from typing import Protocol
import uuid
from mercatura.errors import FinancialSafetyError,ResourceError,CompatibilityError,ValidationError
from .models import ExchangeIdentity,Operation,OperationClaim,canonical,identifier,network_scope

APPLICATION_ID=0x4d455843
SCHEMA_VERSION=2


class ExchangeStore(Protocol):
    def bind_instance(self,identity):...
    def bind_node(self,instance_id,node_id,endpoint):...
    def record_operation(self,instance_id,node_id,operation_id,kind,details):...
    def operation(self,instance_id,operation_id):...
    def claim(self,instance_id,operation_id):...
    def suspend(self,instance_id,claim):...
    def complete_local(self,instance_id,claim):...
    def history(self,instance_id,operation_id):...
    def bind_wallet(self,instance_id,alias,node_id,wallet,anchor,roles,custody):...
    def wallets(self,instance_id,alias=None):...
    def record_backup(self,instance_id,alias,evidence):...
    def close(self):...


class SQLiteExchangeStore:
    _schema_v1=(
        'CREATE TABLE ex_instances (id TEXT PRIMARY KEY, identity TEXT NOT NULL)',
        'CREATE TABLE ex_nodes (instance TEXT NOT NULL REFERENCES ex_instances(id), node TEXT NOT NULL, endpoint TEXT NOT NULL, PRIMARY KEY(instance,node))',
        'CREATE TABLE ex_operations (instance TEXT NOT NULL, id TEXT NOT NULL, node TEXT NOT NULL, kind TEXT NOT NULL, details TEXT NOT NULL, state TEXT NOT NULL, owner TEXT, PRIMARY KEY(instance,id), FOREIGN KEY(instance,node) REFERENCES ex_nodes(instance,node))',
        'CREATE TABLE ex_history (sequence INTEGER PRIMARY KEY, instance TEXT NOT NULL, operation TEXT NOT NULL, previous TEXT, current TEXT NOT NULL, timestamp INTEGER NOT NULL, FOREIGN KEY(instance,operation) REFERENCES ex_operations(instance,id))',
    )
    _schema=_schema_v1+(
        'CREATE TABLE ex_wallets (instance TEXT NOT NULL, alias TEXT NOT NULL, node TEXT NOT NULL, wallet TEXT NOT NULL, anchor TEXT NOT NULL, roles TEXT NOT NULL, custody TEXT NOT NULL, endpoint TEXT NOT NULL, backup TEXT, PRIMARY KEY(instance,alias), UNIQUE(endpoint,wallet), FOREIGN KEY(instance,node) REFERENCES ex_nodes(instance,node))',
    )
    def __init__(self,path):
        self._lock=threading.RLock();self._closed=False;self._db=None
        try:
            path=Path(path).absolute();parent=path.parent;meta=parent.lstat()
            if os.name!='posix' or not stat.S_ISDIR(meta.st_mode) or meta.st_uid!=os.getuid() or meta.st_mode&0o077:raise ResourceError(9011)
            try:fd=os.open(path,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600)
            except FileExistsError:
                meta=path.lstat()
                if not stat.S_ISREG(meta.st_mode) or meta.st_uid!=os.getuid() or meta.st_mode&0o077:raise ResourceError(9011) from None
            else:
                try:os.fsync(fd)
                finally:os.close(fd)
                fd=os.open(parent,os.O_RDONLY)
                try:os.fsync(fd)
                finally:os.close(fd)
            self._db=sqlite3.connect(path,timeout=5,check_same_thread=False)
            self._db.execute('PRAGMA trusted_schema=OFF');self._db.execute('PRAGMA foreign_keys=ON')
            self._db.execute('PRAGMA synchronous=FULL')
            with self._atomic() as db:
                application=db.execute('PRAGMA application_id').fetchone()[0]
                version=db.execute('PRAGMA user_version').fetchone()[0]
                tables=dict(db.execute("SELECT name,sql FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"))
                if application not in (0,APPLICATION_ID) or version not in (0,1,SCHEMA_VERSION) or (application==0 and (version!=0 or tables)):
                    raise CompatibilityError(5009)
                if version==0:
                    for statement in self._schema:db.execute(statement)
                    db.execute('PRAGMA application_id='+str(APPLICATION_ID))
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==1:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v1}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v1):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version!=SCHEMA_VERSION:raise CompatibilityError(5009)
                if db.execute('PRAGMA application_id').fetchone()[0]!=APPLICATION_ID:raise CompatibilityError(5009)
                actual=dict(db.execute("SELECT name,sql FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"))
                if actual!={statement.split()[2]:statement for statement in self._schema}:raise CompatibilityError(5009)
            self._db.execute('PRAGMA journal_mode=DELETE');self._db.execute('PRAGMA max_page_count=262144')
        except Exception as error:
            if self._db is not None:self._db.close()
            self._closed=True
            if isinstance(error,(ResourceError,CompatibilityError)):raise
            raise ResourceError(9011) from None

    @contextmanager
    def _atomic(self):
        with self._lock:
            if self._closed:raise ResourceError(9011)
            try:
                with self._db:
                    self._db.execute('BEGIN IMMEDIATE')
                    yield self._db
            except sqlite3.Error:raise ResourceError(9011) from None

    def bind_instance(self,identity):
        if type(identity) is not ExchangeIdentity:raise ValidationError(4005)
        payload=canonical(network_scope(identity.network))
        with self._atomic() as db:
            row=db.execute('SELECT identity FROM ex_instances WHERE id=?',(identity.instance_id,)).fetchone()
            if row and row[0]!=payload:raise CompatibilityError(5001)
            if row is None and db.execute('SELECT count(*) FROM ex_instances').fetchone()[0]>=1000:raise ResourceError(9011)
            db.execute('INSERT OR IGNORE INTO ex_instances VALUES (?,?)',(identity.instance_id,payload))

    def bind_node(self,instance_id,node_id,endpoint):
        identifier(instance_id);identifier(node_id);payload=canonical(endpoint)
        if (type(endpoint) is not dict or set(endpoint)!=set(('scope','host','port','scheme','wallet'))
                or type(endpoint['host']) is not str or not 1<=len(endpoint['host'])<=253
                or type(endpoint['port']) is not int or not 1<=endpoint['port']<=65535
                or endpoint['scheme'] not in ('http','https') or endpoint['wallet'] is not None):raise ValidationError(4005)
        with self._atomic() as db:
            instance=db.execute('SELECT identity FROM ex_instances WHERE id=?',(instance_id,)).fetchone()
            if instance is None or instance[0]!=canonical(endpoint['scope']):raise CompatibilityError(5001)
            row=db.execute('SELECT endpoint FROM ex_nodes WHERE instance=? AND node=?',(instance_id,node_id)).fetchone()
            if row and row[0]!=payload:raise CompatibilityError(5001)
            if row is None and db.execute('SELECT count(*) FROM ex_nodes WHERE instance=?',(instance_id,)).fetchone()[0]>=100:raise ResourceError(9011)
            db.execute('INSERT OR IGNORE INTO ex_nodes VALUES (?,?,?)',(instance_id,node_id,payload))

    def record_operation(self,instance_id,node_id,operation_id,kind,details):
        for value in (instance_id,node_id,operation_id):identifier(value)
        if kind not in ('configuration','observation'):raise CompatibilityError(5009)
        payload=canonical(details)
        with self._atomic() as db:
            row=db.execute('SELECT id,node,kind,state,details FROM ex_operations WHERE instance=? AND id=?',(instance_id,operation_id)).fetchone()
            if row:
                if row[1]!=node_id or row[2]!=kind or row[4]!=payload:raise FinancialSafetyError(8009)
                return Operation.from_row(row)
            if db.execute('SELECT count(*) FROM ex_operations WHERE instance=?',(instance_id,)).fetchone()[0]>=100000:raise ResourceError(9011)
            db.execute("INSERT INTO ex_operations VALUES (?,?,?,?,?,'REQUESTED',NULL)",(instance_id,operation_id,node_id,kind,payload))
            db.execute("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES (?,?,NULL,'REQUESTED',?)",(instance_id,operation_id,int(time.time())))
            return Operation(operation_id,node_id,kind,'REQUESTED',Operation.from_row((operation_id,node_id,kind,'REQUESTED',payload)).details)

    def operation(self,instance_id,operation_id):
        with self._atomic() as db:
            row=db.execute('SELECT id,node,kind,state,details FROM ex_operations WHERE instance=? AND id=?',(instance_id,operation_id)).fetchone()
            return None if row is None else Operation.from_row(row)

    def claim(self,instance_id,operation_id):
        token=uuid.uuid4().hex;owner=hashlib.sha256(token.encode()).hexdigest()
        with self._atomic() as db:
            if db.execute("UPDATE ex_operations SET state='CLAIMED',owner=? WHERE instance=? AND id=? AND state='REQUESTED'",(owner,instance_id,operation_id)).rowcount!=1:raise FinancialSafetyError(8009)
            db.execute("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES (?,?,'REQUESTED','CLAIMED',?)",(instance_id,operation_id,int(time.time())))
        return OperationClaim(operation_id,token)

    def _finish(self,instance_id,claim,state):
        if type(claim) is not OperationClaim:raise ValidationError(4005)
        owner=hashlib.sha256(claim.token.encode()).hexdigest()
        with self._atomic() as db:
            if db.execute("UPDATE ex_operations SET state=? WHERE instance=? AND id=? AND state='CLAIMED' AND owner=?",(state,instance_id,claim.operation_id,owner)).rowcount!=1:raise FinancialSafetyError(8009)
            db.execute("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES (?,?,'CLAIMED',?,?)",(instance_id,claim.operation_id,state,int(time.time())))

    def suspend(self,instance_id,claim):self._finish(instance_id,claim,'RECONCILIATION_REQUIRED')
    def complete_local(self,instance_id,claim):self._finish(instance_id,claim,'COMPLETED')

    def history(self,instance_id,operation_id):
        with self._atomic() as db:return tuple(db.execute('SELECT previous,current,timestamp FROM ex_history WHERE instance=? AND operation=? ORDER BY sequence',(instance_id,operation_id)))

    def bind_wallet(self,instance_id,alias,node_id,wallet,anchor,roles,custody):
        for value in (instance_id,alias,node_id):identifier(value)
        from mercatura.wallet import _name
        _name(wallet)
        if type(anchor) is not str or len(anchor)>90 or type(roles) is not tuple or not roles or any(r not in ('deposit','hot','cold','monitoring') for r in roles):raise ValidationError(4005)
        if custody not in ('online_signer','watch_only','separately_controlled_online'):raise ValidationError(4005)
        payload=canonical(sorted(set(roles)))
        with self._atomic() as db:
            endpoint=db.execute('SELECT endpoint FROM ex_nodes WHERE instance=? AND node=?',(instance_id,node_id)).fetchone()
            if endpoint is None:raise CompatibilityError(5001)
            expected=(node_id,wallet,anchor,payload,custody,endpoint[0])
            existing=db.execute('SELECT node,wallet,anchor,roles,custody,endpoint FROM ex_wallets WHERE instance=? AND alias=?',(instance_id,alias)).fetchone()
            if existing is not None:
                if existing!=expected:raise FinancialSafetyError(8009)
                return
            if db.execute('SELECT count(*) FROM ex_wallets WHERE instance=?',(instance_id,)).fetchone()[0]>=1000:raise ResourceError(9011)
            try:db.execute('INSERT INTO ex_wallets VALUES (?,?,?,?,?,?,?,?,NULL)',(instance_id,alias,*expected))
            except sqlite3.IntegrityError:raise FinancialSafetyError(8009) from None

    def wallets(self,instance_id,alias=None):
        with self._atomic() as db:
            sql='SELECT alias,node,wallet,anchor,roles,custody,backup FROM ex_wallets WHERE instance=?'
            params=[instance_id]
            if alias is not None:sql+=' AND alias=?';params.append(alias)
            rows=db.execute(sql+' ORDER BY alias',params).fetchall()
            return tuple(dict(alias=r[0],node_id=r[1],wallet=r[2],anchor=r[3],roles=tuple(json.loads(r[4])),custody=r[5],backup=None if r[6] is None else json.loads(r[6])) for r in rows)

    def record_backup(self,instance_id,alias,evidence):
        payload=canonical(evidence)
        with self._atomic() as db:
            if db.execute('UPDATE ex_wallets SET backup=? WHERE instance=? AND alias=?',(payload,instance_id,alias)).rowcount!=1:raise CompatibilityError(5009)

    def close(self):
        with self._lock:
            if not self._closed:self._db.close();self._closed=True
    def __enter__(self):return self
    def __exit__(self,*args):self.close()
