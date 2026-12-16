# SPDX-License-Identifier: MIT
import hashlib
import asyncio
import sqlite3
from pathlib import Path
import tempfile
import unittest
from mercatura.errors import ResourceError
from mercatura.events import SQLiteEventStore,EventPoller,stream_identity
from mercatura.events.store import MAX_SEQUENCE,key
from mercatura.network import network_parameters
from mercatura.rpc import Endpoint


class Chain:
    def __init__(self,wallet=False):
        self.endpoint=Endpoint(network_parameters('regtest'),wallet='fixture' if wallet else None)
        self.blocks=[self.endpoint.network.genesis_hash];self.headers={};self.count=2;self.calls=[];self.cursors=[]
    def extend(self,label,count):
        for _ in range(count):
            h=len(self.blocks);block=hashlib.sha256((label+str(h)).encode()).hexdigest()
            self.headers[block]=dict(hash=block,height=h,previousblockhash=self.blocks[-1],confirmations=1);self.blocks.append(block)
    def call(self,method,params=None):
        self.calls.append(method)
        if method=='getblockchaininfo':return dict(blocks=len(self.blocks)-1,headers=len(self.blocks)-1,bestblockhash=self.blocks[-1],initialblockdownload=False)
        if method=='getbestblockhash':return self.blocks[-1]
        if method=='getblockhash':return self.blocks[params[0]]
        if method=='getblockheader':return self.headers[params[0]]
        if method=='getwalletinfo':return dict(lastprocessedblock=dict(hash=self.blocks[-1],height=len(self.blocks)-1))
        if method=='listsinceblock':
            self.cursors.append(params[0]);return dict(transactions=[dict(txid='a'*64)],removed=[],lastblock=self.blocks[-1])
        if method=='gettransaction':return dict(txid='a'*64,confirmations=self.count,blockhash=self.blocks[1] if self.count else None)
        raise AssertionError('unexpected/mutating RPC: '+method)


class EventTests(unittest.TestCase):
    def setup_stream(self,d,chain,**kwargs):
        identity=stream_identity(chain,source_id='fixture',stream_id='chain')
        store=SQLiteEventStore(Path(d)/'events',identity,maximum_pending=kwargs.pop('maximum_pending',4096))
        store.subscribe('consumer')
        poller=EventPoller(chain,store,source_id='fixture',stream_id='chain',**kwargs)
        return store,poller

    def drain(self,store):
        events=store.read('consumer',1000)
        for event in events:store.acknowledge('consumer',event['sequence'])
        return events

    def test_ordered_reorganization_and_duplicate_poll(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain();chain.extend('a',3);store,poller=self.setup_stream(d,chain)
            with store:
                poller.poll();self.drain(store)
                chain.blocks=chain.blocks[:2];chain.extend('b',2)
                poller.poll();events=self.drain(store)
                self.assertEqual([e['payload']['height'] for e in events if e['event_type']=='BLOCK_DISCONNECTED'],[3,2])
                self.assertEqual([e['payload']['height'] for e in events if e['event_type']=='BLOCK_CONNECTED'],[2,3])
                sequence=store.checkpoint.value['last_event_sequence'];poller.poll()
                self.assertEqual(store.checkpoint.value['last_event_sequence'],sequence)

    def test_restart_replay_callback_failure_and_ack_contiguity(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain();chain.extend('a',2);store,poller=self.setup_stream(d,chain)
            poller.poll();first=store.read('consumer')
            with self.assertRaises(ResourceError):store.acknowledge('consumer',first[-1]['sequence'])
            def fail(event):raise ValueError('consumer fixture')
            with self.assertRaises(ValueError):poller.consume('consumer',fail)
            store.close()
            store,poller=self.setup_stream(d,chain)
            with store:
                replay=store.read('consumer');self.assertEqual([e['event_id'] for e in first],[e['event_id'] for e in replay])
                self.assertTrue(all(e['replay'] for e in replay))
                self.drain(store);self.assertEqual(store.read('consumer'),())
                store.close_subscription('consumer')
                with self.assertRaises(ResourceError):store.read('consumer')

    def test_backpressure_does_not_advance_checkpoint(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain();chain.extend('a',1);store,poller=self.setup_stream(d,chain,maximum_pending=2)
            with store:
                poller.poll();old=store.checkpoint.value['block_hash'];chain.extend('a',1)
                with self.assertRaises(ResourceError):poller.poll()
                self.assertEqual(store.checkpoint.value['block_hash'],old);self.assertFalse(store.checkpoint.ready)
                self.drain(store);poller.poll();self.assertTrue(store.checkpoint.ready)

    def test_deep_reorg_requires_reconciliation(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain();chain.extend('a',3);store,poller=self.setup_stream(d,chain,recent_history=2)
            with store:
                poller.poll();poller.poll();old=store.checkpoint.value['block_hash']
                chain.blocks=chain.blocks[:1];chain.extend('b',3);poller.poll()
                self.assertFalse(store.checkpoint.ready);self.assertEqual(store.checkpoint.value['block_hash'],old)
                self.assertIn('CHAIN_RECONCILIATION_REQUIRED',[e['event_type'] for e in store.read('consumer')])

    def test_threshold_loss_is_reversible(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain(wallet=True);chain.extend('a',2);store,poller=self.setup_stream(d,chain,required_confirmations=2)
            with store:
                poller.poll();self.assertIn('CONFIRMATION_THRESHOLD_REACHED',[e['event_type'] for e in self.drain(store)])
                chain.count=0;poller.poll();events=self.drain(store)
                self.assertIn('CONFIRMATION_THRESHOLD_LOST',[e['event_type'] for e in events])
                chain.count=2;poller.poll();self.assertIn('CONFIRMATION_THRESHOLD_REACHED',[e['event_type'] for e in self.drain(store)])

    def test_uint64_no_wrap_and_atomic_rollback(self):
        self.assertLess(key(2**63-1),key(2**63))
        with tempfile.TemporaryDirectory() as d:
            store,poller=self.setup_stream(d,Chain())
            with store:
                revision,state=store.snapshot();state['sequence']=MAX_SEQUENCE-1;store.commit(revision,state,[])
                revision,state=store.snapshot();store.commit(revision,state,[('CHAIN_TIP_CHANGED',{})])
                revision,state=store.snapshot()
                with self.assertRaises(ResourceError):store.commit(revision,state,[('CHAIN_TIP_CHANGED',{})])
                self.assertEqual(store.snapshot()[1]['sequence'],MAX_SEQUENCE)

    def test_chunking_preserves_original_wallet_cursor(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain(wallet=True);chain.extend('a',3);store,poller=self.setup_stream(d,chain,recent_history=2)
            with store:
                self.assertFalse(poller.poll().ready);self.assertTrue(poller.poll().ready)
                self.assertEqual(chain.cursors,[chain.blocks[0]])

    def test_changed_tip_does_not_publish_partial_observation(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain();chain.extend('a',1);store,poller=self.setup_stream(d,chain)
            with store:
                original=chain.call
                chain.call=lambda method,params=None:'f'*64 if method=='getbestblockhash' else original(method,params)
                with self.assertRaises(Exception):poller.poll()
                self.assertIsNone(store.checkpoint);self.assertEqual(store.read('consumer'),())

    def test_async_shutdown_and_identity_rejection(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain();store,poller=self.setup_stream(d,chain)
            with store:
                async def run():
                    task=asyncio.create_task(poller.run_async())
                    await asyncio.sleep(.02);poller.close();await asyncio.wait_for(task,2)
                asyncio.run(run())
                identity=stream_identity(chain,source_id='different',stream_id='chain')
                with self.assertRaises(Exception):SQLiteEventStore(Path(d)/'events',identity)

    def test_storage_failure_does_not_publish_or_advance(self):
        with tempfile.TemporaryDirectory() as d:
            chain=Chain();chain.extend('a',1);store,poller=self.setup_stream(d,chain)
            with store:
                store._db.execute("CREATE TRIGGER fixture_abort BEFORE INSERT ON event_log BEGIN SELECT RAISE(ABORT,'fixture'); END")
                with self.assertRaises(sqlite3.IntegrityError):poller.poll()
                self.assertIsNone(store.checkpoint);self.assertEqual(store.read('consumer'),())
                store._db.execute('DROP TRIGGER fixture_abort');poller.poll();self.assertTrue(store.checkpoint.ready)


if __name__=='__main__':unittest.main()
