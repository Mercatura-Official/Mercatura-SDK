# SPDX-License-Identifier: MIT
"""Replaceable durable event/checkpoint store with per-subscription replay."""
from dataclasses import dataclass
import json
import re
import time
from typing import Protocol
import uuid
from mercatura.errors import ResourceError,CompatibilityError,ValidationError
from mercatura.transactions import SubmissionJournal

MAX_SEQUENCE=2**64-1


def identifier(value):
    if type(value) is not str or re.fullmatch(r'[A-Za-z0-9._:-]{1,128}',value) is None:raise ValidationError(4005)
    return value


def key(sequence):
    if type(sequence) is not int or not 0<=sequence<=MAX_SEQUENCE:raise ResourceError(9011)
    return sequence.to_bytes(8,'big')


def encode(value,limit=4*1024*1024):
    result=json.dumps(value,sort_keys=True,allow_nan=False,separators=(',',':'))
    if len(result.encode('utf-8'))>limit:raise ResourceError(9011)
    return result


@dataclass(frozen=True)
class EventCheckpoint:
    value: dict
    def to_dict(self):return json.loads(encode(self.value))
    @property
    def ready(self):return self.value['recovery_state']=='READY' and not self.value['reconciliation_required']


class CheckpointStore(Protocol):
    identity: dict
    @property
    def checkpoint(self):...
    def snapshot(self):...
    def commit(self,revision,state,events):...
    def mark_required(self):...
    def subscribe(self,subscription_id):...
    def read(self,subscription_id,limit=100):...
    def acknowledge(self,subscription_id,sequence):...
    def close_subscription(self,subscription_id):...
    def delivery_failed(self,subscription_id,sequence):...


class SQLiteEventStore:
    """Dedicated trusted private local database. No unacknowledged expiry."""
    def __init__(self,path,identity,*,maximum_pending=4096,storage_policy=None):
        if type(maximum_pending) is not int or not 1<=maximum_pending<=4096:raise ValidationError(4005)
        for name in ('source_id','stream_id'):identifier(identity[name])
        self.identity=json.loads(encode(identity));self.maximum_pending=maximum_pending
        self._storage=SubmissionJournal(path,storage_policy=storage_policy);self._db=self._storage._db;self._lock=self._storage._lock
        with self._lock,self._db:
            self._db.execute('CREATE TABLE IF NOT EXISTS event_state (id INTEGER PRIMARY KEY CHECK(id=1), identity TEXT NOT NULL, revision INTEGER NOT NULL, value TEXT NOT NULL)')
            self._db.execute('CREATE TABLE IF NOT EXISTS event_log (sequence BLOB PRIMARY KEY, value TEXT NOT NULL, timestamp INTEGER NOT NULL)')
            self._db.execute('CREATE TABLE IF NOT EXISTS subscriptions (id TEXT PRIMARY KEY, acknowledged BLOB NOT NULL, delivered BLOB NOT NULL, attempts INTEGER NOT NULL, active INTEGER NOT NULL)')
            self._db.execute('CREATE TABLE IF NOT EXISTS event_delivery (subscription TEXT NOT NULL, sequence BLOB NOT NULL, attempts INTEGER NOT NULL, outcome TEXT NOT NULL, PRIMARY KEY(subscription,sequence))')
            self._db.execute('CREATE INDEX IF NOT EXISTS subscriptions_active ON subscriptions(active,id)')
            row=self._db.execute('SELECT identity FROM event_state WHERE id=1').fetchone()
            if row is None:
                self._db.execute('INSERT INTO event_state VALUES (1,?,0,?)',(encode(identity),encode(dict(format_version=1,checkpoint=None,history={},transactions={},sequence=0))))
            mismatch=row is not None and json.loads(row[0])!=identity
        if mismatch:self._storage.close();raise CompatibilityError(5001)

    def snapshot(self):
        with self._lock:
            self._storage._check()
            revision,value=self._db.execute('SELECT revision,value FROM event_state WHERE id=1').fetchone()
            if len(value)>4*1024*1024:raise ResourceError(9011)
            state=json.loads(value)
            if state.get('format_version')!=1:raise ResourceError(9011)
            return revision,state

    @property
    def checkpoint(self):
        value=self.snapshot()[1]['checkpoint']
        return None if value is None else EventCheckpoint(value)

    def commit(self,revision,state,events):
        if type(events) is not list or len(events)>4096:raise ResourceError(9011)
        identity=self.identity;now=int(time.time());rows=[]
        for kind,payload in events:
            state['sequence']+=1;sequence=state['sequence'];key(sequence)
            event=dict(schema_version=1,event_id=uuid.uuid4().hex,event_type=kind,
                genesis_hash=identity['genesis_hash'],source_id=identity['source_id'],source_type='RPC_POLLING',
                stream_id=identity['stream_id'],sequence=str(sequence),observed_at=now,payload=payload)
            encode(payload,262144);rows.append((key(sequence),encode(event,263168),now))
        if state['checkpoint'] is not None:state['checkpoint']['last_event_sequence']=str(state['sequence'])
        value=encode(state)
        with self._lock,self._db:
            self._storage._check();self._db.execute('BEGIN IMMEDIATE')
            if self._db.execute('SELECT revision FROM event_state WHERE id=1').fetchone()[0]!=revision:raise ResourceError(9011)
            ack=self._db.execute('SELECT min(acknowledged) FROM subscriptions').fetchone()[0] or key(0)
            pending=self._db.execute('SELECT count(*) FROM event_log WHERE sequence>?',(ack,)).fetchone()[0]
            if pending+len(rows)>self.maximum_pending:raise ResourceError(9011)
            self._db.executemany('INSERT INTO event_log VALUES (?,?,?)',rows)
            self._db.execute('UPDATE event_state SET revision=revision+1,value=? WHERE id=1',(value,))

    def mark_required(self):
        with self._lock,self._db:
            self._storage._check();self._db.execute('BEGIN IMMEDIATE')
            revision,state=self.snapshot()
            if state['checkpoint'] is not None:
                state['checkpoint'].update(recovery_state='RECONCILIATION_REQUIRED',reconciliation_required=True,accounting_complete=False)
                self._db.execute('UPDATE event_state SET revision=revision+1,value=? WHERE id=1',(encode(state),))

    def subscribe(self,subscription_id):
        identifier(subscription_id)
        with self._lock,self._db:
            self._storage._check()
            self._db.execute('BEGIN IMMEDIATE')
            existing=self._db.execute('SELECT active FROM subscriptions WHERE id=?',(subscription_id,)).fetchone()
            if existing!=(1,) and self._db.execute('SELECT count(*) FROM subscriptions WHERE active=1').fetchone()[0]>=1000:raise ResourceError(9011)
            self._db.execute('INSERT INTO subscriptions VALUES (?,?,?,0,1) ON CONFLICT(id) DO UPDATE SET active=1',(subscription_id,key(0),key(0)))

    def read(self,subscription_id,limit=100):
        if type(limit) is not int or not 1<=limit<=1000:raise ValidationError(4005)
        with self._lock,self._db:
            self._storage._check();self._db.execute('BEGIN IMMEDIATE')
            row=self._db.execute('SELECT acknowledged,delivered,active FROM subscriptions WHERE id=?',(subscription_id,)).fetchone()
            if row is None or not row[2]:raise ResourceError(9011)
            values=self._db.execute('SELECT sequence,value FROM event_log WHERE sequence>? ORDER BY sequence LIMIT ?',(row[0],limit)).fetchall()
            if not values:
                if self.snapshot()[1]['sequence']>int.from_bytes(row[0],'big'):raise ResourceError(9011)
                return ()
            if int.from_bytes(values[0][0],'big')!=int.from_bytes(row[0],'big')+1:raise ResourceError(9011)
            result=[]
            for index,(sequence,value) in enumerate(values,1):
                if int.from_bytes(sequence,'big')!=int.from_bytes(row[0],'big')+index:raise ResourceError(9011)
                event=json.loads(value);event['replay']=sequence<=row[1];result.append(event)
                self._db.execute("INSERT INTO event_delivery VALUES (?,?,1,'DELIVERED') ON CONFLICT(subscription,sequence) DO UPDATE SET attempts=attempts+1,outcome='DELIVERED'",(subscription_id,sequence))
            self._db.execute('UPDATE subscriptions SET delivered=?,attempts=attempts+1 WHERE id=?',(max(row[1],values[-1][0]),subscription_id))
            return tuple(result)

    def acknowledge(self,subscription_id,sequence):
        if type(sequence) is not str or re.fullmatch(r'0|[1-9][0-9]{0,19}',sequence) is None:raise ValidationError(4005)
        number=int(sequence);encoded=key(number)
        with self._lock,self._db:
            self._storage._check();self._db.execute('BEGIN IMMEDIATE')
            row=self._db.execute('SELECT acknowledged,delivered FROM subscriptions WHERE id=?',(subscription_id,)).fetchone()
            if row is None:raise ResourceError(9011)
            if encoded<=row[0]:return
            if number!=int.from_bytes(row[0],'big')+1 or encoded>row[1]:raise ResourceError(9011)
            self._db.execute('UPDATE subscriptions SET acknowledged=? WHERE id=?',(encoded,subscription_id))
            self._db.execute("UPDATE event_delivery SET outcome='ACKNOWLEDGED' WHERE subscription=? AND sequence=?",(subscription_id,encoded))

    def delivery_failed(self,subscription_id,sequence):
        with self._lock,self._db:
            self._storage._check()
            self._db.execute("UPDATE event_delivery SET outcome='FAILED' WHERE subscription=? AND sequence=?",(subscription_id,key(int(sequence))))

    def close_subscription(self,subscription_id):
        with self._lock,self._db:
            self._storage._check();self._db.execute('UPDATE subscriptions SET active=0 WHERE id=?',(subscription_id,))

    def prune_acknowledged(self):
        with self._lock,self._db:
            self._storage._check();self._db.execute('BEGIN IMMEDIATE')
            ack=self._db.execute('SELECT min(acknowledged) FROM subscriptions').fetchone()[0]
            if ack is not None:
                self._db.execute('DELETE FROM event_delivery WHERE sequence IN (SELECT sequence FROM event_log WHERE sequence<=? AND timestamp<?)',(ack,int(time.time())-30*86400))
                self._db.execute('DELETE FROM event_log WHERE sequence<=? AND timestamp<?',(ack,int(time.time())-30*86400))

    def close(self):self._storage.close()
    def __enter__(self):return self
    def __exit__(self,*args):self.close()
