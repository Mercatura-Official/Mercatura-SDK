# SPDX-License-Identifier: MIT
from pathlib import Path
import tempfile
import unittest
import sqlite3
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.exchange.models import network_scope
from mercatura.addresses import Address
from mercatura.network import network_parameters
from mercatura.errors import ResourceError,FinancialSafetyError


class ExchangeDepositTests(unittest.TestCase):
    def setup_store(self,store):
        profile=network_parameters('regtest');store.bind_instance(ExchangeIdentity('exchange',profile))
        store.bind_node('exchange','node',dict(scope=network_scope(profile),host='127.0.0.1',port=1234,scheme='http',wallet=None))
        store.bind_wallet('exchange','deposit','node','wallet',Address(profile,2,bytes(32)).text,('deposit',),'online_signer')
        details=dict(alias='deposit',customer='opaque',policy='STANDARD_PQ',rotate=False,use_preallocated=False,node='node')
        store.reserve_allocation('exchange','allocation',details,'label')
        address=Address(profile,2,bytes([1])*32)
        store.associate_allocation('exchange','allocation',address.text,address.script_pub_key.hex(),None)

    def recognize(self,store,index=0,units=100,observation=None):
        store.recognize_deposit('exchange','deposit','allocation','a'*64,index,units,False,observation or dict(status='UNCONFIRMED',confirmations=0,active_chain=False))

    def test_output_identity_exact_amount_and_status_event_deduplication(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            self.setup_store(store);self.recognize(store);self.recognize(store)
            self.recognize(store,1,101)
            self.assertEqual(sum(v['units'] for v in store.deposits('exchange','deposit')),201)
            self.assertEqual(len(store.deposit_events('exchange')),2)
            self.recognize(store,observation=dict(status='UNKNOWN',confirmations=None,active_chain=None))
            self.assertEqual(len(store.deposit_events('exchange')),3)
            with self.assertRaises(FinancialSafetyError):self.recognize(store,units=102)
            self.assertEqual(store.deposits('exchange','deposit')[0]['units'],100)

    def test_recognition_and_event_write_roll_back_together(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            self.setup_store(store)
            # Fault at the actual outbox boundary, after the deposit INSERT.
            with store._atomic() as db:db.execute("CREATE TRIGGER fixture_fail BEFORE INSERT ON ex_deposit_events BEGIN SELECT RAISE(ABORT,'fixture'); END")
            with self.assertRaises(ResourceError):self.recognize(store)
            self.assertEqual(store.deposits('exchange','deposit'),())
            with store._atomic() as db:db.execute('DROP TRIGGER fixture_fail')
            self.recognize(store)
            self.assertEqual(len(store.deposit_events('exchange')),1)

    def test_monitor_policy_and_durable_suspension(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:
                self.setup_store(store);store.bind_monitor('exchange','deposit',dict(start_height=0))
                with self.assertRaises(FinancialSafetyError):store.bind_monitor('exchange','deposit',dict(start_height=10))
                store.update_monitor('exchange','deposit',status='RECONCILIATION_REQUIRED')
                self.recognize(store)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.monitor('exchange','deposit')['status'],'RECONCILIATION_REQUIRED')
                self.assertEqual(len(store.deposit_events('exchange')),1)

    def test_version_three_migration_preserves_allocations(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:self.setup_store(store)
            with sqlite3.connect(path) as db:
                for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v3):]):db.execute('DROP TABLE '+statement.split()[2])
                db.execute('PRAGMA user_version=3')
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.allocation('exchange','allocation')['customer'],'opaque')
                self.recognize(store)
                self.assertEqual(len(store.deposit_events('exchange')),1)

    def test_durable_eligibility_revocation_and_policy_identity(self):
        from mercatura.exchange import ConfirmationPolicy
        from mercatura.amounts import Amount
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            self.setup_store(store)
            store.bind_monitor('exchange','deposit',dict(start_height=0))
            policy=ConfirmationPolicy();store.bind_settlement_policy('exchange','deposit',policy.to_dict())
            with self.assertRaises(FinancialSafetyError):store.bind_settlement_policy('exchange','deposit',ConfirmationPolicy(48).to_dict())
            observation=dict(status='CONFIRMED',confirmations=24,active_chain=True)
            self.recognize(store,observation=observation)
            def evaluate():
                deposit=store.deposits('exchange','deposit')[0]
                return dict(genesis=deposit['genesis'],txid=deposit['txid'],vout=deposit['vout'],**policy.evaluate(Amount(100),deposit['observation'],accounting_ready=True))
            with self.assertRaises(FinancialSafetyError):store.record_settlements('exchange','deposit',[evaluate()],'b'*64)
            store.update_monitor('exchange','deposit',status='READY',tip='b'*64)
            store.record_settlements('exchange','deposit',[evaluate()],'b'*64)
            self.assertTrue(store.settlements('exchange','deposit')[0]['eligible'])
            count=len(store.deposit_events('exchange'))
            store.record_settlements('exchange','deposit',[evaluate()],'b'*64)
            self.assertEqual(len(store.deposit_events('exchange')),count)
            self.recognize(store,observation=dict(status='CONFIRMED',confirmations=23,active_chain=True))
            store.record_settlements('exchange','deposit',[evaluate()],'b'*64)
            self.assertEqual(store.deposit_events('exchange')[-1]['kind'],'DEPOSIT_ELIGIBILITY_REVOKED')
            store.suspend_settlements('exchange','deposit')
            self.assertEqual(store.settlements('exchange','deposit')[0]['state'],'SUSPENDED')

    def test_version_four_migration_preserves_monitor_and_deposits(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:
                self.setup_store(store);self.recognize(store)
                store.bind_monitor('exchange','deposit',dict(start_height=0))
            with sqlite3.connect(path) as db:
                for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v4):]):db.execute('DROP TABLE '+statement.split()[2])
                db.execute('PRAGMA user_version=4')
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.monitor('exchange','deposit')['status'],'RECONCILING')
                self.assertEqual(len(store.deposits('exchange','deposit')),1)
                self.assertEqual(len(store.deposit_events('exchange')),1)


if __name__=='__main__':unittest.main()
