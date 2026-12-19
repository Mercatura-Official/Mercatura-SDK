# SPDX-License-Identifier: MIT
"""Exact public funding/resource models; dummy witness bytes are not signatures."""
from dataclasses import replace
from fractions import Fraction
from pathlib import Path
import os,tempfile,unittest,uuid
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.transactions.models import TransactionOutput,SpentOutput
from mercatura.transactions.independent import TransactionResources
from mercatura.transactions.wire import serialize_transaction,decode_transaction
from mercatura.wallet.group_fees import fund_grouped,verify_grouped_fees,compare_group_costs,GroupFeePlanner
from mercatura.wallet.group_selection import GroupSelectionPlan,GroupInput,GroupCoinSelector,selection_metrics
from mercatura.wallet.storage import StoredOutput,OutputObservation,WalletStateStore
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.sync import CURSOR,_save
from mercatura.errors import MercaturaError
import test_mercaweave_transactions as transaction_fixture
from test_wallet_selection import SelectionProvider


class GroupFeeTests(unittest.TestCase):
    def setUp(self):
        self.fixture=transaction_fixture.GroupTransactionTests();self.fixture.setUp();self.network=self.fixture.network;self.native=self.fixture.native
        self.wallet_id=str(uuid.uuid4());self.ids=[str(uuid.uuid4()),str(uuid.uuid4())]
        self.rate=FeeRate(1,1000);self.limits=FeeLimits(Amount(1000),FeeRate(1,100));self.recipient=TransactionOutput(self.fixture.weave_destination,Amount(1000))

    def tearDown(self):self.fixture.tearDown()

    def selection(self,total,layout=(0,0)):
        inputs,spent,members=self.fixture.fixture(layout)
        units=[total//len(layout)]*len(layout);units[-1]+=total-sum(units)
        spent=tuple(replace(output,amount=Amount(amount)) for output,amount in zip(spent,units))
        rows=tuple(StoredOutput(index+1,OutputObservation(output.outpoint,output.amount,index+1,'CONFIRMED',1,'a'*64),0) for index,output in enumerate(spent))
        entries=tuple(GroupInput(member.input_index+1,self.ids[layout[member.input_index]],member.public_key,member.nonce) for member in members)
        metrics=selection_metrics(100,len(layout),entries)
        plan=GroupSelectionPlan(self.wallet_id,self.network.genesis_hash,rows,Amount(1000),self.rate.fee(metrics.effective),metrics.serialized,100,self.rate,Amount(1000),200,'b'*64,0,'automatic',entries)
        return plan,spent

    def preview(self,total=2000,layout=(0,0),**options):
        plan,spent=self.selection(total,layout)
        return fund_grouped(self.native,self.network,plan,(self.recipient,),spent_outputs=spent,change_address=self.fixture.destination,limits=self.limits,**options)

    def test_exact_change_and_recipient_indexes_at_each_position(self):
        for position in (0,1):
            preview=self.preview(change_position=position)
            self.assertEqual((preview.change.amount.units,preview.encoded_fee.units),(994,6))
            self.assertEqual(preview.prepared.change_index,position)
            self.assertEqual(preview.prepared.transaction.outputs[preview.prepared.recipient_indexes[0]].amount.units,1000)
            self.assertEqual(verify_grouped_fees(preview,self.fixture.dummy_wire(preview.prepared)),Amount(6))

    def test_no_change_and_explicit_remainder_permission(self):
        exact=self.preview(1006);self.assertIsNone(exact.change)
        with self.assertRaises(MercaturaError):self.preview(1007)
        permitted=self.preview(1007,allow_fee_remainder=True);self.assertEqual((permitted.encoded_fee.units,permitted.required_fee.units),(7,6))
        raw=self.fixture.dummy_wire(permitted.prepared)
        self.assertEqual(verify_grouped_fees(permitted,raw),Amount(7))
        self.assertEqual(compare_group_costs(permitted.prepared,self.rate,observed_raw=raw).grouped.required_fee,Amount(6))

    def test_counterfactual_quotes_distinguish_single_group_mixed_and_actual_shape(self):
        for layout in ((0,),(0,0),(0,1,0,None)):
            preview=self.preview(100000,layout);prepared=preview.prepared
            estimated=compare_group_costs(prepared,FeeRate(1,1));measured=compare_group_costs(prepared,FeeRate(1,1),observed_raw=self.fixture.dummy_wire(prepared))
            self.assertEqual(estimated.grouped.metrics,measured.grouped.metrics)
            self.assertEqual(measured.grouped.evidence,'MEASURED_CONTAINER_NOT_AUTHORIZATION')
            self.assertEqual(estimated.standard.evidence,'COUNTERFACTUAL_STANDARD_PQ')
            self.assertEqual(estimated.saved_fee_units,estimated.saved_bytes)
            self.assertIsInstance(estimated.byte_savings_percent,Fraction)
            self.assertEqual(estimated.grouped.signature_count,len(layout)-sum(len(group.members) for group in prepared.groups)+len(prepared.groups))
            if len(layout)==1:self.assertEqual(estimated.saved_bytes,-33)
            else:self.assertGreater(estimated.saved_bytes,0)
        zero=compare_group_costs(prepared,FeeRate(0,1));self.assertIsNone(zero.fee_savings_percent)

    def test_tampered_amounts_group_refs_or_encoded_fees_are_rejected(self):
        preview=self.preview();raw=self.fixture.dummy_wire(preview.prepared)
        with self.assertRaises(MercaturaError):verify_grouped_fees(replace(preview,encoded_fee=Amount(1)),raw)
        tx=decode_transaction(raw);witnesses=tuple(item.witness for item in tx.inputs)
        changed=replace(tx,outputs=(replace(tx.outputs[0],amount=Amount(tx.outputs[0].amount.units+1)),)+tx.outputs[1:])
        with self.assertRaises(MercaturaError):verify_grouped_fees(preview,serialize_transaction(changed,witnesses=witnesses))
        wrong=(witnesses[0],(witnesses[1][0],(1).to_bytes(4,'little')))
        with self.assertRaises(MercaturaError):verify_grouped_fees(preview,serialize_transaction(tx,witnesses=wrong))

    def test_previous_amounts_and_approved_resources_cannot_be_substituted(self):
        plan,spent=self.selection(2000)
        with self.assertRaises(MercaturaError):fund_grouped(self.native,self.network,plan,(self.recipient,),spent_outputs=(replace(spent[0],amount=Amount(1001)),spent[1]),change_address=self.fixture.destination,limits=self.limits)
        with self.assertRaises(MercaturaError):self.preview(resources=TransactionResources(maximum_bytes=399999))


class GroupChangeOwnershipTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.network=replace(network_parameters('regtest'),mercaweave_height=0)
        self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);self.wallet=EncryptedWallet.create(Path(self.temp.name)/'wallet.sqlite',self.network,b'fixture-password',native=self.native)
        self.wallet.unlock(b'fixture-password');self.groups=GroupManager(self.wallet.database,wallet=self.wallet)
        self.receiving=self.groups.create('receiving',authorize=True);self.change_group=self.groups.create('change',purpose=1,authorize=True)
        self.planner=GroupFeePlanner(self.groups);self.change=self.planner.issue_change('change-0',self.change_group,authorize=True)
        self.addresses=GroupAddressManager(self.groups).page(self.receiving,limit=2);self.store=WalletStateStore(self.wallet.database);self.provider=SelectionProvider(self.wallet)
        from mercatura.blockchain.utxo import OutPoint
        self.spent=[]
        for index,address in enumerate(self.addresses):
            point=OutPoint(f'{index+1:064x}',0);self.store.observe_output(OutputObservation(point,Amount(10000),address.record.sequence,'CONFIRMED',150,self.provider.hash));self.spent.append(SpentOutput(point,Amount(10000),address.script))
        with self.wallet.database._atomic() as db:
            db.execute("UPDATE wallet_sync SET state='READY',height=200,block_hash=?,revision=revision+1 WHERE singleton=1",(self.provider.hash,))
            maximum=db.execute('SELECT MAX(sequence) FROM wallet_addresses').fetchone()[0]
            _save(db,CURSOR,dict(height=201,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=maximum),True)
        self.plan=GroupCoinSelector(self.groups,self.provider).plan(Amount(15000),fee_rate=FeeRate(1,1000),base_size=100,maximum_fee=Amount(1000))
        self.recipients=(TransactionOutput(Address(self.network,2,bytes(32)),Amount(15000)),);self.limits=FeeLimits(Amount(1000),FeeRate(1,100))

    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def test_only_persisted_owned_change_from_change_group_is_accepted(self):
        preview=self.planner.preview(self.plan,self.recipients,spent_outputs=tuple(self.spent),change=self.change,limits=self.limits)
        self.assertEqual(preview.change.address.text,self.change.address)
        self.assertEqual(self.planner.issue_change('change-0',self.change_group,authorize=True),self.change)
        foreign=Address(self.network,3,bytes([9])*32)
        forged=replace(self.change,record=replace(self.change.record,address=foreign.text,script=foreign.script_pub_key))
        for change in (forged,replace(self.change,distribution_operation=None),replace(self.change,nonce=bytes(32))):
            with self.assertRaises(MercaturaError):self.planner.preview(self.plan,self.recipients,spent_outputs=tuple(self.spent),change=change,limits=self.limits)
        with self.assertRaises(MercaturaError):self.planner.issue_change('wrong-purpose',self.receiving,authorize=True)


if __name__=='__main__':unittest.main()
