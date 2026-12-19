# SPDX-License-Identifier: MIT
"""Permission denial precedes the existing financial controller; no live funds."""
import unittest
from unittest.mock import Mock
from mercatura.errors import MercaturaError
from mercatura.merchant import MerchantAccessAdmin,MerchantPermission as P,MerchantProcessor,ProcessorPolicy,ProcessorMode,MerchantClient
import test_merchant_refunds as fixture


class MerchantFinancialAPITests(unittest.TestCase):
    def setUp(self):
        self.f=fixture.MerchantRefundTests();self.f.setUp();self.addCleanup(self.f.tearDown)
        self.processor=MerchantProcessor(self.f.merchants,'api-finance')
        self.scope=self.processor.configure('b',ProcessorPolicy(ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR,'approved','owner-ref'),authorize=True)
        self.processor.assign_wallet('b','finance',('monitor','spend'),authorize=True)
        self.admin=MerchantAccessAdmin(self.processor);self.f.engine._approval_id='approved'
        self.f.service.sign=Mock();self.f.service.broadcast=Mock();self.f.service.authorize=Mock();self.f.service.reconcile=Mock()
    def client(self,*permissions):return self.admin.grant('b','actor','g',permissions,authorize=True)

    def test_signer_cannot_submit_or_authorize_and_authorize_flag_not_inferred(self):
        api=self.client(P.SIGN).finance(self.f.service)
        api.sign('original','claim')
        self.f.service.sign.assert_called_once_with('original','claim',authorize=False)
        with self.assertRaises(MercaturaError):api.broadcast('original','claim',authorize=True)
        with self.assertRaises(MercaturaError):api.authorize_refund('new','invoice',authorize=True)
        self.f.service.broadcast.assert_not_called();self.f.service.authorize.assert_not_called()

    def test_revoked_bound_finance_handle_never_reaches_controller(self):
        api=self.client(P.SIGN).finance(self.f.service)
        self.admin.revoke('b','actor','g',authorize=True)
        with self.assertRaises(MercaturaError):api.sign('original','claim',authorize=True)
        self.f.service.sign.assert_not_called()

    def test_read_balance_does_not_need_signer_grant(self):
        api=self.client(P.READ).finance(self.f.service)
        self.assertEqual(api.balance('invoice').available_units,100)
        with self.assertRaises(MercaturaError):api.sign('original','claim',authorize=True)
        self.f.service.sign.assert_not_called()

    def test_policy_reference_mismatch_fails_before_existing_authorization(self):
        api=self.client(P.AUTHORIZE_REFUND).finance(self.f.service);self.f.engine._approval_id='other'
        with self.assertRaises(MercaturaError):api.authorize_refund('new','invoice',authorize=True)
        self.f.service.authorize.assert_not_called()

    def test_retirement_permits_original_reconciliation_but_no_new_signing(self):
        api=self.client(P.RECONCILE,P.SIGN).finance(self.f.service)
        self.f.merchants.retire('b',authorize=True)
        api.reconcile('original','claim');self.f.service.reconcile.assert_called_once()
        with self.assertRaises(MercaturaError):api.sign('original','claim',authorize=True)
        self.f.service.sign.assert_not_called()

    def test_foreign_scope_cannot_bind_financial_handle(self):
        self.f.merchants.register('other',authorize=True)
        scope=self.processor.configure('other',ProcessorPolicy(ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR,'approved','other-owner'),authorize=True)
        client=self.admin.grant('other','actor','g',(P.READ,),authorize=True)
        with self.assertRaises(MercaturaError):client.finance(self.f.service)

    def test_gateway_cannot_receive_a_private_financial_controller_even_with_read_role(self):
        processor=MerchantProcessor(self.f.merchants,'keyfree')
        processor.configure('b',ProcessorPolicy(ProcessorMode.WATCH_ONLY_GATEWAY),authorize=True)
        processor.assign_wallet('b','finance',('monitor',),authorize=True)
        client=MerchantAccessAdmin(processor).grant('b','observer','g',(P.READ,),authorize=True)
        with self.assertRaises(MercaturaError):client.finance(self.f.service)
