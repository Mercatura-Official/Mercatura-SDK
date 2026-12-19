#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Current per-step liquidity guards with real competing input reservations.

All original transactions/blocks are reused. New intents are explicitly cancelled
before construction/signing/submission; no financial transaction is repeated.
"""
import json
from sdk8_live_context import ROOT
from sdk8_finance_context import finance_context,ready
from sdk8_core_fixture import durable
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import FinancialSafetyError
from mercatura.exchange import ExchangePolicy,BatchWithdrawalService,BatchPolicy,TreasuryService,LiquidityPolicy,ConfiguredOfflineVerifier
from mercatura.exchange.treasury import _manifest
from mercatura.merchant import MerchantPayouts,MerchantColdTreasury


def main():
    path=ROOT/'.qualification/sdk8/fixtures/merchant-main/finance/liquidity-guard.json'
    state=json.loads(path.read_text()) if path.exists() else dict(stage='INITIALIZED',claims={})
    if state['stage'] not in ('INITIALIZED','BLOCKER_RESERVED'):raise RuntimeError('original liquidity checkpoint requires inspection; never reset')
    durable(path,state)
    with finance_context() as c:
        report=ready(c);before=int(report.value['actual_wallet_units']);height=c.cli('getblockcount')
        if before!=15120 or height!=125:raise RuntimeError('original SDK8.10 prerequisite changed')
        cold=json.loads((ROOT/'.qualification/sdk8/fixtures/merchant-cold/custody.json').read_text());manifest=_manifest(cold['manifest'],c.network)
        verifier=ConfiguredOfflineVerifier(manifest.digest,operator_id='sdk8-owned-offline-operator',recovery_test_id=manifest.recovery_test_id,assert_offline_isolation_verified=True)
        policy=LiquidityPolicy(Amount(100),Amount(5000),Amount(20000));limits=FeeLimits(Amount(100),FeeRate(1,1))
        cold_engine=TreasuryService(c.registry,accounting=c.accounting,custody_verifier=verifier,allowed_destinations=manifest.addresses,liquidity_policy=policy)
        treasury=MerchantColdTreasury(c.merchants,'native-shop',cold_engine)
        c.registry.exchange.policy=ExchangePolicy(enable_batching=True)
        batch=BatchWithdrawalService(c.registry,accounting=c.accounting,policy=BatchPolicy(maximum_size=4,interval_seconds=0))
        recipients=json.loads((c.root/'finance/refunds-live.json').read_text())
        destinations=tuple(Address.parse(recipients['destination-'+k],c.network) for k in ('standard','group'))
        payouts=MerchantPayouts(c.merchants,'native-shop',batch,allowed_destinations=destinations,liquidity_policy=policy)
        if state['stage']=='INITIALIZED':
            payouts.authorize_payout('liquidity-victim',destination=destinations[0],amount=Amount(100),fee_limits=limits,authorize=True)
            treasury.authorize_transfer('liquidity-cold-victim',custody_id='vault',destination=manifest.addresses[1],amount=Amount(100),fee_limits=limits,authorize=True)
            payouts.authorize_payout('liquidity-blocker',destination=destinations[0],amount=Amount(14900),fee_limits=limits,authorize=True)
            for local,service in (('liquidity-victim',payouts),('liquidity-cold-victim',treasury),('liquidity-blocker',payouts)):
                if local in state['claims']:continue
                value=service.claim(local);state['claims'][local]=dict(operation_id=value.operation_id,token=value.token);durable(path,state)
        from mercatura.exchange.models import OperationClaim
        claims={k:OperationClaim(**v) for k,v in state['claims'].items()}
        if state['stage']=='INITIALIZED':payouts.reserve('liquidity-blocker',claims['liquidity-blocker'])
        state['stage']='BLOCKER_RESERVED';durable(path,state)
        for local,service in (('liquidity-victim',payouts),('liquidity-cold-victim',treasury)):
            try:service.reserve(local,claims[local])
            except FinancialSafetyError as error:
                if error.sdk_code!=8007:raise
            else:raise RuntimeError('competing reservations defeated merchant minimum liquidity')
            original=c.store.withdrawal(c.identity.instance_id,service.get(local).operation_id)
            if original['state']!='CLAIMED' or original['inputs'] is not None or original['raw'] is not None:raise RuntimeError('rejected liquidity operation made financial progress')
            service.cancel(local,claims[local],authorize=True)
        payouts.cancel('liquidity-blocker',claims['liquidity-blocker'],authorize=True)
        after=ready(c)
        if int(after.value['actual_wallet_units'])!=before or c.cli('getblockcount')!=height:raise RuntimeError('guard gate changed financial balance or chain')
        state['stage']='QUALIFIED';durable(path,state)
        result=dict(schema_version=1,status='PASS',subphase='SDK8.10',synthetic_regtest=True,current_payout_and_cold_guards=True,
            qualified_actual_input_reservation=True,rejected_competing_operations=2,original_claimed_states_preserved=True,
            cancelled_known_unsubmitted_intents=3,original_balance_preserved_base_units=str(before),new_signed_transactions=0,new_financial_submissions=0,new_blocks=0,
            completed_positive_financial_execution='SDK8_10_LIVE_QUALIFICATION.json unchanged SDK4 engines, amounts, destinations, custody and financial evidence reused; this gate qualifies added per-stage liquidity checks',
            persistent_checkpoint=str(path.relative_to(ROOT)),node_state_after_context='STOPPED')
        durable(ROOT/'docs/implementation/sdk8/SDK8_10_LIQUIDITY_QUALIFICATION.json',result)
    print('PASS: current payout/cold minimum guards rejected2competing requests after actual reservation;3original unsigned intents cancelled; original15120balance/chain125 preserved;0signatures/submissions/mining')


if __name__=='__main__':main()
