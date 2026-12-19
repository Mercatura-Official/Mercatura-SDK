# SPDX-License-Identifier: MIT
"""Per-call revocation, least authority and independent public issuance records."""
from dataclasses import FrozenInstanceError
from pathlib import Path
from unittest.mock import patch
import unittest
from mercatura.amounts import Amount
from mercatura.errors import MercaturaError,ExecutionState
from mercatura.events import SQLiteEventStore
from mercatura.merchant import (MerchantAccessAdmin,MerchantPermission as P,MerchantClient,MerchantInvoiceAPI,
    MerchantProcessor,ProcessorPolicy,ProcessorMode,MerchantEventStream,WatchOnlyMerchantIssuer,
    MerchantAddressAllocator,InvoiceService,MerchantMonitorAPI)
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
import test_merchant_invoices as invoice_fixture


class MerchantAPITests(unittest.TestCase):
    def setUp(self):
        self.f=invoice_fixture.MerchantInvoiceTests();self.f.setUp();self.addCleanup(self.f.tearDown)
        self.processor=MerchantProcessor(self.f.merchants,'api')
        self.scope=self.processor.configure('b',ProcessorPolicy(ProcessorMode.SINGLE_MERCHANT,'approved-spending'),authorize=True)
        self.processor.assign_wallet('b',self.f.issuer.binding.wallet_id,('monitor','issue'),authorize=True)
        self.admin=MerchantAccessAdmin(self.processor)

    def grant(self,actor='checkout',permissions=(P.READ,P.ISSUE,P.MUTATE_INVOICE)):
        return self.admin.grant('b',actor,'v1',permissions,authorize=True)

    def test_read_without_issuer_and_explicit_creation(self):
        client=self.grant();api=client.issuer(self.f.service)
        with self.assertRaises(MercaturaError):api.create('invoice','order',Amount(100))
        invoice=api.create('invoice','order',Amount(100),authorize=True)
        observer=self.grant('observer',(P.READ,))
        self.f.wallet.lock();self.assertEqual(observer.invoice('invoice'),invoice)
        self.assertEqual(observer.invoices(),(invoice,))
        with self.assertRaises(MercaturaError):observer.issuer(self.f.service)
        self.assertIsNone(observer.invoice('foreign'))

    def test_each_call_reloads_revocation_and_old_grant_cannot_be_reactivated(self):
        client=self.grant();api=client.issuer(self.f.service)
        self.admin.revoke('b','checkout','v1',authorize=True)
        for call in (lambda:client.invoices(),lambda:api.create('invoice','order',Amount(1),authorize=True)):
            with self.assertRaises(MercaturaError) as denied:call()
            self.assertEqual(denied.exception.execution_state,ExecutionState.NOT_SUBMITTED)
        with self.assertRaises(MercaturaError):self.grant()
        self.assertFalse(self.f.manager.page())

    def test_grants_are_immutable_not_credentials_and_fail_unknown_contexts(self):
        client=self.grant()
        self.assertEqual(self.grant(),client)
        with self.assertRaises(MercaturaError):self.grant(permissions=(P.READ,))
        with self.assertRaises(MercaturaError):self.admin.grant('b','a','x',(P.READ,))
        with self.assertRaises(MercaturaError):MerchantClient(self.scope,'unknown','v1').invoices()
        with self.assertRaises(FrozenInstanceError):client.actor='other'
        for invalid in ((),(P.READ,P.READ),('READ',),[P.READ]):
            with self.assertRaises(MercaturaError):self.admin.grant('b','bad','v1',invalid,authorize=True)

    def test_permissions_separate_sign_submit_and_financial_authorization(self):
        signer=self.grant('signer',(P.SIGN,))
        signer.require(P.SIGN)
        for p in (P.SUBMIT,P.AUTHORIZE_REFUND,P.ISSUE,P.MONITOR,P.EVENTS):
            with self.assertRaises(MercaturaError):signer.require(p)
        notifications=self.grant('notifications',(P.EVENTS,P.NOTIFY))
        for p in (P.SIGN,P.SUBMIT,P.AUTHORIZE_TREASURY):
            with self.assertRaises(MercaturaError):notifications.require(p)

    def test_watch_and_noncustodial_cannot_grant_financial_authority(self):
        for mode in (ProcessorMode.WATCH_ONLY_GATEWAY,ProcessorMode.NONCUSTODIAL_PROCESSOR):
            processor=MerchantProcessor(self.f.merchants,mode.value)
            processor.configure('b',ProcessorPolicy(mode),authorize=True);admin=MerchantAccessAdmin(processor)
            for p in (P.SIGN,P.SUBMIT,P.AUTHORIZE_REFUND,P.RECONCILE):
                with self.assertRaises(MercaturaError):admin.grant('b','a','g',(p,),authorize=True)
            admin.grant('b','observer','g',(P.READ,P.MONITOR),authorize=True)
            if mode==ProcessorMode.WATCH_ONLY_GATEWAY:
                with self.assertRaises(MercaturaError):admin.grant('b','issuer','g',(P.ISSUE,),authorize=True)

    def test_retirement_keeps_read_history_but_blocks_new_issuance(self):
        client=self.grant();api=client.issuer(self.f.service)
        original=api.create('invoice','order',Amount(100),authorize=True)
        self.f.merchants.retire('b',authorize=True)
        self.assertEqual(client.invoice('invoice'),original)
        with self.assertRaises(MercaturaError):api.create('new','new',Amount(1),authorize=True)

    def test_consumer_names_separate_actors_and_grants_and_revocation(self):
        self.f.service.create('invoice','order',Amount(100),authorize=True)
        path=Path(self.f.fixture.temp.name)/'events.sqlite'
        with SQLiteEventStore(path,MerchantEventStream.identity(self.f.merchants,'b')) as events:
            a=self.grant('a',(P.EVENTS,P.NOTIFY)).events(events);b=self.grant('b',(P.EVENTS,)).events(events)
            a.publish();a.subscribe('checkout');b.subscribe('checkout')
            first=a.read('checkout')[0];self.assertEqual(b.read('checkout')[0].event_id,first.event_id)
            a.acknowledge('checkout',first.sequence);self.assertTrue(b.read('checkout'))
            self.admin.revoke('b','a','v1',authorize=True)
            with self.assertRaises(MercaturaError):a.read('checkout')
            a.close_subscription('checkout')

    def test_owner_side_standard_issuance_records_watch_local_proof_without_keys(self):
        with WalletSession.create(WalletKind.WATCH_ONLY,self.f.fixture.network) as session,WalletDatabase(Path(self.f.fixture.temp.name)/'public.sqlite',identity=session.identity) as db:
            public=AddressManager(db);issuer=WatchOnlyMerchantIssuer(self.f.issuer,public)
            self.f.merchants.bind_wallet('b',issuer.binding,authorize=True)
            service=InvoiceService(MerchantAddressAllocator(self.f.merchants,'b',issuer),self.f.provider)
            invoice=service.create('watch','watch-order',Amount(123),authorize=True)
            proof=self.f.merchants.allocation('b','watch')
            self.assertEqual(invoice.wallet_id,db.identity.wallet_id);self.assertIsNone(db.vault())
            self.assertEqual(public.lookup(invoice.address.script_pub_key).sequence,1)
            self.assertEqual(self.f.manager.lookup(invoice.address.script_pub_key).address,invoice.address.text)
            self.assertEqual(service.create('watch','watch-order',Amount(123),authorize=True),invoice)

    def test_missing_private_original_cannot_become_recovery_issuance(self):
        with WalletSession.create(WalletKind.WATCH_ONLY,self.f.fixture.network) as session,WalletDatabase(Path(self.f.fixture.temp.name)/'public.sqlite',identity=session.identity) as db:
            issuer=WatchOnlyMerchantIssuer(self.f.issuer,AddressManager(db))
            with self.assertRaises(MercaturaError):issuer.recover('missing','STANDARD_PQ',authorize=True)
            self.assertFalse(self.f.manager.page());self.assertFalse(AddressManager(db).page())

    def test_watch_coordinator_requires_same_merchant_owner_and_cannot_enter_gateway(self):
        with WalletSession.create(WalletKind.WATCH_ONLY,self.f.fixture.network) as session,WalletDatabase(Path(self.f.fixture.temp.name)/'public.sqlite',identity=session.identity) as db:
            issuer=WatchOnlyMerchantIssuer(self.f.issuer,AddressManager(db));self.f.merchants.bind_wallet('a',issuer.binding,authorize=True)
            with self.assertRaises(MercaturaError):MerchantAddressAllocator(self.f.merchants,'a',issuer)

    def test_invalid_monitor_and_finance_handles_cannot_cross_scope(self):
        client=self.grant()
        with self.assertRaises(MercaturaError):client.finance(object())
        with self.assertRaises(MercaturaError):MerchantMonitorAPI(client,object())
        with self.assertRaises(MercaturaError):MerchantInvoiceAPI(client,object())
