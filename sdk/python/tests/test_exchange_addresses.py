# SPDX-License-Identifier: MIT
from pathlib import Path
import tempfile
import unittest
import concurrent.futures
import os
import sqlite3
from mercatura.addresses import Address
from mercatura.network import network_parameters
from mercatura.exchange import ExchangeIdentity,SQLiteExchangeStore,AddressAllocation,AddressPolicy
from mercatura.exchange.models import network_scope
from mercatura.exchange.store import APPLICATION_ID,SCHEMA_VERSION
from mercatura.transactions import SubmissionJournal
from mercatura.errors import FinancialSafetyError,CompatibilityError


class ExchangeAddressTests(unittest.TestCase):
    def bind(self,store):
        profile=network_parameters('regtest');store.bind_instance(ExchangeIdentity('exchange',profile))
        store.bind_node('exchange','node',dict(scope=network_scope(profile),host='127.0.0.1',port=1234,scheme='http',wallet=None))
        store.bind_wallet('exchange','deposit','node','wallet',Address(profile,2,bytes(32)).text,('deposit',),'online_signer')
        return profile

    def details(self,customer,**kwargs):
        return dict(kind='allocation',alias='deposit',customer=customer,policy='STANDARD_PQ',rotate=False,use_preallocated=False,node='node',**kwargs)

    def ready(self,store,profile,op,value):
        address=Address(profile,2,bytes([value])*32)
        store.associate_allocation('exchange',op,address.text,address.script_pub_key.hex(),None)
        store.plan_allocation_backup('exchange',op,dict(node_path='/fixture'))
        store.finish_allocation('exchange',op,dict(digest='fixture'))
        return address

    def test_reserved_customer_and_immutable_request_survive_restart(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:
                profile=self.bind(store);row,new=store.reserve_allocation('exchange','op',self.details('opaque-a'),'opaque-label')
                self.assertTrue(new);self.assertEqual(row['state'],'RESERVED')
            with SQLiteExchangeStore(path) as store:
                self.assertFalse(store.reserve_allocation('exchange','op',self.details('opaque-a'),'opaque-label')[1])
                with self.assertRaises(FinancialSafetyError):store.reserve_allocation('exchange','op',self.details('opaque-b'),'label')
                with self.assertRaises(FinancialSafetyError):store.reserve_allocation('exchange','other',self.details('opaque-a'),'label')
                self.ready(store,profile,'op',1)
                row,new=store.reserve_allocation('exchange','lookup',self.details('opaque-a'),'label')
                self.assertFalse(new);self.assertEqual(row['id'],'op')
                rotate=self.details('opaque-a');rotate['rotate']=True
                store.reserve_allocation('exchange','rotation',rotate,'rotation-label')
                self.assertEqual(store.allocation('exchange','op')['customer'],'opaque-a')
                with self.assertRaises(FinancialSafetyError):self.ready(store,profile,'rotation',1)

    def test_pool_consumption_is_one_time_and_never_reassigns(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            profile=self.bind(store)
            store.reserve_allocation('exchange','pool',self.details(None),'pool-label')
            address=self.ready(store,profile,'pool',2)
            receipt=AddressAllocation('pool',None,'deposit',AddressPolicy.STANDARD_PQ,address,None)
            with self.assertRaises(FinancialSafetyError):_ = receipt.address
            details=self.details('opaque-a');details['use_preallocated']=True
            self.assertFalse(store.reserve_allocation('exchange','assign',details,'label')[1])
            self.assertEqual(store.allocation('exchange','pool')['customer'],'opaque-a')
            details=self.details('opaque-b');details['node']='different'
            with self.assertRaises(CompatibilityError):store.reserve_allocation('exchange','wrong-node',details,'label')
            details=self.details('opaque-b');details['use_preallocated']=True
            from mercatura.errors import ResourceError
            with self.assertRaises(ResourceError):store.reserve_allocation('exchange','steal',details,'label')

    def test_address_reconciliation_cannot_release_other_mutations(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            scope={'fixture':'scope'}
            journal.prepare('issue','wallet_mutation',dict(scope=scope,method='getnewaddress'))
            journal.record('issue','AMBIGUOUS')
            with self.assertRaises(FinancialSafetyError):journal._reconcile_address_issuance('issue',{},'getnewaddress')
            journal._reconcile_address_issuance('issue',scope,'getnewaddress')
            self.assertFalse(journal.has_unresolved())
            journal.prepare('broadcast','broadcast',dict(scope=scope,method='getnewaddress'))
            with self.assertRaises(FinancialSafetyError):journal._reconcile_address_issuance('broadcast',scope,'getnewaddress')
            with self.assertRaises(FinancialSafetyError):journal._reconcile_address_issuance('issue',scope,'backupwallet')

    def test_version_two_migration_preserves_wallet_bindings(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:self.bind(store)
            with sqlite3.connect(path) as db:
                for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v2):]):db.execute('DROP TABLE '+statement.split()[2])
                db.execute('PRAGMA user_version=2')
            with SQLiteExchangeStore(path) as store:
                self.bind(store)
                self.assertEqual(store.wallets('exchange')[0]['wallet'],'wallet')
            with sqlite3.connect(path) as db:self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)

    def test_concurrent_customer_reservation_has_one_issuance_owner(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:self.bind(store)
            def reserve(index):
                with SQLiteExchangeStore(path) as store:
                    try:return store.reserve_allocation('exchange','op-'+str(index),self.details('same-customer'),'label-'+str(index))[1]
                    except FinancialSafetyError:return False
            with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
                self.assertEqual(sum(pool.map(reserve,range(4))),1)


if __name__=='__main__':unittest.main()
