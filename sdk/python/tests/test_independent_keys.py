# SPDX-License-Identifier: MIT
from pathlib import Path
import os
import sqlite3
import tempfile
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase,SCHEMA_V1,APPLICATION_ID
from mercatura.wallet.keys import KeyManager
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,ResourceError


class IndependentKeyTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'wallet.sqlite'
        self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.network=network_parameters('regtest')
        self.session=WalletSession.create(WalletKind.PRIVATE,self.network,native=self.native)
        self.db=WalletDatabase(self.path,identity=self.session.identity);self.keys=KeyManager(self.session,self.db)
    def tearDown(self):self.session.close();self.db.close();self.temp.cleanup()

    def test_receive_change_account_and_idempotence(self):
        first=self.keys.derive('receive');again=self.keys.derive('receive');second=self.keys.derive('receive2')
        self.assertEqual(first,again);self.assertEqual((first.index,second.index),(0,1))
        self.assertEqual(self.keys.derive('change',branch=1).index,0)
        self.assertEqual(self.keys.derive('account',account=4294967295).index,0)
        self.assertTrue(self.session.readiness.can_derive);self.assertFalse(self.session.readiness.can_sign_transaction)
        with self.assertRaises(WalletError):self.keys.derive('receive',branch=1)
        for invalid in [True,-1,4294967296]:
            with self.assertRaises(ValidationError):self.keys.derive('bad',account=invalid)

    def test_pending_reservation_and_counter_exhaustion(self):
        self.db.reserve_key('interrupted',0,0)
        self.assertEqual(self.keys.derive('following').index,1)
        self.assertEqual(self.keys.derive('interrupted').index,0)
        raw=sqlite3.connect(self.path)
        with self.assertRaises(sqlite3.IntegrityError):raw.execute('UPDATE key_counters SET next_index=0')
        raw.rollback();raw.execute('UPDATE key_counters SET next_index=4294967295');raw.commit();raw.close()
        self.assertEqual(self.keys.derive('last').index,4294967295)
        with self.assertRaises(WalletError) as caught:self.keys.derive('overflow')
        self.assertEqual(caught.exception.sdk_code,6012)

    def test_imported_seed_and_authorization_no_secret_in_db(self):
        material=bytearray(range(32))
        with self.assertRaises(FinancialSafetyError):self.keys.import_child_seed('import',material,network=self.network)
        record=self.keys.import_child_seed('import',material,network=self.network,authorize=True)
        self.assertEqual(record.origin,'IMPORTED')
        self.assertEqual(record,self.keys.import_child_seed('import',material,network=self.network,authorize=True))
        with self.native.master_seed(material) as handle:
            secret,public=handle.keypair()
            with secret,public:self.assertTrue(public.export()==record.public_key)
        with self.assertRaises(WalletError):self.keys.import_child_seed('import',bytes([42])*32,network=self.network,authorize=True)
        self.assertTrue(bytes(material) not in self.path.read_bytes())

    def test_private_handle_cache_is_bounded_without_lifetime_limit(self):
        self.session.close();self.db.close();self.path.unlink()
        self.session=WalletSession.create(WalletKind.PRIVATE,self.network,native=self.native,maximum_loaded_imports=1)
        self.db=WalletDatabase(self.path,identity=self.session.identity);self.keys=KeyManager(self.session,self.db)
        self.keys.import_child_seed('one',bytes(32),network=self.network,authorize=True)
        with self.assertRaises(ResourceError):self.keys.import_child_seed('two',bytes([1])*32,network=self.network,authorize=True)
        self.assertIsNone(self.db.key_record('two'))
        with WalletSession(self.db.identity,maximum_loaded_imports=1) as locked:
            with self.assertRaises(WalletError):KeyManager(locked,self.db).derive('locked')
        public=WalletSession.create(WalletKind.WATCH_ONLY,self.network)
        try:
            with self.assertRaises(ValidationError):KeyManager(public,self.db)
        finally:public.close()

    def test_cursor_and_vacuum(self):
        for i in range(8):self.keys.derive('key'+str(i))
        records=[];after=0
        while True:
            page=self.keys.page(after=after,limit=3)
            if not page:break
            records.extend(page);after=page[-1].sequence
        raw=sqlite3.connect(self.path);raw.execute('VACUUM');raw.close()
        self.assertEqual(tuple(records),self.keys.page(limit=20))

    def test_v1_migration_preserves_public_identity(self):
        self.db.close();self.path.unlink()
        raw=sqlite3.connect(self.path)
        from mercatura.wallet.independent_store import _encode
        for statement in SCHEMA_V1:raw.execute(statement)
        raw.execute('INSERT INTO wallet_identity VALUES(1,?,?)',(self.session.identity.wallet_id,_encode(self.session.identity)))
        raw.execute('PRAGMA application_id='+str(APPLICATION_ID));raw.execute('PRAGMA user_version=1');raw.commit();raw.close();self.path.chmod(0o600)
        self.db=WalletDatabase(self.path);self.keys=KeyManager(self.session,self.db)
        self.assertEqual(self.db.identity,self.session.identity);self.assertEqual(self.keys.derive('migrated').index,0)

    def test_multiple_sessions_concurrently_reserve_distinct_coordinates(self):
        import uuid
        from concurrent.futures import ThreadPoolExecutor
        from mercatura.wallet.independent import WalletIdentity
        path=Path(self.temp.name)/'concurrent.sqlite';material=bytes(range(32))
        with self.native.master_seed(material) as seed:
            sk,pk=seed.derive_standard(self.network.genesis_bytes,0,0,0)
            with sk,pk:commitment=pk.standard_commitment().hex()
        identity=WalletIdentity(str(uuid.uuid4()),WalletKind.PRIVATE,self.network,commitment)
        with WalletDatabase(path,identity=identity):pass
        # Connection startup has its own bounded contention contract. Keep this
        # test focused on eight simultaneous reservations, with the original
        # default busy timeout and no retries or reduced worker count.
        connections=[WalletDatabase(path) for _ in range(8)]
        def worker(i):
            seed=self.native.master_seed(material)
            with WalletSession(identity,master=seed) as session,connections[i] as db:
                return KeyManager(session,db).derive('worker'+str(i)).index
        try:
            with ThreadPoolExecutor(max_workers=8) as pool:indexes=list(pool.map(worker,range(8)))
        finally:
            for connection in connections:connection.close()
        self.assertEqual(sorted(indexes),list(range(8)))

    def test_connection_startup_contention_is_controlled_and_preserves_identity(self):
        from concurrent.futures import ThreadPoolExecutor
        def blocked_open():
            with self.assertRaises(ResourceError) as caught:WalletDatabase(self.path,busy_timeout_ms=0)
            return caught.exception.sdk_code
        with self.db._atomic():
            with ThreadPoolExecutor(max_workers=1) as pool:self.assertEqual(pool.submit(blocked_open).result(timeout=10),9008)
        with WalletDatabase(self.path) as reopened:self.assertEqual(reopened.identity,self.session.identity)
        self.assertIsNone(self.db.key_record('unissued'))

    def test_migration_failure_rolls_back(self):
        from unittest.mock import patch
        self.db.close();self.path.unlink()
        raw=sqlite3.connect(self.path)
        from mercatura.wallet.independent_store import _encode
        for statement in SCHEMA_V1:raw.execute(statement)
        raw.execute('INSERT INTO wallet_identity VALUES(1,?,?)',(self.session.identity.wallet_id,_encode(self.session.identity)))
        raw.execute('PRAGMA application_id='+str(APPLICATION_ID));raw.execute('PRAGMA user_version=1');raw.commit();raw.close();self.path.chmod(0o600)
        def interrupted_migration(db,*args):
            # SDK7 uses version-specific DDL then the address/group migration.
            # Inject a real SQL failure inside that transaction, not a malformed
            # trusted schema constant which is no longer executed as migration.
            db.execute('CREATE TABLE interrupted_marker (id INTEGER)')
            db.execute('INVALID SQL')
        with patch('mercatura.wallet.independent_store.migrate_addresses',side_effect=interrupted_migration):
            with self.assertRaises(ResourceError):WalletDatabase(self.path)
        raw=sqlite3.connect(self.path)
        self.assertEqual(raw.execute('PRAGMA user_version').fetchone()[0],1)
        self.assertIsNone(raw.execute("SELECT 1 FROM sqlite_master WHERE name='interrupted_marker'").fetchone());raw.close()
        self.db=WalletDatabase(self.path)

    def test_public_derivation_against_unmodified_core_source_oracle(self):
        import hashlib,subprocess,uuid
        from mercatura.wallet.independent import WalletIdentity
        oracle=os.environ['SDK6_CORE_ORACLE'];material=bytes(range(32))
        for name in ['mainnet','testnet','signet','regtest']:
            network=network_parameters(name)
            master=self.native.master_seed(material);sk,pk=master.derive_standard(network.genesis_bytes,0,0,0)
            with sk,pk:commitment=pk.standard_commitment().hex()
            identity=WalletIdentity(str(uuid.uuid4()),WalletKind.PRIVATE,network,commitment)
            path=Path(self.temp.name)/(name+'.sqlite')
            with WalletSession(identity,master=master) as session,WalletDatabase(path,identity=identity) as db:
                keys=KeyManager(session,db)
                for branch in [0,1]:
                    record=keys.derive('branch'+str(branch),account=4294967295,branch=branch)
                    result=subprocess.run([oracle,'--sdk6-key',network.genesis_bytes.hex(),'4294967295',str(branch),'0'],check=True,capture_output=True,text=True)
                    self.assertEqual(hashlib.sha256(record.public_key).hexdigest(),result.stdout.strip())

    def test_abrupt_process_exit_does_not_reuse_reserved_index(self):
        import subprocess,sys
        script="from mercatura.wallet.independent_store import WalletDatabase;import os,sys;d=WalletDatabase(sys.argv[1]);d.reserve_key('crashed',0,0);os._exit(27)"
        result=subprocess.run([sys.executable,'-c',script,str(self.path)],capture_output=True)
        self.assertEqual(result.returncode,27)
        self.assertEqual(self.keys.derive('after-crash').index,1)
        self.assertEqual(self.keys.derive('crashed').index,0)

    def test_required_lock_policy_propagates_to_derivation(self):
        from unittest.mock import patch
        from mercatura.crypto import MasterSeed
        calls=[];original=MasterSeed.derive_standard
        def observe(seed,*args,**kwargs):
            calls.append(kwargs.get('require_lock',False));return original(seed,*args,**kwargs)
        with patch.object(MasterSeed,'derive_standard',observe):
            with WalletSession.create(WalletKind.PRIVATE,self.network,native=self.native,require_lock=True) as session:
                path=Path(self.temp.name)/'locked.sqlite'
                with WalletDatabase(path,identity=session.identity) as db:KeyManager(session,db).derive('locked')
        self.assertTrue(calls and all(calls))

    def test_legacy_native_library_remains_usable(self):
        legacy=NativeLibrary(str(Path(__file__).resolve().parents[3]/'build/sdk5-install/lib/libmercatura.so'))
        with legacy.master_seed() as seed:
            sk,pk=seed.derive_standard(self.network.genesis_bytes,0,0,0)
            with sk,pk:self.assertEqual(len(pk.export()),1952)
            from mercatura.errors import CompatibilityError
            with self.assertRaises(CompatibilityError) as caught:seed.keypair()
            self.assertEqual(caught.exception.sdk_code,5004)
