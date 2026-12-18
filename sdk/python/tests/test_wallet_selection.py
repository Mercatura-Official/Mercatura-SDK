# SPDX-License-Identifier: MIT
"""Synthetic financial planning/reservation tests, not live spending evidence."""
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
from dataclasses import replace
import os
import subprocess
import sys
import tempfile
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.amounts import Amount,FeeRate
from mercatura.addresses import ScriptPubKey
from mercatura.blockchain.utxo import OutPoint,UTXOObservation,UTXOState
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.wallet.selection import WalletCoinSelector,SelectionPolicy
from mercatura.wallet.provider import ProviderStatus
from mercatura.wallet.sync import _save,CURSOR
from mercatura.errors import MercaturaError,WalletError,FinancialSafetyError,ResourceError


class SelectionProvider:
    def __init__(self,wallet):self.network=wallet.identity.network;self.wallet=wallet;self.height=200;self.hash='a'*64;self.unknown=False;self.hook=None
    def status(self):return ProviderStatus(self.network,self.height,self.hash,True,False,0,10004)
    def unspent(self,point):
        if self.hook is not None:hook=self.hook;self.hook=None;hook()
        if self.unknown:return UTXOObservation(point,UTXOState.UNKNOWN,self.hash,None,None,None,None)
        row=WalletStateStore(self.wallet.database).output(point);old=row.observation
        with self.wallet.database._atomic(write=False) as db:script=db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(old.address_sequence,)).fetchone()[0]
        return UTXOObservation(point,UTXOState.UNSPENT,self.hash,old.amount,self.height-old.height+1,old.coinbase,ScriptPubKey(script))


class SelectionTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.wallet=EncryptedWallet.create(Path(self.temp.name)/'wallet.sqlite',network_parameters('regtest'),b'fixture-password',native=self.native);self.wallet.unlock(b'fixture-password')
        self.db=self.wallet.database;self.address=AddressManager(self.db,wallet=self.wallet).allocate('receive');self.store=WalletStateStore(self.db);self.provider=SelectionProvider(self.wallet)
        with self.db._atomic() as db:
            db.execute("UPDATE wallet_sync SET state='READY',height=200,block_hash=?,revision=revision+1 WHERE singleton=1",(self.provider.hash,))
            _save(db,CURSOR,dict(height=201,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=1),True)
        self.outputs=[]
        for i,(units,height,coinbase) in enumerate(((50000,100,False),(30000,90,False),(50000,110,False),(90000,101,True))):
            self.outputs.append(self.store.observe_output(OutputObservation(OutPoint(f'{i+1:064x}',0),Amount(units),self.address.sequence,'CONFIRMED',height,self.provider.hash,coinbase)))
        with self.db._atomic() as db:db.execute("UPDATE wallet_sync SET state='READY',revision=revision+1 WHERE singleton=1")
        self.selector=WalletCoinSelector(self.db,self.provider)
    def tearDown(self):self.wallet.close();self.temp.cleanup()
    def plan(self,**kwargs):return self.selector.plan(Amount(60000),fee_rate=FeeRate(1,1000),base_size=96,maximum_fee=Amount(1000),**kwargs)
    def test_largest_oldest_ties_exact_fee_and_maturity_exclusion(self):
        plan=self.plan();self.assertEqual([x.sequence for x in plan.outputs],[1,3]);self.assertEqual(plan.estimated_fee,plan.rate.fee(plan.estimated_signed_size));self.assertEqual(plan.total.units,100000)
        self.selector=WalletCoinSelector(self.db,self.provider,policy=SelectionPolicy(page_size=1));self.assertEqual(self.plan().outputs,plan.outputs)
        self.selector=WalletCoinSelector(self.db,self.provider,policy=SelectionPolicy(strategy='oldest_first',page_size=1));plan=self.plan();self.assertEqual([x.sequence for x in plan.outputs],[2,1])
    def test_explicit_input_order_duplicates_and_unavailable_rejected(self):
        explicit=(self.outputs[2].observation.outpoint,self.outputs[0].observation.outpoint)
        self.assertEqual(tuple(x.observation.outpoint for x in self.plan(explicit_inputs=explicit).outputs),explicit)
        with self.assertRaises(FinancialSafetyError):self.plan(explicit_inputs=(explicit[0],explicit[0]))
        with self.assertRaises(WalletError):self.plan(explicit_inputs=(self.outputs[3].observation.outpoint,))
    def test_candidate_input_and_fee_budgets_are_per_operation(self):
        self.selector=WalletCoinSelector(self.db,self.provider,policy=SelectionPolicy(maximum_candidates=1))
        with self.assertRaises(ResourceError):self.plan()
        self.selector=WalletCoinSelector(self.db,self.provider,policy=SelectionPolicy(maximum_inputs=1))
        with self.assertRaises(ResourceError):self.plan()
        with self.assertRaises(FinancialSafetyError):self.selector.plan(Amount(1),fee_rate=FeeRate(1,1),base_size=96,maximum_fee=Amount(1))
    def test_explicit_authorization_immutable_intent_and_claim_recovery(self):
        plan=self.plan()
        with self.assertRaises(FinancialSafetyError):self.selector.reserve('pay',plan,wallet=self.wallet,intent=dict(customer='synthetic'))
        ticket=self.selector.reserve('pay',plan,wallet=self.wallet,intent=dict(customer='synthetic'),authorize=True)
        self.assertEqual(ticket.state,'RESERVED');self.assertEqual(self.selector.reservation('pay',claim=ticket.claim),ticket)
        with self.assertRaises(WalletError):self.selector.reservation('pay',claim='unrelated')
        with self.assertRaises(WalletError):self.selector.reserve('pay',plan,wallet=self.wallet,intent=dict(customer='changed'),authorize=True)
        self.selector.cancel_unsigned(ticket,authorize=True);self.assertEqual(self.store.operation('pay').state,'CANCELLED')
        self.assertEqual(self.plan().total,plan.total)
    def test_concurrent_claim_exclusion_and_stale_plan_hold(self):
        plan=self.plan()
        other=EncryptedWallet(WalletDatabase(Path(self.temp.name)/'wallet.sqlite'),self.native);other.unlock(b'fixture-password')
        selectors=[self.selector,WalletCoinSelector(other.database,SelectionProvider(other))];wallets=[self.wallet,other]
        def reserve(index):
            try:return selectors[index].reserve('parallel'+str(index),plan,wallet=wallets[index],intent={},authorize=True)
            except MercaturaError:return None
        try:
            with ThreadPoolExecutor(max_workers=2) as pool:results=list(pool.map(reserve,range(2)))
        finally:other.close()
        self.assertEqual(sum(x is not None for x in results),1)
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_reservations WHERE active=1').fetchone()[0],2)
    def test_unknown_remote_evidence_and_revision_change_never_reserve(self):
        plan=self.plan();self.provider.unknown=True
        with self.assertRaises(WalletError):self.selector.reserve('unknown',plan,wallet=self.wallet,intent={},authorize=True)
        self.assertIsNone(self.store.operation('unknown'));self.provider.unknown=False
        def race():
            with self.db._atomic() as db:db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
        self.provider.hook=race
        with self.assertRaises(WalletError):self.selector.reserve('race',plan,wallet=self.wallet,intent={},authorize=True)
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_reservations').fetchone()[0],0)
    def test_signed_evidence_and_global_ambiguity_prevent_cancellation_or_reuse(self):
        ticket=self.selector.reserve('signed',self.plan(),wallet=self.wallet,intent={},authorize=True)
        self.store._persist_signed('signed','e'*64,b'synthetic-durable-evidence',claim=ticket.claim)
        with self.assertRaises(WalletError):self.selector.cancel_unsigned(ticket,authorize=True)
        with self.db._atomic() as db:db.execute("UPDATE wallet_operations SET state='AMBIGUOUS',version=version+1 WHERE operation='signed'")
        with self.assertRaises(WalletError):self.plan()
        self.assertEqual(self.store.signed_evidence('signed')[1],b'synthetic-durable-evidence')

    def test_process_exit_after_reservation_retains_claim_until_explicit_cancellation(self):
        code='''
import os,sys
sys.path.insert(0,sys.argv[2])
from test_wallet_selection import *
wallet=EncryptedWallet(WalletDatabase(Path(sys.argv[1])),NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']))
wallet.unlock(b'fixture-password')
selector=WalletCoinSelector(wallet.database,SelectionProvider(wallet))
plan=selector.plan(Amount(60000),fee_rate=FeeRate(1,1000),base_size=96,maximum_fee=Amount(1000))
selector.reserve('process',plan,wallet=wallet,intent={},authorize=True)
os._exit(31)
'''
        result=subprocess.run([sys.executable,'-c',code,str(Path(self.temp.name)/'wallet.sqlite'),str(Path(__file__).parent)],capture_output=True,timeout=20)
        self.assertEqual(result.returncode,31)
        op=self.store.operation('process');ticket=self.selector.reservation('process',claim=op.claim)
        self.assertEqual(ticket.state,'RESERVED');self.assertEqual(len(ticket.input_sequences),2)
        self.selector.cancel_unsigned(ticket,authorize=True);self.assertEqual(self.store.operation('process').state,'CANCELLED')

    def test_sqlite_plans_use_bounded_selection_indexes(self):
        with self.db._atomic(write=False) as db:
            for order,index in [('amount DESC,sequence','selection_largest'),('height,sequence','selection_oldest')]:
                plan=[row[3] for row in db.execute("EXPLAIN QUERY PLAN SELECT sequence FROM wallet_outputs INDEXED BY "+index+" WHERE state='CONFIRMED' ORDER BY "+order+' LIMIT 128')]
                self.assertTrue(any(index in line for line in plan));self.assertFalse(any('TEMP B-TREE' in line for line in plan))

    def test_fractional_marginal_fee_does_not_discard_useful_small_inputs(self):
        points=[]
        for i in range(3):
            point=OutPoint(f'{20+i:064x}',0);points.append(point)
            self.store.observe_output(OutputObservation(point,Amount(1),self.address.sequence,'CONFIRMED',100,self.provider.hash))
        with self.db._atomic() as db:db.execute("UPDATE wallet_sync SET state='READY',revision=revision+1 WHERE singleton=1")
        plan=self.selector.plan(Amount(2),fee_rate=FeeRate(1,100000),base_size=96,maximum_fee=Amount(1),explicit_inputs=tuple(points))
        self.assertEqual(plan.total.units,3);self.assertEqual(plan.estimated_fee.units,1)
