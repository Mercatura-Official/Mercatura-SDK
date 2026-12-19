# SPDX-License-Identifier: MIT
"""Actual merchant intent storage and scope; injected SDK4 financial boundaries."""
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import Mock,patch
import tempfile
import unittest
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import MercaturaError
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity,BatchWithdrawalService,BatchPolicy,LiquidityPolicy,LiquidityObservation,TreasuryService,OfflineCustodyManifest
from mercatura.exchange.models import canonical,OperationClaim
from mercatura.merchant import MerchantStore,MerchantWalletBinding,MerchantPayouts,MerchantColdTreasury
from mercatura.merchant import MerchantSettlementEngine,MerchantSettlement
from mercatura.network import network_parameters


class MerchantTreasuryTests(unittest.TestCase):
    def setUp(self):
        self.directory=tempfile.TemporaryDirectory();self.addCleanup(self.directory.cleanup)
        self.store=SQLiteExchangeStore(Path(self.directory.name)/'merchant');self.addCleanup(self.store.close)
        self.network=network_parameters('regtest');self.identity=ExchangeIdentity('finance-unit',self.network)
        self.merchants=MerchantStore(self.store,self.identity);self.merchants.register('shop',authorize=True);self.merchants.register('other',authorize=True)
        self.standard=Address(self.network,2,b'\x01'*32);self.group=Address(self.network,3,b'\x02'*32)
        self.registry=SimpleNamespace(exchange=SimpleNamespace(_endpoint='owned-unit'),select=lambda role,alias:dict(wallet='finance',anchor=self.standard.text))
        source=canonical(dict(endpoint='owned-unit',wallet='finance',anchor=self.standard.text))
        self.merchants.bind_wallet('shop',MerchantWalletBinding('finance',self.network,'RPC_BACKED',source,('monitor','spend')),authorize=True)
        self.engine=object.__new__(BatchWithdrawalService);self.engine.store=self.store;self.engine.instance=self.identity.instance_id
        self.engine.exchange=SimpleNamespace(identity=self.identity);self.engine.registry=self.registry
        self.engine.accounting=SimpleNamespace(alias='finance',require_ready=Mock());self.engine.policy=BatchPolicy(maximum_size=3,interval_seconds=0)
        self.engine.authorize=Mock(side_effect=RuntimeError('injected boundary before financial engine'))
        self.policy=LiquidityPolicy(Amount(100),Amount(500),Amount(2000));self.limits=FeeLimits(Amount(100),FeeRate(1,1))
        self.payouts=self.controller(authorize=True)
        self.payouts.liquidity=SimpleNamespace(policy=self.policy,observe=lambda:LiquidityObservation('finance','WITHIN_TARGET_RANGE',Amount(1000),Amount(500)))
    def controller(self,**kwargs):return MerchantPayouts(self.merchants,'shop',self.engine,allowed_destinations=(self.standard,self.group),liquidity_policy=self.policy,**kwargs)
    def intent(self,name='one',amount=200,destination=None):
        with self.assertRaisesRegex(RuntimeError,'injected boundary'):
            self.payouts.authorize_payout(name,destination=self.standard if destination is None else destination,amount=Amount(amount),fee_limits=self.limits,authorize=True)

    def test_configuration_requires_explicit_authority_and_is_immutable(self):
        self.assertEqual(self.controller().configuration,'default')
        with self.assertRaises(MercaturaError):self.controller(configuration_id='new')
        with self.assertRaises(MercaturaError):MerchantPayouts(self.merchants,'shop',self.engine,allowed_destinations=(self.group,),liquidity_policy=self.policy,authorize=True)

    def test_preview_exact_minimum_and_incomplete_balance_fail_closed(self):
        value=self.payouts.preview(destination=self.standard,amount=Amount(800),fee_limits=self.limits)
        self.assertEqual(value.minimum_retained.units,100);self.assertFalse(value.financial_authorization)
        with self.assertRaises(MercaturaError):self.payouts.preview(destination=self.standard,amount=Amount(801),fee_limits=self.limits)
        self.payouts.liquidity.observe=lambda:LiquidityObservation('finance','READINESS_REQUIRED',None,Amount(500),False)
        with self.assertRaises(MercaturaError):self.payouts.preview(destination=self.group,amount=Amount(1),fee_limits=self.limits)

    def test_intent_precedes_engine_failure_and_exact_idempotency_is_permanent(self):
        self.intent();first=self.payouts.get('one');self.intent()
        self.assertEqual(self.payouts.get('one'),first);self.assertEqual(first.state,'INTENT_PENDING')
        with self.assertRaises(MercaturaError):self.payouts.authorize_payout('one',destination=self.group,amount=Amount(200),fee_limits=self.limits,authorize=True)
        self.assertEqual(self.payouts.get('one').terms['destination'],self.standard.text)

    def test_no_authority_or_unconfigured_destination_never_reaches_engine(self):
        for authorize,destination in ((False,self.standard),(True,Address(self.network,2,b'\x03'*32))):
            with self.assertRaises(MercaturaError):self.payouts.authorize_payout('bad',destination=destination,amount=Amount(200),fee_limits=self.limits,authorize=authorize)
        self.engine.authorize.assert_not_called()

    def test_other_merchant_cannot_bind_or_get_this_wallet_operation(self):
        self.intent()
        with self.assertRaises(MercaturaError):MerchantPayouts(self.merchants,'other',self.engine,allowed_destinations=(self.standard,),liquidity_policy=self.policy,authorize=True)
        self.assertEqual(self.merchants.wallet('shop','finance')['capabilities'],('monitor','spend'))

    def test_wrong_claim_is_rejected_before_signing(self):
        self.intent();self.engine.sign=Mock()
        with self.assertRaises(MercaturaError):self.payouts.sign('one',OperationClaim('foreign','0'*32),authorize=True)
        self.engine.sign.assert_not_called()

    def test_scheduling_rejects_foreign_engine_membership_and_creates_no_spend(self):
        self.intent();self.engine.enqueue=Mock();self.engine.preview=Mock(return_value=((self.payouts.operation_identity('one'),),))
        self.payouts.enqueue('one',authorize=True)
        self.assertEqual(self.payouts.preview_schedule(),(('one',),))
        self.engine.preview=Mock(return_value=(('foreign-operation',),))
        with self.assertRaises(MercaturaError):self.payouts.preview_schedule()
        self.assertEqual(self.store.withdrawal(self.identity.instance_id,self.payouts.operation_identity('one')),None)

    def test_busy_authorization_admission_has_no_financial_side_effect(self):
        self.payouts._busy.acquire()
        try:
            with self.assertRaises(MercaturaError):self.payouts.authorize_payout('busy',destination=self.standard,amount=Amount(1),fee_limits=self.limits,authorize=True)
        finally:self.payouts._busy.release()
        self.engine.accounting.require_ready.assert_not_called();self.engine.authorize.assert_not_called()

    def test_merchant_retirement_preserves_intent_and_blocks_new_financial_authority(self):
        self.intent();self.merchants.retire('shop',authorize=True)
        self.assertEqual(self.payouts.get('one').state,'INTENT_PENDING')
        with self.assertRaises(MercaturaError):self.payouts.authorize_payout('two',destination=self.standard,amount=Amount(1),fee_limits=self.limits,authorize=True)

    def cold(self):
        engine=object.__new__(TreasuryService);engine.__dict__.update(self.engine.__dict__)
        engine.register_custody=Mock();engine._profile=Mock()
        return MerchantColdTreasury(self.merchants,'shop',engine)

    def test_cold_custody_namespace_is_permanent_and_delegates_exact_manifest(self):
        cold=self.cold();name=cold.custody_identity('vault')
        manifest=OfflineCustodyManifest(name,self.standard,(self.standard,self.group),'a'*64,'restore-test','b'*64,122)
        cold.register_custody('vault',manifest,authorize=True)
        cold.engine.register_custody.assert_called_once_with(manifest,authorize=True)
        self.assertEqual(cold._profile('vault')['manifest_digest'],manifest.digest)
        wrong=OfflineCustodyManifest('foreign',self.standard,(self.standard,self.group),'a'*64,'restore-test','b'*64,122)
        with self.assertRaises(MercaturaError):cold.register_custody('vault',wrong,authorize=True)

    def test_unknown_custody_or_foreign_handoff_claim_never_spends(self):
        cold=self.cold();cold.engine.authorize=Mock()
        with self.assertRaises(MercaturaError):cold.authorize_transfer('out',custody_id='absent',destination=self.group,amount=Amount(100),fee_limits=self.limits,authorize=True)
        cold.engine.authorize.assert_not_called()
        with self.assertRaises(MercaturaError):cold.import_replenishment('absent',OperationClaim('foreign','0'*32),{},authorize=True)

    def test_exact_integer_validation_rejects_float_amounts(self):
        with self.assertRaises(MercaturaError):self.payouts.authorize_payout('float',destination=self.standard,amount=2.0,fee_limits=self.limits,authorize=True)
        self.engine.authorize.assert_not_called()

    def test_settlement_preview_is_separate_and_rejects_foreign_merchant_source(self):
        settlement=object.__new__(MerchantSettlementEngine);settlement.store=self.store
        settlement.instance=self.identity.instance_id;settlement.merchant='shop'
        settlement.settlement=Mock(return_value=MerchantSettlement(600,600,6,True,'b'*64))
        self.assertEqual(self.payouts.settlement_preview(settlement,'invoice').current_eligible_units,600)
        self.assertEqual(self.payouts.balance().available.units,1000)
        settlement.merchant='other';settlement.settlement.reset_mock()
        with self.assertRaises(MercaturaError):self.payouts.settlement_preview(settlement,'invoice')
        settlement.settlement.assert_not_called()

    def test_owned_reservation_is_counted_while_other_workers_liquidity_is_excluded(self):
        self.intent();original=self.payouts.get('one');self.engine.reserve=Mock()
        row=dict(approved=dict(wallet_alias='finance',units=200,maximum_network_fee=100),inputs=[dict(units=700)],state='CLAIMED',txid=None,fee=None)
        self.payouts.liquidity.observe=lambda:LiquidityObservation('finance','WITHIN_TARGET_RANGE',Amount(0),Amount(500))
        with patch.object(self.store,'withdrawal',return_value=row):
            self.payouts.reserve('one',OperationClaim(original.operation_id,'0'*32))
        self.engine.reserve.assert_called_once()

    def test_competing_reservations_or_incomplete_inventory_block_before_engine(self):
        self.intent();original=self.payouts.get('one');self.engine.reserve=Mock()
        row=dict(approved=dict(wallet_alias='finance',units=200,maximum_network_fee=100),inputs=[],state='CLAIMED',txid=None,fee=None)
        for available,complete in ((100,True),(1000,False)):
            self.payouts.liquidity.observe=lambda:LiquidityObservation('finance','TEST',Amount(available),Amount(500),complete)
            with patch.object(self.store,'withdrawal',return_value=row):
                with self.assertRaises(MercaturaError):self.payouts.reserve('one',OperationClaim(original.operation_id,'0'*32))
        self.engine.reserve.assert_not_called()
