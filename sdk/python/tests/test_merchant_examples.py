# SPDX-License-Identifier: MIT
"""Execute offline/default behavior and injected checkout against qualified APIs."""
import json
from pathlib import Path
import runpy
import socket
import unittest
from unittest.mock import patch
from mercatura.amounts import Amount
from mercatura.errors import MercaturaError
from mercatura.merchant import MerchantProcessor,ProcessorPolicy,ProcessorMode,MerchantAccessAdmin,MerchantPermission as P
import test_merchant_invoices as fixture
ROOT=Path(__file__).resolve().parents[3]


class MerchantExampleTests(unittest.TestCase):
    def example(self):return runpy.run_path(str(ROOT/'examples/python_merchant_checkout.py'))

    def test_import_and_default_demo_have_no_network_or_financial_effect(self):
        with patch.object(socket,'socket',side_effect=AssertionError('offline example opened socket')):
            demo=self.example()['offline_demo']()
        self.assertEqual(demo['amount_base_units'],'1250');self.assertTrue(demo['notification_authenticated'])
        self.assertFalse(demo['spending_authorized']);self.assertFalse(demo['finality_guaranteed'])

    def checkout(self):
        f=fixture.MerchantInvoiceTests();f.setUp();self.addCleanup(f.tearDown)
        processor=MerchantProcessor(f.merchants,'example');processor.configure('b',ProcessorPolicy(ProcessorMode.SINGLE_MERCHANT),authorize=True)
        processor.assign_wallet('b',f.issuer.binding.wallet_id,('monitor','issue'),authorize=True)
        client=MerchantAccessAdmin(processor).grant('b','checkout','g',(P.READ,P.ISSUE,P.MUTATE_INVOICE),authorize=True)
        return f,client,self.example()['create_checkout']

    def test_injected_checkout_recovers_original_and_exact_payment_payload(self):
        f,client,create=self.checkout()
        first,payload=create(client,f.service,'order','reference',Amount(1250),authorize=True)
        second,repeated=create(client,f.service,'order','reference',Amount(1250),authorize=True)
        self.assertEqual(first,second);self.assertEqual(payload,repeated);self.assertIn('amount=12.50',payload)
        self.assertEqual(len(f.manager.page()),1)

    def test_checkout_default_does_not_infer_financial_or_issuance_approval(self):
        f,client,create=self.checkout()
        with self.assertRaises(MercaturaError):create(client,f.service,'order','reference',Amount(1250))
        self.assertFalse(f.manager.page())
