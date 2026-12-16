# SPDX-License-Identifier: MIT
import unittest
from mercatura.amounts import Amount
from mercatura.exchange import ConfirmationPolicy,ConfirmationTier
from mercatura.errors import ValidationError


class ExchangeSettlementTests(unittest.TestCase):
    def observed(self,count,**kwargs):
        return dict(status='CONFIRMED' if count>0 else 'UNCONFIRMED',confirmations=count,active_chain=count>0,**kwargs)

    def test_twenty_four_default_and_confirmation_loss(self):
        policy=ConfirmationPolicy()
        results=[policy.evaluate(Amount(123),self.observed(count),accounting_ready=True) for count in (23,24,25,23)]
        self.assertEqual([r['eligible'] for r in results],[False,True,True,False])
        self.assertEqual(policy.required(Amount(123)),24)
        for invalid in (0,-1,True,24.0):
            with self.assertRaises(ValidationError):ConfirmationPolicy(invalid)

    def test_amount_tiers_are_exact_nondecreasing_and_bounded(self):
        policy=ConfirmationPolicy(tiers=(ConfirmationTier(Amount(1000),48),ConfirmationTier(Amount(10000),100)))
        self.assertEqual([policy.required(Amount(v)) for v in (999,1000,9999,10000)],[24,48,48,100])
        for tiers in ((ConfirmationTier(Amount(1),23),),(ConfirmationTier(Amount(2),30),ConfirmationTier(Amount(1),40)),(ConfirmationTier(Amount(1),48),ConfirmationTier(Amount(2),24))):
            with self.assertRaises(ValidationError):ConfirmationPolicy(tiers=tiers)

    def test_coinbase_consensus_and_normal_wallet_distinction(self):
        policy=ConfirmationPolicy()
        results=[policy.evaluate(Amount(100),self.observed(count),coinbase=True,accounting_ready=True) for count in (24,99,100,101)]
        self.assertEqual([r['eligible'] for r in results],[False,False,False,True])
        self.assertTrue(results[2]['coinbase_consensus_next_candidate'])
        self.assertFalse(results[2]['coinbase_normal_wallet'])
        self.assertTrue(results[3]['coinbase_normal_wallet'])

    def test_minimum_unknown_inactive_conflicted_and_unreliable_accounting(self):
        policy=ConfirmationPolicy(minimum_deposit=Amount(100))
        below=policy.evaluate(Amount(99),self.observed(100),accounting_ready=True)
        self.assertEqual((below['state'],below['units']),('BELOW_MINIMUM',99))
        self.assertTrue(policy.evaluate(Amount(100),self.observed(24),accounting_ready=True)['eligible'])
        for observation in (dict(status='UNKNOWN',confirmations=None,active_chain=None),dict(status='CONFIRMED',confirmations=100,active_chain=False),self.observed(-1)):
            self.assertFalse(policy.evaluate(Amount(100),observation,accounting_ready=True)['eligible'])
        self.assertEqual(policy.evaluate(Amount(100),self.observed(100))['state'],'SUSPENDED')


if __name__=='__main__':unittest.main()
