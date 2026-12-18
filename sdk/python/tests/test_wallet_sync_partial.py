# SPDX-License-Identifier: MIT
"""Staged SDK6.8 tests: no claim that incomplete mempool/reorg gates have passed."""
from pathlib import Path
from dataclasses import replace
import tempfile
import unittest
from mercatura.network import network_parameters
from mercatura.amounts import Amount
from mercatura.addresses import Address
from mercatura.transactions.models import vector,digest
from mercatura.rpc.models import BlockHeader
from mercatura.wallet.provider import BlockData,ProviderStatus
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.sync import WalletSynchronizer,SyncPolicy
from mercatura.errors import WalletError


class PublicProvider:
    def __init__(self,network):self.network=network;self.height=3;self.hook=None;self.decoded=0
    def block_hash(self,height):return self.network.genesis_hash if height==0 else f'{height:064x}'
    def status(self):return ProviderStatus(self.network,self.height,self.block_hash(self.height),True,False,0,10004)
    def block(self,block_hash):
        height=int(block_hash,16)
        script=b'\x52\x20'+bytes(32)
        raw=b'\x02\0\0\0'+b'\x01'+bytes(32)+bytes(4)+b'\0'+bytes.fromhex('ffffffff')+b'\x01'+(123).to_bytes(8,'little')+vector(script)+height.to_bytes(4,'little')
        txid=digest(raw)
        data=dict(version=2,locktime=height,txid=txid,hash=txid,size=len(raw),vsize=len(raw),weight=len(raw)*4,hex=raw.hex(),vin=[dict(txid='0'*64,vout=0,sequence=4294967295,scriptSig=dict(hex=''))],vout=[dict(n=0,value='1.23',scriptPubKey=dict(hex=script.hex()))])
        if self.hook is not None:
            hook=self.hook;self.hook=None;hook()
        return BlockData(BlockHeader(block_hash,4-height,height,self.block_hash(height-1),None,{}),[data])


class PartialWalletSyncTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'watch.sqlite';self.network=network_parameters('regtest');self.session=WalletSession.create(WalletKind.WATCH_ONLY,self.network)
        self.db=WalletDatabase(self.path,identity=self.session.identity);AddressManager(self.db).watch('receiving',Address(self.network,2,bytes(32)),authorize=True)
        self.provider=PublicProvider(self.network);self.sync=WalletSynchronizer(self.db,self.provider,policy=SyncPolicy(events_per_step=1))
    def tearDown(self):self.db.close();self.session.close();self.temp.cleanup()
    def finish_chain(self):
        for i in range(200):
            result=self.sync.step();self.assertLessEqual(result.events,1)
            if i==5:self.sync=WalletSynchronizer(self.db,self.provider,policy=SyncPolicy(events_per_step=1))
            if result.state=='CHAIN_COMPLETE_AWAITING_MEMPOOL':return
        self.fail('bounded chain did not complete')

    def test_budget_durable_restart_exact_aggregate_and_closed_completeness(self):
        self.finish_chain();snapshot=self.sync.balances()
        self.assertEqual(snapshot.confirmed,369);self.assertEqual(snapshot.immature,0);self.assertIsNone(snapshot.available);self.assertFalse(snapshot.complete_at_anchor)
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0],3)
        self.assertFalse(self.session.readiness.private_key_loaded)

    def test_concurrent_revision_change_discards_uncommitted_frame(self):
        def race():
            with self.db._atomic() as db:db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
        self.provider.hook=race
        with self.assertRaises(WalletError):self.sync.step()
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0],0)
        self.finish_chain();self.assertEqual(self.sync.balances().confirmed,369)

    def test_reorganization_creates_durable_hold_without_claiming_rollback(self):
        self.finish_chain();self.provider.height=2
        progress=self.sync.step();self.assertEqual(progress.state,'RECONCILIATION_REQUIRED');self.assertFalse(progress.complete)
        with self.db._atomic(write=False) as db:
            self.assertEqual(db.execute('SELECT state FROM wallet_sync').fetchone()[0],'RECONCILIATION')
            self.assertIsNotNone(db.execute("SELECT 1 FROM wallet_checkpoints WHERE name='__sdk6_reorg'").fetchone())
        self.assertIsNone(self.sync.balances().available)

    def test_corrupted_checkpoint_creates_controlled_reconciliation_hold(self):
        self.sync.step()
        with self.db._atomic() as db:
            row=db.execute("SELECT cursor FROM wallet_checkpoints WHERE name='__sdk6_chain'").fetchone()
            self.assertIsNotNone(row)
            db.execute("UPDATE wallet_checkpoints SET cursor=? WHERE name='__sdk6_chain'",(b'{}',))
        with self.assertRaises(WalletError) as caught:self.sync.step()
        self.assertEqual(caught.exception.sdk_code,6008)
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT state FROM wallet_sync').fetchone()[0],'RECONCILIATION')
        with self.assertRaises(WalletError):self.sync.balances()

    def test_classification_cursor_is_not_a_million_record_lifetime_ceiling(self):
        from mercatura.wallet.sync import _save,CURSOR
        self.sync.step()
        with self.db._atomic() as db:
            db.execute("UPDATE wallet_sync SET state='SCANNING',height=1,block_hash=? WHERE singleton=1",(self.provider.block_hash(1),))
            value=dict(height=1,block_hash=self.provider.block_hash(1),transaction=0,phase='classify',item=1000001,owned=False,address_highwater=1)
            _save(db,CURSOR,value)
        progress=self.sync.step();self.assertEqual(progress.state,'CLASSIFYING');self.assertFalse(progress.complete)
