#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""One actual scoped group consolidation; reuse original merchant receipt UTXOs."""
import hashlib
import json
import os
import time
from sdk8_core_fixture import durable
from sdk8_finance_context import finance_context,ready,wallet_ready
from sdk8_live_context import ROOT
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate,FeeSize
from mercatura.crypto import NativeLibrary
from mercatura.exchange import ConsolidationService,ConsolidationPolicy
from mercatura.exchange.models import OperationClaim
from mercatura.exchange.selection import measure_authorization
from mercatura.exchange.treasury import _plain
from mercatura.merchant import MerchantConsolidation,IndependentMerchantConsolidation
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_consolidation import GroupConsolidationPlanner

RATE=FeeRate(1,1000);LIMITS=FeeLimits(Amount(100),FeeRate(1,1))


def main():
    started=time.monotonic();path=ROOT/'.qualification/sdk8/fixtures/merchant-main/finance/consolidation-live.json'
    state=json.loads(path.read_text()) if path.exists() else dict(stage='INITIALIZED')
    if state['stage']=='QUALIFIED':raise RuntimeError('original consolidation already qualified; reuse its recorded evidence')
    durable(path,state)
    def save():durable(path,state)
    with finance_context() as c:
        ready(c)
        if 'independent_preview' not in state:
            native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
            with EncryptedWallet(WalletDatabase(c.root/'native-merchant.sqlite'),native) as wallet:
                wallet.unlock(b'isolated-sdk8-fixture-password')
                destination=Address.parse(AddressManager(wallet.database,wallet=wallet).allocate('sdk8-native-consolidation-preview-destination').address,c.network)
                groups=GroupManager(wallet.database,wallet=wallet)
                ready(c)
                planner=GroupConsolidationPlanner(groups,c.provider)
                monitor=IndependentMerchantConsolidation(c.merchants,'native-shop',planner,allowed_destinations=(destination,),authorize=True)
                with wallet.database._atomic(write=False) as db:before=db.execute('SELECT (SELECT count(*) FROM wallet_operations),(SELECT count(*) FROM wallet_reservations)').fetchone()
                quote=monitor.preview(destination,rate=RATE,limits=LIMITS)
                with wallet.database._atomic(write=False) as db:after=db.execute('SELECT (SELECT count(*) FROM wallet_operations),(SELECT count(*) FROM wallet_reservations)').fetchone()
                if before!=after or quote.financial_authorization or quote.reservation_created or quote.funding.selection.total.units!=33500:raise RuntimeError('independent merchant preview changed financial state or gross owned receipts')
                state['independent_preview']=dict(original_owned_receipts_base_units='33500',eligible_inputs=len(quote.funding.selection.outputs),
                    owned_destination=quote.owned_destination,saved_serialized_bytes=quote.comparison.saved_bytes,saved_fee_base_units=str(quote.comparison.saved_fee_units),
                    grouped_serialized_bytes=quote.comparison.grouped.metrics.serialized,grouped_weight=quote.comparison.grouped.metrics.weight,
                    grouped_fee_size=quote.comparison.grouped.metrics.effective,grouped_verification_cost=quote.comparison.grouped.metrics.sigop_cost,
                    private_binding_capabilities=list(c.merchants.wallet('native-shop',wallet.identity.wallet_id)['capabilities']),financial_authorization=False,
                    new_financial_operations=0,new_input_reservations=0,new_signatures=0,new_submissions=0)
                save()
        ready(c)
        policy=ConsolidationPolicy(minimum_inputs=2,maximum_inputs=2,minimum_eligible_balance=Amount(10000),minimum_output=Amount(9000))
        engine=ConsolidationService(c.registry,accounting=c.accounting,target_accounting=c.accounting,policy=policy)
        service=MerchantConsolidation(c.merchants,'native-shop',engine,authorize=True)
        local='live-group-consolidation';operation=service.operation_identity(local)
        if c.store.withdrawal(c.identity.instance_id,operation) is None:
            preview=service.preview(rate=RATE,fee_limits=LIMITS)
            if (preview is None or preview.plan.input_total.units!=10000 or len(preview.plan.inputs)!=2
                    or preview.plan.estimates['mercaweave_inputs']!=2 or preview.plan.estimates['authorization_groups']!=1
                    or preview.plan.estimates['estimated_signatures']!=1):raise RuntimeError('actual original receipts are not one eligible shared group; preserve evidence, never invent savings')
            state['preview']=dict(comparison=_plain(preview.comparison),input_total_base_units='10000',observed_tip=preview.plan.observed_tip)
            state['stage']='BEFORE_AUTHORIZATION';save()
            service.authorize(local,preview=preview,fee_limits=LIMITS,authorize=True)
        if 'claim' not in state:
            owned=service.claim(local);state['claim']=dict(operation_id=owned.operation_id,token=owned.token);save()
        owned=OperationClaim(**state['claim'])
        for _ in range(6):
            original=service.get(local)
            if original.state in ('VALIDATED','SUBMITTED','CONFIRMED'):break
            methods={'CLAIMED':('reserve',{}),'RESERVED':('construct',{}),'CONSTRUCTED':('fund',dict(rate=RATE,authorize=True)),
                'FUNDED':('sign',dict(authorize=True)),'SIGNED':('validate',{})}
            if original.state not in methods:raise RuntimeError('original consolidation requires reconciliation:'+original.state)
            method,kwargs=methods[original.state];getattr(service,method)(local,owned,**kwargs)
        row=c.store.withdrawal(c.identity.instance_id,operation)
        if row['raw'] is None or row['txid'] is None:raise RuntimeError('original signed consolidation evidence missing')
        identity=dict(txid=row['txid'],wtxid=row['wtxid'],raw=row['raw'],inputs=row['inputs'],mapping=row['mapping'],fee_base_units=str(row['fee']))
        if 'signed' in state and state['signed']!=identity:raise RuntimeError('original signed consolidation changed')
        state['signed']=identity;state['stage']='BEFORE_SUBMISSION';save()
        if row['state']=='VALIDATED':service.broadcast(local,owned,authorize=True)
        elif row['state'] not in ('SUBMITTED','CONFIRMED'):raise RuntimeError('original submission unresolved; no recreation')
        if 'confirmation_target' not in state:state['confirmation_target']=c.cli('getblockcount')+1;save()
        height=c.cli('getblockcount')
        if height==state['confirmation_target']-1:c.cli('generatetoaddress','1',c.preparation['mining_address'])
        elif height!=state['confirmation_target']:raise RuntimeError('original consolidation confirmation checkpoint diverged')
        wallet_ready(c)
        if service.reconcile(local,owned).state!='CONFIRMED':raise RuntimeError('actual original consolidation not confirmed')
        report=ready(c);actual=c.finance_wallet._operations.decode(row['raw'])
        measured=measure_authorization(actual,{(v['txid'],v['vout']):v['script'] for v in row['inputs']})
        if measured['authorization_groups']!=1 or measured['signatures']!=1 or measured['mercaweave_inputs']!=2:raise RuntimeError('actual signed group structure differs from preview')
        expected=15120-row['fee']
        if int(report.value['actual_wallet_units'])!=expected:raise RuntimeError('same-wallet consolidation changed principal instead of fee only')
        with c.store._read() as db:
            customer_credits=db.execute('SELECT count(*) FROM ex_credit_requests').fetchone()[0]
        if customer_credits:raise RuntimeError('internal consolidation created customer credit')
        result=dict(schema_version=1,status='PASS',subphase='SDK8.11',synthetic_regtest=True,core_version='1.0.4',
            merchant='native-shop',source_and_target_wallet=c.finance_alias,actual_original_group_receipts=2,input_base_units='10000',
            custody_boundaries_crossed=False,explicit_financial_authorization=True,transaction_id=row['txid'],signed_sha256=hashlib.sha256(bytes.fromhex(row['raw'])).hexdigest(),
            measured=measured,actual_weight=actual.metrics.weight,actual_fee_base_units=str(row['fee']),actual_fee_size=FeeSize(actual.metrics.serialized,actual.metrics.stripped,measured['verification_cost']).effective,
            comparison=state['preview']['comparison'],independent_sdk7_preview=state['independent_preview'],
            merchant_finance_remaining_base_units=str(expected),native_invoice_receipts_unchanged_base_units='33500',
            customer_credits_created=0,new_financial_transactions=1,new_blocks=1,final_height=c.cli('getblockcount'),
            mature_chain_regenerated=False,new_native_build=False,finality_guaranteed=False,seconds=round(time.monotonic()-started,3),node_state_after_context='STOPPED')
        state['stage']='QUALIFIED';save();durable(ROOT/'docs/implementation/sdk8/SDK8_11_LIVE_QUALIFICATION.json',result)
    print('PASS: actual2originalMWreceipts/1shared authorization, same-wallet principal retained/feeonly; independentSDK7 native33500 readonlypreview; exact distinct resource/fee comparison;1ordinaryblock/shared mature chain/no nativebuild')


if __name__=='__main__':main()
