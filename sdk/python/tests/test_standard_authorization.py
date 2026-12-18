# SPDX-License-Identifier: MIT
"""Public authorization context encoding; no secret generation or financial signing."""
from dataclasses import replace
import hashlib
import os
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,SpentOutput,vector
from mercatura.transactions.independent import construct_standard
from mercatura.transactions.authorization import standard_auth_digest
from mercatura.errors import MercaturaError


class StandardAuthorizationTests(unittest.TestCase):
    def setUp(self):
        self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.network=network_parameters('regtest');self.a=Address(self.network,2,bytes(32));self.b=Address(self.network,3,bytes([1])*32)
        inputs=(TransactionInput(OutPoint(bytes(range(32)).hex(),7),sequence=4294967294),TransactionInput(OutPoint(bytes(range(32,64)).hex(),8)))
        self.transaction=construct_standard(self.network,inputs,(TransactionOutput(self.a,Amount(100)),TransactionOutput(self.b,Amount(200))),locktime=41).transaction
        self.spent=(SpentOutput(inputs[0].outpoint,Amount(200),self.a.script_pub_key),SpentOutput(inputs[1].outpoint,Amount(300),self.a.script_pub_key))
    def digest(self,**values):return standard_auth_digest(values.get('native',self.native),values.get('network',self.network),values.get('transaction',self.transaction),values.get('spent_outputs',self.spent),values.get('index',0))
    def test_exact_core_component_and_300_byte_final_layout(self):
        # Independent test-only standard-library reference encoding; production
        # delegates hashing/domain registry to the qualified native implementation.
        def pq(tag,data):
            encoded=tag.encode('ascii');return hashlib.sha3_384(bytes([len(encoded)])+encoded+data).digest()
        tx=self.transaction
        components=[pq('Mercatura/PQAuth/v1/Prevouts',b''.join(bytes.fromhex(item.outpoint.txid)[::-1]+item.outpoint.index.to_bytes(4,'little') for item in tx.inputs)),pq('Mercatura/PQAuth/v1/Amounts',b''.join(output.amount.units.to_bytes(8,'little') for output in self.spent)),pq('Mercatura/PQAuth/v1/ScriptPubKeys',b''.join(vector(output.script) for output in self.spent)),pq('Mercatura/PQAuth/v1/Sequences',b''.join(item.sequence.to_bytes(4,'little') for item in tx.inputs)),pq('Mercatura/PQAuth/v1/Outputs',b''.join(output.amount.units.to_bytes(8,'little')+vector(output.script) for output in tx.outputs))]
        payload=b'\x02\0\0\0'+(41).to_bytes(4,'little')+(2).to_bytes(8,'little')+(2).to_bytes(8,'little')+self.network.genesis_bytes+b''.join(components)+bytes(4)
        self.assertEqual(len(payload),300);self.assertEqual(self.digest(),pq('Mercatura/PQAuth/v1/Final',payload));self.assertEqual(len(self.digest()),48)
    def test_all_authorization_fields_network_and_input_position_are_bound(self):
        original=self.digest();self.assertNotEqual(original,self.digest(index=1));self.assertNotEqual(original,self.digest(network=network_parameters('testnet')))
        for transaction in (replace(self.transaction,locktime=42),replace(self.transaction,inputs=(replace(self.transaction.inputs[0],sequence=0),self.transaction.inputs[1])),replace(self.transaction,outputs=(replace(self.transaction.outputs[0],amount=Amount(101)),self.transaction.outputs[1]))):self.assertNotEqual(original,self.digest(transaction=transaction))
        self.assertNotEqual(original,self.digest(spent_outputs=(replace(self.spent[0],amount=Amount(201)),self.spent[1])))
        self.assertNotEqual(original,self.digest(spent_outputs=(replace(self.spent[0],script=b'\x52\x20'+bytes([2])*32),self.spent[1])))
    def test_missing_reordered_and_unsupported_prevouts_rejected(self):
        for spent in ((),self.spent[::-1],(replace(self.spent[0],script=b'\x53\x20'+bytes(32)),self.spent[1])):
            with self.assertRaises(MercaturaError):self.digest(spent_outputs=spent)
        for index in (-1,2,True):
            with self.assertRaises(MercaturaError):self.digest(index=index)
    def test_witness_is_not_an_authorization_component_and_no_stale_cache(self):
        original=self.digest();signed=replace(self.transaction,inputs=tuple(replace(item,witness=(bytes(3309),bytes(1952))) for item in self.transaction.inputs))
        self.assertEqual(original,self.digest(transaction=signed));self.assertEqual(original,self.digest())
