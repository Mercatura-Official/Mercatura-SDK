# SPDX-License-Identifier: MIT
from decimal import Decimal
from fractions import Fraction
import random
import unittest
from types import SimpleNamespace
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.exchange import FeePolicy,FeeManager,allocate_network_fee,compare_fee_outcomes
from mercatura.exchange.fees import charge_summary,customer_debit_limit
from mercatura.errors import FinancialSafetyError,ValidationError


class QuoteRPC:
    estimate=None
    def call(self,method,params=None):
        if method=='getbestblockhash':return 'a'*64
        if method=='getnetworkinfo':return dict(relayfee=Decimal('0.01'))
        if method=='getmempoolinfo':return dict(mempoolminfee=Decimal('0.01'))
        if method=='estimatesmartfee':return {} if self.estimate is None else dict(feerate=self.estimate)
        raise AssertionError('unexpected RPC')


class ExchangeFeeTests(unittest.TestCase):
    def test_defaults_and_explicit_customer_charge_preserve_payout(self):
        self.assertEqual(FeePolicy().payer,'exchange')
        policy=FeePolicy('customer','equal',Amount(2))
        self.assertEqual(customer_debit_limit(Amount(100),Amount(10),policy),Amount(112))
        row=dict(operation_id='op',approved=dict(units=100,maximum_network_fee=10,customer_charge=2,fee_policy=policy.to_dict()))
        financial=dict(kind='WITHDRAWAL',state='PENDING',txid=None,network_fee=0)
        pending=charge_summary(row,financial,estimated_fee=6)
        self.assertEqual((pending['payout_units'],pending['estimated_network_fee_units'],pending['actual_network_fee_units'],pending['total_customer_debit_units']),(100,6,None,None))
        financial.update(state='SETTLED',txid='b'*64,network_fee=6)
        paid=charge_summary(row,financial)
        self.assertEqual((paid['payout_units'],paid['customer_network_fee_units'],paid['service_charge_units'],paid['total_customer_debit_units']),(100,6,2,108))
        self.assertFalse(paid['deduct_from_payout'])
        financial['state']='RECONCILIATION_REQUIRED'
        self.assertIsNone(charge_summary(row,financial)['total_customer_debit_units'])
        financial['state']='SETTLED'
        row['approved']['fee_policy']=FeePolicy(fixed_charge=Amount(2)).to_dict()
        self.assertEqual(charge_summary(row,financial)['total_customer_debit_units'],102)

    def test_equal_and_proportional_allocations_are_distinct_exact_policies(self):
        members=[dict(operation_id='b',units=300),dict(operation_id='a',units=100)]
        self.assertEqual({k:v.units for k,v in allocate_network_fee(Amount(7),members,'equal').items()},{'a':4,'b':3})
        self.assertEqual({k:v.units for k,v in allocate_network_fee(Amount(7),members,'proportional').items()},{'a':2,'b':5})
        with self.assertRaises(ValidationError):allocate_network_fee(Amount(1),members+members)

    def test_generated_allocation_properties_1000_cases(self):
        rng=random.Random(410)
        for _ in range(1000):
            count=rng.randrange(1,33);weights={str(i).zfill(3):rng.randrange(1,10000) for i in range(count)};total=rng.randrange(10000)
            members=[dict(operation_id=k,units=v) for k,v in weights.items()]
            shares=allocate_network_fee(Amount(total),members)
            self.assertEqual(sum(v.units for v in shares.values()),total)
            self.assertEqual(shares,allocate_network_fee(Amount(total),list(reversed(members))))
            for key,value in shares.items():self.assertLess(abs(Fraction(value.units)-Fraction(total*weights[key],sum(weights.values()))),1)

    def test_quote_has_no_unapproved_fallback_and_prices_full_bytes(self):
        rpc=QuoteRPC();manager=FeeManager(rpc);limits=FeeLimits(Amount(1000),FeeRate(10,1))
        unavailable=manager.quote(101012,76,limits=limits)
        self.assertFalse(unavailable.available);self.assertIsNone(unavailable.network_fee)
        rpc.estimate=Decimal('0.02')
        quote=manager.quote(101012,76,limits=limits)
        self.assertEqual((quote.fee_size,quote.network_fee.units),(101012,203))
        adjusted=manager.quote(256,100,limits=limits,rate=FeeRate(1,1000))
        self.assertEqual(adjusted.fee_size,500)
        with self.assertRaises(FinancialSafetyError):manager.quote(1000,4,limits=limits,rate=FeeRate(0,1))
        with self.assertRaises(ValueError):manager.quote(101012,76,limits=FeeLimits(Amount(1),FeeRate(10,1)))

    def test_comparisons_report_uneconomical_cases_without_promised_savings(self):
        manager=FeeManager(QuoteRPC());limits=FeeLimits(Amount(100),FeeRate(10,1));rate=FeeRate(1,1000)
        standard=manager.quote(5400,4,limits=limits,rate=rate);grouped=manager.quote(5433,5,limits=limits,rate=rate)
        report=compare_fee_outcomes(standard,grouped)
        self.assertEqual(report['serialized_byte_savings'],-33)
        self.assertFalse(report['guaranteed_future_savings'])

    def test_measurement_cannot_substitute_a_different_core_node(self):
        from mercatura.network import network_parameters
        from mercatura.rpc import Endpoint
        profile=network_parameters('regtest')
        manager=FeeManager(SimpleNamespace(endpoint=Endpoint(profile,port=1234)))
        other=SimpleNamespace(rpc=SimpleNamespace(endpoint=Endpoint(profile,port=1235,wallet='wallet')))
        with self.assertRaises(FinancialSafetyError):manager.measure_signed(other,'fixture',limits=None)


if __name__=='__main__':unittest.main()
