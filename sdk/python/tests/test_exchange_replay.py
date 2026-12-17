# SPDX-License-Identifier: MIT
"""Bounded consumer replay preserves durable history, ordering and acknowledgements."""
from pathlib import Path
import sqlite3
import subprocess
import sys
import concurrent.futures
import tempfile
import unittest
import test_exchange_accounting as helpers
from mercatura.exchange import SQLiteExchangeStore
from mercatura.errors import FinancialSafetyError,ResourceError


class ReplayTests(unittest.TestCase):
    def prepare(self,path):
        store=SQLiteExchangeStore(path)
        helpers.ExchangeAccountingTests().prepare(store)
        return store

    def test_new_consumer_replays_without_rewriting_history_and_vacuum(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                store.subscribe_accounting('exchange','original')
                events=store.accounting_events('exchange','original')
                for event in events:store.acknowledge_accounting('exchange','original',event['event_id'])
                self.assertFalse(store.deposit_events('exchange'))
                before=store._db.execute('SELECT id,acknowledged FROM ex_deposit_events ORDER BY id').fetchall()
                stable=store._db.execute('SELECT sequence,event FROM ex_event_positions ORDER BY sequence').fetchall()
                store.subscribe_accounting('exchange','new')
                self.assertEqual(store._db.execute('SELECT id,acknowledged FROM ex_deposit_events ORDER BY id').fetchall(),before)
                self.assertEqual(len(store.deposit_events('exchange')),len(events))
                first=store.accounting_events('exchange','new',limit=1)
                self.assertFalse(first[0]['replay'])
                self.assertTrue(store.accounting_events('exchange','new',limit=1)[0]['replay'])
                store._db.execute('VACUUM')
                self.assertEqual(store._db.execute('SELECT sequence,event FROM ex_event_positions ORDER BY sequence').fetchall(),stable)
                store.acknowledge_accounting('exchange','new',first[0]['event_id'])
                store.acknowledge_accounting('exchange','new',first[0]['event_id'])
                second=store.accounting_events('exchange','new',limit=1)
                self.assertNotEqual(second[0]['event_id'],first[0]['event_id'])
            with SQLiteExchangeStore(path) as store:
                self.assertTrue(store.accounting_events('exchange','new')[0]['replay'])
                store.acknowledge_accounting('exchange','new',second[0]['event_id'])
                self.assertFalse(store.accounting_events('exchange','new'))
                self.assertFalse(store.deposit_events('exchange'))
                self.assertEqual(store.storage_status()['record_counts']['ex_replay_pending'],0)
                self.assertEqual(store.storage_status()['record_counts']['ex_event_delivery'],4)

    def test_out_of_order_ack_does_not_skip_pending_or_deliver_new_work(self):
        with tempfile.TemporaryDirectory() as directory,self.prepare(Path(directory)/'db') as store:
            store.subscribe_accounting('exchange','ledger')
            events=store.accounting_events('exchange','ledger',limit=2)
            self.assertEqual(len(events),2)
            store.acknowledge_accounting('exchange','ledger',events[1]['event_id'])
            repeated=store.accounting_events('exchange','ledger',limit=1)
            self.assertEqual([x['event_id'] for x in repeated],[events[0]['event_id']])
            self.assertTrue(repeated[0]['replay'])
            with self.assertRaises(FinancialSafetyError):store.acknowledge_accounting('exchange','ledger','unknown')
            store.acknowledge_accounting('exchange','ledger',events[0]['event_id'])
            self.assertFalse(store.accounting_events('exchange','ledger'))

    def test_process_exit_after_delivery_commit_redelivers_stable_identifiers(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                store.subscribe_accounting('exchange','ledger')
                expected=[row[0] for row in store._db.execute('SELECT event FROM ex_event_positions ORDER BY sequence')]
            code="import os,sys;from mercatura.exchange import SQLiteExchangeStore;s=SQLiteExchangeStore(sys.argv[1]);s.accounting_events('exchange','ledger');os._exit(73)"
            result=subprocess.run([sys.executable,'-c',code,str(path)],capture_output=True,timeout=20)
            self.assertEqual(result.returncode,73)
            with SQLiteExchangeStore(path) as store:
                events=store.accounting_events('exchange','ledger')
                self.assertEqual([e['event_id'] for e in events],expected)
                self.assertTrue(all(e['replay'] for e in events))
                for event in events:store.acknowledge_accounting('exchange','ledger',event['event_id'])
                self.assertFalse(store.accounting_events('exchange','ledger'))

    def test_process_exit_during_acknowledgement_rolls_back_only_that_ack(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                store.subscribe_accounting('exchange','ledger')
                events=store.accounting_events('exchange','ledger')
                store.acknowledge_accounting('exchange','ledger',events[0]['event_id'])
                target=events[1]['event_id']
            code="""import os,sys
from contextlib import contextmanager
from mercatura.exchange import SQLiteExchangeStore
class Interrupted(SQLiteExchangeStore):
 crash=False
 @contextmanager
 def _atomic(self):
  with super()._atomic() as db:
   yield db
   if self.crash:os._exit(73)
s=Interrupted(sys.argv[1]);s.crash=True
s.acknowledge_accounting('exchange','ledger',sys.argv[2])
"""
            result=subprocess.run([sys.executable,'-c',code,str(path),target],capture_output=True,timeout=20)
            self.assertEqual(result.returncode,73)
            with SQLiteExchangeStore(path) as store:
                pending=store.accounting_events('exchange','ledger')
                self.assertEqual([e['event_id'] for e in pending],[target]);self.assertTrue(pending[0]['replay'])
                store.acknowledge_accounting('exchange','ledger',target)
                self.assertFalse(store.accounting_events('exchange','ledger'))

    def test_sequence_is_immutable_and_exhaustion_rolls_back_event_and_deposit(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                before=store.storage_status()['record_counts']
                for sql in ('DELETE FROM ex_event_positions WHERE sequence=1','UPDATE ex_event_positions SET sequence=100 WHERE sequence=1'):
                    with self.assertRaises(ResourceError):
                        with store._atomic() as db:db.execute(sql)
                with sqlite3.connect(path) as db:
                    db.execute("UPDATE sqlite_sequence SET seq=9223372036854775807 WHERE name='ex_event_positions'")
                with self.assertRaises(ResourceError):
                    store.recognize_deposit('exchange','deposit','allocation','a'*64,1,100,False,dict(status='UNCONFIRMED',confirmations=0,active_chain=False))
                self.assertEqual(store.storage_status()['record_counts'],before)
                self.assertEqual(len(store.deposits('exchange','deposit')),1)
                self.assertEqual(len(store.deposit_events('exchange')),2)

    def test_invalid_explicit_sequence_values_rollback_whole_event(self):
        with tempfile.TemporaryDirectory() as directory,self.prepare(Path(directory)/'db') as store:
            deposit=store.deposits('exchange','deposit')[0]
            before=store.storage_status()['record_counts']
            for sequence in (0,-1,0.5):
                with self.assertRaises(ResourceError):
                    with store._atomic() as db:
                        db.execute('DROP TRIGGER ex_event_position')
                        db.execute("INSERT INTO ex_deposit_events(id,instance,genesis,txid,vout,kind,payload) VALUES ('invalid-position','exchange',?,?,0,'DEPOSIT_DETECTED','{}')",(deposit['genesis'],deposit['txid']))
                        db.execute("INSERT INTO ex_event_positions(sequence,event,instance) VALUES (?,'invalid-position','exchange')",(sequence,))
                self.assertEqual(store.storage_status()['record_counts'],before)
                self.assertIsNone(store._db.execute("SELECT id FROM ex_deposit_events WHERE id='invalid-position'").fetchone())

    def test_missing_sequence_is_detected_and_financial_gate_is_durably_held(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                with sqlite3.connect(path) as db:
                    db.execute('DROP TRIGGER ex_sequence_no_delete')
                    db.execute('DELETE FROM ex_event_positions WHERE sequence=1')
                with self.assertRaises(FinancialSafetyError):store.deposit_events('exchange')
                with self.assertRaises(FinancialSafetyError):store.record_operation('exchange','node','forbidden','observation',{})
                with sqlite3.connect(path) as db:
                    self.assertEqual(db.execute('SELECT status FROM ex_event_sequence_guard').fetchone()[0],'RECONCILIATION_REQUIRED')
                    self.assertEqual(db.execute("SELECT count(*) FROM ex_operations WHERE id='forbidden'").fetchone()[0],0)
            with self.assertRaises(FinancialSafetyError):SQLiteExchangeStore(path)

    def test_invalid_cursor_and_unrelated_ack_are_rejected(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                store.subscribe_accounting('exchange','ledger');store.subscribe_accounting('exchange','other')
                event=store.accounting_events('exchange','ledger',limit=1)[0]
                with self.assertRaises(FinancialSafetyError):store.acknowledge_accounting('exchange','other',event['event_id'])
                with sqlite3.connect(path) as db:db.execute("UPDATE ex_consumer_offsets SET cursor=0 WHERE consumer='ledger'")
                with self.assertRaises(FinancialSafetyError):store.accounting_events('exchange','ledger')
                with self.assertRaises(FinancialSafetyError):store.acknowledge_accounting('exchange','ledger',event['event_id'])

    def test_concurrent_creation_allocates_distinct_committed_sequences(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                before=store._db.execute('SELECT max(sequence) FROM ex_event_positions').fetchone()[0]
            def create(index):
                with SQLiteExchangeStore(path) as worker:
                    worker.recognize_deposit('exchange','deposit','allocation','a'*64,index,100,False,dict(status='UNCONFIRMED',confirmations=0,active_chain=False))
            with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:list(pool.map(create,(1,2)))
            with SQLiteExchangeStore(path) as store:
                rows=store._db.execute('SELECT sequence,event FROM ex_event_positions WHERE sequence>? ORDER BY sequence',(before,)).fetchall()
                self.assertEqual(len(rows),2);self.assertEqual(len(set(row[0] for row in rows)),2)
                self.assertEqual(len(set(row[1] for row in rows)),2)
                self.assertEqual(store._db.execute('SELECT high_water FROM ex_event_sequence_guard').fetchone()[0],rows[-1][0])

    def test_ack_batch_rolls_back_all_on_unrelated_event(self):
        with tempfile.TemporaryDirectory() as directory,self.prepare(Path(directory)/'db') as store:
            store.subscribe_accounting('exchange','ledger')
            events=store.accounting_events('exchange','ledger')
            with self.assertRaises(FinancialSafetyError):store.acknowledge_accounting_batch('exchange','ledger',(events[0]['event_id'],'not-delivered'))
            self.assertEqual(len(store.accounting_events('exchange','ledger')),2)
            store.acknowledge_accounting_batch('exchange','ledger',tuple(e['event_id'] for e in events))
            self.assertFalse(store.accounting_events('exchange','ledger'))
            store.acknowledge_accounting_batch('exchange','ledger',tuple(e['event_id'] for e in events))

    def test_version9_migration_retains_acked_prefix_and_pending_delivery(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with self.prepare(path) as store:
                store.subscribe_accounting('exchange','ledger')
                events=store.accounting_events('exchange','ledger')
                store.acknowledge_accounting('exchange','ledger',events[0]['event_id'])
                prefix=store._db.execute('SELECT sequence,event FROM ex_event_positions ORDER BY sequence').fetchall()
                # Recreate the exact version9 predecessor; retained old delivery rows
                # represent an acknowledgement plus an interrupted at-least-once read.
                with store._atomic() as db:
                    db.execute('DROP TRIGGER ex_event_position')
                    for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v9):]):
                        name=statement.split()[2];db.execute('DROP TABLE '+name)
                        db.execute('DELETE FROM ex_storage_counts WHERE name=?',(name,))
                    db.execute('DROP INDEX ex_delivery_pending');db.execute('PRAGMA user_version=9')
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store._db.execute('SELECT sequence,event FROM ex_event_positions ORDER BY sequence').fetchall(),prefix)
                pending=store.accounting_events('exchange','ledger')
                self.assertEqual([x['event_id'] for x in pending],[events[1]['event_id']])
                self.assertTrue(pending[0]['replay'])
                store.acknowledge_accounting('exchange','ledger',pending[0]['event_id'])
                self.assertFalse(store.accounting_events('exchange','ledger'))
                self.assertFalse(store.deposit_events('exchange'))


if __name__=='__main__':unittest.main()
