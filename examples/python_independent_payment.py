#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reusable explicit two-recipient payment flow. CLI only validates its API contract.

The application supplies funded regtest custody and verified provider/journal objects.
No node is started and no payment is sent when this example is executed directly.
"""
import json
from mercatura.amounts import Amount,FeeRate,FeeLimits,checked_total
from mercatura.wallet.selection import WalletCoinSelector
from mercatura.wallet.fees import WalletFeePlanner
from mercatura.wallet.signing import StandardWalletSigner
from mercatura.wallet.submission import WalletSubmitter
from mercatura.errors import FinancialSafetyError,ValidationError


def prepare_payment(wallet,provider,recipients,change,limits,*,rate=FeeRate(1,1000)):
    """Preview two separate recipient outputs and owned change; no signing/submission."""
    if type(recipients) is not tuple or len(recipients)!=2:raise ValidationError(4001)
    selector=WalletCoinSelector(wallet.database,provider)
    # Two34-byte supported scripts plus change:139-byte fixed transaction framing.
    selection=selector.plan(checked_total(item.amount for item in recipients),fee_rate=rate,base_size=139,maximum_fee=limits.maximum_fee)
    return WalletFeePlanner(wallet).preview(selection,recipients,change=change,limits=limits)


def sign_payment(wallet,provider,operation,preview,*,authorize=False):
    if authorize is not True:raise FinancialSafetyError(8007)
    signer=StandardWalletSigner(wallet,provider);ticket=signer.approve(operation,preview,authorize=True)
    # On interruption, retain operation/claim and read evidence; never call this
    # wrapper again with a new identity to bypass one-time financial safeguards.
    signed=signer.sign(operation,claim=ticket.claim,authorize=True)
    return ticket,signed


def broadcast_payment(database,provider,journal,ticket,*,authorize=False):
    if authorize is not True:raise FinancialSafetyError(8007)
    return WalletSubmitter(database,provider,journal).broadcast(ticket.operation,claim=ticket.claim,authorize=True)


def main():
    import inspect
    assert 'authorize' in inspect.signature(sign_payment).parameters
    assert 'authorize' in inspect.signature(broadcast_payment).parameters
    print(json.dumps(dict(mode='API-contract-only',financial_operations=0,required='explicit funded wallet/provider/change/recipients/limits/authorization')))

if __name__=='__main__':main()
