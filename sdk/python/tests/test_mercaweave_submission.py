# SPDX-License-Identifier: MIT
"""Shared submission invariants with real native group signatures, simulated RPC.

Live Core evidence is recorded separately. No external exactly-once claim.
"""
from pathlib import Path
from unittest.mock import patch
from dataclasses import replace
import os,subprocess,sys,unittest
from mercatura.rpc import RPCClient,Endpoint,Credentials,StaticCredentials
from mercatura.transactions.journal import SubmissionJournal
from mercatura.transactions.wire import decode_transaction
from mercatura.wallet.submission import WalletSubmitter,_retained_witness_layout
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.errors import MercaturaError
from test_wallet_provider import DataTransport
from test_wallet_submission import WalletSubmissionTests as _StandardSubmissionTests
import test_mercaweave_signing as signing_fixture


class GroupSubmissionTests(_StandardSubmissionTests):
    def setUp(self):
        self.fixture=signing_fixture.GroupSigningTests();self.fixture.setUp();f=self.fixture;f.db=f.wallet.database
        self.ticket=f.signer.approve('pay',f.preview,authorize=True);self.signed=f.signer.sign('pay',claim=self.ticket.claim,authorize=True)
        self.rpc=RPCClient(Endpoint(f.network),StaticCredentials(Credentials('synthetic','synthetic')),transport=DataTransport(),maximum_retries=0)
        self.provider=CoreBlockchainProvider(self.rpc,f.network);self.journal=SubmissionJournal(Path(f.temp.name)/'submit.sqlite');self.engine=WalletSubmitter(f.db,self.provider,self.journal)
        self.patches=[patch.object(self.provider,'status',side_effect=f.provider.status),patch.object(self.provider,'unspent',side_effect=f.provider.unspent),patch.object(self.engine.client,'test_acceptance',return_value={'allowed':True}),patch.object(self.provider,'mempool_snapshot',return_value=type('Pool',(),dict(tip_hash=f.provider.tip,transaction_ids=(self.signed.txid,)))()),patch.object(WalletSynchronizer,'balances',return_value=type('Ready',(),dict(complete_at_anchor=True,block_hash=f.provider.tip))())]
        for item in self.patches:item.start()
        self.calls=0

    def test_public_submission_does_not_load_native_library(self):
        from mercatura.crypto import NativeLibrary
        self.fixture.wallet.lock()
        with patch.object(NativeLibrary,'__init__',side_effect=AssertionError('native must not load')),patch.object(self.rpc,'_controlled_call',side_effect=self.send):
            self.assertEqual(self.broadcast().state,'SUBMITTED')

    def test_public_layout_rejects_forward_references_and_wrong_input_scheme(self):
        tx=decode_transaction(self.signed.raw);scripts=tuple(output.script for output in self.fixture.spent)
        _retained_witness_layout(tx,scripts)
        inputs=list(tx.inputs);inputs[1]=replace(inputs[1],witness=(inputs[1].witness[0],(1).to_bytes(4,'little')))
        with self.assertRaises(MercaturaError):_retained_witness_layout(replace(tx,inputs=tuple(inputs)),scripts)
        with self.assertRaises(MercaturaError):_retained_witness_layout(tx,(b'\x52\x20'+bytes(32),scripts[1]))

    def test_process_termination_at_send_retains_prepared_original(self):
        program='''import os,sys
sys.path.insert(0,sys.argv[3])
from pathlib import Path
from unittest.mock import patch
from mercatura.rpc import RPCClient,Endpoint,Credentials,StaticCredentials
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider,ProviderStatus
from mercatura.wallet.submission import WalletSubmitter
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.transactions.journal import SubmissionJournal
from mercatura.blockchain.utxo import UTXOState
from test_wallet_provider import DataTransport
with WalletDatabase(Path(sys.argv[1])/'wallet.sqlite') as db,SubmissionJournal(Path(sys.argv[1])/'submit.sqlite') as journal:
 net=db.identity.network
 with RPCClient(Endpoint(net),StaticCredentials(Credentials('synthetic','synthetic')),transport=DataTransport(),maximum_retries=0) as rpc:
  provider=CoreBlockchainProvider(rpc,net);engine=WalletSubmitter(db,provider,journal)
  with patch.object(provider,'status',return_value=ProviderStatus(net,200,'a'*64,True,False,0,10004)),patch.object(provider,'unspent',return_value=type('Unspent',(),dict(state=UTXOState.UNSPENT,coinbase=False))()),patch.object(WalletSynchronizer,'balances',return_value=type('Ready',(),dict(complete_at_anchor=True,block_hash='a'*64))()),patch.object(engine.client,'test_acceptance',return_value={'allowed':True}),patch.object(rpc,'_controlled_call',side_effect=lambda *args:os._exit(75)):
   engine.broadcast('pay',claim=sys.argv[2],authorize=True)
'''
        result=subprocess.run([sys.executable,'-c',program,self.fixture.temp.name,self.ticket.claim,str(Path(__file__).resolve().parent)],capture_output=True,timeout=60)
        self.assertEqual(result.returncode,75,result.stderr.decode()[-300:])
        self.assertEqual(self.engine.store.operation('pay').state,'SUBMITTING');self.assertEqual(self.journal.evidence(self.engine._journal_id('pay'))['state'],'PREPARED')
        with self.assertRaises(MercaturaError):self.broadcast()
        with patch.object(self.provider,'transaction',return_value=self.present()):self.assertEqual(self.engine.reconcile('pay',claim=self.ticket.claim).state,'SUBMITTED')


# Keep unittest discovery from executing the imported Standard class a second time.
del _StandardSubmissionTests


class GroupPSBTRetainedSubmissionTests(unittest.TestCase):
    def test_offline_signed_psbt_original_is_usable_by_public_only_submitter(self):
        from mercatura.wallet.group_psbt import GroupWalletPSBT
        from mercatura.transactions.group_psbt import prepare_group_psbt
        fixture=signing_fixture.GroupSigningTests();fixture.setUp();f=fixture
        try:
            prepared=f.preview.prepared;parents=tuple(bytes.fromhex(f.provider.transactions[item.outpoint.txid].raw) for item in prepared.transaction.inputs)
            psbt=prepare_group_psbt(bytes.fromhex(prepared.transaction.raw),parents,members=tuple(member for group in prepared.groups for member in group.members))
            controller=GroupWalletPSBT(f.groups,candidate_height=201);ticket=controller.approve('offline',psbt,f.preview.recipients,change_indexes=(prepared.change_index,),limits=f.preview.limits,authorize=True)
            controller.sign(ticket,authorize=True)
            with RPCClient(Endpoint(f.network),StaticCredentials(Credentials('synthetic','synthetic')),transport=DataTransport(),maximum_retries=0) as rpc,SubmissionJournal(Path(f.temp.name)/'submit.sqlite') as journal:
                engine=WalletSubmitter(f.wallet.database,CoreBlockchainProvider(rpc,f.network),journal)
                op,transaction,raw,_,_=engine._original('offline',ticket.claim)
                self.assertEqual(op.state,'SIGNED');self.assertEqual(transaction.txid.value,ticket.unsigned_txid);self.assertTrue(raw)
        finally:fixture.tearDown()


if __name__=='__main__':unittest.main()
