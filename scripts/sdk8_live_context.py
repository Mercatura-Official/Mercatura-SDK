#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Open the existing owned merchant fixture without acquiring native spending keys."""
from contextlib import contextmanager,ExitStack
from decimal import Decimal
import json
from pathlib import Path
import sys
from types import SimpleNamespace
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk8_core_fixture import core_fixture,durable
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.events import SQLiteEventStore
from mercatura.exchange import Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,DepositMonitor
from mercatura.merchant import MerchantStore,NativeReceiptSource,CoreReceiptSource,MerchantPaymentMonitor,MerchantSettlementEngine
from mercatura.transactions import SubmissionJournal
from mercatura.transactions.models import TransactionInput
from mercatura.transactions.ordered import ordered_unsigned
from mercatura.transactions.wire import decode_transaction
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer


@contextmanager
def live_context():
    with core_fixture() as (root,rpc,cli),ExitStack() as stack:
        preparation=json.loads((root/'preparation.json').read_text())
        original=json.loads((root/'receipts/checkpoint.json').read_text())
        if preparation['stage']!='PREPARED' or original['stage']!='QUALIFIED' or cli('getblockhash','101')!=preparation['maturity_block']:
            raise RuntimeError('qualified original merchant fixture unavailable')
        for name in ('sdk8-faucet','sdk8-merchant-rpc'):
            if name not in cli('listwallets'):cli('loadwallet',name)
        if rpc.call('getrawtransaction',[original['txid'],True]).get('hex')!=original['signed_hex']:
            raise RuntimeError('original financial evidence changed')
        provider=CoreBlockchainProvider(rpc,rpc.endpoint.network)
        journal=stack.enter_context(SubmissionJournal(root/'submission.sqlite'))
        store=stack.enter_context(SQLiteExchangeStore(root/'merchant.sqlite'))
        identity=ExchangeIdentity('sdk8-live',rpc.endpoint.network)
        exchange=Exchange(identity,store,rpc,node_id='fixture');registry=WalletRegistry(exchange,journal)
        merchants=MerchantStore(store,identity)
        database=stack.enter_context(WalletDatabase(root/'native-merchant.sqlite'))
        native_source=NativeReceiptSource(WalletSynchronizer(database,provider))
        native_monitor=MerchantPaymentMonitor(merchants,'native-shop',native_source)
        event_store=stack.enter_context(SQLiteEventStore(root/'rpc-events.sqlite',DepositMonitor.event_identity(registry,'merchant-rpc')))
        deposits=DepositMonitor(registry,'merchant-rpc',event_store,maximum_transactions=16);stack.callback(deposits.close)
        rpc_monitor=MerchantPaymentMonitor(merchants,'rpc-shop',CoreReceiptSource(deposits,merchants,'rpc-shop'))
        yield SimpleNamespace(root=root,rpc=rpc,cli=cli,preparation=preparation,original=original,provider=provider,
            network=rpc.endpoint.network,store=store,identity=identity,merchants=merchants,registry=registry,
            native_database=database,native_monitor=native_monitor,rpc_monitor=rpc_monitor,
            native_settlement=MerchantSettlementEngine(native_monitor),rpc_settlement=MerchantSettlementEngine(rpc_monitor))


def original_payment(context,path,state,key,outputs,*,coinbase_height):
    """Fixture-only faucet spend with original signed bytes before any submission.

This helper is not a merchant spending API. It funds synthetic test destinations
from the disposable Core faucet using the previously qualified ordered SDK wire
constructor and exact post-signing input/output/fee checks.
"""
    cli=context.cli;rpc=context.rpc;network=context.network
    if key not in state:
        block=cli('getblockhash',str(coinbase_height));txid=cli('getblock',block,'1')['tx'][0]
        point=OutPoint(txid,0);previous=rpc.call('gettxout',[point.txid,point.index,True])
        if previous is None or previous['confirmations']<101:raise RuntimeError('selected synthetic coinbase not mature/available')
        unsigned=ordered_unsigned(network,(TransactionInput(point),),tuple(outputs))
        state[key]=dict(stage='BEFORE_FUNDING',unsigned=unsigned,txid_input=point.txid,input_vout=point.index)
        durable(path,state)
        funded=cli('-rpcwallet=sdk8-faucet','fundrawtransaction',unsigned,
            rpc.codec.dumps(dict(changeAddress=context.preparation['mining_address'],fee_rate=Decimal('0.001'),add_inputs=False,lockUnspents=False,replaceable=False,spending_mode='v2')).decode())
        signed=cli('-rpcwallet=sdk8-faucet','signrawtransactionwithwallet',funded['hex'])
        if signed.get('complete') is not True:raise RuntimeError('faucet signature incomplete')
        decoded=decode_transaction(bytes.fromhex(signed['hex']))
        if tuple(row.outpoint for row in decoded.inputs)!=(point,):raise RuntimeError('faucet input substitution')
        change=Address.parse(context.preparation['mining_address'],network).script_pub_key
        actual=tuple((row.amount,row.script) for row in decoded.outputs if row.script!=change)
        if actual!=tuple((row.amount,row.address.script_pub_key) for row in outputs):raise RuntimeError('faucet output substitution')
        fee=Amount.from_rpc(previous['value']).units-sum(row.amount.units for row in decoded.outputs)
        if not 0<=fee<=1000 or fee!=Amount.from_rpc(funded['fee']).units:raise RuntimeError('faucet fee outside synthetic authorization')
        state[key].update(stage='BEFORE_SUBMISSION',signed_hex=signed['hex'],txid=decoded.txid.value,fee_units=fee)
        durable(path,state)
        if cli('sendrawtransaction',signed['hex'])!=decoded.txid.value:raise RuntimeError('submission identity mismatch')
        state[key]['stage']='SUBMITTED';durable(path,state)
    else:
        transaction=state[key]
        if transaction['stage'] not in ('BEFORE_SUBMISSION','SUBMITTED'):raise RuntimeError('interrupted synthetic funding/signing; reconcile before mutation')
        # Even a BEFORE_SUBMISSION checkpoint must reconcile the original, never
        # infer absence or make a new transaction after a timeout/restart.
        observed=rpc.call('getrawtransaction',[transaction['txid'],True])
        if observed.get('hex')!=transaction['signed_hex']:raise RuntimeError('original synthetic submission unresolved')
        if transaction['stage']=='BEFORE_SUBMISSION':
            transaction['stage']='SUBMITTED';durable(path,state)
    return state[key]['txid']
