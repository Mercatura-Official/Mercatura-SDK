# SPDX-License-Identifier: MIT
"""Consolidation boundary guards with simulated RPC; no live signature claims."""
from pathlib import Path
from types import SimpleNamespace
import tempfile
import unittest
from unittest.mock import Mock,patch
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.blockchain.utxo import OutPoint,UTXOState
from mercatura.errors import FinancialSafetyError,CompatibilityError,ExecutionState,ResourceError
from mercatura.exchange import AccountingService,SQLiteExchangeStore,WithdrawalService
from mercatura.exchange.consolidation import ConsolidationService,ConsolidationPreview
from mercatura.exchange.models import ExchangeIdentity
from mercatura.network import network_parameters
import test_exchange_internal_destinations as fixtures


class ConsolidationExecutionTests(unittest.TestCase):
    def prepare(self,store):
        destination=fixtures.InternalDestinationTests().prepare(store)
        identity=ExchangeIdentity('exchange',network_parameters('regtest'))
        exchange=SimpleNamespace(identity=identity,node_id='node',rpc=SimpleNamespace(call=Mock(return_value='a'*64)))
        client=SimpleNamespace(_operations=SimpleNamespace(),rpc=SimpleNamespace(call=Mock()))
        registry=SimpleNamespace(exchange=exchange,store=store,journal=SimpleNamespace(has_unresolved=lambda:False,evidence=lambda operation:None))
        registry.select=lambda role,alias:store.wallets('exchange',alias)[0]
        registry._binding=lambda alias:(store.wallets('exchange',alias)[0],client,None)
        registry.health=lambda *args,**kwargs:SimpleNamespace(monitoring_ready=True,core_signer_ready=True,backup_status='HASH_VERIFIED')
        services=[]
        for alias in ('deposit','hot'):
            accounting=object.__new__(AccountingService);accounting.registry=registry;accounting.store=store
            accounting.instance='exchange';accounting.alias=alias;accounting.require_ready=Mock()
            accounting.monitor=SimpleNamespace(_accounting=Mock(return_value=('a'*64,100,client)))
            services.append(accounting)
        service=ConsolidationService(registry,accounting=services[0],target_accounting=services[1])
        values=[dict(txid=key*64,vout=0,units=150,script='5220'+'01'*32) for key in ('c','f')]
        preview=ConsolidationPreview('deposit','hot','a'*64,destination,tuple(values),Amount(300),Amount(11),Amount(289),{})
        return service,preview,values,client

    def authorize(self,service,preview,values):
        with patch('mercatura.exchange.consolidation.MercaWeaveOptimizer') as optimizer:
            optimizer.return_value._snapshot.return_value=('a'*64,None,values,True)
            return service.authorize('transfer',preview=preview,fee_limits=FeeLimits(Amount(100),FeeRate(1,1)),authorize=True)

    def submitted(self,store,service,preview,values):
        self.authorize(service,preview,values);claim=service.claim('transfer')
        with patch('mercatura.exchange.consolidation.MercaWeaveOptimizer') as optimizer:
            optimizer.return_value._snapshot.return_value=('a'*64,None,values,True);service.reserve(claim)
        mapping=[dict(operation_id='transfer',vout=0,units=200,script=preview.destination.script_pub_key.hex())]
        for before,after in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED')):
            store.transition_withdrawal('exchange',claim,(before,),after,raw='synthetic',txid='d'*64,wtxid='e'*64,fee=6,mapping=mapping,change_position=1)
        store.transition_withdrawal('exchange',claim,('VALIDATED',),'SUBMISSION_PREPARED',submission='synthetic-evidence')
        store.transition_withdrawal('exchange',claim,('SUBMISSION_PREPARED',),'SUBMITTED')
        return claim

    def test_explicit_authorization_tip_and_fee_ceiling_guards(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,preview,values,_=self.prepare(store)
            with self.assertRaises(FinancialSafetyError):service.authorize('transfer',preview=preview,fee_limits=FeeLimits(Amount(100),FeeRate(1,1)))
            service.exchange.rpc.call.return_value='b'*64
            with self.assertRaises(FinancialSafetyError):self.authorize(service,preview,values)
            self.assertIsNone(store.withdrawal('exchange','transfer'))

    def test_fixed_approved_inputs_and_target_intent_are_durable(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'db'
            with SQLiteExchangeStore(path) as store:
                service,preview,values,_=self.prepare(store);result=self.authorize(service,preview,values)
                self.assertEqual(result.state,'AUTHORIZED')
                row=store.withdrawal('exchange','transfer')
                self.assertEqual(row['approved']['consolidation_inputs'],values)
                self.assertEqual(row['approved']['units'],200)
                service.target_accounting.require_ready.assert_called_once()
                generic=WithdrawalService(service.registry,accounting=service.accounting)
                with self.assertRaises(FinancialSafetyError):generic.claim('transfer')
                self.assertEqual(store.withdrawal('exchange','transfer')['state'],'AUTHORIZED')
                claim=service.claim('transfer')
                with patch('mercatura.exchange.consolidation.MercaWeaveOptimizer') as optimizer:
                    optimizer.return_value._snapshot.return_value=('a'*64,None,values[:1],True)
                    with self.assertRaises(FinancialSafetyError):service.reserve(claim)
                self.assertEqual(store.withdrawal('exchange','transfer')['state'],'CLAIMED')
            with SQLiteExchangeStore(path) as store:self.assertEqual(store.withdrawal('exchange','transfer')['approved']['consolidation_inputs'],values)

    def test_receipt_failure_holds_both_wallets_without_losing_signed_evidence(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,preview,values,_=self.prepare(store);claim=self.submitted(store,service,preview,values)
            service._observe_target=Mock(side_effect=CompatibilityError(5009,execution_state=ExecutionState.NOT_SUBMITTED))
            with self.assertRaises(FinancialSafetyError) as caught:service._receipt_or_hold(claim)
            self.assertEqual(caught.exception.execution_state,ExecutionState.AMBIGUOUS)
            self.assertTrue(caught.exception.reconciliation_required)
            self.assertFalse(caught.exception.retryable)
            row=store.withdrawal('exchange','transfer')
            self.assertEqual(row['state'],'RECONCILIATION_REQUIRED')
            self.assertEqual((row['raw'],row['txid'],row['submission']),('synthetic','d'*64,'synthetic-evidence'))
            self.assertEqual(len(row['inputs']),2)
            self.assertEqual(store.accounting_gate('exchange','hot')['status'],'RECONCILIATION_REQUIRED')
            with self.assertRaises(FinancialSafetyError):service.cancel(claim,authorize=True)

    def test_target_receipt_requires_original_transaction_outputs_and_active_chain(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,preview,values,client=self.prepare(store);claim=self.submitted(store,service,preview,values)
            change=Address.parse(store.wallets('exchange','deposit')[0]['anchor'],service.exchange.identity.network)
            transaction=SimpleNamespace(raw='synthetic',wtxid=SimpleNamespace(value='e'*64),version=2,locktime=0,
                inputs=[SimpleNamespace(outpoint=OutPoint(v['txid'],v['vout']),sequence=2**32-1) for v in values],
                outputs=[SimpleNamespace(index=0,amount=Amount(200),script=preview.destination.script_pub_key),SimpleNamespace(index=1,amount=Amount(94),script=change.script_pub_key)])
            client._operations.decode=Mock(return_value=transaction)
            count=[1]
            def call(method,params=None):
                if method=='gettransaction':return dict(txid='d'*64,hex='synthetic',walletconflicts=[],confirmations=count[0],blockhash='a'*64 if count[0] else None)
                if method=='getblockheader':return dict(hash='a'*64,height=100,confirmations=1)
                if method in ('getblockhash','getbestblockhash'):return 'a'*64
                raise AssertionError('unexpected RPC')
            client.rpc.call.side_effect=call;service._observe_target(claim)
            receipt=store.financial_operation('exchange',store._internal_receipt_id('exchange','transfer'))
            self.assertEqual((receipt['txid'],receipt['receipt']['units']),('d'*64,200))
            count[0]=0
            with patch('mercatura.exchange.consolidation.UTXOClient') as utxo:
                observed=SimpleNamespace(state=UTXOState.UNSPENT,confirmations=0,coinbase=False,best_block_hash='a'*64,
                    amount=Amount(200),script_pub_key=SimpleNamespace(raw=preview.destination.script_pub_key))
                utxo.return_value.lookup.return_value=observed
                service._observe_target(claim)
                utxo.return_value.lookup.assert_called_once_with(OutPoint('d'*64,0))
                observed.state=UTXOState.UNKNOWN
                with self.assertRaises(FinancialSafetyError):service._observe_target(claim)
            count[0]=1
            transaction.outputs[0].amount=Amount(201)
            with self.assertRaises(FinancialSafetyError):service._observe_target(claim)
            self.assertEqual(store.financial_operation('exchange',receipt['operation_id'])['receipt']['units'],200)

    def test_lost_claim_recovery_is_compare_and_update_and_cannot_resubmit(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,preview,values,_=self.prepare(store);old=self.submitted(store,service,preview,values)
            row=store.withdrawal('exchange','transfer')
            with self.assertRaises(FinancialSafetyError):service.recover_submission('transfer')
            recovered=service.recover_submission('transfer',authorize=True)
            self.assertNotEqual(old.token,recovered.token)
            with self.assertRaises(FinancialSafetyError):store.recover_submission_claim('exchange',row)
            with self.assertRaises(FinancialSafetyError):store.hold_withdrawal('exchange',old)
            with self.assertRaises(FinancialSafetyError):service.broadcast(recovered,authorize=True)
            with self.assertRaises(FinancialSafetyError):service.cancel(recovered,authorize=True)
            current=store.withdrawal('exchange','transfer')
            self.assertEqual(current['state'],'RECONCILIATION_REQUIRED')
            self.assertEqual(current['submission'],'synthetic-evidence')
            self.assertEqual(current['reserved_units'],300)

    def test_hold_write_failure_keeps_post_submission_error_ambiguous(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,preview,values,_=self.prepare(store);claim=self.submitted(store,service,preview,values)
            service._observe_target=Mock(side_effect=FinancialSafetyError(8008))
            with patch.object(store,'hold_withdrawal',side_effect=ResourceError(9011)):
                with self.assertRaises(FinancialSafetyError) as caught:service._receipt_or_hold(claim)
            self.assertEqual(caught.exception.execution_state,ExecutionState.AMBIGUOUS)
            self.assertTrue(caught.exception.reconciliation_required)
            self.assertTrue(store.financial_hold_exists('exchange','deposit'))
            self.assertEqual(store.accounting_gate('exchange','hot')['status'],'RECONCILIATION_REQUIRED')


if __name__=='__main__':unittest.main()
