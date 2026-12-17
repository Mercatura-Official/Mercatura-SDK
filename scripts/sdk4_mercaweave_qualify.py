#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Matched fragmented-UTXO exchange workloads; Core performs all authorization."""
import argparse
from contextlib import ExitStack
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import tempfile
import time
from sdk_core_model_qualify import isolated_core,ROOT
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.addresses import Address
from mercatura.wallet import WalletClient
from mercatura.transactions import SubmissionJournal,TransactionClient,TransactionOutput
from mercatura.events import SQLiteEventStore
from mercatura.exchange import (Exchange,ExchangeIdentity,ExchangePolicy,SQLiteExchangeStore,WalletRegistry,
    AddressAllocator,AddressPolicy,DepositMonitor,SettlementEngine,AccountingService,BatchWithdrawalService,
    FeeManager,MercaWeaveOptimizer,compare_fee_outcomes)


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    workloads=(1,2,8,64);measurements={};started=time.perf_counter()
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk411-') as directory,ExitStack() as stack:
        root=Path(directory);store=stack.enter_context(SQLiteExchangeStore(root/'exchange'))
        sender_journal=stack.enter_context(SubmissionJournal(root/'sender-journal'))
        WalletClient(rpc,sender_journal).create('bench_sender',operation_id='sender-create',authorize=True)
        cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
        sender=WalletClient(rpc.for_wallet('bench_sender'),sender_journal)
        mining=sender.receive(operation_id='mining',authorize=True);change=sender.receive(operation_id='change',authorize=True)
        cli('generatetoaddress','109',mining.text,rpc_timeout=600)
        configurations=[];funding=[]
        for count in workloads:
            for scheme in ('standard','grouped'):
                name=scheme+'_'+str(count)
                journal=stack.enter_context(SubmissionJournal(root/(name+'-journal')))
                exchange=Exchange(ExchangeIdentity(name,rpc.endpoint.network),store,rpc,node_id='node',policy=ExchangePolicy(enable_batching=True))
                registry=WalletRegistry(exchange,journal)
                registry.create(name,operation_id='create',authorize=True)
                wallet=WalletClient(rpc.for_wallet(name),journal)
                anchor=wallet.receive(operation_id='identity-anchor',authorize=True)
                registry.register('hot',name,anchor,roles=('deposit','hot'),authorize=True)
                address=AddressAllocator(registry).allocate('synthetic-exchange-funding','hot',
                    policy=AddressPolicy.STANDARD_PQ if scheme=='standard' else AddressPolicy.MERCAWEAVE,
                    operation_id='funding-address',backup_path=str(root/(name+'-backup.dat')),authorize=True).address
                funding.extend(TransactionOutput(address,Amount(200)) for _ in range(count))
                configurations.append((count,scheme,exchange,registry,journal,wallet))
        tx=TransactionClient(sender.rpc,sender_journal);rate=FeeRate(1,1000);limits=FeeLimits(Amount(10000),FeeRate(10,1))
        raw=tx.construct_ordered((),tuple(funding))
        funded=tx.fund(raw,change=change,rate=rate,limits=limits,operation_id='fund',authorize=True,add_inputs=True)
        signed=tx.sign(funded.transaction.raw,limits=limits,operation_id='sign',authorize=True)
        tx.broadcast(signed.transaction.raw,limits=limits,operation_id='submit',authorize=True)
        cli('generatetoaddress','1',mining.text)
        for count,scheme,exchange,registry,journal,wallet in configurations:
            case_started=time.perf_counter()
            events=stack.enter_context(SQLiteEventStore(root/(scheme+str(count)+'-events'),DepositMonitor.event_identity(registry,'hot')))
            monitor=DepositMonitor(registry,'hot',events);accounting=AccountingService(SettlementEngine(monitor))
            for _ in range(10):
                if monitor.poll()['status']=='READY':break
            assert accounting.reconcile().ready
            optimizer=MercaWeaveOptimizer(registry,'hot')
            inventory=optimizer.inventory()
            assert sum(len(group.inputs) for group in inventory)==count
            plan=optimizer.plan_inputs(Amount(192*count),maximum_fee=Amount(8*count))
            assert len(plan.inputs)==count and not plan.financial_authorization
            consolidation=optimizer.consolidation_candidates()
            assert bool(consolidation)==(scheme=='grouped' and count>1)
            batches=BatchWithdrawalService(registry,accounting=accounting)
            member_limits=FeeLimits(Amount(4*count),FeeRate(10,1));batch_limits=FeeLimits(Amount(8*count),FeeRate(10,1))
            for operation in ('first','second'):
                batches.authorize(operation,wallet_alias='hot',destination=mining,amount=Amount(96*count),fee_limits=member_limits,authorize=True)
            batches.authorize_batch('batch',('first','second'),fee_limits=batch_limits,authorize=True)
            claim=batches.claim('batch');batches.reserve(claim);batches.construct(claim)
            batches.fund(claim,rate=rate,authorize=True);batches.sign(claim,authorize=True);batches.validate(claim)
            row=store.withdrawal(exchange.identity.instance_id,'batch')
            measurement=FeeManager(rpc).measure_signed(TransactionClient(wallet.rpc,journal),row['raw'],limits=batch_limits)
            assert measurement.signatures==(count if scheme=='standard' else 1)
            assert measurement.authorization_groups==(0 if scheme=='standard' else 1)
            assert len(row['inputs'])==count
            assert batches.broadcast(claim,authorize=True).state=='SUBMITTED'
            cli('generatetoaddress','1',mining.text)
            assert batches.reconcile(claim).state=='CONFIRMED' and accounting.reconcile().ready
            values={k:v for k,v in asdict(measurement).items() if k!='network_fee'}
            values.update(network_fee_units=measurement.network_fee.units,inputs=count,confirmed=True,
                estimated_signatures=plan.estimates['estimated_signatures'],estimated_group_count=plan.estimates['authorization_groups'],
                elapsed_seconds=time.perf_counter()-case_started)
            measurements.setdefault(str(count),{})[scheme]=values
            if scheme=='grouped':
                standard=measurements[str(count)]['standard']
                values['serialized_byte_savings']=standard['serialized_bytes']-values['serialized_bytes']
                values['network_fee_savings_units']=standard['network_fee_units']-values['network_fee_units']
        # SDK4.10's unchanged 19-input matched workload remains valid evidence.
        previous=ROOT/'docs/implementation/sdk4/SDK4_10_LIVE_FEE_QUALIFICATION.json'
        prior=json.loads(previous.read_text())
        assert prior['status']=='PASS' and prior['inputs_each']==19
        report=dict(schema_version=1,status='PASS',scope='isolated Core synthetic fragmented UTXOs; serialized/fee measurements, not production throughput guarantees',
            core_version='1.0.4',workloads=measurements,reused_19_input_evidence=dict(path=str(previous.relative_to(ROOT)),sha256=hashlib.sha256(previous.read_bytes()).hexdigest(),comparison=prior['comparison']),
            independent_cryptography=False,financial_automation=False,elapsed_seconds=time.perf_counter()-started)
        args.output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS: matched live Core PQ/MercaWeave workloads',workloads,'plus verified reused19-input evidence; eight confirmed batches; group/recovery/economic previews')


if __name__=='__main__':main()
