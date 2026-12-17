# SPDX-License-Identifier: MIT
"""Internal custody anchors never become customer deposit identities."""
import concurrent.futures
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch
from mercatura.addresses import Address
from mercatura.errors import CompatibilityError,FinancialSafetyError,ResourceError
from mercatura.exchange import SQLiteExchangeStore
from mercatura.network import network_parameters
from mercatura.exchange.store import SCHEMA_VERSION
import test_exchange_accounting as accounting
from test_exchange_storage import historical_fixture


class InternalDestinationTests(unittest.TestCase):
    def prepare(self,store):
        deposit,details=accounting.ExchangeAccountingTests().prepare(store)
        store.credit_request('exchange','deposit','credit',deposit,details)
        address=Address(network_parameters('regtest'),2,bytes([7])*32)
        store.bind_wallet('exchange','hot','node','hot-wallet',address.text,('hot',),'online_signer')
        return address

    def test_permanent_idempotent_identity_and_restart(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                address=self.prepare(store)
                store.protect_internal_destination('exchange','hot',address)
                store.protect_internal_destination('exchange','hot',address)
                self.assertEqual(store._db.execute('SELECT count(*) FROM ex_internal_anchors').fetchone()[0],1)
                for statement in ('DELETE FROM ex_internal_anchors',"UPDATE ex_internal_anchors SET alias='deposit'"):
                    with self.assertRaises(ResourceError):
                        with store._atomic() as db:db.execute(statement)
            with SQLiteExchangeStore(path) as store:
                store.protect_internal_destination('exchange','hot',address)
                self.assertEqual(store.financial_operation('exchange','credit')['kind'],'DEPOSIT_CREDIT')
                self.assertEqual(len(store.deposits('exchange','deposit')),1)

    def test_anchor_cannot_be_assigned_as_customer_address(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            address=self.prepare(store);store.protect_internal_destination('exchange','hot',address)
            details=dict(alias='deposit',customer='second',policy='STANDARD_PQ',rotate=False,use_preallocated=False,node='node')
            store.reserve_allocation('exchange','another',details,'label')
            with self.assertRaises(FinancialSafetyError):store.associate_allocation('exchange','another',address.text,address.script_pub_key.hex(),None)
            self.assertEqual(store.allocation('exchange','another')['state'],'RESERVED')
            # SQL-level protection also covers future insertion/migration paths.
            with self.assertRaises(ResourceError):
                with store._atomic() as db:db.execute('UPDATE ex_allocations SET script=?,address=? WHERE id=?',(address.script_pub_key.hex(),address.text,'another'))
            self.assertEqual(store.customer_allocation('exchange','opaque')['id'],'allocation')

    def test_preexisting_deposit_and_substituted_wallet_are_rejected(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            address=self.prepare(store)
            with self.assertRaises(CompatibilityError):store.protect_internal_destination('exchange','deposit',address)
            used=Address(network_parameters('regtest'),2,bytes([1])*32)
            store.bind_wallet('exchange','used','node','used-wallet',used.text,('hot',),'online_signer')
            with self.assertRaises(FinancialSafetyError):store.protect_internal_destination('exchange','used',used)
            self.assertEqual(store._db.execute('SELECT count(*) FROM ex_internal_anchors').fetchone()[0],0)

    def test_concurrent_reservations_are_idempotent(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:address=self.prepare(store)
            def protect(_):
                with SQLiteExchangeStore(path) as store:store.protect_internal_destination('exchange','hot',address)
            with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:list(pool.map(protect,range(4)))
            with SQLiteExchangeStore(path) as store:self.assertEqual(store._db.execute('SELECT count(*) FROM ex_internal_anchors').fetchone()[0],1)

    def test_version12_migration_preserves_financial_and_event_identities(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                address=self.prepare(store);credit=store.financial_operation('exchange','credit')
                events=store._db.execute('SELECT sequence,event FROM ex_event_positions ORDER BY sequence').fetchall()
            historical_fixture(path,SQLiteExchangeStore._schema_v12,12)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store._db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)
                self.assertEqual(store.financial_operation('exchange','credit'),credit)
                self.assertEqual(store._db.execute('SELECT sequence,event FROM ex_event_positions ORDER BY sequence').fetchall(),events)
                store.protect_internal_destination('exchange','hot',address)

    def test_failed_and_process_interrupted_migration_roll_back(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:self.prepare(store)
            historical_fixture(path,SQLiteExchangeStore._schema_v12,12)
            connect=sqlite3.connect
            def denied(*args,**kwargs):
                db=connect(*args,**kwargs)
                db.set_authorizer(lambda action,one,*other:sqlite3.SQLITE_DENY if action==sqlite3.SQLITE_CREATE_TRIGGER and one=='ex_internal_anchor_no_delete' else sqlite3.SQLITE_OK)
                return db
            with patch('mercatura.exchange.store.sqlite3.connect',side_effect=denied):
                with self.assertRaises(ResourceError):SQLiteExchangeStore(path)
            with connect(path) as db:self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],12)
            code='''import os,sqlite3,sys
from unittest.mock import patch
from mercatura.exchange import SQLiteExchangeStore
real=sqlite3.connect
def connect(*args,**kwargs):
 db=real(*args,**kwargs)
 def authorize(action,one,*other):
  if action==sqlite3.SQLITE_CREATE_TRIGGER and one=='ex_internal_anchor_no_delete':os._exit(73)
  return sqlite3.SQLITE_OK
 db.set_authorizer(authorize);return db
with patch('mercatura.exchange.store.sqlite3.connect',side_effect=connect):SQLiteExchangeStore(sys.argv[1])
'''
            result=subprocess.run([sys.executable,'-c',code,str(path)],capture_output=True,timeout=20)
            self.assertEqual(result.returncode,73)
            with connect(path) as db:self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],12)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.financial_operation('exchange','credit')['details']['units'],100)
                self.assertEqual(len(store.deposits('exchange','deposit')),1)


if __name__=='__main__':unittest.main()
