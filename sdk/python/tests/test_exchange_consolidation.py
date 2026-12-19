# SPDX-License-Identifier: MIT
from dataclasses import FrozenInstanceError,replace
from types import SimpleNamespace
from unittest.mock import Mock,patch
import unittest
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate,authorization_witness_size
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.exchange import ConsolidationPolicy,ConsolidationPlanner,ConsolidationService,GroupInventory
from mercatura.network import network_parameters


class ConsolidationTests(unittest.TestCase):
    def setup_planner(self,**policy):
        network=network_parameters('regtest');anchor=Address(network,2,bytes(32))
        registry=SimpleNamespace(exchange=SimpleNamespace(identity=SimpleNamespace(network=network),rpc=SimpleNamespace(call=Mock(return_value='a'*64))),
            select=Mock(),_binding=Mock(return_value=(dict(anchor=anchor.text),None,None)),
            health=Mock(return_value=SimpleNamespace(monitoring_ready=True,backup_status='HASH_VERIFIED')))
        return ConsolidationPlanner(registry,'deposit','hot',policy=ConsolidationPolicy(**policy)),registry

    def group(self,scheme,count,offset=0,units=1000,group='qualified-group'):
        inputs=tuple(dict(txid=format(index+1+offset,'064x'),vout=0,units=units,script=('5320' if scheme=='MERCAWEAVE' else '5220')+'01'*32) for index in range(count))
        mw=count if scheme=='MERCAWEAVE' else 0;pq=count-mw
        return GroupInventory(scheme,group if mw else None,inputs,count*units,pq+(1 if mw else 0),authorization_witness_size(pq,1 if mw else 0,mw))

    def preview(self,planner,groups,*,rate=FeeRate(1,1000),maximum=Amount(1000)):
        with patch('mercatura.exchange.consolidation.MercaWeaveOptimizer') as optimizer:
            optimizer.return_value.inventory.return_value=groups
            result=planner.preview(rate=rate,fee_limits=FeeLimits(maximum,FeeRate(1,1)))
            optimizer.assert_called_once_with(planner.registry,'deposit')
            return result

    def test_policy_is_safe_and_bounded(self):
        self.assertFalse(ConsolidationPolicy().automatic_sweeping)
        for value in (dict(minimum_inputs=1),dict(maximum_inputs=True),dict(maximum_inputs=1001),
                dict(minimum_inputs=3,maximum_inputs=2),dict(maximum_weight=400001),dict(minimum_output=Amount(0))):
            with self.assertRaises(ValidationError):ConsolidationPolicy(**value)
        with self.assertRaises(FrozenInstanceError):ConsolidationPolicy().automatic_sweeping=True

    def test_group_aware_preview_has_exact_fees_without_financial_effects(self):
        planner,registry=self.setup_planner()
        result=self.preview(planner,(self.group('STANDARD_PQ',1),self.group('MERCAWEAVE',2,offset=10)))
        self.assertEqual((result.input_total.units,len(result.inputs)),(3000,3))
        self.assertEqual(result.estimates['estimated_signatures'],2)
        self.assertEqual(result.estimates['authorization_groups'],1)
        self.assertTrue(result.inputs[0]['script'].startswith('5320'))
        self.assertEqual(result.estimated_fee,FeeRate(1,1000).fee(result.estimates['estimated_fee_size']))
        self.assertEqual(result.estimated_receive+result.estimated_fee,result.input_total)
        self.assertFalse(result.financial_authorization);self.assertFalse(result.reservation_created)
        self.assertFalse(result.estimates['customer_deposit_accounting_changed'])
        self.assertTrue(all(call.args==('getbestblockhash',) for call in registry.exchange.rpc.call.call_args_list))
        with self.assertRaises(TypeError):result.inputs[0]['units']=1

    def test_former_100k_byte_limit_is_not_reintroduced(self):
        planner,_=self.setup_planner(maximum_inputs=19)
        result=self.preview(planner,(self.group('STANDARD_PQ',19),))
        self.assertEqual(len(result.inputs),19)
        self.assertGreater(result.estimates['estimated_serialized_bytes'],100000)
        self.assertLessEqual(result.estimates['estimated_weight'],400000)
        self.assertGreaterEqual(result.estimates['estimated_fee_size'],result.estimates['estimated_serialized_bytes'])

    def test_separate_resource_fee_and_balance_limits(self):
        groups=(self.group('STANDARD_PQ',4),)
        for options in (dict(maximum_weight=100),dict(maximum_serialized_bytes=100),
                dict(maximum_verification_cost=4),dict(minimum_eligible_balance=Amount(4001))):
            planner,_=self.setup_planner(**options)
            self.assertIsNone(self.preview(planner,groups))
        planner,_=self.setup_planner(maximum_inputs=2)
        self.assertEqual(len(self.preview(planner,groups).inputs),2)
        self.assertIsNone(self.preview(planner,groups,maximum=Amount(1)))
        with self.assertRaises(FinancialSafetyError):planner.preview(rate=FeeRate(2,1),fee_limits=FeeLimits(Amount(1),FeeRate(1,1)))

    def test_recovery_and_unknown_source_inventory_fail_closed(self):
        planner,registry=self.setup_planner();registry.health.return_value.backup_status='MISSING'
        with self.assertRaises(FinancialSafetyError):self.preview(planner,())
        planner,_=self.setup_planner()
        with patch('mercatura.exchange.consolidation.MercaWeaveOptimizer') as optimizer:
            optimizer.return_value.inventory.side_effect=FinancialSafetyError(8011)
            with self.assertRaises(FinancialSafetyError):planner.preview(rate=FeeRate(1,1000),fee_limits=FeeLimits(Amount(100),FeeRate(1,1)))

    def test_incomplete_candidate_inventory_never_claims_complete_consolidation(self):
        planner,_=self.setup_planner()
        for scheme in ('STANDARD_PQ','MERCAWEAVE'):
            partial=replace(self.group(scheme,2),candidate_view_complete=False)
            with self.assertRaises(FinancialSafetyError):self.preview(planner,(partial,))

    def test_execution_revalidates_exact_inputs_from_current_four_field_snapshot(self):
        service=object.__new__(ConsolidationService);service.registry=object()
        service.accounting=SimpleNamespace(alias='deposit');values=[dict(v) for v in self.group('MERCAWEAVE',2).inputs]
        with patch('mercatura.exchange.consolidation.MercaWeaveOptimizer') as optimizer:
            optimizer.return_value._snapshot.return_value=('a'*64,None,values,True)
            self.assertEqual(service._fresh_inputs(values),values)
            changed=[dict(values[0],units=999),values[1]]
            with self.assertRaises(FinancialSafetyError):service._fresh_inputs(changed)
            optimizer.return_value._snapshot.return_value=('a'*64,None,values,False)
            with self.assertRaises(FinancialSafetyError):service._fresh_inputs(values)

    def test_tip_change_duplicates_and_uneconomical_single_member_group(self):
        planner,registry=self.setup_planner();registry.exchange.rpc.call.side_effect=['a'*64,'b'*64]
        with self.assertRaises(FinancialSafetyError):self.preview(planner,(self.group('STANDARD_PQ',2),))
        planner,_=self.setup_planner();group=self.group('STANDARD_PQ',2)
        with self.assertRaises(FinancialSafetyError):self.preview(planner,(group,group))
        planner,_=self.setup_planner(maximum_inputs=2)
        result=self.preview(planner,(self.group('MERCAWEAVE',1,offset=10),self.group('STANDARD_PQ',2)))
        self.assertEqual(result.estimates['mercaweave_inputs'],0)


if __name__=='__main__':unittest.main()
