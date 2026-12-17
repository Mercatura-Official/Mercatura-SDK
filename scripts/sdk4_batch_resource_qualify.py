#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Prove a >100000-byte native PQ batch fits actual Core conventional weight policy."""
from pathlib import Path
import tempfile
from sdk_core_model_qualify import isolated_core
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.addresses import Address
from mercatura.wallet import WalletClient
from mercatura.transactions import SubmissionJournal,TransactionClient,TransactionOutput
from mercatura.events import SQLiteEventStore
from mercatura.exchange import (Exchange,ExchangeIdentity,ExchangePolicy,SQLiteExchangeStore,WalletRegistry,
    AddressAllocator,AddressPolicy,DepositMonitor,SettlementEngine,AccountingService,BatchWithdrawalService,BatchPolicy,FeePolicy,FeeManager,compare_fee_outcomes)


def main(*,qualify_fees=False):
    results={}
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk4-batch-resource-') as directory:
        root=Path(directory)
        with SQLiteExchangeStore(root/'exchange') as store,SubmissionJournal(root/'journal') as journal:
            exchange=Exchange(ExchangeIdentity('fixture',rpc.endpoint.network),store,rpc,node_id='node',policy=ExchangePolicy(enable_batching=True))
            registry=WalletRegistry(exchange,journal)
            registry.create('resource_hot',operation_id='create-hot',authorize=True)
            registry.create('resource_sender',operation_id='create-sender',authorize=True)
            cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
            wallet=WalletClient(rpc.for_wallet('resource_hot'),journal)
            anchor=wallet.receive(operation_id='anchor',authorize=True)
            registry.register('hot','resource_hot',anchor,roles=('deposit','hot'),authorize=True)
            address=AddressAllocator(registry).allocate('synthetic-exchange-funding','hot',policy=AddressPolicy.STANDARD_PQ,
                operation_id='funding-address',backup_path=str(root/'backup.dat'),authorize=True).address
            grouped_address=None
            if qualify_fees:
                grouped_address=AddressAllocator(registry).allocate('synthetic-grouped-funding','hot',policy=AddressPolicy.MERCAWEAVE,
                    operation_id='grouped-funding-address',backup_path=str(root/'grouped-backup.dat'),authorize=True).address
            sender=WalletClient(rpc.for_wallet('resource_sender'),journal)
            mining=sender.receive(operation_id='mining',authorize=True)
            change=sender.receive(operation_id='sender-change',authorize=True)
            cli('generatetoaddress','103' if qualify_fees else '101',mining.text,rpc_timeout=600)
            tx=TransactionClient(sender.rpc,journal);limits=FeeLimits(Amount(10000),FeeRate(10,1));rate=FeeRate(1,1000)
            seed_outputs=tuple(TransactionOutput(address,Amount(200)) for _ in range(20))
            if qualify_fees:seed_outputs+=tuple(TransactionOutput(grouped_address,Amount(200)) for _ in range(20))
            raw=tx.construct_ordered((),seed_outputs)
            funded=tx.fund(raw,change=change,rate=rate,limits=limits,operation_id='seed-fund',authorize=True,add_inputs=True)
            signed=tx.sign(funded.transaction.raw,limits=limits,operation_id='seed-sign',authorize=True)
            tx.broadcast(signed.transaction.raw,limits=limits,operation_id='seed-send',authorize=True)
            cli('generatetoaddress','1',mining.text)
            locked=[]
            if qualify_fees:
                import json
                locked=[dict(txid=signed.transaction.txid.value,vout=o.index) for o in signed.transaction.outputs if o.script==grouped_address.script_pub_key]
                assert len(locked)==20
                cli('-rpcwallet=resource_hot','lockunspent','false',json.dumps(locked))
            with SQLiteEventStore(root/'events',DepositMonitor.event_identity(registry,'hot')) as events:
                monitor=DepositMonitor(registry,'hot',events);accounting=AccountingService(SettlementEngine(monitor))
                for _ in range(10):
                    status=monitor.poll()
                    if status['status']=='READY':break
                assert accounting.reconcile().ready
                batches=BatchWithdrawalService(registry,accounting=accounting,policy=BatchPolicy(maximum_serialized_bytes=100000))
                batches.reconfigure(BatchPolicy(),operation_id='explicit-byte-budget-revision',authorize=True)
                for operation in ('large-pq-a','large-pq-b'):
                    policy=FeePolicy('customer' if operation.endswith('a') else 'exchange','equal',Amount(2 if operation.endswith('a') else 3)) if qualify_fees else None
                    batches.authorize(operation,wallet_alias='hot',destination=mining,amount=Amount(1750),fee_limits=FeeLimits(Amount(150),FeeRate(10,1)),fee_policy=policy,authorize=True)
                batches.authorize_batch('large-pq',('large-pq-a','large-pq-b'),fee_limits=FeeLimits(Amount(300),FeeRate(10,1)),authorize=True)
                claim=batches.claim('large-pq');batches.reserve(claim);batches.construct(claim)
                batches.fund(claim,rate=rate,authorize=True);batches.sign(claim,authorize=True);batches.validate(claim)
                evidence=store.batch_selection('fixture','large-pq')['actual']
                assert evidence['serialized_bytes']>100000 and evidence['conventional_weight']<=400000
                assert evidence['signatures']==19 and evidence['verification_cost']==76
                row=store.withdrawal('fixture','large-pq')
                acceptance=TransactionClient(wallet.rpc,journal).test_acceptance(row['raw'],limits=FeeLimits(Amount(300),FeeRate(10,1)))
                assert acceptance['allowed'] and acceptance['fee_size']>=evidence['serialized_bytes']
                standard_measurement=None
                if qualify_fees:
                    manager=FeeManager(rpc);source=TransactionClient(wallet.rpc,journal)
                    standard_measurement=manager.measure_signed(source,row['raw'],limits=FeeLimits(Amount(300),FeeRate(10,1)))
                    quote=manager.quote(standard_measurement.serialized_bytes,standard_measurement.verification_cost,limits=FeeLimits(Amount(300),FeeRate(10,1)),rate=rate)
                    assert quote.available and quote.fee_size>=standard_measurement.serialized_bytes
                    auto_quote=manager.quote(standard_measurement.serialized_bytes,standard_measurement.verification_cost,limits=FeeLimits(Amount(300),FeeRate(10,1)))
                    assert auto_quote.available==(auto_quote.network_fee is not None)
                    assert accounting.fees('large-pq-a')['actual_network_fee_units'] is None
                assert batches.broadcast(claim,authorize=True).state=='SUBMITTED'
                cli('generatetoaddress','1',mining.text)
                assert batches.reconcile(claim).state=='CONFIRMED' and accounting.reconcile().ready
                if qualify_fees:
                    a=accounting.fees('large-pq-a');b=accounting.fees('large-pq-b')
                    assert a['payout_units']==b['payout_units']==1750
                    assert a['total_customer_debit_units']==1750+2+a['actual_network_fee_units']
                    assert b['total_customer_debit_units']==1753 and b['customer_network_fee_units']==0
                    cli('-rpcwallet=resource_hot','lockunspent','true',json.dumps(locked))
                    for operation in ('group-a','group-b'):
                        batches.authorize(operation,wallet_alias='hot',destination=mining,amount=Amount(1750),fee_limits=FeeLimits(Amount(150),FeeRate(10,1)),authorize=True)
                    batches.authorize_batch('grouped',('group-a','group-b'),fee_limits=FeeLimits(Amount(300),FeeRate(10,1)),authorize=True)
                    grouped_claim=batches.claim('grouped');batches.reserve(grouped_claim);batches.construct(grouped_claim)
                    batches.fund(grouped_claim,rate=rate,authorize=True);batches.sign(grouped_claim,authorize=True);batches.validate(grouped_claim)
                    group_row=store.withdrawal('fixture','grouped')
                    grouped_measurement=manager.measure_signed(source,group_row['raw'],limits=FeeLimits(Amount(300),FeeRate(10,1)))
                    assert grouped_measurement.signatures==1 and grouped_measurement.authorization_groups==1
                    assert standard_measurement.signatures==19
                    comparison=compare_fee_outcomes(standard_measurement,grouped_measurement)
                    assert comparison['serialized_byte_savings']>0 and comparison['network_fee_savings_units']>0
                    assert batches.broadcast(grouped_claim,authorize=True).state=='SUBMITTED'
                    cli('generatetoaddress','1',mining.text)
                    assert batches.reconcile(grouped_claim).state=='CONFIRMED' and accounting.reconcile().ready
                    print('PASS: Core relay/explicit estimate, equal customer/exchange fee policies, fixed charges with unchanged payouts; measured same-workload PQ/MercaWeave',comparison)
                    from dataclasses import asdict
                    results=dict(status='PASS',scope='actual isolated pinned Core; both matched transactions confirmed; synthetic funds',
                        inputs_each=19,payouts_each=[1750,1750],rate=dict(numerator=rate.numerator,denominator=rate.denominator),
                        standard={k:v for k,v in asdict(standard_measurement).items() if k!='network_fee'},
                        grouped={k:v for k,v in asdict(grouped_measurement).items() if k!='network_fee'},
                        standard_fee_units=standard_measurement.network_fee.units,grouped_fee_units=grouped_measurement.network_fee.units,
                        comparison=comparison,customer_fee_summary=dict(a),exchange_fee_summary=dict(b),
                        core_estimate_available=auto_quote.available,explicit_quote_available=quote.available)
                print('PASS: actual',evidence['serialized_bytes'],'serialized bytes;',evidence['conventional_weight'],
                    'conventional weight; 19 PQ signatures; Core full-byte fee size',acceptance['fee_size'],'and confirmed batch; explicit audited policy revision')

    return results


if __name__=='__main__':main()
