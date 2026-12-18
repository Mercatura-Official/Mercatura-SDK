# SPDX-License-Identifier: MIT
"""Native offline signing without a node; public synthetic transactions only."""
from pathlib import Path
import os
import tempfile
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.network import network_parameters
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput
from mercatura.transactions.independent import construct_standard
from mercatura.transactions.psbt import StandardPSBT,PUBLIC_KEY,SIGNATURE
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.psbt import WalletPSBT,prepare_psbt
from mercatura.wallet.storage import WalletStateStore
from mercatura.errors import MercaturaError,WalletError,FinancialSafetyError
from test_wallet_sync import raw_transaction


class OfflinePSBTTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name);self.net=network_parameters('regtest');self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.wallet=EncryptedWallet.create(self.path/'offline.sqlite',self.net,b'fixture-password',native=self.native,kind=WalletKind.OFFLINE_SIGNER);self.wallet.unlock(b'fixture-password');self.address=AddressManager(self.wallet.database,wallet=self.wallet).allocate('receive');self.destination=Address.parse(self.address.address,self.net)
        self.previous=raw_transaction(OutPoint('e'*64,0),[(20000,self.address.script)],11);self.recipients=(TransactionOutput(self.destination,Amount(19900)),);self.unsigned=bytes.fromhex(construct_standard(self.net,(TransactionInput(OutPoint(self.previous.txid.value,0)),),self.recipients).transaction.raw);self.psbt=prepare_psbt(self.unsigned,(bytes.fromhex(self.previous.raw),));self.limits=FeeLimits(Amount(100),FeeRate(1,10));self.engine=WalletPSBT(self.wallet.database,wallet=self.wallet)
    def tearDown(self):self.wallet.close();self.temp.cleanup()
    def approve(self,operation='offline',psbt=None,recipients=None):return self.engine.approve(operation,self.psbt if psbt is None else psbt,self.recipients if recipients is None else recipients,limits=self.limits,authorize=True)
    def test_no_node_sign_finalize_durable_result_and_duplicate_prevention(self):
        ticket=self.approve();signed=self.engine.sign(ticket,authorize=True);raw=signed.finalize(self.native,self.net,limits=self.limits)
        self.assertEqual(WalletStateStore(self.wallet.database).signed_evidence('offline')[1],raw);self.assertEqual(self.engine.result(ticket),signed)
        with self.assertRaises(WalletError):self.engine.sign(ticket,authorize=True)
        with self.assertRaises(MercaturaError):self.approve('different')
    def test_explicit_auth_original_recipients_and_lock_guards(self):
        with self.assertRaises(FinancialSafetyError):self.engine.approve('none',self.psbt,self.recipients,limits=self.limits)
        with self.assertRaises(FinancialSafetyError):self.approve(recipients=(TransactionOutput(self.destination,Amount(19800)),))
        ticket=self.approve();self.wallet.lock()
        with self.assertRaises(WalletError):self.engine.sign(ticket,authorize=True)
    def test_watch_only_export_and_import_keeps_ownership_no_private_authority(self):
        with WalletSession.create(WalletKind.WATCH_ONLY,self.net) as session,WalletDatabase(self.path/'watch.sqlite',identity=session.identity) as db:
            AddressManager(db).watch('owned-public',self.destination,authorize=True);watch=WalletPSBT(db);ticket=watch.approve('watch',self.psbt,self.recipients,limits=self.limits,authorize=True);exported=watch.export(ticket,authorize=True)
            with self.assertRaises(WalletError):watch.sign(ticket,authorize=True)
            signed=self.engine.sign(self.approve(),authorize=True);raw=watch.accept(ticket,signed,native=self.native,authorize=True)
            self.assertEqual(StandardPSBT.parse(watch.result(ticket).encode()).finalize(self.native,self.net,limits=self.limits),raw)
            self.assertEqual(WalletStateStore(db).operation('watch').state,'SIGNED')
            self.assertEqual(exported.unsigned.txid,signed.unsigned.txid)
    def test_partial_sign_merge_and_finalize_without_claiming_complete(self):
        external=self.native.master_seed(bytes(range(32)));secret,public=external.keypair()
        try:
            other=Address(self.net,2,public.standard_commitment());previous2=raw_transaction(OutPoint('d'*64,0),[(1000,other.script_pub_key)],13)
            inputs=(TransactionInput(OutPoint(self.previous.txid.value,0)),TransactionInput(OutPoint(previous2.txid.value,0)))
            recipients=(TransactionOutput(self.destination,Amount(20900)),);unsigned=bytes.fromhex(construct_standard(self.net,inputs,recipients).transaction.raw);psbt=prepare_psbt(unsigned,(bytes.fromhex(self.previous.raw),bytes.fromhex(previous2.raw)))
            ticket=self.approve(psbt=psbt,recipients=recipients);partial=self.engine.sign(ticket,authorize=True,allow_partial=True)
            self.assertIn(SIGNATURE,dict(partial.input_maps[0]));self.assertNotIn(SIGNATURE,dict(partial.input_maps[1]));self.assertEqual(WalletStateStore(self.wallet.database).operation('offline').state,'EXTERNAL_SIGNING')
            with self.assertRaises(MercaturaError):partial.finalize(self.native,self.net,limits=self.limits)
            from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
            signature=secret.sign(standard_auth_digest(self.native,self.net,partial.unsigned,partial.previous_outputs(),1),context=STANDARD_CONTEXT);entries=dict(partial.input_maps[1]);entries[PUBLIC_KEY]=public.export();entries[SIGNATURE]=signature
            complete=StandardPSBT(partial.global_map,(partial.input_maps[0],tuple(sorted(entries.items()))),partial.output_maps)
            self.engine.accept(ticket,complete,native=self.native,authorize=True);self.assertEqual(WalletStateStore(self.wallet.database).operation('offline').state,'SIGNED')
        finally:secret.close();public.close();external.close()
    def test_conflicting_public_key_rejected_before_private_signing(self):
        psbt=StandardPSBT(self.psbt.global_map,(self.psbt.input_maps[0]+((PUBLIC_KEY,bytes(1952)),),),self.psbt.output_maps)
        with self.assertRaises(MercaturaError):self.approve(psbt=psbt)
        self.assertIsNone(WalletStateStore(self.wallet.database).operation('offline'))

    def test_unsigned_cancel_retains_identity_but_export_cannot_be_cancelled(self):
        ticket=self.approve();self.engine.cancel_unsigned(ticket,authorize=True)
        self.assertEqual(WalletStateStore(self.wallet.database).operation('offline').state,'CANCELLED')
        second=self.approve('exported');self.engine.export(second,authorize=True)
        with self.assertRaises(WalletError):self.engine.cancel_unsigned(second,authorize=True)

    def test_concurrent_sign_workers_get_one_signature_operation(self):
        from concurrent.futures import ThreadPoolExecutor
        ticket=self.approve()
        def sign(_):
            try:return self.engine.sign(ticket,authorize=True)
            except MercaturaError:return None
        with ThreadPoolExecutor(max_workers=2) as pool:results=list(pool.map(sign,range(2)))
        self.assertEqual(sum(result is not None for result in results),1)

    def test_process_exit_after_export_keeps_durable_hold_and_replay(self):
        import subprocess,sys
        ticket=self.approve();code='''
import sys,os
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.psbt import WalletPSBT,PSBTApproval
wallet=EncryptedWallet(WalletDatabase(Path(sys.argv[1])),NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']))
WalletPSBT(wallet.database,wallet=wallet).export(PSBTApproval(*sys.argv[2:5]),authorize=True)
os._exit(34)
'''
        result=subprocess.run([sys.executable,'-c',code,str(self.path/'offline.sqlite'),ticket.operation,ticket.claim,ticket.unsigned_txid],capture_output=True,timeout=10)
        self.assertEqual(result.returncode,34);self.assertEqual(self.engine.result(ticket),self.psbt)
        self.assertEqual(WalletStateStore(self.wallet.database).operation('offline').state,'EXTERNAL_SIGNING')
        with self.assertRaises(WalletError):self.engine.cancel_unsigned(ticket,authorize=True)
