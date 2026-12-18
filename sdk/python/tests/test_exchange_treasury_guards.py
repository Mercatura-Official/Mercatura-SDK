# SPDX-License-Identifier: MIT
from pathlib import Path
from types import SimpleNamespace
import tempfile
import unittest
from unittest.mock import Mock,patch
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import FinancialSafetyError
from mercatura.exchange import SQLiteExchangeStore,AccountingService,WithdrawalService
from mercatura.exchange.models import ExchangeIdentity,canonical
from mercatura.exchange.treasury import (TreasuryService,ConfiguredOfflineVerifier,LiquidityPolicy,
    LiquidityMonitor,OfflineCoreSigner,TreasuryEnvelope)
from mercatura.network import network_parameters
import test_exchange_treasury as fixtures


class TreasuryGuardTests(unittest.TestCase):
    def prepare(self,store):
        manifest=fixtures.TreasuryTests().prepare(store)
        with store._atomic() as db:db.execute('UPDATE ex_wallets SET roles=? WHERE alias=?',(canonical(['deposit','hot']),'deposit'))
        exchange=SimpleNamespace(identity=ExchangeIdentity('exchange',network_parameters('regtest')),node_id='node',rpc=SimpleNamespace(call=Mock(return_value='a'*64)))
        client=SimpleNamespace(_operations=SimpleNamespace(),rpc=object(),address_info=Mock(return_value=dict(ismine=False)))
        registry=SimpleNamespace(exchange=exchange,store=store,journal=SimpleNamespace(has_unresolved=lambda:False))
        registry.select=lambda role,alias:store.wallets('exchange',alias)[0]
        registry._binding=lambda alias:(store.wallets('exchange',alias)[0],client,None)
        registry.health=lambda *args,**kwargs:SimpleNamespace(monitoring_ready=True,withdrawal_ready=True)
        account=object.__new__(AccountingService);account.registry=registry;account.alias='deposit';account.store=store
        account.require_ready=Mock();account.monitor=SimpleNamespace(_accounting=Mock())
        verifier=ConfiguredOfflineVerifier(manifest.digest,operator_id='custody-operator',recovery_test_id='restore-test',assert_offline_isolation_verified=True)
        service=TreasuryService(registry,accounting=account,custody_verifier=verifier,allowed_destinations=manifest.addresses,
            liquidity_policy=LiquidityPolicy(Amount(100),Amount(500),Amount(1000)))
        service.liquidity.observe=Mock(return_value=SimpleNamespace(available=Amount(1000)))
        return service,manifest,client
    def test_outbound_requires_allowlist_authorization_and_liquidity_floor(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,manifest,_=self.prepare(store);kwargs=dict(custody_id='custody',destination=manifest.addresses[1],amount=Amount(200),fee_limits=FeeLimits(Amount(20),FeeRate(1,1)))
            with self.assertRaises(FinancialSafetyError):service.authorize('transfer',**kwargs)
            service.liquidity.observe.return_value.available=Amount(250)
            with self.assertRaises(FinancialSafetyError):service.authorize('transfer',**kwargs,authorize=True)
            service.liquidity.observe.return_value.available=Amount(1000)
            result=service.authorize('transfer',**kwargs,authorize=True)
            self.assertEqual(result.state,'AUTHORIZED')
            generic=WithdrawalService(service.registry,accounting=service.accounting)
            with self.assertRaises(FinancialSafetyError):generic.claim('transfer')
            self.assertEqual(store.financial_operation('exchange','transfer')['kind'],'TREASURY_OUT')
    def test_replenishment_request_is_public_immutable_and_never_signs_online(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,manifest,client=self.prepare(store)
            request=service.request_replenishment('replenish',custody_id='custody',amount=Amount(200),fee_limits=FeeLimits(Amount(20),FeeRate(1,1)),authorize=True)
            self.assertEqual(TreasuryEnvelope.from_json(request.to_json()).to_dict(),request.to_dict())
            self.assertEqual(request['purpose'],'TREASURY_IN')
            with self.assertRaises(TypeError):request['scope']['network']='main'
            with self.assertRaises(FinancialSafetyError):WithdrawalService(service.registry,accounting=service.accounting).claim('replenish')
            self.assertEqual(store.financial_operation('exchange','replenish')['txid'],None)
            self.assertEqual(store._db.execute('SELECT count(*) FROM ex_credit_requests').fetchone()[0],0)
    def test_offline_signer_refuses_online_or_unready_core(self):
        rpc=SimpleNamespace(endpoint=SimpleNamespace(network=network_parameters('regtest')),
            call=Mock(return_value=dict(version=10004,networkactive=True,connections=0)))
        wallet=SimpleNamespace(rpc=rpc,_operations=object(),readiness=Mock(return_value=SimpleNamespace(ready=True)))
        with self.assertRaises(FinancialSafetyError):OfflineCoreSigner(wallet)
        signer=OfflineCoreSigner(wallet,assert_offline_operator=True)
        with self.assertRaises(FinancialSafetyError):signer._ready()
        rpc.call.return_value['networkactive']=False;wallet.readiness.return_value.ready=False
        with self.assertRaises(FinancialSafetyError):signer._ready()
        wallet.readiness.return_value.ready=True;signer._ready()
    def test_liquidity_alert_does_not_authorize_cold_fund_movement(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,manifest,client=self.prepare(store)
            monitor=LiquidityMonitor(service.registry,'deposit',LiquidityPolicy(Amount(100),Amount(500),Amount(1000)))
            with patch('mercatura.exchange.treasury.UTXOClient') as utxo:
                value=SimpleNamespace(outpoint=SimpleNamespace(txid='c'*64,index=0),amount=Amount(50),script_pub_key=SimpleNamespace(raw=bytes.fromhex('5220'+'01'*32)))
                utxo.return_value.wallet_candidates.return_value=SimpleNamespace(outputs=(value,),complete=True)
                result=monitor.observe()
            self.assertEqual(result.status,'REPLENISHMENT_REQUIRED');self.assertEqual(result.available,Amount(50))
            self.assertFalse(result.automatic_execution_authorized)
            self.assertIsNone(store.withdrawal('exchange','anything'))

    def test_core_finalization_is_authoritative_when_process_did_not_finalize(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            service,manifest,_=self.prepare(store)
            request=service.request_replenishment('replenish',custody_id='custody',amount=Amount(200),fee_limits=FeeLimits(Amount(20),FeeRate(1,1)),authorize=True)
            destination=Address.parse(request['destination'],manifest.owner_anchor.network)
            operations=SimpleNamespace(psbt_fund=Mock(return_value=SimpleNamespace(psbt='funded',change_position=1)),
                psbt_process=Mock(return_value=SimpleNamespace(psbt='signed',complete=False)),
                psbt_finalize=Mock(return_value=SimpleNamespace(complete=True,transaction=SimpleNamespace(outputs=(
                    SimpleNamespace(index=0,amount=Amount(200),script=destination.script_pub_key),
                    SimpleNamespace(index=1,amount=Amount(90),script=manifest.owner_anchor.script_pub_key))))))
            wallet=SimpleNamespace(rpc=SimpleNamespace(endpoint=SimpleNamespace(network=destination.network)),
                _operations=operations,address_info=Mock(return_value=dict(ismine=True)))
            signer=OfflineCoreSigner(wallet,allowed_hot_destinations=(destination,),assert_offline_operator=True)
            value=SimpleNamespace(outpoint=OutPoint('c'*64,0),amount=Amount(300),script_pub_key=SimpleNamespace(raw=manifest.owner_anchor.script_pub_key))
            with patch.object(signer,'_ready'),patch('mercatura.exchange.treasury.LocalBackupVerifier') as backup,patch('mercatura.exchange.treasury.UTXOClient') as utxo:
                backup.return_value.verify.return_value.digest=manifest.backup_sha256
                utxo.return_value.wallet_candidates.return_value=SimpleNamespace(outputs=(value,),complete=True)
                result=signer.sign_replenishment(request,manifest,rate=FeeRate(1,1000),backup_path='/offline/fixture',authorize=True)
                self.assertEqual(result['psbt'],'signed')
                operations.psbt_finalize.return_value.complete=False
                with self.assertRaises(FinancialSafetyError):signer.sign_replenishment(request,manifest,rate=FeeRate(1,1000),backup_path='/offline/fixture',authorize=True)


if __name__=='__main__':unittest.main()
