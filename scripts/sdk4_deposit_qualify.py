#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Deposit output identity and polling recovery on an owned isolated Core fixture."""
from pathlib import Path
import tempfile
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import CoreRPCError,FinancialSafetyError
from mercatura.transactions import SubmissionJournal,TransactionClient,TransactionOutput
from mercatura.wallet import WalletClient
from mercatura.events import SQLiteEventStore
from mercatura.exchange import Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,AddressAllocator,AddressPolicy,DepositMonitor,ExchangePolicy


def main(*,qualify_settlement=False,qualify_accounting=False,qualify_withdrawals=False,qualify_batches=False,qualify_recovery=False):
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk44-') as directory:
        root=Path(directory)
        with SQLiteExchangeStore(root/'exchange') as store,SubmissionJournal(root/'journal') as journal:
            exchange=Exchange(ExchangeIdentity('fixture',rpc.endpoint.network),store,rpc,node_id='node',policy=ExchangePolicy(enable_batching=qualify_batches))
            registry=WalletRegistry(exchange,journal)
            registry.create('deposit44',operation_id='create-deposit',authorize=True)
            registry.create('sender44',operation_id='create-sender',authorize=True)
            cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
            wallet=WalletClient(rpc.for_wallet('deposit44'),journal)
            anchor=wallet.receive(operation_id='anchor44',authorize=True)
            registry.register('deposit','deposit44',anchor,roles=('deposit','hot'),authorize=True)
            allocator=AddressAllocator(registry)
            def allocate(customer,policy):return allocator.allocate(customer,'deposit',policy=policy,operation_id=customer,backup_path=str(root/(customer+'.dat')),authorize=True)
            standard=allocate('standard',AddressPolicy.STANDARD_PQ)
            grouped=allocate('grouped',AddressPolicy.MERCAWEAVE)
            sender=WalletClient(rpc.for_wallet('sender44'),journal)
            mining=sender.receive(operation_id='sender-address',authorize=True)
            change=sender.receive(operation_id='sender-change',authorize=True)
            cli('generatetoaddress','101',mining.text,rpc_timeout=600)
            tx=TransactionClient(sender.rpc,journal);limits=FeeLimits(Amount(10000),FeeRate(10,1))
            def send(outputs,op):
                requests=tuple(TransactionOutput(address,Amount(units)) for address,units in outputs)
                raw=tx.construct_ordered((),requests) if qualify_batches else tx.construct((),requests)
                funded=tx.fund(raw,change=change,rate=FeeRate(1,1000),limits=limits,operation_id=op+'-fund',authorize=True,add_inputs=True)
                signed=tx.sign(funded.transaction.raw,limits=limits,operation_id=op+'-sign',authorize=True)
                return tx.broadcast(signed.transaction.raw,limits=limits,operation_id=op+'-submit',authorize=True).value
            identity=DepositMonitor.event_identity(registry,'deposit')
            with SQLiteEventStore(root/'events',identity) as events:
                monitor=DepositMonitor(registry,'deposit',events)
                def catch_up():
                    for _ in range(20):
                        result=monitor.poll()
                        if result['status']=='READY':return
                    raise AssertionError('monitor did not finish bounded catch-up')
                first=send(((standard.address,100),(grouped.address,200)),'first')
                catch_up();deposits=store.deposits('fixture','deposit')
                assert len(deposits)==2 and sum(d['units'] for d in deposits)==300
                assert all(d['observation']['status']=='UNCONFIRMED' for d in deposits)
                event_count=len(store.deposit_events('fixture',1000));catch_up()
                assert len(store.deposit_events('fixture',1000))==event_count
                block=cli('generatetoaddress','1',mining.text)[0];catch_up()
                assert all(d['observation']['confirmations']==1 for d in store.deposits('fixture','deposit'))
                cli('invalidateblock',block);catch_up()
                assert all(d['observation']['confirmations']==0 for d in store.deposits('fixture','deposit'))
                cli('reconsiderblock',block);catch_up()
                # Core status loss is UNKNOWN, not confirmed absence or permission to credit.
                original=monitor.rpc.call
                def missing(method,params=None,**kwargs):
                    if method=='gettransaction' and params[0]==first:raise CoreRPCError(-5)
                    return original(method,params,**kwargs)
                monitor.rpc.call=missing;monitor.poller.rpc=monitor.rpc
                try:
                    try:monitor.poll()
                    except FinancialSafetyError:pass
                    else:raise AssertionError('unknown transaction did not suspend recognition')
                finally:monitor.rpc.call=original
                assert store.monitor('fixture','deposit')['status']=='RECONCILIATION_REQUIRED'
                assert all(d['observation']['status']=='UNKNOWN' for d in store.deposits('fixture','deposit'))
                catch_up()
                # Repeated payment to the permanent address while the monitor is stopped.
                monitor.close()
                send(((standard.address,123),),'later')
                cli('generatetoaddress','2',mining.text,rpc_timeout=600)
            with SQLiteEventStore(root/'events',identity) as events:
                monitor=DepositMonitor(registry,'deposit',events);catch_up()
                assert len(store.deposits('fixture','deposit'))==3
                assert sum(d['units'] for d in store.deposits('fixture','deposit'))==423
                assert all(d['observation']['confirmations']>0 for d in store.deposits('fixture','deposit'))
                if qualify_settlement:
                    from mercatura.exchange import SettlementEngine,ConfirmationPolicy,ConfirmationTier
                    engine=SettlementEngine(monitor)
                    current=wallet.rpc.call('gettransaction',[first])['confirmations']
                    cli('generatetoaddress',str(23-current),mining.text,rpc_timeout=600)
                    def eligible_first():return [r for r in engine.poll() if r['txid']==first]
                    assert all(not r['eligible'] and r['observed_confirmations']==23 for r in eligible_first())
                    boundary=cli('generatetoaddress','1',mining.text)[0]
                    assert all(r['eligible'] and r['observed_confirmations']==24 for r in eligible_first())
                    cli('generatetoaddress','1',mining.text)
                    assert all(r['eligible'] and r['observed_confirmations']==25 for r in eligible_first())
                    # A configured larger-amount threshold uses actual deposit observations.
                    large=next(d for d in store.deposits('fixture','deposit') if d['units']==200)
                    tiered=ConfirmationPolicy(tiers=(ConfirmationTier(Amount(200),48),))
                    assert not tiered.evaluate(Amount(200),large['observation'],accounting_ready=True)['eligible']
                    minimum=ConfirmationPolicy(minimum_deposit=Amount(201))
                    small=minimum.evaluate(Amount(200),large['observation'],accounting_ready=True)
                    assert small['below_minimum'] and small['units']==200
                    cli('invalidateblock',boundary)
                    assert all(not r['eligible'] and r['observed_confirmations']==23 for r in eligible_first())
                    assert any(e['kind']=='DEPOSIT_ELIGIBILITY_REVOKED' for e in store.deposit_events('fixture',1000))
                    cli('reconsiderblock',boundary)
                    assert all(r['eligible'] for r in eligible_first())
                    original=monitor.rpc.call
                    def incomplete(method,params=None,**kwargs):
                        value=original(method,params,**kwargs)
                        if method=='getwalletinfo':return dict(value,accounting_complete=False)
                        return value
                    monitor.rpc.call=incomplete
                    try:
                        try:engine.poll()
                        except FinancialSafetyError:pass
                        else:raise AssertionError('incomplete accounting did not suspend settlement')
                    finally:monitor.rpc.call=original
                    assert all(not r['eligible'] for r in store.settlements('fixture','deposit'))
                    assert all(r['eligible'] for r in eligible_first())
                    print('PASS: actual 23/24/25 confirmations, amount tiers/minimum exactness, two-block reorganization across settlement and accounting suspension/recovery')
                    if qualify_recovery:
                        from sdk4_recovery_qualify import qualify_flow
                        return qualify_flow(registry,engine,root,rpc,cli,mining)
                    if qualify_withdrawals:
                        from mercatura.exchange import AccountingService,WithdrawalService,WithdrawalLimits
                        from mercatura.errors import TransportError,ExecutionState
                        accounting=AccountingService(engine)
                        class TwoApprovers:
                            policy_id='fixture-verified-approvals-v1'
                            minimum_approvers=2
                            def approvers(self,details,evidence):
                                try:details['units']=1
                                except TypeError:pass
                                else:raise AssertionError('approval adapter could mutate payout')
                                return tuple(evidence or ())
                        service=WithdrawalService(registry,accounting=accounting,limits=WithdrawalLimits(Amount(20000 if qualify_batches else 200),Amount(25000 if qualify_batches else 500)),approval_policy=TwoApprovers())
                        limits=FeeLimits(Amount(100),FeeRate(10,1))
                        try:service.authorize('unauthorized',wallet_alias='deposit',destination=mining,amount=Amount(100),fee_limits=limits)
                        except FinancialSafetyError:pass
                        else:raise AssertionError('withdrawal authorized without explicit permission')
                        try:service.authorize('insufficient-approval',wallet_alias='deposit',destination=mining,amount=Amount(100),fee_limits=limits,approval_evidence=('one',),authorize=True)
                        except FinancialSafetyError:pass
                        else:raise AssertionError('multi-person approval count bypassed')
                        def authorize_withdraw(op,recipient):
                            return service.authorize(op,wallet_alias='deposit',destination=recipient,amount=Amount(100),fee_limits=limits,approval_evidence=('verified-a','verified-b'),authorize=True)
                        def prepare_withdraw(op,recipient):
                            authorize_withdraw(op,recipient)
                            claim=service.claim(op);service.reserve(claim);service.construct(claim)
                            service.fund(claim,rate=FeeRate(1,1000),authorize=True)
                            service.sign(claim,authorize=True);service.validate(claim)
                            row=store.withdrawal('fixture',op)
                            assert row['state']=='VALIDATED' and row['raw'] and row['txid'] and row['wtxid'] and len(row['mapping'])==1
                            return claim
                        first_claim=prepare_withdraw('withdraw-standard',mining)
                        first_submission=service.broadcast(first_claim,authorize=True)
                        assert first_submission.state=='SUBMITTED'
                        block=cli('generatetoaddress','1',mining.text)[0]
                        assert service.reconcile(first_claim).state=='CONFIRMED'
                        recipient=sender.receive(operation_id='withdraw-grouped-recipient',mercaweave=True,authorize=True)
                        grouped_claim=prepare_withdraw('withdraw-grouped',recipient)
                        assert service.broadcast(grouped_claim,authorize=True).state=='SUBMITTED'
                        cli('generatetoaddress','1',mining.text)
                        assert service.reconcile(grouped_claim).state=='CONFIRMED'
                        # Signed but never submitted: owner may cancel with intact pre-send proof.
                        cancelled=prepare_withdraw('withdraw-cancel',mining)
                        assert service.cancel(cancelled,authorize=True).state=='CANCELLED'
                        ambiguous=prepare_withdraw('withdraw-lost',mining)
                        original=rpc.transport.request;attempts=[0]
                        def lose_send_reply(payload,*args,**kwargs):
                            import json
                            response=original(payload,*args,**kwargs)
                            if json.loads(payload).get('method')=='sendrawtransaction':
                                attempts[0]+=1
                                raise TransportError(1005,execution_state=ExecutionState.AMBIGUOUS)
                            return response
                        rpc.transport.request=lose_send_reply
                        try:
                            try:service.broadcast(ambiguous,authorize=True)
                            except TransportError:pass
                            else:raise AssertionError('lost broadcast reply was accepted')
                        finally:rpc.transport.request=original
                        assert attempts[0]==1 and store.withdrawal('fixture','withdraw-lost')['state']=='RECONCILIATION_REQUIRED'
                        try:service.cancel(ambiguous,authorize=True)
                        except FinancialSafetyError:pass
                        else:raise AssertionError('ambiguous withdrawal was cancelled')
                        assert service.reconcile(ambiguous).state=='SUBMITTED'
                        final_block=cli('generatetoaddress','1',mining.text)[0]
                        assert service.reconcile(ambiguous).state=='CONFIRMED'
                        cli('invalidateblock',final_block)
                        assert service.reconcile(ambiguous).state=='RECONCILIATION_REQUIRED'
                        cli('reconsiderblock',final_block)
                        assert service.reconcile(ambiguous).state=='CONFIRMED'
                        assert accounting.reconcile().ready
                        assert len([op for op in store.financial_operations('fixture','deposit') if op['txid']])==3
                        print('PASS: actual Standard PQ/MercaWeave withdrawals, external multi-person approval contract, exact input/fund reservations, signed evidence/output mapping, pre-send cancellation, one ambiguous send, reconciliation and reorg without recreation')
                        if qualify_batches:
                            from mercatura.exchange import BatchWithdrawalService,BatchPolicy
                            from mercatura.exchange.selection import measure_authorization
                            send(((standard.address,10000),(grouped.address,200),(grouped.address,200)),'batch-funding')
                            cli('generatetoaddress','1',mining.text)
                            assert accounting.reconcile().ready
                            batches=BatchWithdrawalService(registry,accounting=accounting,limits=service.limits,
                                policy=BatchPolicy(maximum_size=500),approval_policy=TwoApprovers())
                            member_limits=FeeLimits(Amount(5),FeeRate(10,1))
                            large_ids=tuple('large-'+str(index).zfill(3) for index in range(250))
                            for index,operation in enumerate(large_ids):
                                batches.authorize(operation,wallet_alias='deposit',destination=mining if index%2==0 else recipient,amount=Amount(20+index%5),fee_limits=member_limits,
                                    approval_evidence=('verified-a','verified-b'),authorize=True)
                                batches.enqueue(operation,authorize=True)
                            queued=store.queued_batches('fixture','deposit')
                            assert batches.preview(now=min(q['created'] for q in queued)+59)==()
                            plans=batches.preview(now=max(q['created'] for q in queued)+60,maximum_size=64)
                            flattened=tuple(op for plan in plans for op in plan)
                            expected_schedule=tuple(q['operation_id'] for q in sorted(queued,key=lambda q:(-q['priority'],q['created'],q['operation_id'])))
                            assert flattened==expected_schedule and set(flattened)==set(large_ids) and len(flattened)==250 and len(plans)==4
                            batches.authorize_batch('large-batch',large_ids,fee_limits=FeeLimits(Amount(1000),FeeRate(10,1)),approval_evidence=('verified-a','verified-b'),authorize=True)
                            large_claim=batches.claim('large-batch');batches.reserve(large_claim)
                            assert store.queued_batches('fixture','deposit')==()
                            try:service.claim(large_ids[0])
                            except FinancialSafetyError:pass
                            else:raise AssertionError('batched member executed individually')
                            # Reserving the large Standard PQ coin leaves an economical eligible group.
                            small_ids=('small-0','small-1')
                            for index,operation in enumerate(small_ids):
                                batches.authorize(operation,wallet_alias='deposit',destination=mining if index==0 else recipient,amount=Amount(100),
                                    fee_limits=FeeLimits(Amount(10),FeeRate(10,1)),approval_evidence=('verified-a','verified-b'),authorize=True)
                            batch_fee=FeeLimits(Amount(20),FeeRate(10,1))
                            batches.authorize_batch('small-batch',small_ids,fee_limits=batch_fee,approval_evidence=('verified-a','verified-b'),authorize=True)
                            small_claim=batches.claim('small-batch');batches.reserve(small_claim);batches.construct(small_claim)
                            batches.fund(small_claim,rate=FeeRate(1,1000),authorize=True);batches.sign(small_claim,authorize=True);batches.validate(small_claim)
                            evidence=store.batch_selection('fixture','small-batch')
                            assert evidence['actual']['authorization_groups']==1 and evidence['actual']['mercaweave_inputs']==2 and evidence['actual']['signatures']==1
                            original=rpc.transport.request;attempts=[0]
                            rpc.transport.request=lose_send_reply
                            try:
                                try:batches.broadcast(small_claim,authorize=True)
                                except TransportError:pass
                                else:raise AssertionError('batch lost reply not held')
                            finally:rpc.transport.request=original
                            assert attempts[0]==1 and all(m.state=='RECONCILIATION_REQUIRED' for m in batches.members('small-batch'))
                            try:batches.authorize_batch('forbidden-rebatch',small_ids,fee_limits=batch_fee,approval_evidence=('verified-a','verified-b'),authorize=True)
                            except FinancialSafetyError:pass
                            else:raise AssertionError('uncertain members rebatched')
                            assert batches.reconcile(small_claim).state=='SUBMITTED'
                            cli('generatetoaddress','1',mining.text)
                            assert batches.reconcile(small_claim).state=='CONFIRMED'
                            batches.construct(large_claim);batches.fund(large_claim,rate=FeeRate(1,1000),authorize=True)
                            batches.sign(large_claim,authorize=True);batches.validate(large_claim)
                            signed_large=store.withdrawal('fixture','large-batch')
                            assert len(signed_large['mapping'])==250 and len({m['vout'] for m in signed_large['mapping']})==250
                            approved_amounts={operation:20+index%5 for index,operation in enumerate(large_ids)}
                            assert all(m['units']==approved_amounts[m['operation_id']] for m in signed_large['mapping'])
                            assert batches.broadcast(large_claim,authorize=True).state=='SUBMITTED'
                            cli('generatetoaddress','1',mining.text)
                            assert batches.reconcile(large_claim).state=='CONFIRMED'
                            assert len(batches.members('large-batch'))==250 and all(m.state=='CONFIRMED' for m in batches.members('large-batch'))
                            member_ops=[op for op in store.financial_operations('fixture','deposit') if op['operation_id'] in large_ids]
                            assert sum(op['details']['units'] for op in member_ops)==5500
                            assert sum(op['network_fee'] for op in member_ops)==signed_large['fee']
                            assert accounting.reconcile().ready
                            print('PASS: actual 250-withdrawal repeated/mixed batch, deterministic scheduling/splitting, exact member/vout/fee maps, eligible two-input MercaWeave group, one ambiguous batch send and no duplicate execution/rebatch')
                    if qualify_accounting:
                        from mercatura.exchange import AccountingService
                        accounting=AccountingService(engine)
                        report=accounting.reconcile()
                        assert report.ready and report.value['actual_wallet_units']==423 and report.value['difference_units']==0
                        assert '"customer":' not in report.to_json()
                        deposit=next(d for d in store.deposits('fixture','deposit') if d['units']==100)
                        request=accounting.request_credit(first,deposit['vout'],operation_id='credit-live',authorize=True)
                        assert accounting.request_credit(first,deposit['vout'],operation_id='credit-live-alias',authorize=True).operation_id==request.operation_id
                        accounting.subscribe('fixture-ledger');accounting.subscribe('fixture-audit')
                        # Explicit synthetic external consumer: it stores the request ID before effects.
                        customer_ledger={}
                        def accept(event):
                            if event['kind']=='CREDIT_REQUESTED':
                                details=event['payload'];customer_ledger.setdefault(details['operation_id'],details['units'])
                        delivery=accounting.events('fixture-ledger',1000)
                        for event in delivery:accept(event)
                        for event in accounting.events('fixture-ledger',1000):accept(event)
                        assert sum(customer_ledger.values())==100
                        receipt=accounting.record_credit_receipt('credit-live',receipt_id='fixture-external-receipt',amount=Amount(100),authorize=True)
                        assert receipt.state=='SETTLED'
                        for event in delivery:accounting.acknowledge('fixture-ledger',event['event_id'])
                        assert accounting.events('fixture-ledger')==()
                        for event in accounting.events('fixture-audit',1000):accounting.acknowledge('fixture-audit',event['event_id'])
                        cli('invalidateblock',boundary)
                        accounting.reconcile()
                        op=next(op for op in store.financial_operations('fixture','deposit') if op['kind']=='DEPOSIT_CREDIT')
                        assert op['state']=='RECONCILIATION_REQUIRED' and op['receipt']['units']==100
                        assert sum(customer_ledger.values())==100  # No assumed recovery of external funds.
                        cli('reconsiderblock',boundary)
                        assert accounting.reconcile().ready
                        assert store.financial_operations('fixture','deposit')[0]['state']=='RECONCILIATION_REQUIRED'
                        # An unallocated, owned anchor payment is an unexpected flow, never an adjustment.
                        send(((anchor,10),),'unexpected')
                        cli('generatetoaddress','1',mining.text)
                        held=accounting.reconcile()
                        assert not held.ready and held.value['difference_units']==10 and held.value['unexpected_count']==1
                        try:accounting.request_credit(first,deposit['vout'],operation_id='forbidden-new-credit',authorize=True)
                        except FinancialSafetyError:pass
                        else:raise AssertionError('discrepancy permitted credit request')
                        assert sum(customer_ledger.values())==100
                        print('PASS: live Core balance/history reconciliation, unique credit request, explicit synthetic idempotent consumer/receipt, independent acknowledgements, credited-deposit reorg hold and unexpected-flow suspension')
        print('PASS: live Standard PQ/MercaWeave multi-output deposits, exact identities, duplicate suppression, confirmation loss, unknown status suspension, durable reopen and downtime recovery')


if __name__=='__main__':main()
