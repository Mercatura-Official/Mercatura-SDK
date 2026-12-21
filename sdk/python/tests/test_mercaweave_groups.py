# SPDX-License-Identifier: MIT
from concurrent.futures import ThreadPoolExecutor
from dataclasses import replace
from pathlib import Path
import os,tempfile,unittest
from unittest.mock import patch
from mercatura.crypto import NativeLibrary
from mercatura.errors import MercaturaError
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.group_records import GroupRecords,GroupEntry
from mercatura.wallet.groups import GroupManager,GroupPolicy
from mercatura.wallet.recovery import WalletRecovery


class GroupLifecycleTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.root=Path(self.temp.name);self.network=network_parameters('regtest')
        self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
        self.wallet=EncryptedWallet.create(self.root/'wallet.sqlite',self.network,b'fixture-password',native=self.native)
        self.wallet.unlock(b'fixture-password');self.manager=GroupManager(self.wallet.database,wallet=self.wallet)

    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def test_native_creation_all_purposes_idempotence_and_retirement(self):
        groups=[self.manager.create('group'+str(p),purpose=p,authorize=True) for p in range(3)]
        self.assertEqual(self.manager.create('group0',authorize=True),groups[0])
        self.assertEqual(len({g.record.public_key for g in groups}),3)
        self.assertEqual(len(self.manager.store.members(groups[0].record_id)),64)
        renamed=self.manager.label('label',groups[0],'fixture label',authorize=True)
        retired=self.manager.retire('retire',renamed,authorize=True)
        self.assertEqual(self.manager.inspect(groups[0]),retired)
        self.assertEqual(len(self.manager.page()),3);self.assertEqual(len(self.manager.page(active_only=True)),2)
        self.assertEqual(self.manager.create('next',authorize=True).record.group_index,1)
        with self.assertRaises(MercaturaError):self.manager.create('group0',purpose=1,authorize=True)
        with self.assertRaises(MercaturaError):self.manager.store.issue('new-retired',retired.record_id)

    def test_authorization_lock_and_wallet_substitution(self):
        with self.assertRaises(MercaturaError):self.manager.create('unauthorized')
        group=self.manager.create('group',authorize=True);self.wallet.lock()
        with self.assertRaises(MercaturaError):self.manager.create('locked',authorize=True)
        with self.assertRaises(MercaturaError):self.manager.inspect(replace(group,wallet_id='a'*36))
        with self.assertRaises(MercaturaError):GroupManager(self.wallet.database,wallet=self.wallet,native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']))

    def test_concurrent_private_creations_never_reuse_group_positions(self):
        with ThreadPoolExecutor(max_workers=4) as workers:
            groups=list(workers.map(lambda i:self.manager.create('group'+str(i),authorize=True),range(4)))
        self.assertEqual(sorted(g.record.group_index for g in groups),[0,1,2,3])
        self.assertEqual(len({row[7] for group in groups for row in self.manager.store.members(group.record_id)}),256)

    def test_export_orders_groups_completed_out_of_order(self):
        with patch.object(self.manager.store, "finish", side_effect=RuntimeError("interrupted group")):
            with self.assertRaisesRegex(RuntimeError, "interrupted group"):
                self.manager.create("first", authorize=True)
        second = self.manager.create("second", authorize=True)
        self.assertEqual(second.record.group_index, 1)
        with self.assertRaises(MercaturaError):
            self.manager.public_records(authorize=True)

        first = self.manager.create("first", authorize=True)
        self.assertEqual(first.record.group_index, 0)
        records = self.manager.public_records(authorize=True)
        self.assertEqual([(r.group, r.position) for r in records.entries],
                         [(group, position) for group in range(2) for position in range(64)])
        self.assertEqual(GroupRecords.parse(records.encode(), self.network), records)
        self.assertEqual(self.manager.public_records(authorize=True).encode(), records.encode())
        records.verify_public(self.native)
        with self.wallet._custody(), self.wallet.session._private_material() as master:
            records.verify_private(master)

    def test_private_import_retains_recovery_hold_and_immutable_operation(self):
        group=self.manager.create('group',authorize=True);records=self.manager.public_records(authorize=True)
        imported=self.manager.import_records('restore',records.encode(),authorize=True)
        self.assertEqual(imported[0],group)
        self.assertEqual(self.manager.restore_groups('restore',records.encode(),authorize=True),imported)
        with self.assertRaises(MercaturaError):self.manager.create('must-stay-held',authorize=True)
        with self.assertRaises(MercaturaError):self.manager.import_records('restore',records.encode()[:-1]+bytes([records.encode()[-1]^1]),authorize=True)

    def test_private_import_can_resume_after_local_interruption(self):
        with self.wallet._custody(),self.wallet.session._private_material() as master:
            secret,public=master.derive_mercaweave(self.network.genesis_bytes,0,0,0)
            with secret,public:entries=tuple(GroupEntry(0,0,0,i,public.export(),master.address_nonce(self.network.genesis_bytes,0,0,0,i)) for i in range(64))
            records=GroupRecords(self.network,entries,bytes(48));records=replace(records,mac=master.group_records_mac(self.network.genesis_bytes,records.metadata))
        with patch.object(self.manager.store,'finish',side_effect=RuntimeError('synthetic interruption')):
            with self.assertRaises(RuntimeError):self.manager.import_records('restore',records.encode(),authorize=True)
        self.assertEqual(self.manager.store.next_group(0,0),1)
        result=self.manager.import_records('restore',records.encode(),authorize=True)
        self.assertEqual(len(result),1);self.assertEqual(result[0].record.state,'READY')
        self.assertEqual(self.manager.store.next_group(0,0),1)

    def test_watch_monitoring_requires_independent_pin_and_never_grants_private_authority(self):
        self.manager.create('group',authorize=True);records=self.manager.public_records(authorize=True)
        certificate,locator=self.manager.monitoring_certificate(records,authorize=True)
        key=self.wallet.database.key_record('mw.monitoring-signer.v1');trusted=bytes.fromhex(key[9])
        self.assertEqual(locator,(key[4],key[5],key[6]))
        with WalletSession.create(WalletKind.WATCH_ONLY,self.network) as session,WalletDatabase(self.root/'watch.sqlite',identity=session.identity) as database:
            watch=GroupManager(database,native=self.native)
            with self.assertRaises(MercaturaError):watch.import_records('untrusted',records.encode(),certificate=certificate,authorize=True)
            watch.trust_monitoring_signer('pin',trusted,evidence_sha256='a'*64,authorize=True)
            result=watch.import_records('import',records.encode(),certificate=certificate,authorize=True)
            self.assertEqual(len(result),1);self.assertFalse(watch.capabilities()['private_custody'])
            with database._atomic(write=False) as raw:
                self.assertEqual(raw.execute('SELECT certificate,trusted_commitment FROM wallet_group_proofs WHERE operation=?',('import',)).fetchone(),(certificate.encode(),trusted))
            self.assertEqual(watch.restore_groups('import',records.encode(),certificate=certificate,authorize=True),result)
            with self.assertRaises(MercaturaError):watch.create('private',authorize=True)
            with self.assertRaises(MercaturaError):WalletRecovery(database).step()
            with self.assertRaises(MercaturaError):watch.store.issue('held',result[0].record_id)

    def test_offline_role_creates_groups_without_provider_or_node(self):
        with EncryptedWallet.create(self.root/'offline.sqlite',self.network,b'fixture-password',native=self.native,kind=WalletKind.OFFLINE_SIGNER) as wallet:
            wallet.unlock(b'fixture-password');manager=GroupManager(wallet.database,wallet=wallet)
            self.assertEqual(manager.create('offline',authorize=True).record.state,'READY')
        with self.assertRaises(MercaturaError):GroupPolicy(maximum_import_groups=0)
        with self.assertRaises(MercaturaError):GroupPolicy(maximum_import_records=4097)

    def test_trust_rotation_requires_explicit_previous_pin(self):
        with WalletSession.create(WalletKind.WATCH_ONLY,self.network) as session,WalletDatabase(self.root/'watch.sqlite',identity=session.identity) as database:
            watch=GroupManager(database,native=self.native);first=bytes([1])*32;second=bytes([2])*32
            watch.trust_monitoring_signer('first',first,evidence_sha256='a'*64,authorize=True)
            with self.assertRaises(MercaturaError):watch.trust_monitoring_signer('second',second,evidence_sha256='b'*64,authorize=True)
            watch.trust_monitoring_signer('second',second,evidence_sha256='b'*64,replace_current=first,authorize=True)
            with self.assertRaises(MercaturaError):watch.trust_monitoring_signer('second',first,evidence_sha256='c'*64,authorize=True)

    def test_core_role_delegates_qualified_wallet_and_pins_endpoint_wallet(self):
        from mercatura.wallet import WalletClient
        from mercatura.rpc import RPCClient,Endpoint,Credentials,StaticCredentials
        from mercatura.transactions.journal import SubmissionJournal
        from mercatura.addresses import Address
        with SubmissionJournal(self.root/'journal.sqlite') as journal,WalletSession.create(WalletKind.RPC_BACKED,self.network) as session,WalletDatabase(self.root/'core.sqlite',identity=session.identity) as database:
            root=RPCClient(Endpoint(self.network),StaticCredentials(Credentials('synthetic','synthetic')))
            first=WalletClient(root.for_wallet('first'),journal);second=WalletClient(root.for_wallet('second'),journal)
            manager=GroupManager(database,core_wallet=first);address=Address(self.network,3,bytes(32))
            with patch.object(WalletClient,'receive',return_value=address) as receive:
                self.assertEqual(manager.receive_core('receive',authorize=True),address)
                self.assertTrue(receive.call_args.kwargs['mercaweave'])
                with self.assertRaises(MercaturaError):GroupManager(database,core_wallet=second).receive_core('other',authorize=True)
            self.assertTrue(manager.capabilities()['core_receive']);self.assertFalse(manager.capabilities()['independent_creation'])
            with self.assertRaises(MercaturaError):manager.page()

    def test_record_export_drives_bounded_membership_without_historical_sort(self):
        self.manager.create('group',authorize=True)
        with self.wallet.database._atomic(write=False) as db:
            plan=' '.join(str(row) for row in db.execute('EXPLAIN QUERY PLAN SELECT g.public_key,m.nonce FROM wallet_group_members m CROSS JOIN wallet_groups g WHERE g.sequence=m.group_sequence ORDER BY m.address_sequence LIMIT 4097'))
        self.assertNotIn('TEMP B-TREE',plan)
        self.assertEqual(len(self.manager.public_records(authorize=True).entries),64)

    def test_corrupt_completed_import_cursor_cannot_report_success(self):
        import hashlib
        from mercatura.wallet.sync import _checkpoint,_save
        self.manager.create('group',authorize=True);records=self.manager.public_records(authorize=True)
        self.manager.import_records('import',records.encode(),authorize=True)
        name='__sdk7_group_import_'+hashlib.sha256(b'import').hexdigest()
        with self.wallet.database._atomic() as db:
            work=_checkpoint(db,name);work['after']=0;_save(db,name,work,True)
        with self.assertRaises(MercaturaError):self.manager.import_records('import',records.encode(),authorize=True)

    def test_schema15_upgrade_preserves_existing_group_ownership(self):
        from wallet_migration_fixture import legacy_snapshot
        group=self.manager.create('group',authorize=True);members=self.manager.store.members(group.record_id)
        target=self.root/'schema15.sqlite';legacy_snapshot(self.wallet.database,target,15)
        with WalletDatabase(target) as database:
            from mercatura.wallet.group_storage import GroupStore
            store=GroupStore(database)
            self.assertEqual(store.lookup(group.record_id),group.record)
            self.assertEqual(store.members(group.record_id),members)
            with database._atomic(write=False) as raw:self.assertEqual(raw.execute('SELECT count(*) FROM wallet_group_proofs').fetchone(),(0,))

    def test_import_retains_actual_authentication_artifact_and_permanent_links(self):
        group=self.manager.create('group',authorize=True);records=self.manager.public_records(authorize=True)
        self.manager.import_records('import',records.encode(),authorize=True)
        with self.wallet.database._atomic(write=False) as db:
            row=db.execute('SELECT records,certificate,authentication FROM wallet_group_proofs WHERE operation=?',('import',)).fetchone()
            self.assertEqual(row,(records.encode(),None,'PRIVATE_DERIVATION'))
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_group_proof_links WHERE group_sequence=?',(group.record.sequence,)).fetchone(),(1,))
        import sqlite3
        with sqlite3.connect(self.root/'wallet.sqlite') as raw:
            with self.assertRaises(sqlite3.IntegrityError):raw.execute('DELETE FROM wallet_group_proofs')
            raw.rollback()

    def test_interrupted_schema15_upgrade_recovers_original_group_records(self):
        import sqlite3,subprocess,sys
        from wallet_migration_fixture import legacy_snapshot
        group=self.manager.create('group',authorize=True);target=self.root/'legacy15.sqlite'
        legacy_snapshot(self.wallet.database,target,15)
        program='''
import os,sqlite3,sys
from pathlib import Path
from mercatura.wallet.independent_store import WalletDatabase
connect=sqlite3.connect
class Connection(sqlite3.Connection):
 def execute(self,sql,*args):
  result=super().execute(sql,*args)
  if sql.startswith('CREATE TABLE wallet_group_proofs '):os._exit(58)
  return result
def intercepted(*args,**kwargs):kwargs['factory']=Connection;return connect(*args,**kwargs)
sqlite3.connect=intercepted
WalletDatabase(Path(sys.argv[1]))
'''
        result=subprocess.run([sys.executable,'-c',program,str(target)],capture_output=True,timeout=30)
        self.assertEqual(result.returncode,58)
        with sqlite3.connect(target) as raw:self.assertEqual(raw.execute('PRAGMA user_version').fetchone(),(15,))
        with WalletDatabase(target) as database:
            from mercatura.wallet.group_storage import GroupStore
            self.assertEqual(GroupStore(database).lookup(group.record_id),group.record)


if __name__=='__main__':unittest.main()
