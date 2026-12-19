#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Original-only merchant payouts and online/offline PSBT custody integration."""
from contextlib import ExitStack
import hashlib
import json
import time
from sdk8_core_fixture import core_fixture,durable
from sdk8_finance_context import finance_context,ready,wallet_ready
from sdk8_cold_fixture_prepare import sync_blocks
from sdk8_live_context import ROOT
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.events import SQLiteEventStore
from mercatura.exchange import (ExchangePolicy,BatchWithdrawalService,BatchPolicy,TreasuryService,LiquidityPolicy,
    ConfiguredOfflineVerifier,OfflineCoreSigner,TreasuryEnvelope)
from mercatura.exchange.treasury import _manifest
from mercatura.exchange.models import OperationClaim
from mercatura.merchant import MerchantColdTreasury,MerchantPayouts
from mercatura.transactions import SubmissionJournal
from mercatura.transactions.wire import decode_transaction
from mercatura.wallet import WalletClient

RATE=FeeRate(1,1000);LIMITS=FeeLimits(Amount(100),FeeRate(1,1))


def main():
    started=time.monotonic();path=ROOT/'.qualification/sdk8/fixtures/merchant-main/finance/treasury-live.json'
    state=json.loads(path.read_text()) if path.exists() else dict(stage='INITIALIZED',claims={},mined={},signed={})
    if state['stage']=='QUALIFIED':raise RuntimeError('merchant treasury gate already qualified; reuse original evidence')
    durable(path,state)
    def save():durable(path,state)
    with finance_context() as c,core_fixture('merchant-cold') as (cold_root,cold_rpc,cold_cli),ExitStack() as stack:
        ready(c);cold_cli('setnetworkactive','false');sync_blocks(c,cold_cli)
        cold=json.loads((cold_root/'custody.json').read_text())
        if cold['stage']!='PREPARED':raise RuntimeError('actual qualified cold backup/recovery prerequisite missing')
        for name in (cold['wallet'],cold['restored_wallet']):
            if name not in cold_cli('listwallets'):cold_cli('loadwallet',name)
        journal=stack.enter_context(SubmissionJournal(cold_root/'cold-journal.sqlite'))
        cold_wallet=WalletClient(cold_rpc.for_wallet(cold['wallet']),journal)
        restored=WalletClient(cold_rpc.for_wallet(cold['restored_wallet']),journal)
        manifest=_manifest(cold['manifest'],c.network)
        verifier=ConfiguredOfflineVerifier(manifest.digest,operator_id='sdk8-owned-offline-operator',
            recovery_test_id=manifest.recovery_test_id,assert_offline_isolation_verified=True)
        policy=LiquidityPolicy(Amount(100),Amount(5000),Amount(20000))
        engine=TreasuryService(c.registry,accounting=c.accounting,custody_verifier=verifier,allowed_destinations=manifest.addresses,liquidity_policy=policy)
        treasury=MerchantColdTreasury(c.merchants,'native-shop',engine)
        treasury.register_custody('vault',manifest,authorize=True)

        def cold_ready():
            deadline=time.monotonic()+60
            while not cold_wallet.readiness(mercaweave=True).ready or not restored.readiness(mercaweave=True).ready:
                if time.monotonic()>deadline:raise RuntimeError('offline original/restored recovery not ready')
                time.sleep(.2)

        def record(service,local):
            original=service.get(local);row=c.store.withdrawal(c.identity.instance_id,original.operation_id)
            if row is None or row['raw'] is None or row['txid'] is None:raise RuntimeError('original signed financial bytes missing')
            value=dict(operation_id=original.operation_id,txid=row['txid'],wtxid=row['wtxid'],raw=row['raw'],fee_base_units=str(row['fee']),mapping=row['mapping'])
            if local in state['signed'] and state['signed'][local]!=value:raise RuntimeError('original signed recipients/identity/fee changed')
            state['signed'][local]=value;save();return row

        def claim(service,local,*,replenishment=False):
            if local not in state['claims']:
                value=service.claim_replenishment(local) if replenishment else service.claim(local)
                state['claims'][local]=dict(operation_id=value.operation_id,token=value.token);save()
            return OperationClaim(**state['claims'][local])

        def prepare(service,local):
            ready(c);owned=claim(service,local)
            for _ in range(6):
                current=service.get(local)
                if current.state in ('VALIDATED','SUBMITTED','CONFIRMED'):return owned
                methods={'CLAIMED':('reserve',{}),'RESERVED':('construct',{}),'CONSTRUCTED':('fund',dict(rate=RATE,authorize=True)),
                    'FUNDED':('sign',dict(authorize=True)),'SIGNED':('validate',{})}
                if current.state not in methods:raise RuntimeError('original financial intent requires reconciliation:'+current.state)
                method,kwargs=methods[current.state];getattr(service,method)(local,owned,**kwargs)
            raise RuntimeError('bounded financial construction incomplete')

        def confirm(service,local,owned):
            if local not in state['mined']:
                state['mined'][local]=dict(target=c.cli('getblockcount')+1,state='BEFORE_MINING');save()
            mining=state['mined'][local]
            if mining['state']=='BEFORE_MINING':
                height=c.cli('getblockcount')
                if height not in (mining['target']-1,mining['target']):raise RuntimeError('recorded financial confirmation continuation diverged')
                if height<mining['target']:c.cli('generatetoaddress','1',c.preparation['mining_address'])
                mining.update(state='MINED',block=c.cli('getblockhash',str(mining['target'])));save()
            wallet_ready(c)
            if service.reconcile(local,owned).state!='CONFIRMED':raise RuntimeError('actual financial confirmation not verified')
            record(service,local);ready(c)

        cold_ready()
        state['stage']='BEFORE_HOT_TO_COLD';save()
        treasury.authorize_transfer('live-cold-out',custody_id='vault',destination=manifest.addresses[1],amount=Amount(2000),fee_limits=LIMITS,authorize=True)
        owned=prepare(treasury,'live-cold-out');record(treasury,'live-cold-out')
        if treasury.get('live-cold-out').state=='VALIDATED':treasury.broadcast('live-cold-out',owned,authorize=True)
        confirm(treasury,'live-cold-out',owned);sync_blocks(c,cold_cli);cold_ready()
        if 'restored_receipt_units' not in state:
            first=cold_wallet.balances();second=restored.balances()
            if not first.available or not second.available or first.confirmed.units!=2000 or second.confirmed.units!=2000:raise RuntimeError('actual original/restored MercaWeave custody receipt not recovered')
            state['restored_receipt_units']='2000';save()

        state['stage']='BEFORE_COLD_REPLENISHMENT';save()
        request_path=c.root/'finance/replenishment-request.json';artifact_path=cold_root/'signed-replenishment.json'
        if not request_path.exists():
            request=treasury.request_replenishment('live-cold-in',custody_id='vault',amount=Amount(250),fee_limits=LIMITS,authorize=True)
            durable(request_path,request.to_dict())
        request=TreasuryEnvelope(json.loads(request_path.read_text()))
        if request['operation_id']!=treasury.operation_identity('live-cold-in'):raise RuntimeError('original custody request identity changed')
        owned=claim(treasury,'live-cold-in',replenishment=True)
        hot=c.registry.select('hot',c.finance_alias)
        signer=OfflineCoreSigner(cold_wallet,allowed_hot_destinations=(Address.parse(hot['anchor'],c.network),),assert_offline_operator=True)
        if not artifact_path.exists():
            state['stage']='BEFORE_OFFLINE_SIGNING';save()
            artifact=signer.sign_replenishment(request,manifest,rate=RATE,backup_path=cold['manifest_backup'],input_addresses=(manifest.addresses[1],),authorize=True)
            durable(artifact_path,artifact.to_dict())
        artifact=TreasuryEnvelope(json.loads(artifact_path.read_text()))
        # The online controller receives public manifest, request and signed PSBT;
        # it has neither the cold wallet's RPC endpoint nor its private backup.
        if treasury.get('live-cold-in').state=='CLAIMED':treasury.import_replenishment('live-cold-in',owned,artifact,authorize=True)
        record(treasury,'live-cold-in')
        if treasury.get('live-cold-in').state=='VALIDATED':treasury.broadcast_replenishment('live-cold-in',owned,authorize=True)
        confirm(treasury,'live-cold-in',owned);sync_blocks(c,cold_cli);cold_ready()

        # Batching is explicitly configured; scheduling itself creates no spend.
        c.registry.exchange.policy=ExchangePolicy(enable_batching=True)
        batch=BatchWithdrawalService(c.registry,accounting=c.accounting,policy=BatchPolicy(maximum_size=4,interval_seconds=0))
        recipients=json.loads((c.root/'finance/refunds-live.json').read_text())
        destinations=tuple(Address.parse(recipients['destination-'+k],c.network) for k in ('standard','group'))
        payouts=MerchantPayouts(c.merchants,'native-shop',batch,allowed_destinations=destinations,liquidity_policy=policy,authorize=True)
        preview=payouts.preview(destination=destinations[0],amount=Amount(300),fee_limits=LIMITS)
        if preview.financial_authorization:raise RuntimeError('payout preview authorized spending')
        state['stage']='BEFORE_PAYOUT_AUTHORIZATION';save()
        for local,destination in zip(('live-payout-one','live-payout-two'),destinations):
            payouts.authorize_payout(local,destination=destination,amount=Amount(300),fee_limits=LIMITS,authorize=True)
            if payouts.get(local).state=='AUTHORIZED':payouts.enqueue(local,urgent=True,authorize=True)
        if 'schedule' not in state:
            schedule=payouts.preview_schedule()
            if len(schedule)!=1 or set(schedule[0])!={'live-payout-one','live-payout-two'}:raise RuntimeError('merchant payout scheduling membership mismatch')
            for local in schedule[0]:
                original=c.store.withdrawal(c.identity.instance_id,payouts.get(local).operation_id)
                if original['txid'] is not None or original['raw'] is not None:raise RuntimeError('scheduling created or signed a spend')
            state['schedule']=[list(group) for group in schedule];save()
        payouts.authorize_batch('live-payout-batch',tuple(state['schedule'][0]),fee_limits=LIMITS,authorize=True)
        owned=prepare(payouts,'live-payout-batch');record(payouts,'live-payout-batch')
        if payouts.get('live-payout-batch').state=='VALIDATED':payouts.broadcast('live-payout-batch',owned,authorize=True)
        confirm(payouts,'live-payout-batch',owned);sync_blocks(c,cold_cli);cold_ready()
        if any(payouts.get(local).state!='CONFIRMED' for local in state['schedule'][0]):raise RuntimeError('payout batch member confirmation not preserved')
        # Preserve the original two merchant group receipts for SDK8.11.
        funding=json.loads((c.root/'finance/checkpoint.json').read_text())['funding']
        group_outputs=[row for row in decode_transaction(bytes.fromhex(funding['signed_hex'])).outputs if row.script.hex().startswith('5320')]
        for row in group_outputs:
            observed=c.rpc.call('gettxout',[funding['txid'],row.index,True])
            if observed is None or Amount.from_rpc(observed['value']).units!=5000:raise RuntimeError('original SDK8.11 group consolidation fixture consumed')
        report=ready(c);hot_units=int(report.value['actual_wallet_units']);cold_units=cold_wallet.balances().confirmed.units
        expected_hot=17482-2000-int(state['signed']['live-cold-out']['fee_base_units'])+250-600-int(state['signed']['live-payout-batch']['fee_base_units'])
        expected_cold=2000-250-int(state['signed']['live-cold-in']['fee_base_units'])
        if hot_units!=expected_hot or cold_units!=expected_cold or len(group_outputs)!=2:raise RuntimeError('treasury/custody/principal/fees mismatch')
        for address in manifest.addresses:
            if c.finance_wallet.address_info(address).get('ismine') is not False:raise RuntimeError('online finance wallet contains cold custody keys')
        result=dict(schema_version=1,status='PASS',subphase='SDK8.10',synthetic_regtest=True,core_version='1.0.4',
            online_fixture=str(c.root.relative_to(ROOT)),offline_fixture=str(cold_root.relative_to(ROOT)),mature_chain_regenerated=False,new_native_build=False,
            hot_to_cold_base_units='2000',cold_to_hot_base_units='250',payout_base_units='600',payout_members=2,
            payout_destinations=['STANDARD_PQ','MERCAWEAVE'],scheduling_authorized_spend=False,explicit_financial_authorization=True,
            cold_receipt_recovered_from_backup_base_units=state['restored_receipt_units'],cold_backup_restore_manifest_verified=True,
            psbt_handoff=True,online_cold_private_keys=False,offline_network_active=False,offline_connections=0,physical_isolation_proven_by_sdk=False,
            hot_remaining_base_units=str(hot_units),cold_remaining_base_units=str(cold_units),original_group_receipts_preserved=2,
            transactions=[dict(local_id=k,txid=v['txid'],fee_base_units=v['fee_base_units'],signed_sha256=hashlib.sha256(bytes.fromhex(v['raw'])).hexdigest()) for k,v in state['signed'].items()],
            final_height=c.cli('getblockcount'),ordinary_blocks=3,finality_guaranteed=False,default_exchange_confirmations=ExchangePolicy().deposit_confirmations,
            seconds=round(time.monotonic()-started,3),nodes_state_after_context='STOPPED')
        state['stage']='QUALIFIED';save();durable(ROOT/'docs/implementation/sdk8/SDK8_10_LIVE_QUALIFICATION.json',result)
    print('PASS: actual merchant hot-to-cold2000, offlineMW PSBT replenishment250, Std/MW2member payout600; backup-restored MW receipt2000; exact fees/hot+cold balances;2originalgroupreceipts retained;3ordinaryblocks/shared mature chain; noonlinecoldkeys')


if __name__=='__main__':main()
