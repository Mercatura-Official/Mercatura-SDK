#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Provision explicit synthetic merchant spending authority without promoting bindings.

Reuses the persistent SDK8 chain and qualified SDK4 issuance, backup, settlement
and accounting machinery. This is fixture preparation, not SDK8.9 acceptance.
"""
import hashlib
import json
import time
from sdk8_live_context import ROOT,live_context,original_payment
from sdk8_core_fixture import durable
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.events import SQLiteEventStore
from mercatura.exchange import AddressAllocator,AddressPolicy,DepositMonitor,SettlementEngine,ConfirmationPolicy,AccountingService
from mercatura.exchange.models import canonical
from mercatura.merchant import MerchantWalletBinding
from mercatura.transactions.models import TransactionOutput

NAME='sdk8-native-shop-finance'
ALIAS='native-shop-finance'


def prepare():
    started=time.monotonic()
    with live_context() as context:
        root=context.root;cli=context.cli;registry=context.registry;work=root/'finance';work.mkdir(mode=0o700,exist_ok=True)
        checkpoint=work/'checkpoint.json'
        state=json.loads(checkpoint.read_text()) if checkpoint.exists() else dict(stage='INITIALIZED',wallet=NAME,alias=ALIAS,merchant='native-shop')
        durable(checkpoint,state)
        if state['wallet']!=NAME or state['alias']!=ALIAS or state['merchant']!='native-shop':raise RuntimeError('finance fixture identity changed')
        # No original binding is silently granted financial capabilities.
        with context.store._read() as db:
            original=dict(db.execute("SELECT id,binding FROM m_wallets WHERE instance='sdk8-live' AND merchant='native-shop' AND id!=?",(ALIAS,)))
        names=[row['name'] for row in cli('listwalletdir')['wallets']]
        if NAME not in names:
            if state['stage']!='INITIALIZED':raise RuntimeError('recorded finance wallet missing; reconcile original ownership')
            state['stage']='BEFORE_WALLET_CREATE';durable(checkpoint,state)
            cli('createwallet',NAME)
        elif NAME not in cli('listwallets'):cli('loadwallet',NAME)
        wallet=registry.root.for_wallet(NAME)
        anchor_op='sdk8-finance-anchor';label='sdk8-finance-anchor'
        if 'anchor' not in state:
            prior=registry.journal.evidence(anchor_op)
            if prior is None:
                state['stage']='BEFORE_ANCHOR';durable(checkpoint,state)
                anchor=wallet.receive(operation_id=anchor_op,label=label,authorize=True)
            else:
                # Recover only the original label-bound issuance, never a new key.
                records=wallet.rpc.call('getaddressesbylabel',[label])
                if type(records) is not dict or len(records)!=1:raise RuntimeError('original finance anchor unresolved')
                anchor=Address.parse(next(iter(records)),context.network)
                info=wallet.address_info(anchor)
                if info.get('ismine') is not True or info.get('scriptPubKey')!=anchor.script_pub_key.hex():raise RuntimeError('finance anchor ownership unresolved')
                if prior['state'] not in ('COMPLETED','RECONCILED'):
                    registry.journal._reconcile_address_issuance(anchor_op,wallet._operations._scope(),'getnewaddress')
            state.update(anchor=anchor.text,stage='ANCHOR_RECORDED');durable(checkpoint,state)
        anchor=Address.parse(state['anchor'],context.network)
        registry.register(ALIAS,NAME,anchor,roles=('deposit','hot','monitoring'),custody='online_signer',authorize=True)
        binding=registry.select('hot',ALIAS)
        source=canonical(dict(endpoint=registry.exchange._endpoint,wallet=binding['wallet'],anchor=binding['anchor']))
        financial_binding=MerchantWalletBinding(ALIAS,context.network,'RPC_BACKED',source,('monitor','spend'))
        context.merchants.bind_wallet('native-shop',financial_binding,authorize=True)
        allocator=AddressAllocator(registry);allocations=[]
        for name,policy in [('standard',AddressPolicy.STANDARD_PQ),('group-a',AddressPolicy.MERCAWEAVE),('group-b',AddressPolicy.MERCAWEAVE)]:
            operation='sdk8-finance-receive-'+name;backup=work/('backup-'+name+'.sqlite')
            row=context.store.allocation(context.identity.instance_id,operation)
            if row is not None and row['state']!='READY':
                address=allocator.reconcile(operation,backup_path=backup,authorize=True)
                if address is None:raise RuntimeError('original finance issuance unresolved; no replacement permitted')
            else:address=allocator.allocate('native-shop-treasury-'+name,ALIAS,policy=policy,operation_id=operation,backup_path=backup,authorize=True)
            allocations.append(address)
        if 'funding' not in state:
            if cli('getblockcount')!=113:raise RuntimeError('finance funding prerequisite changed; reconcile original chain before mutation')
        original_payment(context,checkpoint,state,'funding',tuple(TransactionOutput(row.address,Amount(amount)) for row,amount in zip(allocations,(30000,5000,5000))),coinbase_height=5)
        if state['stage'] not in ('BEFORE_CONFIRMATION','CONFIRMED','PREPARED'):
            state.update(stage='BEFORE_CONFIRMATION',confirmation_target=119,funding_units='40000');durable(checkpoint,state)
        if state['stage']=='BEFORE_CONFIRMATION':
            height=cli('getblockcount')
            if not 113<=height<=state['confirmation_target']:raise RuntimeError('finance confirmation continuation unresolved')
            if height<state['confirmation_target']:cli('generatetoaddress',str(state['confirmation_target']-height),context.preparation['mining_address'],rpc_timeout=180)
            state['stage']='CONFIRMED';durable(checkpoint,state)
        identity=DepositMonitor.event_identity(registry,ALIAS)
        with SQLiteEventStore(work/'events.sqlite',identity) as events:
            monitor=DepositMonitor(registry,ALIAS,events,maximum_transactions=16)
            try:
                # Explicit merchant6 policy; the exchange default24 is unchanged.
                accounting=AccountingService(SettlementEngine(monitor,policy=ConfirmationPolicy(6)))
                deadline=time.monotonic()+180;steps=0
                while time.monotonic()<deadline:
                    report=accounting.reconcile(maximum_rows=32);steps+=1
                    if report.ready:break
                else:raise RuntimeError('finance source accounting not ready; do not spend')
                health=registry.health(ALIAS,mercaweave=True)
                if not health.withdrawal_ready or health.backup_status!='HASH_VERIFIED':raise RuntimeError('qualified financial custody/backup gate not ready')
                if int(report.value['actual_wallet_units'])!=40000:raise RuntimeError('exact finance funding balance mismatch')
            finally:monitor.close()
        with context.store._read() as db:
            after=dict(db.execute("SELECT id,binding FROM m_wallets WHERE instance='sdk8-live' AND merchant='native-shop' AND id!=?",(ALIAS,)))
        if after!=original:raise RuntimeError('original immutable wallet authority changed')
        state.update(stage='PREPARED',height=cli('getblockcount'),accounting_steps=steps,financial_readiness=True,original_bindings_unchanged=True)
        durable(checkpoint,state)
        result=dict(schema_version=1,status='PREPARED_FIXTURE_NOT_SDK8_9_ACCEPTANCE',synthetic_regtest=True,core_version='1.0.4',
            fixture=str(work.relative_to(ROOT)),wallet_alias=ALIAS,merchant='native-shop',capabilities=['monitor','spend'],
            original_bindings_unchanged=True,amount_base_units='40000',standard_base_units='30000',mercaweave_receipts=2,
            merchant_confirmations=6,exchange_default_unchanged=24,backup_hash_verified=True,accounting_ready=True,
            height=state['height'],mature_chain_regenerated=False,new_native_build=False,refunds_qualified=False,
            funding_txid=state['funding']['txid'],signed_funding_sha256=hashlib.sha256(bytes.fromhex(state['funding']['signed_hex'])).hexdigest(),
            seconds=round(time.monotonic()-started,3),node_state_after_context='STOPPED')
        durable(ROOT/'docs/implementation/sdk8/SDK8_FINANCE_FIXTURE_PREPARATION.json',result)
    print('PASS:explicit synthetic spend-capable treasury prepared; original bindings unchanged;40000exact/2MWreceipts,6merchant/24exchange default; accounting/backup ready; notSDK8.9acceptance')


if __name__=='__main__':prepare()
