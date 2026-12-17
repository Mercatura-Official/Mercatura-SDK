#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""One disposable chain for PQ/MercaWeave internal-transfer qualification."""
import argparse
from contextlib import ExitStack
import hashlib
import json
from pathlib import Path
import tempfile
import time
from sdk_core_model_qualify import isolated_core,ROOT
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import FinancialSafetyError
from mercatura.events import SQLiteEventStore
from mercatura.transactions import SubmissionJournal,TransactionClient,TransactionOutput
from mercatura.wallet import WalletClient
from mercatura.exchange import (Exchange,ExchangeIdentity,ExchangePolicy,SQLiteExchangeStore,WalletRegistry,
    AddressAllocator,AddressPolicy,DepositMonitor,SettlementEngine,AccountingService,LocalBackupVerifier,
    ConsolidationService,ConsolidationPolicy,ConsolidationPlanner)


def qualify(output):
    # Validate configuration before spending time preparing the mining fixture.
    ExchangePolicy(automatic_sweeping=True);ConsolidationPolicy(automatic_sweeping=True)
    for scheme in ('STANDARD_PQ','MERCAWEAVE'):AddressPolicy(scheme)
    started=time.perf_counter();cases=[];progress=output.with_suffix('.progress.json')
    def checkpoint(stage):
        progress.write_text(json.dumps(dict(stage=stage,elapsed_seconds=time.perf_counter()-started,
            completed_cases=cases,scope='isolated synthetic regtest; no performance capacity claim'),indent=2)+'\n')
    checkpoint('starting isolated pinned Core; expected3–6minutes; new financial workflow requires runtime qualification')
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk412-') as directory,ExitStack() as stack:
        root=Path(directory);store=stack.enter_context(SQLiteExchangeStore(root/'exchange'))
        funding_journal=stack.enter_context(SubmissionJournal(root/'funding-journal'))
        WalletClient(rpc,funding_journal).create('sdk412_miner',operation_id='create-miner',authorize=True)
        cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
        miner=WalletClient(rpc.for_wallet('sdk412_miner'),funding_journal)
        mining=miner.receive(operation_id='mining',authorize=True);change=miner.receive(operation_id='change',authorize=True)
        checkpoint('preparing one shared mature synthetic funding chain')
        cli('generatetoaddress','109',mining.text,rpc_timeout=600)
        configurations=[];outputs=[];rate=FeeRate(1,1000);limits=FeeLimits(Amount(80),FeeRate(1,1))
        for scheme in ('STANDARD_PQ','MERCAWEAVE'):
            for same in (False,True):
                name=('pq' if scheme=='STANDARD_PQ' else 'mw')+('_self' if same else '_cross')
                journal=stack.enter_context(SubmissionJournal(root/(name+'-journal')))
                exchange=Exchange(ExchangeIdentity(name,rpc.endpoint.network),store,rpc,node_id='node',policy=ExchangePolicy(automatic_sweeping=True))
                registry=WalletRegistry(exchange,journal);registry.create(name,operation_id='create-source',authorize=True)
                wallet=WalletClient(rpc.for_wallet(name),journal)
                anchor=wallet.receive(operation_id='source-anchor',authorize=True)
                registry.register('source',name,anchor,roles=('deposit','hot') if same else ('deposit',),authorize=True)
                allocation=AddressAllocator(registry).allocate('opaque-fixture','source',policy=AddressPolicy(scheme),operation_id='deposit',backup_path=str(root/(name+'-backup')),authorize=True)
                target='source' if same else 'target'
                if not same:
                    registry.create(name+'_target',operation_id='create-target',authorize=True)
                    target_wallet=WalletClient(rpc.for_wallet(name+'_target'),journal)
                    target_anchor=target_wallet.receive(operation_id='target-anchor',authorize=True)
                    registry.register(target,name+'_target',target_anchor,roles=('hot',),authorize=True)
                    registry.backup(target,str(root/(name+'-target-backup')),operation_id='backup-target',authorize=True,verifier=LocalBackupVerifier(assert_local_core=True))
                outputs.extend(TransactionOutput(allocation.address,Amount(200)) for _ in range(3))
                configurations.append((name,scheme,same,exchange,registry,journal,target))
        checkpoint('funding four cases using existing qualified ordered transaction primitive')
        transaction=TransactionClient(miner.rpc,funding_journal);funding_limits=FeeLimits(Amount(1000),FeeRate(1,1))
        funded=transaction.fund(transaction.construct_ordered((),tuple(outputs)),change=change,rate=rate,limits=funding_limits,operation_id='fund',authorize=True,add_inputs=True)
        signed=transaction.sign(funded.transaction.raw,limits=funding_limits,operation_id='sign',authorize=True)
        transaction.broadcast(signed.transaction.raw,limits=funding_limits,operation_id='broadcast',authorize=True)
        cli('generatetoaddress','1',mining.text)
        for name,scheme,same,exchange,registry,journal,target in configurations:
            checkpoint('qualifying '+name)
            accounts=[]
            for alias,role in (('source','deposit'),(target,'hot')):
                if alias=='source' and accounts:accounts.append(accounts[0]);continue
                identity=DepositMonitor.event_identity(registry,alias,wallet_role=role)
                events=stack.enter_context(SQLiteEventStore(root/(name+'-'+alias+'-events'),identity))
                monitor=DepositMonitor(registry,alias,events,wallet_role=role)
                account=AccountingService(SettlementEngine(monitor))
                for _ in range(8):
                    if monitor.poll()['status']=='READY':break
                assert account.reconcile().ready,'initial accounting not ready'
                accounts.append(account)
            policy=ConsolidationPolicy(minimum_inputs=3,maximum_inputs=3,automatic_sweeping=True)
            service=ConsolidationService(registry,accounting=accounts[0],target_accounting=accounts[1],policy=policy)
            preview=ConsolidationPlanner(registry,'source',target,policy=policy).preview(rate=rate,fee_limits=limits)
            assert preview is not None and preview.input_total.units==600 and len(preview.inputs)==3
            credits=store._db.execute('SELECT count(*) FROM ex_credit_requests').fetchone()[0]
            deposits=store.deposits(name,'source')
            scheduled=scheme=='MERCAWEAVE';operation='scheduled' if scheduled else 'manual'
            service.authorize(operation,preview=preview,fee_limits=limits,not_before=0 if scheduled else None,authorize=True)
            if scheduled:
                assert service.due()==(operation,)
                result=service.run_scheduled(operation,rate=rate,authorize=True)
                row=store.withdrawal(name,operation)
                assert result.state=='SUBMITTED' and row['submission'] is not None
                cli('generatetoaddress','1',mining.text)
                claim=service.recover_submission(operation,authorize=True)
                assert service.reconcile(claim).state=='CONFIRMED'
                row=store.withdrawal(name,operation)
            else:
                claim=service.claim(operation);service.reserve(claim);service.construct(claim)
                service.fund(claim,rate=rate,authorize=True);service.sign(claim,authorize=True);service.validate(claim)
                assert service.broadcast(claim,authorize=True).state=='SUBMITTED'
                cli('generatetoaddress','1',mining.text)
                assert service.reconcile(claim).state=='CONFIRMED'
                row=store.withdrawal(name,operation)
            for account in accounts:assert account.reconcile().ready,'post-transfer accounting not ready'
            fee=row['fee'];source_report=accounts[0].reconcile().value
            assert source_report['actual_wallet_units']==(600-fee if same else 80-fee)
            if not same:assert accounts[1].reconcile().value['actual_wallet_units']==520
            assert store._db.execute('SELECT count(*) FROM ex_credit_requests').fetchone()[0]==credits
            assert [(v['txid'],v['vout'],v['units']) for v in store.deposits(name,'source')]==[(v['txid'],v['vout'],v['units']) for v in deposits]
            try:service.claim(operation)
            except FinancialSafetyError:pass
            else:raise AssertionError('duplicate claim accepted')
            if scheduled:
                try:service.run_scheduled(operation,rate=rate,authorize=True)
                except FinancialSafetyError:pass
                else:raise AssertionError('automatic financial retry accepted')
                assert service.due()==()
            cases.append(dict(scheme=scheme,self_consolidation=same,scheduled=scheduled,input_units=600,
                recipient_units=520,network_fee_units=fee,source_wallet_units=source_report['actual_wallet_units'],
                target_wallet_units=accounts[1].reconcile().value['actual_wallet_units'],core_confirmed=True,
                customer_deposit_identities_preserved=True,customer_credit_requests_created=0,duplicate_execution_rejected=True))
        checkpoint('all cases passed; cleaning only owned temporary resources')
    report=dict(status='PASS',scope='actual isolated Core1.0.4 synthetic regtest',elapsed_seconds=time.perf_counter()-started,
        cases=cases,shared_fixture=True,new_capacity_benchmark=False,runtime_dependencies=[],
        source_sha256={name:hashlib.sha256((ROOT/name).read_bytes()).hexdigest() for name in
            ('sdk/python/src/mercatura/exchange/consolidation.py','sdk/python/src/mercatura/exchange/store.py','sdk/python/src/mercatura/exchange/accounting.py')})
    output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS:4 isolated Core consolidation cases; exact internal accounting; duplicate execution rejected')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    qualify(args.output)
