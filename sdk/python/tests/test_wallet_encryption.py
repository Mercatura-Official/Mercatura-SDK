# SPDX-License-Identifier: MIT
from pathlib import Path
import os
import sqlite3
import subprocess
import sys
import tempfile
import time
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.independent_store import WalletDatabase,SCHEMA_V2,APPLICATION_ID,_encode
from mercatura.wallet.encryption import EncryptedWallet,custody_context
from mercatura.wallet.keys import KeyManager
from mercatura.errors import MercaturaError,WalletError,FinancialSafetyError


class WalletEncryptionTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'wallet.sqlite'
        self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.network=network_parameters('regtest')
        self.wallet=EncryptedWallet.create(self.path,self.network,b'fixture-password',native=self.native)
    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def test_locked_initialization_authentication_and_no_plaintext(self):
        self.assertFalse(self.wallet.session.readiness.private_key_loaded)
        with self.assertRaises(WalletError):self.wallet.derive('locked')
        with self.assertRaises(MercaturaError) as caught:self.wallet.unlock(b'wrong-password')
        self.assertEqual(caught.exception.sdk_code,6009);self.assertNotIn('wrong-password',str(caught.exception))
        self.wallet.unlock(b'fixture-password');key=self.wallet.derive('receive')
        self.assertEqual(key.index,0)
        with self.wallet.session._private_material() as master:secret=master.export_secret(consent=True)
        self.assertNotIn(secret,self.path.read_bytes());self.assertNotIn(b'fixture-password',self.path.read_bytes())
        self.wallet.lock()
        with self.assertRaises(WalletError):self.wallet.derive('locked')
        self.wallet.unlock(b'fixture-password');self.assertEqual(self.wallet.derive('receive'),key)

    def test_durable_encrypted_imports_and_native_owner_cleanup(self):
        self.wallet.unlock(b'fixture-password')
        with self.assertRaises(FinancialSafetyError):self.wallet.import_child_seed('key',bytes(range(32)))
        record=self.wallet.import_child_seed('key',bytes(range(32)),authorize=True)
        self.assertEqual(record,self.wallet.import_child_seed('key',bytes(range(32)),authorize=True))
        with self.assertRaises(WalletError):self.wallet.import_child_seed('key',bytes([42])*32,authorize=True)
        with self.assertRaises(WalletError):KeyManager(self.wallet.session,self.wallet.database).import_child_seed('unsafe',bytes(32),network=self.network,authorize=True)
        self.wallet.close();self.wallet=EncryptedWallet(WalletDatabase(self.path),self.native);self.wallet.unlock(b'fixture-password')
        with self.wallet.imported_seed(record) as seed:
            self.assertEqual(seed.export_secret(consent=True),bytes(range(32)))
        with self.assertRaises(MercaturaError):seed.export_secret(consent=True)
        self.assertNotIn(bytes(range(32)),self.path.read_bytes())

    def test_password_change_locks_and_revokes_other_sessions(self):
        self.wallet.unlock(b'fixture-password');self.wallet.derive('before')
        with EncryptedWallet(WalletDatabase(self.path),self.native) as other:
            other.unlock(b'fixture-password');stale=KeyManager(other.session,other.database)
            with self.assertRaises(FinancialSafetyError):self.wallet.change_password(b'fixture-password',b'new-password')
            self.wallet.change_password(b'fixture-password',b'new-password',authorize=True)
            with self.assertRaises(WalletError):stale.derive('stale')
            with self.assertRaises(WalletError):other.derive('also-stale')
        with self.assertRaises(MercaturaError):self.wallet.unlock(b'fixture-password')
        self.wallet.unlock(b'new-password');self.assertEqual(self.wallet.derive('after').index,1)
        self.assertEqual(self.wallet.database.vault()[1],2)

    def test_failed_password_change_preserves_original(self):
        old=self.wallet.database.vault()
        with self.assertRaises(MercaturaError):self.wallet.change_password(b'fixture-password',b'',authorize=True)
        self.assertEqual(old,self.wallet.database.vault());self.wallet.unlock(b'fixture-password')

    def test_auto_lock_and_stale_timer_exclusion(self):
        self.wallet.close();self.wallet=EncryptedWallet(WalletDatabase(self.path),self.native,automatic_lock_seconds=1)
        self.wallet.unlock(b'fixture-password');old=self.wallet.session
        old_token=self.wallet._timer_token;self.wallet.lock();self.wallet.unlock(b'fixture-password')
        self.wallet._expire(old_token);self.assertTrue(self.wallet.session.readiness.private_key_loaded)
        time.sleep(1.15)
        with self.assertRaises(WalletError):self.wallet.derive('expired')
        with self.assertRaises(MercaturaError):old._private_material().__enter__()
        self.assertFalse(self.wallet.session.readiness.private_key_loaded)

    def test_corrupted_context_or_cipher_fails_closed(self):
        self.wallet.unlock(b'fixture-password');record=self.wallet.import_child_seed('import',bytes(32),authorize=True)
        raw=sqlite3.connect(self.path)
        with self.assertRaises(sqlite3.IntegrityError):raw.execute('UPDATE encrypted_imports SET cipher=?',(bytes(88),))
        raw.rollback();raw.close()
        with self.wallet._custody() as key:
            cipher=self.wallet.database.encrypted_import(record.sequence)
            for offset in [8,24,56,88]:
                context=bytearray(custody_context(self.wallet.identity,record.record_id,2));context[offset]^=1
                with self.assertRaises(MercaturaError):key.open_seed(context,cipher)

    def test_process_termination_before_and_after_password_commit(self):
        program='''
import os,sqlite3,sys
from mercatura.crypto import NativeLibrary
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
path,library,mode=sys.argv[1:]
if mode=='before':
 d=sqlite3.connect(path,isolation_level=None);d.execute('BEGIN IMMEDIATE');d.execute('UPDATE encrypted_vault SET generation=generation+1,wrapped_key=?',(bytes(124),));os._exit(23)
w=EncryptedWallet(WalletDatabase(path),NativeLibrary(library));original=w.database.rewrap_vault
def commit_exit(*a):
 original(*a);os._exit(24)
w.database.rewrap_vault=commit_exit
w.change_password(b'fixture-password',b'after-crash',authorize=True)
'''
        for mode,code in [('before',23),('after',24)]:
            completed=subprocess.run([sys.executable,'-c',program,str(self.path),os.environ['SDK6_NATIVE_LIBRARY'],mode],capture_output=True,timeout=30)
            self.assertEqual(completed.returncode,code,completed.stderr.decode()[:300])
            if mode=='before':self.wallet.unlock(b'fixture-password');self.wallet.lock()
        with self.assertRaises(MercaturaError):self.wallet.unlock(b'fixture-password')
        self.wallet.unlock(b'after-crash');self.assertEqual(self.wallet.derive('recovered').index,0)

    def test_v2_migration_preserves_key_identity_and_failed_recovery(self):
        self.wallet.unlock(b'fixture-password');record=self.wallet.derive('derive');identity=self.wallet.identity
        # Representative schema2 fixture: public-only historical state, not a secret backup.
        old=Path(self.temp.name)/'v2.sqlite';raw=sqlite3.connect(old)
        for statement in SCHEMA_V2:raw.execute(statement)
        raw.execute('INSERT INTO wallet_identity VALUES(1,?,?)',(identity.wallet_id,_encode(identity)))
        raw.execute('INSERT INTO key_counters VALUES(0,0,1)')
        raw.execute("INSERT INTO wallet_keys VALUES(?,?,'derive','DERIVED',0,0,0,'READY',?,?)",(record.sequence,record.record_id,record.public_key,record.commitment))
        raw.execute('PRAGMA application_id='+str(APPLICATION_ID));raw.execute('PRAGMA user_version=2');raw.commit();raw.close();old.chmod(0o600)
        with WalletDatabase(old) as migrated:
            self.assertEqual(migrated.identity,identity);self.assertEqual(migrated.key_record('derive')[1],record.record_id);self.assertIsNone(migrated.vault())
            with EncryptedWallet(migrated,self.native) as locked:
                with self.assertRaises(WalletError):locked.unlock(b'fixture-password')
