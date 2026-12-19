#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Public gateway after actual daemon and public-database close/reopen; no signer."""
import json
import time
from sdk8_core_fixture import ROOT,core_fixture,durable
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.merchant import MerchantStore,MerchantProcessor,MerchantClient,NativeReceiptSource
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer


def main():
    with core_fixture() as (root,rpc,cli):
        state=json.loads((root/'watch/checkpoint.json').read_text())
        if state['stage']!='QUALIFIED':raise RuntimeError('original public gateway gate not complete')
        with SQLiteExchangeStore(root/'merchant.sqlite') as store,WalletDatabase(root/'watch/public.sqlite') as database:
            merchants=MerchantStore(store,ExchangeIdentity('sdk8-live',rpc.endpoint.network))
            scope=MerchantProcessor(merchants,'sdk8-live-watch-gateway').scope('native-shop')
            client=MerchantClient(scope,'authenticated-gateway','v1')
            api=client.monitor(NativeReceiptSource(WalletSynchronizer(database,CoreBlockchainProvider(rpc,rpc.endpoint.network))))
            deadline=time.monotonic()+180
            while time.monotonic()<deadline:
                if api.step(maximum_rows=32)['complete']:break
            else:raise RuntimeError('public gateway restart reconciliation incomplete')
            received=[]
            for name in state['invoices']:
                receipt=client.payment_totals(name);settlement=api.settlement(name)
                if settlement.current_eligible_units!=client.invoice(name).amount.units or not settlement.current:raise RuntimeError('public restart changed settlement')
                received.append(receipt.known_observed)
            if received!=[123,234] or database.vault() is not None:raise RuntimeError('public restart changed funds/custody')
            original=rpc.call('getrawtransaction',[state['payment']['txid'],True])
            if original['hex']!=state['payment']['signed_hex'] or cli('getblockcount')!=128:raise RuntimeError('original financial bytes/chain changed')
            report=dict(schema_version=1,subphase='SDK8.13',status='PASS',actual_daemon_restart=True,actual_public_database_reopen=True,
                original_invoices=state['invoices'],original_signed_bytes_preserved=True,exact_receipts=[str(x) for x in received],
                eligible_units='357',private_vault=False,new_financial_operations=0,new_blocks=0,node_after_context='STOPPED')
            durable(root/'watch/restart-qualified.json',report);durable(ROOT/'docs/implementation/sdk8/SDK8_13_WATCH_RESTART.json',report)
    print('PASS: actual daemon/public ledger restart; original Standard/MercaWeave357 retained, no private vault, no new transactions or blocks')


if __name__=='__main__':main()
