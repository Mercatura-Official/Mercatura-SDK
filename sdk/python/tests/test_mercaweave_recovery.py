# SPDX-License-Identifier: MIT
"""Independent issuance/financial evidence and bounded crypto recovery checks."""
from pathlib import Path
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.backup import create_backup,restore_backup
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_recovery import GroupWalletRecovery,group_issuance_digest
from mercatura.wallet.group_psbt import GroupWalletPSBT
from mercatura.wallet.recovery import WalletRecovery
from mercatura.transactions.group_psbt import prepare_group_psbt
from mercatura.transactions.group_authorization import verify_grouped
from mercatura.errors import MercaturaError
import test_mercaweave_signing as signing_fixture


class GroupRecoveryTests(unittest.TestCase):
    def setUp(self):
        self.fixture=signing_fixture.GroupSigningTests();self.fixture.wallet_kind=WalletKind.OFFLINE_SIGNER;self.fixture.setUp()
        f=self.fixture;self.root=Path(f.temp.name);self.digests=[group_issuance_digest(f.groups,group) for group in (f.group,f.change_group)]

    def tearDown(self):self.fixture.tearDown()

    def restore(self):
        f=self.fixture;backup=self.root/'full.mcab';destination=self.root/'restored'
        create_backup(f.wallet,backup,b'backup-password',authorize=True);restore_backup(backup,destination,b'backup-password',f.network,native=f.native,authorize=True)
        wallet=EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),f.native);wallet.unlock(b'backup-password')
        groups=GroupManager(wallet.database,wallet=wallet)
        return wallet,groups,GroupWalletRecovery(groups)

    def attest(self,recovery,groups,digests=None):
        recovery.attest_issuance((),evidence_sha256='a'*64,authorize=True)
        recovery.attest_financial_reconciliation(evidence_sha256='a'*64,no_missing_operation_evidence=True,authorize=True)
        references=groups.page(limit=128)
        for group,digest in zip(references,self.digests if digests is None else digests):recovery.attest_group(group,expected_digest=digest,evidence_sha256='b'*64,authorize=True)
        recovery.attest_namespaces(((0,0,1),(0,1,1)),expected_namespace_count=2,evidence_sha256='b'*64,authorize=True)

    def ready_offline(self,recovery):
        for _ in range(100):
            result=recovery.step()
            if result.phase=='SCANNING_REQUIRED':break
        else:self.fail('bounded recovery did not reach explicit offline boundary')
        result=recovery.authorize_offline_custody(evidence_sha256='c'*64,authorize=True)
        self.assertFalse(result.complete);self.assertEqual(result.phase,'OFFLINE_CUSTODY_READY')

    def test_authenticated_snapshot_alone_cannot_release_group_readiness(self):
        wallet,groups,recovery=self.restore()
        with wallet:
            self.assertEqual(recovery.step().phase,'GROUP_RECONCILIATION_REQUIRED')
            with self.assertRaises(MercaturaError):groups.retire('too-early',groups.page()[0],authorize=True)
            with self.assertRaises(MercaturaError):recovery.authorize_offline_custody(evidence_sha256='c'*64,authorize=True)
            with self.assertRaises(MercaturaError):WalletRecovery(wallet.database,wallet=wallet).step()
            self.attest(recovery,groups);self.ready_offline(recovery)
            self.assertEqual(group_issuance_digest(groups,groups.page()[0]),self.digests[0])

    def test_explicit_foreign_retirement_digest_retains_historical_evidence(self):
        f = self.fixture
        foreign = group_issuance_digest(f.groups, f.group, format="typescript-v1")
        self.assertNotEqual(foreign, self.digests[0])
        self.assertEqual(group_issuance_digest(f.groups, f.group, format="python-v1"), self.digests[0])
        wallet, groups, recovery = self.restore()
        with wallet:
            group, change = groups.page(limit=128)
            options = dict(expected_digest=foreign, evidence_sha256="b"*64, authorize=True)
            with self.assertRaises(MercaturaError):
                recovery.attest_group(group, **options)
            with self.assertRaises(MercaturaError):
                recovery.attest_group(group, format="unknown", **options)
            recovery.attest_group(group, format="typescript-v1", **options)
            with wallet.database._atomic(write=False) as db:
                from mercatura.wallet.sync import _checkpoint
                _, token, _, _, _ = recovery._names(db)
                proof = _checkpoint(db, "__sdk7_gd:" + token + f":{group.record.sequence:016x}:typescript-v1")
                self.assertEqual(proof["source_digest"], foreign)
                self.assertEqual(proof["canonical_digest"], self.digests[0])
            recovery.attest_issuance((), evidence_sha256='a'*64, authorize=True)
            recovery.attest_financial_reconciliation(evidence_sha256='a'*64,
                                                      no_missing_operation_evidence=True, authorize=True)
            recovery.attest_group(change, expected_digest=self.digests[1], evidence_sha256='b'*64, authorize=True)
            recovery.attest_namespaces(((0,0,1),(0,1,1)),expected_namespace_count=2,evidence_sha256='b'*64,authorize=True)
            self.ready_offline(recovery)

    def test_stale_distribution_digest_fails_until_exact_history_is_restored(self):
        wallet,groups,recovery=self.restore();f=self.fixture
        with wallet:
            issued=GroupAddressManager(f.groups).allocate('after-backup',f.group,authorize=True)
            fresh=group_issuance_digest(f.groups,f.group);restored=groups.page()[0]
            with self.assertRaises(MercaturaError):recovery.attest_group(restored,expected_digest=fresh,evidence_sha256='b'*64,authorize=True)
            recovery.restore_distribution(((restored,'after-backup',issued.position),),evidence_sha256='b'*64,authorize=True)
            self.assertEqual(group_issuance_digest(groups,restored),fresh)
            self.attest(recovery,groups,digests=(fresh,self.digests[1]));self.ready_offline(recovery)
            address=GroupAddressManager(groups).allocate('next',restored,authorize=True)
            self.assertEqual(address.position,issued.position+1)
            self.assertFalse(recovery.step().complete)

    def test_independent_namespace_highwater_cannot_be_silently_rolled_back(self):
        wallet,groups,recovery=self.restore()
        with wallet:
            with self.assertRaises(MercaturaError):recovery.attest_namespaces(((0,0,2),),expected_namespace_count=2,evidence_sha256='b'*64,authorize=True)
            with self.assertRaises(MercaturaError):recovery.attest_namespaces(((0,0,0),),expected_namespace_count=2,evidence_sha256='b'*64,authorize=True)
            self.attest(recovery,groups)
            with self.assertRaises(MercaturaError):
                with wallet.database._atomic() as db:db.execute('UPDATE wallet_group_counters SET next_group=0 WHERE account=0 AND purpose=0')
            with wallet.database._atomic() as db:db.execute('UPDATE wallet_group_counters SET next_group=2 WHERE account=0 AND purpose=0')
            with self.assertRaises(MercaturaError):
                for _ in range(20):recovery.step()

    def test_stale_retirement_restores_original_operation_without_issuing_or_losing_custody(self):
        wallet,groups,recovery=self.restore();f=self.fixture
        with wallet:
            restored=groups.page()[0];f.groups.retire('original-retirement',f.group,authorize=True)
            fresh=group_issuance_digest(f.groups,f.group)
            with self.assertRaises(MercaturaError):recovery.attest_group(restored,expected_digest=fresh,evidence_sha256='b'*64,authorize=True)
            with self.assertRaises(MercaturaError):recovery.restore_retirement('original-retirement',restored,evidence_sha256='b'*64)
            recovery.restore_retirement('original-retirement',restored,evidence_sha256='b'*64,authorize=True)
            recovery.restore_retirement('original-retirement',restored,evidence_sha256='b'*64,authorize=True)
            self.attest(recovery,groups,digests=(fresh,self.digests[1]))
            with self.assertRaises(MercaturaError):recovery.restore_retirement('late-retirement',groups.page()[1],evidence_sha256='b'*64,authorize=True)
            self.ready_offline(recovery)
            self.assertTrue(groups.inspect(restored).record.retired)
            self.assertEqual(group_issuance_digest(groups,restored),fresh)
            with self.assertRaises(MercaturaError):GroupAddressManager(groups).allocate('unsafe-reissue',restored,authorize=True)
            with wallet.database._atomic(write=False) as db:self.assertEqual(db.execute("SELECT count(*) FROM wallet_group_actions WHERE operation='original-retirement'").fetchone()[0],1)

    def test_watch_only_recovery_then_offline_handoff_never_acquires_private_authority(self):
        f=self.fixture;records=f.groups.public_records(authorize=True);certificate,_=f.groups.monitoring_certificate(records,authorize=True)
        with f.native.public_key(certificate.public_key) as public:trusted=public.standard_commitment()
        with WalletSession.create(WalletKind.WATCH_ONLY,f.network) as session,WalletDatabase(self.root/'watch.sqlite',identity=session.identity) as database:
            groups=GroupManager(database,native=f.native);groups.trust_monitoring_signer('pin',trusted,evidence_sha256='d'*64,authorize=True)
            imported=groups.import_records('monitoring',records.encode(),certificate=certificate,authorize=True);recovery=GroupWalletRecovery(groups)
            change_group=next(group for group in imported if group.record.purpose==1)
            recovery.restore_distribution(((change_group,'change-0',0),),evidence_sha256='b'*64,authorize=True)
            self.attest(recovery,groups);self.ready_offline(recovery)
            prepared=f.preview.prepared;parents=tuple(bytes.fromhex(f.provider.transactions[item.outpoint.txid].raw) for item in prepared.transaction.inputs)
            psbt=prepare_group_psbt(bytes.fromhex(prepared.transaction.raw),parents,members=tuple(member for group in prepared.groups for member in group.members))
            online=GroupWalletPSBT(groups,candidate_height=201);offline=GroupWalletPSBT(f.groups,candidate_height=201)
            options=dict(change_indexes=(prepared.change_index,),limits=f.preview.limits,authorize=True)
            ticket=online.approve('online',psbt,f.preview.recipients,**options);exported=online.export(ticket,authorize=True)
            with self.assertRaises(MercaturaError):online.sign(ticket,authorize=True)
            approval=offline.approve('offline',exported,f.preview.recipients,**options);signed=offline.sign(approval,authorize=True)
            raw=online.accept(ticket,signed,native=f.native,authorize=True)
            self.assertTrue(verify_grouped(f.native,prepared,raw));self.assertFalse(session.readiness.private_key_loaded)
            with database._atomic(write=False) as db:self.assertIsNone(db.execute('SELECT 1 FROM encrypted_vault').fetchone())
            create_backup(database,self.root/'watch.mcab',b'watch-backup-password',native=f.native,authorize=True)
        restored=restore_backup(self.root/'watch.mcab',self.root/'watch-restored',b'watch-backup-password',f.network,native=f.native,authorize=True)
        with WalletDatabase(restored/'wallet.sqlite') as database:
            groups=GroupManager(database,native=f.native)
            self.assertEqual(tuple(group.record.public_key for group in groups.page()),tuple(group.record.public_key for group in f.groups.page()))
            self.assertEqual(GroupWalletRecovery(groups).step().phase,'GROUP_RECONCILIATION_REQUIRED')
            with database._atomic(write=False) as db:self.assertIsNone(db.execute('SELECT 1 FROM encrypted_vault').fetchone())

    def test_master_seed_and_exact_portable_group_records_restore_independent_custody(self):
        from mercatura.wallet.recovery import export_seed_record,restore_portable
        f=self.fixture;records=f.groups.public_records(authorize=True)
        export_seed_record(f.wallet,self.root/'master.pqseed',authorize=True)
        destination=restore_portable(self.root/'master.pqseed',self.root/'portable',b'portable-password',f.network,native=f.native,format=1,kind=WalletKind.OFFLINE_SIGNER,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),f.native) as wallet:
            wallet.unlock(b'portable-password');groups=GroupManager(wallet.database,wallet=wallet)
            imported=groups.restore_groups('portable-groups',records.encode(),authorize=True);recovery=GroupWalletRecovery(groups)
            change=next(group for group in imported if group.record.purpose==1)
            recovery.restore_distribution(((change,'change-0',0),),evidence_sha256='b'*64,authorize=True)
            self.attest(recovery,groups);self.ready_offline(recovery)
            self.assertEqual(tuple(group.record.public_key for group in imported),tuple(group.record.public_key for group in f.groups.page()))
            self.assertFalse(groups.capabilities()['group_recovery_complete'])
            self.assertEqual(GroupAddressManager(groups).allocate('next',change,authorize=True).position,1)

    def test_process_termination_preserves_bounded_group_verification_cursor(self):
        import os,subprocess,sys
        wallet,groups,recovery=self.restore();path=self.root/'restored/wallet.sqlite'
        self.attest(recovery,groups);wallet.close()
        program='''import os,sys
from mercatura.crypto import NativeLibrary
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_recovery import GroupWalletRecovery
wallet=EncryptedWallet(WalletDatabase(sys.argv[1]),NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']))
wallet.unlock(b'backup-password')
assert GroupWalletRecovery(GroupManager(wallet.database,wallet=wallet)).step().phase=='VERIFYING_GROUP_CUSTODY'
os._exit(74)
'''
        result=subprocess.run([sys.executable,'-c',program,str(path)],capture_output=True,timeout=60)
        self.assertEqual(result.returncode,74,result.stderr.decode()[-300:])
        with EncryptedWallet(WalletDatabase(path),self.fixture.native) as reopened:
            reopened.unlock(b'backup-password');groups=GroupManager(reopened.database,wallet=reopened)
            self.ready_offline(GroupWalletRecovery(groups))
            self.assertEqual(group_issuance_digest(groups,groups.page()[0]),self.digests[0])


if __name__=='__main__':unittest.main()
