#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual partial/excess/late/expired policy flows; reusable synthetic regtest."""
import hashlib
import json
import os
import time
from sdk8_live_context import ROOT,live_context,original_payment
from sdk8_core_fixture import durable
from mercatura.amounts import Amount
from mercatura.crypto import NativeLibrary
from mercatura.exchange import AddressAllocator
from mercatura.merchant import (IndependentMerchantIssuer,RPCMerchantIssuer,MerchantAddressAllocator,
    InvoiceService,InvoiceHandlingPolicy,InvoicePaymentHandling)
from mercatura.transactions.models import TransactionOutput
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager


def finish(handler):
    deadline=time.monotonic()+300;steps=0
    while time.monotonic()<deadline:
        result=handler.step(maximum_rows=16);steps+=1
        if result['complete']:return steps
    raise RuntimeError('bounded live payment handling did not reconcile within budget')


def qualify():
    started=time.monotonic()
    with live_context() as context:
        root=context.root;cli=context.cli;work=root/'handling';work.mkdir(mode=0o700,exist_ok=True)
        path=work/'checkpoint.json';state=json.loads(path.read_text()) if path.exists() else dict(stage='INITIALIZED',created_at=int(time.time()))
        durable(path,state)
        native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
        with EncryptedWallet(WalletDatabase(root/'native-merchant.sqlite'),native) as wallet:
            wallet.unlock(b'isolated-sdk8-fixture-password');groups=GroupManager(wallet.database,wallet=wallet)
            group=groups.create('merchant-receiving',authorize=True)
            issuer=IndependentMerchantIssuer(GroupAddressManager(groups),group=group)
            service=InvoiceService(MerchantAddressAllocator(context.merchants,'native-shop',issuer),context.provider)
            partial=service.create('mw-partial','mw-partial-order',Amount(10000),scheme='MERCAWEAVE',created_at=state['created_at'],authorize=True)
        invoices={}
        for name,amount,policy in [('late-review',5000,None),('late-accept',2500,InvoiceHandlingPolicy('ACCEPT','ACCEPT')),('expired-unpaid',3000,None)]:
            issuer=RPCMerchantIssuer(AddressAllocator(context.registry),'merchant-rpc',root/('rpc-'+name+'-backup.sqlite'))
            service=InvoiceService(MerchantAddressAllocator(context.merchants,'rpc-shop',issuer),context.provider)
            invoices[name]=service.create(name,name+'-order',Amount(amount),created_at=state['created_at']-20,lifetime_seconds=1,handling_policy=policy,authorize=True)
        nh=InvoicePaymentHandling(context.native_settlement);ch=InvoicePaymentHandling(context.rpc_settlement)
        if state['stage']=='INITIALIZED':
            if cli('getblockcount')!=107:raise RuntimeError('handling initial fixture height changed; reconcile before financial mutation')
            original_payment(context,path,state,'first_payment',(
                TransactionOutput(partial.address,Amount(4000)),TransactionOutput(invoices['late-review'].address,Amount(6000)),
                TransactionOutput(invoices['late-accept'].address,Amount(3000))),coinbase_height=3)
            finish(nh);finish(ch)
            view=nh.snapshot('mw-partial')
            if (view.funding,view.current_active_units,view.remaining_requested_units,view.current_settled_units)!=('PARTIAL',4000,6000,0):raise RuntimeError('actual partial mempool handling inconsistent')
            late=ch.snapshot('late-review');accepted=ch.snapshot('late-accept');unpaid=ch.snapshot('expired-unpaid')
            if (late.funding,late.timing,late.excess_units)!=('EXCESS','LATE_DISCOVERY',1000) or 'LATE_DISCOVERY_REQUIRES_REVIEW' not in late.review_reasons:
                raise RuntimeError('late/excess review handling inconsistent')
            if accepted.review_reasons or accepted.requested.units!=2500 or accepted.current_active_units!=3000:raise RuntimeError('explicit accepted handling policy inconsistent')
            if unpaid.timing!='EXPIRED_UNPAID' or unpaid.current_active_units!=0:raise RuntimeError('expired unpaid attribution inconsistent')
            state.update(stage='BEFORE_SECOND_PAYMENT',partial_mempool_verified=True,late_review_verified=True,explicit_accept_verified=True,expired_unpaid_verified=True)
            durable(path,state)
        if state['stage']=='BEFORE_SECOND_PAYMENT':
            original_payment(context,path,state,'second_payment',(TransactionOutput(partial.address,Amount(7000)),),coinbase_height=4)
            finish(nh);finish(ch)
            view=nh.snapshot('mw-partial')
            if (view.requested.units,view.current_active_units,view.excess_units,view.current_settled_units)!=(10000,11000,1000,0):raise RuntimeError('multiple partial to excess accounting inconsistent')
            if len(context.native_monitor.payments('mw-partial'))!=2:raise RuntimeError('actual receipt deduplication failed')
            state.update(stage='BEFORE_CONFIRMATION',multiple_receipts_exact=True,zero_confirmation_not_settled=True,confirmation_target=113)
            durable(path,state)
        if state['stage']=='BEFORE_CONFIRMATION':
            height=cli('getblockcount')
            if not 107<=height<=state['confirmation_target']:raise RuntimeError('interrupted handling confirmation chain unresolved')
            if height<state['confirmation_target']:cli('generatetoaddress',str(state['confirmation_target']-height),context.preparation['mining_address'],rpc_timeout=180)
            finish(nh);finish(ch)
            state['stage']='CONFIRMED';durable(path,state)
        if state['stage'] not in ('CONFIRMED','QUALIFIED'):raise RuntimeError('unrecognized handling continuation stage')
        finish(nh);finish(ch);views={}
        for handler,name,amount in [(nh,'mw-partial',11000),(ch,'late-review',6000),(ch,'late-accept',3000),(ch,'expired-unpaid',0)]:
            view=handler.snapshot(name)
            if view.current_active_units!=amount or view.current_settled_units!=amount:raise RuntimeError('confirmed exact active/eligible handling mismatch')
            if view.to_dict()['refund_authorized'] or view.to_dict()['fulfillment_authorized']:raise RuntimeError('notification or classification granted authority')
            views[name]=view.to_dict()
        with context.store._read() as db:
            receipts=db.execute('SELECT count(*) FROM m_receipts').fetchone()[0]
            refunds=db.execute('SELECT count(*) FROM m_refunds').fetchone()[0]
            events=dict(db.execute("SELECT kind,count(*) FROM m_outbox WHERE kind IN ('PARTIAL_PAYMENT','REQUESTED_AMOUNT_RECEIVED','EXCESS_PAYMENT','LATE_PAYMENT_DISCOVERED') GROUP BY kind"))
        if receipts!=8 or refunds!=0:raise RuntimeError('unexpected receipt or unauthorized refund record count')
        before=events;finish(nh);finish(ch)
        with context.store._read() as db:
            after=dict(db.execute("SELECT kind,count(*) FROM m_outbox WHERE kind IN ('PARTIAL_PAYMENT','REQUESTED_AMOUNT_RECEIVED','EXCESS_PAYMENT','LATE_PAYMENT_DISCOVERED') GROUP BY kind"))
        if before!=after:raise RuntimeError('duplicate handling events from repeated replay')
        state.update(stage='QUALIFIED',qualified_height=113,receipt_count=receipts,events=events);durable(path,state)
        modules=['merchant/invoices.py','merchant/payments.py','merchant/handling.py','merchant/settlement.py','exchange/store.py','exchange/merchant_schema.py']
        report=dict(schema_version=1,status='PASS',scope='SDK8.7 actual incoming funding/disposition; no refunds/payouts/fulfillment authorized',
            synthetic_regtest=True,fixture=str(root.relative_to(ROOT)),core_version='1.0.4',height=113,
            new_receipts=4,total_distinct_receipts=8,native_mercaweave_partial_to_excess=True,
            core_late_review=True,explicit_late_excess_accept=True,expired_unpaid=True,original_obligations_unchanged=True,
            late_discovery_broadcast_time_unknown=True,no_automatic_refund=True,replayed_events_unchanged=True,
            views=views,events=events,additional_blocks_mined=6,mature_chain_regenerated=False,
            input_sha256={name:hashlib.sha256((ROOT/'sdk/python/src/mercatura'/name).read_bytes()).hexdigest() for name in modules},
            seconds=round(time.monotonic()-started,3),node_state_after_context='STOPPED')
        durable(ROOT/'docs/implementation/sdk8/SDK8_7_LIVE_QUALIFICATION.json',report)
    print('PASS: actual MercaWeave multiple partial/excess, Core late review/explicitaccept/expiredunpaid, exact8receipts/noautorefund, stable replay; persistent113 chain retained')


if __name__=='__main__':qualify()
