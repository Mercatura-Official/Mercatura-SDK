# SPDX-License-Identifier: MIT
import json
from pathlib import Path
import unittest
from mercatura.amounts import (Amount, SignedAmount, FeeRate, FeeSize, FeeQuote,
    FeeLimits, MAX_MONEY, checked_total, transaction_balance, historical_total,
    rpc_units, authorization_witness_size, authorization_cost)

V = json.loads((Path(__file__).resolve().parents[3]/'test-vectors/monetary-v1.json').read_text())


def balance(ins, outs):
    return transaction_balance([(str(i), Amount(int(v))) for i,v in enumerate(ins)], [Amount(int(v)) for v in outs]).fee.units


class AmountTests(unittest.TestCase):
    def test_all_permanent_vectors(self):
        count = 0
        funcs = {
            'strict_amount': lambda s: Amount.parse(s).units,
            'signed_amount': lambda s: SignedAmount.parse(s).units,
            'rpc_payment_amount': rpc_units,
            'checked_addition': lambda a,b: (Amount(int(a))+Amount(int(b))).units,
            'checked_subtraction': lambda a,b: (Amount(int(a))-Amount(int(b))).units,
            'fee_calculation': lambda n,d,s: FeeRate(int(n),d).fee(s).units,
            'transaction_balance': balance,
            'rpc_maxfeerate': lambda s: FeeRate.from_rpc_maxfeerate(s).fee(1000).units,
            'rpc_wallet_fee_rate': lambda s: rpc_units(s, decimals=3),
        }
        for key,rows in V.items():
            if key in ('schema_version','specification','core_version','core_commit','constants'): continue
            for row in rows:
                count += 1
                with self.subTest(category=key, row=count):
                    if key.endswith('_invalid'):
                        args = row if isinstance(row,list) else [row]
                        with self.assertRaises(ValueError): funcs[key[:-8]](*args)
                    elif key.endswith('_valid'):
                        args = row[:-1]
                        self.assertEqual(funcs[key[:-6]](*args), int(row[-1]))
                    elif key == 'canonical_format': self.assertEqual(str(SignedAmount(int(row[0]))), row[1])
                    elif key == 'fee_calculation': self.assertEqual(funcs[key](*row[:-1]), int(row[-1]))
                    elif key == 'fee_rate_comparison':
                        a,b = FeeRate(int(row[0]),row[1]), FeeRate(int(row[2]),row[3])
                        self.assertEqual((a>b)-(a<b),row[4])
                    elif key == 'effective_fee_size': self.assertEqual(FeeSize(row[0],row[0],row[1],row[2]).effective,row[3])
                    elif key == 'authorization_witness_size': self.assertEqual(authorization_witness_size(*row[:-1]),row[-1])
                    elif key == 'authorization_verification_cost': self.assertEqual(authorization_cost(*row[:-1]),row[-1])
                    else: self.fail('unhandled vector category: '+key)
        self.assertEqual(count,183)

    def test_strict_input_types_and_boundaries(self):
        for cls in (Amount,SignedAmount):
            for value in (True, False, 1.0, '1', None):
                with self.assertRaises(ValueError): cls(value)
            self.assertEqual(cls(1).to_json(),'1')
            with self.assertRaises(ValueError): cls(MAX_MONEY+1)
        with self.assertRaises(ValueError): Amount(1)*True
        with self.assertRaises(ValueError): Amount(MAX_MONEY)*2
        with self.assertRaises(ValueError): rpc_units(0.01)
        with self.assertRaises(ValueError): rpc_units('1'*257)
        self.assertEqual(SignedAmount(-2)*-3,SignedAmount(6))
        self.assertEqual(hash(FeeRate(2,4)),hash(FeeRate(1,2)))

    def test_accounting_and_safety(self):
        with self.assertRaises(ValueError): transaction_balance([('same',Amount(1)),('same',Amount(1))],[Amount(1)])
        with self.assertRaises(ValueError): transaction_balance([], [Amount(1)])
        with self.assertRaises(ValueError): checked_total([Amount(MAX_MONEY),Amount(1)])
        limits=FeeLimits(Amount(10),FeeRate(1,1000))
        limits.validate(Amount(1),1000)
        with self.assertRaises(ValueError): limits.validate(Amount(2),1000)
        self.assertEqual(FeeQuote(FeeRate(1,1000),FeeSize(1001,50)).fee,Amount(2))
        self.assertEqual(historical_total([MAX_MONEY,MAX_MONEY],max_entries=2,max_digits=20),2*MAX_MONEY)
        with self.assertRaises(ValueError): historical_total([1,2],max_entries=1,max_digits=3)
        with self.assertRaises(ValueError): historical_total([99,1],max_entries=2,max_digits=2)
