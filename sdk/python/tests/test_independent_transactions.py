# SPDX-License-Identifier: MIT
"""Local wire/resource tests; synthetic witness bytes are not valid signatures."""
from dataclasses import replace
import unittest
from mercatura.network import network_parameters
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,compact
from mercatura.transactions.independent import construct_standard,TransactionResources
from mercatura.transactions.wire import decode_transaction,serialize_transaction,WireReader
from mercatura.errors import MercaturaError,ValidationError,ResourceError


class IndependentTransactionTests(unittest.TestCase):
    def setUp(self):
        self.network=network_parameters('regtest');self.a=Address(self.network,2,bytes(32));self.b=Address(self.network,3,bytes([1])*32)
        self.inputs=(TransactionInput(OutPoint('1'*64,2)),)
        self.recipients=(TransactionOutput(self.a,Amount(100)),TransactionOutput(self.a,Amount(100)),TransactionOutput(self.a,Amount(200)),TransactionOutput(self.b,Amount(300)))
    def test_ordered_repeated_recipients_and_every_change_position(self):
        for position in range(5):
            built=construct_standard(self.network,self.inputs,self.recipients,change=TransactionOutput(self.a,Amount(5)),change_position=position,locktime=7)
            self.assertEqual(built.change_index,position);self.assertEqual(tuple(built.transaction.outputs[i].amount.units for i in built.recipient_indexes),(100,100,200,300))
            self.assertEqual(serialize_transaction(built.transaction).hex(),built.transaction.raw);self.assertEqual(built.transaction.locktime,7)
        plain=construct_standard(self.network,self.inputs,self.recipients);self.assertIsNone(plain.change_index);self.assertEqual(plain.recipient_indexes,(0,1,2,3))
    def test_separate_byte_weight_verification_and_prior_100k_boundary(self):
        inputs=tuple(TransactionInput(OutPoint(f'{i+1:064x}',0)) for i in range(20))
        built=construct_standard(self.network,inputs,self.recipients)
        self.assertGreater(built.estimated_signed_metrics.serialized,100000)
        self.assertLess(built.estimated_signed_metrics.weight,400000);self.assertEqual(built.verification_cost,80)
        for policy in (TransactionResources(maximum_bytes=100000),TransactionResources(maximum_weight=100000),TransactionResources(maximum_verification_cost=79)):
            with self.assertRaises(ResourceError):construct_standard(self.network,inputs,self.recipients,resources=policy)
        with self.assertRaises(ValidationError):TransactionResources(maximum_weight=400001)
    def test_network_duplicate_input_scripts_and_change_validation(self):
        for args in ((self.inputs*2,self.recipients),(self.inputs,(TransactionOutput(Address(network_parameters('testnet'),2,bytes(32)),Amount(100)),)),((replace(self.inputs[0],script_sig=b'not-native'),),self.recipients)):
            with self.assertRaises(MercaturaError):construct_standard(self.network,*args)
        with self.assertRaises(MercaturaError):construct_standard(self.network,self.inputs,self.recipients,change_position=0)
        with self.assertRaises(MercaturaError):construct_standard(self.network,(),self.recipients)
    def test_witness_roundtrip_ids_size_and_no_fee_discount(self):
        built=construct_standard(self.network,self.inputs,self.recipients)
        raw=serialize_transaction(built.transaction,witnesses=((bytes(3309),bytes(1952)),));decoded=decode_transaction(raw)
        self.assertEqual(decoded.txid,built.transaction.txid);self.assertNotEqual(decoded.txid.value,decoded.wtxid.value)
        self.assertEqual(decoded.metrics.serialized,built.estimated_signed_metrics.serialized);self.assertEqual(decoded.metrics.weight,built.estimated_signed_metrics.weight)
        self.assertEqual(decoded.metrics.effective,len(raw));self.assertEqual(serialize_transaction(decoded),raw)
    def test_truncation_extra_bytes_flags_and_noncanonical_lengths(self):
        raw=bytes.fromhex(construct_standard(self.network,self.inputs,self.recipients).transaction.raw)
        for encoded in (raw[:-1],raw+b'\0',raw[:4]+b'\xfd\x01\x00'+raw[5:],raw[:4]+b'\0\x02'+raw[4:]):
            with self.assertRaises(MercaturaError):decode_transaction(encoded)
        with self.assertRaises(ResourceError):decode_transaction(raw,maximum_bytes=len(raw)-1)
        with self.assertRaises(ResourceError):WireReader(b'\xfd\xff\xff').compact(1000)
    def test_superfluous_witness_and_duplicate_wire_inputs_rejected(self):
        built=construct_standard(self.network,self.inputs,self.recipients);raw=bytes.fromhex(built.transaction.raw)
        empty_witness=raw[:4]+b'\0\x01'+raw[4:-4]+b'\0'+raw[-4:]
        with self.assertRaises(ValidationError):decode_transaction(empty_witness)
        duplicate=raw[:4]+b'\x02'+raw[5:46]+raw[5:46]+raw[46:]
        with self.assertRaises(ValidationError):decode_transaction(duplicate)
    def test_compact_boundaries_and_all_truncated_prefixes(self):
        for value in (0,252,253,65535,65536,4294967295,4294967296):
            encoded=compact(value);self.assertEqual(WireReader(encoded).compact(2**64-1),value)
            for length in range(len(encoded)):
                with self.assertRaises(MercaturaError):WireReader(encoded[:length]).compact(2**64-1)

    def test_serialization_rejects_oversized_material_before_joining(self):
        built=construct_standard(self.network,self.inputs,self.recipients)
        with self.assertRaises(ResourceError):serialize_transaction(built.transaction,witnesses=((bytes(1000),),),maximum_bytes=1000)
        with self.assertRaises(ValidationError):serialize_transaction(built.transaction,witnesses=([],))
        with self.assertRaises(ValidationError):serialize_transaction(built.transaction,witnesses=((bytearray(1),),))
        with self.assertRaises(ValidationError):serialize_transaction(replace(built.transaction,version=True))

    def test_generated_ordered_container_roundtrips_1000_cases(self):
        import random
        rng=random.Random(610)  # Public fixture layout only; never key/signing randomness.
        for case in range(1000):
            inputs=tuple(TransactionInput(OutPoint(f'{1000*case+i+1:064x}',i),sequence=rng.randrange(2**32)) for i in range(rng.randrange(1,17)))
            recipients=tuple(TransactionOutput(self.a if rng.randrange(2) else self.b,Amount(rng.randrange(1,100000))) for _ in range(rng.randrange(1,17)))
            position=rng.randrange(len(recipients)+1)
            built=construct_standard(self.network,inputs,recipients,change=TransactionOutput(self.a,Amount(17)),change_position=position,locktime=rng.randrange(2**32))
            unsigned=serialize_transaction(built.transaction)
            self.assertEqual(decode_transaction(unsigned).txid,built.transaction.txid)
            witnesses=tuple((bytes(3309),bytes(1952)) for _ in inputs)
            encoded=serialize_transaction(built.transaction,witnesses=witnesses);decoded=decode_transaction(encoded)
            self.assertEqual(serialize_transaction(decoded),encoded);self.assertEqual(decoded.metrics.serialized,built.estimated_signed_metrics.serialized)
            self.assertEqual(tuple((decoded.outputs[i].amount,decoded.outputs[i].script) for i in built.recipient_indexes),tuple((item.amount,item.address.script_pub_key) for item in recipients))
