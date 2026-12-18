# SPDX-License-Identifier: MIT
"""Synthetic public evidence/claim storage only, not valid signatures or Core tests."""
from pathlib import Path
from dataclasses import replace
import os
import sqlite3
import subprocess
import sys
import unittest
import test_wallet_selection as fixtures
from mercatura.wallet.signing_store import WalletSigningStore,approval_envelope
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.storage_policy import WalletStoragePolicy
from mercatura.wallet.storage import WalletStateStore
from mercatura.errors import WalletError,ResourceError


class SigningStoreTests(unittest.TestCase):
    setUp=fixtures.SelectionTests.setUp
    tearDown=fixtures.SelectionTests.tearDown
    plan=fixtures.SelectionTests.plan

    def request_fixture(self,operation='approval',*,raw=b'public-synthetic-unsigned',request=None):
        request=dict(recipients=[dict(slot=i,label='public-fixture'*8) for i in range(1000)]) if request is None else request
        plan=self.plan();engine=WalletSigningStore(self.db);envelope=approval_envelope(self.db,raw,request)
        self.store.record_operation(operation,'PAYMENT',dict(intent=envelope,selection=plan.approval()))
        engine.retain_request(operation,raw,request,generation=self.wallet._generation)
        ticket=self.selector.reserve(operation,plan,wallet=self.wallet,intent=envelope,authorize=True)
        engine.complete_reservation(operation,claim=ticket.claim,generation=self.wallet._generation)
        return engine,engine.construction(operation,claim=ticket.claim)

    def test_large_original_request_retained_before_reservation_and_restart(self):
        engine,construction=self.request_fixture()
        self.assertEqual(construction.state,'CONSTRUCTED');self.assertEqual(len(construction.request['recipients']),1000)
        with WalletDatabase(Path(self.temp.name)/'wallet.sqlite') as reopened:
            recovered=WalletSigningStore(reopened).construction(construction.operation,claim=construction.claim)
            self.assertEqual(recovered,construction)
            with reopened._atomic(write=False) as db:
                self.assertLess(db.execute('SELECT length(approval) FROM wallet_operations').fetchone()[0],32768)
                self.assertGreater(db.execute('SELECT length(request) FROM wallet_constructions').fetchone()[0],32768)

    def test_signing_owner_one_time_hold_and_atomic_signed_identity(self):
        engine,construction=self.request_fixture();owner=engine.begin_signing(construction,generation=self.wallet._generation)
        with self.assertRaises(WalletError):engine.begin_signing(construction,generation=self.wallet._generation)
        with self.db._atomic() as db:
            plan=[row[3] for row in db.execute("EXPLAIN QUERY PLAN SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED' LIMIT 1")]
            self.assertTrue(any('active_wallet_signing_claim' in row for row in plan))
            # Simulate inconsistent operation state: the independent durable
            # signing claim must continue holding all financial readiness.
            db.execute("UPDATE wallet_operations SET state='CONSTRUCTED',version=version+1 WHERE operation=?",(construction.operation,))
        with self.assertRaises(WalletError):self.plan()
        with self.db._atomic() as db:db.execute("UPDATE wallet_operations SET state='EXTERNAL_SIGNING',version=version+1 WHERE operation=?",(construction.operation,))
        with self.assertRaises(WalletError):self.selector.cancel_unsigned(self.selector.reservation(construction.operation,claim=construction.claim),authorize=True)
        with self.assertRaises(WalletError):self.store._persist_signed(construction.operation,'f'*64,b'synthetic-signed',claim=construction.claim,signing_owner='unrelated')
        self.store._persist_signed(construction.operation,'f'*64,b'synthetic-signed',claim=construction.claim,signing_owner=owner)
        self.assertEqual(self.store.signed_evidence(construction.operation)[1],b'synthetic-signed')
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT phase FROM wallet_signing_claims').fetchone()[0],'SIGNED')
        with self.assertRaises(WalletError):engine.begin_signing(engine.construction(construction.operation,claim=construction.claim),generation=self.wallet._generation)

    def test_tampered_carrier_or_request_and_wrong_generation_fail_closed(self):
        engine,construction=self.request_fixture()
        with self.assertRaises(WalletError):engine.begin_signing(replace(construction,raw=b'different'),generation=self.wallet._generation)
        with self.assertRaises(WalletError):engine.begin_signing(replace(construction,request=dict(different=True)),generation=self.wallet._generation)
        with self.assertRaises(WalletError):engine.begin_signing(construction,generation=999)
        with self.assertRaises(WalletError):engine.construction(construction.operation,claim='unrelated')
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_signing_claims').fetchone()[0],0)

    def test_actual_process_exit_preserves_unfinished_signing_hold(self):
        engine,construction=self.request_fixture()
        code='''
import os,sys
from pathlib import Path
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.signing_store import WalletSigningStore
with WalletDatabase(Path(sys.argv[1])) as db:
 engine=WalletSigningStore(db);item=engine.construction(sys.argv[2],claim=sys.argv[3]);engine.begin_signing(item,generation=1)
 os._exit(33)
'''
        result=subprocess.run([sys.executable,'-c',code,str(Path(self.temp.name)/'wallet.sqlite'),construction.operation,construction.claim],capture_output=True,timeout=10)
        self.assertEqual(result.returncode,33);recovered=engine.construction(construction.operation,claim=construction.claim)
        self.assertEqual(recovered.state,'EXTERNAL_SIGNING');self.assertIsNone(self.store.signed_evidence(construction.operation))
        with self.assertRaises(WalletError):engine.begin_signing(recovered,generation=self.wallet._generation)
        with self.assertRaises(WalletError):self.plan()

    def test_financial_evidence_and_claims_are_retained_across_vacuum(self):
        engine,construction=self.request_fixture();engine.begin_signing(construction,generation=self.wallet._generation)
        with sqlite3.connect(Path(self.temp.name)/'wallet.sqlite') as raw:
            for sql in ('DELETE FROM wallet_constructions','DELETE FROM wallet_signing_claims','UPDATE wallet_constructions SET request=request','UPDATE wallet_signing_claims SET owner=owner'):
                with self.assertRaises(sqlite3.IntegrityError):raw.execute(sql)
                raw.rollback()
            raw.execute('VACUUM')
        self.assertEqual(engine.construction(construction.operation,claim=construction.claim).raw,construction.raw)

    def test_storage_full_request_failure_never_reserves_or_discards_old_evidence(self):
        path=Path(self.temp.name)/'wallet.sqlite'
        with WalletDatabase(path,storage_policy=WalletStoragePolicy(maximum_database_bytes=1048576,minimum_free_bytes=0)) as limited:
            engine=WalletSigningStore(limited);store=WalletStateStore(limited);request=dict(rows=['x'*700 for _ in range(1000)]);raw=b'x'*380000
            envelope=approval_envelope(limited,raw,request);store.record_operation('full','PAYMENT',dict(intent=envelope))
            with self.assertRaises(ResourceError):engine.retain_request('full',raw,request,generation=self.wallet._generation)
            with limited._atomic(write=False) as db:
                self.assertEqual(db.execute('SELECT count(*) FROM wallet_constructions').fetchone()[0],0)
                self.assertEqual(db.execute('SELECT count(*) FROM wallet_reservations').fetchone()[0],0)
            self.assertEqual(store.operation('full').state,'APPROVED')
