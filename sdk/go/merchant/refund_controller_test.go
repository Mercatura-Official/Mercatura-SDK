// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"sync"
	"testing"
)

func refundControllerFixture(t *testing.T) (*RefundService, *financialFixture, Invoice, amounts.FeeLimits, amounts.FeeRate) {
	t.Helper()
	r, _, invoice := refundBudgetFixture(t)
	engine := newFinancialFixture(t, r.store)
	r.engine = engine
	r.financeWallet = "finance"
	if e := r.authority(context.Background(), false); e != nil {
		t.Fatal(e)
	}
	maximum, _ := amounts.NewFeeRate(1, 1)
	rate, _ := amounts.NewFeeRate(1, 1000)
	limits, _ := amounts.NewFeeLimits(testAmount(t, 10), maximum)
	return r, engine, invoice, limits, rate
}
func prepareRefund(t *testing.T, r *RefundService, invoice Invoice, id string, units int64, limits amounts.FeeLimits) exchange.OperationClaim {
	t.Helper()
	ctx := context.Background()
	if _, e := r.Authorize(ctx, RefundAuthorization{RefundID: id, InvoiceID: invoice.id, Destination: testAddress(t, r.store.identity.Network(), 91), Amount: testAmount(t, units), FeeLimits: limits, Authorize: true}); e != nil {
		t.Fatal(e)
	}
	drain(t, r.settlement.Step, 8)
	claim, e := r.Claim(ctx, id)
	if e != nil {
		t.Fatal(e)
	}
	return claim
}
func signRefund(t *testing.T, r *RefundService, id string, claim exchange.OperationClaim, rate amounts.FeeRate) {
	t.Helper()
	ctx := context.Background()
	if _, e := r.Reserve(ctx, id, claim); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Construct(ctx, id, claim); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Fund(ctx, id, claim, rate, true); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Sign(ctx, id, claim, true); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Validate(ctx, id, claim); e != nil {
		t.Fatal(e)
	}
}
func TestMerchantRefundControllerPartialSubmissionAndFullBudgetConservation(t *testing.T) {
	r, engine, invoice, limits, rate := refundControllerFixture(t)
	ctx := context.Background()
	preview, e := r.Preview(ctx, invoice.id, testAddress(t, r.store.identity.Network(), 91), testAmount(t, 60), limits, rate)
	if e != nil || preview.FinancialAuthorization() || preview.ReservationCreated() {
		t.Fatal(e)
	}
	claim := prepareRefund(t, r, invoice, "partial", 60, limits)
	signRefund(t, r, "partial", claim, rate)
	submitted, e := r.Broadcast(ctx, "partial", claim, true)
	if e != nil || !submitted.submitted || submitted.state != "SUBMITTED" {
		t.Fatal("submission projection", submitted, e)
	}
	if confirmed, e := r.Reconcile(ctx, "partial", claim); e != nil || confirmed.state != "CONFIRMED" {
		t.Fatal(e)
	}
	drain(t, r.settlement.Step, 8)
	balance, e := r.Balance(ctx, invoice.id)
	if e != nil || balance.Submitted != "60" || balance.Reserved != "60" || balance.Available == nil || *balance.Available != "40" {
		t.Fatal("partial refund budget", balance, e)
	}
	claim = prepareRefund(t, r, invoice, "remaining", 40, limits)
	signRefund(t, r, "remaining", claim, rate)
	if _, e = r.Broadcast(ctx, "remaining", claim, true); e != nil {
		t.Fatal(e)
	}
	if _, e = r.Reconcile(ctx, "remaining", claim); e != nil {
		t.Fatal(e)
	}
	drain(t, r.settlement.Step, 8)
	totals, e := r.Totals(ctx, invoice.id)
	if e != nil || totals.Refunded == nil || *totals.Refunded != "100" || totals.Requested.Units() != 100 || totals.KnownObserved != "100" {
		t.Fatal("full refund rewrote original obligation", totals, e)
	}
	if _, e = r.Authorize(ctx, RefundAuthorization{RefundID: "over", InvoiceID: invoice.id, Destination: testAddress(t, r.store.identity.Network(), 91), Amount: testAmount(t, 1), FeeLimits: limits, Authorize: true}); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal("oversubscribed full refund", e)
	}
	if engine.calls["sign"] != 2 || engine.calls["broadcast"] != 2 {
		t.Fatal("unexpected financial dispatch counts")
	}
}
func TestMerchantRefundCancellationReleasesOnlyOriginalUnsubmittedBudget(t *testing.T) {
	r, _, invoice, limits, _ := refundControllerFixture(t)
	ctx := context.Background()
	claim := prepareRefund(t, r, invoice, "cancel", 60, limits)
	if _, e := r.Reserve(ctx, "cancel", claim); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Cancel(ctx, "cancel", claim, false); e == nil {
		t.Fatal("implicit cancellation")
	}
	cancelled, e := r.Cancel(ctx, "cancel", claim, true)
	if e != nil || cancelled.state != "CANCELLED" {
		t.Fatal(e)
	}
	for range 2 {
		if _, e = r.refresh(ctx, "cancel"); e != nil {
			t.Fatal(e)
		}
	}
	balance, e := r.Balance(ctx, invoice.id)
	if e != nil || balance.Reserved != "0" || balance.Submitted != "0" || balance.Available == nil || *balance.Available != "100" {
		t.Fatal("cancel double release", balance, e)
	}
	replacement := prepareRefund(t, r, invoice, "new-original", 100, limits)
	if _, e = r.Reserve(ctx, "new-original", replacement); e != nil {
		t.Fatal("original unsubmitted cancellation retained foreign input", e)
	}
	if _, e = r.Cancel(ctx, "new-original", claim, true); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("foreign original claim", e)
	}
}
func TestMerchantRefundAmbiguityRotatesClaimWithoutReplayingFinancialDispatch(t *testing.T) {
	r, engine, invoice, limits, rate := refundControllerFixture(t)
	ctx := context.Background()
	claim := prepareRefund(t, r, invoice, "uncertain", 60, limits)
	signRefund(t, r, "uncertain", claim, rate)
	engine.ambiguous = true
	if _, e := r.Broadcast(ctx, "uncertain", claim, true); e == nil {
		t.Fatal("missing uncertain execution")
	}
	balance, e := r.Balance(ctx, invoice.id)
	if e != nil || balance.Reserved != "60" || !balance.ReconciliationRequired || balance.Available != nil {
		t.Fatal("ambiguous refund released budget", balance, e)
	}
	before, found, e := r.store.owner.Withdrawal(ctx, r.store.instance, claim.OperationID())
	if e != nil || !found {
		t.Fatal(e)
	}
	recovered, e := r.RecoverSubmission(ctx, "uncertain", true)
	if e != nil || recovered.Token() == claim.Token() {
		t.Fatal("original-only recovery claim", e)
	}
	if _, e = r.Reconcile(ctx, "uncertain", claim); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("stale worker", e)
	}
	confirmed, e := r.Reconcile(ctx, "uncertain", recovered)
	if e != nil || confirmed.state != "CONFIRMED" {
		t.Fatal("positive original reconciliation", e)
	}
	after, _, e := r.store.owner.Withdrawal(ctx, r.store.instance, recovered.OperationID())
	if e != nil || after.SignedOrConstructedBytes() != before.SignedOrConstructedBytes() || after.TxID() != before.TxID() {
		t.Fatal("original signed evidence changed", e)
	}
	if engine.calls["sign"] != 1 || engine.calls["broadcast"] != 1 {
		t.Fatal("ambiguous refund automatically replayed")
	}
}
func TestMerchantRefundPostSigningCancellationRetainsOriginalAndHold(t *testing.T) {
	r, engine, invoice, limits, rate := refundControllerFixture(t)
	ctx := context.Background()
	claim := prepareRefund(t, r, invoice, "completed-signature", 60, limits)
	for _, step := range []func() (Refund, error){func() (Refund, error) { return r.Reserve(ctx, "completed-signature", claim) }, func() (Refund, error) { return r.Construct(ctx, "completed-signature", claim) }, func() (Refund, error) { return r.Fund(ctx, "completed-signature", claim, rate, true) }} {
		if _, e := step(); e != nil {
			t.Fatal(e)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	engine.cancelSign = cancel
	result, e := r.Sign(cancelled, "completed-signature", claim, true)
	var structured *sdk.Error
	if e == nil || !errors.As(e, &structured) || structured.Outcome() != m.Completed || result.state != "RECONCILIATION_REQUIRED" {
		t.Fatal("completed sign represented as rollback", result, e)
	}
	row, found, e := r.store.owner.Withdrawal(ctx, r.store.instance, claim.OperationID())
	if e != nil || !found || row.SignedOrConstructedBytes() != "00aabbcc" || row.TxID() == "" {
		t.Fatal("completed original lost", e)
	}
	balance, e := r.Balance(ctx, invoice.id)
	if e != nil || !balance.ReconciliationRequired || balance.Reserved != "60" || balance.Available != nil {
		t.Fatal("cancellation released original", balance, e)
	}
	if engine.calls["sign"] != 1 || engine.calls["broadcast"] != 0 {
		t.Fatal("unexpected subsequent dispatch")
	}
}
func TestMerchantRefundApplicationGrantRevokedBetweenFinancialStages(t *testing.T) {
	r, engine, invoice, limits, _ := refundControllerFixture(t)
	ctx := context.Background()
	processor, _ := NewProcessor(r.store, "refund-application")
	if _, e := processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: AuthorizedCustodialProcessor, SpendingPolicyID: engine.policy, CustodyAuthorizationID: "explicit-custody"}, true); e != nil {
		t.Fatal(e)
	}
	if _, e := processor.AssignWallet(ctx, "merchant-a", "finance", []string{"monitor", "spend"}, true); e != nil {
		t.Fatal(e)
	}
	admin, _ := NewAccessAdmin(processor)
	client, e := admin.Grant(ctx, "merchant-a", "approved-application", "refund", []Permission{Read, AuthorizeRefund, Prepare, Fund, Sign, Submit, Reconcile}, true)
	if e != nil {
		t.Fatal(e)
	}
	api, e := NewRefundAPI(ctx, client, r)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = api.Authorize(ctx, RefundAuthorization{RefundID: "application-refund", InvoiceID: invoice.id, Destination: testAddress(t, r.store.identity.Network(), 91), Amount: testAmount(t, 60), FeeLimits: limits, Authorize: true}); e != nil {
		t.Fatal(e)
	}
	drain(t, r.settlement.Step, 8)
	claim, e := api.Claim(ctx, "application-refund")
	if e != nil {
		t.Fatal(e)
	}
	if e = admin.Revoke(ctx, "merchant-a", "approved-application", "refund", true); e != nil {
		t.Fatal(e)
	}
	if _, e = api.Reserve(ctx, "application-refund", claim); e == nil {
		t.Fatal("retained grant dispatched finance")
	}
	if engine.calls["reserve"] != 0 || engine.calls["sign"] != 0 {
		t.Fatal("revoked scope reached engine")
	}
	balance, e := r.Balance(ctx, invoice.id)
	if e != nil || balance.Reserved != "60" {
		t.Fatal("revocation discarded original intent", e)
	}
}

func TestMerchantFinancialFixtureCompetingOriginalClaims(t *testing.T) {
	r, engine, invoice, limits, _ := refundControllerFixture(t)
	ctx := context.Background()
	_, e := r.Authorize(ctx, RefundAuthorization{RefundID: "race-claims", InvoiceID: invoice.id, Destination: testAddress(t, r.store.identity.Network(), 91), Amount: testAmount(t, 60), FeeLimits: limits, Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	drain(t, r.settlement.Step, 8)
	var wg sync.WaitGroup
	claims := make(chan exchange.OperationClaim, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claim, e := r.Claim(ctx, "race-claims")
			if e == nil {
				claims <- claim
			}
		}()
	}
	wg.Wait()
	close(claims)
	if len(claims) != 1 {
		t.Fatal("duplicate durable financial owner", len(claims))
	}
	if engine.calls["sign"] != 0 {
		t.Fatal("claim authorized signing")
	}
}
