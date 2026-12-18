# SPDX-License-Identifier: MIT
"""Native portable records with simulated public-only chain data; live evidence separate."""
from pathlib import Path
import os,tempfile,unittest
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.storage_policy import WalletStoragePolicy
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.recovery import export_seed_record,export_private_record,restore_portable,WalletRecovery
from mercatura.wallet.recovery_state import recovery_state
from mercatura.errors import MercaturaError
from test_wallet_sync import PoolProvider

class WalletRecoveryTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name);self.network=network_parameters('regtest');self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
        self.wallet=EncryptedWallet.create(self.path/'wallet.sqlite',self.network,b'original-password',native=self.native);self.wallet.unlock(b'original-password');self.addresses=AddressManager(self.wallet.database,wallet=self.wallet)
        self.receive=self.addresses.allocate('receiving');self.change=self.addresses.allocate('change',branch=1);self.provider=PoolProvider(self.network)
    def tearDown(self):self.wallet.close();self.temp.cleanup()
    def complete(self,engine,ranges):
        self.assertFalse(engine.step().complete)
        engine.attest_issuance(ranges,evidence_sha256='a'*64,authorize=True)
        engine.attest_financial_reconciliation(evidence_sha256='b'*64,no_missing_operation_evidence=True,authorize=True)
        for _ in range(100):
            progress=engine.step()
            if progress.complete:return
        self.fail('bounded recovery did not complete')
    def test_seed_restoration_preserves_addresses_ranges_and_fails_closed_until_complete(self):
        export_seed_record(self.wallet,self.path/'master.pqseed',authorize=True)
        destination=restore_portable(self.path/'master.pqseed',self.path/'restored',b'restored-password',self.network,native=self.native,format=1,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),self.native) as restored:
            restored.unlock(b'restored-password');addresses=AddressManager(restored.database,wallet=restored);engine=WalletRecovery(restored.database,self.provider,wallet=restored)
            with self.assertRaises(MercaturaError):addresses.allocate('too-early')
            self.complete(engine,((0,1,1),))
            self.assertIsNotNone(addresses.lookup(self.receive.script));self.assertIsNotNone(addresses.lookup(self.change.script))
            next_address=addresses.allocate('after-recovery')
            with restored.database._atomic(write=False) as db:self.assertEqual(db.execute('SELECT child_index FROM wallet_keys WHERE operation=?',('after-recovery',)).fetchone()[0],1)
            self.assertNotEqual(next_address.address,self.receive.address)
    def test_private_child_record_restores_only_explicit_imported_key(self):
        key=self.wallet.import_child_seed('import',bytes(range(32)),authorize=True);known=self.addresses.allocate_imported('imported',key)
        export_private_record(self.wallet,key,self.path/'private.pqkey',authorize=True)
        destination=restore_portable(self.path/'private.pqkey',self.path/'restored',b'restored-password',self.network,native=self.native,format=2,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),self.native) as restored:
            restored.unlock(b'restored-password');self.assertIsNotNone(AddressManager(restored.database,wallet=restored).lookup(known.script))
            engine=WalletRecovery(restored.database,self.provider,wallet=restored);self.complete(engine,())
            with restored.database._atomic(write=False) as db:self.assertEqual(recovery_state(db)['category'],'PRIVATE_CHILD_KEY')
            self.assertNotEqual(restored.identity.root_commitment,self.wallet.identity.root_commitment)
    def test_interrupted_key_replay_resumes_without_index_or_address_reuse(self):
        export_seed_record(self.wallet,self.path/'master.pqseed',authorize=True);destination=restore_portable(self.path/'master.pqseed',self.path/'restored',b'password',self.network,native=self.native,format=1,authorize=True)
        policy=WalletStoragePolicy(mutation_batch=1)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite',storage_policy=policy),self.native) as restored:
            restored.unlock(b'password');engine=WalletRecovery(restored.database,self.provider,wallet=restored);engine.attest_issuance(((0,1,1),),evidence_sha256='a'*64,authorize=True);engine.attest_financial_reconciliation(evidence_sha256='b'*64,no_missing_operation_evidence=True,authorize=True);self.assertFalse(engine.step().complete)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite',storage_policy=policy),self.native) as restored:
            restored.unlock(b'password');engine=WalletRecovery(restored.database,self.provider,wallet=restored)
            for _ in range(100):
                if engine.step().complete:break
            else:self.fail('restart recovery incomplete')
            with restored.database._atomic(write=False) as db:self.assertEqual(db.execute('SELECT COUNT(*) FROM wallet_addresses').fetchone()[0],2)
    def test_stale_highwater_rejected_and_later_trusted_range_recovered(self):
        export_seed_record(self.wallet,self.path/'master.pqseed',authorize=True);destination=restore_portable(self.path/'master.pqseed',self.path/'restored',b'password',self.network,native=self.native,format=1,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),self.native) as restored:
            restored.unlock(b'password');engine=WalletRecovery(restored.database,self.provider,wallet=restored)
            with self.assertRaises(MercaturaError):engine.attest_issuance(((0,0,1),),evidence_sha256='a'*64,authorize=True)
            self.complete(engine,((0,2,1),))
            address=AddressManager(restored.database,wallet=restored).allocate('new')
            with restored.database._atomic(write=False) as db:self.assertEqual(db.execute('SELECT child_index FROM wallet_keys WHERE operation=?',('new',)).fetchone()[0],2)
    def test_authentication_and_explicit_evidence_are_not_freshness(self):
        export_seed_record(self.wallet,self.path/'master.pqseed',authorize=True);destination=restore_portable(self.path/'master.pqseed',self.path/'restored',b'password',self.network,native=self.native,format=1,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),self.native) as restored:
            restored.unlock(b'password');engine=WalletRecovery(restored.database,self.provider,wallet=restored)
            with self.assertRaises(MercaturaError):engine.attest_financial_reconciliation(evidence_sha256='b'*64,authorize=True)
            self.assertEqual(engine.step().phase,'RECONCILIATION_REQUIRED')
    def test_wrong_network_and_existing_destination_rejected(self):
        export_seed_record(self.wallet,self.path/'master.pqseed',authorize=True)
        with self.assertRaises(MercaturaError):restore_portable(self.path/'master.pqseed',self.path/'wrong',b'password',network_parameters('testnet'),native=self.native,format=1,authorize=True)
        self.assertFalse((self.path/'wrong').exists())
        (self.path/'existing').mkdir(mode=0o700)
        with self.assertRaises(MercaturaError):restore_portable(self.path/'master.pqseed',self.path/'existing',b'password',self.network,native=self.native,format=1,authorize=True)
    def test_offline_signer_recovery_does_not_claim_chain_completion_or_require_node(self):
        from mercatura.wallet.independent import WalletKind
        export_seed_record(self.wallet,self.path/'master.pqseed',authorize=True)
        destination=restore_portable(self.path/'master.pqseed',self.path/'offline',b'password',self.network,native=self.native,format=1,kind=WalletKind.OFFLINE_SIGNER,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),self.native) as restored:
            restored.unlock(b'password');engine=WalletRecovery(restored.database,wallet=restored)
            engine.attest_issuance(((0,1,1),),evidence_sha256='a'*64,authorize=True);engine.attest_financial_reconciliation(evidence_sha256='b'*64,no_missing_operation_evidence=True,authorize=True)
            for _ in range(30):
                progress=engine.step()
                if progress.phase=='SCANNING_REQUIRED':break
            else:self.fail('offline custody recovery did not reach bounded scan boundary')
            progress=engine.authorize_offline_custody(evidence_sha256='c'*64,authorize=True)
            self.assertFalse(progress.complete);self.assertEqual(progress.phase,'OFFLINE_CUSTODY_READY')
            # New ownership issuance is safe only after independently trusted highwaters.
            self.assertNotEqual(AddressManager(restored.database,wallet=restored).allocate('offline-next').address,self.receive.address)
            with restored.database._atomic(write=False) as db:self.assertEqual(recovery_state(db)['phase'],'OFFLINE_CUSTODY_READY')
