# SPDX-License-Identifier: MIT
from pathlib import Path
import os,tempfile,unittest
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_balances import GroupMonitor,GroupBalancePolicy
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.wallet.sync import CURSOR,_save
from mercatura.wallet.balance_ledger import refresh_output_bucket
from mercatura.errors import MercaturaError
from test_wallet_signing import SigningProvider
from test_wallet_sync import PoolProvider,raw_transaction
from mercatura.wallet.provider import BlockData
from mercatura.rpc.models import BlockHeader
from mercatura.wallet.sync import SyncPolicy


class GroupBalanceTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'wallet.sqlite';self.network=network_parameters('regtest')
        self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);self.wallet=EncryptedWallet.create(self.path,self.network,b'fixture-password',native=self.native)
        self.wallet.unlock(b'fixture-password');self.groups=GroupManager(self.wallet.database,wallet=self.wallet)
        self.first=self.groups.create('first',authorize=True);self.second=self.groups.create('second',authorize=True)
        self.addresses=GroupAddressManager(self.groups);self.a=self.addresses.page(self.first,limit=2);self.b=self.addresses.page(self.second,limit=1)
        self.standard=AddressManager(self.wallet.database,wallet=self.wallet).allocate('standard')
        self.provider=SigningProvider(self.network);self.store=WalletStateStore(self.wallet.database);self.number=1
        self.ready()
        self.confirmed=self.observe(self.a[0].record.sequence,10000)
        self.observe(self.a[0].record.sequence,5000,state='UNCONFIRMED')
        self.immature=self.observe(self.a[0].record.sequence,9000,height=101,coinbase=True)
        self.reserved=self.observe(self.a[1].record.sequence,3000)
        self.observe(self.b[0].record.sequence,7000)
        self.observe(self.standard.sequence,11000)
        self.ready()
        self.store.record_operation('reservation','PAYMENT',dict(units=1))
        self.store._reserve_inputs('reservation',(self.reserved,),generation=self.wallet._generation)
        self.monitor=GroupMonitor(self.groups,self.provider,policy=GroupBalancePolicy(records_per_step=2))

    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def ready(self):
        with self.wallet.database._atomic() as db:
            db.execute("UPDATE wallet_sync SET state='READY',height=?,block_hash=?,revision=revision+1 WHERE singleton=1",(self.provider.height,self.provider.tip))
            maximum=db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_addresses').fetchone()[0]
            _save(db,CURSOR,dict(height=self.provider.height+1,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=maximum),True)

    def observe(self,address,units,*,state='CONFIRMED',height=150,coinbase=False):
        point=OutPoint(f'{self.number:064x}',0);self.number+=1
        return self.store.observe_output(OutputObservation(point,Amount(units),address,state,None if state=='UNCONFIRMED' else height,None if state=='UNCONFIRMED' else self.provider.tip,coinbase))

    def finish(self,group=None,*,address=None,restart=False):
        for index in range(200):
            result=self.monitor.balances(group,address=address,restart=restart and index==0)
            self.assertLessEqual(result.processed,2)
            if result.complete_at_anchor:return result
        self.fail('Bounded group report did not complete')

    def test_exact_group_address_and_aggregate_balances_exclude_standard_funds(self):
        first=self.finish(self.first)
        self.assertEqual((first.confirmed,first.unconfirmed,first.immature,first.reserved,first.available),(13000,5000,9000,3000,10000))
        address=self.finish(self.first,address=self.a[0]);self.assertEqual(address.confirmed,10000)
        all_groups=self.finish();self.assertEqual((all_groups.confirmed,all_groups.available),(20000,17000))
        self.assertEqual(self.monitor.wallet_balances().confirmed,31000)

    def test_restart_continues_saved_bounded_report(self):
        first=self.monitor.balances(self.first);self.assertFalse(first.complete_at_anchor)
        with EncryptedWallet(WalletDatabase(self.path),self.native) as reopened:
            groups=GroupManager(reopened.database,wallet=reopened)
            monitor=GroupMonitor(groups,self.provider,policy=GroupBalancePolicy(records_per_step=2))
            for _ in range(200):
                result=monitor.balances(self.first)
                if result.complete_at_anchor:break
            else:self.fail('restart lost report progress')
            self.assertEqual(result.confirmed,13000)

    def test_concurrent_ledger_change_requires_explicit_report_restart(self):
        self.monitor.balances(self.first)
        self.observe(self.a[0].record.sequence,77)
        self.ready()
        stale=self.monitor.balances(self.first)
        self.assertEqual(stale.state,'STALE_RESTART_REQUIRED');self.assertIsNone(stale.available)
        result=self.finish(self.first,restart=True);self.assertEqual(result.confirmed,13077)

    def test_wallet_maturity101_and_confirmation_loss_reclassification(self):
        self.assertEqual(self.finish(self.first).immature,9000)
        self.provider.height=201;self.provider.tip='b'*64;self.ready()
        with self.wallet.database._atomic() as db:refresh_output_bucket(db,self.immature.sequence)
        result=self.finish(self.first,restart=True)
        self.assertEqual((result.confirmed,result.immature),(22000,0))
        old=self.store.output(self.confirmed.observation.outpoint)
        from dataclasses import replace
        self.store.observe_output(replace(old.observation,state='UNKNOWN',height=None,block_hash=None),expected_version=old.version)
        with self.wallet.database._atomic() as db:db.execute("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1")
        report=self.monitor.balances(self.first,restart=True)
        self.assertFalse(report.complete_at_anchor);self.assertIsNone(report.available)

    def test_unresolved_financial_and_recovery_holds_mask_group_availability(self):
        self.finish(self.first)
        operation=self.store.record_operation('ambiguous','PAYMENT',dict(units=1))
        with self.wallet.database._atomic() as db:db.execute("UPDATE wallet_operations SET state='AMBIGUOUS',version=version+1 WHERE sequence=?",(operation.sequence,))
        result=self.monitor.balances(self.first)
        self.assertEqual(result.state,'ACCOUNTING_HELD');self.assertIsNone(result.available)

    def test_query_plan_and_corrupt_cursor_fail_closed(self):
        self.monitor.balances(self.first)
        with self.wallet.database._atomic() as db:
            plan=' '.join(str(row) for row in db.execute('EXPLAIN QUERY PLAN SELECT sequence FROM wallet_outputs WHERE address_sequence=1 AND sequence>0 ORDER BY sequence LIMIT 2'))
            self.assertIn('output_address_sequence',plan);self.assertNotIn('TEMP B-TREE',plan)
            db.execute("UPDATE wallet_checkpoints SET cursor=? WHERE name=?",(b'{}','__sdk7_balances:'+self.first.record_id))
        with self.assertRaises(MercaturaError):self.monitor.balances(self.first)
        self.assertIsNone(self.monitor.wallet_balances().available)


class GroupDiscoveryProvider(PoolProvider):
    def __init__(self,network,outputs):
        super().__init__(network);self.outputs=outputs

    def block(self,block_hash):
        height=int(block_hash,16)
        tx=raw_transaction(OutPoint(f'{height:064x}',0),self.outputs,height)
        if self.hook is not None:
            hook=self.hook;self.hook=None;hook()
        return BlockData(BlockHeader(block_hash,4-height,height,self.block_hash(height-1),None,{}),[dict(version=tx.version,locktime=tx.locktime,txid=tx.txid.value,hash=tx.wtxid.value,size=tx.metrics.serialized,vsize=tx.metrics.serialized,weight=tx.metrics.serialized*4,hex=tx.raw,vin=[dict(txid=i.outpoint.txid,vout=i.outpoint.index,sequence=i.sequence,scriptSig=dict(hex=i.script_sig.hex())) for i in tx.inputs],vout=[dict(n=o.index,value=str(o.amount),scriptPubKey=dict(hex=o.script.hex())) for o in tx.outputs])])


class GroupDiscoveryTests(unittest.TestCase):
    """Actual shared discovery paths, synthetic public chain/mempool evidence."""
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'wallet.sqlite';self.network=network_parameters('regtest')
        self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);self.wallet=EncryptedWallet.create(self.path,self.network,b'fixture-password',native=self.native)
        self.wallet.unlock(b'fixture-password');self.groups=GroupManager(self.wallet.database,wallet=self.wallet)
        self.group=self.groups.create('group',authorize=True)
        self.addresses=GroupAddressManager(self.groups).page(self.group,limit=2)
        self.standard=AddressManager(self.wallet.database,wallet=self.wallet).allocate('standard')
        self.provider=GroupDiscoveryProvider(self.network,[(100,self.addresses[0].script),(200,self.addresses[1].script),(400,self.standard.script)])
        self.monitor=GroupMonitor(self.groups,self.provider,policy=GroupBalancePolicy(records_per_step=8),sync_policy=SyncPolicy(events_per_step=2))

    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def finish(self):
        for _ in range(2000):
            result=self.monitor.step();self.assertLessEqual(result.events,2)
            if result.complete:return
        self.fail('bounded mixed discovery did not finish')

    def report(self,*,restart=False):
        for i in range(100):
            value=self.monitor.balances(self.group,restart=restart and i==0)
            self.assertLessEqual(value.processed,8)
            if value.complete_at_anchor:return value
        self.fail('bounded group totals did not finish')

    def test_shared_v3_confirmed_mempool_repeated_outputs_and_replay(self):
        self.finish();self.assertEqual(self.report().confirmed,900)
        self.assertEqual(self.monitor.wallet_balances().confirmed,2100)
        tx=raw_transaction(OutPoint('f'*64,0),[(33,self.addresses[0].script),(44,self.addresses[0].script),(55,self.standard.script)],7)
        self.provider.pool={tx.txid.value:tx};self.provider.order=(tx.txid.value,);self.provider.sequence=1
        self.finish();self.assertEqual(self.report(restart=True).unconfirmed,77)
        self.provider.sequence=2;self.finish();self.assertEqual(self.report().unconfirmed,77)
        with self.wallet.database._atomic(write=False) as db:
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0],12)

    def test_reorganization_and_restart_preserve_group_ownership(self):
        self.finish();self.assertEqual(self.report().available,900)
        self.provider.height=2;self.assertEqual(self.monitor.step().state,'RECONCILIATION_REQUIRED')
        for _ in range(100):
            progress=self.monitor.step()
            if progress.state=='RECONCILIATION_REQUIRED':break
        self.assertIsNone(self.monitor.wallet_balances().available)
        self.wallet.close();self.wallet=EncryptedWallet(WalletDatabase(self.path),self.native)
        self.groups=GroupManager(self.wallet.database,wallet=self.wallet)
        self.monitor=GroupMonitor(self.groups,self.provider,policy=GroupBalancePolicy(records_per_step=8),sync_policy=SyncPolicy(events_per_step=2))
        self.provider.height=3;self.finish();self.assertEqual(self.report(restart=True).available,900)
        self.assertEqual(len(GroupAddressManager(self.groups).page(self.group,limit=64)),64)

    def test_concurrent_discovery_revision_rejects_partial_frame(self):
        def changed():
            with self.wallet.database._atomic() as db:db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
        self.provider.hook=changed
        with self.assertRaises(MercaturaError):
            for _ in range(10):self.monitor.step()
        with self.wallet.database._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0],0)
        self.finish();self.assertEqual(self.report().confirmed,900)


if __name__=='__main__':unittest.main()
