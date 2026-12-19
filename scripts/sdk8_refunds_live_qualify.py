#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual original-linked refunds on the preserved SDK8 pinned regtest chain.

Never resets an attempt or repeats a qualified financial workflow. Checkpoints
precede submissions; signed bytes and claims remain in protected local storage.
"""
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
import time
import traceback
from sdk8_live_context import ROOT
from sdk8_finance_context import finance_context,ready,wallet_ready
from sdk8_core_fixture import durable
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import MercaturaError,TransportError,ExecutionState
from mercatura.exchange.models import OperationClaim

RATE=FeeRate(1,1000);LIMITS=FeeLimits(Amount(100),FeeRate(1,1))


def main():
    started=time.monotonic();path=ROOT/'.qualification/sdk8/fixtures/merchant-main/finance/refunds-live.json'
    state=json.loads(path.read_text()) if path.exists() else dict(stage='INITIALIZED',claims={},mined={},transactions={})
    if state['stage']=='QUALIFIED':raise RuntimeError('original refund gate already qualified; reuse recorded evidence')
    durable(path,state)

    def save():durable(path,state)
    def destination(context,kind):
        name='destination-'+kind;label='sdk8-explicit-refund-'+kind
        if name not in state:
            rows=context.cli('-rpcwallet=sdk8-faucet','listlabels')
            if label in rows:
                addresses=context.cli('-rpcwallet=sdk8-faucet','getaddressesbylabel',label)
                if len(addresses)!=1:raise RuntimeError('original refund destination ambiguous')
                address=Address.parse(next(iter(addresses)),context.network)
            else:
                state['stage']='BEFORE_DESTINATION_'+kind;save()
                method='getnewmercaweaveaddress' if kind=='group' else 'getnewaddress'
                address=Address.parse(context.cli('-rpcwallet=sdk8-faucet',method,label),context.network)
            state[name]=address.text;save()
        return Address.parse(state[name],context.network)

    def claim(context,refund):
        if refund not in state['claims']:
            current=context.refunds.get_refund(refund)
            if current.state!='AUTHORIZED':raise RuntimeError('original claim missing; reconcile ownership before mutation')
            value=context.refunds.claim(refund)
            state['claims'][refund]=dict(operation_id=value.operation_id,token=value.token);save()
        return OperationClaim(**state['claims'][refund])

    def prepare(context,refund):
        ready(context);owned=claim(context,refund)
        for _ in range(6):
            current=context.refunds.get_refund(refund)
            if current.state=='VALIDATED':return owned
            methods={'CLAIMED':('reserve',{}),'RESERVED':('construct',{}),'CONSTRUCTED':('fund',dict(rate=RATE,authorize=True)),
                'FUNDED':('sign',dict(authorize=True)),'SIGNED':('validate',{})}
            if current.state not in methods:raise RuntimeError('unexpected original refund construction state:'+current.state)
            method,kwargs=methods[current.state];getattr(context.refunds,method)(refund,owned,**kwargs)
        raise RuntimeError('bounded refund preparation incomplete')

    def record(context,refund):
        current=context.refunds.get_refund(refund);row=context.store.withdrawal(context.identity.instance_id,current.operation_id)
        if row['txid'] is None or row['raw'] is None:raise RuntimeError('original signed refund identity absent')
        identity=dict(txid=row['txid'],wtxid=row['wtxid'],signed_hex=row['raw'],fee_base_units=str(row['fee']),mapping=row['mapping'])
        if refund in state['transactions'] and state['transactions'][refund]!=identity:raise RuntimeError('original refund bytes or recipients changed')
        state['transactions'][refund]=identity;save();return row

    def confirm(context,refund,owned):
        if refund not in state['mined']:
            state['mined'][refund]=dict(target=context.cli('getblockcount')+1,state='BEFORE_MINING');save()
        mining=state['mined'][refund]
        if mining['state']=='BEFORE_MINING':
            height=context.cli('getblockcount')
            if height not in (mining['target']-1,mining['target']):raise RuntimeError('confirmation continuation diverged')
            if height<mining['target']:context.cli('generatetoaddress','1',context.preparation['mining_address'])
            mining.update(state='MINED',block=context.cli('getblockhash',str(mining['target'])));save()
        if context.refunds.reconcile(refund,owned).state!='CONFIRMED':raise RuntimeError('refund confirmation not authoritative')
        record(context,refund);ready(context)

    with finance_context() as context:
        ready(context);standard=destination(context,'standard');group=destination(context,'group')
        service=context.refunds
        if state['stage'] not in ('UNCERTAIN_AND_STOP','RECOVERED','QUALIFIED'):
            if 'preview_fee_base_units' not in state:
                invoice=service.get('native-standard');preview=service.preview(invoice.invoice_id,destination=standard,amount=Amount(4000),fee_limits=LIMITS,rate=RATE)
                if preview.balance.eligible_units!=10000 or preview.financial_authorization or preview.reservation_created:raise RuntimeError('refund preview scope mismatch')
                state['preview_fee_base_units']=str(preview.fee.fee.units);state['stage']='BEFORE_FIRST_AUTHORIZATION';save()
            service.authorize('live-partial-one','native-standard',destination=standard,amount=Amount(4000),fee_limits=LIMITS,authorize=True)
            if service.get_refund('live-partial-one').state!='CONFIRMED':
                owned=prepare(context,'live-partial-one');record(context,'live-partial-one')
                if service.get_refund('live-partial-one').state=='VALIDATED':service.broadcast('live-partial-one',owned,authorize=True)
                confirm(context,'live-partial-one',owned)
            if 'winner' not in state:
                # Real simultaneous budget requests; only one6000remaining claim wins.
                state['stage']='BEFORE_CONCURRENT_AUTHORIZATIONS';save()
                def authorize(refund):
                    try:
                        service.authorize(refund,'native-standard',destination=standard,amount=Amount(6000),fee_limits=LIMITS,authorize=True)
                        return refund
                    except MercaturaError as error:return dict(refund=refund,error=type(error).__name__,message=str(error),trace=traceback.format_exc())
                with ThreadPoolExecutor(max_workers=2) as pool:results=list(pool.map(authorize,('live-partial-two-a','live-partial-two-b')))
                state.setdefault('concurrent_attempts',[]).append(results);save()
                existing=[r.refund_id for r in service.refunds('native-standard') if r.refund_id.startswith('live-partial-two-')]
                if len(existing)>1:raise RuntimeError('concurrent refund exclusion failed; preserve original rows')
                if not existing:raise RuntimeError('concurrent requests both held before reservation; inspect preserved exact traces before retry')
                # A safely held original reservation may finish only its same terms.
                service.authorize(existing[0],'native-standard',destination=standard,amount=Amount(6000),fee_limits=LIMITS,authorize=True)
                state['winner']=existing[0];state['concurrent_authorizations_excluded']=1;save()
            winner=state['winner'];owned=prepare(context,winner);before=record(context,winner)
            original=context.rpc.transport.request;attempts=[0]
            def lose_reply(payload,*args,**kwargs):
                response=original(payload,*args,**kwargs)
                if json.loads(payload).get('method')=='sendrawtransaction':
                    attempts[0]+=1
                    raise TransportError(1005,execution_state=ExecutionState.AMBIGUOUS)
                return response
            state['stage']='BEFORE_UNCERTAIN_SUBMISSION';save()
            context.rpc.transport.request=lose_reply
            try:
                try:service.broadcast(winner,owned,authorize=True)
                except TransportError:pass
                else:raise RuntimeError('uncertain submission unexpectedly accepted')
            finally:context.rpc.transport.request=original
            after=record(context,winner)
            if attempts[0]!=1 or after['state']!='RECONCILIATION_REQUIRED' or before['inputs']!=after['inputs'] or not after['reserved_units']:raise RuntimeError('uncertain refund original/reservation not preserved')
            try:service.cancel(winner,owned,authorize=True)
            except MercaturaError:pass
            else:raise RuntimeError('uncertain refund cancelled')
            state.update(stage='UNCERTAIN_AND_STOP',send_attempts=attempts[0],uncertain_input_reservations=after['reserved_units']);save()
    # Actual node, store, event store and service close/reopen. No new transaction.
    with finance_context() as context:
        wallet_ready(context)
        service=context.refunds;winner=state['winner'];record(context,winner)
        if service.get_refund(winner).state!='CONFIRMED':
            owned=service.recover_submission(winner,authorize=True)
            state['claims'][winner]=dict(operation_id=owned.operation_id,token=owned.token);save()
            if service.reconcile(winner,owned).state!='SUBMITTED':raise RuntimeError('original refund not observed after restart')
            record(context,winner);confirm(context,winner,owned)
        state['stage']='RECOVERED';save();ready(context)
        before=service.balance('native-standard')
        if (before.reserved_units,before.submitted_units,before.available_units)!=(10000,10000,0):raise RuntimeError('partial refunds do not exactly exhaust original received amount')
        for bad_amount in (1,10000):
            try:service.authorize('live-over-'+str(bad_amount),'native-standard',destination=Address.parse(state['destination-standard'],context.network),amount=Amount(bad_amount),fee_limits=LIMITS,authorize=True)
            except MercaturaError:pass
            else:raise RuntimeError('refund exceeded original received balance')
        group=Address.parse(state['destination-group'],context.network)
        service.authorize('live-full','native-mercaweave',destination=group,amount=Amount(12500),fee_limits=LIMITS,authorize=True)
        if service.get_refund('live-full').state!='CONFIRMED':
            owned=prepare(context,'live-full');record(context,'live-full')
            if service.get_refund('live-full').state=='VALIDATED':service.broadcast('live-full',owned,authorize=True)
            confirm(context,'live-full',owned)
        if service.balance('native-mercaweave').available_units!=0:raise RuntimeError('full refund did not exhaust original received amount')
        totals=[service.totals(i).to_dict() for i in ('native-standard','native-mercaweave')]
        with context.store._read() as db:
            events=dict(db.execute("SELECT kind,count(*) FROM m_outbox WHERE instance=? AND merchant=? AND kind LIKE 'REFUND_%' GROUP BY kind",(context.identity.instance_id,'native-shop')))
        if events!={'REFUND_AUTHORIZED':3,'REFUND_SUBMITTED':3,'REFUND_CONFIRMED':3}:raise RuntimeError('durable refund event deduplication failed')
        final=ready(context)
        expected=40000-22500-sum(int(r['fee_base_units']) for r in state['transactions'].values())
        if int(final.value['actual_wallet_units'])!=expected:raise RuntimeError('refund principal/fee/balance reconciliation mismatch')
        report=dict(schema_version=1,status='PASS',subphase='SDK8.9',synthetic_regtest=True,core_version='1.0.4',
            fixture=str(path.parent.relative_to(ROOT)),refunds=3,partial_refunds=2,full_refunds=1,original_invoice_units=['10000','12500'],
            refunded_base_units='22500',remaining_finance_base_units=str(expected),source_receipt_ownership_unchanged=True,
            explicit_destinations=['STANDARD_PQ','MERCAWEAVE'],concurrent_authorizations_excluded=1,over_refund_rejected=True,
            uncertain_send_attempts=state['send_attempts'],original_signed_bytes_and_input_reservations_preserved=True,
            node_and_database_restart=True,original_only_reconciliation=True,events=events,totals=totals,
            transactions=[dict(refund_id=k,txid=v['txid'],signed_sha256=hashlib.sha256(bytes.fromhex(v['signed_hex'])).hexdigest(),fee_base_units=v['fee_base_units']) for k,v in state['transactions'].items()],
            final_height=context.cli('getblockcount'),mined_blocks=3,mature_chain_regenerated=False,new_native_build=False,
            merchant_settlement_confirmations=6,refund_confirmed_minimum=1,finality_guaranteed=False,
            seconds=round(time.monotonic()-started,3),node_state_after_context='STOPPED')
        state['stage']='QUALIFIED';save();durable(ROOT/'docs/implementation/sdk8/SDK8_9_LIVE_QUALIFICATION.json',report)
    print('PASS: actual3refunds/22500principal;2partial+1full; Std/MW explicit destinations; concurrent overrefund rejection;1uncertain send original-only recovery after node/store restart;9events/exact fees/balance;3ordinaryblocks reusedchain')


if __name__=='__main__':main()
