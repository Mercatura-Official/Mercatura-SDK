# SPDX-License-Identifier: MIT
"""Reject private-owner preview handles in actual public deployment profiles."""
from contextlib import ExitStack
from pathlib import Path
from unittest.mock import Mock
import unittest
from mercatura.addresses import Address
from mercatura.errors import MercaturaError
from mercatura.merchant import (MerchantProcessor,ProcessorPolicy,ProcessorMode,MerchantAccessAdmin,
    MerchantPermission as P,MerchantWalletBinding,IndependentMerchantConsolidation)
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_consolidation import GroupConsolidationPlanner
import test_merchant_invoices as fixture


class MerchantPublicPreviewAccessTests(unittest.TestCase):
    def setUp(self):
        self.f=fixture.MerchantInvoiceTests();self.f.setUp();self.addCleanup(self.f.tearDown)
        self.stack=ExitStack();self.addCleanup(self.stack.close)

    def profile(self,mode,wallet):
        processor=MerchantProcessor(self.f.merchants,mode.value)
        processor.configure('b',ProcessorPolicy(mode),authorize=True)
        processor.assign_wallet('b',wallet,('monitor',),authorize=True)
        return MerchantAccessAdmin(processor).grant('b','reader','v1',(P.READ,),authorize=True)

    def controller(self,groups):
        return IndependentMerchantConsolidation(self.f.merchants,'b',GroupConsolidationPlanner(groups,self.f.provider),
            allowed_destinations=(Address(self.f.fixture.network,2,b'\x19'*32),),authorize=True)

    def test_private_native_owner_handle_is_rejected_in_watch_and_noncustodial(self):
        service=self.controller(GroupManager(self.f.wallet.database,wallet=self.f.wallet))
        self.assertIsNotNone(service.planner.database.vault())
        for mode in (ProcessorMode.WATCH_ONLY_GATEWAY,ProcessorMode.NONCUSTODIAL_PROCESSOR):
            client=self.profile(mode,service.wallet_id)
            with self.assertRaises(MercaturaError):client.finance(service)

    def test_genuine_public_preview_is_available_and_each_call_rechecks_no_owner(self):
        session=self.stack.enter_context(WalletSession.create(WalletKind.WATCH_ONLY,self.f.fixture.network))
        database=self.stack.enter_context(WalletDatabase(Path(self.f.fixture.temp.name)/'watch-preview.sqlite',identity=session.identity))
        groups=GroupManager(database,native=self.f.native)
        self.f.merchants.bind_wallet('b',MerchantWalletBinding(database.identity.wallet_id,self.f.fixture.network,'WATCH_ONLY',database.identity.wallet_id,('monitor',)),authorize=True)
        service=self.controller(groups);service.preview=Mock(return_value='public-only-quote')
        for mode in (ProcessorMode.WATCH_ONLY_GATEWAY,ProcessorMode.NONCUSTODIAL_PROCESSOR):
            api=self.profile(mode,service.wallet_id).finance(service)
            self.assertEqual(api.preview(),'public-only-quote')
            groups.wallet=self.f.wallet
            try:
                with self.assertRaises(MercaturaError):api.preview()
            finally:groups.wallet=None
        self.assertIsNone(database.vault());self.assertEqual(service.preview.call_count,2)
