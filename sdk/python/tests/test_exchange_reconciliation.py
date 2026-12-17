# SPDX-License-Identifier: MIT
"""Exact bounded source processing, durable continuation and no financial authority."""
from pathlib import Path
import sqlite3
import subprocess
import sys
import random
import tempfile
import unittest
import test_exchange_accounting as accounts
import test_exchange_withdrawals as withdrawals
from mercatura.exchange import SQLiteExchangeStore,SourceReconciliation
from mercatura.errors import FinancialSafetyError,ResourceError


class ReconciliationTests(unittest.TestCase):
    def prepared(self,path):
        store=SQLiteExchangeStore(path);accounts.ExchangeAccountingTests().prepare(store)
        return store
    def finish(self,worker):
        for _ in range(30):
            result=worker.advance(maximum_rows=1)
            if result.local_complete:return result
        self.fail('bounded continuation did not finish')

    def test_source_totals_are_exact_idempotent_and_never_financial_authorization(self):
        with tempfile.TemporaryDirectory() as directory,self.prepared(Path(directory)/'db') as store:
            worker=SourceReconciliation(store,'exchange','deposit')
            state=self.finish(worker)
            self.assertEqual(state.totals['incoming'],'100');self.assertFalse(state.financial_authorization)
            self.assertEqual(worker.advance(maximum_rows=1).totals,state.totals)
            self.assertEqual(store._db.execute('SELECT references_count FROM ex_recon_txrefs').fetchone()[0],1)

    def test_restart_and_earlier_key_insert_cannot_skip_or_double_count(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepared(path) as store:
                store.recognize_deposit('exchange','deposit','allocation','a'*64,1,101,False,dict(status='UNCONFIRMED',confirmations=0,active_chain=False))
                worker=SourceReconciliation(store,'exchange','deposit');self.assertFalse(worker.advance(maximum_rows=1).local_complete)
            with SQLiteExchangeStore(path) as store:
                worker=SourceReconciliation(store,'exchange','deposit')
                store.recognize_deposit('exchange','deposit','allocation','0'*64,0,50,False,dict(status='UNCONFIRMED',confirmations=0,active_chain=False))
                self.assertEqual(self.finish(worker).totals['incoming'],'251')
                store.recognize_deposit('exchange','deposit','allocation','a'*64,0,100,False,dict(status='CONFLICTED',confirmations=-1,active_chain=False))
                self.assertFalse(worker.state.local_complete)
                self.assertEqual(self.finish(worker).totals['incoming'],'151')
                self.assertEqual(store._db.execute('SELECT count(*) FROM ex_recon_items').fetchone()[0],3)

    def test_financial_fee_delta_is_separate_from_customer_charges(self):
        with tempfile.TemporaryDirectory() as directory,self.prepared(Path(directory)/'db') as store:
            withdrawals.ExchangeWithdrawalTests().prepare(store)
            worker=SourceReconciliation(store,'exchange','deposit');self.finish(worker)
            with store._atomic() as db:db.execute("UPDATE ex_financial_ops SET txid=?,network_fee=3,customer_charge=2 WHERE id='withdraw'",('b'*64,))
            state=self.finish(worker)
            self.assertEqual(state.totals['outgoing'],'103');self.assertEqual(state.totals['network_fees'],'3')
            self.assertEqual(state.totals['customer_charges'],'2');self.assertEqual(state.totals['customer_network'],'0')
            self.assertFalse(state.financial_authorization)

    def test_generated_status_updates_match_independent_integer_reference(self):
        with tempfile.TemporaryDirectory() as directory,self.prepared(Path(directory)/'db') as store:
            worker=SourceReconciliation(store,'exchange','deposit');self.finish(worker)
            rng=random.Random(1201);records={}
            for _ in range(100):
                index=rng.randrange(1,21);txid=f'{index:064x}';units=index*7
                status,count,active=rng.choice((('UNCONFIRMED',0,False),('CONFIRMED',24,True),('CONFLICTED',-1,False)))
                store.recognize_deposit('exchange','deposit','allocation',txid,0,units,False,dict(status=status,confirmations=count,active_chain=active))
                records[txid]=(units,count)
                worker.advance(maximum_rows=rng.randrange(1,4))
            result=self.finish(worker)
            self.assertEqual(int(result.totals['incoming']),100+sum(units for units,count in records.values() if count>=0))
            self.assertFalse(result.financial_authorization)

    def test_failed_batch_rolls_back_cursor_items_and_work(self):
        with tempfile.TemporaryDirectory() as directory,self.prepared(Path(directory)/'db') as store:
            worker=SourceReconciliation(store,'exchange','deposit')
            with store._atomic() as db:db.execute("CREATE TRIGGER fixture_fail_recon BEFORE INSERT ON ex_recon_items BEGIN SELECT RAISE(ABORT,'fixture'); END")
            with self.assertRaises(ResourceError):worker.advance(maximum_rows=1)
            self.assertEqual(worker.state.totals['incoming'],'0');self.assertFalse(worker.state.local_complete)
            with store._atomic() as db:db.execute('DROP TRIGGER fixture_fail_recon')
            self.assertEqual(self.finish(worker).totals['incoming'],'100')

    def test_corrupt_cursor_is_not_silently_restarted_or_skipped(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepared(path) as store:
                worker=SourceReconciliation(store,'exchange','deposit')
                with sqlite3.connect(path) as db:db.execute("UPDATE ex_recon_state SET cursor=?",('["'+('f'*64)+'",0]',))
                with self.assertRaises(FinancialSafetyError):worker.advance(maximum_rows=1)

    def test_process_exit_before_progress_commit_recovers_without_duplicate_totals(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepared(path) as store:SourceReconciliation(store,'exchange','deposit')
            code="""import os,sys,sqlite3
from mercatura.exchange import SQLiteExchangeStore,SourceReconciliation
s=SQLiteExchangeStore(sys.argv[1]);w=SourceReconciliation(s,'exchange','deposit')
def authorize(action,one,two,database,source):
 if action==sqlite3.SQLITE_UPDATE and one=='ex_recon_state' and two=='totals':os._exit(73)
 return sqlite3.SQLITE_OK
s._db.set_authorizer(authorize);w.advance(maximum_rows=1)
"""
            result=subprocess.run([sys.executable,'-c',code,str(path)],capture_output=True,timeout=20)
            self.assertEqual(result.returncode,73)
            with SQLiteExchangeStore(path) as store:
                worker=SourceReconciliation(store,'exchange','deposit')
                self.assertEqual(worker.state.totals['incoming'],'0')
                self.assertEqual(self.finish(worker).totals['incoming'],'100')


if __name__=='__main__':unittest.main()
