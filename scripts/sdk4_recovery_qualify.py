#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""One shared synthetic Core fixture; actual crash after RPC before local advance."""
import argparse
from dataclasses import replace
import json
from pathlib import Path
import os
import subprocess
import sys
import time
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import FinancialSafetyError
from mercatura.events import SQLiteEventStore
from mercatura.exchange import (Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,
    DepositMonitor,SettlementEngine,AccountingService,WithdrawalService,RecoveryService)
from mercatura.exchange.models import OperationClaim
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient,Endpoint,CookieCredentials
from mercatura.transactions import SubmissionJournal


def worker(config):
    c=json.loads(Path(config).read_text());root=Path(c['root']);profile=replace(network_parameters('regtest'),mercaweave_height=0)
    with RPCClient(Endpoint(profile,port=c['port']),CookieCredentials(Path(c['cookie'])),maximum_retries=2) as rpc,SubmissionJournal(root/'journal') as journal,SQLiteExchangeStore(root/'exchange') as store:
        registry=WalletRegistry(Exchange(ExchangeIdentity('fixture',profile),store,rpc,node_id='node'),journal)
        with SQLiteEventStore(root/'events',DepositMonitor.event_identity(registry,'deposit')) as events:
            service=WithdrawalService(registry,accounting=AccountingService(SettlementEngine(DepositMonitor(registry,'deposit',events))))
            original=store.transition_withdrawal
            def interrupt(instance,claim,expected,current,**updates):
                if current=='SUBMITTED':os._exit(73)
                return original(instance,claim,expected,current,**updates)
            store.transition_withdrawal=interrupt
            original_rpc=rpc.transport.request
            def count(payload,*args,**kwargs):
                response=original_rpc(payload,*args,**kwargs)
                if json.loads(payload).get('method')=='sendrawtransaction':
                    marker=root/'actual-broadcast-count'
                    marker.write_text(str(int(marker.read_text())+1 if marker.exists() else 1))
                return response
            rpc.transport.request=count
            service.broadcast(OperationClaim(c['operation'],c['token']),authorize=True)
            raise AssertionError('crash boundary not reached')


def qualify_flow(registry,engine,root,rpc,cli,mining):
    progress=Path(__file__).resolve().parents[1]/'docs/implementation/sdk4/SDK4_14_LIVE_RECOVERY_QUALIFICATION.progress.json'
    def checkpoint(stage):progress.write_text(json.dumps(dict(stage=stage,scope='owned synthetic Core only'),indent=2)+'\n')
    checkpoint('funded fixture ready; preparing one original withdrawal')
    accounting=AccountingService(engine);service=WithdrawalService(registry,accounting=accounting)
    assert accounting.reconcile().ready
    operation='crash-after-remote-success';limits=FeeLimits(Amount(40),FeeRate(1,1))
    service.authorize(operation,wallet_alias='deposit',destination=mining,amount=Amount(80),fee_limits=limits,authorize=True)
    claim=service.claim(operation);service.reserve(claim);service.construct(claim)
    service.fund(claim,rate=FeeRate(1,1000),authorize=True);service.sign(claim,authorize=True);service.validate(claim)
    original=registry.store.withdrawal('fixture',operation)
    config=root/'recovery-worker.json';config.write_text(json.dumps(dict(root=str(root),port=rpc.endpoint.port,cookie=str(rpc.credentials.path),operation=operation,token=claim.token)));config.chmod(0o600)
    checkpoint('signed identity durable; starting worker with explicit crash boundary')
    result=subprocess.run([sys.executable,__file__,'--worker',str(config)],capture_output=True,text=True,timeout=120)
    if result.returncode!=73:
        progress.with_suffix('.failure.log').write_text(result.stdout+result.stderr)
        raise RuntimeError('owned crash worker failed before intended boundary; private failure log retained')
    checkpoint('worker terminated after remote success; reconciling exact original transaction')
    row=registry.store.withdrawal('fixture',operation)
    assert row['state']=='SUBMISSION_PREPARED' and row['raw']==original['raw']
    assert registry.journal.evidence(row['submission'])['state']=='COMPLETED'
    recovery=RecoveryService(service);assert recovery.review().financial_hold
    try:recovery.recover_submission(operation)
    except FinancialSafetyError:pass
    else:raise AssertionError('claim recovery did not require authorization')
    recovered=recovery.recover_submission(operation,authorize=True)
    try:service.reconcile(claim)
    except FinancialSafetyError:pass
    else:raise AssertionError('stale capability was accepted')
    assert recovery.reconcile(recovered).state=='SUBMITTED'
    try:service.broadcast(recovered,authorize=True)
    except FinancialSafetyError:pass
    else:raise AssertionError('recovered capability could resubmit')
    block=cli('generatetoaddress','1',mining.text)[0]
    assert recovery.reconcile(recovered).state=='CONFIRMED'
    cli('invalidateblock',block)
    assert recovery.reconcile(recovered).state=='RECONCILIATION_REQUIRED'
    cli('reconsiderblock',block)
    assert recovery.reconcile(recovered).state=='CONFIRMED'
    assert accounting.reconcile().ready
    final=registry.store.withdrawal('fixture',operation)
    assert final['txid']==original['txid'] and final['raw']==original['raw']
    assert (root/'actual-broadcast-count').read_text()=='1'
    return dict(status='PASS',actual_process_exit=73,actual_broadcasts=1,
        interrupted_boundary='Core broadcast and SDK journal complete; local exchange state still SUBMISSION_PREPARED',
        original_signed_identity_preserved=True,stale_claim_rejected=True,recovered_claim_cannot_broadcast=True,
        mempool_reconciliation=True,confirmation_loss_hold=True,reconsidered_original_confirmed=True,
        exact_accounting=True,fee_units=final['fee'],core_modified=False,
        reuse='Existing deposit fixture also rechecks23/24/25 and two-block settlement loss, unknown history and restart recovery; no capacity benchmark')


def main(output):
    from sdk4_deposit_qualify import main as shared
    started=time.monotonic();report=shared(qualify_settlement=True,qualify_recovery=True)
    report['elapsed_seconds']=time.monotonic()-started
    output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS: actual process crash, one Core submission, claim recovery and reorganization without recreation')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--worker',type=Path);parser.add_argument('--output',type=Path);args=parser.parse_args()
    if args.worker:worker(args.worker)
    elif args.output:main(args.output)
    else:parser.error('worker or output required')
