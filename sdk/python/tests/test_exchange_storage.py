# SPDX-License-Identifier: MIT
"""Storage budgets, indexed historical pages and financial-identity preservation."""
from dataclasses import replace
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch
from mercatura.errors import ResourceError,ValidationError
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.exchange.store import StoragePolicy,SCHEMA_VERSION
from mercatura.exchange.models import network_scope
from mercatura.network import network_parameters


def initialize(store):
    identity=ExchangeIdentity('exchange',network_parameters('regtest'))
    store.bind_instance(identity)
    store.bind_node('exchange','node',dict(scope=network_scope(identity.network),host='127.0.0.1',port=12345,scheme='http',wallet=None))
    store.bind_wallet('exchange','wallet','node','wallet','synthetic-public-anchor',('deposit','hot'),'online_signer')


class StorageTests(unittest.TestCase):
    def test_policy_validation_and_optional_quotas_preserve_identity(self):
        for kwargs in (dict(page_size=0),dict(maximum_page_size=True),dict(maximum_database_bytes=1),dict(minimum_free_bytes=-1),dict(warning_used_percent=96),dict(record_quotas=(('not_a_table',1),)),dict(record_quotas=(('ex_operations',True),))):
            with self.assertRaises(ValidationError):StoragePolicy(**kwargs)
        policy=StoragePolicy(record_quotas=(('ex_operations',1),))
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path,policy=policy) as store:
                initialize(store)
                store.record_operation('exchange','node','a','observation',{})
                # Idempotency remains available at a full quota.
                store.record_operation('exchange','node','a','observation',{})
                with self.assertRaises(ResourceError):store.record_operation('exchange','node','b','observation',{})
                self.assertEqual(store.storage_status()['record_counts']['ex_operations'],1)
            with SQLiteExchangeStore(path) as store:
                store.record_operation('exchange','node','b','observation',{})
                self.assertEqual(store.operation('exchange','a').state,'REQUESTED')
                self.assertEqual(store.storage_status()['record_counts']['ex_operations'],2)

    def test_keyset_pages_order_isolation_and_query_plan(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db',policy=StoragePolicy(page_size=2)) as store:
            initialize(store)
            for operation in ('z','a','c','b','d'):store.record_operation('exchange','node',operation,'observation',dict(units=3))
            cursor=None;seen=[]
            while True:
                page=store.page('operations','exchange',after=cursor)
                if not page:break
                seen.extend(row['id'] for row in page);cursor=page[-1]['cursor']
            self.assertEqual(seen,['a','b','c','d','z'])
            self.assertFalse(store.page('operations','other'))
            for kwargs in (dict(limit=0),dict(limit=65537),dict(after=('a',1)),dict(after=(False,))):
                with self.assertRaises(ValidationError):store.page('operations','exchange',**kwargs)
            plan=store._db.execute('EXPLAIN QUERY PLAN SELECT txid,vout FROM ex_deposits WHERE instance=? AND alias=? AND (txid,vout)>(?,?) ORDER BY txid,vout LIMIT ?',('exchange','wallet','0',0,2)).fetchall()
            self.assertTrue(any('ex_deposit_wallet' in row[3] for row in plan),plan)
            self.assertFalse(any('TEMP B-TREE' in row[3] for row in plan),plan)

    def test_schema8_upgrade_and_failed_migration_rollback(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            # Exact old schema, meaningful immutable operation and claim evidence.
            with sqlite3.connect(path) as db:
                for statement in SQLiteExchangeStore._schema_v8:db.execute(statement)
                db.execute('PRAGMA application_id=1296390211')
                db.execute('PRAGMA user_version=8')
            path.chmod(0o600)
            from mercatura.exchange.store import APPLICATION_ID
            with sqlite3.connect(path) as db:
                db.execute('PRAGMA application_id='+str(APPLICATION_ID))
                identity=ExchangeIdentity('exchange',network_parameters('regtest'))
                import json
                from mercatura.exchange.models import canonical
                scope=canonical(network_scope(identity.network))
                db.execute('INSERT INTO ex_instances VALUES (?,?)',('exchange',scope))
                endpoint=canonical(dict(scope=network_scope(identity.network),host='127.0.0.1',port=12345,scheme='http',wallet=None))
                db.execute('INSERT INTO ex_nodes VALUES (?,?,?)',('exchange','node',endpoint))
                db.execute("INSERT INTO ex_operations VALUES ('exchange','original','node','observation','{}','CLAIMED','durable-owner')")
            class Broken(SQLiteExchangeStore):
                _indexes=SQLiteExchangeStore._indexes+('INVALID MIGRATION STATEMENT',)
            with self.assertRaises(ResourceError):Broken(path)
            with sqlite3.connect(path) as db:
                self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],8)
                self.assertIsNone(db.execute("SELECT name FROM sqlite_master WHERE name='ex_storage_counts'").fetchone())
                self.assertEqual(db.execute('SELECT state,owner FROM ex_operations').fetchone(),('CLAIMED','durable-owner'))
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store._db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)
                self.assertEqual(store.page('operations','exchange')[0]['owner'],'durable-owner')
                self.assertEqual(store.storage_status()['record_counts']['ex_operations'],1)

    def test_process_interruption_during_schema8_migration(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            from mercatura.exchange.store import APPLICATION_ID
            with sqlite3.connect(path) as db:
                for statement in SQLiteExchangeStore._schema_v8:db.execute(statement)
                db.execute('PRAGMA application_id='+str(APPLICATION_ID));db.execute('PRAGMA user_version=8')
                db.execute("INSERT INTO ex_instances VALUES ('permanent-identity','{}')")
            path.chmod(0o600)
            code="""import os,sys
from contextlib import contextmanager
from mercatura.exchange import SQLiteExchangeStore
class Interrupted(SQLiteExchangeStore):
 @contextmanager
 def _atomic(self):
  with super()._atomic() as db:
   yield db
   os._exit(73)
Interrupted(sys.argv[1])
"""
            result=subprocess.run([sys.executable,'-c',code,str(path)],capture_output=True,timeout=20)
            self.assertEqual(result.returncode,73)
            # SQLite hot-journal recovery preserves the entire previous schema.
            with sqlite3.connect(path) as db:
                self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],8)
                self.assertEqual(db.execute('SELECT id FROM ex_instances').fetchall(),[('permanent-identity',)])
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.storage_status()['record_counts']['ex_instances'],1)
                self.assertEqual(store._db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)

    def test_disk_budget_and_database_full_rollback(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path,policy=StoragePolicy(maximum_database_bytes=1048576)) as store:
                initialize(store);store.record_operation('exchange','node','durable','observation',{})
                claim=store.claim('exchange','durable')
                # Simulate a low available-space preflight without changing the disk.
                usage=type('Usage',(),dict(total=1000000,used=999999,free=1))()
                with patch('mercatura.exchange.store.shutil.disk_usage',return_value=usage):
                    with self.assertRaises(ResourceError):store.record_operation('exchange','node','no-space','observation',{})
                    self.assertEqual(store.storage_status()['status'],'CRITICAL')
                self.assertIsNone(store.operation('exchange','no-space'))
                # Actual SQLITE_FULL during a multi-row transaction, not a mocked error.
                before=store.storage_status()['record_counts']['ex_operations']
                with self.assertRaises(ResourceError):
                    with store._atomic() as db:
                        for i in range(100):db.execute("INSERT INTO ex_operations VALUES (?,?,?,'observation',?,'REQUESTED',NULL)",('exchange','large'+str(i),'node','x'*20000))
                self.assertEqual(store.storage_status()['record_counts']['ex_operations'],before)
                self.assertEqual(store.operation('exchange','durable').state,'CLAIMED')
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.operation('exchange','durable').state,'CLAIMED')
                store.complete_local('exchange',claim)
                store.record_operation('exchange','node','after-recovery','observation',{})


if __name__=='__main__':unittest.main()
