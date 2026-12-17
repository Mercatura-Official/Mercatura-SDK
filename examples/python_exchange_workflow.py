#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Exchange integration functions; CLI defaults to a harmless configuration check.

MercaWeave can reduce eligible grouped-input authorization, fees and block space.
Use the explicit address policy, qualified group-aware batching/consolidation and
verified issued-range backups. Paying a v3 recipient does not group current inputs.
See docs/exchange/QUICKSTART.md and the comprehensive MercaWeave specification.
"""
import argparse
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.exchange import (AddressPolicy,DepositMonitor,SettlementEngine,
    AccountingService,ConfirmationPolicy)


def deposit_services(registry,alias,event_store):
    """Caller owns the correctly identity-bound store; no wallet is created here."""
    monitor=DepositMonitor(registry,alias,event_store)
    engine=SettlementEngine(monitor,policy=ConfirmationPolicy(confirmations=24))
    return monitor,engine,AccountingService(engine)


def allocate_customer(allocator,customer,alias,*,operation_id,backup_path,mercaweave=False,authorize=False):
    if authorize is not True:raise FinancialSafetyError(8001)
    if type(mercaweave) is not bool:raise ValidationError(4005)
    policy=AddressPolicy.MERCAWEAVE if mercaweave else AddressPolicy.STANDARD_PQ
    return allocator.allocate(customer,alias,policy=policy,operation_id=operation_id,
        backup_path=backup_path,authorize=True)


def deliver_ledger_events(accounting,consumer,ledger,*,maximum_events=100):
    """ledger.accept must durably deduplicate event/operation IDs before effects.

    The consumer must distinguish notifications from CREDIT_REQUESTED and never
    credit merely because a DEPOSIT_SEEN event arrived.
    Do not use this as a generic financial retry loop. An uncertain external effect
    requires the ledger's own idempotent reconciliation before acknowledging.
    """
    if type(maximum_events) is not int or not 1<=maximum_events<=1000:raise ValidationError(4005)
    accounting.subscribe(consumer)
    delivered=0
    for event in accounting.events(consumer,limit=maximum_events):
        ledger.accept(event)  # External commit is independent of the SDK database.
        accounting.acknowledge(consumer,event['event_id']);delivered+=1
    return delivered


def prepare_authorized_withdrawal(service,operation_id,*,wallet_alias,destination,amount,
        fee_limits,approval_evidence=None,authorize=False):
    """One initial attempt only. Persist the claim securely before further work.

    Preparation/validation and broadcasting remain separate explicit calls.
    On interruption inspect original operation/journal, never call again with new IDs.
    """
    if authorize is not True:raise FinancialSafetyError(8001)
    service.authorize(operation_id,wallet_alias=wallet_alias,destination=destination,
        amount=amount,fee_limits=fee_limits,approval_evidence=approval_evidence,authorize=True)
    claim=service.claim(operation_id)
    # An integrator must persist claim in its private durable worker store here.
    # This function yields it before any reservation/funding/signing is attempted.
    return claim


def prepare_claimed_withdrawal(service,claim,*,rate,authorize=False):
    if authorize is not True:raise FinancialSafetyError(8001)
    service.reserve(claim)
    service.construct(claim)
    service.fund(claim,rate=rate,authorize=True)
    service.sign(claim,authorize=True)
    return service.validate(claim)


def main(argv=None):
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--run-owned-core',action='store_true',help='Explicitly run disposable synthetic regtest qualification; never an existing node')
    args=parser.parse_args(argv)
    Amount(100);FeeLimits(Amount(10),FeeRate(1,1));assert ConfirmationPolicy().confirmations==24
    if args.run_owned_core:
        # Development checkout only: reuse the qualified process/data ownership
        # fixture rather than inventing an unsafe node lifecycle in an example.
        from pathlib import Path
        import sys
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'scripts'))
        from sdk4_deposit_qualify import main as isolated_demo
        isolated_demo(qualify_settlement=True,qualify_withdrawals=True)
    else:print('PASS: safe configuration check; no RPC, wallet or financial mutation')


if __name__=='__main__':main()
