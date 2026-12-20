// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"sync"
	"sync/atomic"
	"testing"
)

// This fixture isolates SQLite invoice budgets from live financial execution.
// Its nonfunctional engine is never dispatched; actual controller/custody and
// Core execution are separate mandatory qualification gates.
func refundBudgetFixture(t *testing.T) (*RefundService, *fixtureSource, Invoice) {
	t.Helper()
	_, service, source, _, engine, handling := paymentsFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	invoice, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "refund-invoice", OrderReference: "refund-order", Amount: testAmount(t, 100), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	record := paymentRecord(t, invoice, 700, 100, true)
	source.put(t, record)
	drain(t, handling.Step, 8)
	reader, e := NewInvoiceReader(ctx, service.store, "merchant-a")
	if e != nil {
		t.Fatal(e)
	}
	r := &RefundService{reader, engine, &exchange.WithdrawalService{}, "receiving", &sync.Mutex{}}
	return r, source, invoice
}
func refundTerms(t *testing.T, r *RefundService, id, invoice string, units int64) string {
	t.Helper()
	rate, e := amounts.NewFeeRate(1, 1000)
	if e != nil {
		t.Fatal(e)
	}
	limits, e := amounts.NewFeeLimits(testAmount(t, 10), rate)
	if e != nil {
		t.Fatal(e)
	}
	terms, e := r.terms(invoice, testAddress(t, r.store.identity.Network(), 99), testAmount(t, units), limits)
	if e != nil {
		t.Fatal(e)
	}
	terms["approval_digest"], e = recordHash(nil)
	if e != nil {
		t.Fatal(e)
	}
	encoded, e := canonical(terms)
	if e != nil {
		t.Fatal(e)
	}
	return encoded
}
func TestMerchantRefundConcurrentBudgetsNeverExceedSettlement(t *testing.T) {
	r, source, invoice := refundBudgetFixture(t)
	ctx := context.Background()
	snapshot, e := source.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var accepted atomic.Int64
	var wrong atomic.Int64
	var wg sync.WaitGroup
	for n := range 12 {
		encoded := refundTerms(t, r, fmt.Sprint("refund-", n), invoice.id, 20)
		wg.Add(1)
		go func() {
			defer wg.Done()
			e := r.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
				_, e := r.reserveBudget(tx, fmt.Sprint("refund-", n), invoice.id, encoded, testAmount(t, 20), snapshot)
				return e
			})
			if e == nil {
				accepted.Add(1)
			} else if !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
				wrong.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 5 || wrong.Load() != 0 {
		t.Fatal("oversubscribed refund budget", accepted.Load(), wrong.Load())
	}
	balance, e := r.Balance(ctx, invoice.id)
	if e != nil || balance.Reserved != "100" || balance.Submitted != "0" || balance.Available == nil || *balance.Available != "0" || balance.ReconciliationRequired {
		t.Fatal("budget conservation", balance, e)
	}
	refunds, e := r.Refunds(ctx, invoice.id, "", 128)
	if e != nil || len(refunds) != 5 {
		t.Fatal("permanent refund intents", len(refunds), e)
	}
	if original, e := r.Get(ctx, refunds[0].id); e != nil || !foundEquivalent(original, refunds[0]) {
		t.Fatal("original terms", e)
	}
	record, e := invoice.CanonicalRecord()
	if e != nil || record["amount_base_units"] != "100" {
		t.Fatal("refund changed original invoice", e)
	}
}
func foundEquivalent(a, b Refund) bool { return a == b }
func TestMerchantRefundIdempotentIntentAndReorganizationHold(t *testing.T) {
	r, source, invoice := refundBudgetFixture(t)
	ctx := context.Background()
	snapshot, _ := source.Snapshot(ctx)
	encoded := refundTerms(t, r, "one", invoice.id, 60)
	for range 2 {
		if e := r.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
			_, e := r.reserveBudget(tx, "one", invoice.id, encoded, testAmount(t, 60), snapshot)
			return e
		}); e != nil {
			t.Fatal(e)
		}
	}
	balance, e := r.Balance(ctx, invoice.id)
	if e != nil || balance.Reserved != "60" || balance.Available == nil || *balance.Available != "40" {
		t.Fatal("idempotent budget", balance, e)
	}
	changed := refundTerms(t, r, "one", invoice.id, 61)
	if e = r.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := r.reserveBudget(tx, "one", invoice.id, changed, testAmount(t, 61), snapshot)
		return e
	}); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("refund intent replaced", e)
	}
	source.tip(104)
	drain(t, r.settlement.Step, 8)
	balance, e = r.Balance(ctx, invoice.id)
	if e != nil || balance.Reserved != "60" || balance.Available != nil || !balance.ReconciliationRequired {
		t.Fatal("reorganization reopened refund budget", balance, e)
	}
	if r, err := r.Get(ctx, "one"); err != nil || r.state != "RESERVED" {
		t.Fatal("hold lost reservation", err)
	}
	after, e := source.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = r.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := r.reserveBudget(tx, "new", invoice.id, refundTerms(t, r, "new", invoice.id, 1), testAmount(t, 1), after)
		return e
	}); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal("refund despite revoked eligibility", e)
	}
}
func TestMerchantFinancialZeroValuesAndWatchFacadeRejectBeforeRetention(t *testing.T) {
	ctx := context.Background()
	var refund RefundService
	var pipeline OperationController
	var payouts Payouts
	for n, fn := range []func() error{func() error { _, e := refund.Get(ctx, "x"); return e }, func() error { _, e := refund.Authorize(ctx, RefundAuthorization{Authorize: true}); return e }, func() error { _, e := refund.Sign(ctx, "x", exchange.OperationClaim{}, true); return e }, func() error { _, e := pipeline.Get(ctx); return e }, func() error { _, e := pipeline.Sign(ctx, exchange.OperationClaim{}, true); return e }, func() error { _, e := payouts.Get(ctx, "x"); return e }} {
		if e := fn(); e == nil {
			t.Fatal("zero financial controller accepted", n)
		}
	}
	if _, e := NewRefundService(ctx, nil, nil, "x"); e == nil {
		t.Fatal("nil financial constructor")
	}
}
