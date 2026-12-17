# SPDX-License-Identifier: MIT
"""Bounded wallet-wide holds preserve per-operation financial safety."""
from pathlib import Path
import json
import sqlite3
import tempfile
import unittest
import test_exchange_accounting as accounts
import test_exchange_storage as storage
import test_exchange_withdrawals as withdrawals
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.exchange.models import canonical,network_scope
from mercatura.exchange.store import APPLICATION_ID,SCHEMA_VERSION
from mercatura.errors import ResourceError
from mercatura.network import network_parameters


class FinancialEpochTests(unittest.TestCase):
    def test_global_hold_is_bounded_durable_and_not_cleared_by_readiness(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                storage.initialize(store)
                store.record_financial_operation('exchange','wallet','old','WITHDRAWAL',dict(units=100))
                before=store._db.total_changes
                store.record_accounting_report('exchange','wallet',dict(status='RECONCILIATION_REQUIRED'))
                self.assertLessEqual(store._db.total_changes-before,4)
                self.assertEqual(store._db.execute("SELECT state FROM ex_financial_ops WHERE id='old'").fetchone()[0],'PENDING')
                self.assertEqual(store.financial_operation('exchange','old')['state'],'RECONCILIATION_REQUIRED')
                store.record_accounting_report('exchange','wallet',dict(status='READY'))
            with SQLiteExchangeStore(path) as store:
                self.assertTrue(store.financial_hold_exists('exchange','wallet'))
                self.assertEqual(store.financial_operation('exchange','old')['state'],'RECONCILIATION_REQUIRED')
                store.record_financial_operation('exchange','wallet','new','WITHDRAWAL',dict(units=101))
                self.assertEqual(store.financial_operation('exchange','new')['state'],'PENDING')
                store.record_accounting_report('exchange','wallet',dict(status='RECONCILIATION_REQUIRED'))
                self.assertEqual(store.financial_operation('exchange','new')['state'],'RECONCILIATION_REQUIRED')

    def test_missing_or_decreasing_hold_evidence_fails_closed(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                storage.initialize(store)
                store.record_financial_operation('exchange','wallet','old','WITHDRAWAL',dict(units=100))
                store.record_accounting_report('exchange','wallet',dict(status='RECONCILIATION_REQUIRED'))
                with self.assertRaises(ResourceError):
                    with store._atomic() as db:db.execute("UPDATE ex_wallet_financial_epochs SET epoch=0 WHERE instance='exchange' AND alias='wallet'")
                with self.assertRaises(ResourceError):
                    with store._atomic() as db:db.execute('DELETE FROM ex_wallet_financial_epochs')
                with sqlite3.connect(path) as db:
                    db.execute('DROP TRIGGER ex_financial_epoch_no_delete');db.execute('DELETE FROM ex_wallet_financial_epochs')
                from mercatura.errors import FinancialSafetyError
                with self.assertRaises(FinancialSafetyError):store.financial_operation('exchange','old')

    def test_eligibility_loss_holds_only_the_related_credit(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            deposit,details=accounts.ExchangeAccountingTests().prepare(store)
            store.credit_request('exchange','deposit','credit',deposit,details)
            store.record_financial_operation('exchange','deposit','unrelated','WITHDRAWAL',dict(units=10))
            evaluation=store.settlement('exchange','deposit',deposit['txid'],deposit['vout'])
            evaluation.pop('observed_tip');evaluation.update(eligible=False,state='PENDING',observed_confirmations=23)
            store.record_settlements('exchange','deposit',[evaluation],'b'*64)
            self.assertEqual(store.financial_operation('exchange','credit')['state'],'RECONCILIATION_REQUIRED')
            self.assertEqual(store.financial_operation('exchange','unrelated')['state'],'PENDING')
            self.assertTrue(store.financial_hold_exists('exchange','deposit'))

    def test_original_verified_presence_transition_releases_only_that_operation(self):
        # Store-level transition test; does not claim a live Core execution.
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            helper=withdrawals.ExchangeWithdrawalTests();helper.prepare(store);helper.prepare(store,'unrelated')
            claim=store.claim_withdrawal('exchange','withdraw')
            store.hold_withdrawal('exchange',claim)
            store.record_accounting_report('exchange','deposit',dict(status='RECONCILIATION_REQUIRED'))
            store.transition_withdrawal('exchange',claim,('RECONCILIATION_REQUIRED',),'SUBMITTED',txid='a'*64,fee=1)
            self.assertEqual(store.financial_operation('exchange','withdraw')['state'],'PENDING')
            self.assertEqual(store.financial_operation('exchange','unrelated')['state'],'RECONCILIATION_REQUIRED')

    def predecessor(self,path):
        with sqlite3.connect(path) as db:
            for statement in SQLiteExchangeStore._schema_v10:db.execute(statement)
            scope=network_scope(network_parameters('regtest'));endpoint=canonical(dict(scope=scope,host='127.0.0.1',port=12345,scheme='http',wallet=None))
            db.execute('INSERT INTO ex_instances VALUES (?,?)',('exchange',canonical(scope)))
            db.execute('INSERT INTO ex_nodes VALUES (?,?,?)',('exchange','node',endpoint))
            db.execute('INSERT INTO ex_wallets VALUES (?,?,?,?,?,?,?,?,NULL)',('exchange','wallet','node','wallet','synthetic-anchor','["hot"]','online_signer',endpoint))
            db.execute("INSERT INTO ex_financial_ops VALUES ('exchange','old','wallet','WITHDRAWAL','{\"units\":100}','PENDING',NULL,NULL,0,0)")
            db.execute("INSERT INTO ex_withdrawals(instance,operation,approved,state,raw) VALUES ('exchange','old','{}','AUTHORIZED','synthetic-signed-evidence')")
            db.execute("INSERT INTO ex_event_sequence_guard VALUES (1,0,'READY')")
            for statement in SQLiteExchangeStore._schema_v10:
                name=statement.split()[2]
                if name!='ex_storage_counts':db.execute('INSERT INTO ex_storage_counts VALUES (?,(SELECT count(*) FROM '+name+'))',(name,))
            db.execute('PRAGMA application_id='+str(APPLICATION_ID));db.execute('PRAGMA user_version=10')
        path.chmod(0o600)

    def test_version10_failure_rolls_back_added_column_and_preserves_evidence(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db';self.predecessor(path)
            class Broken(SQLiteExchangeStore):_indexes=SQLiteExchangeStore._indexes+('INVALID MIGRATION STATEMENT',)
            with self.assertRaises(ResourceError):Broken(path)
            with sqlite3.connect(path) as db:
                self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],10)
                self.assertNotIn('reconciliation_epoch',[row[1] for row in db.execute('PRAGMA table_info(ex_financial_ops)')])
                self.assertEqual(db.execute('SELECT raw FROM ex_withdrawals').fetchone()[0],'synthetic-signed-evidence')
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store._db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)
                self.assertEqual(store.financial_operation('exchange','old')['state'],'PENDING')
                self.assertEqual(store.withdrawal('exchange','old')['raw'],'synthetic-signed-evidence')
                store.record_accounting_report('exchange','wallet',dict(status='RECONCILIATION_REQUIRED'))
                plan=[row[3] for row in store._db.execute("EXPLAIN QUERY PLAN SELECT 1 FROM ex_financial_ops WHERE instance=? AND alias=? AND reconciliation_epoch<? AND state IN ('PENDING','SETTLED') LIMIT 1",('exchange','wallet',1))]
                self.assertTrue(any('ex_financial_held_epoch' in row for row in plan))


if __name__=='__main__':unittest.main()
