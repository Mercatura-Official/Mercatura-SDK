# SPDX-License-Identifier: MIT
"""Bounded durable schedules never retry a claimed financial operation."""
from pathlib import Path
from dataclasses import replace
from types import SimpleNamespace
import tempfile
import unittest
from unittest.mock import Mock,patch
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import FinancialSafetyError,ResourceError
from mercatura.exchange import SQLiteExchangeStore
import test_exchange_internal_accounting as accounting
import test_exchange_consolidation_execution as execution


class ConsolidationScheduleTests(unittest.TestCase):
    def test_indexed_due_jobs_interval_atomicity_and_claim_removal(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            approved=accounting.InternalAccountingTests().prepare(store)
            approved.update(scheduled=True,not_before=10,schedule_interval_seconds=30)
            store.authorize_internal_transfer('exchange','first',approved)
            self.assertEqual(store.due_consolidations('exchange','deposit',9),())
            self.assertEqual(store.due_consolidations('exchange','deposit',10),('first',))
            with self.assertRaises(FinancialSafetyError):store.authorize_internal_transfer('exchange','next',dict(approved,not_before=11))
            self.assertIsNone(store.financial_operation('exchange','next'))
            store.authorize_internal_transfer('exchange','next',dict(approved,not_before=40))
            self.assertEqual(store.due_consolidations('exchange','deposit',40,1),('first',))
            store.claim_withdrawal('exchange','first')
            self.assertEqual(store.due_consolidations('exchange','deposit',40),('next',))
            self.assertEqual(store.consolidation_deadline('exchange','deposit'),40)
            plan=store._db.execute('EXPLAIN QUERY PLAN SELECT operation FROM ex_consolidation_jobs INDEXED BY ex_consolidation_due WHERE instance=? AND alias=? AND pending=1 AND not_before<=? ORDER BY not_before,operation LIMIT ?',('exchange','deposit',40,1)).fetchall()
            self.assertIn('ex_consolidation_due',str(plan));self.assertNotIn('SCAN ',str(plan))

    def scheduled_service(self,store):
        service,preview,values,_=execution.ConsolidationExecutionTests().prepare(store)
        with patch('mercatura.exchange.consolidation.MercaWeaveOptimizer') as optimizer:
            optimizer.return_value._snapshot.return_value=('a'*64,None,values,True)
            service.authorize('transfer',preview=preview,fee_limits=FeeLimits(Amount(100),FeeRate(1,1)),not_before=100,authorize=True)
        return service

    def test_future_job_cannot_claim_or_execute_early(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service=self.scheduled_service(store)
            with patch('mercatura.exchange.consolidation.time.time',return_value=99):
                self.assertEqual(service.due(),())
                with self.assertRaises(FinancialSafetyError):service.claim('transfer')
            with patch('mercatura.exchange.consolidation.time.time',return_value=100):
                self.assertEqual(service.due(),('transfer',));service.claim('transfer')
                self.assertEqual(service.due(),())
            self.assertEqual(store.withdrawal('exchange','transfer')['state'],'CLAIMED')

    def test_automation_is_explicitly_enabled_and_failed_claim_is_never_retried(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service=self.scheduled_service(store);rate=FeeRate(1,1000)
            with self.assertRaises(FinancialSafetyError):service.run_scheduled('transfer',rate=rate,authorize=True)
            service.exchange.policy=SimpleNamespace(automatic_sweeping=True)
            with self.assertRaises(FinancialSafetyError):service.run_scheduled('transfer',rate=rate)
            with self.assertRaises(FinancialSafetyError):service.run_scheduled('transfer',rate=rate,authorize=True)
            service.policy=replace(service.policy,automatic_sweeping=True)
            service.reserve=Mock(side_effect=FinancialSafetyError(8008))
            with patch('mercatura.exchange.consolidation.time.time',return_value=100):
                with self.assertRaises(FinancialSafetyError):service.run_scheduled('transfer',rate=rate,authorize=True)
                with self.assertRaises(FinancialSafetyError):service.run_scheduled('transfer',rate=rate,authorize=True)
                self.assertEqual(service.due(),())
            service.reserve.assert_called_once()
            self.assertEqual(store.withdrawal('exchange','transfer')['state'],'RECONCILIATION_REQUIRED')

    def test_cancelled_schedule_is_retained_and_cannot_be_requeued(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                approved=accounting.InternalAccountingTests().prepare(store)
                approved.update(scheduled=True,not_before=10,schedule_interval_seconds=30)
                store.authorize_internal_transfer('exchange','transfer',approved)
                claim=store.claim_withdrawal('exchange','transfer');store.cancel_withdrawal('exchange',claim)
                for statement in ('DELETE FROM ex_consolidation_jobs','UPDATE ex_consolidation_jobs SET pending=1'):
                    with self.assertRaises(ResourceError):
                        with store._atomic() as db:db.execute(statement)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.consolidation_deadline('exchange','deposit'),10)
                self.assertEqual(store.due_consolidations('exchange','deposit',100),())
                self.assertEqual(store.withdrawal('exchange','transfer')['state'],'CANCELLED')


if __name__=='__main__':unittest.main()
