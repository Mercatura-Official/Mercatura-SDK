# SPDX-License-Identifier: MIT
import asyncio
import concurrent.futures
import json
from pathlib import Path
import sqlite3
import tempfile
import threading
import time
from types import SimpleNamespace
import unittest
from unittest.mock import Mock,patch
from mercatura.errors import FinancialSafetyError,ResourceError,ValidationError
from mercatura.exchange import SQLiteExchangeStore,ExecutionControl,OperationalMonitor,MonitoringPolicy
from mercatura.exchange.store import SCHEMA_VERSION
import test_exchange_withdrawals as fixtures
from test_exchange_storage import historical_fixture


class MonitoringTests(unittest.TestCase):
    def prepare(self,store):
        fixtures.ExchangeWithdrawalTests().prepare(store)
        return ExecutionControl(SimpleNamespace(store=store,identity=SimpleNamespace(instance_id='exchange')))

    def test_durable_idempotent_barrier_and_generation_checked_resume(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                control=self.prepare(store)
                with self.assertRaises(FinancialSafetyError):control.suspend('stop',actor='owner')
                self.assertTrue(control.suspend('stop',actor='owner',authorize=True)['suspended'])
                self.assertEqual(control.suspend('stop',actor='owner',authorize=True)['generation'],1)
                with self.assertRaises(FinancialSafetyError):control.resume('resume-bad',actor='owner',expected_generation=0,authorize=True)
                control.resume('resume',actor='owner',expected_generation=1,authorize=True)
                control.suspend('stop-again',actor='owner',reason='SECURITY',authorize=True)
                # Reusing an old authorized operation cannot disable a newer emergency.
                self.assertTrue(control.resume('resume',actor='owner',expected_generation=1,authorize=True)['suspended'])
            with SQLiteExchangeStore(path) as store:
                self.assertTrue(store.execution_control('exchange')['suspended'])
                with self.assertRaises(FinancialSafetyError):store.claim_withdrawal('exchange','withdraw')
                self.assertEqual(store.withdrawal('exchange','withdraw')['state'],'AUTHORIZED')

    def test_submission_barrier_preserves_inflight_evidence_and_publication(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            control=self.prepare(store);claim=store.claim_withdrawal('exchange','withdraw')
            store.reserve_withdrawal('exchange',claim,fixtures.ExchangeWithdrawalTests().candidates(),200,400)
            for before,after in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED')):
                store.transition_withdrawal('exchange',claim,(before,),after,raw='fixture',txid='e'*64,wtxid='f'*64,fee=6)
            control.suspend('stop',actor='owner',authorize=True)
            with self.assertRaises(FinancialSafetyError):store.transition_withdrawal('exchange',claim,('VALIDATED',),'SUBMISSION_PREPARED',submission='journal')
            self.assertEqual(store.withdrawal('exchange','withdraw')['state'],'VALIDATED')
            control.resume('resume',actor='owner',expected_generation=1,authorize=True)
            store.transition_withdrawal('exchange',claim,('VALIDATED',),'SUBMISSION_PREPARED',submission='journal')
            control.suspend('stop-inflight',actor='owner',authorize=True)
            store.transition_withdrawal('exchange',claim,('SUBMISSION_PREPARED',),'SUBMITTED')
            row=store.withdrawal('exchange','withdraw')
            self.assertEqual((row['raw'],row['submission'],row['reserved_units']),('fixture','journal',200))
            self.assertTrue(store.execution_control('exchange')['suspended'])

    def test_concurrent_resume_has_one_generation_winner(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:self.prepare(store).suspend('stop',actor='owner',authorize=True)
            def resume(index):
                with SQLiteExchangeStore(path) as store:
                    try:store.set_execution_suspension('exchange','resume-'+str(index),False,actor='owner',reason='OPERATOR_REQUEST',expected_generation=1);return 1
                    except FinancialSafetyError:return 0
            with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:self.assertEqual(sum(pool.map(resume,range(2))),1)

    def test_missing_or_inconsistent_barrier_evidence_fails_closed(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            self.prepare(store).suspend('stop',actor='owner',authorize=True)
            with self.assertRaises(ResourceError):
                with store._atomic() as db:db.execute('DELETE FROM ex_execution_actions')
            # Simulated corruption of a field must not silently clear the barrier.
            with store._atomic() as db:db.execute('UPDATE ex_execution_controls SET suspended=0')
            with self.assertRaises(FinancialSafetyError):store.require_execution_enabled('exchange')

    def test_schema14_migration_and_failed_migration_preserve_financial_records(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:self.prepare(store);original=store.withdrawal('exchange','withdraw')
            historical_fixture(path,SQLiteExchangeStore._schema_v14,14)
            real=sqlite3.connect
            def deny(*a,**kw):
                db=real(*a,**kw)
                db.set_authorizer(lambda code,one,*others:sqlite3.SQLITE_DENY if code==sqlite3.SQLITE_CREATE_TRIGGER and one=='ex_execution_control_no_delete' else sqlite3.SQLITE_OK)
                return db
            with patch('mercatura.exchange.store.sqlite3.connect',side_effect=deny):
                with self.assertRaises(ResourceError):SQLiteExchangeStore(path)
            with real(path) as db:self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],14)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store._db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)
                self.assertEqual(store.withdrawal('exchange','withdraw'),original)
                self.assertFalse(store.execution_control('exchange')['suspended'])

    def monitor(self,store):
        control=self.prepare(store)
        health=SimpleNamespace(monitoring_ready=True,withdrawal_ready=True,core_signer_ready=True,backup_status='HASH_VERIFIED')
        exchange=SimpleNamespace(observe=Mock(return_value=SimpleNamespace(connected=True,synchronized=True,height=100)),identity=SimpleNamespace(instance_id='exchange'))
        registry=SimpleNamespace(exchange=exchange,health=Mock(return_value=health),journal=SimpleNamespace(has_unresolved=lambda:False))
        account=SimpleNamespace(registry=registry,store=store,alias='deposit',instance='exchange',monitor=SimpleNamespace(events=SimpleNamespace(checkpoint=SimpleNamespace(value=dict(updated_at=int(time.time()))))))
        return OperationalMonitor(account),control

    def test_sanitized_metrics_errors_and_bounded_backlog(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            monitor,control=self.monitor(store)
            for index in range(5):fixtures.ExchangeWithdrawalTests().prepare(store,'pending-'+str(index))
            monitor.policy=MonitoringPolicy(maximum_backlog_sample=2,pending_warning_records=2)
            first=monitor.collect();self.assertFalse(first.financially_ready)
            self.assertTrue(first.value['metrics']['pending_sample_truncated'])
            self.assertEqual(first.value['metrics']['pending_withdrawal_sample_records'],2)
            monitor.registry.health.side_effect=RuntimeError('secret-cookie customer-id private-wallet')
            snapshot=monitor.collect();encoded=snapshot.to_json()
            for value in ('secret-cookie','customer-id','private-wallet','withdraw','pending-'):self.assertNotIn(value,encoded.replace('withdrawal',''))
            self.assertEqual(snapshot.value['status'],'CRITICAL');self.assertIn('WALLET_UNAVAILABLE',snapshot.value['alerts'])
            control.suspend('stop',actor='private-operator',authorize=True)
            self.assertNotIn('private-operator',monitor.collect().to_json())
            monitor.close()
            with self.assertRaises(ResourceError):monitor.collect()

    def test_async_cancellation_keeps_single_inflight_collection_exclusion(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            monitor,_=self.monitor(store);entered=threading.Event();release=threading.Event()
            original=monitor._collect
            def blocked():entered.set();release.wait(5);return original()
            monitor._collect=blocked
            async def scenario():
                task=asyncio.create_task(monitor.collect_async())
                for _ in range(300):
                    if entered.is_set():break
                    if task.done():await task
                    await asyncio.sleep(.01)
                self.assertTrue(entered.is_set())
                task.cancel()
                with self.assertRaises(asyncio.CancelledError):await task
                with self.assertRaises(ResourceError):await monitor.collect_async()
                release.set()
                for _ in range(100):
                    if not monitor._lock.locked():break
                    await asyncio.sleep(.01)
                self.assertFalse(monitor._lock.locked())
                monitor.close()
                with self.assertRaises(ResourceError):await monitor.collect_async()
            asyncio.run(scenario())


if __name__=='__main__':unittest.main()
