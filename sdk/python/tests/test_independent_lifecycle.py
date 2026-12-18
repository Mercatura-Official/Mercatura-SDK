# SPDX-License-Identifier: MIT
import os
import pickle
import unittest
import uuid
from concurrent.futures import ThreadPoolExecutor
from mercatura.network import network_parameters
from mercatura.errors import ValidationError,CompatibilityError
from mercatura.wallet.independent import WalletKind,WalletIdentity,WalletSession


class IndependentLifecycleTests(unittest.TestCase):
    def test_public_roles_no_native_required(self):
        for kind in [WalletKind.WATCH_ONLY,WalletKind.RPC_BACKED]:
            with WalletSession.create(kind,network_parameters('regtest')) as wallet:
                self.assertFalse(wallet.readiness.private_key_loaded)
                self.assertFalse(wallet.readiness.financial_ready)
                self.assertFalse(wallet.readiness.can_sign_transaction)
                with self.assertRaises(TypeError):pickle.dumps(wallet)
            self.assertTrue(wallet.readiness.closed)

    def test_private_and_offline_native_cleanup(self):
        from mercatura.crypto import NativeLibrary
        native=NativeLibrary(os.environ['SDK5_NATIVE_LIBRARY'])
        for kind in [WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER]:
            with WalletSession.create(kind,network_parameters('regtest'),native=native) as wallet:
                identity=wallet.identity;self.assertTrue(wallet.readiness.private_key_loaded)
                self.assertFalse(wallet.readiness.can_sign_transaction)
                self.assertFalse(wallet.readiness.financial_ready)
            with WalletSession(identity) as locked:self.assertFalse(locked.readiness.private_key_loaded)
            wallet.close()
            with self.assertRaises(ValidationError):wallet.require_context(identity,identity.network)

    def test_wrong_identity_and_network(self):
        network=network_parameters('regtest')
        with WalletSession.create(WalletKind.WATCH_ONLY,network) as first,WalletSession.create(WalletKind.WATCH_ONLY,network) as second:
            self.assertNotEqual(first.identity.wallet_id,second.identity.wallet_id)
            with self.assertRaises(ValidationError):first.require_context(second.identity,network)
            with self.assertRaises(CompatibilityError):first.require_context(first.identity,network_parameters('mainnet'))

    def test_watch_only_rejects_master_and_wrong_root_rejected(self):
        from mercatura.crypto import NativeLibrary
        native=NativeLibrary(os.environ['SDK5_NATIVE_LIBRARY']);network=network_parameters('regtest')
        with native.master_seed() as master:
            identity=WalletIdentity(str(uuid.uuid4()),WalletKind.WATCH_ONLY,network)
            with self.assertRaises(ValidationError):WalletSession(identity,master=master)
            self.assertIs(type(master.memory_locked),bool)
            wrong=WalletIdentity(str(uuid.uuid4()),WalletKind.PRIVATE,network,'0'*64)
            with self.assertRaises(ValidationError):WalletSession(wrong,master=master)
            self.assertIs(type(master.memory_locked),bool)

    def test_successful_open_transfers_seed_cleanup(self):
        from mercatura.crypto import NativeLibrary
        native=NativeLibrary(os.environ['SDK5_NATIVE_LIBRARY']);network=network_parameters('regtest');master=native.master_seed()
        secret,public=master.derive_standard(network.genesis_bytes,0,0,0)
        with secret,public:commitment=public.standard_commitment().hex()
        wallet=WalletSession(WalletIdentity(str(uuid.uuid4()),WalletKind.PRIVATE,network,commitment),master=master)
        with ThreadPoolExecutor(max_workers=8) as workers:list(workers.map(lambda _:wallet.close(),range(16)))
        with self.assertRaises(ValidationError):_ = master.memory_locked

    def test_invalid_id_kind_and_configuration(self):
        network=network_parameters('regtest')
        for value in ['bad',str(uuid.uuid1()),None]:
            with self.assertRaises(ValidationError):WalletIdentity(value,WalletKind.WATCH_ONLY,network)
        with self.assertRaises(ValidationError):WalletSession.create('PRIVATE',network)
        with self.assertRaises(CompatibilityError):WalletSession.create(WalletKind.PRIVATE,network)
        with self.assertRaises(ValidationError):WalletSession.create(WalletKind.WATCH_ONLY,network,require_lock=True)


class WalletIdentityPersistenceTests(unittest.TestCase):
    def test_create_reopen_roles_and_no_plaintext_private_record(self):
        import tempfile
        from pathlib import Path
        from mercatura.wallet.independent_store import WalletDatabase
        from mercatura.crypto import NativeLibrary
        native=NativeLibrary(os.environ['SDK5_NATIVE_LIBRARY'])
        with tempfile.TemporaryDirectory() as directory:
            for kind in WalletKind:
                with WalletSession.create(kind,network_parameters('regtest'),native=native if kind in (WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER) else None) as session:
                    path=Path(directory)/(kind.value+'.sqlite');identity=session.identity
                    with WalletDatabase(path,identity=identity) as db:self.assertEqual(db.identity,identity)
                    with WalletDatabase(path) as db,db.open_session(identity,identity.network) as reopened:
                        self.assertEqual(reopened.identity,identity)
                        self.assertFalse(reopened.readiness.private_key_loaded)
                        self.assertFalse(reopened.readiness.financial_ready)
                    self.assertEqual(path.stat().st_mode & 0o777,0o600)
                    with self.assertRaises(Exception):WalletDatabase(path,identity=identity)

    def test_substitution_corrupt_and_future_schema_fail_closed(self):
        import tempfile,sqlite3
        from pathlib import Path
        from mercatura.wallet.independent_store import WalletDatabase
        from mercatura.errors import WalletError
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'wallet.sqlite'
            with WalletSession.create(WalletKind.WATCH_ONLY,network_parameters('regtest')) as session:
                identity=session.identity
                with WalletDatabase(path,identity=identity) as db:
                    other=WalletIdentity(str(uuid.uuid4()),identity.kind,identity.network)
                    with self.assertRaises(WalletError):db.open_session(other,identity.network)
                    with self.assertRaises(WalletError):db.open_session(identity,network_parameters('testnet'))
                raw=sqlite3.connect(path)
                with self.assertRaises(sqlite3.IntegrityError):raw.execute('UPDATE wallet_identity SET id=?',(str(uuid.uuid4()),))
                raw.rollback();raw.execute('PRAGMA user_version=999');raw.commit();raw.close()
                with self.assertRaises(CompatibilityError):WalletDatabase(path)

    def test_symlink_rejected_and_public_import_needs_no_native(self):
        import tempfile,subprocess,sys
        from pathlib import Path
        from mercatura.wallet.independent_store import WalletDatabase
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'wallet.sqlite';path.symlink_to(Path(directory)/'elsewhere')
            with self.assertRaises(ValidationError):WalletDatabase(path)
        script="import ctypes,sys;sys.addaudithook(lambda event,args: (_ for _ in ()).throw(RuntimeError('unexpected native load')) if event=='ctypes.dlopen' else None);import mercatura.wallet.independent_store,mercatura.rpc"
        subprocess.run([sys.executable,'-c',script],check=True,capture_output=True)

    def test_process_restart_and_initialization_failure_preserves_file(self):
        import tempfile,subprocess,sys
        from pathlib import Path
        from unittest.mock import patch
        from mercatura.wallet.independent_store import WalletDatabase
        from mercatura.errors import ResourceError
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'wallet.sqlite'
            with WalletSession.create(WalletKind.WATCH_ONLY,network_parameters('regtest')) as session:
                identity=session.identity
                with WalletDatabase(path,identity=identity):pass
                script="from mercatura.wallet.independent_store import WalletDatabase;import sys;w=WalletDatabase(sys.argv[1]);assert w.identity.wallet_id==sys.argv[2];w.close()"
                subprocess.run([sys.executable,'-c',script,str(path),identity.wallet_id],check=True,capture_output=True)
                failed=Path(directory)/'failed.sqlite'
                with patch('mercatura.wallet.independent_store.os.fsync',side_effect=OSError('injected')):
                    with self.assertRaises(ResourceError):WalletDatabase(failed,identity=identity)
                self.assertTrue(failed.exists())
                with self.assertRaises(CompatibilityError):WalletDatabase(failed)
