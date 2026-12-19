# SPDX-License-Identifier: MIT
"""Storage/recovery safety using synthetic records and the real prior wallet schema."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import os,sqlite3,subprocess,sys,tempfile,unittest
from unittest.mock import patch
from mercatura.addresses import Address
from mercatura.crypto import NativeLibrary
from mercatura.errors import MercaturaError
from mercatura.network import network_parameters
from mercatura.wallet.addresses import WalletAddress,AddressManager
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.group_storage import GroupStore
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase,SCHEMA_VERSION
from mercatura.wallet.storage_policy import WalletStoragePolicy
from wallet_migration_fixture import legacy_snapshot


class GroupStorageTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name);self.network=network_parameters('regtest')
        self.session=WalletSession.create(WalletKind.WATCH_ONLY,self.network)
        self.db=WalletDatabase(self.path/'wallet.sqlite',identity=self.session.identity);self.store=GroupStore(self.db)

    def tearDown(self):self.db.close();self.session.close();self.temp.cleanup()

    def group(self,operation='group',index=0,count=2):
        row=self.store.reserve(operation,0,0,index,index.to_bytes(4,'little')+bytes(1948),origin='WATCH_ONLY')
        members=tuple((i,(index*64+i).to_bytes(32,'little'),Address(self.network,3,(index*64+i).to_bytes(32,'little'))) for i in range(count))
        return self.store.finish(row.record_id,members)

    def test_identity_distribution_retirement_and_vacuum(self):
        group=self.group();first=WalletAddress(*self.store.issue('first',group.record_id))
        self.assertEqual(first.origin,'MERCAWEAVE');self.assertEqual(self.store.issue('first',group.record_id),tuple(first.__dict__.values()))
        self.assertEqual(AddressManager(self.db).lookup(first.script),first)
        self.store.metadata('label',group.record_id,label='synthetic operational group')
        retired=self.store.metadata('retire',group.record_id,retire=True);self.assertEqual(retired.retired,1)
        self.assertEqual(self.store.issue('first',group.record_id)[0],first.sequence)
        with self.assertRaises(MercaturaError):self.store.issue('new',group.record_id)
        with sqlite3.connect(self.path/'wallet.sqlite') as db:db.execute('VACUUM')
        self.db.close();self.db=WalletDatabase(self.path/'wallet.sqlite');self.store=GroupStore(self.db)
        self.assertEqual(self.store.lookup(group.record_id),retired)
        self.assertEqual(self.store.issue('first',group.record_id)[0],first.sequence)

    def test_concurrent_distribution_excludes_duplicate_addresses(self):
        group=self.group(count=16)
        def issue(number):
            with WalletDatabase(self.path/'wallet.sqlite') as database:return GroupStore(database).issue('issue'+str(number),group.record_id)[0]
        with ThreadPoolExecutor(max_workers=4) as workers:issued=list(workers.map(issue,range(16)))
        self.assertEqual(len(set(issued)),16)
        with self.assertRaises(MercaturaError):self.store.issue('exhausted',group.record_id)
        other=self.group('other',1)
        with self.assertRaises(MercaturaError):self.store.issue('issue0',other.record_id)

    def test_prefix_growth_never_replaces_prior_ownership(self):
        group=self.group(count=1);old=self.store.members(group.record_id)
        second=(1,bytes([1])+bytes(31),Address(self.network,3,bytes([1])+bytes(31)))
        first=(0,bytes(32),Address(self.network,3,bytes(32)))
        group=self.store.finish(group.record_id,(first,second));self.assertEqual(self.store.members(group.record_id)[:1],old)
        with self.assertRaises(MercaturaError):self.store.finish(group.record_id,(first,))
        self.assertEqual(len(self.store.members(group.record_id)),2)

    def test_bounded_pages_indexes_and_immutable_records(self):
        groups=[self.group('group'+str(i),i) for i in range(5)]
        page=self.store.page(limit=2);self.assertEqual(page,tuple(groups[:2]));self.assertEqual(self.store.page(after=page[-1].sequence,limit=2),tuple(groups[2:4]))
        with self.db._atomic(write=False) as db:
            queries=[("SELECT sequence FROM wallet_groups WHERE account=0 AND purpose=0 AND sequence>2 ORDER BY sequence LIMIT 2",'group_account_purpose_sequence'),("SELECT address_index FROM wallet_group_members WHERE group_sequence=1 AND address_index>0 ORDER BY address_index LIMIT 2",'INDEX'),("SELECT sequence FROM wallet_groups WHERE retired=0 AND state='READY' AND sequence>1 ORDER BY sequence LIMIT 2",'active_group_sequence')]
            for query,index in queries:
                plan=' '.join(str(row) for row in db.execute('EXPLAIN QUERY PLAN '+query));self.assertIn(index,plan);self.assertNotIn('TEMP B-TREE',plan)
        with sqlite3.connect(self.path/'wallet.sqlite') as raw:
            for sql in ['DELETE FROM wallet_groups','DELETE FROM wallet_group_members','UPDATE wallet_groups SET group_index=99,version=version+1','UPDATE wallet_group_members SET address_index=10','DELETE FROM wallet_group_counters','UPDATE wallet_group_counters SET next_group=0']:
                with self.assertRaises(sqlite3.IntegrityError):raw.execute(sql)
                raw.rollback()
        with self.assertRaises(MercaturaError):self.store.page(limit=16385)
        with self.assertRaises(MercaturaError):self.store.page(account=0)

    def test_exhaustion_cannot_wrap_or_reset_group_index(self):
        with self.db._atomic() as db:db.execute('INSERT INTO wallet_group_counters VALUES(3,2,4294967296)')
        self.assertEqual(self.store.next_group(3,2),4294967296)
        with self.assertRaises(MercaturaError):self.store.reserve('overflow',3,2,4294967295,bytes(1952),origin='WATCH_ONLY')
        self.assertEqual(self.store.next_group(3,2),4294967296)

    def test_interrupted_member_publication_rolls_back_all_partial_rows(self):
        group=self.store.reserve('group',0,0,0,bytes(1952),origin='WATCH_ONLY')
        # Same script would violate permanent ownership halfway through publication.
        members=((0,bytes(32),Address(self.network,3,bytes(32))),(1,bytes([1])*32,Address(self.network,3,bytes(32))))
        with self.assertRaises(MercaturaError):self.store.finish(group.record_id,members)
        self.assertEqual(self.store.members(group.record_id),());self.assertEqual(self.store.lookup(group.record_id).state,'PREPARING')
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_addresses').fetchone()[0],0)

    def test_current_reopening_does_not_scan_all_foreign_keys(self):
        seen=[];connect=sqlite3.connect
        class Connection(sqlite3.Connection):
            def execute(self,sql,*args):seen.append(sql);return super().execute(sql,*args)
        def intercept(*args,**kwargs):kwargs['factory']=Connection;return connect(*args,**kwargs)
        with patch('sqlite3.connect',intercept),WalletDatabase(self.path/'wallet.sqlite'):pass
        self.assertNotIn('PRAGMA foreign_key_check',seen)

    def test_private_group_requires_durable_cipher_and_all64_members(self):
        native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
        with EncryptedWallet.create(self.path/'private.sqlite',self.network,b'fixture-password',native=native) as wallet:
            wallet.unlock(b'fixture-password');store=GroupStore(wallet.database)
            with wallet._custody(),wallet.session._private_material() as master:
                secret,public=master.derive_mercaweave(self.network.genesis_bytes,0,0,0)
                with secret,public:
                    row=store.reserve('private',0,0,0,public.export(),generation=wallet._generation)
                    members=[]
                    for i in range(64):
                        nonce=master.address_nonce(self.network.genesis_bytes,0,0,0,i)
                        members.append((i,nonce,Address(self.network,3,public.mercaweave_commitment(self.network.genesis_bytes,nonce))))
                    with self.assertRaises(MercaturaError):store.finish(row.record_id,tuple(members[:63]),generation=wallet._generation)
                    ready=store.finish(row.record_id,tuple(members),generation=wallet._generation)
                    self.assertEqual(ready.state,'READY');self.assertIsNotNone(ready.vault_record_id)
            self.assertEqual(len(store.members(row.record_id)),64)
            wallet.lock()
            with self.assertRaises(MercaturaError):store.reserve('locked',0,0,1,bytes(1952))

    def test_group_backup_preserves_records_without_claiming_unimplemented_recovery(self):
        from mercatura.wallet.backup import create_backup,restore_backup
        from mercatura.wallet.recovery import WalletRecovery
        native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);group=self.group()
        first=self.store.issue('first',group.record_id);members=self.store.members(group.record_id)
        create_backup(self.db,self.path/'groups.mcab',b'backup-password',native=native,authorize=True)
        restored=restore_backup(self.path/'groups.mcab',self.path/'restored',b'backup-password',self.network,native=native,authorize=True)
        with WalletDatabase(restored/'wallet.sqlite') as database:
            store=GroupStore(database)
            self.assertEqual(store.lookup(group.record_id),group);self.assertEqual(store.members(group.record_id),members)
            with database._atomic(write=False) as raw:self.assertEqual(raw.execute('SELECT address_sequence FROM wallet_group_issuance WHERE operation=?',('first',)).fetchone(),(first[0],))
            recovery=WalletRecovery(database)
            for action in (recovery.step,lambda:recovery.authorize_offline_custody(evidence_sha256='a'*64,authorize=True)):
                with self.assertRaises(MercaturaError) as caught:action()
                self.assertEqual(caught.exception.sdk_code,5004)


class GroupMigrationTests(unittest.TestCase):
    def setUp(self):
        import test_wallet_submission
        self.fixture=test_wallet_submission.WalletSubmissionTests();self.fixture.setUp()
        self.directory=Path(self.fixture.fixture.temp.name)
        self.expected=self.fixture.engine.store.signed_evidence('pay')

    def tearDown(self):self.fixture.tearDown()

    def legacy(self,name='legacy.sqlite'):
        target=self.directory/name;legacy_snapshot(self.fixture.fixture.db,target,14);return target

    def verify(self,target):
        from mercatura.wallet.storage import WalletStateStore
        with WalletDatabase(target) as database:
            self.assertEqual(database.identity,self.fixture.fixture.db.identity)
            self.assertEqual(WalletStateStore(database).signed_evidence('pay'),self.expected)
            with database._atomic(write=False) as raw:
                self.assertEqual(raw.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)
                self.assertEqual(raw.execute('PRAGMA foreign_keys').fetchone(),(1,))
                self.assertIsNone(raw.execute('PRAGMA foreign_key_check').fetchone())

    def test_v14_migration_preserves_signed_evidence_reservations_and_highwater(self):
        target=self.legacy()
        with sqlite3.connect(target) as raw:
            before=tuple(raw.execute('SELECT * FROM wallet_reservations'))
            raw.execute("UPDATE sqlite_sequence SET seq=100003 WHERE name='wallet_addresses'")
        self.verify(target)
        with sqlite3.connect(target) as raw:
            self.assertEqual(tuple(raw.execute('SELECT * FROM wallet_reservations')),before)
            self.assertEqual(raw.execute("SELECT seq FROM sqlite_sequence WHERE name='wallet_addresses'").fetchone(),(100003,))

    def test_process_termination_and_storage_failure_preserve_original_v14(self):
        code='''
import os,sqlite3,sys
from pathlib import Path
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.errors import MercaturaError
connect=sqlite3.connect
class Connection(sqlite3.Connection):
 def execute(self,sql,*args):
  result=super().execute(sql,*args)
  if sql=='ALTER TABLE wallet_addresses RENAME TO __sdk7_previous_addresses':
   if sys.argv[2]=='interrupt':os._exit(57)
   raise sqlite3.OperationalError('synthetic schema migration storage error')
  return result
def intercepted(*args,**kwargs):kwargs['factory']=Connection;return connect(*args,**kwargs)
sqlite3.connect=intercepted
try:WalletDatabase(Path(sys.argv[1]));sys.exit(3)
except MercaturaError as error:sys.exit(0 if error.sdk_code==9008 else 4)
'''
        for mode in ('interrupt','error'):
            target=self.legacy(mode+'.sqlite')
            result=subprocess.run([sys.executable,'-c',code,str(target),mode],capture_output=True,timeout=30)
            self.assertEqual(result.returncode,57 if mode=='interrupt' else 0)
            with sqlite3.connect(target) as raw:
                self.assertEqual(raw.execute('PRAGMA user_version').fetchone(),(14,))
                self.assertFalse(raw.execute("SELECT 1 FROM sqlite_schema WHERE name='__sdk7_previous_addresses'").fetchone())
            self.verify(target)

    def test_controlled_contention_failure_leaves_migration_retryable(self):
        target=self.legacy()
        with sqlite3.connect(target,isolation_level=None) as holder:
            holder.execute('BEGIN IMMEDIATE')
            try:
                with self.assertRaises(MercaturaError):WalletDatabase(target,busy_timeout_ms=1)
            finally:holder.execute('ROLLBACK')
        self.verify(target)

    def test_sqlite_full_rolls_back_without_losing_submission_evidence(self):
        target=self.legacy();connect=sqlite3.connect;failures=[]
        class Connection(sqlite3.Connection):
            def execute(self,sql,*args):
                try:return super().execute(sql,*args)
                except sqlite3.DatabaseError as error:failures.append(str(error));raise
        def limited(*args,**kwargs):
            kwargs['factory']=Connection;db=connect(*args,**kwargs)
            pages=db.execute('PRAGMA page_count').fetchone()[0]
            db.execute('PRAGMA max_page_count='+str(pages));return db
        with patch('sqlite3.connect',limited):
            with self.assertRaises(MercaturaError):WalletDatabase(target)
        self.assertTrue(any('full' in value for value in failures))
        with sqlite3.connect(target) as raw:self.assertEqual(raw.execute('PRAGMA user_version').fetchone(),(14,))
        self.verify(target)

    def test_configured_migration_deadline_fails_closed_and_is_retryable(self):
        target=self.legacy();connect=sqlite3.connect
        class Connection(sqlite3.Connection):
            def set_progress_handler(self,callback,instructions):
                # Deterministically exercise the production timeout callback.
                return super().set_progress_handler(callback,1 if callback else instructions)
        def intercepted(*args,**kwargs):kwargs['factory']=Connection;return connect(*args,**kwargs)
        with patch('sqlite3.connect',intercepted),patch('mercatura.wallet.independent_store.time.monotonic',side_effect=[0]+[10]*10000):
            with self.assertRaises(MercaturaError):WalletDatabase(target,storage_policy=WalletStoragePolicy(migration_timeout_seconds=1))
        self.verify(target)

    def test_missing_issued_address_sequence_requires_reconciliation(self):
        target=self.legacy()
        with sqlite3.connect(target) as raw:raw.execute("DELETE FROM sqlite_sequence WHERE name='wallet_addresses'")
        with self.assertRaises(MercaturaError):WalletDatabase(target)
        with sqlite3.connect(target) as raw:
            self.assertEqual(raw.execute('PRAGMA user_version').fetchone(),(14,))
            self.assertEqual(raw.execute('SELECT count(*) FROM wallet_signed_evidence').fetchone(),(1,))


if __name__=='__main__':unittest.main()
