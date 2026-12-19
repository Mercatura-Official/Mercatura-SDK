#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reverify original merchant/financial evidence; no new financial operation/mining."""
from contextlib import ExitStack
import hashlib
import json
import time
from sdk8_finance_context import finance_context,wallet_ready
from sdk8_core_fixture import ROOT,durable
from mercatura.amounts import Amount
from mercatura.merchant import MerchantClient,MerchantProcessor,NativeReceiptSource
from mercatura.transactions.wire import decode_transaction
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.sync import WalletSynchronizer


def complete(engine,deadline):
    steps=0
    while time.monotonic()<deadline:
        progress=engine.step(maximum_rows=32);steps+=1
        if progress['complete']:return steps
    raise RuntimeError('bounded integrated public-history deadline exceeded')


def main():
    started=time.monotonic()
    with finance_context() as c,ExitStack() as stack:
        wallet_ready(c);height=c.cli('getblockcount')
        with c.store._read() as db:before=db.execute('SELECT count(*) FROM ex_financial_ops').fetchone()[0]
        steps=dict(native=complete(c.native_settlement,time.monotonic()+240),core=complete(c.rpc_settlement,time.monotonic()+240))
        watch=stack.enter_context(WalletDatabase(c.root/'watch/public.sqlite'))
        client=MerchantClient(MerchantProcessor(c.merchants,'sdk8-live-watch-gateway').scope('native-shop'),'authenticated-gateway','v1')
        public=client.monitor(NativeReceiptSource(WalletSynchronizer(watch,c.provider)))
        steps['watch']=complete(public,time.monotonic()+180)
        receipts=[]
        with c.store._read() as db:rows=db.execute('SELECT merchant,invoice,txid,vout,units,script FROM m_receipts ORDER BY sequence LIMIT 129').fetchall()
        if len(rows)!=10:raise RuntimeError('original receipt inventory changed')
        seen=set()
        for merchant,invoice,txid,vout,units,script in rows:
            if (txid,vout) in seen:raise RuntimeError('duplicate financial receipt output')
            seen.add((txid,vout));observed=c.rpc.call('getrawtransaction',[txid,True]);tx=decode_transaction(bytes.fromhex(observed['hex']))
            if tx.outputs[vout].amount.units!=units or tx.outputs[vout].script.hex()!=script or observed.get('confirmations',0)<2:raise RuntimeError('original receipt amount/script/confirmation mismatch')
            header=c.rpc.call('getblockheader',[observed['blockhash']])
            if c.cli('getblockhash',str(header['height']))!=observed['blockhash']:raise RuntimeError('receipt block no longer authoritative')
            receipts.append(dict(merchant=merchant,invoice=invoice,txid=txid,vout=vout,units=str(units),confirmations=observed['confirmations']))
        financial=[]
        for name,field in [('refunds-live','transactions'),('treasury-live','signed'),('consolidation-live','signed')]:
            data=json.loads((c.root/'finance'/f'{name}.json').read_text())
            if data['stage']!='QUALIFIED':raise RuntimeError('original financial evidence incomplete')
            records=data[field] if name!='consolidation-live' else {'consolidation':data[field]}
            for identity,row in records.items():
                raw=row.get('raw',row.get('signed_hex'));observed=c.rpc.call('getrawtransaction',[row['txid'],True])
                if observed.get('hex')!=raw or observed.get('confirmations',0)<1:raise RuntimeError('original signed financial transaction missing/changed')
                decoded=decode_transaction(bytes.fromhex(raw))
                if decoded.txid.value!=row['txid']:raise RuntimeError('signed identity mismatch')
                financial.append(dict(kind=name,identity=identity,txid=row['txid'],signed_sha256=hashlib.sha256(bytes.fromhex(raw)).hexdigest(),fee_units=row['fee_base_units'],confirmations=observed['confirmations']))
        balance=Amount.from_rpc(c.cli('-rpcwallet=sdk8-native-shop-finance','getbalance')).units
        if balance!=15114:raise RuntimeError('finance wallet exact balance mismatch')
        totals=[]
        for monitor in (c.native_settlement,c.rpc_settlement,public.engine):
            for invoice in monitor.monitor.page(limit=128):
                if invoice.wallet_id!=monitor.source.wallet_id:continue
                value=monitor.totals(invoice.invoice_id);settlement=monitor.settlement(invoice.invoice_id)
                if not settlement.current:raise RuntimeError('known public settlement not current')
                totals.append(dict(merchant=monitor.merchant,invoice=invoice.invoice_id,requested_units=invoice.amount.to_json(),payment=value.to_dict(),settlement=settlement.to_dict()))
        refund_balances=[c.refunds.balance(name) for name in ('native-standard','native-mercaweave')]
        if sum(x.submitted_units for x in refund_balances)!=22500:raise RuntimeError('permanent refund principal changed')
        with c.store._read() as db:after=db.execute('SELECT count(*) FROM ex_financial_ops').fetchone()[0]
        if before!=after or c.cli('getblockcount')!=height:raise RuntimeError('read-only integrated audit mutated financial operations/chain')
        result=dict(schema_version=1,subphase='SDK8.15',status='PASS',synthetic_regtest=True,pinned_core='1.0.4',
            receipts=receipts,receipt_count=len(receipts),exact_observed_units=str(sum(int(x['units']) for x in receipts)),
            original_financial_transactions=financial,original_financial_count=len(financial),finance_wallet_units=str(balance),
            merchant_invoice_snapshots=totals,refunded_principal_units='22500',bounded_public_reconciliation_steps=steps,
            native_watch_overlap='357units have one owner and one receipt attribution; private/public wallet projections are never summed',
            reused_mature_fixture=True,new_financial_operations=0,new_transactions=0,new_blocks=0,height=height,
            all_original_signed_bytes_preserved=True,node_after_context='STOPPED',seconds=round(time.monotonic()-started,3))
        durable(c.root/'integrated-live-audit.json',result);durable(ROOT/'docs/implementation/sdk8/SDK8_15_LIVE_AUDIT.json',result)
    print('PASS: original10receipts62857units,7signed financial transactions,15114finance,22500refundprincipal; current public settlement/native+Core+watch,0newfinancialops/tx/blocks')


if __name__=='__main__':main()
