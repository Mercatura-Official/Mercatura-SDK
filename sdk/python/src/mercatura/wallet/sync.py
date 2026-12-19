# SPDX-License-Identifier: MIT
"""Bounded independent Standard PQ discovery with durable recovery holds."""
from dataclasses import dataclass
from threading import RLock
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,MercaturaError
from mercatura.blockchain.utxo import OutPoint
from .independent_store import WalletDatabase
from .storage import WalletStateStore,OutputObservation,_OUTPUT_COLUMNS,_decode,_json
from .balance_ledger import totals,refresh_output_bucket
from .provider import Availability
from .checkpoint_integrity import record as record_cursor_integrity,verify as verify_cursor_integrity

CURSOR='__sdk6_chain'


@dataclass(frozen=True)
class SyncPolicy:
    events_per_step: int=128
    maximum_mempool_transactions: int=10000
    mempool: bool=True

    def __post_init__(self):
        if type(self.mempool) is not bool:raise ValidationError(4001)
        for v,maximum in [(self.events_per_step,16384),(self.maximum_mempool_transactions,100000)]:
            if type(v) is not int or not 1<=v<=maximum:raise ValidationError(4001)


@dataclass(frozen=True)
class SyncProgress:
    state: str
    height: int
    events: int
    complete: bool


@dataclass(frozen=True)
class BalanceSnapshot:
    confirmed: int
    unconfirmed: int
    immature: int
    unknown: int
    conflicted: int
    reserved: int
    available: int|None
    height: int
    block_hash: str|None
    complete_at_anchor: bool


def _checkpoint(db,name):
    row=db.execute("SELECT CASE WHEN typeof(cursor)='blob' AND length(cursor)<=16384 THEN cursor ELSE NULL END,revision FROM wallet_checkpoints WHERE name=?",(name,)).fetchone()
    if row is None:
        if db.execute('SELECT 1 FROM wallet_cursor_integrity WHERE name=?',(name,)).fetchone():raise WalletError(6008)
        return None
    verify_cursor_integrity(db,name,row[0],row[1]);return _decode(row[0],16384)


def _save(db,name,value,complete=False):
    db.execute('INSERT INTO wallet_checkpoints VALUES(?,?,?,0) ON CONFLICT(name) DO UPDATE SET cursor=excluded.cursor,complete=excluded.complete,revision=wallet_checkpoints.revision+1',(name,_json(value,16384),int(complete)))
    record_cursor_integrity(db,name)


class WalletSynchronizer:
    def __init__(self,database,provider,*,policy=None):
        if type(database) is not WalletDatabase or provider.network!=database.identity.network:raise ValidationError(4001)
        self.database=database;self.provider=provider;self.store=WalletStateStore(database)
        self.policy=SyncPolicy() if policy is None else policy
        if type(self.policy) is not SyncPolicy:raise ValidationError(4001)
        self._lock=RLock();self._block=None;self._transaction=None;self._transaction_key=None

    def balances(self):
        with self.database._atomic(write=False) as db:
            bootstrap=_checkpoint(db,'__sdk6_bootstrap');cursor=_checkpoint(db,CURSOR)
            values=totals(db);state,height,anchor,revision=db.execute('SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1').fetchone()
            unresolved=db.execute("SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')").fetchone()
        if state=='READY' and (bootstrap is None or bootstrap.get('done') is not True or cursor is None or cursor.get('height')!=height+1 or cursor.get('phase')!='inputs'):raise WalletError(6008)
        from .recovery_state import recovery_held
        with self.database._atomic(write=False) as db:held=recovery_held(db)
        ready=state=='READY' and unresolved is None and not held
        if ready:
            status=self.provider.status();ready=status.synchronized and status.height==height and status.block_hash==anchor
            with self.database._atomic(write=False) as db:
                ready=ready and db.execute('SELECT revision FROM wallet_sync WHERE singleton=1').fetchone()[0]==revision
        if ready:
            from mercatura.amounts import MAX_MONEY
            if values['confirmed']+values['unconfirmed']+values['immature']>MAX_MONEY:raise WalletError(6008)
        return BalanceSnapshot(values['confirmed'],values['unconfirmed'],values['immature'],values['unknown'],values['conflicted'],values['reserved'],values['confirmed']-values['reserved_confirmed'] if ready else None,height,anchor,ready)

    def _bootstrap(self,db):
        cursor=_checkpoint(db,'__sdk6_bootstrap')
        if cursor is None:raise WalletError(6008)
        fields={'address_after','address_target','output_after','output_target','done'}
        if set(cursor)!=fields or type(cursor['done']) is not bool:raise WalletError(6008)
        for key in fields-{'done'}:
            if type(cursor[key]) is not int or not 0<=cursor[key]<=9223372036854775807:raise WalletError(6008)
        if cursor['address_after']>cursor['address_target'] or cursor['output_after']>cursor['output_target']:raise WalletError(6008)
        if cursor['done'] and (cursor['address_after']!=cursor['address_target'] or cursor['output_after']!=cursor['output_target']):raise WalletError(6008)
        if cursor['done']:return False,0
        count=0;budget=self.policy.events_per_step
        rows=tuple(db.execute('SELECT sequence FROM wallet_addresses WHERE sequence>? AND sequence<=? ORDER BY sequence LIMIT ?',(cursor['address_after'],cursor['address_target'],budget)))
        for row in rows:
            db.execute('INSERT OR IGNORE INTO wallet_address_scan VALUES(?,0,NULL,1)',(row[0],));cursor['address_after']=row[0];count+=1
        budget-=count
        if not rows:cursor['address_after']=cursor['address_target']
        if budget and cursor['address_after']>=cursor['address_target']:
            rows=tuple(db.execute('SELECT sequence FROM wallet_outputs WHERE sequence>? AND sequence<=? ORDER BY sequence LIMIT ?',(cursor['output_after'],cursor['output_target'],budget)))
            for row in rows:refresh_output_bucket(db,row[0]);cursor['output_after']=row[0];count+=1
            if not rows:cursor['output_after']=cursor['output_target']
        cursor['done']=cursor['address_after']>=cursor['address_target'] and cursor['output_after']>=cursor['output_target']
        _save(db,'__sdk6_bootstrap',cursor,cursor['done']);return True,count

    def step(self):
        try:return self._step_internal()
        except MercaturaError as error:
            if error.sdk_code!=6011:
                try:
                    with self.database._atomic() as db:
                        db.execute("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1")
                        self.store._audit(db,'DISCOVERY_HOLD',dict(sdk_code=error.sdk_code))
                except MercaturaError:pass
            raise

    def _step_internal(self):
        with self._lock:
            # Establish a durable hold before any fallible remote lookup.
            with self.database._atomic() as db:
                db.execute("UPDATE wallet_sync SET state=CASE WHEN state='RECONCILIATION' THEN state ELSE 'SCANNING' END,revision=revision+1 WHERE singleton=1")
                revision=db.execute('SELECT revision FROM wallet_sync WHERE singleton=1').fetchone()[0]
                bootstrapped,count=self._bootstrap(db)
                if bootstrapped:return SyncProgress('BOOTSTRAP',db.execute('SELECT height FROM wallet_sync').fetchone()[0],count,False)
                cursor=_checkpoint(db,CURSOR)
                if cursor is not None:self._validate_cursor(cursor)
                height,anchor=db.execute('SELECT height,block_hash FROM wallet_sync WHERE singleton=1').fetchone()
                reorg=_checkpoint(db,'__sdk6_reorg')
            status=self.provider.status()
            if not status.synchronized:return SyncProgress('WAITING_FOR_NODE',height,0,False)
            if reorg is not None and not reorg.get('done',False):
                from .sync_recovery import reorg_step
                return reorg_step(self,revision,status,reorg)
            if cursor is not None and cursor['block_hash'] is not None and cursor['phase'] in ('inputs','outputs','transaction'):
                if cursor['height']>status.height or self.provider.block_hash(cursor['height'])!=cursor['block_hash']:
                    return self._begin_reorg(revision,cursor['height'],cursor['block_hash'],status)
            if height>=0 and (height>status.height or self.provider.block_hash(height)!=anchor):
                return self._begin_reorg(revision,height,anchor,status)
            with self.database._atomic() as db:
                if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
                if cursor is None:
                    maximum=db.execute('SELECT coalesce(max(sequence),0) FROM wallet_addresses').fetchone()[0]
                    # Conservative full historical start until bounded birthday-anchor
                    # verification is completed; financial completeness remains closed.
                    start=1
                    if start>status.height+1:start=1
                    if start<status.available_from_height:raise WalletError(6016)
                    previous=self.database.identity.network.genesis_hash
                    db.execute('INSERT OR IGNORE INTO wallet_chain_anchors(height,block_hash,previous_hash,active) VALUES(0,?,NULL,1)',(self.database.identity.network.genesis_hash,))
                    db.execute("UPDATE wallet_sync SET height=?,block_hash=? WHERE singleton=1",(start-1,previous))
                    cursor=dict(height=start,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=maximum)
                    _save(db,CURSOR,cursor)
                if cursor['phase'] in ('classify','mature'):
                    return self._classify(db,cursor)
                mempool_phase=cursor['height']>status.height
            if mempool_phase:
                if not self.policy.mempool or not callable(getattr(self.provider,'mempool_snapshot',None)):return SyncProgress('CHAIN_COMPLETE_AWAITING_MEMPOOL',status.height,0,False)
                return self._mempool_step(revision,status,cursor)
            frame,end=self._gather(cursor,status)
            if self.provider.block_hash(status.height)!=status.block_hash:raise FinancialSafetyError(8016)
            with self.database._atomic() as db:
                if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
                if end['block_hash'] is not None:
                    previous=self._block.header.previous_block_hash
                    existing=db.execute('SELECT height,previous_hash FROM wallet_chain_anchors WHERE block_hash=?',(end['block_hash'],)).fetchone()
                    if existing is not None and existing!=(end['height'],previous):raise WalletError(6008)
                    db.execute('INSERT OR IGNORE INTO wallet_chain_anchors(height,block_hash,previous_hash,active) VALUES(?,?,?,0)',(end['height'],end['block_hash'],previous))
                owned=cursor['owned']
                for event in frame:
                    kind=event[0]
                    if kind=='spend':
                        point,spending=event[1:]
                        row=self.store._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(point.txid,point.index)).fetchone())
                        if row is not None:
                            old=row.observation;new=OutputObservation(old.outpoint,old.amount,old.address_sequence,'SPENT',old.height,old.block_hash,old.coinbase,spending)
                            self.store._observe_output_sql(db,new,expected_version=row.version);owned=True
                            self._record_history(db,spending,'CONFIRMED',cursor['height'],end['block_hash'])
                    elif kind=='receive':
                        txid,output,coinbase,created_height,block_hash=event[1:]
                        address=db.execute('SELECT sequence FROM wallet_addresses WHERE script=?',(output.script,)).fetchone()
                        if address is not None:
                            point=OutPoint(txid,output.index);prior=self.store._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(point.txid,point.index)).fetchone())
                            observation=OutputObservation(point,output.amount,address[0],'CONFIRMED',created_height,block_hash,coinbase)
                            self.store._observe_output_sql(db,observation,expected_version=None if prior is None else prior.version);owned=True
                            self._record_history(db,txid,'CONFIRMED',created_height,block_hash)
                    elif kind=='transaction':
                        txid,created_height,block_hash=event[1:]
                        if owned:
                            self._record_history(db,txid,'CONFIRMED',created_height,block_hash)
                        owned=False
                    elif kind=='block':
                        created_height,block_hash,previous=event[1:]
                        parent=db.execute('SELECT block_hash FROM wallet_chain_anchors WHERE active=1 AND height=?',(created_height-1,)).fetchone()
                        if parent!=(previous,):raise FinancialSafetyError(8016)
                        old=db.execute('SELECT block_hash FROM wallet_chain_anchors WHERE active=1 AND height=?',(created_height,)).fetchone()
                        if old is not None and old!=(block_hash,):raise FinancialSafetyError(8016)
                        db.execute('INSERT OR IGNORE INTO wallet_chain_anchors(height,block_hash,previous_hash,active) VALUES(?,?,?,1)',(created_height,block_hash,previous))
                        stored=db.execute('SELECT height,previous_hash FROM wallet_chain_anchors WHERE block_hash=?',(block_hash,)).fetchone()
                        if stored!=(created_height,previous):raise WalletError(6008)
                        db.execute('UPDATE wallet_chain_anchors SET active=1 WHERE block_hash=?',(block_hash,))
                        db.execute('UPDATE wallet_sync SET height=?,block_hash=? WHERE singleton=1',(created_height,block_hash))
                end['owned']=owned;_save(db,CURSOR,end)
                db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
                last=db.execute('SELECT height FROM wallet_sync').fetchone()[0]
                return SyncProgress('SCANNING',last,len(frame),False)

    @staticmethod
    def _validate_cursor(value):
        expected={'height','block_hash','transaction','phase','item','owned','address_highwater'}
        if set(value)!=expected or type(value['owned']) is not bool or value['phase'] not in ('inputs','outputs','transaction','classify','mature'):raise WalletError(6008)
        item_max=9223372036854775807 if value['phase'] in ('classify','mature') else 100000
        for name,maximum in [('height',2147483648),('transaction',1000000),('item',item_max),('address_highwater',9223372036854775807)]:
            if type(value[name]) is not int or not 0<=value[name]<=maximum:raise WalletError(6008)
        if value['height']<1:raise WalletError(6008)
        if value['block_hash'] is not None:
            from .storage import identifier
            try:identifier(value['block_hash'])
            except ValidationError:raise WalletError(6008) from None

    def _gather(self,cursor,status):
        current=dict(cursor);events=[];budget=self.policy.events_per_step;validated=set()
        while budget and current['height']<=status.height:
            height=current['height']
            if self._block is None or self._block.header.height!=height:
                block_hash=self.provider.block_hash(height);self._block=self.provider.block(block_hash);self._transaction=None
            block=self._block
            if block.header.height!=height or block.header.confirmations<1:raise FinancialSafetyError(8016)
            if current['block_hash'] is not None and current['block_hash']!=block.header.block_hash:raise FinancialSafetyError(8016)
            current['block_hash']=block.header.block_hash
            if height not in validated:
                if self.provider.block_hash(height)!=block.header.block_hash:raise FinancialSafetyError(8016)
                validated.add(height)
            if current['transaction']>=block.transaction_count:
                if current['transaction']!=block.transaction_count or current['phase']!='inputs' or current['item']!=0:raise WalletError(6008)
                events.append(('block',height,block.header.block_hash,block.header.previous_block_hash));budget-=1
                current.update(phase='classify',item=0,transaction=0,owned=False);break
            key=(block.header.block_hash,current['transaction'])
            if self._transaction is None or self._transaction_key!=key:
                self._transaction=block.transaction(current['transaction']);self._transaction_key=key
            transaction=self._transaction
            if not transaction.inputs:raise WalletError(6008)
            maximum=len(transaction.inputs) if current['phase']=='inputs' else len(transaction.outputs) if current['phase']=='outputs' else 0
            if current['item']>maximum:raise WalletError(6008)
            if current['phase']=='inputs':
                if current['item']<len(transaction.inputs):
                    item=transaction.inputs[current['item']];events.append(('noop',) if item.coinbase else ('spend',item.outpoint,transaction.txid.value));current['item']+=1;budget-=1
                else:current.update(phase='outputs',item=0)
            elif current['phase']=='outputs':
                if current['item']<len(transaction.outputs):
                    output=transaction.outputs[current['item']]
                    events.append(('receive',transaction.txid.value,output,transaction.inputs[0].coinbase,height,block.header.block_hash) if len(output.script)==34 and output.script[:2] in (b'\x52\x20',b'\x53\x20') else ('noop',))
                    current['item']+=1;budget-=1
                else:current.update(phase='transaction',item=0)
            elif current['phase']=='transaction':
                events.append(('transaction',transaction.txid.value,height,block.header.block_hash));budget-=1
                current.update(phase='inputs',item=0,transaction=current['transaction']+1);self._transaction=None;self._transaction_key=None
            else:raise WalletError(6008)
        return events,current

    def _classify(self,db,cursor):
        height=cursor['height'];target=height if cursor['phase']=='classify' else height-100
        rows=() if target<0 else tuple(db.execute('SELECT sequence FROM wallet_outputs WHERE height=? AND sequence>? ORDER BY sequence LIMIT ?',(target,cursor['item'],self.policy.events_per_step)))
        for row in rows:refresh_output_bucket(db,row[0]);cursor['item']=row[0]
        if not rows:
            if cursor['phase']=='classify':cursor.update(phase='mature',item=0)
            else:cursor.update(height=height+1,block_hash=None,transaction=0,phase='inputs',item=0,owned=False);self._block=None;self._transaction=None;self._transaction_key=None
        _save(db,CURSOR,cursor);db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
        return SyncProgress('CLASSIFYING',height,len(rows),False)

    def _begin_reorg(self,revision,height,anchor,status):
        with self.database._atomic() as db:
            if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
            db.execute("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1")
            _save(db,'__sdk6_reorg',dict(old_height=height,old_hash=anchor,new_height=status.height,new_hash=status.block_hash,phase='FIND_ANCESTOR'))
            self.store._audit(db,'REORGANIZATION_HOLD',dict(old_height=height,new_height=status.height))
        return SyncProgress('RECONCILIATION_REQUIRED',height,0,False)

    def _mempool_step(self,revision,status,chain_cursor):
        with self.database._atomic() as db:
            if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
            latest=db.execute('SELECT coalesce(max(sequence),0) FROM wallet_mempool_batches').fetchone()[0]
            obsolete=tuple(db.execute('SELECT sequence FROM wallet_mempool_items WHERE batch_sequence<? AND processed=1 ORDER BY batch_sequence,processed,sequence LIMIT ?',(latest,self.policy.events_per_step)))
            if obsolete:
                db.executemany('DELETE FROM wallet_mempool_items WHERE sequence=?',obsolete)
                db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
                return SyncProgress('PRUNING_PUBLIC_SCAN_WORK',status.height,len(obsolete),False)
        with self.database._atomic(write=False) as db:
            batch=db.execute("SELECT sequence,node_sequence,fingerprint,tip_hash FROM wallet_mempool_batches WHERE state='OPEN' ORDER BY sequence LIMIT 1").fetchone()
            stale_cursor=_checkpoint(db,'__sdk6_mempool_stale')
        if stale_cursor is not None and not stale_cursor.get('done',False):return self._stale_mempool_step(revision,status,stale_cursor)
        if batch is None:
            snapshot=self.provider.mempool_snapshot(maximum_transactions=self.policy.maximum_mempool_transactions)
            if snapshot.tip_hash!=status.block_hash:raise FinancialSafetyError(8016)
            with self.database._atomic() as db:
                if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
                latest=db.execute('SELECT sequence,node_sequence,fingerprint,tip_hash,state FROM wallet_mempool_batches ORDER BY sequence DESC LIMIT 1').fetchone()
                if latest is not None and latest[1:4]==(str(snapshot.node_sequence),snapshot.fingerprint,snapshot.tip_hash) and latest[4]=='COMPLETE':return self._finalize_snapshot(db,chain_cursor,status,latest[0])
                db.execute("INSERT INTO wallet_mempool_batches(node_sequence,fingerprint,tip_hash,state) VALUES(?,?,?,'OPEN')",(str(snapshot.node_sequence),snapshot.fingerprint,snapshot.tip_hash))
                batch_id=db.execute('SELECT last_insert_rowid()').fetchone()[0]
                # A separate explicitly bounded active-snapshot provisioning operation;
                # this is not the per-event processing budget or a lifetime row cap.
                db.executemany('INSERT INTO wallet_mempool_items(batch_sequence,txid,processed) VALUES(?,?,0)',((batch_id,txid) for txid in snapshot.transaction_ids))
                db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
                return SyncProgress('MEMPOOL_CAPTURED',status.height,0,False)
        batch_id=batch[0]
        with self.database._atomic(write=False) as db:
            item=db.execute('SELECT sequence,txid FROM wallet_mempool_items WHERE batch_sequence=? AND processed=0 ORDER BY sequence LIMIT 1',(batch_id,)).fetchone()
            cursor=_checkpoint(db,'__sdk6_mempool_transaction')
        if item is None:
            with self.database._atomic() as db:
                if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
                db.execute("UPDATE wallet_mempool_batches SET state='COMPLETE' WHERE sequence=?",(batch_id,))
                db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
                return SyncProgress('MEMPOOL_PROCESSED',status.height,0,False)
        sequence,txid=item
        if cursor is None or cursor.get('queue_sequence')!=sequence:
            cursor=dict(queue_sequence=sequence,txid=txid,phase='inputs',item=0,owned=False)
        key=('mempool',txid)
        if self._transaction_key!=key:
            evidence=self.provider.transaction(txid)
            if evidence.availability!=Availability.PRESENT or evidence.transaction.additional_fields.get('blockhash') is not None:
                with self.database._atomic() as db:
                    if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
                    db.execute('UPDATE wallet_mempool_items SET processed=1 WHERE sequence=?',(sequence,));db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
                    return SyncProgress('MEMPOOL_UNAVAILABLE_OR_MINED',status.height,1,False)
            self._transaction=evidence.transaction;self._transaction_key=key
        transaction=self._transaction
        if not transaction.inputs or transaction.inputs[0].coinbase:raise WalletError(6008)
        end=dict(cursor);events=[];budget=self.policy.events_per_step
        while budget and end['phase']!='done':
            if end['phase']=='inputs':
                if end['item']<len(transaction.inputs):events.append(('spend',transaction.inputs[end['item']].outpoint));end['item']+=1;budget-=1
                else:end.update(phase='outputs',item=0)
            elif end['phase']=='outputs':
                if end['item']<len(transaction.outputs):
                    output=transaction.outputs[end['item']];events.append(('receive',output) if len(output.script)==34 and output.script[:2] in (b'\x52\x20',b'\x53\x20') else ('noop',));end['item']+=1;budget-=1
                else:end.update(phase='done',item=0)
            else:raise WalletError(6008)
        if self.provider.status().block_hash!=status.block_hash:raise FinancialSafetyError(8016)
        with self.database._atomic() as db:
            if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
            owned=cursor['owned']
            for event in events:
                if event[0]=='spend':
                    point=event[1];prior=self.store._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(point.txid,point.index)).fetchone())
                    if prior is not None:
                        old=prior.observation
                        value=OutputObservation(old.outpoint,old.amount,old.address_sequence,'SPENT',old.height,old.block_hash,old.coinbase,txid)
                        self.store._observe_output_sql(db,value,expected_version=prior.version);owned=True
                        self._record_history(db,txid,'UNCONFIRMED')
                elif event[0]=='receive':
                    output=event[1];address=db.execute('SELECT sequence FROM wallet_addresses WHERE script=?',(output.script,)).fetchone()
                    if address is not None:
                        point=OutPoint(txid,output.index);prior=self.store._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(txid,output.index)).fetchone())
                        value=OutputObservation(point,output.amount,address[0],'UNCONFIRMED')
                        self.store._observe_output_sql(db,value,expected_version=None if prior is None else prior.version);owned=True
                        self._record_history(db,txid,'UNCONFIRMED')
            end['owned']=owned
            if end['phase']=='done':
                if owned:
                    self._record_history(db,txid,'UNCONFIRMED')
                    db.execute('INSERT INTO wallet_mempool_membership VALUES(?,?) ON CONFLICT(txid) DO UPDATE SET last_batch=excluded.last_batch',(txid,batch_id))
                db.execute('UPDATE wallet_mempool_items SET processed=1 WHERE sequence=?',(sequence,));self._transaction=None;self._transaction_key=None
            _save(db,'__sdk6_mempool_transaction',end,end['phase']=='done')
            db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
            return SyncProgress('MEMPOOL_SCANNING',status.height,len(events),False)

    def _finalize_snapshot(self,db,cursor,status,batch_id):
        reorg=_checkpoint(db,'__sdk6_reorg')
        if reorg is not None and not reorg.get('done',False):return SyncProgress('RECONCILIATION_REQUIRED',status.height,0,False)
        stale=db.execute("SELECT h.txid FROM wallet_history h LEFT JOIN wallet_mempool_membership m ON m.txid=h.txid WHERE h.state='UNCONFIRMED' AND (m.last_batch IS NULL OR m.last_batch<?) ORDER BY h.sequence LIMIT 1",(batch_id,)).fetchone()
        if stale is not None:
            _save(db,'__sdk6_mempool_stale',dict(batch=batch_id,txid=stale[0],phase='created',after=0,done=False))
            db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
            return SyncProgress('RECONCILING_STALE_MEMPOOL',status.height,0,False)
        dirty=tuple(db.execute('SELECT address_sequence FROM wallet_address_scan WHERE scan_required=1 AND address_sequence<=? ORDER BY address_sequence LIMIT ?',(cursor['address_highwater'],self.policy.events_per_step)))
        if dirty:
            db.executemany('UPDATE wallet_address_scan SET scan_required=0 WHERE address_sequence=?',dirty)
            db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
            return SyncProgress('FINALIZING_ADDRESSES',status.height,len(dirty),False)
        newer=db.execute('SELECT sequence FROM wallet_addresses WHERE sequence>? ORDER BY sequence LIMIT 1',(cursor['address_highwater'],)).fetchone()
        if newer is not None:
            maximum=db.execute('SELECT max(sequence) FROM wallet_addresses').fetchone()[0]
            earliest=db.execute('SELECT from_height,anchor_hash FROM wallet_address_scan WHERE scan_required=1 ORDER BY from_height,address_sequence LIMIT 1').fetchone()
            if earliest is None:raise WalletError(6008)
            start=max(1,earliest[0])
            if earliest[0]>0 and db.execute('SELECT 1 FROM wallet_chain_anchors WHERE block_hash=? AND height=? AND active=1',(earliest[1],earliest[0])).fetchone() is None:start=1
            previous=self.database.identity.network.genesis_hash if start==1 else db.execute('SELECT block_hash FROM wallet_chain_anchors WHERE active=1 AND height=?',(start-1,)).fetchone()
            if type(previous) is tuple:previous=previous[0]
            if previous is None:start=1;previous=self.database.identity.network.genesis_hash
            if start<status.available_from_height:raise WalletError(6016)
            restarted=dict(height=start,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=maximum)
            _save(db,CURSOR,restarted);db.execute("UPDATE wallet_sync SET state='SCANNING',height=?,block_hash=?,revision=revision+1 WHERE singleton=1",(start-1,previous))
            return SyncProgress('NEW_ADDRESS_RESCAN',start-1,0,False)
        if db.execute("SELECT 1 FROM wallet_outputs WHERE state='UNKNOWN' LIMIT 1").fetchone():
            db.execute("UPDATE wallet_sync SET state='RECONCILIATION' WHERE singleton=1");return SyncProgress('RECONCILIATION_REQUIRED',status.height,0,False)
        local=db.execute('SELECT height,block_hash FROM wallet_sync WHERE singleton=1').fetchone()
        if local!=(status.height,status.block_hash):raise WalletError(6007)
        if cursor['height']!=status.height+1 or cursor['phase']!='inputs' or cursor['item']!=0 or cursor['transaction']!=0 or cursor['block_hash'] is not None or cursor['owned']:raise WalletError(6008)
        db.execute("UPDATE wallet_sync SET state='READY',revision=revision+1 WHERE singleton=1")
        _save(db,CURSOR,cursor,True)
        # Cleanup only completed public scan-work items; financial identities and
        # audit/submission records have their own permanent no-delete guarantees.
        old=tuple(row[0] for row in db.execute('SELECT sequence FROM wallet_mempool_items WHERE batch_sequence<? AND processed=1 ORDER BY batch_sequence,processed,sequence LIMIT ?',(batch_id,self.policy.events_per_step)))
        db.executemany('DELETE FROM wallet_mempool_items WHERE sequence=?',((value,) for value in old))
        return SyncProgress('READY',status.height,len(old),True)

    def _stale_mempool_step(self,revision,status,cursor):
        txid=cursor['txid'];after=cursor['after'];phase=cursor['phase']
        if phase not in ('created','inputs'):raise WalletError(6008)
        with self.database._atomic(write=False) as db:
            history=db.execute('SELECT state,version,fee FROM wallet_history WHERE txid=?',(txid,)).fetchone()
            if history is None:raise WalletError(6008)
            sql='SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE '+('txid=?' if phase=='created' else 'spending_txid=?')+' AND sequence>? ORDER BY sequence LIMIT ?'
            rows=tuple(self.store._output(row) for row in db.execute(sql,(txid,after,self.policy.events_per_step)))
            scripts={row.observation.address_sequence:db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(row.observation.address_sequence,)).fetchone()[0] for row in rows}
        updates=[]
        if history[0]=='UNCONFIRMED':
            for row in rows:
                old=row.observation
                if phase=='created':
                    if old.state not in ('UNCONFIRMED','UNKNOWN','SPENT'):continue
                    new=OutputObservation(old.outpoint,old.amount,old.address_sequence,'UNKNOWN',old.height,old.block_hash,old.coinbase,old.spending_txid)
                else:
                    new=self._restored_input(old,scripts[old.address_sequence],status)
                updates.append((row,new))
        if self.provider.status().block_hash!=status.block_hash:raise FinancialSafetyError(8016)
        with self.database._atomic() as db:
            if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
            current=db.execute('SELECT state,version,fee FROM wallet_history WHERE txid=?',(txid,)).fetchone()
            if current!=history:raise WalletError(6011)
            if history[0]!='UNCONFIRMED':cursor['done']=True
            else:
                for row,observation in updates:self.store._observe_output_sql(db,observation,expected_version=row.version)
                if rows:cursor['after']=rows[-1].sequence
                elif phase=='created':cursor.update(phase='inputs',after=0)
                else:
                    from mercatura.amounts import Amount
                    self.store._observe_transaction_sql(db,txid,'UNKNOWN',fee=None if history[2] is None else Amount(history[2]),expected_version=history[1]);cursor['done']=True
                    self._hold_transaction_operations(db,txid)
            _save(db,'__sdk6_mempool_stale',cursor,cursor['done']);db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
            return SyncProgress('RECONCILING_STALE_MEMPOOL',status.height,len(rows),False)

    def _restored_input(self,old,script,status):
        observed=self.provider.unspent(old.outpoint)
        if observed.best_block_hash!=status.block_hash:raise FinancialSafetyError(8016)
        if observed.state.value=='UNSPENT':
            if observed.amount!=old.amount or observed.script_pub_key.raw!=script or observed.coinbase!=old.coinbase:raise WalletError(6007)
            if type(observed.confirmations) is not int or not 0<=observed.confirmations<=status.height+1:raise WalletError(6007)
            confirmed=observed.confirmations>0
            height=status.height-observed.confirmations+1 if confirmed else None
            block_hash=self.provider.block_hash(height) if confirmed else None
            return OutputObservation(old.outpoint,old.amount,old.address_sequence,'CONFIRMED' if confirmed else 'UNCONFIRMED',height,block_hash,old.coinbase,None)
        return OutputObservation(old.outpoint,old.amount,old.address_sequence,'UNKNOWN',old.height,old.block_hash,old.coinbase,old.spending_txid)

    def _hold_transaction_operations(self,db,txid):
        operations=tuple(db.execute("SELECT o.sequence FROM wallet_operations o JOIN wallet_signed_evidence e ON e.operation_sequence=o.sequence WHERE e.txid=? AND o.state NOT IN ('CANCELLED','RECONCILIATION') LIMIT ?",(txid,self.policy.events_per_step+1)))
        if len(operations)>self.policy.events_per_step:raise WalletError(6007)
        for row in operations:
            db.execute("UPDATE wallet_operations SET state='RECONCILIATION',version=version+1 WHERE sequence=?",(row[0],));self.store._audit(db,'SUBMISSION_RECONCILIATION_REQUIRED',dict(txid=txid),row[0])

    def _record_history(self,db,txid,state,height=None,block_hash=None):
        from mercatura.amounts import Amount
        prior=db.execute('SELECT version,fee FROM wallet_history WHERE txid=?',(txid,)).fetchone()
        self.store._observe_transaction_sql(db,txid,state,height=height,block_hash=block_hash,fee=None if prior is None or prior[1] is None else Amount(prior[1]),expected_version=None if prior is None else prior[0])
