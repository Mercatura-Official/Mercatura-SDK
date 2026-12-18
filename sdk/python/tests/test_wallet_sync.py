# SPDX-License-Identifier: MIT
"""Synthetic discovery/mempool tests; live Core evidence is recorded separately."""
from pathlib import Path
import hashlib
import tempfile
import unittest
from mercatura.amounts import Amount
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.network import network_parameters
from mercatura.transactions.models import Transaction,vector,digest
from mercatura.wallet.provider import MempoolSnapshot,TransactionEvidence,Availability,BlockData
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.sync import WalletSynchronizer,SyncPolicy
from test_wallet_sync_partial import PublicProvider


def raw_transaction(point,outputs,locktime):
    encoded=b'\x02\0\0\0'+b'\x01'+bytes.fromhex(point.txid)[::-1]+point.index.to_bytes(4,'little')+b'\0'+bytes.fromhex('ffffffff')
    encoded+=bytes([len(outputs)])+b''.join(amount.to_bytes(8,'little')+vector(script) for amount,script in outputs)+locktime.to_bytes(4,'little')
    txid=digest(encoded)
    value=dict(version=2,locktime=locktime,txid=txid,hash=txid,size=len(encoded),vsize=len(encoded),weight=len(encoded)*4,hex=encoded.hex(),vin=[dict(txid=point.txid,vout=point.index,sequence=4294967295,scriptSig=dict(hex=''))],vout=[dict(n=i,value=str(Amount(amount)),scriptPubKey=dict(hex=script.hex())) for i,(amount,script) in enumerate(outputs)])
    return Transaction.from_rpc(value,encoded.hex())


class PoolProvider(PublicProvider):
    def __init__(self,network):super().__init__(network);self.pool={};self.order=();self.sequence=0
    def mempool_snapshot(self,*,maximum_transactions=10000):
        return MempoolSnapshot(self.sequence,self.order,hashlib.sha256(''.join(self.order).encode('ascii')).hexdigest(),self.block_hash(self.height))
    def transaction(self,txid):
        transaction=self.pool.get(txid)
        return TransactionEvidence(Availability.UNKNOWN if transaction is None else Availability.PRESENT,transaction,'SIMULATED')
    def unspent(self,outpoint):
        from mercatura.blockchain.utxo import UTXOObservation,UTXOState
        return UTXOObservation(outpoint,UTXOState.UNKNOWN,self.block_hash(self.height),None,None,None,None)


class WalletSyncTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'watch.sqlite';self.network=network_parameters('regtest');self.session=WalletSession.create(WalletKind.WATCH_ONLY,self.network)
        self.db=WalletDatabase(self.path,identity=self.session.identity);self.addresses=AddressManager(self.db);self.addresses.watch('receiving',Address(self.network,2,bytes(32)),authorize=True)
        self.provider=PoolProvider(self.network);self.sync=WalletSynchronizer(self.db,self.provider,policy=SyncPolicy(events_per_step=1))
    def tearDown(self):self.db.close();self.session.close();self.temp.cleanup()
    def finish(self,maximum=300):
        for i in range(maximum):
            result=self.sync.step();self.assertLessEqual(result.events,1)
            if i==5:self.sync=WalletSynchronizer(self.db,self.provider,policy=SyncPolicy(events_per_step=1))
            if result.complete:return
        self.fail('discovery did not finish')

    def test_confirmed_balances_release_only_after_captured_mempool_and_restart(self):
        self.assertIsNone(self.sync.balances().available)
        self.finish();balance=self.sync.balances();self.assertEqual(balance.confirmed,369);self.assertEqual(balance.available,369);self.assertTrue(balance.complete_at_anchor)
        self.assertFalse(self.session.readiness.private_key_loaded)

    def test_unconfirmed_parent_child_repeated_outputs_exact_accounting_and_replay(self):
        self.finish();own=Address(self.network,2,bytes(32)).script_pub_key;foreign=Address(self.network,3,bytes(32)).script_pub_key
        parent=raw_transaction(OutPoint('f'*64,0),[(300,own),(700,own)],7)
        child=raw_transaction(OutPoint(parent.txid.value,0),[(200,foreign),(99,own)],8)
        self.provider.pool={p.txid.value:p for p in (parent,child)};self.provider.order=(parent.txid.value,child.txid.value);self.provider.sequence=1
        self.finish();balance=self.sync.balances();self.assertEqual(balance.confirmed,369);self.assertEqual(balance.unconfirmed,799);self.assertEqual(balance.available,369)
        self.provider.sequence=2;self.finish();self.assertEqual(self.sync.balances().unconfirmed,799)
        with self.db._atomic(write=False) as db:
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0],6)
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_history').fetchone()[0],5)
        self.provider.pool={};self.provider.order=();self.provider.sequence=3
        for _ in range(100):
            result=self.sync.step()
            if result.state=='RECONCILIATION_REQUIRED':break
        else:self.fail('stale incoming facts were silently discarded')
        self.assertFalse(result.complete);self.assertIsNone(self.sync.balances().available)

    def test_global_unresolved_operation_hold_masks_availability(self):
        self.finish()
        from mercatura.wallet.storage import WalletStateStore
        store=WalletStateStore(self.db);record=store.record_operation('held','PAYMENT',dict(amount=1))
        with self.db._atomic() as db:db.execute("UPDATE wallet_operations SET state='AMBIGUOUS',version=version+1 WHERE sequence=?",(record.sequence,))
        self.assertIsNone(self.sync.balances().available)
        self.assertFalse(self.sync.balances().complete_at_anchor)

    def test_reorg_rollback_restart_and_reconsider_preserve_permanent_facts(self):
        self.finish();self.provider.height=2
        self.assertEqual(self.sync.step().state,'RECONCILIATION_REQUIRED')
        for i in range(100):
            result=self.sync.step();self.assertLessEqual(result.events,1)
            if i==4:
                self.db.close();self.db=WalletDatabase(self.path);self.sync=WalletSynchronizer(self.db,self.provider,policy=SyncPolicy(events_per_step=1))
            if result.state=='RECONCILIATION_REQUIRED':break
        else:self.fail('rollback did not finish its bounded work')
        self.assertIsNone(self.sync.balances().available)
        with self.db._atomic(write=False) as db:
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0],3)
            self.assertEqual(db.execute("SELECT count(*) FROM wallet_outputs WHERE state='UNKNOWN'").fetchone()[0],1)
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_chain_anchors WHERE active=1').fetchone()[0],3)
        self.provider.height=3;self.finish();self.assertEqual(self.sync.balances().available,369)
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_chain_anchors WHERE active=1').fetchone()[0],4)

    def test_reorg_mid_transaction_retains_history_and_rolls_back_partial_output(self):
        for _ in range(100):
            self.sync.step()
            with self.db._atomic(write=False) as db:
                observed=db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0]
                height=db.execute('SELECT height FROM wallet_sync').fetchone()[0]
            if observed==3 and height==2:break
        else:self.fail('partial block boundary not reached')
        self.provider.height=2
        self.assertEqual(self.sync.step().state,'RECONCILIATION_REQUIRED')
        for _ in range(100):
            result=self.sync.step()
            if result.state=='RECONCILIATION_REQUIRED':break
        else:self.fail('partial block rollback not bounded')
        self.assertEqual(self.sync.balances().unknown,123)
        self.provider.height=3;self.finish();self.assertEqual(self.sync.balances().available,369)

    def test_late_watch_address_is_durably_rescanned_without_skipping_history(self):
        self.sync.step();self.addresses.watch('late',Address(self.network,2,bytes([1])*32),authorize=True)
        self.finish();self.assertEqual(self.sync.balances().available,369)
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_address_scan WHERE scan_required=1').fetchone()[0],0)

    def test_balance_read_concurrent_change_cannot_claim_complete(self):
        self.finish();original=self.provider.status
        def changed():
            with self.db._atomic() as db:db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
            return original()
        self.provider.status=changed
        self.assertIsNone(self.sync.balances().available)

    def test_inconsistent_forward_cursor_cannot_finalize_readiness(self):
        from mercatura.wallet.sync import _save,CURSOR
        from mercatura.errors import WalletError
        self.finish()
        with self.db._atomic() as db:
            cursor=dict(height=5,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=1)
            _save(db,CURSOR,cursor)
        with self.assertRaises(WalletError) as caught:self.sync.step()
        self.assertEqual(caught.exception.sdk_code,6008)
        self.assertIsNone(self.sync.balances().available)
