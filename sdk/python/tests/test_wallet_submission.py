# SPDX-License-Identifier: MIT
"""Real native signed originals, simulated Core submission/failure evidence."""
from pathlib import Path
from unittest.mock import patch
from dataclasses import replace
import unittest
from mercatura.rpc import RPCClient,Endpoint,Credentials,StaticCredentials
from mercatura.transactions.journal import SubmissionJournal
from mercatura.transactions.wire import decode_transaction
from mercatura.wallet.submission import WalletSubmitter
from mercatura.wallet.provider import CoreBlockchainProvider,TransactionEvidence,Availability
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.errors import MercaturaError,FinancialSafetyError,ResourceError,WalletError
import test_wallet_signing
from test_wallet_provider import DataTransport


class WalletSubmissionTests(unittest.TestCase):
    def setUp(self):
        self.fixture=test_wallet_signing.WalletSigningTests();self.fixture.setUp();f=self.fixture
        self.ticket=f.signer.approve('pay',f.preview(),authorize=True);self.signed=f.signer.sign('pay',claim=self.ticket.claim,authorize=True)
        self.rpc=RPCClient(Endpoint(f.network),StaticCredentials(Credentials('synthetic','synthetic')),transport=DataTransport(),maximum_retries=0)
        self.provider=CoreBlockchainProvider(self.rpc,f.network);self.journal=SubmissionJournal(Path(f.temp.name)/'submit.sqlite');self.engine=WalletSubmitter(f.db,self.provider,self.journal)
        self.patches=[patch.object(self.provider,'status',side_effect=f.provider.status),patch.object(self.provider,'unspent',side_effect=f.provider.unspent),patch.object(self.engine.client,'test_acceptance',return_value={'allowed':True}),patch.object(self.provider,'mempool_snapshot',return_value=type('Pool',(),dict(tip_hash=f.provider.tip,transaction_ids=(self.signed.txid,)))()),patch.object(WalletSynchronizer,'balances',return_value=type('Ready',(),dict(complete_at_anchor=True,block_hash=f.provider.tip))())]
        for p in self.patches:p.start()
        self.calls=0
    def tearDown(self):
        for p in reversed(self.patches):p.stop()
        self.journal.close();self.rpc.close();self.fixture.tearDown()
    def send(self,*args):self.calls+=1;return self.signed.txid
    def broadcast(self):return self.engine.broadcast('pay',claim=self.ticket.claim,authorize=True)
    def present(self):
        tx=decode_transaction(self.signed.raw);return TransactionEvidence(Availability.PRESENT,tx,'SYNTHETIC')
    def test_explicit_separate_broadcast_one_time_durable_claim(self):
        with self.assertRaises(FinancialSafetyError):self.engine.broadcast('pay',claim=self.ticket.claim)
        with patch.object(self.rpc,'_controlled_call',side_effect=self.send):self.assertEqual(self.broadcast().state,'SUBMITTED')
        self.assertEqual(self.calls,1)
        with patch.object(self.rpc,'_controlled_call',side_effect=self.send),self.assertRaises(WalletError):self.broadcast()
        self.assertEqual(self.calls,1)
        record=self.journal.evidence(self.engine._journal_id('pay'));self.assertEqual(record['state'],'COMPLETED');self.assertEqual(bytes.fromhex(record['evidence']['raw']),self.signed.raw)
    def test_disconnect_after_remote_execution_never_retries(self):
        def disconnected(*args):self.calls+=1;raise ConnectionError('synthetic')
        with patch.object(self.rpc,'_controlled_call',side_effect=disconnected),self.assertRaises(FinancialSafetyError):self.broadcast()
        self.assertEqual(self.engine.store.operation('pay').state,'AMBIGUOUS')
        with self.assertRaises(MercaturaError):self.broadcast()
        self.assertEqual(self.calls,1)
        with patch.object(self.provider,'transaction',return_value=self.present()),patch.object(self.rpc,'call',return_value={}):self.assertEqual(self.engine.reconcile('pay',claim=self.ticket.claim).state,'SUBMITTED')
        self.assertFalse(self.journal.has_unresolved())
    def test_unknown_is_not_absence_and_retains_reservations(self):
        with patch.object(self.rpc,'_controlled_call',side_effect=ConnectionError),self.assertRaises(FinancialSafetyError):self.broadcast()
        unknown=TransactionEvidence(Availability.UNKNOWN,None,'SYNTHETIC')
        with patch.object(self.provider,'transaction',return_value=unknown),patch.object(self.rpc,'call',return_value=[]):self.assertEqual(self.engine.reconcile('pay',claim=self.ticket.claim).state,'UNKNOWN')
        self.assertEqual(self.engine.store.operation('pay').state,'RECONCILIATION');self.assertTrue(self.journal.has_unresolved())
        with self.fixture.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT COUNT(*) FROM wallet_reservations WHERE active=1').fetchone()[0],2)
    def test_journal_failure_before_send_holds_without_rpc(self):
        with patch.object(self.journal,'prepare',side_effect=ResourceError(9011)),patch.object(self.rpc,'_controlled_call',side_effect=self.send),self.assertRaises(FinancialSafetyError):self.broadcast()
        self.assertEqual(self.calls,0);self.assertEqual(self.engine.store.operation('pay').state,'AMBIGUOUS')
    def test_post_send_database_failure_retains_exact_original(self):
        with patch.object(self.rpc,'_controlled_call',side_effect=self.send),patch.object(self.engine,'_transition',side_effect=ResourceError(9008)),self.assertRaises(FinancialSafetyError):self.broadcast()
        self.assertEqual(self.calls,1);self.assertEqual(self.engine.store.operation('pay').state,'SUBMITTING');self.assertEqual(self.engine.store.signed_evidence('pay')[1],self.signed.raw)
        with self.assertRaises(MercaturaError):self.broadcast()
    def test_concurrent_workers_excluded_by_sql_claim(self):
        from concurrent.futures import ThreadPoolExecutor
        def run(_):
            try:return self.broadcast()
            except MercaturaError:return None
        with patch.object(self.rpc,'_controlled_call',side_effect=self.send),ThreadPoolExecutor(max_workers=2) as pool:results=list(pool.map(run,range(2)))
        self.assertEqual(sum(i is not None for i in results),1);self.assertEqual(self.calls,1)
    def test_confirmation_then_loss_is_held_without_recreation(self):
        with patch.object(self.rpc,'_controlled_call',side_effect=self.send):self.broadcast()
        present=self.present();confirmed=replace(present,transaction=replace(present.transaction,additional_fields={'blockhash':'b'*64}))
        header=type('Header',(),dict(height=199,confirmations=2))()
        with patch.object(self.provider,'transaction',return_value=confirmed),patch.object(self.provider,'header',return_value=header),patch.object(self.provider,'block_hash',return_value='b'*64):self.assertEqual(self.engine.reconcile('pay',claim=self.ticket.claim).confirmations,2)
        with patch.object(self.provider,'transaction',return_value=TransactionEvidence(Availability.UNKNOWN,None,'SYNTHETIC')),patch.object(self.rpc,'call',return_value=[]):self.assertEqual(self.engine.reconcile('pay',claim=self.ticket.claim).state,'UNKNOWN')
        self.assertEqual(self.engine.store.operation('pay').state,'RECONCILIATION')
    def test_reconciliation_provider_failure_leaves_durable_hold(self):
        with patch.object(self.rpc,'_controlled_call',side_effect=self.send):self.broadcast()
        with patch.object(self.provider,'transaction',side_effect=ConnectionError),self.assertRaises(ConnectionError):self.engine.reconcile('pay',claim=self.ticket.claim)
        self.assertEqual(self.engine.store.operation('pay').state,'RECONCILIATION')
    def test_conflicting_spender_requires_current_public_presence(self):
        from test_wallet_sync import raw_transaction
        with patch.object(self.rpc,'_controlled_call',side_effect=ConnectionError),self.assertRaises(FinancialSafetyError):self.broadcast()
        original=decode_transaction(self.signed.raw);other=raw_transaction(original.inputs[0].outpoint,[(10,original.outputs[0].script)],88)
        with self.fixture.db._atomic() as db:db.execute("UPDATE wallet_outputs SET state='SPENT',spending_txid=?,version=version+1 WHERE txid=? AND vout=?",(other.txid.value,original.inputs[0].outpoint.txid,original.inputs[0].outpoint.index))
        def lookup(txid):return TransactionEvidence(Availability.PRESENT,other,'SYNTHETIC') if txid==other.txid.value else TransactionEvidence(Availability.UNKNOWN,None,'SYNTHETIC')
        pool=type('Pool',(),dict(tip_hash=self.fixture.provider.tip,transaction_ids=(other.txid.value,)))()
        with patch.object(self.provider,'transaction',side_effect=lookup),patch.object(self.provider,'mempool_snapshot',return_value=pool):self.assertEqual(self.engine.reconcile('pay',claim=self.ticket.claim).state,'CONFLICTED')
        self.assertEqual(self.engine.store.operation('pay').state,'CONFLICTED');self.assertTrue(self.journal.has_unresolved())
    def test_process_termination_at_send_retains_prepared_original(self):
        import subprocess,sys
        code='''
import os,sys
from pathlib import Path
sys.path.insert(0,sys.argv[3])
from unittest.mock import patch
from mercatura.rpc import RPCClient,Endpoint,Credentials,StaticCredentials
from mercatura.network import network_parameters
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider,ProviderStatus
from mercatura.wallet.submission import WalletSubmitter
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.transactions.journal import SubmissionJournal
from mercatura.blockchain.utxo import UTXOState
from test_wallet_provider import DataTransport
net=network_parameters('regtest')
with WalletDatabase(Path(sys.argv[1])/'wallet.sqlite') as db, SubmissionJournal(Path(sys.argv[1])/'submit.sqlite') as journal:
 rpc=RPCClient(Endpoint(net),StaticCredentials(Credentials('synthetic','synthetic')),transport=DataTransport(),maximum_retries=0);provider=CoreBlockchainProvider(rpc,net);engine=WalletSubmitter(db,provider,journal)
 with patch.object(provider,'status',return_value=ProviderStatus(net,200,'a'*64,True,False,0,10004)),patch.object(provider,'unspent',return_value=type('Unspent',(),dict(state=UTXOState.UNSPENT,coinbase=False))()),patch.object(WalletSynchronizer,'balances',return_value=type('Ready',(),dict(complete_at_anchor=True,block_hash='a'*64))()),patch.object(engine.client,'test_acceptance',return_value={'allowed':True}),patch.object(rpc,'_controlled_call',side_effect=lambda *args:os._exit(44)):
  engine.broadcast('pay',claim=sys.argv[2],authorize=True)
'''
        result=subprocess.run([sys.executable,'-c',code,self.fixture.temp.name,self.ticket.claim,str(Path(__file__).resolve().parent)],capture_output=True,timeout=30)
        self.assertEqual(result.returncode,44)
        self.assertEqual(self.engine.store.operation('pay').state,'SUBMITTING');self.assertEqual(self.journal.evidence(self.engine._journal_id('pay'))['state'],'PREPARED')
        with self.assertRaises(MercaturaError):self.broadcast()
        with patch.object(self.provider,'transaction',return_value=self.present()):self.assertEqual(self.engine.reconcile('pay',claim=self.ticket.claim).state,'SUBMITTED')
