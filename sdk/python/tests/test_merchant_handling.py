# SPDX-License-Identifier: MIT
from dataclasses import replace
import json
import sqlite3
import unittest
from unittest.mock import patch
import test_merchant_settlement as settlement_fixture
from mercatura.amounts import Amount
from mercatura.errors import MercaturaError
from mercatura.exchange import SQLiteExchangeStore
from mercatura.merchant import (InvoiceHandlingPolicy,InvoicePaymentHandling,MerchantSettlementEngine,
    MerchantPaymentMonitor,MerchantStore,InvoiceState)


class MerchantHandlingTests(unittest.TestCase):
    def setUp(self):
        self.base=settlement_fixture.MerchantSettlementTests();self.base.setUp()
        self.receipts=self.base.receipts;self.handler=InvoicePaymentHandling(self.base.engine)
        self.base.height(6)
    def tearDown(self):self.base.tearDown()
    def finish(self,maximum_rows=16):
        for _ in range(120):
            value=self.handler.step(maximum_rows=maximum_rows)
            self.assertLessEqual(value['processed'],maximum_rows)
            if value['complete']:return
        self.fail('bounded invoice handling incomplete')

    def test_multiple_partial_and_mempool_exact_keep_settlement_distinct(self):
        self.receipts.observe('a',40);self.finish()
        partial=self.handler.snapshot('invoice')
        self.assertEqual((partial.funding,partial.remaining_requested_units),('PARTIAL',60))
        self.receipts.observe('b',60,status='UNCONFIRMED');self.finish()
        exact=self.handler.snapshot('invoice')
        self.assertEqual((exact.funding,exact.current_active_units,exact.current_settled_units),('EXACT',100,40))
        self.assertFalse(exact.to_dict()['fulfillment_authorized'])
        self.assertEqual(exact.requested,Amount(100))

    def test_excess_and_replay_preserve_original_obligation_and_all_money(self):
        self.receipts.observe('a',120);self.finish()
        first=self.handler.snapshot('invoice');self.finish()
        self.assertEqual((first.funding,first.excess_units,first.ever_observed_units),('EXCESS',20,120))
        self.assertIn('EXCESS_REQUIRES_REVIEW',first.review_reasons)
        self.assertEqual(self.handler.snapshot('invoice'),first)
        self.assertEqual(self.receipts.monitor.get('invoice').amount,Amount(100))
        with self.handler.store._read() as db:
            self.assertEqual(db.execute("SELECT count(*) FROM m_outbox WHERE kind='EXCESS_PAYMENT'").fetchone()[0],1)
            self.assertEqual(db.execute('SELECT count(*) FROM m_refunds').fetchone()[0],0)

    def test_expired_unpaid_is_distinct_from_erased_ownership(self):
        self.finish();view=self.handler.snapshot('invoice',now=2800)
        self.assertEqual((view.funding,view.timing,view.remaining_requested_units),('UNPAID','EXPIRED_UNPAID',100))
        self.assertEqual(self.receipts.fixture.merchants.allocation('b','invoice').address,self.receipts.address)

    def test_late_receipt_after_expiry_and_retirement_is_preserved_for_review(self):
        fixture=self.receipts.fixture
        fixture.service.expire('invoice',now=2800,authorize=True)
        fixture.merchants.retire('b',authorize=True)
        with patch('time.time',return_value=3000):
            self.receipts.observe('a',100);self.finish()
        value=self.handler.snapshot('invoice',now=3000)
        self.assertEqual((value.funding,value.timing,value.ever_late_units),('EXACT','LATE_DISCOVERY',100))
        self.assertIn('LATE_DISCOVERY_REQUIRES_REVIEW',value.review_reasons)
        self.assertEqual(fixture.service.get('invoice').state,InvoiceState.EXPIRED)
        record=self.receipts.monitor.payments('invoice')[0]
        self.assertFalse(record['original']['broadcast_time_known'])
        self.assertFalse(value.to_dict()['refund_authorized'])

    def test_expired_partial_does_not_discount_original_obligation(self):
        self.receipts.observe('a',40);self.finish()
        value=self.handler.snapshot('invoice',now=2800)
        self.assertEqual(value.remaining_requested_units,60)
        self.assertIn('EXPIRED_PARTIAL_PAYMENT',value.review_reasons)
        self.assertEqual(value.requested,Amount(100))

    def test_explicit_handling_policy_is_immutable_idempotent_and_never_spending_authority(self):
        service=self.receipts.fixture.service;policy=InvoiceHandlingPolicy('ACCEPT','ACCEPT')
        invoice=service.create('accepted','accepted-order',Amount(10),lifetime_seconds=10,handling_policy=policy,authorize=True)
        self.assertEqual(invoice,service.create('accepted','accepted-order',Amount(10),lifetime_seconds=10,handling_policy=policy,authorize=True))
        with self.assertRaises(MercaturaError):service.create('accepted','accepted-order',Amount(10),lifetime_seconds=10,handling_policy=InvoiceHandlingPolicy(),authorize=True)
        address=invoice.address;sequence=self.receipts.db.address_lookup(address.script_pub_key)[0]
        with patch('time.time',return_value=1020):
            self.receipts.observe('c',20,sequence=sequence);self.finish()
        value=self.handler.snapshot('accepted',now=1020)
        self.assertEqual((value.requested.units,value.current_active_units,value.excess_units),(10,20,10))
        self.assertFalse(value.review_reasons)
        self.assertFalse(value.to_dict()['spending_authorized'])
        self.assertEqual(self.handler.policy('accepted'),policy)
        with self.assertRaises(MercaturaError):
            with self.handler.store._atomic() as db:db.execute("UPDATE m_invoice_handling SET policy='{}'")

    def test_conflict_and_restoration_do_not_reuse_ever_observed_as_current_payment(self):
        self.receipts.observe('a',100);self.finish()
        self.receipts.observe('a',100,status='CONFLICTED');self.finish()
        value=self.handler.snapshot('invoice')
        self.assertEqual((value.ever_observed_units,value.current_active_units,value.remaining_requested_units),(100,0,100))
        self.assertIn('REORGANIZED_RECEIPT_HISTORY',value.review_reasons)
        self.receipts.observe('a',100,status='UNCONFIRMED');self.finish()
        value=self.handler.snapshot('invoice')
        self.assertEqual((value.ever_observed_units,value.current_active_units,value.current_settled_units),(100,100,0))
        self.assertEqual(len(self.receipts.monitor.payments('invoice')),1)

    def test_incomplete_source_has_unknown_funding_instead_of_fabricated_unpaid(self):
        self.receipts.observe('a',100);self.finish();self.receipts.ready=False
        self.assertFalse(self.handler.step()['complete'])
        value=self.handler.snapshot('invoice')
        self.assertEqual((value.funding,value.known_active_units),('UNKNOWN',100))
        self.assertIsNone(value.current_active_units);self.assertIsNone(value.remaining_requested_units)

    def test_schema20_atomic_upgrade_preserves_legacy_policy_receipts_and_bounded_backfill(self):
        # Construct legacy20 receipt semantics without producing21 activity events.
        with patch('mercatura.merchant.handling.update_activity',return_value=None):
            self.receipts.observe('a',100);self.receipts.finish()
        fixture=self.receipts.fixture.fixture;path=fixture.path;fixture.store.close()
        with sqlite3.connect(path) as db:
            for sql in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v20):]):
                name=sql.split()[2];db.execute('DROP TABLE '+name);db.execute('DELETE FROM ex_storage_counts WHERE name=?',(name,))
            db.execute('PRAGMA user_version=20')
        import mercatura.exchange.store as module
        with patch.object(module,'MERCHANT_HANDLING_SCHEMA',module.MERCHANT_HANDLING_SCHEMA+('INVALID SQL',)):
            with self.assertRaises(MercaturaError):SQLiteExchangeStore(path)
        with sqlite3.connect(path) as db:
            self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],20)
            self.assertIsNone(db.execute("SELECT 1 FROM sqlite_master WHERE name='m_receipt_activity'").fetchone())
        fixture.store=SQLiteExchangeStore(path);merchants=MerchantStore(fixture.store,fixture.identity)
        self.receipts.monitor=MerchantPaymentMonitor(merchants,'b',self.receipts.source)
        self.base.engine=MerchantSettlementEngine(self.receipts.monitor);self.handler=InvoicePaymentHandling(self.base.engine)
        self.finish(maximum_rows=1)
        self.assertEqual(self.handler.snapshot('invoice').current_active_units,100)
        self.assertEqual(self.handler.policy('invoice'),InvoiceHandlingPolicy())

    def test_disposition_event_failure_rolls_back_receipt_activity_and_acknowledgement(self):
        self.receipts.observe('a',100);original=self.receipts.monitor.lifecycle._event
        def failure(db,kind,*args,**kwargs):
            if kind=='REQUESTED_AMOUNT_RECEIVED':raise RuntimeError('interrupted activity outbox')
            return original(db,kind,*args,**kwargs)
        with patch.object(self.receipts.monitor.lifecycle,'_event',side_effect=failure):
            with self.assertRaises(RuntimeError):self.handler.step()
        self.assertFalse(self.receipts.monitor.payments('invoice'))
        self.finish();self.assertEqual(self.handler.snapshot('invoice').current_active_units,100)
