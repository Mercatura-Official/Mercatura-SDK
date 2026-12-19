#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reopen the explicitly authorized persistent SDK8 synthetic finance wallet."""
from contextlib import contextmanager,ExitStack
import json
import time
from sdk8_live_context import live_context
from mercatura.events import SQLiteEventStore
from mercatura.exchange import DepositMonitor,SettlementEngine,ConfirmationPolicy,AccountingService,WithdrawalService
from mercatura.merchant import RefundService


def wallet_ready(context,*,timeout=60):
    deadline=time.monotonic()+timeout
    while time.monotonic()<deadline:
        readiness=context.finance_wallet.readiness(mercaweave=True)
        if readiness.ready:return
        # Public read-only wait; every readiness condition must actually pass.
        # Core may report scanning while its group recovery worker runs on load.
        time.sleep(0.2)
    raise RuntimeError('finance wallet readiness timeout:'+','.join(readiness.reasons))


def ready(context,*,merchant=True,timeout=180):
    wallet_ready(context)
    deadline=time.monotonic()+timeout
    while time.monotonic()<deadline:
        finance=context.accounting.reconcile(maximum_rows=32)
        if finance.value['status']=='RECONCILIATION_REQUIRED':raise RuntimeError('original financial reconciliation required:'+','.join(finance.value['reasons']))
        receipts=context.native_settlement.step(maximum_rows=32) if merchant else dict(complete=True)
        if finance.ready and receipts['complete']:return finance
    raise RuntimeError('bounded financial/merchant reconciliation incomplete; preserve fixture and holds')


@contextmanager
def finance_context():
    with live_context() as context,ExitStack() as stack:
        state=json.loads((context.root/'finance/checkpoint.json').read_text())
        if state['stage']!='PREPARED' or state['wallet']!='sdk8-native-shop-finance' or not state['original_bindings_unchanged']:raise RuntimeError('explicit finance fixture unavailable')
        if state['wallet'] not in context.cli('listwallets'):context.cli('loadwallet',state['wallet'])
        registry=context.registry;alias=state['alias']
        events=stack.enter_context(SQLiteEventStore(context.root/'finance/events.sqlite',DepositMonitor.event_identity(registry,alias)))
        monitor=DepositMonitor(registry,alias,events,maximum_transactions=16);stack.callback(monitor.close)
        context.accounting=AccountingService(SettlementEngine(monitor,policy=ConfirmationPolicy(6)))
        context.finance_alias=alias;context.finance_wallet=registry.root.for_wallet(state['wallet'])
        context.withdrawals=WithdrawalService(registry,accounting=context.accounting)
        context.refunds=RefundService(context.native_settlement,context.withdrawals,alias)
        yield context
