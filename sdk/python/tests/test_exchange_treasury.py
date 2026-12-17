# SPDX-License-Identifier: MIT
from pathlib import Path
import tempfile
import json
import unittest
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.errors import FinancialSafetyError,ResourceError,ValidationError,ProtocolError
from mercatura.exchange import SQLiteExchangeStore,SourceReconciliation
from mercatura.exchange.treasury import OfflineCustodyManifest,ConfiguredOfflineVerifier,TreasuryEnvelope,LiquidityPolicy
from mercatura.network import network_parameters
from mercatura.rpc.models import freeze
import test_exchange_accounting as fixtures
from test_exchange_storage import historical_fixture
from mercatura.exchange.store import SCHEMA_VERSION
from mercatura.exchange.models import OperationClaim
from mercatura.exchange.reconciliation import contribution


class TreasuryTests(unittest.TestCase):
    def manifest(self,index=7):
        n=network_parameters('regtest');a=Address(n,2,bytes([index])*32);b=Address(n,3,bytes([index+1])*32)
        return OfflineCustodyManifest('custody',a,(a,b),'a'*64,'restore-test','b'*64,10)
    def prepare(self,store):
        fixtures.ExchangeAccountingTests().prepare(store)
        manifest=self.manifest()
        verifier=ConfiguredOfflineVerifier(manifest.digest,operator_id='custody-operator',recovery_test_id='restore-test',assert_offline_isolation_verified=True)
        store.bind_custody_profile('exchange',manifest.to_dict(),verifier.verify(manifest))
        return manifest
    def approved(self,manifest,direction='HOT_TO_COLD'):
        destination=manifest.addresses[1]
        return dict(purpose='TREASURY_OUT' if direction=='HOT_TO_COLD' else 'TREASURY_IN',direction=direction,
            custody_id=manifest.custody_id,manifest_digest=manifest.digest,genesis=destination.network.genesis_hash,
            node='node',wallet_alias='deposit',destination=destination.text,script=destination.script_pub_key.hex(),units=100,maximum_network_fee=20,customer_charge=0)
    def test_pinned_external_evidence_required_and_no_label_only_proof(self):
        manifest=self.manifest()
        with self.assertRaises(FinancialSafetyError):ConfiguredOfflineVerifier(manifest.digest,operator_id='operator',recovery_test_id='restore-test')
        verifier=ConfiguredOfflineVerifier(manifest.digest,operator_id='operator',recovery_test_id='restore-test',assert_offline_isolation_verified=True)
        self.assertFalse(verifier.verify(manifest)['physical_isolation_proven_by_sdk'])
        with self.assertRaises(FinancialSafetyError):verifier.verify(self.manifest(9))
        with self.assertRaises(ValidationError):LiquidityPolicy(Amount(200),Amount(100),Amount(300))
    def test_public_envelope_roundtrip_rejects_duplicates_floats_and_mutation(self):
        envelope=TreasuryEnvelope(freeze(dict(scope=dict(genesis='a'*64),units=100)))
        self.assertEqual(TreasuryEnvelope.from_json(envelope.to_json()).to_dict(),envelope.to_dict())
        with self.assertRaises(TypeError):envelope['scope']['genesis']='b'*64
        with self.assertRaises(ProtocolError):TreasuryEnvelope.from_json('{"units":1,"units":2}')
        with self.assertRaises(ValidationError):TreasuryEnvelope.from_json('{"units":0.1}')
        self.assertNotIn('genesis',repr(envelope))
    def test_cold_addresses_are_permanent_and_excluded_from_hot_candidates(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            manifest=self.prepare(store);script=manifest.addresses[0].script_pub_key.hex()
            values=[dict(txid='a'*64,vout=0,units=200,script=script)]
            self.assertEqual(store.unreserved_candidates(manifest.owner_anchor.network.genesis_hash,values),[])
            for statement in ('DELETE FROM ex_custody_addresses','UPDATE ex_custody_addresses SET owner_anchor=address'):
                with self.assertRaises(ResourceError):
                    with store._atomic() as db:db.execute(statement)
            details=dict(alias='deposit',customer='new',policy='STANDARD_PQ',rotate=False,use_preallocated=False,node='node')
            store.reserve_allocation('exchange','new-address',details,'label')
            with self.assertRaises(FinancialSafetyError):store.associate_allocation('exchange','new-address',manifest.addresses[0].text,script,None)
    def test_treasury_intent_is_immutable_and_separate_from_customer_credit(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            manifest=self.prepare(store);approved=self.approved(manifest)
            first=store.authorize_treasury('exchange','treasury',approved)
            self.assertEqual(store.authorize_treasury('exchange','treasury',approved),first)
            with self.assertRaises(FinancialSafetyError):store.authorize_treasury('exchange','treasury',dict(approved,units=101))
            self.assertEqual(store.financial_operation('exchange','treasury')['kind'],'TREASURY_OUT')
            self.assertEqual(store._db.execute('SELECT count(*) FROM ex_credit_requests').fetchone()[0],0)
    def test_exact_cold_input_reservation_rejects_duplicate_use(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            manifest=self.prepare(store);approved=self.approved(manifest,'COLD_TO_HOT')
            candidates=[dict(txid='a'*64,vout=0,units=100,script=manifest.addresses[0].script_pub_key.hex()),dict(txid='b'*64,vout=0,units=100,script=manifest.addresses[1].script_pub_key.hex())]
            for op in ('first','second'):store.authorize_treasury('exchange',op,approved)
            claim=store.claim_withdrawal('exchange','first')
            row=store.reserve_exact_inputs('exchange',claim,candidates,500)
            self.assertEqual(len(row['inputs']),2)
            with self.assertRaises(FinancialSafetyError):store.reserve_exact_inputs('exchange',store.claim_withdrawal('exchange','second'),candidates,500)
    def test_schema13_migration_preserves_records_and_event_positions(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                fixtures.ExchangeAccountingTests().prepare(store)
                events=store._db.execute('SELECT sequence,event FROM ex_event_positions ORDER BY sequence').fetchall()
            historical_fixture(path,SQLiteExchangeStore._schema_v13,13)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store._db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)
                self.assertEqual(store._db.execute('SELECT sequence,event FROM ex_event_positions ORDER BY sequence').fetchall(),events)
                self.assertEqual(store.deposits('exchange','deposit')[0]['units'],100)

    def test_prepared_submission_receipt_is_bound_to_claim_and_original_output(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            manifest=self.prepare(store);approved=self.approved(manifest,'COLD_TO_HOT')
            store.authorize_treasury('exchange','in',approved);claim=store.claim_withdrawal('exchange','in')
            mapping=[dict(operation_id='in',vout=0,units=100,script=approved['script'])]
            with store._atomic() as db:
                db.execute("UPDATE ex_withdrawals SET state='SUBMISSION_PREPARED',txid=?,mapping=? WHERE operation='in'",('c'*64,json.dumps(mapping)))
                db.execute("UPDATE ex_financial_ops SET txid=? WHERE id='in'",('c'*64,))
            proof=dict(txid='c'*64,tip='d'*64,units=100,script=approved['script'],vout=0,confirmations=1,status='CONFIRMED')
            with self.assertRaises(FinancialSafetyError):store.record_treasury_receipt('exchange',OperationClaim('in','0'*32),proof)
            with self.assertRaises(FinancialSafetyError):store.record_treasury_receipt('exchange',claim,dict(proof,vout=1))
            self.assertIsNone(store.financial_operation('exchange','in')['receipt'])
            store.record_treasury_receipt('exchange',claim,proof)
            self.assertEqual(store.financial_operation('exchange','in')['receipt'],proof)
            self.assertTrue(store.financial_hold_exists('exchange','deposit'))

    def test_incoming_treasury_contribution_rejects_inconsistent_receipt(self):
        record=dict(kind='TREASURY_IN',txid='c'*64,receipt=dict(txid='c'*64,units=100,confirmations=1,status='CONFIRMED'),
            details=dict(units=100),customer_charge=0,network_fee=7)
        result,_=contribution('financial',record,None)
        self.assertEqual((result['incoming'],result['outgoing'],result['network_fees']),(100,0,7))
        for receipt in (dict(record['receipt'],confirmations=-1),dict(record['receipt'],status='UNKNOWN'),dict(record['receipt'],txid='d'*64)):
            with self.assertRaises(FinancialSafetyError):contribution('financial',dict(record,receipt=receipt),None)


if __name__=='__main__':unittest.main()
