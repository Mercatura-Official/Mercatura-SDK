#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual key-free watch consolidation quote through the restricted app facade."""
from contextlib import ExitStack
import json
import os
from sdk8_core_fixture import ROOT,core_fixture,durable
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.crypto import NativeLibrary
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.merchant import MerchantStore,MerchantProcessor,MerchantClient,IndependentMerchantConsolidation
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_consolidation import GroupConsolidationPlanner,GroupConsolidationPolicy


def main():
    with core_fixture() as (root,rpc,cli),ExitStack() as stack:
        checkpoint=root/'watch/public-preview-qualified.json'
        if checkpoint.exists():raise RuntimeError('original public preview qualification exists; inspect/reuse')
        height=cli('getblockcount');store=stack.enter_context(SQLiteExchangeStore(root/'merchant.sqlite'))
        merchants=MerchantStore(store,ExchangeIdentity('sdk8-live',rpc.endpoint.network))
        database=stack.enter_context(WalletDatabase(root/'watch/public.sqlite'))
        native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);groups=GroupManager(database,native=native)
        target=Address.parse(json.loads(merchants.wallet('native-shop','native-shop-finance')['source_identity'])['anchor'],rpc.endpoint.network)
        planner=GroupConsolidationPlanner(groups,CoreBlockchainProvider(rpc,rpc.endpoint.network),policy=GroupConsolidationPolicy(allow_external_destinations=True))
        service=IndependentMerchantConsolidation(merchants,'native-shop',planner,allowed_destinations=(target,),configuration_id='public-watch-preview',authorize=True)
        scope=MerchantProcessor(merchants,'sdk8-live-watch-gateway').scope('native-shop');client=MerchantClient(scope,'authenticated-gateway','v1')
        with store._read() as db:before=db.execute('SELECT count(*) FROM ex_financial_ops').fetchone()[0]
        preview=client.finance(service).preview(target,rate=FeeRate(1,1000),limits=FeeLimits(Amount(100),FeeRate(1,1)))
        if database.vault() is not None or groups.wallet is not None or preview.financial_authorization or preview.reservation_created:raise RuntimeError('public preview acquired financial authority')
        with store._read() as db:
            if db.execute('SELECT count(*) FROM ex_financial_ops').fetchone()[0]!=before:raise RuntimeError('public preview created financial operation')
        if cli('getblockcount')!=height:raise RuntimeError('public preview changed chain')
        report=dict(schema_version=1,subphase='SDK8.15',status='PASS',actual_watch_only_preview=True,private_owner_handle=False,private_vault=False,
            eligible_inputs=len(preview.funding.selection.outputs),candidate_input_total_units=preview.funding.selection.total.to_json(),
            serialized_bytes=preview.funding.prepared.estimated_signed_metrics.serialized,
            financial_authorization=False,input_reservation=False,new_submissions=0,new_financial_operations=0,new_blocks=0,height=height,
            custody_overlap='Public watch projection includes original owner MercaWeave receipts; this quote neither credits them again nor combines merchants',
            restriction='Preview only; explicit allowed destination/group policy, actual signing and financial authorization remain separate',node_after_context='STOPPED')
        durable(checkpoint,report);durable(ROOT/'docs/implementation/sdk8/SDK8_15_PUBLIC_PREVIEW_LIVE.json',report)
    print('PASS: actual key-free watch group consolidation quote through restricted application READ facade; no spending/reservation/submission/mining')


if __name__=='__main__':main()
