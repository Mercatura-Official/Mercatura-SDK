# SPDX-License-Identifier: MIT
"""Real merchant SQLite/settlement budgets; engine calls injected, not live funds."""
from concurrent.futures import ThreadPoolExecutor
from types import SimpleNamespace
from unittest.mock import Mock,patch
import os
import unittest
import test_merchant_settlement as settlement_fixture
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import MercaturaError
from mercatura.exchange.models import canonical,OperationClaim
from mercatura.exchange.withdrawals import WithdrawalService
from mercatura.merchant import MerchantWalletBinding,RefundService,MerchantStore


class MerchantRefundTests(unittest.TestCase):
    def setUp(self):
        self.fixture=settlement_fixture.MerchantSettlementTests();self.fixture.setUp()
        self.fixture.receipts.observe('a',100);self.fixture.height(6);self.fixture.finish()
        monitor=self.fixture.monitor;self.store=monitor.store;self.merchants=monitor.merchants
        self.network=self.merchants.identity.network;self.address=self.fixture.receipts.address
        self.registry=SimpleNamespace(exchange=SimpleNamespace(_endpoint='unit-owned-rpc'),
            select=lambda role,alias:dict(wallet='finance',anchor=self.address.text))
        self.merchants.bind_wallet('b',MerchantWalletBinding('finance',self.network,'RPC_BACKED',
            canonical(dict(endpoint='unit-owned-rpc',wallet='finance',anchor=self.address.text)),('monitor','spend')),authorize=True)
        self.engine=object.__new__(WithdrawalService)
        self.engine.store=self.store;self.engine.instance=monitor.instance
        self.engine.exchange=SimpleNamespace(identity=self.merchants.identity)
        self.engine.registry=self.registry;self.engine.accounting=SimpleNamespace(alias='finance',require_ready=Mock())
        self.engine.authorize=Mock(side_effect=RuntimeError('intentional stop before engine authorization'))
        self.service=RefundService(self.fixture.engine,self.engine,'finance')
        self.limits=FeeLimits(Amount(20),FeeRate(1,1))
    def tearDown(self):self.fixture.tearDown()
    def reserve_budget(self,refund,amount=60,invoice='invoice',**kwargs):
        with self.assertRaisesRegex(RuntimeError,'intentional stop'):
            self.service.authorize(refund,invoice,destination=self.address,amount=Amount(amount),fee_limits=self.limits,authorize=True,**kwargs)
    def refresh_receipts(self):self.fixture.finish()

    def test_partial_budget_is_exact_and_original_obligation_unchanged(self):
        self.reserve_budget('partial',40);self.refresh_receipts()
        self.reserve_budget('remaining',60)
        balance=self.service.balance('invoice')
        self.assertEqual((balance.reserved_units,balance.submitted_units),(100,0))
        self.assertEqual(self.service.get('invoice').amount.units,100)
        self.assertEqual(self.fixture.engine.totals('invoice').known_observed,100)

    def test_overrefund_fails_even_when_engine_intent_was_interrupted(self):
        self.reserve_budget('one',60);self.refresh_receipts()
        with self.assertRaises(MercaturaError):self.service.authorize('over','invoice',destination=self.address,amount=Amount(41),fee_limits=self.limits,authorize=True)
        self.assertEqual(self.service.balance('invoice').reserved_units,60)

    def test_retry_recovers_same_identity_and_conflicting_destination_amount_fees_fail(self):
        self.reserve_budget('one',60);self.reserve_budget('one',60)
        self.assertEqual(self.service.balance('invoice').reserved_units,60)
        for amount,limits in ((61,self.limits),(60,FeeLimits(Amount(21),FeeRate(1,1)))):
            with self.assertRaises(MercaturaError):self.service.authorize('one','invoice',destination=self.address,amount=Amount(amount),fee_limits=limits,authorize=True)
        self.assertEqual(len(self.service.refunds('invoice')),1)

    def test_concurrent_authorizations_cannot_exceed_invoice_balance(self):
        def worker(i):
            independent=RefundService(self.fixture.engine,self.engine,'finance')
            try:independent.authorize('race-'+str(i),'invoice',destination=self.address,amount=Amount(60),fee_limits=self.limits,authorize=True)
            except (MercaturaError,RuntimeError):pass
        with ThreadPoolExecutor(max_workers=2) as pool:list(pool.map(worker,range(2)))
        self.assertEqual(self.service.balance('invoice').reserved_units,60)
        self.assertEqual(len(self.service.refunds('invoice')),1)

    def test_busy_controller_rejects_before_existing_accounting_monitor(self):
        self.service._authorization_lock.acquire()
        try:
            with self.assertRaises(MercaturaError):self.service.authorize('busy','invoice',destination=self.address,amount=Amount(1),fee_limits=self.limits,authorize=True)
        finally:self.service._authorization_lock.release()
        self.engine.accounting.require_ready.assert_not_called()
        self.assertEqual(self.service.refunds('invoice'),())

    def test_unknown_history_and_reorganization_hold_new_authorization(self):
        self.fixture.receipts.ready=False
        self.assertFalse(self.fixture.engine.step()['complete'])
        self.assertIsNone(self.service.balance('invoice').available_units)
        with self.assertRaises(MercaturaError):self.service.authorize('unknown','invoice',destination=self.address,amount=Amount(1),fee_limits=self.limits,authorize=True)
        self.fixture.receipts.ready=True;self.fixture.height(5);self.fixture.finish()
        with self.assertRaises(MercaturaError):self.service.authorize('lost','invoice',destination=self.address,amount=Amount(1),fee_limits=self.limits,authorize=True)
        self.assertEqual(self.service.balance('invoice').reserved_units,0)

    def test_explicit_authorization_exact_amount_and_scope_are_required(self):
        for kwargs in (dict(authorize=False),dict(amount=0),dict(amount=1.5),dict(invoice='absent')):
            terms=dict(destination=self.address,amount=Amount(1),fee_limits=self.limits,authorize=True)
            invoice=kwargs.pop('invoice','invoice');terms.update(kwargs)
            with self.assertRaises((MercaturaError,ValueError)):self.service.authorize('bad',invoice,**terms)
        self.assertEqual(self.service.balance('invoice').reserved_units,0)

    def test_monitor_only_binding_cannot_construct_financial_controller(self):
        with self.assertRaises(MercaturaError):RefundService(self.fixture.engine,self.engine,self.fixture.monitor.source.wallet_id)
        foreign=MerchantStore(self.store,self.merchants.identity);foreign.register('other',authorize=True)
        with self.assertRaises(MercaturaError):self.service.get_refund('not-owned')

    def test_actual_exit73_rolls_back_authorization_and_event_together(self):
        pid=os.fork()
        if pid==0:
            self.service._save=lambda *args,**kwargs:os._exit(73)
            try:self.service.authorize('crash','invoice',destination=self.address,amount=Amount(60),fee_limits=self.limits,authorize=True)
            except BaseException:os._exit(74)
            os._exit(75)
        _,status=os.waitpid(pid,0);self.assertEqual(os.waitstatus_to_exitcode(status),73)
        self.assertEqual(self.service.refunds('invoice'),())
        self.assertEqual(self.service.balance('invoice').reserved_units,0)
        self.reserve_budget('crash',60)

    def test_reopened_controller_preserves_budget_and_original_terms(self):
        self.reserve_budget('durable',60)
        recovered=RefundService(self.fixture.engine,self.engine,'finance')
        self.assertEqual(recovered.get_refund('durable'),self.service.get_refund('durable'))
        self.assertEqual(recovered.balance('invoice').reserved_units,60)
        self.assertEqual(recovered.refunds('invoice',after='durable'),())

    def test_wrong_operation_claim_never_reaches_engine(self):
        self.reserve_budget('owner',60)
        self.engine.sign=Mock()
        with self.assertRaises(MercaturaError):self.service.sign('owner',OperationClaim('another','0'*32),authorize=True)
        self.engine.sign.assert_not_called()

    def test_query_is_indexed_bounded_and_terms_are_permanent(self):
        self.reserve_budget('retained',60)
        for limit in (0,129,True):
            with self.assertRaises(MercaturaError):self.service.refunds('invoice',limit=limit)
        with self.store._read() as db:
            plan=db.execute('EXPLAIN QUERY PLAN SELECT id FROM m_refunds WHERE instance=? AND merchant=? AND invoice=? AND id>? ORDER BY id LIMIT ?',
                (self.service.instance,'b','invoice','',2)).fetchall()
            self.assertTrue(any('m_refund_invoice' in row[3] for row in plan),plan)
        for sql in ('DELETE FROM m_refunds',"UPDATE m_refunds SET details='{}'"):
            with self.assertRaises(MercaturaError):
                with self.store._atomic() as db:db.execute(sql)
        self.assertEqual(self.service.balance('invoice').reserved_units,60)

    def test_merchant_retirement_blocks_new_refunds_but_preserves_ownership(self):
        self.reserve_budget('original',60);self.merchants.retire('b',authorize=True);self.refresh_receipts()
        with self.assertRaises(MercaturaError):self.service.authorize('new','invoice',destination=self.address,amount=Amount(1),fee_limits=self.limits,authorize=True)
        self.assertEqual(self.service.get_refund('original').state,'RESERVED')
        self.assertEqual(self.merchants.allocation('b','invoice').address,self.address)
