# SPDX-License-Identifier: MIT
"""Operator recovery review; retained evidence never authorizes a replacement."""
from dataclasses import dataclass,field
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.rpc.models import freeze
from .models import identifier
from .withdrawals import WithdrawalService


@dataclass(frozen=True)
class RecoveryReview:
    records: tuple
    next_after: str | None
    financial_hold: bool
    journal_hold: bool
    financially_ready: bool=field(default=False,init=False)
    complete_core_reconciliation: bool=field(default=False,init=False)


class RecoveryService:
    """Bounded inspection plus explicit reconciliation-only capability recovery.

    Retain the original worker capability securely for pre-submission interruption.
    A lost capability, expired lease or missing local completion never proves that
    remote execution did not occur. This service cannot fund, sign, send, replace,
    release reservations, adjust balances or reset event/consumer history.
    """
    def __init__(self,withdrawal_service):
        if not isinstance(withdrawal_service,WithdrawalService):raise ValidationError(4005)
        self.service=withdrawal_service;self.store=withdrawal_service.store
        self.instance=withdrawal_service.instance;self.alias=withdrawal_service.accounting.alias

    def review(self,*,after='',maximum_records=100):
        page=self.store.recovery_page(self.instance,self.alias,after,maximum_records)
        records=[]
        for row in page['records']:
            state=row['execution_state']
            if state is None:action='REVIEW_CUSTOMER_LEDGER_EVIDENCE'
            elif state=='AUTHORIZED':action='AWAIT_EXPLICIT_WORKER_CLAIM'
            elif state=='CANCELLED':action='RETAIN_IDENTITY'
            elif row['submission_evidence_present'] and row['signed_artifact_present']:
                action='RECONCILE_ORIGINAL_SUBMISSION'
            else:action='RETAIN_CLAIM_AND_RESERVATIONS; PROVE_NON_SUBMISSION_BEFORE_CANCEL'
            records.append(freeze(dict(row,required_action=action)))
        return RecoveryReview(tuple(records),page['next_after'],
            self.store.financial_hold_exists(self.instance,self.alias),self.service.registry.journal.has_unresolved())

    def recover_submission(self,operation_id,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        operation_id=identifier(operation_id)
        row=self.store.withdrawal(self.instance,operation_id)
        if row is None or row['approved'].get('wallet_alias')!=self.alias:raise FinancialSafetyError(8009)
        if row['approved'].get('purpose')=='TREASURY_IN':
            method=getattr(self.service,'recover_replenishment',None)
            if method is None:raise FinancialSafetyError(8009)
            return method(operation_id,authorize=True)
        return self.service.recover_submission(operation_id,authorize=True)

    def reconcile(self,claim):
        # Individual service verifies immutable node/network/wallet/purpose and the
        # original signed transaction. No mutation method or generic retry exists.
        return self.service.reconcile(claim)
