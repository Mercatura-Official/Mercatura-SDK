#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Small live Core observation/emergency prerequisite; no financial transfer."""
import argparse
import json
from pathlib import Path
import tempfile
import time
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import FinancialSafetyError
from mercatura.wallet import WalletClient
from mercatura.transactions import SubmissionJournal
from mercatura.events import SQLiteEventStore
from mercatura.exchange import (Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,
    LocalBackupVerifier,DepositMonitor,SettlementEngine,AccountingService,WithdrawalService,
    OperationalMonitor,ExecutionControl,LiquidityPolicy,LiquidityMonitor)


def main(output):
    started=time.monotonic()
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk415-') as directory:
        root=Path(directory)
        with SQLiteExchangeStore(root/'exchange') as store,SubmissionJournal(root/'journal') as journal:
            registry=WalletRegistry(Exchange(ExchangeIdentity('fixture',rpc.endpoint.network),store,rpc,node_id='node'),journal)
            registry.create('hot',operation_id='create',authorize=True)
            cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
            wallet=WalletClient(rpc.for_wallet('hot'),journal)
            anchor=wallet.receive(operation_id='anchor',authorize=True)
            wallet.receive(operation_id='mw',mercaweave=True,authorize=True)
            registry.register('hot','hot',anchor,roles=('deposit','hot'),authorize=True)
            registry.backup('hot',str(root/'backup'),operation_id='backup',authorize=True,verifier=LocalBackupVerifier(assert_local_core=True))
            with SQLiteEventStore(root/'events',DepositMonitor.event_identity(registry,'hot')) as events:
                accounting=AccountingService(SettlementEngine(DepositMonitor(registry,'hot',events)))
                assert accounting.reconcile().ready
                liquidity=LiquidityMonitor(registry,'hot',LiquidityPolicy(Amount(100),Amount(500),Amount(1000)))
                monitor=OperationalMonitor(accounting,liquidity=liquidity)
                initial=monitor.collect()
                assert initial.value['metrics']['core_connected'] and initial.value['metrics']['wallet_monitoring_ready']
                assert initial.value['metrics']['native_recovery_ready'] and initial.value['metrics']['mercaweave_recovery_ready']
                assert not initial.value['metrics']['execution_suspended']
                assert initial.value['metrics']['hot_available_base_units']==0
                assert 'LIQUIDITY_REPLENISHMENT_REQUIRED' in initial.value['alerts']
                control=ExecutionControl(registry.exchange);suspended=control.suspend('emergency',actor='fixture-operator',reason='SECURITY',authorize=True)
                assert monitor.collect().value['metrics']['execution_suspended']
                service=WithdrawalService(registry,accounting=accounting)
                try:service.authorize('prohibited',wallet_alias='hot',destination=anchor,amount=Amount(1),fee_limits=FeeLimits(Amount(1),FeeRate(1,1)),authorize=True)
                except FinancialSafetyError:pass
                else:raise AssertionError('emergency barrier permitted new withdrawal authorization')
                assert store.withdrawal('fixture','prohibited') is None
                control.resume('resume',actor='fixture-operator',expected_generation=suspended['generation'],authorize=True)
                assert not monitor.collect().value['metrics']['execution_suspended']
                assert accounting.reconcile().ready
                monitor.close()
    report=dict(status='PASS',elapsed_seconds=time.monotonic()-started,live_core=True,blocks_mined=1,
        native_pq_mercaweave_recovery_observed=True,empty_hot_liquidity_alert=True,persistent_emergency_barrier=True,
        unauthorized_new_execution_blocked=True,generation_checked_resume=True,financial_transfers=0,
        scope='Small live operational composition; no capacity/mining throughput benchmark',owned_resources_cleaned=True,core_modified=False)
    output.write_text(json.dumps(report,indent=2)+'\n');print('PASS: live Core operational snapshots, native recovery, liquidity and emergency execution barrier')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--output',required=True,type=Path);args=parser.parse_args();main(args.output)
