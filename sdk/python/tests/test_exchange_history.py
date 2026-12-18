# SPDX-License-Identifier: MIT
"""Normalized history durability tests use SQLite and synthetic observations."""
from pathlib import Path
import sqlite3
import json
import subprocess
import sys
import tempfile
import unittest
from mercatura.exchange import SQLiteExchangeStore,SourceReconciliation
from mercatura.errors import FinancialSafetyError,ResourceError
from test_exchange_deposits import ExchangeDepositTests
from test_exchange_storage import historical_fixture


class HistoryTests(unittest.TestCase):
    def prepare(self,path):
        store=SQLiteExchangeStore(path)
        ExchangeDepositTests().setup_store(store)
        store.finish_allocation('exchange','allocation',dict(synthetic=True))
        store.begin_history('exchange','deposit')
        return store

    def observe(self,store,token,index=1,units=100,status='CONFIRMED'):
        owner=store.allocation('exchange','allocation')
        observation=dict(status=status,confirmations=24 if status=='CONFIRMED' else 0,active_chain=status=='CONFIRMED')
        store.history_observe('exchange','deposit',token,f'{index:064x}',observation,10 if status=='CONFIRMED' else None,
            status!='CONFIRMED',[dict(vout=0,units=units,script=owner['script'],coinbase=False)])

    def test_atomic_identity_recognition_and_immutable_outputs(self):
        with tempfile.TemporaryDirectory() as directory,self.prepare(Path(directory)/'db') as store:
            token=store.history_claim('exchange','deposit')
            self.observe(store,token);self.observe(store,token)
            self.assertEqual(store.history_state('exchange','deposit')['known'],1)
            self.assertEqual(len(store.deposits('exchange','deposit')),1)
            with self.assertRaises(FinancialSafetyError):self.observe(store,token,units=101)
            self.assertEqual(store.deposits('exchange','deposit')[0]['units'],100)
            self.assertEqual(store.history_state('exchange','deposit')['known'],1)

    def test_failed_outbox_rolls_back_native_identity_and_count(self):
        with tempfile.TemporaryDirectory() as directory,self.prepare(Path(directory)/'db') as store:
            token=store.history_claim('exchange','deposit')
            with store._atomic() as db:db.execute("CREATE TRIGGER fail_history BEFORE INSERT ON ex_deposit_events BEGIN SELECT RAISE(ABORT,'fixture'); END")
            with self.assertRaises(ResourceError):self.observe(store,token)
            self.assertEqual(store.history_state('exchange','deposit')['known'],0)
            self.assertFalse(store.history_contains('exchange','deposit',f'{1:064x}'))
            self.assertEqual(store.deposits('exchange','deposit'),())

    def test_read_lease_fencing_and_revision_cas(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store,SQLiteExchangeStore(path) as other:
                old=store.history_claim('exchange','deposit')
                with self.assertRaises(ResourceError):other.history_claim('exchange','deposit')
                with store._atomic() as db:db.execute('UPDATE ex_history_state SET lease=0')
                new=other.history_claim('exchange','deposit')
                with self.assertRaises(ResourceError):self.observe(store,old)
                self.observe(other,new)
                state=other.history_state('exchange','deposit')
                other.history_save('exchange','deposit',new,state['revision'],state['value'])
                with self.assertRaises(ResourceError):other.history_save('exchange','deposit',new,state['revision'],state['value'])
                store.history_release('exchange','deposit',old)
                with self.assertRaises(ResourceError):store.history_claim('exchange','deposit')

    def test_cursor_restart_vacuum_and_corruption_fail_closed(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                token=store.history_claim('exchange','deposit');self.observe(store,token)
                state=store.history_state('exchange','deposit');state['value']['offset']=731
                store.history_save('exchange','deposit',token,state['revision'],state['value'])
                store.history_release('exchange','deposit',token)
            with sqlite3.connect(path) as db:db.execute('VACUUM')
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.history_state('exchange','deposit')['value']['offset'],731)
                self.assertEqual(store.history_state('exchange','deposit')['known'],1)
                with store._atomic() as db:db.execute("UPDATE ex_history_state SET value='{}'")
                with self.assertRaises(FinancialSafetyError):store.history_state('exchange','deposit')

    def test_keyset_pages_and_incremental_core_identity_audit(self):
        with tempfile.TemporaryDirectory() as directory,self.prepare(Path(directory)/'db') as store:
            token=store.history_claim('exchange','deposit')
            for index in range(1,42):self.observe(store,token,index=index,units=index)
            pages=[];after=''
            while True:
                batch=store.history_page('exchange','deposit',after=after,limit=8)
                self.assertLessEqual(len(batch),8);pages.extend(row['txid'] for row in batch)
                if len(batch)<8:break
                after=batch[-1]['txid']
            self.assertEqual(len(set(pages)),41)
            source=SourceReconciliation(store,'exchange','deposit')
            for _ in range(50):
                result=source.advance(maximum_rows=8)
                if result.local_complete:break
            self.assertTrue(result.local_complete);self.assertEqual(int(result.totals['incoming']),861)
            for _ in range(50):
                audit=store.advance_core_audit('exchange','deposit',maximum_rows=8)
                if audit['complete']:break
            self.assertTrue(audit['complete']);self.assertEqual(audit['value']['unexpected'],0)
            self.observe(store,token,index=42,status='UNKNOWN')
            audit=store.advance_core_audit('exchange','deposit',maximum_rows=8)
            self.assertEqual(audit['value']['unknown'],1)
            self.assertFalse(store.history_ready('exchange','deposit',42))

    def test_schema16_migration_preserves_financial_records_and_rebuilds_totals(self):
        from mercatura.exchange.reconciliation import OLD_FIELDS
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                token=store.history_claim('exchange','deposit');self.observe(store,token)
                worker=SourceReconciliation(store,'exchange','deposit')
                for _ in range(20):
                    if worker.advance(maximum_rows=1).local_complete:break
                old=json.dumps({key:worker.state.totals[key] for key in OLD_FIELDS},sort_keys=True,separators=(',',':'))
                digest=store._recon_digest('exchange','deposit','COMPLETE',None,json.loads(old))
                with store._atomic() as db:
                    db.execute("UPDATE ex_recon_state SET totals=?,digest=?,cursor='null',phase='COMPLETE'",(old,digest))
                    for kind,reference,raw in db.execute('SELECT kind,reference,contribution FROM ex_recon_items').fetchall():
                        data=json.loads(raw);data={key:data[key] for key in OLD_FIELDS}
                        db.execute('UPDATE ex_recon_items SET contribution=? WHERE kind=? AND reference=?',(json.dumps(data,sort_keys=True,separators=(',',':')),kind,reference))
                identities=store.deposits('exchange','deposit');events=store.deposit_events('exchange')
            historical_fixture(path,SQLiteExchangeStore._schema_v16,16)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.deposits('exchange','deposit'),identities)
                self.assertEqual(store.deposit_events('exchange'),events)
                worker=SourceReconciliation(store,'exchange','deposit')
                self.assertFalse(worker.state.local_complete)
                for _ in range(20):
                    result=worker.advance(maximum_rows=1)
                    if result.local_complete:break
                self.assertTrue(result.local_complete);self.assertEqual(result.totals['incoming'],'100')
                self.assertEqual(result.totals['internal_incoming'],'0')

    def test_actual_process_exit_rolls_back_native_and_deposit_writes(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path):pass
            code="""import os,sys,sqlite3
from mercatura.exchange import SQLiteExchangeStore
s=SQLiteExchangeStore(sys.argv[1]);token=s.history_claim('exchange','deposit')
owner=s.allocation('exchange','allocation')
def interrupt(action,one,two,database,source):
 if action==sqlite3.SQLITE_INSERT and one=='ex_deposit_events':os._exit(73)
 return sqlite3.SQLITE_OK
s._db.set_authorizer(interrupt)
s.history_observe('exchange','deposit',token,'a'*64,dict(status='CONFIRMED',confirmations=24,active_chain=True),1,False,[dict(vout=0,units=100,script=owner['script'],coinbase=False)])
"""
            result=subprocess.run([sys.executable,'-c',code,str(path)],capture_output=True,timeout=20)
            self.assertEqual(result.returncode,73)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.history_state('exchange','deposit')['known'],0)
                self.assertEqual(store.deposits('exchange','deposit'),())
                # Only read-only monitoring lease expiry is recoverable this way.
                with store._atomic() as db:db.execute('UPDATE ex_history_state SET lease=0')
                token=store.history_claim('exchange','deposit');self.observe(store,token)
                self.assertEqual(len(store.deposits('exchange','deposit')),1)


if __name__=='__main__':unittest.main()
