# SPDX-License-Identifier: MIT
"""Actual SQLite deployment/role isolation and a genuine key-free SDK6 source."""
from concurrent.futures import ThreadPoolExecutor
from dataclasses import FrozenInstanceError
from pathlib import Path
from types import SimpleNamespace
import tempfile
import unittest
from mercatura.addresses import Address
from mercatura.errors import MercaturaError
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.merchant import (MerchantStore,MerchantWalletBinding,MerchantProcessor,ProcessorPolicy,ProcessorMode,
    NativeReceiptSource,MerchantPaymentMonitor,MerchantScope)
from mercatura.network import network_parameters
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.sync import WalletSynchronizer


class MerchantProcessorTests(unittest.TestCase):
    def setUp(self):
        self.directory=tempfile.TemporaryDirectory();self.addCleanup(self.directory.cleanup)
        self.path=Path(self.directory.name)/'processor.sqlite';self.network=network_parameters('regtest')
        self.store=SQLiteExchangeStore(self.path);self.addCleanup(self.store.close)
        self.merchants=MerchantStore(self.store,ExchangeIdentity('processor-unit',self.network))
        for merchant in ('a','b'):
            self.merchants.register(merchant,authorize=True)
            self.merchants.bind_wallet(merchant,MerchantWalletBinding('wallet-'+merchant,self.network,'PRIVATE','source-'+merchant,('monitor','issue','spend')),authorize=True)
        self.processor=MerchantProcessor(self.merchants,'multi')
        self.custodial=ProcessorPolicy(ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR,'explicit-owner-authorization-v1','synthetic-custody-approval')

    def test_custodial_mode_requires_distinct_explicit_custody_and_spending_references(self):
        for args in ((ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR,),
                (ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR,'spending',None),
                (ProcessorMode.NONCUSTODIAL_PROCESSOR,'spending'),(ProcessorMode.WATCH_ONLY_GATEWAY,None,'custody')):
            with self.assertRaises(MercaturaError):ProcessorPolicy(*args)
        self.assertTrue(self.custodial.financial_role_available)
        self.assertFalse(ProcessorPolicy(ProcessorMode.SINGLE_MERCHANT).financial_role_available)

    def test_single_merchant_profile_cannot_silently_become_multi_merchant(self):
        direct=MerchantProcessor(self.merchants,'direct');policy=ProcessorPolicy(ProcessorMode.SINGLE_MERCHANT)
        direct.configure('a',policy,authorize=True)
        with self.assertRaises(MercaturaError):direct.configure('b',policy,authorize=True)
        with self.assertRaises(MercaturaError):direct.configure('b',self.custodial,authorize=True)

    def test_configuration_is_explicit_immutable_and_recovers_original_scope(self):
        with self.assertRaises(MercaturaError):self.processor.configure('a',self.custodial)
        scope=self.processor.configure('a',self.custodial,authorize=True)
        self.assertEqual(self.processor.configure('a',self.custodial,authorize=True),scope)
        with self.assertRaises(MercaturaError):self.processor.configure('a',ProcessorPolicy(ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR,'different','synthetic-custody-approval'),authorize=True)
        with self.assertRaises(FrozenInstanceError):scope.merchant='b'

    def test_wallet_roles_never_exceed_permanent_owner_binding_or_cross_merchant(self):
        scope=self.processor.configure('a',self.custodial,authorize=True)
        self.processor.assign_wallet('a','wallet-a',('monitor','spend'),authorize=True)
        scope.require_wallet_role('wallet-a','spend',active=True)
        with self.assertRaises(MercaturaError):scope.require_wallet_role('wallet-b','spend')
        with self.assertRaises(MercaturaError):self.processor.assign_wallet('a','wallet-a',('offline_sign',),authorize=True)
        with self.assertRaises(MercaturaError):self.processor.assign_wallet('a','wallet-a',('monitor','issue','spend'),authorize=True)
        self.assertEqual(scope.wallet_roles('wallet-a'),('monitor','spend'))

    def test_noncustodial_and_watch_profiles_cannot_gain_financial_roles(self):
        for mode in (ProcessorMode.NONCUSTODIAL_PROCESSOR,ProcessorMode.WATCH_ONLY_GATEWAY):
            processor=MerchantProcessor(self.merchants,mode.value)
            scope=processor.configure('a',ProcessorPolicy(mode),authorize=True)
            processor.assign_wallet('a','wallet-a',('monitor',),authorize=True)
            with self.assertRaises(MercaturaError):processor.assign_wallet('a','wallet-a',('spend',),authorize=True)
            with self.assertRaises(MercaturaError):scope.require_wallet_role('wallet-a','spend')

    def test_monitor_only_binding_cannot_be_promoted_by_custody_profile(self):
        self.merchants.bind_wallet('a',MerchantWalletBinding('read',self.network,'WATCH_ONLY','public-only',('monitor',)),authorize=True)
        self.processor.configure('a',self.custodial,authorize=True)
        with self.assertRaises(MercaturaError):self.processor.assign_wallet('a','read',('spend',),authorize=True)
        self.assertEqual(self.merchants.wallet('a','read')['capabilities'],('monitor',))

    def test_independent_merchants_share_external_names_without_sharing_roles(self):
        for merchant in ('a','b'):
            self.processor.configure(merchant,self.custodial,authorize=True)
            self.processor.assign_wallet(merchant,'wallet-'+merchant,('monitor','spend'),authorize=True)
        a=self.processor.scope('a');b=self.processor.scope('b')
        self.assertNotEqual(a,b)
        self.assertEqual(a.invoices().merchant,'a');self.assertEqual(b.payments().merchant,'b')
        with self.assertRaises(MercaturaError):b.require_wallet_role('wallet-a','spend')

    def test_unconfigured_or_wrong_deployment_scope_fails_closed(self):
        with self.assertRaises(MercaturaError):self.processor.scope('a')
        self.processor.configure('a',self.custodial,authorize=True)
        with self.assertRaises(MercaturaError):MerchantScope(self.merchants,'other','a')

    def test_genuine_watch_source_has_no_vault_and_profile_exposes_no_signer(self):
        processor=MerchantProcessor(self.merchants,'gateway');scope=processor.configure('a',ProcessorPolicy(ProcessorMode.WATCH_ONLY_GATEWAY),authorize=True)
        with WalletSession.create(WalletKind.WATCH_ONLY,self.network) as session,WalletDatabase(Path(self.directory.name)/'public.sqlite',identity=session.identity) as database:
            AddressManager(database).watch('approved-public',Address(self.network,2,b'\x01'*32),authorize=True)
            binding=MerchantWalletBinding(session.identity.wallet_id,self.network,'WATCH_ONLY',session.identity.wallet_id,('monitor',))
            self.merchants.bind_wallet('a',binding,authorize=True)
            processor.assign_wallet('a',binding.wallet_id,('monitor',),authorize=True)
            source=NativeReceiptSource(WalletSynchronizer(database,SimpleNamespace(network=self.network)))
            monitor=scope.monitor(source)
            self.assertIs(type(monitor),MerchantPaymentMonitor);self.assertIsNone(database.vault())
            self.assertFalse(session.readiness.private_key_loaded);self.assertFalse(hasattr(scope,'sign'))
            with self.assertRaises(MercaturaError):scope.require_wallet_role(binding.wallet_id,'spend')

    def test_private_source_is_not_accepted_as_watch_or_noncustodial_source(self):
        # Type-only controlled source demonstrates rejection before synchronization.
        for mode in (ProcessorMode.WATCH_ONLY_GATEWAY,ProcessorMode.NONCUSTODIAL_PROCESSOR):
            processor=MerchantProcessor(self.merchants,mode.value);scope=processor.configure('a',ProcessorPolicy(mode),authorize=True)
            processor.assign_wallet('a','wallet-a',('monitor',),authorize=True)
            source=object.__new__(NativeReceiptSource);source.wallet_id='wallet-a';source.database=SimpleNamespace(identity=SimpleNamespace(kind=WalletKind.PRIVATE))
            with self.assertRaises(MercaturaError):scope.monitor(source)

    def test_retirement_preserves_readonly_identity_and_blocks_new_active_authority(self):
        scope=self.processor.configure('a',self.custodial,authorize=True)
        self.processor.assign_wallet('a','wallet-a',('monitor','spend'),authorize=True)
        self.merchants.retire('a',authorize=True)
        self.assertEqual(self.processor.scope('a'),scope)
        self.assertEqual(scope.invoices().merchant,'a')
        with self.assertRaises(MercaturaError):scope.require_wallet_role('wallet-a','spend',active=True)
        with self.assertRaises(MercaturaError):self.processor.assign_wallet('a','wallet-a',('monitor',),authorize=True)

    def test_concurrent_single_merchant_setup_is_exclusive_across_connections(self):
        stores=[SQLiteExchangeStore(self.path) for _ in range(2)]
        try:
            def configure(i):
                p=MerchantProcessor(MerchantStore(stores[i],self.merchants.identity),'single-race')
                try:p.configure(('a','b')[i],ProcessorPolicy(ProcessorMode.SINGLE_MERCHANT),authorize=True);return 1
                except MercaturaError:return 0
            with ThreadPoolExecutor(max_workers=2) as pool:self.assertEqual(sum(pool.map(configure,range(2))),1)
        finally:
            for store in stores:store.close()

    def test_checkpoint_scope_lookup_is_indexed_without_lifetime_materialization(self):
        from mercatura.merchant.processor import _profile_name
        self.processor.configure('a',self.custodial,authorize=True)
        with self.store._read() as db:
            plan=db.execute('EXPLAIN QUERY PLAN SELECT merchant,value FROM m_checkpoints WHERE instance=? AND name=? ORDER BY merchant LIMIT 1',('processor-unit',_profile_name('multi'))).fetchall()
        self.assertTrue(any('m_checkpoint_lookup' in r[3] for r in plan),plan)
        self.assertFalse(any('TEMP B-TREE' in r[3] for r in plan),plan)
