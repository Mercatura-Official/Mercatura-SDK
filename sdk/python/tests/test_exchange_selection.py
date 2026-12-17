# SPDX-License-Identifier: MIT
from types import SimpleNamespace
from unittest.mock import patch
import unittest
from mercatura.network import network_parameters
from mercatura.exchange.selection import economical_inputs,measure_authorization
from mercatura.transactions import TransactionInput
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import FinancialSafetyError


class ExchangeSelectionTests(unittest.TestCase):
    def registry(self):
        return SimpleNamespace(store=None,exchange=SimpleNamespace(identity=SimpleNamespace(instance_id='exchange',network=network_parameters('regtest')),node_id='node'))
    def candidate(self,key,units,version):return dict(txid=key*64,vout=0,units=units,script=('5220' if version==2 else '5320')+key*64)

    def test_grouping_is_economic_and_requires_actual_matching_group_evidence(self):
        standard=[self.candidate('0',100,2),self.candidate('1',100,2)]
        grouped=[self.candidate('e',100,3),self.candidate('f',100,3)]
        def proof(client,address,policy):return dict(pq_group_public_key='ab'*1952,pq_group_account=0,pq_group_purpose=0,pq_group_index=0,pq_address_index=0,pq_address_nonce='00'*32)
        with patch('mercatura.exchange.addresses.AddressAllocator._proof',side_effect=proof):
            selected,report=economical_inputs(self.registry(),object(),standard+grouped,150)
            self.assertEqual({c['txid'] for c in selected},{'e'*64,'f'*64})
            self.assertEqual(report['estimated_signatures'],1)
            self.assertLess(report['estimated_input_bytes'],report['baseline_estimated_input_bytes'])
            selected,report=economical_inputs(self.registry(),object(),[self.candidate('0',200,2)]+grouped,150)
            self.assertEqual(selected[0]['script'][:4],'5220')
        def distinct(client,address,policy):return dict(proof(client,address,policy),pq_group_index=address.program[0])
        with patch('mercatura.exchange.addresses.AddressAllocator._proof',side_effect=distinct):
            selected,report=economical_inputs(self.registry(),object(),standard+grouped,150)
            self.assertEqual({c['script'][:4] for c in selected},{'5220'})

    def test_unavailable_group_metadata_fails_closed(self):
        with patch('mercatura.exchange.addresses.AddressAllocator._proof',side_effect=FinancialSafetyError(8011)):
            with self.assertRaises(FinancialSafetyError):economical_inputs(self.registry(),object(),[self.candidate('e',200,3)],150)

    def test_structural_measurement_is_not_crypto_validation(self):
        # Deliberately synthetic zero-filled public witnesses; Core validity is not claimed.
        inputs=(TransactionInput(OutPoint('e'*64,0),witness=(bytes(3309),bytes(1952),bytes(32))),
                TransactionInput(OutPoint('f'*64,0),witness=(bytes(32),bytes(4))))
        transaction=SimpleNamespace(inputs=inputs,metrics=SimpleNamespace(serialized=5500))
        scripts={('e'*64,0):'5320'+'00'*32,('f'*64,0):'5320'+'01'*32}
        measured=measure_authorization(transaction,scripts)
        self.assertEqual((measured['signatures'],measured['authorization_witness_bytes'],measured['verification_cost']),(1,5340,6))
        bad=TransactionInput(OutPoint('f'*64,0),witness=(bytes(32),(1).to_bytes(4,'little')))
        with self.assertRaises(FinancialSafetyError):measure_authorization(SimpleNamespace(inputs=(inputs[0],bad),metrics=transaction.metrics),scripts)


if __name__=='__main__':unittest.main()
