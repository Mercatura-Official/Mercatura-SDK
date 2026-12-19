#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual default/configured settlement and surviving-receipt-block reorg gate."""
import hashlib
import json
from pathlib import Path
import time
from sdk8_live_context import ROOT,live_context,original_payment
from sdk8_core_fixture import durable
from mercatura.amounts import Amount
from mercatura.exchange import AddressAllocator
from mercatura.merchant import RPCMerchantIssuer,MerchantAddressAllocator,InvoiceService
from mercatura.transactions.models import TransactionOutput


def finish(engine):
    deadline=time.monotonic()+240;steps=0
    while time.monotonic()<deadline:
        result=engine.step(maximum_rows=16);steps+=1
        if result['complete']:return steps
    raise RuntimeError('live settlement did not complete bounded reconciliation budget')


def qualify():
    started=time.monotonic()
    with live_context() as context:
        root=context.root;cli=context.cli
        work=root/'settlement';work.mkdir(mode=0o700,exist_ok=True);path=work/'checkpoint.json'
        state=json.loads(path.read_text()) if path.exists() else dict(stage='INITIALIZED')
        durable(path,state)
        native=context.native_settlement;core=context.rpc_settlement
        defaults=[(native,'native-standard',10000),(native,'native-mercaweave',12500),(core,'rpc-standard',17500)]
        issuer=RPCMerchantIssuer(AddressAllocator(context.registry),'merchant-rpc',root/'rpc-two-invoice-backup.sqlite')
        service=InvoiceService(MerchantAddressAllocator(context.merchants,'rpc-shop',issuer),context.provider)
        invoice=service.create('rpc-two','two-confirmation-order',Amount(2500),required_confirmations=2,authorize=True)
        if state['stage']=='INITIALIZED':
            if cli('getblockcount')!=102:raise RuntimeError('initial settlement fixture height changed; reconcile before advancing')
            original_payment(context,path,state,'configured_payment',(TransactionOutput(invoice.address,invoice.amount),),coinbase_height=2)
            finish(native);finish(core)
            for engine,name,_ in defaults:
                if engine.settlement(name).current_eligible_units!=0:raise RuntimeError('default receipt settled before six confirmations')
            if core.settlement('rpc-two').current_eligible_units!=0:raise RuntimeError('zero-confirmation payment settled')
            state.update(stage='BEFORE_HEIGHT103',mempool_custom_provisional=True);durable(path,state)
        if state['stage']=='BEFORE_HEIGHT103':
            height=cli('getblockcount')
            if height==102:cli('generatetoaddress','1',context.preparation['mining_address'],rpc_timeout=120)
            elif height!=103:raise RuntimeError('interrupted first confirmation height unresolved')
            finish(native);finish(core)
            if core.settlement('rpc-two').current_eligible_units!=0:raise RuntimeError('configured2 settled after only1 confirmation')
            state['stage']='BEFORE_HEIGHT104';durable(path,state)
        if state['stage']=='BEFORE_HEIGHT104':
            height=cli('getblockcount')
            if height==103:cli('generatetoaddress','1',context.preparation['mining_address'],rpc_timeout=120)
            elif height!=104:raise RuntimeError('interrupted second confirmation height unresolved')
            finish(native);finish(core)
            if core.settlement('rpc-two').current_eligible_units!=2500:raise RuntimeError('configured2 receipt not settled at2')
            for engine,name,_ in defaults:
                if engine.settlement(name).current_eligible_units!=0:raise RuntimeError('default6 receipt settled at3')
            state.update(stage='BEFORE_HEIGHT107',configured_two_eligible=True);durable(path,state)
        if state['stage']=='BEFORE_HEIGHT107':
            height=cli('getblockcount')
            if not 104<=height<=107:raise RuntimeError('interrupted default threshold mining unresolved')
            if height<107:cli('generatetoaddress',str(107-height),context.preparation['mining_address'],rpc_timeout=180)
            finish(native);finish(core)
            for engine,name,units in defaults:
                if engine.settlement(name).current_eligible_units!=units:raise RuntimeError('default6 receipt not settled at6')
            state.update(stage='BEFORE_DEPTH_LOSS',disconnect_block=cli('getblockhash','107'),receipt_block=cli('getblockhash','102'),default_six_eligible=True)
            durable(path,state)
        if state['stage']=='BEFORE_DEPTH_LOSS':
            height=cli('getblockcount')
            if height==107:cli('invalidateblock',state['disconnect_block'])
            elif height!=106:raise RuntimeError('interrupted depth-loss state unresolved')
            if cli('getblockhash','102')!=state['receipt_block']:raise RuntimeError('receipt creation block unexpectedly disconnected')
            finish(native);finish(core)
            for engine,name,_ in defaults:
                if engine.settlement(name).current_eligible_units!=0:raise RuntimeError('default6 eligibility survived loss to5')
            if core.settlement('rpc-two').current_eligible_units!=2500:raise RuntimeError('independent2 policy incorrectly revoked at4')
            with context.store._read() as db:
                state['effects_after_loss']=dict(db.execute("SELECT kind,count(*) FROM m_effects WHERE kind LIKE 'MERCHANT_SETTLEMENT_%' GROUP BY kind"))
            finish(native);finish(core)
            with context.store._read() as db:
                if dict(db.execute("SELECT kind,count(*) FROM m_effects WHERE kind LIKE 'MERCHANT_SETTLEMENT_%' GROUP BY kind"))!=state['effects_after_loss']:
                    raise RuntimeError('duplicate observations created duplicate settlement effects')
            state.update(stage='BEFORE_RESTORATION',surviving_block_depth_loss_verified=True);durable(path,state)
        if state['stage']=='BEFORE_RESTORATION':
            height=cli('getblockcount')
            if height==106:cli('reconsiderblock',state['disconnect_block'])
            elif height!=107:raise RuntimeError('interrupted original-chain restoration unresolved')
            if cli('getblockhash','107')!=state['disconnect_block']:raise RuntimeError('original threshold block not restored')
            finish(native);finish(core)
            state['stage']='RESTORED';durable(path,state)
        if state['stage'] not in ('RESTORED','QUALIFIED'):raise RuntimeError('unrecognized settlement continuation stage')
        finish(native);finish(core)
        results=[]
        for engine,name,units in defaults+[(core,'rpc-two',2500)]:
            value=engine.settlement(name)
            if value.current_eligible_units!=units:raise RuntimeError('restored settlement projection inconsistent')
            results.append(dict(invoice=name,**value.to_dict()))
        with context.store._read() as db:
            effects=dict(db.execute("SELECT kind,count(*) FROM m_effects WHERE kind LIKE 'MERCHANT_SETTLEMENT_%' GROUP BY kind"))
        if effects!={'MERCHANT_SETTLEMENT_ELIGIBLE':7,'MERCHANT_SETTLEMENT_REVERSED':3}:raise RuntimeError('unexpected settlement/reversal effect counts')
        state.update(stage='QUALIFIED',qualified_height=107,effects=effects);durable(path,state)
        inputs=['merchant/payments.py','merchant/payment_sources.py','merchant/settlement.py','exchange/store.py','exchange/merchant_schema.py','exchange/settlement.py','wallet/sync.py']
        report=dict(schema_version=1,status='PASS',scope='SDK8.6 actual merchant policy eligibility; no spending/fulfillment/finality authorization',
            fixture=str(root.relative_to(ROOT)),synthetic_regtest=True,core_version='1.0.4',height=107,
            receipts=4,default_policy=6,configured_policy=2,zero_confirmation_settlement=False,
            configured_one_to_two_crossing=True,default_five_to_six_crossing=True,
            surviving_receipt_block_depth_loss=True,independent_lower_threshold_preserved=True,
            original_chain_restoration=True,duplicate_financial_effects=False,effects=effects,results=results,
            additional_blocks_mined=5,mature_chain_regenerated=False,native_private_keys_loaded=False,
            input_sha256={name:hashlib.sha256((ROOT/'sdk/python/src/mercatura'/name).read_bytes()).hexdigest() for name in inputs},
            seconds=round(time.monotonic()-started,3),node_state_after_context='STOPPED')
        durable(ROOT/'docs/implementation/sdk8/SDK8_6_LIVE_QUALIFICATION.json',report)
    print('PASS: actual default6/configured2, no0confsettlement, surviving receipt block6->5 reversals, original-chain restoration,7eligibility/3reversal effects; no mature-chain regeneration')


if __name__=='__main__':qualify()
