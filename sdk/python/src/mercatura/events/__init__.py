# SPDX-License-Identifier: MIT
"""Bounded RPC polling. Events never authorize or perform financial mutations."""
import asyncio
import math
import threading
import time
from typing import Protocol
from mercatura.errors import CoreRPCError,FinancialSafetyError,ResourceError,ValidationError
from mercatura.rpc.models import field_value,hash_identifier
from mercatura.transactions import WalletReadiness,SubmissionJournal,TransactionClient
from mercatura.rpc.methods import Capability
from .store import SQLiteEventStore,CheckpointStore,EventCheckpoint,identifier


class NotificationTransport(Protocol):
    """Optional accelerator returns only a hint; always reconcile through RPC."""
    def wait_hint(self,timeout: float):...
    def close(self):...


def stream_identity(rpc,*,source_id,stream_id):
    identifier(source_id);identifier(stream_id)
    n=rpc.endpoint.network
    if rpc.endpoint.wallet is not None and len(rpc.endpoint.wallet)>128:raise ValidationError(4005)
    return dict(genesis_hash=n.genesis_hash,network=n.network.value,source_id=source_id,stream_id=stream_id,
        host=rpc.endpoint.host,port=rpc.endpoint.port,scheme=rpc.endpoint.scheme,wallet=rpc.endpoint.wallet,
        signet_challenge=n.expected_signet_challenge.hex() if n.expected_signet_challenge else None,
        mercahash_v2_height=n.mercahash_v2_height,mercaweave_height=n.mercaweave_height,
        witness_resource_height=n.witness_resource_height)


class EventPoller:
    def __init__(self,rpc,store: CheckpointStore,*,source_id,stream_id,start_height=0,
                 required_confirmations=6,recent_history=2048,interval=5,wallet_journal=None):
        identity=stream_identity(rpc,source_id=source_id,stream_id=stream_id)
        if store.identity!=identity:raise ValidationError(4005)
        if type(start_height) is not int or not 0<=start_height<2**31:raise ValidationError(4005)
        if type(required_confirmations) is not int or not 1<=required_confirmations<=1000000:raise ValidationError(4005)
        if type(recent_history) is not int or not 1<=recent_history<=2048:raise ValidationError(4005)
        if type(interval) not in (int,float) or not math.isfinite(interval) or not 0<interval<=3600:raise ValidationError(4005)
        if wallet_journal is not None and type(wallet_journal) is not SubmissionJournal:raise ValidationError(4005)
        self.rpc=rpc;self.store=store;self.start_height=start_height;self.threshold=required_confirmations
        self.wallet_journal=wallet_journal
        self.history_limit=recent_history;self.interval=interval;self._lock=threading.Lock();self._stop=threading.Event()

    def _wallet(self,state,events,chain):
        info=self.rpc.call('getwalletinfo');processed=field_value(info,'lastprocessedblock',dict)
        if processed.get('hash')!=chain['bestblockhash'] or processed.get('height')!=chain['blocks']:raise FinancialSafetyError(8008)
        cursor=state['checkpoint'].get('wallet_cursor',state['checkpoint']['block_hash'])
        result=self.rpc.call('listsinceblock',[cursor,1,False,True])
        values=field_value(result,'transactions',list)+field_value(result,'removed',list)
        if len(values)>4096:raise ResourceError(9011)
        tracked=state['transactions'];ids=set(tracked)|{hash_identifier(v.get('txid')) for v in values}
        if len(ids)>4096:raise ResourceError(9011)
        for txid in sorted(ids):
            before=tracked.get(txid)
            try:value=self.rpc.call('gettransaction',[txid])
            except CoreRPCError as error:
                if error.core_rpc_code!=-5:raise
                current=dict(confirmations=None,block_hash=None)
            else:
                if hash_identifier(value.get('txid'))!=txid:raise ValidationError(4013)
                current=dict(confirmations=field_value(value,'confirmations',int),block_hash=value.get('blockhash'))
                if current['block_hash'] is not None:hash_identifier(current['block_hash'])
            if before==current:continue
            count=current['confirmations'];old=before.get('confirmations') if before else None
            payload=dict(txid=txid,**current)
            if before is None:events.append(('TRANSACTION_DETECTED',payload))
            events.append(('CONFIRMATIONS_CHANGED',payload))
            if count is None:events.append(('TRANSACTION_STATUS_UNKNOWN',payload))
            elif count<0:events.append(('TRANSACTION_CONFLICTED',payload))
            elif count>0:events.append(('TRANSACTION_CONFIRMED',payload))
            if before and old is not None and old>0 and (count is None or count<old or before['block_hash']!=current['block_hash']):events.append(('TRANSACTION_REORGANIZED',payload))
            if count is not None and count>=self.threshold and (old is None or old<self.threshold):events.append(('CONFIRMATION_THRESHOLD_REACHED',payload))
            if old is not None and old>=self.threshold and (count is None or count<self.threshold):events.append(('CONFIRMATION_THRESHOLD_LOST',payload))
            tracked[txid]=current
        cursor=hash_identifier(field_value(result,'lastblock',str))
        if cursor!=chain['bestblockhash']:raise FinancialSafetyError(8008)
        accounting=(self.wallet_journal is not None and WalletReadiness.evaluate(chain,info).ready
            and not self.wallet_journal.recovery_required(TransactionClient(self.rpc,self.wallet_journal)._scope()))
        return cursor,accounting

    def poll(self):
        if not self._lock.acquire(blocking=False):raise ResourceError(9011)
        try:return self._poll()
        except Exception:
            self.store.mark_required()
            raise
        finally:self._lock.release()

    def _poll(self):
        revision,state=self.store.snapshot();chain=self.rpc.call('getblockchaininfo')
        policy=dict(start_height=self.start_height,required_confirmations=self.threshold,recent_history=self.history_limit)
        if state.get('policy',policy)!=policy:raise ValidationError(4005)
        state['policy']=policy
        height=field_value(chain,'blocks',int);tip=hash_identifier(field_value(chain,'bestblockhash',str))
        if height<self.start_height:raise FinancialSafetyError(8008)
        checkpoint=state['checkpoint'];events=[]
        if checkpoint is None:
            block=hash_identifier(self.rpc.call('getblockhash',[self.start_height]))
            checkpoint=dict(schema_version=1,genesis_hash=self.store.identity['genesis_hash'],source_id=self.store.identity['source_id'],
                stream_id=self.store.identity['stream_id'],block_height=self.start_height,block_hash=block,
                last_event_sequence=str(state['sequence']),recovery_state='RECONCILING',accounting_complete=False,
                reconciliation_required=True,updated_at=int(time.time()))
            state['checkpoint']=checkpoint;state['history']={str(self.start_height):block}
            if self.rpc.endpoint.wallet is not None:checkpoint.update(wallet_id=self.rpc.endpoint.wallet,wallet_cursor=block)
        old_height=checkpoint['block_height'];ancestor=min(old_height,height);history=state['history']
        while str(ancestor) in history:
            if hash_identifier(self.rpc.call('getblockhash',[ancestor]))==history[str(ancestor)]:break
            ancestor-=1
        else:
            if checkpoint['recovery_state']!='RECONCILIATION_REQUIRED':events.append(('CHAIN_RECONCILIATION_REQUIRED',dict(reason='ancestor_outside_retained_history')))
            checkpoint.update(recovery_state='RECONCILIATION_REQUIRED',accounting_complete=False,reconciliation_required=True,updated_at=int(time.time()))
            self.store.commit(revision,state,events);return self.store.checkpoint
        for h in range(old_height,ancestor,-1):events.append(('BLOCK_DISCONNECTED',dict(height=h,block_hash=history[str(h)])))
        history={k:v for k,v in history.items() if int(k)<=ancestor}
        target=min(height,ancestor+min(self.history_limit,1000));previous=history[str(ancestor)]
        for h in range(ancestor+1,target+1):
            block=hash_identifier(self.rpc.call('getblockhash',[h]));header=self.rpc.call('getblockheader',[block])
            if header.get('hash')!=block or header.get('height')!=h or header.get('previousblockhash')!=previous or header.get('confirmations',-1)<=0:raise FinancialSafetyError(8008)
            events.append(('BLOCK_CONNECTED',dict(height=h,block_hash=block)));history[str(h)]=block;previous=block
        if ancestor<old_height:events.append(('CHAIN_REORGANIZED',dict(common_ancestor=ancestor,old_height=old_height,new_height=target)))
        if checkpoint['block_hash']!=previous:events.append(('CHAIN_TIP_CHANGED',dict(height=target,block_hash=previous)))
        ready=target==height;accounting=False;cursor=None
        if ready and self.rpc.endpoint.wallet is not None:cursor,accounting=self._wallet(state,events,chain)
        if self.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8008)
        state['history']={k:v for k,v in history.items() if int(k)>=target-self.history_limit+1}
        checkpoint.update(block_height=target,block_hash=previous,recovery_state='READY' if ready else 'RECONCILING',
            accounting_complete=accounting,reconciliation_required=not ready,updated_at=int(time.time()))
        if cursor is not None:checkpoint.update(wallet_id=self.rpc.endpoint.wallet,wallet_cursor=cursor)
        self.store.commit(revision,state,events);return self.store.checkpoint

    def run(self):
        delay=self.interval
        while not self._stop.is_set():
            try:self.poll();delay=self.interval
            except Exception:delay=min(60,max(15,delay*2))
            self._stop.wait(delay)

    async def run_async(self):
        delay=self.interval
        try:
            while not self._stop.is_set():
                try:await asyncio.to_thread(self.poll);delay=self.interval
                except Exception:delay=min(60,max(15,delay*2))
                await asyncio.to_thread(self._stop.wait,delay)
        finally:self.close()

    def consume(self,subscription_id,callback,*,limit=100):
        # Each callback must finish successfully before its individual durable ack.
        for event in self.store.read(subscription_id,limit):
            sequence=event['sequence']
            try:callback(event)
            except Exception:
                self.store.delivery_failed(subscription_id,sequence)
                raise
            self.store.acknowledge(subscription_id,sequence)

    def zmq_capability(self):
        try:value=self.rpc.call('getzmqnotifications')
        except CoreRPCError as error:
            if error.core_rpc_code==-32601:return Capability.UNAVAILABLE
            raise
        if type(value) is not list:raise ValidationError(4005)
        return Capability.AVAILABLE

    def close(self):self._stop.set()
    def __enter__(self):return self
    def __exit__(self,*args):self.close()


__all__=['SQLiteEventStore','CheckpointStore','EventCheckpoint','EventPoller','NotificationTransport','stream_identity']
