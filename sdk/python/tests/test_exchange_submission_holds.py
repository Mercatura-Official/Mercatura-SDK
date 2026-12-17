# SPDX-License-Identifier: MIT
"""Local submission handoff remains globally held even after RPC completion."""
from pathlib import Path
import tempfile
import unittest
from mercatura.errors import ResourceError
from mercatura.exchange import SQLiteExchangeStore
import test_exchange_withdrawals as fixtures


class SubmissionHoldTests(unittest.TestCase):
    def prepared(self,store):
        helper=fixtures.ExchangeWithdrawalTests();helper.prepare(store)
        claim=store.claim_withdrawal('exchange','withdraw')
        store.reserve_withdrawal('exchange',claim,helper.candidates(),200,400)
        for before,after in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED')):
            store.transition_withdrawal('exchange',claim,(before,),after,raw='synthetic-signed',txid='e'*64,wtxid='f'*64,fee=6)
        store.transition_withdrawal('exchange',claim,('VALIDATED',),'SUBMISSION_PREPARED',submission='synthetic-evidence')
        return claim

    def test_global_handoff_hold_does_not_expire_or_depend_on_wallet_alias(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                claim=self.prepared(store)
                self.assertTrue(store.financial_hold_exists('exchange','deposit'))
                self.assertTrue(store.financial_hold_exists('exchange','another-wallet'))
                plan=store._db.execute("EXPLAIN QUERY PLAN SELECT 1 FROM ex_withdrawals INDEXED BY ex_submission_pending WHERE instance=? AND state='SUBMISSION_PREPARED' LIMIT 1",('exchange',)).fetchall()
                self.assertIn('ex_submission_pending',str(plan));self.assertNotIn('SCAN ',str(plan))
            with SQLiteExchangeStore(path) as store:
                self.assertTrue(store.financial_hold_exists('exchange','another-wallet'))
                self.assertEqual(store.withdrawal('exchange','withdraw')['raw'],'synthetic-signed')
                store.transition_withdrawal('exchange',claim,('SUBMISSION_PREPARED',),'SUBMITTED')
                self.assertFalse(store.financial_hold_exists('exchange','deposit'))
                self.assertFalse(store.financial_hold_exists('exchange','another-wallet'))

    def test_failed_local_publication_preserves_global_hold_and_signed_evidence(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            claim=self.prepared(store)
            # Simulate failure after remote RPC has completed, before the SDK's
            # publication transaction can finish. No actual financial RPC is used.
            with store._atomic() as db:db.execute("CREATE TRIGGER fixture_fail_publish BEFORE UPDATE OF txid ON ex_financial_ops BEGIN SELECT RAISE(ABORT,'fixture'); END")
            with self.assertRaises(ResourceError):store.transition_withdrawal('exchange',claim,('SUBMISSION_PREPARED',),'SUBMITTED')
            row=store.withdrawal('exchange','withdraw')
            self.assertEqual((row['state'],row['raw'],row['submission']),('SUBMISSION_PREPARED','synthetic-signed','synthetic-evidence'))
            self.assertTrue(store.financial_hold_exists('exchange','another-wallet'))
            self.assertEqual(row['reserved_units'],200)


if __name__=='__main__':unittest.main()
