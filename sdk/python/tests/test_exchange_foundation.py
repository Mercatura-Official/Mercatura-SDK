# SPDX-License-Identifier: MIT
import concurrent.futures
from dataclasses import replace
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from mercatura.errors import CompatibilityError,FinancialSafetyError,ResourceError,ValidationError
from mercatura.exchange import ExchangeIdentity,ExchangePolicy,SQLiteExchangeStore
from mercatura.exchange.models import canonical,network_scope
from mercatura.network import network_parameters


class ExchangeFoundationTests(unittest.TestCase):
    def bind(self,store,name='exchange'):
        identity=ExchangeIdentity(name,network_parameters('regtest'));store.bind_instance(identity)
        store.bind_node(name,'node',dict(scope=network_scope(identity.network),host='127.0.0.1',port=12345,scheme='http',wallet=None))
        return identity

    def test_defaults_and_exact_bounded_records(self):
        policy=ExchangePolicy();self.assertEqual(policy.deposit_confirmations,24)
        self.assertFalse(policy.enable_batching);self.assertFalse(policy.automatic_sweeping)
        for bad in (0,True,-1):
            with self.assertRaises(ValidationError):ExchangePolicy(deposit_confirmations=bad)
        with self.assertRaises(ValidationError):ExchangePolicy(automatic_replenishment=True)
        self.assertTrue(ExchangePolicy(automatic_sweeping=True).automatic_sweeping)
        with self.assertRaises(ValidationError):ExchangePolicy(automatic_sweeping=1)
        with self.assertRaises(ValidationError):ExchangePolicy(automatic_cold_transfers=True)
        with self.assertRaises(ValidationError):canonical(dict(amount=0.01))
        with self.assertRaises(ValidationError):canonical(['x'*4096]*4096)
        self.assertEqual(canonical(dict(units=123)),'{"units":123}')

    def test_reopen_idempotency_conflict_and_isolation(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:
                self.bind(store);self.bind(store,'other')
                one=store.record_operation('exchange','node','op','configuration',dict(customer='opaque-id',units=123))
                self.assertNotIn('opaque-id',repr(one))
                self.assertEqual(store.record_operation('exchange','node','op','configuration',dict(units=123,customer='opaque-id')),one)
                with self.assertRaises(FinancialSafetyError):store.record_operation('exchange','node','op','configuration',dict(units=124))
                store.record_operation('other','node','op','observation',{})
                claim=store.claim('exchange','op');self.assertNotIn(claim.token,repr(claim))
                store.complete_local('exchange',claim)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.operation('exchange','op').state,'COMPLETED')
                self.assertEqual(store.operation('other','op').state,'REQUESTED')
                self.assertEqual([item[1] for item in store.history('exchange','op')],['REQUESTED','CLAIMED','COMPLETED'])

    def test_network_and_node_substitution_rejected(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            identity=self.bind(store)
            with self.assertRaises(CompatibilityError):store.bind_instance(ExchangeIdentity('exchange',network_parameters('mainnet')))
            with self.assertRaises(CompatibilityError):store.bind_node('exchange','node',dict(scope=network_scope(identity.network),host='127.0.0.1',port=12346,scheme='http',wallet=None))
            with self.assertRaises(CompatibilityError):store.bind_instance(ExchangeIdentity('exchange',replace(identity.network,mercaweave_height=0)))

    def test_unknown_schema_and_failed_migration_are_preserved(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'future'
            with SQLiteExchangeStore(path):pass
            with sqlite3.connect(path) as db:db.execute('PRAGMA user_version=99')
            with self.assertRaises(CompatibilityError):SQLiteExchangeStore(path)
            with sqlite3.connect(path) as db:self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],99)
            class Broken(SQLiteExchangeStore):_schema=SQLiteExchangeStore._schema+('INVALID MIGRATION STATEMENT',)
            partial=Path(d)/'partial'
            with self.assertRaises(ResourceError):Broken(partial)
            with sqlite3.connect(partial) as db:
                self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],0)
                self.assertEqual(db.execute("SELECT name FROM sqlite_master WHERE type='table'").fetchall(),[])
            with SQLiteExchangeStore(partial):pass

    def test_concurrent_initialization_and_atomic_worker_claim(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            def initialize(_):
                with SQLiteExchangeStore(path) as store:self.bind(store)
            with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:list(pool.map(initialize,range(4)))
            with SQLiteExchangeStore(path) as store:store.record_operation('exchange','node','op','observation',{})
            script="import sys;from mercatura.exchange import SQLiteExchangeStore;from mercatura.errors import FinancialSafetyError;s=SQLiteExchangeStore(sys.argv[1]);\ntry:s.claim('exchange','op')\nexcept FinancialSafetyError:sys.exit(3)\n"
            processes=[subprocess.Popen([sys.executable,'-c',script,str(path)],stdout=subprocess.PIPE,stderr=subprocess.PIPE) for _ in range(2)]
            codes=[]
            for process in processes:
                out,err=process.communicate(timeout=20);codes.append(process.returncode)
            self.assertEqual(sorted(codes),[0,3])
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.operation('exchange','op').state,'CLAIMED')
                with self.assertRaises(FinancialSafetyError):store.claim('exchange','op')


if __name__=='__main__':unittest.main()
