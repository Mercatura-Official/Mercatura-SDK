// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

// RecoveryReview contains bounded operational evidence, never financial authority.
type RecoveryReview struct {
	Records                    []RecoveryReviewRecord
	NextAfter                  string
	FinancialHold, JournalHold bool
}
type RecoveryReviewRecord struct {
	RecoveryRecord
	RequiredAction string
}

func (RecoveryReview) FinanciallyReady() bool           { return false }
func (RecoveryReview) CompleteCoreReconciliation() bool { return false }

// RecoveryService borrows its controller. Recovery rotates only a claim backed
// by original signed submission evidence. It never signs, sends, releases inputs,
// adjusts balances or treats an expired worker as proof of non-execution.
// Zero is invalid; it owns no worker or resources.
type RecoveryService struct {
	service       *WithdrawalService
	treasury      *TreasuryService
	consolidation *ConsolidationService
}

func NewRecoveryService(service *WithdrawalService) (*RecoveryService, error) {
	if e := service.valid(); e != nil {
		return nil, e
	}
	return &RecoveryService{service: service}, nil
}
func NewTreasuryRecoveryService(service *TreasuryService) (*RecoveryService, error) {
	if service == nil {
		return nil, invalid()
	}
	r, e := NewRecoveryService(service.WithdrawalService)
	if e == nil {
		r.treasury = service
	}
	return r, e
}
func NewConsolidationRecoveryService(service *ConsolidationService) (*RecoveryService, error) {
	if service == nil {
		return nil, invalid()
	}
	r, e := NewRecoveryService(service.WithdrawalService)
	if e == nil {
		r.consolidation = service
	}
	return r, e
}
func (r *RecoveryService) Review(ctx context.Context, after string, maximumRecords int) (out RecoveryReview, err error) {
	if r == nil {
		return out, invalid()
	}
	ctx, release, err := r.service.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	s := r.service
	page, e := s.store.RecoveryPage(ctx, s.instance, s.accounting.alias, after, maximumRecords)
	if e != nil {
		return out, e
	}
	out.NextAfter = page.NextAfter
	for _, row := range page.Records {
		action := "RETAIN_CLAIM_AND_RESERVATIONS; PROVE_NON_SUBMISSION_BEFORE_CANCEL"
		switch {
		case row.ExecutionState == "":
			action = "REVIEW_CUSTOMER_LEDGER_EVIDENCE"
		case row.ExecutionState == "AUTHORIZED":
			action = "AWAIT_EXPLICIT_WORKER_CLAIM"
		case row.ExecutionState == "CANCELLED":
			action = "RETAIN_IDENTITY"
		case row.SubmissionEvidencePresent && row.SignedArtifactPresent:
			action = "RECONCILE_ORIGINAL_SUBMISSION"
		}
		out.Records = append(out.Records, RecoveryReviewRecord{row, action})
	}
	out.FinancialHold, e = s.store.FinancialHoldExists(ctx, s.instance, s.accounting.alias)
	if e != nil {
		return out, e
	}
	out.JournalHold, e = s.registry.journal.HasUnresolved(ctx)
	return out, e
}
func (r *RecoveryService) RecoverSubmission(ctx context.Context, operation string, authorize bool) (OperationClaim, error) {
	if r == nil || r.service == nil {
		return OperationClaim{}, invalid()
	}
	if !authorize {
		return OperationClaim{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	ctx, release, e := r.service.lease(ctx)
	if e != nil {
		return OperationClaim{}, e
	}
	defer release()
	row, found, e := r.service.store.Withdrawal(ctx, r.service.instance, operation)
	if e != nil {
		return OperationClaim{}, e
	}
	if !found {
		return OperationClaim{}, financial(sdk.DUPLICATE_OPERATION)
	}
	approved, e := row.Approved()
	if e != nil {
		return OperationClaim{}, e
	}
	if approved["wallet_alias"] != r.service.accounting.alias {
		return OperationClaim{}, financial(sdk.NETWORK_MISMATCH)
	}
	if approved["purpose"] == "TREASURY_IN" {
		if r.treasury == nil {
			return OperationClaim{}, financial(sdk.NETWORK_MISMATCH)
		}
		return r.treasury.RecoverReplenishment(ctx, operation, true)
	}
	return r.service.RecoverSubmission(ctx, operation, true)
}
func (r *RecoveryService) Reconcile(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error) {
	if r == nil || r.service == nil {
		return WithdrawalObservation{}, invalid()
	}
	if r.treasury != nil {
		return r.treasury.Reconcile(ctx, claim)
	}
	if r.consolidation != nil {
		return r.consolidation.Reconcile(ctx, claim)
	}
	return r.service.Reconcile(ctx, claim)
}
