#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual owned Core/native merchant receipt execution; original-only recovery.

Reuses the persistent mature SDK8 faucet. Signed faucet bytes and their txid are
fsynced BEFORE submission. An interrupted submission is reconciled from that
original; missing/unknown evidence never causes a replacement transaction.
"""
from contextlib import ExitStack
from decimal import Decimal
import hashlib
import json
import os
from pathlib import Path
import sys
import time
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk8_core_fixture import core_fixture,durable
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.crypto import NativeLibrary
from mercatura.events import SQLiteEventStore
from mercatura.exchange import Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,AddressAllocator,DepositMonitor
from mercatura.merchant import (MerchantStore,IndependentMerchantIssuer,RPCMerchantIssuer,MerchantAddressAllocator,
    InvoiceService,NativeReceiptSource,CoreReceiptSource,MerchantPaymentMonitor)
from mercatura.transactions import SubmissionJournal
from mercatura.transactions.models import TransactionInput,TransactionOutput
from mercatura.transactions.ordered import ordered_unsigned
from mercatura.transactions.wire import decode_transaction
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer


def finish(monitor,deadline=180):
    until=time.monotonic()+deadline;steps=0
    while time.monotonic()<until:
        result=monitor.step(maximum_rows=16);steps+=1
        if result['complete']:return steps
    raise RuntimeError('bounded merchant receipt reconciliation did not complete within qualification budget')


def qualify():
    started=time.monotonic()
    with core_fixture() as (root,rpc,cli),ExitStack() as stack:
        preparation=json.loads((root/'preparation.json').read_text())
        if preparation['stage']!='PREPARED' or cli('getblockhash','101')!=preparation['maturity_block']:
            raise RuntimeError('persistent mature fixture prerequisite changed')
        for name in ('sdk8-faucet','sdk8-merchant-rpc'):
            if name not in cli('listwallets'):cli('loadwallet',name)
        work=root/'receipts';work.mkdir(mode=0o700,exist_ok=True)
        checkpoint=work/'checkpoint.json'
        state=json.loads(checkpoint.read_text()) if checkpoint.exists() else dict(stage='INITIALIZED')
        durable(checkpoint,state)
        network=rpc.endpoint.network;provider=CoreBlockchainProvider(rpc,network)
        journal=stack.enter_context(SubmissionJournal(root/'submission.sqlite'))
        store=stack.enter_context(SQLiteExchangeStore(root/'merchant.sqlite'))
        identity=ExchangeIdentity('sdk8-live',network);exchange=Exchange(identity,store,rpc,node_id='fixture')
        registry=WalletRegistry(exchange,journal);merchants=MerchantStore(store,identity)
        for name in ('native-shop','rpc-shop'):merchants.register(name,authorize=True)
        native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);wallet_path=root/'native-merchant.sqlite'
        wallet=stack.enter_context(EncryptedWallet(WalletDatabase(wallet_path),native) if wallet_path.exists()
            else EncryptedWallet.create(wallet_path,network,b'isolated-sdk8-fixture-password',native=native))
        wallet.unlock(b'isolated-sdk8-fixture-password')
        standard=IndependentMerchantIssuer(AddressManager(wallet.database,wallet=wallet))
        groups=GroupManager(wallet.database,wallet=wallet);group=groups.create('merchant-receiving',authorize=True)
        grouped=IndependentMerchantIssuer(GroupAddressManager(groups),group=group)
        merchants.bind_wallet('native-shop',standard.binding,authorize=True)
        standard_service=InvoiceService(MerchantAddressAllocator(merchants,'native-shop',standard),provider)
        grouped_service=InvoiceService(MerchantAddressAllocator(merchants,'native-shop',grouped),provider)
        invoices=[standard_service.create('native-standard','std-order',Amount(10000),authorize=True),
                  grouped_service.create('native-mercaweave','mw-order',Amount(12500),scheme='MERCAWEAVE',authorize=True)]
        if 'rpc_anchor' not in state:
            labels=cli('-rpcwallet=sdk8-merchant-rpc','listlabels')
            if 'sdk8-anchor' in labels:
                addresses=list(cli('-rpcwallet=sdk8-merchant-rpc','getaddressesbylabel','sdk8-anchor'))
                if len(addresses)!=1:raise RuntimeError('RPC anchor ambiguous')
                state['rpc_anchor']=addresses[0]
            else:state['rpc_anchor']=cli('-rpcwallet=sdk8-merchant-rpc','getnewaddress','sdk8-anchor')
            durable(checkpoint,state)
        registry.register('merchant-rpc','sdk8-merchant-rpc',Address.parse(state['rpc_anchor'],network),roles=('deposit','monitoring'),authorize=True)
        backup=root/'rpc-invoice-backup.sqlite'
        rpc_issuer=RPCMerchantIssuer(AddressAllocator(registry),'merchant-rpc',backup)
        merchants.bind_wallet('rpc-shop',rpc_issuer.binding,authorize=True)
        rpc_service=InvoiceService(MerchantAddressAllocator(merchants,'rpc-shop',rpc_issuer),provider)
        invoices.append(rpc_service.create('rpc-standard','rpc-order',Amount(17500),authorize=True))
        event_store=stack.enter_context(SQLiteEventStore(root/'rpc-events.sqlite',DepositMonitor.event_identity(registry,'merchant-rpc')))
        core_monitor=DepositMonitor(registry,'merchant-rpc',event_store,maximum_transactions=16)
        stack.callback(core_monitor.close)
        native_source=NativeReceiptSource(WalletSynchronizer(wallet.database,provider))
        native_monitor=MerchantPaymentMonitor(merchants,'native-shop',native_source)
        core_source=CoreReceiptSource(core_monitor,merchants,'rpc-shop')
        rpc_monitor=MerchantPaymentMonitor(merchants,'rpc-shop',core_source)
        if state['stage']=='INITIALIZED':
            point=OutPoint(preparation['first_coinbase_txid'],0)
            previous=rpc.call('gettxout',[point.txid,point.index,True])
            if previous is None or previous['confirmations']<101:raise RuntimeError('original synthetic faucet input not mature/available')
            outputs=tuple(TransactionOutput(invoice.address,invoice.amount) for invoice in invoices)
            unsigned=ordered_unsigned(network,(TransactionInput(point),),outputs)
            state.update(stage='BEFORE_FUNDING',unsigned=unsigned);durable(checkpoint,state)
            funded=cli('-rpcwallet=sdk8-faucet','fundrawtransaction',unsigned,
                rpc.codec.dumps(dict(changeAddress=preparation['mining_address'],fee_rate=Decimal('0.001'),add_inputs=False,lockUnspents=False,replaceable=False,spending_mode='v2')).decode())
            signed=cli('-rpcwallet=sdk8-faucet','signrawtransactionwithwallet',funded['hex'])
            if signed.get('complete') is not True:raise RuntimeError('synthetic faucet signing incomplete')
            decoded=decode_transaction(bytes.fromhex(signed['hex']))
            if tuple(row.outpoint for row in decoded.inputs)!=(point,):raise RuntimeError('faucet input substitution')
            mining_script=Address.parse(preparation['mining_address'],network).script_pub_key
            actual=tuple((row.amount,row.script) for row in decoded.outputs if row.script!=mining_script)
            if actual!=tuple((row.amount,row.address.script_pub_key) for row in outputs):raise RuntimeError('faucet output substitution')
            fee=Amount.from_rpc(previous['value']).units-sum(row.amount.units for row in decoded.outputs)
            if not 0<=fee<=1000 or fee!=Amount.from_rpc(funded['fee']).units:raise RuntimeError('faucet fee outside synthetic authorization')
            state.update(stage='BEFORE_SUBMISSION',txid=decoded.txid.value,signed_hex=signed['hex'],fee_units=fee,height_before=cli('getblockcount'))
            durable(checkpoint,state)
            if cli('sendrawtransaction',signed['hex'])!=decoded.txid.value:raise RuntimeError('faucet submission identity mismatch')
            state['stage']='SUBMITTED';durable(checkpoint,state)
        elif state['stage']=='BEFORE_SUBMISSION':
            original=rpc.call('getrawtransaction',[state['txid'],True])
            if original.get('hex')!=state['signed_hex']:raise RuntimeError('original submitted bytes unresolved')
            state['stage']='SUBMITTED';durable(checkpoint,state)
        elif state['stage']=='BEFORE_FUNDING':
            raise RuntimeError('interrupted faucet funding/signing; reconcile locally preserved stage before a new mutation')
        if state['stage']=='SUBMITTED':
            finish(native_monitor);finish(rpc_monitor)
            for monitor,invoice in [(native_monitor,invoices[0]),(native_monitor,invoices[1]),(rpc_monitor,invoices[2])]:
                totals=monitor.totals(invoice.invoice_id)
                if totals.known_observed!=invoice.amount.units or totals.current_confirmed!=0:raise RuntimeError('live mempool receipt totals inconsistent')
            state.update(stage='BEFORE_CONFIRMATION',mempool_observed=True,confirmation_height=cli('getblockcount')+1)
            durable(checkpoint,state)
        if state['stage']=='BEFORE_CONFIRMATION':
            height=cli('getblockcount')
            if height==state['confirmation_height']-1:cli('generatetoaddress','1',preparation['mining_address'],rpc_timeout=120)
            elif height!=state['confirmation_height']:raise RuntimeError('interrupted mining changed fixture height; reconcile first')
            transaction=rpc.call('getrawtransaction',[state['txid'],True])
            if transaction.get('confirmations')!=1 or transaction.get('hex')!=state['signed_hex']:raise RuntimeError('original confirmation evidence unresolved')
            state.update(stage='CONFIRMED',receipt_block=transaction['blockhash']);durable(checkpoint,state)
        if state['stage'] not in ('CONFIRMED','QUALIFIED'):raise RuntimeError('unrecognized receipt stage')
        wallet.lock()  # Monitoring must not require private spending keys.
        steps_native=finish(native_monitor);steps_core=finish(rpc_monitor)
        totals=[]
        for monitor,invoice in [(native_monitor,invoices[0]),(native_monitor,invoices[1]),(rpc_monitor,invoices[2])]:
            value=monitor.totals(invoice.invoice_id)
            if value.current_confirmed!=invoice.amount.units or value.known_observed!=invoice.amount.units or len(monitor.payments(invoice.invoice_id))!=1:
                raise RuntimeError('confirmed/replayed live receipt totals inconsistent')
            totals.append(dict(merchant=invoice.merchant_id,invoice=invoice.invoice_id,scheme=invoice.address_scheme,**value.to_dict()))
        # Idempotent repeated execution and independently reopened merchant database.
        finish(native_monitor);finish(rpc_monitor)
        with SQLiteExchangeStore(root/'merchant.sqlite') as reopened:
            reader=MerchantStore(reopened,identity)
            if MerchantPaymentMonitor(reader,'native-shop',native_source).totals('native-standard').known_observed!=10000:
                raise RuntimeError('committed merchant restart projection inconsistent')
        state.update(stage='QUALIFIED',qualified_tip=cli('getbestblockhash'));durable(checkpoint,state)
        modules=['merchant/payment_sources.py','merchant/payments.py','exchange/merchant_schema.py','exchange/store.py','wallet/sync.py']
        report=dict(schema_version=1,status='PASS',scope='SDK8.5 actual incoming receipt integration; settlement/refunds/payouts not yet qualified',
            fixture=str(root.relative_to(ROOT)),core_version='1.0.4',synthetic_regtest=True,
            source_adapters=['native StandardPQ and MercaWeave public wallet audit','SDK4 DepositMonitor/Core normalized history'],
            mempool_observed=state['mempool_observed'],confirmed_receipts=3,totals=totals,original_txid=state['txid'],
            signed_transaction_sha256=hashlib.sha256(bytes.fromhex(state['signed_hex'])).hexdigest(),
            fee_units=str(state['fee_units']),wallet_locked_monitoring=True,independent_database_reopen=True,
            mining_blocks_this_gate=1,mature_chain_regenerated=False,steps=dict(native=steps_native,core=steps_core),
            input_sha256={name:hashlib.sha256((ROOT/'sdk/python/src/mercatura'/name).read_bytes()).hexdigest() for name in modules},
            seconds=round(time.monotonic()-started,3),node_state_after_context='STOPPED')
        durable(ROOT/'docs/implementation/sdk8/SDK8_5_LIVE_QUALIFICATION.json',report)
    print('PASS:3 actual merchant receipts; native Standard/MercaWeave + Core; mempool/confirmed/dedup/locked monitoring/restart; persistent original evidence')


if __name__=='__main__':qualify()
