#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual Core issuance and explicit lost-reply recovery, exclusively disposable wallets."""
import json
from pathlib import Path
import tempfile
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address
from mercatura.errors import FinancialSafetyError,TransportError,ExecutionState,ResourceError
from mercatura.transactions import SubmissionJournal
from mercatura.wallet import WalletClient
from mercatura.exchange import Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,AddressAllocator,AddressPolicy


def main():
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk43-') as directory:
        root=Path(directory)
        with SQLiteExchangeStore(root/'exchange') as store,SubmissionJournal(root/'journal') as journal:
            exchange=Exchange(ExchangeIdentity('fixture',rpc.endpoint.network),store,rpc,node_id='node')
            registry=WalletRegistry(exchange,journal)
            registry.create('sdk43',operation_id='create',authorize=True)
            cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
            wallet=WalletClient(rpc.for_wallet('sdk43'),journal)
            anchor=wallet.receive(operation_id='fixture-anchor',authorize=True)
            registry.register('deposit','sdk43',anchor,roles=('deposit','hot'),authorize=True)
            allocator=AddressAllocator(registry)
            def allocate(customer,op,policy=AddressPolicy.STANDARD_PQ,**kwargs):
                return allocator.allocate(customer,'deposit',policy=policy,operation_id=op,backup_path=str(root/(op+'.dat')),authorize=True,**kwargs)
            first=allocate('customer-a','first')
            assert allocate('customer-a','lookup').address==first.address
            try:allocate('customer-b','first')
            except FinancialSafetyError:pass
            else:raise AssertionError('operation reassigned')
            rotated=allocate('customer-a','rotate',rotate=True)
            assert rotated.address!=first.address and store.allocation('fixture','first')['customer']=='customer-a'
            mw=allocate('customer-mw','mw',AddressPolicy.MERCAWEAVE)
            assert mw.address.witness_version==3 and mw.group_info['pq_address_index']<=63
            pool=allocator.preallocate('deposit',policy=AddressPolicy.STANDARD_PQ,operation_id='pool',count=2,backup_directory=root,authorize=True)
            pooled=allocate('customer-pool','pool-assign',use_preallocated=True)
            assert pooled.allocation_id in pool
            # Real Core created the address, but the client sees a lost reply.
            original=rpc.transport.request;lost=[0]
            def lose_reply(payload,*args,**kwargs):
                response=original(payload,*args,**kwargs)
                if json.loads(payload).get('method')=='getnewaddress' and lost[0]==0:
                    lost[0]+=1
                    raise TransportError(1005,execution_state=ExecutionState.AMBIGUOUS)
                return response
            rpc.transport.request=lose_reply
            try:
                try:allocate('customer-lost','lost')
                except TransportError:pass
                else:raise AssertionError('lost reply did not interrupt allocation')
            finally:rpc.transport.request=original
            assert lost[0]==1 and journal.has_unresolved()
            try:allocate('customer-lost','lost')
            except FinancialSafetyError:pass
            else:raise AssertionError('uncertain address was retried')
            reconciled=allocator.reconcile('lost',backup_path=str(root/'lost.dat'),authorize=True)
            assert reconciled.customer_id=='customer-lost' and not journal.has_unresolved()
            assert len(wallet.rpc.call('getaddressesbylabel',[store.allocation('fixture','lost')['label']]))==1
            # Successful RPC and completed journal, then local association failure.
            original_associate=store.associate_allocation
            def fail_association(*args):raise ResourceError(9011)
            store.associate_allocation=fail_association
            try:
                try:allocate('customer-db','db-failure')
                except ResourceError:pass
                else:raise AssertionError('database fault did not hold address')
            finally:store.associate_allocation=original_associate
            assert allocator.reconcile('db-failure',backup_path=str(root/'db-failure.dat'),authorize=True).customer_id=='customer-db'
            # No Core label is UNKNOWN, never permission to release/recreate an allocation.
            details=dict(kind='allocation',alias='deposit',customer='customer-unknown',policy='STANDARD_PQ',rotate=False,use_preallocated=False,node='node')
            store.reserve_allocation('fixture','unknown',details,'sdk4-no-such-label')
            assert allocator.reconcile('unknown',backup_path=str(root/'unknown.dat'),authorize=True) is None
            assert store.allocation('fixture','unknown')['state']=='RESERVED'
            # Reopening keeps permanent assignments and verified recovery artifacts.
        with SQLiteExchangeStore(root/'exchange') as store,SubmissionJournal(root/'journal') as journal:
            exchange=Exchange(ExchangeIdentity('fixture',rpc.endpoint.network),store,rpc,node_id='node')
            allocator=AddressAllocator(WalletRegistry(exchange,journal))
            assert allocator.reconcile('first',backup_path=str(root/'first.dat'),authorize=True).address==first.address
        print('PASS: actual Standard PQ/MercaWeave allocation, group/recovery evidence, rotation, pool assignment, lost Core reply, failed local persistence, explicit reconciliation and reopen')


if __name__=='__main__':main()
