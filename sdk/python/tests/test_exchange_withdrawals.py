# SPDX-License-Identifier: MIT
import concurrent.futures
from pathlib import Path
import sqlite3
import tempfile
import unittest
import test_exchange_accounting as helpers
from mercatura.exchange import SQLiteExchangeStore
from mercatura.exchange.models import OperationClaim
from mercatura.errors import FinancialSafetyError


class ExchangeWithdrawalTests(unittest.TestCase):
    def test_default_approval_requires_explicit_sdk_guard_and_rejects_fabricated_evidence(self):
        from mercatura.exchange import ExplicitApprovalPolicy,WithdrawalLimits
        from mercatura.errors import ValidationError
        from mercatura.amounts import Amount
        policy=ExplicitApprovalPolicy()
        self.assertEqual(policy.approvers({},None),('explicit-owner',))
        with self.assertRaises(ValidationError):policy.approvers({},dict(authorized=True))
        with self.assertRaises(ValidationError):WithdrawalLimits(maximum_pending=Amount(0))

    def prepare(self,store,operation='withdraw'):
        if not store.wallets('exchange'):helpers.ExchangeAccountingTests().prepare(store)
        details=dict(units=100,maximum_network_fee=100)
        store.record_financial_operation('exchange','deposit',operation,'WITHDRAWAL',details)
        deposit=store.deposits('exchange','deposit')[0]
        approved=dict(details,genesis=deposit['genesis'],wallet_alias='deposit')
        store.authorize_withdrawal('exchange',operation,approved)
        return approved

    def candidates(self):return [dict(txid='c'*64,vout=0,units=300,script='5220'+'00'*32),dict(txid='d'*64,vout=0,units=300,script='5220'+'01'*32)]

    def test_claims_and_reservations_are_durable_and_exclusive(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:
                self.prepare(store);self.prepare(store,'second')
                claim=store.claim_withdrawal('exchange','withdraw')
                first=store.reserve_withdrawal('exchange',claim,self.candidates(),200,400)
                with self.assertRaises(FinancialSafetyError):store.claim_withdrawal('exchange','withdraw')
                other=store.claim_withdrawal('exchange','second')
                second=store.reserve_withdrawal('exchange',other,self.candidates(),200,400)
                self.assertNotEqual(first['inputs'],second['inputs'])
                self.prepare(store,'third');third=store.claim_withdrawal('exchange','third')
                with self.assertRaises(FinancialSafetyError):store.reserve_withdrawal('exchange',third,self.candidates(),200,400)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.withdrawal('exchange','withdraw')['state'],'RESERVED')
                with self.assertRaises(FinancialSafetyError):store.claim_withdrawal('exchange','withdraw')
                with self.assertRaises(FinancialSafetyError):store.cancel_withdrawal('exchange',OperationClaim('withdraw','0'*32))

    def test_signed_identity_precedes_submission_and_ambiguity_keeps_inputs(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            self.prepare(store);claim=store.claim_withdrawal('exchange','withdraw')
            store.reserve_withdrawal('exchange',claim,self.candidates(),200,400)
            for previous,current in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED')):
                store.transition_withdrawal('exchange',claim,(previous,),current,raw='fixture',txid='e'*64,wtxid='f'*64,fee=6)
            store.transition_withdrawal('exchange',claim,('VALIDATED',),'SUBMISSION_PREPARED',submission='journal-op')
            store.hold_withdrawal('exchange',claim)
            with self.assertRaises(FinancialSafetyError):store.cancel_withdrawal('exchange',claim)
            row=store.withdrawal('exchange','withdraw')
            self.assertEqual((row['raw'],row['txid'],row['submission']),('fixture','e'*64,'journal-op'))
            self.assertEqual(row['reserved_units'],200)
            self.assertEqual(store._db.execute('SELECT count(*) FROM ex_input_reservations').fetchone()[0],1)

    def test_known_unsubmitted_cancellation_releases_reservations(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            self.prepare(store);claim=store.claim_withdrawal('exchange','withdraw')
            store.reserve_withdrawal('exchange',claim,self.candidates(),200,400)
            store.cancel_withdrawal('exchange',claim)
            self.assertEqual(store.withdrawal('exchange','withdraw')['state'],'CANCELLED')
            self.assertEqual(store._db.execute('SELECT count(*) FROM ex_input_reservations').fetchone()[0],0)

    def test_concurrent_claim_and_immutable_settings(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:
                self.prepare(store);store.bind_withdrawal_settings('exchange',dict(limit=100))
                with self.assertRaises(FinancialSafetyError):store.bind_withdrawal_settings('exchange',dict(limit=200))
            def claim(_):
                with SQLiteExchangeStore(path) as store:
                    try:store.claim_withdrawal('exchange','withdraw');return 1
                    except FinancialSafetyError:return 0
            with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:self.assertEqual(sum(pool.map(claim,range(4))),1)

    def test_version_six_migration_preserves_financial_records(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:helpers.ExchangeAccountingTests().prepare(store)
            with sqlite3.connect(path) as db:
                for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v6):]):db.execute('DROP TABLE '+statement.split()[2])
                db.execute('PRAGMA user_version=6')
            with SQLiteExchangeStore(path) as store:
                self.assertTrue(store.settlements('exchange','deposit')[0]['eligible'])
                self.prepare(store)
                self.assertEqual(store.withdrawal('exchange','withdraw')['state'],'AUTHORIZED')


if __name__=='__main__':unittest.main()
