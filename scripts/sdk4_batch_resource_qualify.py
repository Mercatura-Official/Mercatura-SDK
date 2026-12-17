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
    AddressAllocator,AddressPolicy,DepositMonitor,SettlementEngine,AccountingService,BatchWithdrawalService,BatchPolicy)


def main():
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
            sender=WalletClient(rpc.for_wallet('resource_sender'),journal)
            mining=sender.receive(operation_id='mining',authorize=True)
            change=sender.receive(operation_id='sender-change',authorize=True)
            cli('generatetoaddress','101',mining.text,rpc_timeout=600)
            tx=TransactionClient(sender.rpc,journal);limits=FeeLimits(Amount(10000),FeeRate(10,1));rate=FeeRate(1,1000)
            raw=tx.construct_ordered((),tuple(TransactionOutput(address,Amount(200)) for _ in range(20)))
            funded=tx.fund(raw,change=change,rate=rate,limits=limits,operation_id='seed-fund',authorize=True,add_inputs=True)
            signed=tx.sign(funded.transaction.raw,limits=limits,operation_id='seed-sign',authorize=True)
            tx.broadcast(signed.transaction.raw,limits=limits,operation_id='seed-send',authorize=True)
            cli('generatetoaddress','1',mining.text)
            with SQLiteEventStore(root/'events',DepositMonitor.event_identity(registry,'hot')) as events:
                monitor=DepositMonitor(registry,'hot',events);accounting=AccountingService(SettlementEngine(monitor))
                for _ in range(10):
                    status=monitor.poll()
                    if status['status']=='READY':break
                assert accounting.reconcile().ready
                batches=BatchWithdrawalService(registry,accounting=accounting,policy=BatchPolicy(maximum_serialized_bytes=100000))
                batches.reconfigure(BatchPolicy(),operation_id='explicit-byte-budget-revision',authorize=True)
                for operation in ('large-pq-a','large-pq-b'):
                    batches.authorize(operation,wallet_alias='hot',destination=mining,amount=Amount(1750),fee_limits=FeeLimits(Amount(150),FeeRate(10,1)),authorize=True)
                batches.authorize_batch('large-pq',('large-pq-a','large-pq-b'),fee_limits=FeeLimits(Amount(300),FeeRate(10,1)),authorize=True)
                claim=batches.claim('large-pq');batches.reserve(claim);batches.construct(claim)
                batches.fund(claim,rate=rate,authorize=True);batches.sign(claim,authorize=True);batches.validate(claim)
                evidence=store.batch_selection('fixture','large-pq')['actual']
                assert evidence['serialized_bytes']>100000 and evidence['conventional_weight']<=400000
                assert evidence['signatures']==19 and evidence['verification_cost']==76
                row=store.withdrawal('fixture','large-pq')
                acceptance=TransactionClient(wallet.rpc,journal).test_acceptance(row['raw'],limits=FeeLimits(Amount(300),FeeRate(10,1)))
                assert acceptance['allowed'] and acceptance['fee_size']>=evidence['serialized_bytes']
                assert batches.broadcast(claim,authorize=True).state=='SUBMITTED'
                cli('generatetoaddress','1',mining.text)
                assert batches.reconcile(claim).state=='CONFIRMED' and accounting.reconcile().ready
                print('PASS: actual',evidence['serialized_bytes'],'serialized bytes;',evidence['conventional_weight'],
                    'conventional weight; 19 PQ signatures; Core full-byte fee size',acceptance['fee_size'],'and confirmed batch; explicit audited policy revision')


if __name__=='__main__':main()
