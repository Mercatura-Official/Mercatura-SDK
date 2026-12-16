# SPDX-License-Identifier: MIT
import concurrent.futures
from pathlib import Path
import sqlite3
import tempfile
import unittest
import test_exchange_deposits as deposit_helpers
from mercatura.exchange import SQLiteExchangeStore,ConfirmationPolicy,AccountingOperation
from mercatura.amounts import Amount
from mercatura.errors import FinancialSafetyError,ResourceError


class ExchangeAccountingTests(unittest.TestCase):
    def prepare(self,store):
        helper=deposit_helpers.ExchangeDepositTests();helper.setup_store(store)
        observation=dict(status='CONFIRMED',confirmations=24,active_chain=True)
        helper.recognize(store,observation=observation)
        store.bind_monitor('exchange','deposit',dict(start_height=0))
        store.update_monitor('exchange','deposit',status='READY',tip='b'*64)
        deposit=store.deposits('exchange','deposit')[0]
        policy=ConfirmationPolicy();store.bind_settlement_policy('exchange','deposit',policy.to_dict())
        evaluation=dict(genesis=deposit['genesis'],txid=deposit['txid'],vout=deposit['vout'],**policy.evaluate(Amount(100),observation,accounting_ready=True))
        store.record_settlements('exchange','deposit',[evaluation],'b'*64)
        store.record_accounting_report('exchange','deposit',dict(status='READY'))
        details=dict(genesis=deposit['genesis'],txid=deposit['txid'],vout=deposit['vout'],units=100,customer='opaque',allocation='allocation')
        return deposit,details

    def test_credit_uniqueness_immutable_identity_and_receipt_exactness(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            deposit,details=self.prepare(store)
            first=store.credit_request('exchange','deposit','credit',deposit,details)
            again=store.credit_request('exchange','deposit','alias',deposit,details)
            self.assertEqual(first,again)
            self.assertEqual(len(store.financial_operations('exchange','deposit')),1)
            self.assertEqual(sum(e['kind']=='CREDIT_REQUESTED' for e in store.deposit_events('exchange')),1)
            with self.assertRaises(FinancialSafetyError):store.credit_request('exchange','deposit','alias',dict(deposit,vout=2),details)
            with self.assertRaises(FinancialSafetyError):store.financial_receipt('exchange','credit',dict(receipt_id='receipt',units=101),reconciliation_ready=True)
            receipt=store.financial_receipt('exchange','alias',dict(receipt_id='receipt',units=100),reconciliation_ready=True)
            self.assertEqual(receipt['state'],'SETTLED')
            self.assertEqual(store.financial_receipt('exchange','credit',dict(receipt_id='receipt',units=100)),receipt)
            self.assertNotIn('opaque',repr(AccountingOperation.from_row(receipt)))
            reversed_op=store.financial_reversal_receipt('exchange','credit',dict(receipt_id='external-reversal',units=100))
            self.assertEqual(reversed_op['state'],'REVERSED')
            self.assertEqual(reversed_op['receipt']['receipt_id'],'receipt')
            self.assertEqual(store.financial_receipt('exchange','credit',dict(receipt_id='receipt',units=100))['state'],'REVERSED')

    def test_consumers_have_independent_durable_at_least_once_delivery(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:
                self.prepare(store)
                for consumer in ('ledger','audit'):store.subscribe_accounting('exchange',consumer)
                events=store.accounting_events('exchange','ledger')
                self.assertTrue(all(not e['replay'] for e in events))
                for event in events:store.acknowledge_accounting('exchange','ledger',event['event_id'])
                self.assertEqual(store.accounting_events('exchange','ledger'),())
                self.assertEqual(len(store.deposit_events('exchange')),len(events))
                audit=store.accounting_events('exchange','audit')
            with SQLiteExchangeStore(path) as store:
                self.assertTrue(all(e['replay'] for e in store.accounting_events('exchange','audit')))
                for event in audit:store.acknowledge_accounting('exchange','audit',event['event_id'])
                self.assertEqual(store.deposit_events('exchange'),())
                with self.assertRaises(FinancialSafetyError):store.acknowledge_accounting('exchange','audit','not-delivered')

    def test_reconciliation_holds_operations_without_adjusting_balances(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            deposit,details=self.prepare(store);store.credit_request('exchange','deposit','credit',deposit,details)
            store.record_accounting_report('exchange','deposit',dict(status='RECONCILIATION_REQUIRED',difference_units=1))
            op=store.financial_operations('exchange','deposit')[0]
            self.assertEqual(op['state'],'RECONCILIATION_REQUIRED');self.assertEqual(op['details']['units'],100)
            receipt=store.financial_receipt('exchange','credit',dict(receipt_id='external-fact',units=100))
            self.assertEqual(receipt['state'],'RECONCILIATION_REQUIRED');self.assertIsNotNone(receipt['receipt'])
            store.record_accounting_report('exchange','deposit',dict(status='READY'))
            self.assertEqual(store.financial_operations('exchange','deposit')[0]['state'],'RECONCILIATION_REQUIRED')

    def test_concurrent_credit_requests_create_one_operation_and_event(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:deposit,details=self.prepare(store)
            def request(index):
                with SQLiteExchangeStore(path) as store:return store.credit_request('exchange','deposit','credit-'+str(index),deposit,details)['operation_id']
            with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
                self.assertEqual(len(set(pool.map(request,range(4)))),1)
            with SQLiteExchangeStore(path) as store:self.assertEqual(len(store.financial_operations('exchange','deposit')),1)

    def test_credit_request_and_outbox_are_atomic(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            deposit,details=self.prepare(store)
            with store._atomic() as db:db.execute("CREATE TRIGGER fixture_fail BEFORE INSERT ON ex_deposit_events BEGIN SELECT RAISE(ABORT,'fixture'); END")
            with self.assertRaises(ResourceError):store.credit_request('exchange','deposit','credit',deposit,details)
            self.assertEqual(store.financial_operations('exchange','deposit'),())

    def test_version_five_migration_preserves_eligibility_and_history(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:self.prepare(store)
            with sqlite3.connect(path) as db:
                for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v5):]):db.execute('DROP TABLE '+statement.split()[2])
                db.execute('PRAGMA user_version=5')
            with SQLiteExchangeStore(path) as store:
                self.assertTrue(store.settlements('exchange','deposit')[0]['eligible'])
                self.assertEqual(store.financial_operations('exchange','deposit'),())


if __name__=='__main__':unittest.main()
