# SPDX-License-Identifier: MIT
"""Merchant scope with real SQLite/SDK7 previews; Core engine injected here."""
from dataclasses import replace
from pathlib import Path
from unittest.mock import Mock
import tempfile
import unittest
import test_merchant_treasury as treasury_fixture
import test_mercaweave_signing as native_fixture
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.errors import MercaturaError
from mercatura.exchange import ConsolidationService,ConsolidationPolicy,ConsolidationPreview,SQLiteExchangeStore,ExchangeIdentity
from mercatura.exchange.consolidation import _metrics
from mercatura.merchant import MerchantConsolidation,MerchantConsolidationPreview,IndependentMerchantConsolidation,MerchantStore,MerchantWalletBinding
from mercatura.rpc.models import freeze
from mercatura.wallet.group_consolidation import GroupConsolidationPlanner


class MerchantConsolidationTests(unittest.TestCase):
    def setUp(self):
        self.fixture=treasury_fixture.MerchantTreasuryTests();self.fixture.setUp();f=self.fixture
        self.engine=object.__new__(ConsolidationService);self.engine.__dict__.update(f.engine.__dict__)
        self.engine.target_accounting=self.engine.accounting;self.engine.policy=ConsolidationPolicy(maximum_inputs=2)
        self.inputs=tuple(dict(txid=format(i,'064x'),vout=0,units=5000,script='5320'+'02'*32) for i in (1,2))
        metrics=_metrics(self.inputs,{(v['txid'],v['vout']):'same-group' for v in self.inputs},f.standard)
        self.plan=ConsolidationPreview('finance','finance','a'*64,f.standard,tuple(freeze(v) for v in self.inputs),Amount(10000),Amount(6),Amount(9994),freeze(metrics))
        self.engine.planner=Mock();self.engine.planner.preview.return_value=self.plan
        self.service=MerchantConsolidation(f.merchants,'shop',self.engine,authorize=True)
        self.rate=FeeRate(1,1000);self.limits=f.limits
    def tearDown(self):self.fixture.doCleanups()
    def preview(self):return self.service.preview(rate=self.rate,fee_limits=self.limits)

    def test_preview_reuses_qualified_group_plan_and_distinguishes_resource_metrics(self):
        value=self.preview();self.assertIs(value.plan,self.plan)
        self.assertFalse(value.financial_authorization);self.assertFalse(value.reservation_created)
        self.assertGreater(value.comparison['saved_serialized_bytes'],0)
        self.assertGreater(int(value.comparison['saved_fee_base_units']),0)
        for name in ('estimated_serialized_bytes','estimated_weight','estimated_fee_size','estimated_verification_cost'):
            self.assertIn(name,value.comparison['grouped'])
        self.assertTrue(value.comparison['eligibility_dependent'])

    def test_threshold_none_and_wrong_merchant_preview_fail_without_engine_authorization(self):
        self.engine.planner.preview.return_value=None;self.assertIsNone(self.preview())
        self.engine.planner.preview.return_value=self.plan;preview=self.preview()
        with self.assertRaises(MercaturaError):self.service.authorize('foreign',preview=replace(preview,merchant_id='other'),fee_limits=self.limits,authorize=True)
        self.engine.authorize.assert_not_called()

    def test_intent_is_immutable_and_matching_retry_keeps_original_input_selection(self):
        preview=self.preview()
        for _ in range(2):
            with self.assertRaises(RuntimeError):self.service.authorize('original',preview=preview,fee_limits=self.limits,authorize=True)
        original=self.service.get('original');self.assertEqual(original.kind,'CONSOLIDATION')
        changed=replace(preview,plan=replace(self.plan,inputs=tuple(reversed(self.plan.inputs))))
        with self.assertRaises(MercaturaError):self.service.authorize('original',preview=changed,fee_limits=self.limits,authorize=True)
        self.assertEqual(tuple(v['txid'] for v in original.terms['inputs']),tuple(v['txid'] for v in self.plan.inputs))

    def test_no_authorization_never_calls_financial_engine(self):
        with self.assertRaises(MercaturaError):self.service.authorize('none',preview=self.preview(),fee_limits=self.limits)
        self.engine.authorize.assert_not_called()

    def test_foreign_target_wallet_and_source_roles_are_validated(self):
        self.engine.target_accounting=type('Target',(),{'alias':'other-wallet'})()
        with self.assertRaises(MercaturaError):MerchantConsolidation(self.fixture.merchants,'shop',self.engine,authorize=True)

    def test_invoice_destination_cannot_be_used_for_internal_receipt(self):
        f=self.fixture;binding=MerchantWalletBinding('invoice-wallet',f.network,'PRIVATE','invoice-source',('monitor','issue'))
        f.merchants.bind_wallet('shop',binding,authorize=True)
        allocation,token,_=f.merchants.reserve_allocation('shop','invoice','order','invoice-wallet',authorize=True)
        f.merchants.complete_allocation('shop','invoice',token,f.standard,evidence=dict(unit_issuer='controlled test ownership boundary'))
        self.engine.planner.preview.reset_mock()
        with self.assertRaises(MercaturaError):self.preview()
        self.engine.planner.preview.assert_not_called()

    def test_configuration_is_explicit_and_permanent(self):
        self.assertEqual(MerchantConsolidation(self.fixture.merchants,'shop',self.engine).configuration,'default')
        with self.assertRaises(MercaturaError):MerchantConsolidation(self.fixture.merchants,'shop',self.engine,configuration_id='new')
        self.engine.policy=ConsolidationPolicy(maximum_inputs=3)
        with self.assertRaises(MercaturaError):MerchantConsolidation(self.fixture.merchants,'shop',self.engine,authorize=True)

    def test_retirement_blocks_new_previews_without_erasing_original_intent(self):
        with self.assertRaises(RuntimeError):self.service.authorize('held',preview=self.preview(),fee_limits=self.limits,authorize=True)
        self.fixture.merchants.retire('shop',authorize=True)
        with self.assertRaises(MercaturaError):self.preview()
        self.assertEqual(self.service.get('held').state,'INTENT_PENDING')


class IndependentMerchantConsolidationTests(unittest.TestCase):
    def setUp(self):
        self.fixture=native_fixture.GroupSigningTests();self.fixture.setUp();f=self.fixture
        self.store=SQLiteExchangeStore(Path(f.temp.name)/'merchant.sqlite');self.merchants=MerchantStore(self.store,ExchangeIdentity('native-consolidation',f.network))
        self.merchants.register('shop',authorize=True);self.merchants.register('other',authorize=True)
        self.binding=MerchantWalletBinding(f.wallet.identity.wallet_id,f.network,'PRIVATE',f.wallet.identity.wallet_id,('monitor',))
        self.merchants.bind_wallet('shop',self.binding,authorize=True)
        self.planner=GroupConsolidationPlanner(f.groups,f.provider);self.destination=Address.parse(f.change.address,f.network)
        self.service=IndependentMerchantConsolidation(self.merchants,'shop',self.planner,allowed_destinations=(self.destination,),authorize=True)
        self.rate=FeeRate(1,1000);self.limits=FeeLimits(Amount(1000),FeeRate(1,100))
    def tearDown(self):self.store.close();self.fixture.tearDown()

    def test_real_sdk7_group_preview_preserves_readonly_monitor_authority(self):
        value=self.service.preview(self.destination,rate=self.rate,limits=self.limits)
        self.assertEqual(value.funding.selection.total.units,200000)
        self.assertGreater(value.comparison.saved_bytes,0);self.assertFalse(value.financial_authorization)
        self.assertFalse(hasattr(self.service,'sign'));self.assertFalse(hasattr(self.service,'broadcast'))
        with self.fixture.wallet.database._atomic(write=False) as db:
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_operations').fetchone()[0],0)
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_reservations').fetchone()[0],0)

    def test_foreign_merchant_or_unconfigured_destination_is_rejected(self):
        with self.assertRaises(MercaturaError):IndependentMerchantConsolidation(self.merchants,'other',self.planner,allowed_destinations=(self.destination,),authorize=True)
        with self.assertRaises(MercaturaError):self.service.preview(Address(self.fixture.network,2,b'x'*32),rate=self.rate,limits=self.limits)

    def test_explicit_configuration_cannot_silently_change_or_survive_active_retirement(self):
        with self.assertRaises(MercaturaError):IndependentMerchantConsolidation(self.merchants,'shop',self.planner,allowed_destinations=(self.destination,),configuration_id='new')
        with self.assertRaises(MercaturaError):IndependentMerchantConsolidation(self.merchants,'shop',self.planner,allowed_destinations=(Address(self.fixture.network,2,b'x'*32),),authorize=True)
        self.merchants.retire('shop',authorize=True)
        with self.assertRaises(MercaturaError):self.service.preview(self.destination,rate=self.rate,limits=self.limits)

    def test_manual_input_order_is_preserved_by_existing_planner(self):
        from mercatura.wallet.group_selection import GroupSelectionPolicy
        planner=GroupConsolidationPlanner(self.fixture.groups,self.fixture.provider,selection_policy=GroupSelectionPolicy(strategy='manual'))
        service=IndependentMerchantConsolidation(self.merchants,'shop',planner,allowed_destinations=(self.destination,),configuration_id='manual',authorize=True)
        inputs=tuple(v.outpoint for v in reversed(self.fixture.spent))
        result=service.preview(self.destination,rate=self.rate,limits=self.limits,explicit_inputs=inputs)
        self.assertEqual(tuple(v.outpoint for v in result.funding.prepared.transaction.inputs),inputs)
