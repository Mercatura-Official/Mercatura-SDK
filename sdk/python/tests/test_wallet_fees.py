# SPDX-License-Identifier: MIT
"""Exact financial/container tests; synthetic witnesses do not prove signatures."""
from dataclasses import replace
import unittest
import uuid
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.network import network_parameters
from mercatura.blockchain.utxo import OutPoint
from mercatura.wallet.storage import StoredOutput,OutputObservation
from mercatura.wallet.selection import SelectionPlan
from mercatura.wallet.fees import dust_threshold,fund_standard,verify_signed_fees
from mercatura.transactions.models import TransactionOutput
from mercatura.transactions.independent import TransactionResources
from mercatura.transactions.wire import serialize_transaction
from mercatura.errors import FinancialSafetyError,ResourceError


class WalletFeeTests(unittest.TestCase):
    def setUp(self):
        self.network=network_parameters('regtest');self.a=Address(self.network,2,bytes(32));self.b=Address(self.network,3,bytes([1])*32);self.limits=FeeLimits(Amount(1000),FeeRate(1,100));self.recipients=(TransactionOutput(self.b,Amount(1000)),)
    def selection(self,total):
        row=StoredOutput(1,OutputObservation(OutPoint('1'*64,0),Amount(total),1,'CONFIRMED',1,'a'*64),0)
        return SelectionPlan(str(uuid.uuid4()),self.network.genesis_hash,(row,),Amount(1000),Amount(6),5407,96,FeeRate(1,1000),Amount(1000),101,'b'*64,0,'largest_first')
    def preview(self,total,**kwargs):return fund_standard(self.network,self.selection(total),self.recipients,change_address=self.a,limits=self.limits,**kwargs)
    def test_core_dust_default_full_byte_formula_and_ceiling(self):
        for profile in ('mainnet','testnet','signet','regtest'):
            for version in (2,3):
                address=Address(network_parameters(profile),version,bytes(32));self.assertEqual(dust_threshold(address).units,2)
                self.assertEqual(dust_threshold(address,dust_rate=FeeRate(3,100)).units,6)
                self.assertEqual(dust_threshold(address,dust_rate=FeeRate(10,1)).units,1910)
    def test_exact_change_preserves_payout_and_fee_identity(self):
        preview=self.preview(2000);self.assertEqual(preview.change.amount.units,994);self.assertEqual(preview.encoded_fee.units,6)
        self.assertEqual(sum(item.amount.units for item in preview.prepared.transaction.outputs)+preview.encoded_fee.units,2000)
        self.assertEqual(preview.prepared.transaction.outputs[preview.prepared.recipient_indexes[0]].amount.units,1000)
    def test_exact_no_change_and_explicit_subdust_remainder(self):
        exact=self.preview(1006,resources=TransactionResources(maximum_outputs=1));self.assertIsNone(exact.change);self.assertEqual(exact.encoded_fee.units,6)
        with self.assertRaises(FinancialSafetyError):self.preview(1007)
        preview=self.preview(1007,allow_fee_remainder=True);self.assertIsNone(preview.change);self.assertEqual((preview.required_fee.units,preview.encoded_fee.units),(6,7))
        with self.assertRaises(FinancialSafetyError):self.preview(1005)
    def test_absolute_rate_dust_and_original_target_guards(self):
        for limits in (FeeLimits(Amount(5),FeeRate(1,100)),FeeLimits(Amount(1000),FeeRate(1,1000))):
            with self.assertRaises(FinancialSafetyError):fund_standard(self.network,self.selection(2000),self.recipients,change_address=self.a,limits=limits)
        with self.assertRaises(FinancialSafetyError):fund_standard(self.network,self.selection(2000),(TransactionOutput(self.b,Amount(999)),),change_address=self.a,limits=self.limits)
    def test_signed_fee_measurement_and_tampered_payout_rejection(self):
        preview=self.preview(2000);raw=serialize_transaction(preview.prepared.transaction,witnesses=((bytes(3309),bytes(1952)),))
        self.assertEqual(verify_signed_fees(preview,raw),preview.encoded_fee)
        altered=list(preview.prepared.transaction.outputs);altered[0]=replace(altered[0],amount=Amount(999))
        malicious=serialize_transaction(replace(preview.prepared.transaction,outputs=tuple(altered)),witnesses=((bytes(3309),bytes(1952)),))
        with self.assertRaises(FinancialSafetyError):verify_signed_fees(preview,malicious)
        with self.assertRaises(FinancialSafetyError):verify_signed_fees(preview,serialize_transaction(preview.prepared.transaction,witnesses=((bytes(3308),bytes(1952)),)))
