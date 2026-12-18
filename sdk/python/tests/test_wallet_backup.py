# SPDX-License-Identifier: MIT
from pathlib import Path
import os,tempfile,unittest
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.backup import create_backup,restore_backup
from mercatura.wallet.recovery_state import recovery_state
from mercatura.errors import MercaturaError

class WalletBackupTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name);self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.network=network_parameters('regtest')
        self.wallet=EncryptedWallet.create(self.path/'wallet.sqlite',self.network,b'original-password',native=self.native);self.wallet.unlock(b'original-password');self.address=AddressManager(self.wallet.database,wallet=self.wallet).allocate('receiving')
    def tearDown(self):self.wallet.close();self.temp.cleanup()
    def test_full_authenticated_snapshot_restores_locked_identity_and_hold(self):
        receipt=create_backup(self.wallet,self.path/'backup.mcab',b'backup-password',authorize=True)
        self.assertEqual(receipt.category,'FULL_ENCRYPTED_WALLET')
        destination=restore_backup(self.path/'backup.mcab',self.path/'restored',b'backup-password',self.network,native=self.native,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),self.native) as restored:
            self.assertEqual(restored.identity,self.wallet.identity);restored.unlock(b'backup-password')
            with restored.database._atomic(write=False) as db:self.assertEqual(recovery_state(db)['phase'],'RECONCILIATION_REQUIRED')
            with self.assertRaises(MercaturaError):AddressManager(restored.database,wallet=restored).allocate('must-hold')
    def test_failed_authentication_does_not_publish_destination(self):
        create_backup(self.wallet,self.path/'backup.mcab',b'backup-password',authorize=True)
        with self.assertRaises(MercaturaError):restore_backup(self.path/'backup.mcab',self.path/'wrong',b'wrong',self.network,native=self.native,authorize=True)
        self.assertFalse((self.path/'wrong').exists())
    def test_backup_freshness_tracks_issuance_import_and_password_changes(self):
        from mercatura.wallet.backup import backup_freshness
        self.assertEqual(backup_freshness(self.wallet.database),'UNKNOWN')
        create_backup(self.wallet,self.path/'first.mcab',b'backup-password',authorize=True);self.assertEqual(backup_freshness(self.wallet.database),'CURRENT')
        AddressManager(self.wallet.database,wallet=self.wallet).allocate('next');self.assertEqual(backup_freshness(self.wallet.database),'STALE')
        create_backup(self.wallet,self.path/'second.mcab',b'backup-password',authorize=True);self.wallet.import_child_seed('new-key',bytes(range(32)),authorize=True);self.assertEqual(backup_freshness(self.wallet.database),'STALE')
    def test_imported_material_and_public_address_ownership_survive_full_restore(self):
        key=self.wallet.import_child_seed('import',bytes(range(32)),authorize=True);known=AddressManager(self.wallet.database,wallet=self.wallet).allocate_imported('imported',key)
        create_backup(self.wallet,self.path/'backup.mcab',b'backup-password',authorize=True)
        destination=restore_backup(self.path/'backup.mcab',self.path/'restored',b'backup-password',self.network,native=self.native,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),self.native) as restored:
            restored.unlock(b'backup-password')
            from mercatura.wallet.keys import PublicKeyRecord
            recovered=PublicKeyRecord(*restored.database.key_record('import'))
            with restored.imported_seed(recovered) as seed:
                secret,public=seed.keypair()
                with secret,public:self.assertEqual(public.export(),key.public_key)
            self.assertEqual(AddressManager(restored.database,wallet=restored).lookup(known.script).record_id,known.record_id)
    def test_watch_only_backup_never_acquires_private_authority(self):
        from mercatura.wallet.independent import WalletSession,WalletKind
        from mercatura.addresses import Address
        with WalletSession.create(WalletKind.WATCH_ONLY,self.network) as session,WalletDatabase(self.path/'watch.sqlite',identity=session.identity) as watch:
            AddressManager(watch).watch('owned',Address.parse(self.address.address,self.network),authorize=True)
            receipt=create_backup(watch,self.path/'watch.mcab',b'backup-password',native=self.native,authorize=True);self.assertEqual(receipt.category,'WATCH_ONLY')
        destination=restore_backup(self.path/'watch.mcab',self.path/'restored',b'backup-password',self.network,native=self.native,authorize=True)
        with WalletDatabase(destination/'wallet.sqlite') as restored:
            self.assertEqual(restored.identity.kind,WalletKind.WATCH_ONLY);self.assertIsNone(restored.vault())
            with self.assertRaises(MercaturaError):EncryptedWallet(restored,self.native)
    def test_tamper_truncation_wrong_network_and_no_overwrite(self):
        create_backup(self.wallet,self.path/'backup.mcab',b'backup-password',authorize=True)
        with self.assertRaises(MercaturaError):create_backup(self.wallet,self.path/'backup.mcab',b'backup-password',authorize=True)
        raw=(self.path/'backup.mcab').read_bytes()
        for index,data in enumerate((raw[:-1],raw+b'\0',raw[:-1]+bytes([raw[-1]^1]))):
            source=self.path/f'bad{index}';source.write_bytes(data);source.chmod(0o600)
            with self.assertRaises(MercaturaError):restore_backup(source,self.path/f'restored{index}',b'backup-password',self.network,native=self.native,authorize=True)
            self.assertFalse((self.path/f'restored{index}').exists())
        with self.assertRaises(MercaturaError):restore_backup(self.path/'backup.mcab',self.path/'wrong-network',b'backup-password',network_parameters('testnet'),native=self.native,authorize=True)
    def test_interrupted_chunk_creation_and_receipt_failure_preserve_source(self):
        from unittest.mock import patch
        from mercatura.crypto.native import WalletKey
        from mercatura.errors import ResourceError
        before=self.wallet.database.vault()
        with patch.object(WalletKey,'seal_chunk',side_effect=ResourceError(9008)),self.assertRaises(MercaturaError):create_backup(self.wallet,self.path/'absent.mcab',b'backup-password',authorize=True)
        self.assertFalse((self.path/'absent.mcab').exists());self.assertEqual(self.wallet.database.vault(),before)
        with patch('mercatura.wallet.backup._save',side_effect=ResourceError(9008)),self.assertRaises(MercaturaError):create_backup(self.wallet,self.path/'retained.mcab',b'backup-password',authorize=True)
        self.assertTrue((self.path/'retained.mcab').exists());self.assertEqual(self.wallet.database.vault(),before)
        self.assertTrue(restore_backup(self.path/'retained.mcab',self.path/'restored',b'backup-password',self.network,native=self.native,authorize=True).is_dir())
    def test_existing_complete_snapshot_recovery_replays_historical_blocks(self):
        from mercatura.wallet.sync import WalletSynchronizer
        from mercatura.wallet.recovery import WalletRecovery
        from test_wallet_sync import PoolProvider
        provider=PoolProvider(self.network);monitor=WalletSynchronizer(self.wallet.database,provider)
        for _ in range(100):
            if monitor.step().complete:break
        else:self.fail('source synthetic synchronization incomplete')
        create_backup(self.wallet,self.path/'backup.mcab',b'backup-password',authorize=True)
        destination=restore_backup(self.path/'backup.mcab',self.path/'restored',b'backup-password',self.network,native=self.native,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),self.native) as restored:
            restored.unlock(b'backup-password');provider=PoolProvider(self.network);seen=set();original=provider.block
            def counted(block_hash):seen.add(block_hash);return original(block_hash)
            provider.block=counted;engine=WalletRecovery(restored.database,provider,wallet=restored)
            engine.attest_issuance(((0,1,0),),evidence_sha256='a'*64,authorize=True);engine.attest_financial_reconciliation(evidence_sha256='b'*64,no_missing_operation_evidence=True,authorize=True)
            for _ in range(100):
                if engine.step().complete:break
            else:self.fail('recovery incomplete')
            self.assertEqual(len(seen),provider.height)
    def test_process_exit_during_backup_never_publishes_partial_container(self):
        import subprocess,sys
        code='''
import os,sys
from pathlib import Path
from unittest.mock import patch
from mercatura.crypto import NativeLibrary
from mercatura.crypto.native import WalletKey
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.backup import create_backup
root=Path(sys.argv[1]);native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
with EncryptedWallet(WalletDatabase(root/'wallet.sqlite'),native) as wallet:
 wallet.unlock(b'original-password')
 with patch.object(WalletKey,'seal_chunk',side_effect=lambda *args:os._exit(45)):
  create_backup(wallet,root/'interrupted.mcab',b'backup-password',authorize=True)
'''
        before=self.wallet.database.vault();result=subprocess.run([sys.executable,'-c',code,str(self.path)],capture_output=True,timeout=30)
        self.assertEqual(result.returncode,45);self.assertFalse((self.path/'interrupted.mcab').exists());self.assertEqual(self.wallet.database.vault(),before)
    def test_process_exit_during_restore_never_publishes_partial_wallet(self):
        import subprocess,sys
        create_backup(self.wallet,self.path/'backup.mcab',b'backup-password',authorize=True)
        code='''
import os,sys
from pathlib import Path
from unittest.mock import patch
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.backup import restore_backup
root=Path(sys.argv[1]);native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
with patch('mercatura.wallet.recovery_state.initialize_recovery',side_effect=lambda *args:os._exit(46)):
 restore_backup(root/'backup.mcab',root/'interrupted-restore',b'backup-password',network_parameters('regtest'),native=native,authorize=True)
'''
        result=subprocess.run([sys.executable,'-c',code,str(self.path)],capture_output=True,timeout=30)
        self.assertEqual(result.returncode,46);self.assertFalse((self.path/'interrupted-restore').exists());self.assertTrue((self.path/'backup.mcab').is_file())
    def test_backup_from_detached_chain_keeps_uncertain_deposits_held(self):
        from mercatura.wallet.independent import WalletSession,WalletKind
        from mercatura.addresses import Address
        from mercatura.wallet.sync import WalletSynchronizer
        from mercatura.wallet.recovery import WalletRecovery
        from test_wallet_sync import PoolProvider
        with WalletSession.create(WalletKind.WATCH_ONLY,self.network) as session,WalletDatabase(self.path/'watch.sqlite',identity=session.identity) as watch:
            AddressManager(watch).watch('observed',Address(self.network,2,bytes(32)),authorize=True);provider=PoolProvider(self.network);monitor=WalletSynchronizer(watch,provider)
            for _ in range(100):
                if monitor.step().complete:break
            else:self.fail('source chain not synchronized')
            self.assertEqual(monitor.balances().confirmed,369)
            create_backup(watch,self.path/'watch.mcab',b'backup-password',native=self.native,authorize=True)
        destination=restore_backup(self.path/'watch.mcab',self.path/'restored',b'backup-password',self.network,native=self.native,authorize=True)
        with WalletDatabase(destination/'wallet.sqlite') as restored:
            provider=PoolProvider(self.network);provider.height=2;engine=WalletRecovery(restored,provider)
            engine.attest_issuance((),evidence_sha256='a'*64,authorize=True);engine.attest_financial_reconciliation(evidence_sha256='b'*64,no_missing_operation_evidence=True,authorize=True)
            for _ in range(150):
                progress=engine.step()
                self.assertFalse(progress.complete)
            actual=engine.monitor.balances();self.assertFalse(actual.complete_at_anchor);self.assertIsNone(actual.available);self.assertEqual(actual.confirmed,246);self.assertEqual(actual.unknown,123)
    def test_wrong_submission_journal_is_not_accepted_as_complete_backup(self):
        import test_wallet_submission
        from unittest.mock import patch
        from mercatura.transactions.journal import SubmissionJournal
        fixture=test_wallet_submission.WalletSubmissionTests();fixture.setUp()
        try:
            with patch.object(fixture.rpc,'_controlled_call',side_effect=fixture.send):fixture.broadcast()
            with SubmissionJournal(self.path/'wrong.sqlite') as wrong:
                with self.assertRaises(MercaturaError):create_backup(fixture.fixture.wallet,self.path/'wrong.mcab',b'backup-password',journal=wrong,authorize=True)
            self.assertFalse((self.path/'wrong.mcab').exists())
            create_backup(fixture.fixture.wallet,self.path/'correct.mcab',b'backup-password',journal=fixture.journal,authorize=True)
            self.assertTrue((self.path/'correct.mcab').is_file())
        finally:fixture.tearDown()
    def test_schema13_migration_interruption_and_failure_preserve_signed_evidence(self):
        import sqlite3,subprocess,sys
        import test_wallet_submission
        fixture=test_wallet_submission.WalletSubmissionTests();fixture.setUp()
        try:
            expected=fixture.engine.store.signed_evidence('pay')
            for mode in ('interrupt','error'):
                target=self.path/(mode+'.sqlite')
                with sqlite3.connect(target) as destination,fixture.fixture.db._atomic(write=False) as source:source.backup(destination)
                target.chmod(0o600)
                with sqlite3.connect(target) as db:db.execute('DROP INDEX pending_recovery_checkpoint');db.execute('PRAGMA user_version=13')
                code='''
import os,sys,sqlite3
from pathlib import Path
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.errors import MercaturaError
original=sqlite3.connect
class Connection(sqlite3.Connection):
 def execute(self,sql,*args):
  result=super().execute(sql,*args)
  if sql.startswith('CREATE INDEX pending_recovery_checkpoint'):
   if sys.argv[2]=='interrupt':os._exit(47)
   raise sqlite3.OperationalError('synthetic migration failure')
  return result
def connect(*args,**kwargs):kwargs['factory']=Connection;return original(*args,**kwargs)
sqlite3.connect=connect
try:
 WalletDatabase(Path(sys.argv[1]));sys.exit(3)
except MercaturaError as error:
 sys.exit(0 if sys.argv[2]=='error' and error.sdk_code==9008 else 4)
'''
                result=subprocess.run([sys.executable,'-c',code,str(target),mode],capture_output=True,timeout=30)
                self.assertEqual(result.returncode,47 if mode=='interrupt' else 0)
                with sqlite3.connect(target) as db:self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],13)
                with WalletDatabase(target) as migrated:
                    from mercatura.wallet.storage import WalletStateStore
                    actual=WalletStateStore(migrated).signed_evidence('pay');self.assertEqual(actual[0],expected[0]);self.assertEqual(actual[2],expected[2]);self.assertEqual(migrated.identity,fixture.fixture.wallet.identity)
        finally:fixture.tearDown()
