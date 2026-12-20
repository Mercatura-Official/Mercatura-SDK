// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"strings"
	"testing"
	"time"
)

func TestConsolidationPreviewNoAuthorityAndExactApprovedInputs(t *testing.T) {
	w := withdrawalControllersSetup(t, true)
	ctx := context.Background()
	s, e := NewConsolidationService(ctx, w.f.registry, w.service.accounting, w.service.accounting, ConsolidationPolicy{}, WithdrawalOptions{})
	if e != nil {
		t.Fatal(e)
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	preview, exists, e := s.Preview(ctx, rate, w.request.FeeLimits)
	if e != nil || !exists || preview.FinancialAuthorization() || preview.ReservationCreated() || len(preview.Inputs()) != 2 || preview.InputTotal().Units() != 10000 {
		t.Fatal("preview", e)
	}
	operations, e := w.f.store.FinancialOperations(ctx, s.instance, "hot")
	if e != nil || len(operations) != 0 {
		t.Fatal("preview executed finance", e)
	}
	copy := preview.Inputs()
	copy[0].Script = "changed"
	if preview.Inputs()[0].Script == "changed" {
		t.Fatal("mutable plan")
	}
	if _, e = s.Authorize(ctx, ConsolidationAuthorization{OperationID: "consolidate", Preview: preview, FeeLimits: w.request.FeeLimits}); e == nil {
		t.Fatal("preview independently authorized spending")
	}
	if _, e = s.Authorize(ctx, ConsolidationAuthorization{OperationID: "consolidate", Preview: preview, FeeLimits: w.request.FeeLimits, Authorize: true}); e != nil {
		t.Fatal("approve", e)
	}
	claim, e := s.Claim(ctx, "consolidate")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Reserve(ctx, claim); e != nil {
		t.Fatal("fixed reserve", e)
	}
	if _, e = s.Construct(ctx, claim); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Fund(ctx, claim, rate, true); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Sign(ctx, claim, true); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Validate(ctx, claim); e != nil {
		t.Fatal(e)
	}
	view, e := s.Broadcast(ctx, claim, true)
	if e != nil || view.State != "SUBMITTED" {
		t.Fatal(e)
	}
	if len(w.submitted.Inputs()) != 2 || w.submitted.Outputs()[0].Amount().Units() != 9950 || w.sent != 1 {
		t.Fatal("approved inputs or recipient altered")
	}
	deposits, e := w.f.store.Deposits(ctx, s.instance, "hot", w.funding.ID().String())
	if e != nil || len(deposits) != 2 {
		t.Fatal("original customer obligations lost", e)
	}
}
func TestScheduledConsolidationCannotBeClaimedBeforeDueOrWithoutOptIn(t *testing.T) {
	w := withdrawalControllersSetup(t, true)
	ctx := context.Background()
	s, e := NewConsolidationService(ctx, w.f.registry, w.service.accounting, w.service.accounting, ConsolidationPolicy{}, WithdrawalOptions{})
	if e != nil {
		t.Fatal(e)
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	preview, ok, e := s.Preview(ctx, rate, w.request.FeeLimits)
	if e != nil || !ok {
		t.Fatal(e)
	}
	deadline := time.Now().Add(time.Hour).Unix()
	if _, e = s.Authorize(ctx, ConsolidationAuthorization{OperationID: "scheduled", Preview: preview, FeeLimits: w.request.FeeLimits, NotBefore: &deadline, Authorize: true}); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Claim(ctx, "scheduled"); e == nil {
		t.Fatal("base claim bypassed schedule")
	}
	if _, e = s.RunScheduled(ctx, "scheduled", rate, true); e == nil {
		t.Fatal("schedule independently authorized spending")
	}
	if w.sent != 0 || w.signed != 0 || w.funded != 0 {
		t.Fatal("premature financial dispatch")
	}
}
func TestMercaWeaveEconomicSelectionUsesAuthenticatedSharedGroup(t *testing.T) {
	w := withdrawalControllers(t)
	ctx := context.Background()
	_, wallet, _, close, e := w.f.registry.binding(ctx, "hot")
	if e != nil {
		t.Fatal(e)
	}
	defer close()
	amount := func(n int64) amounts.Amount { v, _ := amounts.New(n); return v }
	candidates := []InputCandidate{{TxID: strings.Repeat("1", 64), Amount: amount(100), Script: "5220" + strings.Repeat("1", 64)}, {TxID: strings.Repeat("2", 64), Amount: amount(60), Script: "5320" + strings.Repeat("2", 64)}, {TxID: strings.Repeat("3", 64), Amount: amount(60), Script: "5320" + strings.Repeat("3", 64)}}
	selected, metrics, e := economicalInputs(ctx, w.f.registry, wallet, candidates, amount(110))
	if e != nil || len(selected) != 2 || metrics["authorization_groups"] != int64(1) || metrics["mercaweave_inputs"] != int64(2) || metrics["estimated_signatures"] != int64(1) {
		t.Fatal("qualified shared-group structure", e)
	}
	if candidates[0].TxID != strings.Repeat("1", 64) {
		t.Fatal("selection mutated caller state")
	}
}
