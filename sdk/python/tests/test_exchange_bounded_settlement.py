# SPDX-License-Identifier: MIT
from pathlib import Path
from dataclasses import replace
import sqlite3
import subprocess
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import Mock,patch
from mercatura.errors import FinancialSafetyError,ResourceError
from mercatura.exchange import SQLiteExchangeStore,SettlementEngine
from mercatura.exchange.store import SCHEMA_VERSION
import test_exchange_accounting as fixtures
from test_exchange_storage import historical_fixture


class BoundedSettlementTests(unittest.TestCase):
    def prepare(self,store):
        fixtures.ExchangeAccountingTests().prepare(store)
        monitor=SimpleNamespace(store=store,instance='exchange',alias='deposit',exchange=SimpleNamespace(policy=SimpleNamespace(deposit_confirmations=24)),rpc=SimpleNamespace(call=lambda *a:'b'*64))
        def poll():
            store.update_monitor('exchange','deposit',status='READY',tip='b'*64)
            return store.monitor('exchange','deposit')
        monitor.poll=poll
        return SettlementEngine(monitor)
    def drain(self,engine,maximum_rows=1):
        for _ in range(50):
            result=engine.advance(maximum_rows=maximum_rows)
            self.assertLessEqual(result['processed'],maximum_rows)
            if result['complete']:return result
        self.fail('bounded durable work did not finish')

    def test_restart_and_earlier_key_changes_are_not_skipped_or_credited_early(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                engine=self.prepare(store)
                for index in range(1,5):store.recognize_deposit('exchange','deposit','allocation','c'*64,index,100,False,dict(status='CONFIRMED',confirmations=24,active_chain=True))
                result=engine.advance(maximum_rows=1);self.assertFalse(result['complete']);self.assertEqual(result['processed'],1)
                self.assertFalse(store.settlement('exchange','deposit','a'*64,0)['eligible'])
                store.recognize_deposit('exchange','deposit','allocation','0'*64,0,101,False,dict(status='CONFIRMED',confirmations=24,active_chain=True))
            with SQLiteExchangeStore(path) as store:
                engine=SettlementEngine(SimpleNamespace(store=store,instance='exchange',alias='deposit',exchange=SimpleNamespace(policy=SimpleNamespace(deposit_confirmations=24)),rpc=SimpleNamespace(call=lambda *a:'b'*64),poll=lambda:(store.update_monitor('exchange','deposit',status='READY',tip='b'*64) or store.monitor('exchange','deposit'))))
                self.drain(engine)
                values=store.settlements('exchange','deposit');self.assertEqual(len(values),6);self.assertTrue(all(v['eligible'] for v in values))
                self.assertEqual(store._db.execute('SELECT count(*) FROM ex_credit_requests').fetchone()[0],0)

    def test_incremental_confirmation_loss_and_fifo_do_not_starve_older_work(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            engine=self.prepare(store);self.drain(engine)
            for index in range(3):store.recognize_deposit('exchange','deposit','allocation',f'{index:064x}',0,100,False,dict(status='CONFIRMED',confirmations=24,active_chain=True))
            # Updating an already pending row preserves its original queue position.
            first=store._db.execute('SELECT txid FROM ex_settlement_queue ORDER BY sequence LIMIT 1').fetchone()[0]
            for _ in range(3):
                store.recognize_deposit('exchange','deposit','allocation','2'.zfill(64),0,100,False,dict(status='CONFLICTED',confirmations=-1,active_chain=False))
            self.assertEqual(store._db.execute('SELECT txid FROM ex_settlement_queue ORDER BY sequence LIMIT 1').fetchone()[0],first)
            self.drain(engine)
            store.recognize_deposit('exchange','deposit','allocation','a'*64,0,100,False,dict(status='CONFIRMED',confirmations=23,active_chain=True))
            self.assertFalse(store.settlement('exchange','deposit','a'*64,0)['eligible'])
            result=engine.advance(maximum_rows=1);self.assertTrue(result['complete'])
            self.assertFalse(store.settlement('exchange','deposit','a'*64,0)['eligible'])
            self.assertIn('DEPOSIT_ELIGIBILITY_REVOKED',[e['kind'] for e in store.deposit_events('exchange')])

    def test_no_historical_list_read_and_constant_work_suspension_under_backpressure(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            engine=self.prepare(store)
            store.policy=replace(store.policy,maximum_materialized=8)
            for index in range(1,41):store.recognize_deposit('exchange','deposit','allocation','c'*64,index,100,False,dict(status='CONFIRMED',confirmations=24,active_chain=True))
            with patch.object(store,'deposits',side_effect=AssertionError('unbounded list')):self.drain(engine)
            with self.assertRaises(ResourceError):store.settlements('exchange','deposit')
            plan=store._db.execute('EXPLAIN QUERY PLAN SELECT txid,vout FROM ex_deposits WHERE instance=? AND alias=? AND (txid,vout)>(?,?) ORDER BY txid,vout LIMIT 1',('exchange','deposit','a'*64,0)).fetchall()
            self.assertTrue(any('SEARCH' in row[3] and 'ex_deposit_wallet' in row[3] for row in plan))
            with store._atomic() as db:db.execute("CREATE TRIGGER deny_settlement_history BEFORE UPDATE ON ex_settlements BEGIN SELECT RAISE(ABORT,'no history rewrite'); END")
            store.suspend_settlements('exchange','deposit')
            self.assertFalse(store.settlement('exchange','deposit','a'*64,0)['eligible'])
            self.assertEqual(store._db.execute('SELECT count(*) FROM ex_settlements').fetchone()[0],41)

    def test_failed_and_process_interrupted_batch_rolls_back_cursor_and_results(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                engine=self.prepare(store);store.begin_settlement_work('exchange','deposit')
                before=store.settlement_work_state('exchange','deposit')
                with store._atomic() as db:db.execute("CREATE TRIGGER deny_progress BEFORE UPDATE OF cursor ON ex_settlement_jobs BEGIN SELECT RAISE(ABORT,'fixture'); END")
                with self.assertRaises(ResourceError):engine.advance(maximum_rows=1)
                self.assertEqual(store.settlement_work_state('exchange','deposit'),before)
                with store._atomic() as db:db.execute('DROP TRIGGER deny_progress')
            code='''import os,sys,sqlite3
from mercatura.exchange import SQLiteExchangeStore,ConfirmationPolicy
s=SQLiteExchangeStore(sys.argv[1]);s.update_monitor('exchange','deposit',status='READY',tip='b'*64)
def authorize(action,one,two,*rest):
 if action==sqlite3.SQLITE_UPDATE and one=='ex_settlement_jobs' and two=='cursor':os._exit(73)
 return sqlite3.SQLITE_OK
s._db.set_authorizer(authorize)
def evaluate(d):
 from mercatura.amounts import Amount
 return dict(genesis=d['genesis'],txid=d['txid'],vout=d['vout'],**ConfirmationPolicy().evaluate(Amount(d['units']),d['observation'],coinbase=d['coinbase'],accounting_ready=True))
s.advance_settlement_work('exchange','deposit','b'*64,1,evaluate)
'''
            result=subprocess.run([sys.executable,'-c',code,str(path)],capture_output=True,text=True,timeout=20)
            self.assertEqual(result.returncode,73,result.stderr)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.settlement_work_state('exchange','deposit'),before)
                engine=self.prepare(store);self.drain(engine)

    def test_corrupted_cursor_or_pending_counter_fails_closed(self):
        for field,value in (('cursor','["'+('f'*64)+'",0]'),('pending',1)):
            with self.subTest(field=field),tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
                engine=self.prepare(store);store.begin_settlement_work('exchange','deposit')
                with store._atomic() as db:db.execute('UPDATE ex_settlement_jobs SET '+field+'=?',(value,))
                with self.assertRaises(FinancialSafetyError):engine.advance(maximum_rows=1)
                self.assertEqual(store.monitor('exchange','deposit')['status'],'RECONCILIATION_REQUIRED')

    def test_full_outbox_retains_gate_and_one_resumable_wallet_scope_notice(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            engine=self.prepare(store);self.drain(engine)
            old_policy=store.policy
            count=store._db.execute('SELECT count(*) FROM ex_deposit_events WHERE acknowledged=0').fetchone()[0]
            store.policy=replace(old_policy,maximum_pending_events=count)
            with self.assertRaises(ResourceError):store.suspend_settlements('exchange','deposit')
            self.assertEqual(store.monitor('exchange','deposit')['status'],'RECONCILIATION_REQUIRED')
            self.assertTrue(store.settlement_work_state('exchange','deposit')['notice_pending'])
            self.assertFalse(store.settlement('exchange','deposit','a'*64,0)['eligible'])
            store.policy=old_policy
            store.flush_settlement_notice('exchange','deposit');store.flush_settlement_notice('exchange','deposit')
            notices=[event for event in store.deposit_events('exchange') if event['kind']=='WALLET_SETTLEMENT_SUSPENDED']
            self.assertEqual(len(notices),1)
            self.assertEqual(notices[0]['payload']['scope'],'ALL_WALLET_DEPOSITS')
            self.assertTrue(notices[0]['payload']['anchor_is_routing_only'])
            self.assertFalse(store.settlement_work_state('exchange','deposit')['notice_pending'])

    def test_schema15_migration_preserves_evidence_and_creates_no_history_queue(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                fixtures.ExchangeAccountingTests().prepare(store);old=store.deposits('exchange','deposit')
                events=store._db.execute('SELECT sequence,event FROM ex_event_positions').fetchall()
            historical_fixture(path,SQLiteExchangeStore._schema_v15,15)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store._db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)
                self.assertEqual(store.deposits('exchange','deposit'),old)
                self.assertEqual(store._db.execute('SELECT sequence,event FROM ex_event_positions').fetchall(),events)
                self.assertEqual(store._db.execute('SELECT count(*) FROM ex_settlement_queue').fetchone()[0],0)


if __name__=='__main__':unittest.main()
