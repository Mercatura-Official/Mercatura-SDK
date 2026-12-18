# SPDX-License-Identifier: MIT
from types import SimpleNamespace
from unittest.mock import patch
import unittest
from mercatura.exchange import MercaWeaveOptimizer
from mercatura.network import network_parameters
from mercatura.amounts import Amount
from mercatura.errors import FinancialSafetyError,ValidationError


class ExchangeMercaWeaveTests(unittest.TestCase):
    def optimizer(self):
        exchange=SimpleNamespace(identity=SimpleNamespace(instance_id='exchange',network=network_parameters('regtest')),rpc=SimpleNamespace(call=lambda method:'a'*64),node_id='node')
        health=SimpleNamespace(monitoring_ready=True,core_signer_ready=True,backup_status='HASH_VERIFIED')
        registry=SimpleNamespace(exchange=exchange,store=object(),journal=SimpleNamespace(has_unresolved=lambda:False),
            _binding=lambda alias:(dict(roles=('deposit','hot'),custody='online_signer'),None,None),health=lambda *args,**kwargs:health)
        return MercaWeaveOptimizer(registry,'hot'),health

    def test_backup_signer_accounting_and_journal_gates_are_preserved(self):
        for attribute,value in (('backup_status','MISSING'),('core_signer_ready',False),('monitoring_ready',False)):
            optimizer,health=self.optimizer();setattr(health,attribute,value)
            with self.assertRaises(FinancialSafetyError):optimizer._snapshot()
        optimizer,health=self.optimizer();optimizer.registry.journal.has_unresolved=lambda:True
        with self.assertRaises(FinancialSafetyError):optimizer._snapshot()

    def test_inventory_and_consolidation_previews_use_qualified_matching_groups(self):
        optimizer,health=self.optimizer()
        candidates=[dict(txid=key*64,vout=0,units=100,script='5320'+'01'*32) for key in ('e','f')]
        optimizer._snapshot=lambda:('a'*64,object(),candidates,False)
        proof=dict(pq_group_public_key='ab'*1952,pq_group_account=0,pq_group_purpose=0,pq_group_index=0,pq_address_index=0,pq_address_nonce='00'*32)
        with patch('mercatura.exchange.addresses.AddressAllocator._proof',return_value=proof):
            groups=optimizer.inventory()
            self.assertEqual((len(groups),groups[0].units,groups[0].estimated_signatures,groups[0].estimated_authorization_bytes),(1,200,1,5340))
            self.assertEqual(len(optimizer.consolidation_candidates()),1)
            self.assertFalse(groups[0].candidate_view_complete)
            plan=optimizer.plan_inputs(Amount(150),maximum_fee=Amount(1))
            self.assertFalse(plan.financial_authorization);self.assertFalse(plan.estimates['claim_or_reservation_created'])
            self.assertEqual(len(plan.inputs),2)
            self.assertFalse(plan.estimates['candidate_view_complete'])
            with self.assertRaises(FinancialSafetyError):optimizer.plan_inputs(Amount(150),maximum_inputs=1)
            with self.assertRaises(TypeError):plan.inputs[0]['units']=1
        with self.assertRaises(ValidationError):optimizer.consolidation_candidates(minimum_inputs=1)
