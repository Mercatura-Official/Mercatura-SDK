// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
)

func financialFixture(t *testing.T, s *Store, id Identity, operation string) WithdrawalRecord {
	t.Helper()
	ctx := context.Background()
	scope, e := NetworkScope(id.Network())
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindWallet(ctx, id.InstanceID(), WalletRegistration{Alias: "hot", NodeID: "owned-node", Wallet: "synthetic-hot", Roles: []string{"hot"}, Custody: "online_signer"}); e != nil {
		t.Fatal(e)
	}
	details := map[string]any{"units": 100, "genesis": id.Network().GenesisHash(), "node": "owned-node", "wallet_alias": "hot", "destination": "same-destination", "script": "5220" + strings.Repeat("1", 64), "maximum_network_fee": 10}
	approved := map[string]any{}
	for k, v := range details {
		approved[k] = v
	}
	approved["scope"] = scope
	approved["change"] = "owned-change"
	approved["maximum_rate"] = []any{1, 1}
	approved["customer_charge"] = 0
	approved["policy"] = "explicit-owner-authorization-v1"
	approved["approvers"] = []any{"explicit-owner"}
	approved["evidence_digest"] = strings.Repeat("e", 64)
	if _, e = s.RecordFinancialOperation(ctx, id.InstanceID(), "hot", operation, "WITHDRAWAL", details, amounts.Amount{}); e != nil {
		t.Fatal(e)
	}
	row, e := s.AuthorizeWithdrawal(ctx, id.InstanceID(), operation, approved)
	if e != nil {
		t.Fatal(e)
	}
	return row
}
func TestFinancialClaimsReservationCancellationAndStaleWorkers(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	financialFixture(t, s, id, "withdraw-a")
	financialFixture(t, s, id, "withdraw-b")
	var wg sync.WaitGroup
	claims := make(chan OperationClaim, 8)
	failures := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claim, e := s.ClaimWithdrawal(ctx, id.InstanceID(), "withdraw-a")
			if e == nil {
				claims <- claim
			} else {
				failures <- e
			}
		}()
	}
	wg.Wait()
	close(claims)
	close(failures)
	if len(claims) != 1 {
		t.Fatal("duplicate financial owner", len(claims))
	}
	for e := range failures {
		if !errors.Is(e, sdk.DUPLICATE_OPERATION) {
			t.Fatal(e)
		}
	}
	claim := <-claims
	amount, _ := amounts.New(200)
	required, _ := amounts.New(110)
	maximum, _ := amounts.New(1000)
	candidate := InputCandidate{TxID: strings.Repeat("1", 64), Amount: amount, Script: "5220" + strings.Repeat("2", 64)}
	row, e := s.ReserveWithdrawal(ctx, id.InstanceID(), claim, []InputCandidate{candidate}, required, maximum)
	if e != nil || row.ReservedUnits() != 110 {
		t.Fatal(e)
	}
	other, e := s.ClaimWithdrawal(ctx, id.InstanceID(), "withdraw-b")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.ReserveWithdrawal(ctx, id.InstanceID(), other, []InputCandidate{candidate}, required, maximum); !errors.Is(e, sdk.INVALID_TRANSACTION_BALANCE) {
		t.Fatal("overlapping inputs accepted", e)
	}
	forged, _ := NewOperationClaim(claim.OperationID(), strings.Repeat("0", 32))
	if e = s.CancelWithdrawal(ctx, id.InstanceID(), forged); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("stale worker changed financial state", e)
	}
	if e = s.CancelWithdrawal(ctx, id.InstanceID(), claim); e != nil {
		t.Fatal(e)
	}
	if _, e = s.ReserveWithdrawal(ctx, id.InstanceID(), other, []InputCandidate{candidate}, required, maximum); e != nil {
		t.Fatal("verified pre-submission cancellation failed to release", e)
	}
}
func preparedSubmission(t *testing.T, s *Store, id Identity, operation string) (OperationClaim, WithdrawalRecord) {
	t.Helper()
	ctx := context.Background()
	financialFixture(t, s, id, operation)
	claim, e := s.ClaimWithdrawal(ctx, id.InstanceID(), operation)
	if e != nil {
		t.Fatal(e)
	}
	candidateAmount, _ := amounts.New(200)
	required, _ := amounts.New(110)
	maximum, _ := amounts.New(1000)
	if _, e = s.ReserveWithdrawal(ctx, id.InstanceID(), claim, []InputCandidate{{TxID: fmt.Sprintf("%064x", len(operation)), Amount: candidateAmount, Script: "5220" + strings.Repeat("2", 64)}}, required, maximum); e != nil {
		t.Fatal(e)
	}
	// These deliberately small opaque artifacts qualify storage retention only.
	// Real transaction parsing, signing and submission use separately owned fixtures.
	raw := "00"
	fee, _ := amounts.New(3)
	change := int64(1)
	txid, wtxid := strings.Repeat("3", 64), strings.Repeat("4", 64)
	submission := "journal-" + operation
	steps := []struct {
		from, to string
		update   WithdrawalUpdate
	}{{"RESERVED", "CONSTRUCTED", WithdrawalUpdate{Raw: &raw}}, {"CONSTRUCTED", "FUNDED", WithdrawalUpdate{Raw: &raw, Fee: &fee, ChangePosition: &change}}, {"FUNDED", "SIGNED", WithdrawalUpdate{Raw: &raw, TxID: &txid, WitnessTxID: &wtxid}}, {"SIGNED", "VALIDATED", WithdrawalUpdate{}}, {"VALIDATED", "SUBMISSION_PREPARED", WithdrawalUpdate{Submission: &submission}}}
	var row WithdrawalRecord
	for _, step := range steps {
		row, e = s.TransitionWithdrawal(ctx, id.InstanceID(), claim, []string{step.from}, step.to, step.update)
		if e != nil {
			t.Fatal(step.to, e)
		}
	}
	return claim, row
}
func TestAmbiguousSubmissionRecoveryRetainsOriginalAndFencesOwner(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	claim, observed := preparedSubmission(t, s, id, "original")
	newClaim, e := s.RecoverSubmissionClaim(ctx, id.InstanceID(), observed)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.TransitionWithdrawal(ctx, id.InstanceID(), claim, []string{"RECONCILIATION_REQUIRED"}, "SUBMITTED", WithdrawalUpdate{}); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("old worker survived fencing", e)
	}
	if _, e = s.RecoverSubmissionClaim(ctx, id.InstanceID(), observed); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("stale recovery observation accepted", e)
	}
	if e = s.CancelWithdrawal(ctx, id.InstanceID(), newClaim); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("uncertain input release", e)
	}
	row, found, e := s.Withdrawal(ctx, id.InstanceID(), "original")
	if e != nil || !found || row.raw != observed.raw || row.txid != observed.txid || row.wtxid != observed.wtxid || row.submission != observed.submission || row.reserved != 110 {
		t.Fatal("original ambiguous evidence changed", e)
	}
	replacement := "01"
	if _, e = s.TransitionWithdrawal(ctx, id.InstanceID(), newClaim, []string{"RECONCILIATION_REQUIRED"}, "SUBMITTED", WithdrawalUpdate{Raw: &replacement}); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("original signed bytes replaced", e)
	}
	row, e = s.TransitionWithdrawal(ctx, id.InstanceID(), newClaim, []string{"RECONCILIATION_REQUIRED"}, "CONFIRMED", WithdrawalUpdate{})
	if e != nil || row.reserved != 0 {
		t.Fatal(e)
	}
	candidateAmount, _ := amounts.New(200)
	unreserved, e := s.UnreservedCandidates(ctx, id.Network().GenesisHash(), []InputCandidate{{TxID: fmt.Sprintf("%064x", len("original")), Amount: candidateAmount, Script: "5220" + strings.Repeat("2", 64)}})
	if e != nil || len(unreserved) != 0 {
		t.Fatal("confirmed input uniqueness lost", e)
	}
}
func TestExecutionGenerationReplayDoesNotOverrideLaterSuspension(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	state, e := s.SetExecutionSuspension(ctx, id.InstanceID(), ExecutionChange{OperationID: "suspend-1", Actor: "operator", Reason: "SECURITY", Suspended: true})
	if e != nil || !state.Suspended || state.Generation != 1 {
		t.Fatal(state, e)
	}
	generation := state.Generation
	resume := ExecutionChange{OperationID: "resume-1", Actor: "operator", Reason: "OPERATOR_REQUEST", ExpectedGeneration: &generation}
	state, e = s.SetExecutionSuspension(ctx, id.InstanceID(), resume)
	if e != nil || state.Suspended || state.Generation != 2 {
		t.Fatal(state, e)
	}
	state, e = s.SetExecutionSuspension(ctx, id.InstanceID(), ExecutionChange{OperationID: "suspend-2", Actor: "operator", Reason: "STORAGE", Suspended: true})
	if e != nil {
		t.Fatal(e)
	}
	state, e = s.SetExecutionSuspension(ctx, id.InstanceID(), resume)
	if e != nil || !state.Suspended || state.Generation != 3 {
		t.Fatal("stale replay overrode later fence", state, e)
	}
	financialFixture(t, s, id, "held-withdrawal")
	if _, e = s.ClaimWithdrawal(ctx, id.InstanceID(), "held-withdrawal"); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("suspended execution acquired claim", e)
	}
}
func TestFeeAllocationExactConservationAndDeterministicTies(t *testing.T) {
	total, _ := amounts.New(2)
	one, _ := amounts.New(1)
	out, e := ProportionalAllocation(total, map[string]amounts.Amount{"c": one, "b": one, "a": one})
	if e != nil || out["a"].Units() != 1 || out["b"].Units() != 1 || out["c"].Units() != 0 {
		t.Fatal(out, e)
	}
	random := rand.New(rand.NewPCG(36, 22))
	for trial := range 256 {
		weights := map[string]amounts.Amount{}
		for i := range 1 + random.IntN(40) {
			a, _ := amounts.New(1 + random.Int64N(amounts.MaxMoney))
			weights[fmt.Sprintf("member-%03d", i)] = a
		}
		total, _ := amounts.New(random.Int64N(amounts.MaxMoney))
		shares, e := ProportionalAllocation(total, weights)
		if e != nil {
			t.Fatal(trial, e)
		}
		sum := int64(0)
		for _, a := range shares {
			sum += a.Units()
		}
		if sum != total.Units() {
			t.Fatal("fee conservation failed", trial)
		}
		repeat, e := ProportionalAllocation(total, weights)
		if e != nil {
			t.Fatal(e)
		}
		for key, share := range shares {
			if repeat[key] != share {
				t.Fatal("map iteration changed exact fee shares")
			}
		}
	}
}

func TestFinancialReceiptWithoutMonitorKeepsExternalEffectHeld(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	if e := s.BindWallet(ctx, id.InstanceID(), WalletRegistration{Alias: "hot", NodeID: "owned-node", Wallet: "owned-wallet", Roles: []string{"hot"}, Custody: "online_signer"}); e != nil {
		t.Fatal(e)
	}
	amount, _ := amounts.New(100)
	details := map[string]any{"genesis": id.Network().GenesisHash(), "txid": strings.Repeat("1", 64), "vout": 0, "units": 100}
	if _, e := s.RecordFinancialOperation(ctx, id.InstanceID(), "hot", "external-credit", "DEPOSIT_CREDIT", details, amounts.Amount{}); e != nil {
		t.Fatal(e)
	}
	receipt, e := s.FinancialReceipt(ctx, id.InstanceID(), "external-credit", LedgerReceipt{ID: "recorded-external-effect", Amount: amount}, false)
	if e != nil || receipt.State() != "RECONCILIATION_REQUIRED" {
		t.Fatal("missing monitor lost already executed effect", e)
	}
	value, e := receipt.Receipt()
	if e != nil || value["receipt_id"] != "recorded-external-effect" {
		t.Fatal(e)
	}
}
