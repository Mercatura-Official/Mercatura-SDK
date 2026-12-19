# SPDX-License-Identifier: MIT
"""Public container/native cryptographic cases; offline lifecycle qualified separately."""
import unittest
import os,sys,subprocess
from pathlib import Path
from unittest.mock import patch
from mercatura.crypto.native import SecretKey
from mercatura.wallet.independent import WalletKind
from mercatura.wallet.independent import WalletSession
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_psbt import GroupWalletPSBT
from mercatura.errors import ResourceError
from mercatura.transactions.group_psbt import GroupPSBT,prepare_group_psbt,NONCE,REFERENCE,GROUP_PUBLIC_KEY,GROUP_SIGNATURE
from mercatura.transactions.mercaweave import group_manifest
from mercatura.transactions.group_authorization import GROUP_CONTEXT,grouped_digests,verify_grouped
from mercatura.transactions.models import compact,vector
from mercatura.errors import MercaturaError
import test_mercaweave_signing as signing_fixture


class GroupPSBTTests(unittest.TestCase):
    def setUp(self):
        self.fixture=signing_fixture.GroupSigningTests();self.fixture.setUp();f=self.fixture
        self.prepared=f.preview.prepared
        parents=tuple(bytes.fromhex(f.provider.transactions[item.outpoint.txid].raw) for item in self.prepared.transaction.inputs)
        members=tuple(member for group in self.prepared.groups for member in group.members)
        self.psbt=prepare_group_psbt(bytes.fromhex(self.prepared.transaction.raw),parents,members=members)

    def tearDown(self):self.fixture.tearDown()

    def sign(self):
        f=self.fixture;inspection=self.psbt.inspect(f.native,f.network,candidate_height=201);digests=grouped_digests(f.native,inspection.prepared)
        maps=[dict(entries) for entries in self.psbt.input_maps]
        with f.wallet._custody():
            for group,digest in zip(inspection.prepared.groups,digests.authorization):
                with f.signer._owned_group(f.group.record_id) as (secret,public):maps[group.anchor][GROUP_SIGNATURE]=secret.sign(digest,context=GROUP_CONTEXT)
        return GroupPSBT(self.psbt.global_map,tuple(tuple(sorted(values.items())) for values in maps),self.psbt.output_maps)

    def test_public_roundtrip_exact_metadata_and_partial_inspection(self):
        parsed=GroupPSBT.parse(self.psbt.encode());self.assertIs(type(parsed),GroupPSBT)
        first,second=map(dict,parsed.input_maps)
        self.assertEqual(len(first[NONCE]),32);self.assertEqual(len(first[GROUP_PUBLIC_KEY]),1952)
        self.assertEqual(second[REFERENCE],bytes(4));self.assertNotIn(GROUP_PUBLIC_KEY,second)
        inspection=parsed.inspect(self.fixture.native,self.fixture.network,candidate_height=201)
        self.assertEqual(inspection.complete,(False,False));self.assertEqual(group_manifest(inspection.prepared.groups),group_manifest(self.prepared.groups))
        with self.assertRaises(MercaturaError):parsed.finalize(self.fixture.native,self.fixture.network,limits=self.fixture.preview.limits,candidate_height=201)

    def test_complete_native_signatures_and_final_witness_consistency(self):
        signed=self.sign();inspection=signed.inspect(self.fixture.native,self.fixture.network,candidate_height=201)
        self.assertEqual(inspection.complete,(True,True))
        raw=signed.finalize(self.fixture.native,self.fixture.network,limits=self.fixture.preview.limits,candidate_height=201)
        self.assertTrue(verify_grouped(self.fixture.native,inspection.prepared,raw))
        maps=[]
        for entries,witness in zip(signed.input_maps,inspection.witnesses):
            values=dict(entries);values[b'\x08']=compact(len(witness))+b''.join(vector(part) for part in witness);maps.append(tuple(sorted(values.items())))
        finalized=GroupPSBT(signed.global_map,tuple(maps),signed.output_maps)
        self.assertEqual(finalized.finalize(self.fixture.native,self.fixture.network,limits=self.fixture.preview.limits,candidate_height=201),raw)

    def test_bad_supplied_signature_and_conflicting_merge_are_rejected(self):
        signed=self.sign();maps=[dict(entries) for entries in signed.input_maps];maps[0][GROUP_SIGNATURE]=bytes(3309)
        invalid=GroupPSBT(signed.global_map,tuple(tuple(sorted(values.items())) for values in maps),signed.output_maps)
        with self.assertRaises(MercaturaError):invalid.inspect(self.fixture.native,self.fixture.network,candidate_height=201)
        with self.assertRaises(MercaturaError):signed.merge(invalid)
        values=dict(self.psbt.input_maps[0]);values[b'\x80fixture']=b'public'
        other=GroupPSBT(self.psbt.global_map,(tuple(sorted(values.items())),self.psbt.input_maps[1]),self.psbt.output_maps)
        merged=other.merge(signed);self.assertIs(type(merged),GroupPSBT)
        self.assertEqual(dict(merged.input_maps[0])[b'\x80fixture'],b'public')

    def test_namespace_lengths_refs_placement_and_utxo_mismatch_fail_closed(self):
        for key,value in ((NONCE,bytes(31)),(REFERENCE,(1).to_bytes(4,'little')),(GROUP_PUBLIC_KEY,bytes(1951))):
            maps=[dict(entries) for entries in self.psbt.input_maps];maps[0][key]=value
            with self.assertRaises(MercaturaError):GroupPSBT(self.psbt.global_map,tuple(tuple(sorted(values.items())) for values in maps),self.psbt.output_maps)
        with self.assertRaises(MercaturaError):GroupPSBT(self.psbt.global_map+((NONCE,bytes(32)),),self.psbt.input_maps,self.psbt.output_maps)
        maps=[dict(entries) for entries in self.psbt.input_maps];maps[0][b'\x01']=(1).to_bytes(8,'little')+vector(self.prepared.spent_outputs[0].script)
        with self.assertRaises(MercaturaError):GroupPSBT(self.psbt.global_map,tuple(tuple(sorted(values.items())) for values in maps),self.psbt.output_maps)

    def test_unknown_field_budget_is_per_map_not_lifetime_storage(self):
        values=dict(self.psbt.input_maps[0]);values.update({b'\x80'+index.to_bytes(2,'little'):b'v' for index in range(256)})
        with self.assertRaises(MercaturaError):GroupPSBT(self.psbt.global_map,(tuple(sorted(values.items())),self.psbt.input_maps[1]),self.psbt.output_maps)


class GroupOfflineControllerTests(unittest.TestCase):
    def setUp(self):
        self.fixture=signing_fixture.GroupSigningTests();self.fixture.wallet_kind=WalletKind.OFFLINE_SIGNER;self.fixture.setUp();f=self.fixture
        prepared=f.preview.prepared
        parents=tuple(bytes.fromhex(f.provider.transactions[item.outpoint.txid].raw) for item in prepared.transaction.inputs)
        self.psbt=prepare_group_psbt(bytes.fromhex(prepared.transaction.raw),parents,members=tuple(member for group in prepared.groups for member in group.members))
        self.controller=GroupWalletPSBT(f.groups,candidate_height=201)

    def tearDown(self):self.fixture.tearDown()

    def approve(self):
        f=self.fixture
        return self.controller.approve('offline',self.psbt,f.preview.recipients,change_indexes=(f.preview.prepared.change_index,),limits=f.preview.limits,authorize=True)

    def test_offline_role_signs_without_provider_and_retains_original_evidence(self):
        ticket=self.approve();f=self.fixture
        with patch.object(type(f.provider),'status',side_effect=AssertionError('offline signer contacted provider')):signed=self.controller.sign(ticket,authorize=True)
        raw=signed.finalize(f.native,f.network,limits=f.preview.limits,candidate_height=201)
        self.assertTrue(verify_grouped(f.native,f.preview.prepared,raw));self.assertEqual(f.store.signed_evidence('offline')[1],raw)
        f.wallet.lock();self.assertEqual(self.controller.result(ticket).encode(),signed.encode())
        with self.assertRaises(MercaturaError):self.controller.sign(ticket,authorize=True)

    def test_context_change_and_exported_claim_prevent_local_resigning(self):
        ticket=self.approve();wrong=GroupWalletPSBT(self.fixture.groups,candidate_height=202)
        with self.assertRaises(MercaturaError):wrong.result(ticket)
        exported=self.controller.export(ticket,authorize=True);self.assertEqual(exported.encode(),self.psbt.encode())
        with self.assertRaises(MercaturaError):self.controller.sign(ticket,authorize=True)
        with self.assertRaises(MercaturaError):self.controller.cancel_unsigned(ticket,authorize=True)

    def test_failure_after_sign_started_retains_reservations_without_partial_financial_evidence(self):
        ticket=self.approve()
        with patch.object(SecretKey,'sign',side_effect=ResourceError(9008)):
            with self.assertRaises(MercaturaError):self.controller.sign(ticket,authorize=True)
        self.assertEqual(self.fixture.store.operation('offline').state,'EXTERNAL_SIGNING');self.assertIsNone(self.fixture.store.signed_evidence('offline'))
        with self.assertRaises(MercaturaError):self.controller.sign(ticket,authorize=True)
        with self.assertRaises(MercaturaError):self.controller.cancel_unsigned(ticket,authorize=True)

    def test_actual_process_exit_after_export_preserves_original_and_hold(self):
        import mercatura
        ticket=self.approve();package_root=str(Path(mercatura.__file__).resolve().parent.parent)
        code='''
import sys,os
sys.path.insert(0,sys.argv[5])
from mercatura.crypto import NativeLibrary
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_psbt import GroupWalletPSBT
from mercatura.wallet.psbt import PSBTApproval
wallet=EncryptedWallet(WalletDatabase(sys.argv[1]),NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']))
controller=GroupWalletPSBT(GroupManager(wallet.database,wallet=wallet),candidate_height=201)
controller.export(PSBTApproval(*sys.argv[2:5]),authorize=True)
os._exit(73)
'''
        result=subprocess.run([sys.executable,'-I','-c',code,str(Path(self.fixture.temp.name)/'wallet.sqlite'),ticket.operation,ticket.claim,ticket.unsigned_txid,package_root],capture_output=True,timeout=20)
        self.assertEqual(result.returncode,73);self.assertEqual(self.controller.result(ticket).encode(),self.psbt.encode())
        self.assertEqual(self.fixture.store.operation('offline').state,'EXTERNAL_SIGNING')
        with self.assertRaises(MercaturaError):self.controller.cancel_unsigned(ticket,authorize=True)

    def test_watch_only_import_cannot_bypass_pending_group_recovery(self):
        f=self.fixture;records=f.groups.public_records(authorize=True);certificate,_=f.groups.monitoring_certificate(records,authorize=True)
        with f.native.public_key(certificate.public_key) as public:trusted=public.standard_commitment()
        path=Path(f.temp.name)/'watch.sqlite'
        with WalletSession.create(WalletKind.WATCH_ONLY,f.network) as session,WalletDatabase(path,identity=session.identity) as database:
            groups=GroupManager(database,native=f.native);groups.trust_monitoring_signer('pin',trusted,evidence_sha256='a'*64,authorize=True)
            groups.import_records('records',records.encode(),certificate=certificate,authorize=True)
            controller=GroupWalletPSBT(groups,candidate_height=201)
            with self.assertRaises(MercaturaError) as caught:controller.approve('watch-held',self.psbt,f.preview.recipients,change_indexes=(f.preview.prepared.change_index,),limits=f.preview.limits,authorize=True)
            self.assertEqual(caught.exception.sdk_code,6007)


if __name__=='__main__':unittest.main()
