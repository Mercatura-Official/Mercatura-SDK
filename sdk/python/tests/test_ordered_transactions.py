# SPDX-License-Identifier: MIT
from dataclasses import replace
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.blockchain.utxo import OutPoint
from mercatura.network import network_parameters
from mercatura.transactions import TransactionInput,TransactionOutput,ordered_unsigned
from mercatura.transactions import TransactionClient,SubmissionJournal
from mercatura.errors import FinancialSafetyError,CompatibilityError,ValidationError


class OrderedTransactionTests(unittest.TestCase):
    def test_psbt_conversion_rejects_excess_inputs_and_signatures_before_wallet_processing(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            tx=TransactionClient(object(),journal)
            tx.decode=lambda raw:SimpleNamespace(inputs=(object(),)*1001,outputs=(object(),))
            with self.assertRaises(ValidationError):tx.psbt_convert('fixture',limits=None,operation_id='oversized',authorize=True)
            point=TransactionInput(OutPoint('1'*64,0),witness=(b'existing-signature',))
            tx.decode=lambda raw:SimpleNamespace(inputs=(point,),outputs=(object(),))
            with self.assertRaises(ValidationError):tx.psbt_convert('fixture',limits=None,operation_id='signed',authorize=True)
            self.assertIsNone(journal.evidence('oversized'));self.assertIsNone(journal.evidence('signed'))

    def test_input_sequence_and_locktime_are_preserved(self):
        profile=network_parameters('regtest');point=TransactionInput(OutPoint('01'*32,7),sequence=4294967294)
        output=TransactionOutput(Address(profile,2,bytes(32)),Amount(1))
        encoded=bytes.fromhex(ordered_unsigned(profile,(point,),(output,),locktime=42))
        self.assertEqual(encoded[5:37],bytes.fromhex('01'*32)[::-1])
        self.assertEqual(int.from_bytes(encoded[37:41],'little'),7)
        self.assertEqual(encoded[41],0)
        self.assertEqual(int.from_bytes(encoded[42:46],'little'),4294967294)
        self.assertEqual(int.from_bytes(encoded[-4:],'little'),42)

    def test_unsigned_preserves_repeated_output_bytes_and_integer_amounts(self):
        profile=network_parameters('regtest');address=Address(profile,2,bytes(32))
        outputs=tuple(TransactionOutput(address,Amount(units)) for units in (123,123,124))
        raw=bytes.fromhex(ordered_unsigned(profile,(),outputs))
        offset=6;values=[]
        self.assertEqual(raw[:6],bytes.fromhex('020000000003'))
        for _ in outputs:
            amount=int.from_bytes(raw[offset:offset+8],'little');size=raw[offset+8]
            self.assertEqual(raw[offset+9:offset+9+size],address.script_pub_key)
            values.append(amount);offset+=9+size
        self.assertEqual(values,[123,123,124]);self.assertEqual(raw[offset:],bytes(4))

    def test_duplicates_inputs_signed_inputs_wrong_network_and_bounds_rejected(self):
        profile=network_parameters('regtest');point=TransactionInput(OutPoint('1'*64,0))
        output=TransactionOutput(Address(profile,3,bytes(32)),Amount(100))
        with self.assertRaises(FinancialSafetyError):ordered_unsigned(profile,(point,point),(output,))
        for altered in (replace(point,script_sig=b'x'),replace(point,witness=(b'x',)),replace(point,coinbase=True)):
            with self.assertRaises(ValidationError):ordered_unsigned(profile,(altered,),(output,))
        with self.assertRaises(CompatibilityError):ordered_unsigned(network_parameters('mainnet'),(point,),(output,))
        with self.assertRaises(ValidationError):ordered_unsigned(profile,(point,),tuple([output]*1001))
        with self.assertRaises(ValidationError):ordered_unsigned(profile,(point,),(output,),locktime=True)


if __name__=='__main__':unittest.main()
