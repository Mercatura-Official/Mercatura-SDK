# SPDX-License-Identifier: MIT
"""Bounded rollback of public observations; never release financial reservations."""
from mercatura.amounts import Amount
from mercatura.errors import WalletError,FinancialSafetyError
from .storage import OutputObservation,_OUTPUT_COLUMNS
from .balance_ledger import refresh_output_bucket


def reorg_step(controller,revision,status,cursor):
    from .sync import _save,SyncProgress,CURSOR
    db_owner=controller.database;store=controller.store;provider=controller.provider
    budget=controller.policy.events_per_step
    phase=cursor.get('phase');count=0
    allowed=('FIND_ANCESTOR','HISTORY','OUTPUTS','INPUTS','ANCHORS','MATURITY','BIRTHS','RESCAN')
    if phase not in allowed or type(cursor.get('done',False)) is not bool:raise WalletError(6008)
    for key in ('old_height','new_height','candidate_height','ancestor_height','after'):
        if key in cursor and (type(cursor[key]) is not int or not 0<=cursor[key]<=9223372036854775807):raise WalletError(6008)
    if phase=='FIND_ANCESTOR':
        height=cursor.get('candidate_height',cursor['old_height']);block_hash=cursor.get('candidate_hash',cursor['old_hash'])
        while count<budget:
            with db_owner._atomic(write=False) as db:
                anchor=db.execute('SELECT height,previous_hash FROM wallet_chain_anchors WHERE block_hash=?',(block_hash,)).fetchone()
            if anchor is None or anchor[0]!=height:raise WalletError(6008)
            count+=1
            if height<=status.height and provider.block_hash(height)==block_hash:
                cursor.update(phase='HISTORY',ancestor_height=height,ancestor_hash=block_hash,after=0);break
            if height==0 or anchor[1] is None:raise FinancialSafetyError(8016)
            height-=1;block_hash=anchor[1]
        cursor.update(candidate_height=height,candidate_hash=block_hash)
    elif phase=='HISTORY':
        with db_owner._atomic(write=False) as db:
            row=db.execute('SELECT txid FROM wallet_history WHERE height>? ORDER BY height DESC,sequence DESC LIMIT 1',(cursor['ancestor_height'],)).fetchone()
        if row is None:cursor.update(phase='ANCHORS',after=0)
        else:cursor.update(phase='OUTPUTS',txid=row[0],after=0)
    elif phase in ('OUTPUTS','INPUTS'):
        txid=cursor['txid']
        with db_owner._atomic(write=False) as db:
            history=db.execute('SELECT state,version,fee FROM wallet_history WHERE txid=?',(txid,)).fetchone()
            if history is None:raise WalletError(6008)
            rows=tuple(store._output(row) for row in db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE '+('txid=?' if phase=='OUTPUTS' else 'spending_txid=?')+' AND sequence>? ORDER BY sequence LIMIT ?',(txid,cursor['after'],budget)))
            scripts={row.observation.address_sequence:db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(row.observation.address_sequence,)).fetchone()[0] for row in rows}
        updates=[]
        for row in rows:
            old=row.observation
            if phase=='OUTPUTS':
                value=OutputObservation(old.outpoint,old.amount,old.address_sequence,'CONFLICTED' if old.coinbase else 'UNKNOWN',old.height,old.block_hash,old.coinbase,old.spending_txid)
            else:
                value=controller._restored_input(old,scripts[old.address_sequence],status)
            updates.append((row,value))
        count=len(rows)
        if rows:cursor['after']=rows[-1].sequence
        elif phase=='OUTPUTS':cursor.update(phase='INPUTS',after=0)
        else:cursor.update(phase='HISTORY',after=0)
    elif phase=='ANCHORS':
        with db_owner._atomic(write=False) as db:
            rows=tuple(db.execute('SELECT sequence FROM wallet_chain_anchors WHERE active=1 AND height>? ORDER BY height DESC LIMIT ?',(cursor['ancestor_height'],budget)))
        count=len(rows)
        if not rows:cursor.update(phase='MATURITY',after=0)
    elif phase=='MATURITY':
        with db_owner._atomic(write=False) as db:
            # The height/sequence index bounds the rollback window; each operation
            # advances a durable composite key without materializing history.
            rows=tuple(db.execute('SELECT sequence,height FROM wallet_outputs WHERE coinbase=1 AND height>? AND height<=? AND (height,sequence)>(?,?) ORDER BY height,sequence LIMIT ?',(max(-1,cursor['ancestor_height']-100),cursor['old_height']-100,cursor.get('maturity_height',-1),cursor['after'],budget)))
        count=len(rows)
        if rows:cursor.update(maturity_height=rows[-1][1],after=rows[-1][0])
        else:cursor.update(phase='BIRTHS')
    elif phase=='BIRTHS':
        with db_owner._atomic(write=False) as db:
            rows=tuple(db.execute('SELECT address_sequence FROM wallet_address_scan WHERE scan_required=1 AND from_height>? ORDER BY from_height,address_sequence LIMIT ?',(cursor['ancestor_height'],budget)))
        count=len(rows)
        if not rows:cursor.update(phase='RESCAN')
    else:raise WalletError(6008)
    if provider.status().block_hash!=status.block_hash:raise FinancialSafetyError(8016)
    with db_owner._atomic() as db:
        if db.execute('SELECT revision FROM wallet_sync').fetchone()[0]!=revision:raise WalletError(6011)
        if phase in ('OUTPUTS','INPUTS'):
            if db.execute('SELECT state,version,fee FROM wallet_history WHERE txid=?',(txid,)).fetchone()!=history:raise WalletError(6011)
            for row,value in updates:store._observe_output_sql(db,value,expected_version=row.version)
            if not rows and phase=='INPUTS':
                coinbase=db.execute('SELECT 1 FROM wallet_outputs WHERE txid=? AND coinbase=1 LIMIT 1',(txid,)).fetchone() is not None
                store._observe_transaction_sql(db,txid,'CONFLICTED' if coinbase else 'UNKNOWN',fee=None if history[2] is None else Amount(history[2]),expected_version=history[1])
                controller._hold_transaction_operations(db,txid)
        elif phase=='ANCHORS':
            db.executemany('UPDATE wallet_chain_anchors SET active=0 WHERE sequence=?',rows)
            if not rows:db.execute('UPDATE wallet_sync SET height=?,block_hash=? WHERE singleton=1',(cursor['ancestor_height'],cursor['ancestor_hash']))
        elif phase=='MATURITY':
            for row in rows:refresh_output_bucket(db,row[0])
        elif phase=='BIRTHS':
            db.executemany('UPDATE wallet_address_scan SET from_height=0,anchor_hash=NULL WHERE address_sequence=?',rows)
        if cursor['phase']=='RESCAN':
            # Revisit from the fork, preserving permanent transaction/ownership
            # facts. Detached non-coinbase outputs remain UNKNOWN until evidence.
            maximum=db.execute('SELECT coalesce(max(sequence),0) FROM wallet_addresses').fetchone()[0]
            earliest=db.execute('SELECT from_height FROM wallet_address_scan WHERE scan_required=1 ORDER BY from_height,address_sequence LIMIT 1').fetchone()
            start=cursor['ancestor_height']+1 if earliest is None else max(1,min(cursor['ancestor_height']+1,earliest[0]))
            previous=db.execute('SELECT block_hash FROM wallet_chain_anchors WHERE active=1 AND height=?',(start-1,)).fetchone()
            if previous is None:raise WalletError(6008)
            if start<status.available_from_height:raise WalletError(6016)
            forward=dict(height=start,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=maximum)
            db.execute('UPDATE wallet_sync SET height=?,block_hash=? WHERE singleton=1',(start-1,previous[0]))
            _save(db,CURSOR,forward);cursor['done']=True
            controller._block=None;controller._transaction=None;controller._transaction_key=None
            db.execute("UPDATE wallet_sync SET state='SCANNING' WHERE singleton=1")
        _save(db,'__sdk6_reorg',cursor,cursor.get('done',False))
        db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
        return SyncProgress('REORGANIZATION_RECOVERY',db.execute('SELECT height FROM wallet_sync').fetchone()[0],count,False)
