# SPDX-License-Identifier: MIT
"""Metadata history has no default lifetime quota; operational reads stay bounded."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import tempfile
import unittest
from mercatura.addresses import Address
from mercatura.errors import ResourceError,ValidationError
from mercatura.exchange import SQLiteExchangeStore,StoragePolicy,OfflineCustodyManifest,ConfiguredOfflineVerifier
from mercatura.network import network_parameters
from test_exchange_storage import initialize


class RegistryCapacityTests(unittest.TestCase):
    def setUp(self):
        self.directory=tempfile.TemporaryDirectory();self.addCleanup(self.directory.cleanup)
        self.path=Path(self.directory.name)/'registry.sqlite'
    def wallet(self,store,name):store.bind_wallet('exchange',name,'node',name,'synthetic-public-anchor',('monitoring',),'watch_only')

    def test_metadata_quotas_are_optional_and_explicit_limits_remain_validated(self):
        self.assertIsNone(StoragePolicy().maximum_wallets_per_instance)
        self.assertIsNone(StoragePolicy().maximum_consumers_per_instance)
        self.assertEqual(StoragePolicy(maximum_wallets_per_instance=100000).maximum_wallets_per_instance,100000)
        for value in (0,-1,True,1.5,2**63):
            for key in ('maximum_wallets_per_instance','maximum_consumers_per_instance'):
                with self.assertRaises(ValidationError):StoragePolicy(**{key:value})

    def test_legacy_wallet_materialization_fails_closed_and_keyset_export_is_complete(self):
        with SQLiteExchangeStore(self.path,policy=StoragePolicy(maximum_materialized=2)) as store:
            initialize(store)
            for name in ('a','b','c'):self.wallet(store,name)
            with self.assertRaises(ResourceError):store.wallets('exchange')
            self.assertEqual(store.wallets('exchange','b')[0]['alias'],'b')
            after=None;names=[]
            for _ in range(4):
                page=store.page('wallet_bindings','exchange',after=after,limit=2)
                if not page:break
                names.extend(row['alias'] for row in page);after=page[-1]['cursor']
            self.assertEqual(names,['a','b','c','wallet'])

    def test_explicit_wallet_and_consumer_provisioning_budgets_keep_idempotency(self):
        with SQLiteExchangeStore(self.path,policy=StoragePolicy(maximum_wallets_per_instance=2,maximum_consumers_per_instance=2)) as store:
            initialize(store);self.wallet(store,'second');self.wallet(store,'second')
            with self.assertRaises(ResourceError):self.wallet(store,'third')
            for name in ('a','b','a'):store.subscribe_accounting('exchange',name)
            with self.assertRaises(ResourceError):store.subscribe_accounting('exchange','c')
            self.assertEqual(len(store.page('accounting_consumers','exchange')),2)

    def test_metadata_pages_and_highwater_probe_use_existing_indexes(self):
        with SQLiteExchangeStore(self.path) as store:
            initialize(store)
            for name in ('a','b','c'):store.subscribe_accounting('exchange',name)
            with store._read() as db:
                for sql,args in (('SELECT alias FROM ex_wallets WHERE instance=? AND alias>? ORDER BY alias LIMIT ?',('exchange','',2)),
                        ('SELECT id FROM ex_event_consumers WHERE instance=? AND id>? ORDER BY id LIMIT ?',('exchange','',2)),
                        ('SELECT 1 FROM ex_consumer_offsets WHERE cursor>? LIMIT 1',(0,))):
                    plan=db.execute('EXPLAIN QUERY PLAN '+sql,args).fetchall()
                    self.assertTrue(any('INDEX' in row[3] for row in plan),plan)
                    self.assertFalse(any('TEMP B-TREE' in row[3] for row in plan),plan)

    def test_explicit_resource_admission_is_atomic_across_connections(self):
        policy=StoragePolicy(maximum_wallets_per_instance=2)
        with SQLiteExchangeStore(self.path,policy=policy) as store:initialize(store)
        def add(name):
            with SQLiteExchangeStore(self.path,policy=policy) as store:
                try:self.wallet(store,name);return 1
                except ResourceError:return 0
        with ThreadPoolExecutor(max_workers=2) as pool:self.assertEqual(sum(pool.map(add,('a','b'))),1)

    def test_active_cold_custody_budget_is_preserved(self):
        with SQLiteExchangeStore(self.path,policy=StoragePolicy(maximum_wallets_per_instance=1)) as store:
            initialize(store);network=network_parameters('regtest')
            for index in (1,2):
                address=Address(network,2,bytes([index])*32)
                manifest=OfflineCustodyManifest('custody-'+str(index),address,(address,),'a'*64,'synthetic-recovery-reference','b'*64,1)
                verifier=ConfiguredOfflineVerifier(manifest.digest,operator_id='metadata-fixture',recovery_test_id=manifest.recovery_test_id,assert_offline_isolation_verified=True)
                if index==1:store.bind_custody_profile('exchange',manifest.to_dict(),verifier.verify(manifest))
                else:
                    with self.assertRaises(ResourceError):store.bind_custody_profile('exchange',manifest.to_dict(),verifier.verify(manifest))
