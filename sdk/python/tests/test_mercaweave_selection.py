# SPDX-License-Identifier: MIT
"""Native eligibility with synthetic trusted chain evidence; no live spend claim."""
from dataclasses import replace
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
import os,tempfile,unittest
from mercatura.amounts import Amount,FeeRate
from mercatura.blockchain.utxo import OutPoint
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_selection import GroupCoinSelector,GroupSelectionPolicy
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.wallet.sync import CURSOR,_save
from mercatura.wallet.balance_ledger import refresh_output_bucket
from mercatura.transactions.independent import TransactionResources
from mercatura.errors import MercaturaError
from test_wallet_selection import SelectionProvider


class GroupSelectionTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
        self.wallet=EncryptedWallet.create(Path(self.temp.name)/'wallet.sqlite',network_parameters('regtest'),b'fixture-password',native=self.native)
        self.wallet.unlock(b'fixture-password');self.groups=GroupManager(self.wallet.database,wallet=self.wallet)
        self.first=self.groups.create('first',authorize=True);self.second=self.groups.create('second',authorize=True)
        self.addresses=GroupAddressManager(self.groups);self.a=self.addresses.page(self.first,limit=2);self.b=self.addresses.page(self.second,limit=1)
        self.standard=AddressManager(self.wallet.database,wallet=self.wallet).allocate('standard')
        self.provider=SelectionProvider(self.wallet);self.store=WalletStateStore(self.wallet.database);self.number=1
        self.rows=[self.observe(self.a[0].record.sequence,10000),self.observe(self.a[1].record.sequence,9000),self.observe(self.b[0].record.sequence,8000),self.observe(self.standard.sequence,12000),self.observe(self.standard.sequence,12000)]
        self.ready();self.selector=GroupCoinSelector(self.groups,self.provider)

    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def observe(self,address,units,*,height=150,coinbase=False):
        point=OutPoint(f'{self.number:064x}',0);self.number+=1
        return self.store.observe_output(OutputObservation(point,Amount(units),address,'CONFIRMED',height,self.provider.hash,coinbase))

    def ready(self):
        with self.wallet.database._atomic() as db:
            db.execute("UPDATE wallet_sync SET state='READY',height=?,block_hash=?,revision=revision+1 WHERE singleton=1",(self.provider.height,self.provider.hash))
            maximum=db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_addresses').fetchone()[0]
            _save(db,CURSOR,dict(height=self.provider.height+1,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=maximum),True)
            for (sequence,) in db.execute('SELECT sequence FROM wallet_outputs'):refresh_output_bucket(db,sequence)

    def plan(self,selector=None,target=15000,**kwargs):
        return (self.selector if selector is None else selector).plan(Amount(target),fee_rate=FeeRate(1,100),base_size=100,maximum_fee=Amount(1000),**kwargs)

    def test_automatic_and_lowest_fee_choose_actual_eligible_shared_key(self):
        for strategy in ('automatic','lowest_estimated_fee','prefer_mercaweave'):
            selector=GroupCoinSelector(self.groups,self.provider,policy=GroupSelectionPolicy(strategy=strategy))
            plan=self.plan(selector)
            self.assertEqual(tuple(row.sequence for row in plan.outputs),tuple(row.sequence for row in self.rows[:2]))
            self.assertEqual(len({entry.public_key for entry in plan.group_inputs}),1)
            self.assertEqual((plan.estimated_signed_size,plan.estimated_fee.units,plan.metrics.sigop_cost),(5524,56,6))
        limited=GroupCoinSelector(self.groups,self.provider,policy=GroupSelectionPolicy(maximum_strategy_trials=1))
        self.assertEqual(self.plan(limited).estimated_fee.units,108)

    def test_standard_only_and_selected_groups_do_not_silently_fallback(self):
        standard=self.plan(GroupCoinSelector(self.groups,self.provider,policy=GroupSelectionPolicy(strategy='standard_only')))
        self.assertEqual(standard.group_inputs,());self.assertEqual(standard.estimated_fee.units,108)
        selected=GroupCoinSelector(self.groups,self.provider,policy=GroupSelectionPolicy(strategy='selected_groups',selected_groups=(self.second.record_id,)))
        with self.assertRaises(MercaturaError):self.plan(selected)
        plan=self.plan(selected,target=5000);self.assertEqual(plan.group_inputs[0].group_id,self.second.record_id)

    def test_manual_order_all_inputs_and_duplicates(self):
        selector=GroupCoinSelector(self.groups,self.provider,policy=GroupSelectionPolicy(strategy='manual'))
        points=tuple(self.rows[i].observation.outpoint for i in (4,2,0))
        plan=self.plan(selector,explicit_inputs=points)
        self.assertEqual(tuple(row.observation.outpoint for row in plan.outputs),points)
        self.assertEqual(len({entry.public_key for entry in plan.group_inputs}),2)
        with self.assertRaises(MercaturaError):self.plan(selector)
        with self.assertRaises(MercaturaError):self.plan(selector,explicit_inputs=(points[0],points[0]))
        tiny=self.observe(self.standard.sequence,1);self.ready()
        # Two inputs can cover this target; adding the explicitly requested third
        # consumes more fees than its amount. Never return the earlier prefix.
        requested=tuple(row.observation.outpoint for row in (self.rows[3],self.rows[0],tiny))
        with self.assertRaises(MercaturaError) as caught:self.plan(selector,target=21870,explicit_inputs=requested)
        self.assertEqual(caught.exception.sdk_code,8003)

    def test_consolidation_keeps_all_economic_available_inputs(self):
        selector=GroupCoinSelector(self.groups,self.provider,policy=GroupSelectionPolicy(strategy='consolidation'))
        plan=self.plan(selector,target=1000)
        self.assertEqual(len(plan.outputs),5);self.assertEqual(len(plan.group_inputs),3)
        self.assertEqual(plan.total.units,51000);self.assertEqual(plan.metrics.sigop_cost,19)

    def test_limits_maturity_confirmations_and_incomplete_readiness(self):
        for policy in (GroupSelectionPolicy(maximum_candidates=1),GroupSelectionPolicy(maximum_inputs=1),GroupSelectionPolicy(minimum_confirmations=60)):
            with self.assertRaises(MercaturaError):self.plan(GroupCoinSelector(self.groups,self.provider,policy=policy))
        coinbase=self.observe(self.a[0].record.sequence,60000,height=101,coinbase=True);self.ready()
        self.assertNotIn(coinbase.sequence,[row.sequence for row in self.plan().outputs])
        self.provider.height=201;self.ready()
        self.assertEqual(self.plan().outputs[0].sequence,coinbase.sequence)
        with self.wallet.database._atomic() as db:db.execute("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1")
        with self.assertRaises(MercaturaError):self.plan()

    def test_independent_resource_dimensions_and_fee_limit(self):
        for resources in (TransactionResources(maximum_bytes=1000),TransactionResources(maximum_weight=1000),TransactionResources(maximum_verification_cost=4)):
            with self.assertRaises(MercaturaError):self.plan(GroupCoinSelector(self.groups,self.provider,resources=resources))
        with self.assertRaises(MercaturaError):self.selector.plan(Amount(15000),fee_rate=FeeRate(1,100),base_size=100,maximum_fee=Amount(0))

    def test_reservations_exclude_concurrent_workers_and_cancel_preserves_claim(self):
        plan=self.plan()
        def reserve(index):
            try:return self.selector.reserve('worker-'+str(index),plan,wallet=self.wallet,intent=dict(purpose='synthetic'),authorize=True)
            except MercaturaError:return None
        with ThreadPoolExecutor(max_workers=2) as workers:results=list(workers.map(reserve,range(2)))
        tickets=[value for value in results if value is not None];self.assertEqual(len(tickets),1)
        self.assertEqual(len(tickets[0].input_sequences),2)
        self.selector.cancel_unsigned(tickets[0],authorize=True)
        with self.assertRaises(MercaturaError):self.selector.reserve(tickets[0].operation,plan,wallet=self.wallet,intent=dict(purpose='synthetic'),authorize=True)

    def test_authorization_changed_metadata_unknown_remote_and_lock_fail_closed(self):
        plan=self.plan()
        with self.assertRaises(MercaturaError) as caught:self.selector.reserve('no',plan,wallet=self.wallet,intent={})
        self.assertEqual(caught.exception.sdk_code,8007)
        altered=replace(plan,group_inputs=(replace(plan.group_inputs[0],nonce=bytes(32)),)+plan.group_inputs[1:])
        with self.assertRaises(MercaturaError) as caught:self.selector.reserve('changed',altered,wallet=self.wallet,intent={},authorize=True)
        self.assertEqual(caught.exception.sdk_code,8006)
        self.provider.unknown=True
        with self.assertRaises(MercaturaError) as caught:self.selector.reserve('unknown',plan,wallet=self.wallet,intent={},authorize=True)
        self.assertEqual(caught.exception.sdk_code,6007)
        self.provider.unknown=False;self.wallet.lock()
        with self.assertRaises(MercaturaError):self.selector.reserve('locked',plan,wallet=self.wallet,intent={},authorize=True)
        self.assertIsNone(self.store.operation('changed'));self.assertIsNone(self.store.operation('unknown'))

    def test_small_members_can_be_economic_together_and_do_not_gain_false_authority(self):
        points=[]
        for index in range(8):points.append(self.observe(self.a[index%2].record.sequence,1000).observation.outpoint)
        self.ready();selector=GroupCoinSelector(self.groups,self.provider,policy=GroupSelectionPolicy(strategy='selected_groups',selected_groups=(self.first.record_id,)))
        # At1unit/byte neither1000-unit member alone pays an anchor. A sufficiently
        # large eligible bundle can pay that one anchor and compact references.
        plan=selector.plan(Amount(1000),fee_rate=FeeRate(1,1),base_size=100,maximum_fee=Amount(10000),explicit_inputs=tuple(points))
        self.assertEqual(len(plan.outputs),8);self.assertEqual(plan.total.units,8000)
        self.assertEqual(len({entry.public_key for entry in plan.group_inputs}),1)
        for row in self.rows:self.store.observe_output(replace(row.observation,state='SPENT',spending_txid='d'*64),expected_version=row.version)
        self.ready()
        automatic=selector.plan(Amount(1000),fee_rate=FeeRate(1,1),base_size=100,maximum_fee=Amount(10000))
        self.assertGreaterEqual(len(automatic.outputs),7)
        self.assertTrue(all(row.observation.amount.units==1000 for row in automatic.outputs))
        self.assertGreaterEqual(automatic.total.units-automatic.estimated_fee.units,1000)


if __name__=='__main__':unittest.main()
