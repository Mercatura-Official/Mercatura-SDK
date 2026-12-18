# SPDX-License-Identifier: MIT
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
from dataclasses import replace
from unittest.mock import patch
import os
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.network import network_parameters
from mercatura.wallet.independent_store import WalletDatabase,SCHEMA_V4,APPLICATION_ID
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.wallet.storage_policy import WalletStoragePolicy
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
from mercatura.errors import MercaturaError,WalletError,ResourceError,ValidationError


class WalletStorageTests(unittest.TestCase):
    """Synthetic database observations. These tests do not claim live chain validity."""
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'wallet.sqlite';self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.network=network_parameters('regtest')
        self.wallet=EncryptedWallet.create(self.path,self.network,b'fixture-password',native=self.native);self.wallet.unlock(b'fixture-password');self.db=self.wallet.database;self.store=WalletStateStore(self.db)
        self.address=AddressManager(self.db,wallet=self.wallet).allocate('receive')
    def tearDown(self):self.wallet.close();self.temp.cleanup()
    def observe(self,index=0,**changes):
        value=OutputObservation(OutPoint(f'{index+1:064x}',0),Amount(index+1000),self.address.sequence,'CONFIRMED',1,'1'*64)
        return self.store.observe_output(replace(value,**changes))
    def ready_fixture(self,height=120):
        # Explicit simulated readiness: live provider qualification occurs inSDK6.7/8.
        with self.db._atomic() as db:db.execute("UPDATE wallet_sync SET state='READY',height=?,block_hash=?,revision=revision+1 WHERE singleton=1",(height,'1'*64))

    def test_output_identity_versions_exact_amounts_and_indexed_pages(self):
        outputs=[self.observe(i) for i in range(9)]
        self.assertEqual(sum(row.observation.amount.units for row in self.store.output_page()),9036)
        self.assertEqual(outputs[0],self.store.observe_output(outputs[0].observation))
        changed=replace(outputs[0].observation,state='UNKNOWN')
        with self.assertRaises(WalletError):self.store.observe_output(changed)
        updated=self.store.observe_output(changed,expected_version=0);self.assertEqual(updated.version,1)
        with self.assertRaises(WalletError):self.store.observe_output(outputs[0].observation,expected_version=0)
        with self.assertRaises(WalletError):self.store.observe_output(replace(changed,amount=Amount(1)),expected_version=1)
        after=0;collected=[]
        while True:
            page=self.store.output_page(after=after,limit=4)
            if not page:break
            collected.extend(page);after=page[-1].sequence
        self.assertEqual(len(collected),9);self.assertEqual(self.store.output_page(state='UNKNOWN'),(updated,))

    def test_financial_reservation_atomic_exclusion_and_no_unsigned_release_after_signing(self):
        output=self.observe();self.store.record_operation('one','PAYMENT',dict(amount=100));self.store.record_operation('two','PAYMENT',dict(amount=100))
        with self.assertRaises(WalletError):self.store._reserve_inputs('one',(output,),generation=1)
        self.ready_fixture();self.store._reserve_inputs('one',(output,),generation=1)
        with self.assertRaises(WalletError):self.store._reserve_inputs('two',(output,),generation=1)
        self.assertEqual(self.store.operation('two').state,'APPROVED')
        raw=b'synthetic-evidence-only';self.store._persist_signed('one','2'*64,raw);self.assertEqual(self.store.signed_evidence('one')[:2],('2'*64,raw))
        self.store._persist_signed('one','2'*64,raw)
        with self.assertRaises(WalletError):self.store._cancel_unsigned('one')
        with self.assertRaises(WalletError):self.store._persist_signed('one','3'*64,raw)
        with self.assertRaises(WalletError):self.store._reserve_inputs('two',(output,),generation=1)

    def test_unsigned_cancellation_retains_audit_and_releases_only_proven_pre_signing_inputs(self):
        output=self.observe();op=self.store.record_operation('cancel','PAYMENT',dict(amount=10));self.ready_fixture()
        self.store._reserve_inputs('cancel',(output,),generation=1);self.store._cancel_unsigned('cancel')
        self.assertEqual(self.store.operation('cancel').state,'CANCELLED');self.assertTrue(self.store.audit_page())
        self.store.record_operation('next','PAYMENT',dict(amount=10));self.store._reserve_inputs('next',(output,),generation=1)
        with self.db._atomic(write=False) as db:
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_reservations').fetchone()[0],2)
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_reservations WHERE active=1').fetchone()[0],1)

    def test_concurrent_workers_claim_once_and_claim_bound_mutations(self):
        output=self.observe();op=self.store.record_operation('claim','PAYMENT',dict(amount=10));self.ready_fixture()
        with WalletDatabase(self.path) as other:
            stores=[self.store,WalletStateStore(other)]
            def claim(index):
                try:return stores[index%2]._claim_once('claim',expected_version=op.version)
                except WalletError:return None
            with ThreadPoolExecutor(max_workers=2) as pool:claims=list(pool.map(claim,range(8)))
            self.assertEqual(sum(c is not None for c in claims),1);token=next(c for c in claims if c)
            with self.assertRaises(WalletError):self.store._reserve_inputs('claim',(output,),generation=1)
            self.store._reserve_inputs('claim',(output,),generation=1,claim=token)
            with self.assertRaises(WalletError):self.store._persist_signed('claim','2'*64,b'synthetic',claim='foreign')
            self.store._persist_signed('claim','2'*64,b'synthetic',claim=token)
            with self.assertRaises(WalletError):self.store._claim_once('claim',expected_version=self.store.operation('claim').version)

    def test_checkpoint_compare_update_restart_and_incomplete_never_sets_ready(self):
        self.assertEqual(self.store.save_checkpoint('scan',dict(height=1)),0)
        with self.assertRaises(WalletError):self.store.save_checkpoint('scan',dict(height=2),expected_revision=1)
        self.assertEqual(self.store.save_checkpoint('scan',dict(height=2,output=15),expected_revision=0,complete=True),1)
        with WalletDatabase(self.path) as reopened:
            self.assertEqual(WalletStateStore(reopened).checkpoint('scan'),dict(cursor=dict(height=2,output=15),complete=True,revision=1))
            with reopened._atomic(write=False) as db:self.assertEqual(db.execute('SELECT state FROM wallet_sync').fetchone()[0],'UNSYNCED')
        with self.assertRaises(ValidationError):self.store.save_checkpoint('oversize',dict(value='x'*17000))
        with self.assertRaises(ValidationError):self.store.record_operation('float','PAYMENT',dict(amount=1.2))

    def test_immutable_approval_conflicts_and_database_constraints(self):
        op=self.store.record_operation('operation','PAYMENT',dict(amount=1));self.assertEqual(op,self.store.record_operation('operation','PAYMENT',dict(amount=1)))
        with self.assertRaises(WalletError):self.store.record_operation('operation','PAYMENT',dict(amount=2))
        output=self.observe();raw=sqlite3.connect(self.path)
        for sql in ['DELETE FROM wallet_outputs','UPDATE wallet_outputs SET amount=amount+1,version=version+1','DELETE FROM wallet_operations','UPDATE wallet_operations SET approval=approval,version=version']:
            with self.assertRaises(sqlite3.IntegrityError):raw.execute(sql)
            raw.rollback()
        raw.execute('VACUUM');raw.close();self.assertEqual(self.store.output(output.observation.outpoint),output)

    def test_storage_policy_read_access_when_writes_exhausted(self):
        self.store.record_operation('known','PAYMENT',dict(amount=1))
        with WalletDatabase(self.path,storage_policy=WalletStoragePolicy(minimum_free_bytes=2**63-1)) as starved:
            store=WalletStateStore(starved)
            self.assertIsNotNone(store.operation('known'))
            self.assertEqual(starved.storage_status()['status'],'CRITICAL')
            with self.assertRaises(ResourceError):store.record_operation('failed','PAYMENT',dict(amount=1))
            self.assertIsNone(store.operation('failed'))
        with self.assertRaises(ValidationError):WalletStoragePolicy(maximum_database_bytes=100)
        with self.assertRaises(ValidationError):WalletStoragePolicy(page_size=True)

    def test_sqlite_full_rolls_back_operation_and_audit_atomically(self):
        with WalletDatabase(self.path,storage_policy=WalletStoragePolicy(maximum_database_bytes=1048576,minimum_free_bytes=0)) as limited:
            store=WalletStateStore(limited);failed=None
            for i in range(100):
                operation='fill'+str(i)
                try:store.record_operation(operation,'PAYMENT',dict(pad='x'*30000,index=i))
                except ResourceError:failed=operation;break
            self.assertIsNotNone(failed);self.assertIsNone(store.operation(failed));self.assertIsNotNone(store.operation('fill0'))
            self.assertLessEqual(limited.storage_status()['database_bytes'],1048576)

    def test_lock_contention_is_controlled_and_leaves_no_partial_rows(self):
        raw=sqlite3.connect(self.path,isolation_level=None);raw.execute('BEGIN IMMEDIATE')
        try:
            # Open the second handle before taking the lock would also work; constructor
            # itself has a bounded busy timeout and must preserve the existing file.
            with self.assertRaises(ResourceError):WalletDatabase(self.path,busy_timeout_ms=0)
        finally:raw.execute('ROLLBACK');raw.close()
        self.assertIsNone(self.store.operation('unknown'))
        with WalletDatabase(self.path,busy_timeout_ms=0) as reopened:self.assertEqual(reopened.identity,self.wallet.identity)

    def test_actual_process_termination_rolls_back_outputs_and_checkpoint(self):
        program='''
import os,sqlite3,sys
p=sys.argv[1];db=sqlite3.connect(p,isolation_level=None);db.execute('BEGIN IMMEDIATE')
db.execute("INSERT INTO wallet_checkpoints VALUES('interrupted',?,0,0)",(b'{}',))
os._exit(27)
'''
        result=subprocess.run([sys.executable,'-c',program,str(self.path)],capture_output=True,timeout=10)
        self.assertEqual(result.returncode,27);self.assertIsNone(self.store.checkpoint('interrupted'))
        self.assertEqual(self.store.save_checkpoint('interrupted',dict(recovered=True)),0)

    def test_v4_migration_preserves_addresses_cipher_and_ownership(self):
        source=sqlite3.connect(self.path);target=Path(self.temp.name)/'v4.sqlite';raw=sqlite3.connect(target)
        for statement in SCHEMA_V4:raw.execute(statement)
        for table in ['wallet_identity','key_counters','wallet_keys','encrypted_vault','encrypted_imports','wallet_addresses']:
            for row in source.execute('SELECT * FROM '+table):raw.execute('INSERT INTO '+table+' VALUES('+','.join('?' for _ in row)+')',row)
        raw.execute('PRAGMA application_id='+str(APPLICATION_ID));raw.execute('PRAGMA user_version=4');raw.commit();raw.close();source.close();target.chmod(0o600)
        with EncryptedWallet(WalletDatabase(target),self.native) as restored:
            restored.unlock(b'fixture-password');self.assertEqual(AddressManager(restored.database,wallet=restored).allocate('receive'),self.address)
            self.assertIsNone(WalletStateStore(restored.database).checkpoint('scan'))

    def test_pending_sync_and_coinbase_wallet_maturity_101_remain_separate(self):
        immature=self.observe(coinbase=True);self.store.record_operation('maturity','PAYMENT',dict(amount=1));self.ready_fixture(height=100)
        with self.assertRaises(WalletError):self.store._reserve_inputs('maturity',(immature,),generation=1)
        self.ready_fixture(height=101);self.store._reserve_inputs('maturity',(immature,),generation=1)
        self.assertEqual(self.store.operation('maturity').state,'RESERVED')

    def test_history_unknown_fees_and_resume_versions(self):
        txid='a'*64
        self.assertEqual(self.store.observe_transaction(txid,'UNCONFIRMED'),(1,0))
        self.assertIsNone(self.store.history_page()[0]['fee'])
        with self.assertRaises(WalletError):self.store.observe_transaction(txid,'CONFIRMED',height=1,block_hash='1'*64)
        self.assertEqual(self.store.observe_transaction(txid,'CONFIRMED',height=1,block_hash='1'*64,fee=Amount(0),expected_version=0),(1,1))
        record=self.store.history_page()[0];self.assertEqual(record['fee'],0);self.assertEqual(record['state'],'CONFIRMED')
        self.assertEqual(self.store.history_page(after=1),())
        observed=[e['data']['state'] for e in self.store.audit_page() if e['kind']=='TRANSACTION_OBSERVED']
        self.assertEqual(observed,['UNCONFIRMED','CONFIRMED'])

    def test_parameter_budgets_and_readable_signed_evidence_after_restart(self):
        with self.assertRaises(ValidationError):self.store.record_operation('large','PAYMENT',dict(values=['x'*1000]*1000))
        output=self.observe();self.store.record_operation('evidence','PAYMENT',dict(amount=100));self.ready_fixture();self.store._reserve_inputs('evidence',(output,),generation=1)
        # Durability/storage boundary only: no claim these synthetic bytes are a transaction.
        evidence=bytes([0x31])*101012;self.store._persist_signed('evidence','2'*64,evidence)
        with WalletDatabase(self.path,storage_policy=WalletStoragePolicy(page_size=2,maximum_page_size=2)) as reopened:
            store=WalletStateStore(reopened);self.assertEqual(store.signed_evidence('evidence')[1],evidence)
            self.assertLessEqual(len(store.audit_page()),2)
            with self.assertRaises(ValidationError):store.audit_page(limit=3)
            with self.assertRaises(WalletError):store._cancel_unsigned('evidence')

    def test_interrupted_v4_migration_recovery_preserves_all_prior_records(self):
        source=sqlite3.connect(self.path);target=Path(self.temp.name)/'interrupted-v4.sqlite';raw=sqlite3.connect(target)
        for statement in SCHEMA_V4:raw.execute(statement)
        for table in ['wallet_identity','key_counters','wallet_keys','encrypted_vault','encrypted_imports','wallet_addresses']:
            for row in source.execute('SELECT * FROM '+table):raw.execute('INSERT INTO '+table+' VALUES('+','.join('?' for _ in row)+')',row)
        raw.execute('PRAGMA application_id='+str(APPLICATION_ID));raw.execute('PRAGMA user_version=4');raw.commit();raw.close();source.close();target.chmod(0o600)
        code='''
import sqlite3,sys,os
from mercatura.wallet.storage_schema import FINANCIAL_SCHEMA
p=sys.argv[1];db=sqlite3.connect(p,isolation_level=None);db.execute('BEGIN IMMEDIATE')
for statement in FINANCIAL_SCHEMA[:5]:db.execute(statement)
os._exit(28)
'''
        result=subprocess.run([sys.executable,'-c',code,str(target)],capture_output=True,timeout=10);self.assertEqual(result.returncode,28)
        raw=sqlite3.connect(target);self.assertEqual(raw.execute('PRAGMA user_version').fetchone()[0],4);self.assertIsNone(raw.execute("SELECT 1 FROM sqlite_master WHERE name='wallet_sync'").fetchone());raw.close()
        with EncryptedWallet(WalletDatabase(target),self.native) as recovered:
            recovered.unlock(b'fixture-password');self.assertEqual(AddressManager(recovered.database,wallet=recovered).allocate('receive'),self.address)
