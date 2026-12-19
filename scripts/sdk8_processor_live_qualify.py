#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Merchant/profile/read/event/financial scope against preserved actual Core data."""
from contextlib import ExitStack
import json
import time
from sdk8_live_context import ROOT
from sdk8_finance_context import finance_context,ready
from sdk8_core_fixture import durable
from mercatura.addresses import Address
from mercatura.errors import MercaturaError
from mercatura.events import SQLiteEventStore
from mercatura.merchant import (MerchantProcessor,ProcessorPolicy,ProcessorMode,MerchantEventStream,RefundService)


def main():
    started=time.monotonic()
    with finance_context() as c,ExitStack() as stack:
        ready(c);root=c.root/'processor';root.mkdir(mode=0o700,exist_ok=True)
        checkpoint=root/'isolation.json'
        if checkpoint.exists():raise RuntimeError('processor original gate exists; inspect/reuse original evidence, never reset')
        state=dict(stage='INITIALIZED');durable(checkpoint,state)
        height=c.cli('getblockcount')
        with c.store._read() as db:
            financial_before=db.execute('SELECT count(*) FROM ex_financial_ops').fetchone()[0]
            wallets_before=db.execute('SELECT count(*) FROM ex_wallets').fetchone()[0]
        processor=MerchantProcessor(c.merchants,'sdk8-multi-merchant')
        native=processor.configure('native-shop',ProcessorPolicy(ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR,c.withdrawals._approval_id,'synthetic-native-shop-owner'),authorize=True)
        core=processor.configure('rpc-shop',ProcessorPolicy(ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR,c.withdrawals._approval_id,'synthetic-rpc-shop-owner'),authorize=True)
        processor.assign_wallet('native-shop',c.native_monitor.source.wallet_id,('monitor','issue'),authorize=True)
        processor.assign_wallet('native-shop',c.finance_alias,('monitor','spend'),authorize=True)
        processor.assign_wallet('rpc-shop','merchant-rpc',('monitor','issue'),authorize=True)
        native.monitor(c.native_monitor.source);core.monitor(c.rpc_monitor.source)
        if native.invoices().get('native-standard').amount.units!=10000 or core.invoices().get('rpc-standard').amount.units!=17500:raise RuntimeError('original invoice scope mismatch')
        if native.invoices().get('rpc-standard') is not None or core.invoices().get('native-standard') is not None:raise RuntimeError('foreign invoice visible through scoped reader')
        if native.payments().totals('native-standard').known_observed!=10000 or core.payments().totals('rpc-standard').known_observed!=17500:raise RuntimeError('original receipt scope mismatch')
        rejected=[]
        for name,call in [('foreign_financial_wallet',lambda:core.require_wallet_role(c.finance_alias,'spend',active=True)),
                ('foreign_native_receipt_source',lambda:core.monitor(c.native_monitor.source)),
                ('foreign_core_receipt_source',lambda:native.monitor(c.rpc_monitor.source)),
                ('foreign_refund_controller',lambda:RefundService(c.rpc_settlement,c.withdrawals,c.finance_alias)),
                ('foreign_payment_totals',lambda:core.payments().totals('native-standard')),
                ('immutable_monitor_binding_upgrade',lambda:processor.assign_wallet('rpc-shop','merchant-rpc',('spend',),authorize=True))]:
            try:call()
            except MercaturaError:rejected.append(name)
            else:raise RuntimeError('merchant scope bypass:'+name)
        gateway=MerchantProcessor(c.merchants,'sdk8-watch-policy')
        public_scope=gateway.configure('native-shop',ProcessorPolicy(ProcessorMode.WATCH_ONLY_GATEWAY),authorize=True)
        gateway.assign_wallet('native-shop',c.native_monitor.source.wallet_id,('monitor',),authorize=True)
        try:public_scope.monitor(c.native_monitor.source)
        except MercaturaError:rejected.append('private_database_not_watch_source')
        else:raise RuntimeError('private source accepted by strict watch profile')
        try:gateway.assign_wallet('native-shop',c.finance_alias,('spend',),authorize=True)
        except MercaturaError:rejected.append('watch_profile_financial_role')
        else:raise RuntimeError('watch profile acquired financial role')

        stores={}
        for merchant,scope in (('native-shop',native),('rpc-shop',core)):
            events=stack.enter_context(SQLiteEventStore(root/(merchant+'-events.sqlite'),MerchantEventStream.identity(c.merchants,merchant)))
            stream=scope.events(events);stream.subscribe('same-consumer-id')
            for _ in range(16):
                if stream.publish(maximum_rows=32)['complete']:break
            else:raise RuntimeError('bounded scoped event replay incomplete')
            records=stream.read('same-consumer-id',limit=1)
            if len(records)!=1 or json.loads(records[0].body)['payload']['merchant_id']!=merchant:raise RuntimeError('notification attribution mismatch')
            stores[merchant]=(events,stream,records[0])
        rpc_pending=stores['rpc-shop'][2]
        stores['native-shop'][1].acknowledge('same-consumer-id',stores['native-shop'][2].sequence)
        if stores['rpc-shop'][1].read('same-consumer-id',limit=1)[0].event_id!=rpc_pending.event_id:raise RuntimeError('one merchant acknowledgement advanced another consumer')
        try:native.events(stores['rpc-shop'][0])
        except MercaturaError:rejected.append('foreign_notification_store')
        else:raise RuntimeError('foreign notification identity accepted')

        # Existing SDK4 uniqueness must reject aliasing the same real Core wallet,
        # even when a different original owned anchor is supplied.
        original=c.store.allocation(c.identity.instance_id,'sdk8-finance-receive-standard')
        alternate=Address.parse(original['address'],c.network)
        try:c.registry.register('sdk8-forbidden-wallet-alias','sdk8-native-shop-finance',alternate,roles=('hot',),authorize=True)
        except MercaturaError:rejected.append('same_core_wallet_new_alias_and_anchor')
        else:raise RuntimeError('existing Core wallet uniqueness failed')
        with c.store._read() as db:
            if db.execute('SELECT count(*) FROM ex_financial_ops').fetchone()[0]!=financial_before or db.execute('SELECT count(*) FROM ex_wallets').fetchone()[0]!=wallets_before:raise RuntimeError('scope qualification created financial operation or wallet alias')
        if c.cli('getblockcount')!=height:raise RuntimeError('scope gate changed chain')
        state.update(stage='QUALIFIED',rejections=rejected,independent_notification_consumers=True);durable(checkpoint,state)
        result=dict(schema_version=1,status='PASS',subphase='SDK8.12',synthetic_regtest=True,core_version='1.0.4',
            reused_actual_invoice_units=dict(native_shop='10000',rpc_shop='17500'),reused_receipt_accounting=True,
            rejected_cross_scope_operations=rejected,independent_notification_consumers=True,original_binding_capabilities_preserved=True,
            existing_core_wallet_unique_endpoint_and_wallet=True,new_financial_operations=0,new_wallets=0,new_blocks=0,
            height=height,watch_database_execution='Genuine SDK6WATCH_ONLY/noVault processor unit; actual full watch gateway issuance/receipt gate remains SDK8.13/15 requirement',
            persistent_checkpoint=str(checkpoint.relative_to(ROOT)),seconds=round(time.monotonic()-started,3),node_state_after_context='STOPPED')
        durable(ROOT/'docs/implementation/sdk8/SDK8_12_LIVE_QUALIFICATION.json',result)
    print('PASS: actual preserved native/Core merchant invoice/payment/refund/wallet/event scopes;10unsafe role/alias/source operations rejected;independent consumers;0financialoperations/wallets/mining; fullwatchgate remains13/15')


if __name__=='__main__':main()
