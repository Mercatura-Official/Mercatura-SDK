// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"math/big"
	"sync"
	"testing"
)

// Unit-only composition adapter. Real immutable batch membership, repeated
// transaction outputs and Core execution are separately qualified on real SDK4.
type payoutFixture struct {
	*financialFixture
	available   amounts.Amount
	queue       []string
	members     []string
	destination addresses.Address
}

func (f *payoutFixture) Policy() exchange.BatchPolicy {
	p, _ := exchange.NewBatchPolicy(exchange.BatchPolicyOptions{MaximumSize: 2})
	return p
}
func (f *payoutFixture) MerchantLiquidity(ctx context.Context, p merchantaccess.Permit, policy exchange.LiquidityPolicy) (exchange.LiquidityObservation, error) {
	if e := f.MerchantRequireReady(ctx, p); e != nil {
		return exchange.LiquidityObservation{}, e
	}
	v := f.available
	return exchange.LiquidityObservation{WalletAlias: "finance", Status: "COMPLETE", Available: &v, Complete: true}, nil
}
func (f *payoutFixture) MerchantCheckLiquidity(ctx context.Context, p merchantaccess.Permit, operation string, policy exchange.LiquidityPolicy) error {
	f.hit("liquidity-stage")
	row, found, e := f.store.owner.Withdrawal(ctx, f.store.instance, operation)
	if e != nil {
		return e
	}
	if !found {
		return invalid()
	}
	approved, e := row.Approved()
	if e != nil {
		return e
	}
	units, e := number(approved["units"])
	if e != nil {
		return e
	}
	maximum, e := number(approved["maximum_network_fee"])
	if e != nil {
		return e
	}
	n := big.NewInt(f.available.Units())
	n.Sub(n, big.NewInt(units))
	n.Sub(n, big.NewInt(maximum))
	if n.Cmp(big.NewInt(policy.Minimum.Units())) < 0 {
		return financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	return nil
}
func (f *payoutFixture) Enqueue(ctx context.Context, operation string, urgent, authorize bool) error {
	if !authorize {
		return invalid()
	}
	f.hit("enqueue")
	for _, old := range f.queue {
		if old == operation {
			return nil
		}
	}
	f.queue = append(f.queue, operation)
	return nil
}
func (f *payoutFixture) Preview(ctx context.Context, now *int64, maximum int) ([][]string, error) {
	if e := cancelled(ctx); e != nil {
		return nil, e
	}
	if maximum == 0 {
		maximum = 2
	}
	out := [][]string{}
	for start := 0; start < len(f.queue); start += maximum {
		out = append(out, append([]string{}, f.queue[start:min(start+maximum, len(f.queue))]...))
	}
	return out, nil
}
func (f *payoutFixture) AuthorizeBatch(ctx context.Context, o exchange.BatchAuthorization) (exchange.WithdrawalObservation, error) {
	f.hit("batch-authorize")
	f.members = append([]string{}, o.Members...)
	sum := amounts.Amount{}
	for _, member := range o.Members {
		row, found, e := f.store.owner.Withdrawal(ctx, f.store.instance, member)
		if e != nil {
			return exchange.WithdrawalObservation{}, e
		}
		if !found {
			return exchange.WithdrawalObservation{}, invalid()
		}
		approved, e := row.Approved()
		if e != nil {
			return exchange.WithdrawalObservation{}, e
		}
		units, e := number(approved["units"])
		if e != nil {
			return exchange.WithdrawalObservation{}, e
		}
		v, e := amounts.New(units)
		if e != nil {
			return exchange.WithdrawalObservation{}, e
		}
		sum, e = sum.Add(v)
		if e != nil {
			return exchange.WithdrawalObservation{}, e
		}
	}
	return f.Authorize(ctx, exchange.WithdrawalAuthorization{OperationID: o.OperationID, WalletAlias: "finance", Destination: f.destination, Amount: sum, FeeLimits: o.FeeLimits, ApprovalEvidence: o.ApprovalEvidence, Authorize: o.Authorize})
}
func payoutControllerFixture(t *testing.T) (*Payouts, *payoutFixture, amounts.FeeLimits) {
	t.Helper()
	s, _ := fixture(t, exchange.StoragePolicy{})
	base := newFinancialFixture(t, s)
	destination := testAddress(t, s.identity.Network(), 77)
	f := &payoutFixture{financialFixture: base, available: testAmount(t, 2000), destination: destination}
	owner, e := newFinance(context.Background(), s, "merchant-a", "payout", "default", "", f)
	if e != nil {
		t.Fatal(e)
	}
	policy := exchange.LiquidityPolicy{Minimum: testAmount(t, 100), Target: testAmount(t, 1000), Maximum: testAmount(t, 10000)}
	p := &Payouts{owner, f, []addresses.Address{destination}, policy}
	owner.before = func(ctx context.Context, original FinancialOperation) error {
		return f.MerchantCheckLiquidity(ctx, merchantaccess.Controller(), original.operation, policy)
	}
	rate, _ := amounts.NewFeeRate(1, 1)
	limits, _ := amounts.NewFeeLimits(testAmount(t, 10), rate)
	return p, f, limits
}
func TestMerchantPayoutOwnerPipelineAndMinimumLiquidityRechecked(t *testing.T) {
	p, f, limits := payoutControllerFixture(t)
	ctx := context.Background()
	if _, e := p.Preview(ctx, testAddress(t, p.finance.store.identity.Network(), 76), testAmount(t, 100), limits); e == nil {
		t.Fatal("unapproved payout destination")
	}
	o := PayoutAuthorization{LocalID: "payout", Destination: f.destination, Amount: testAmount(t, 100), FeeLimits: limits, Authorize: true}
	original, e := p.Authorize(ctx, o)
	if e != nil || original.kind != "PAYOUT" {
		t.Fatal(e)
	}
	again, e := p.Authorize(ctx, o)
	if e != nil || again.operation != original.operation || f.calls["authorize"] != 1 {
		t.Fatal("duplicate payout authorization", e)
	}
	pipeline, e := p.Pipeline(ctx, "payout")
	if e != nil {
		t.Fatal(e)
	}
	claim, e := pipeline.Claim(ctx)
	if e != nil {
		t.Fatal(e)
	}
	f.available = testAmount(t, 150)
	if _, e = pipeline.Reserve(ctx, claim); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal("stale preview bypassed liquidity", e)
	}
	if f.calls["reserve"] != 0 {
		t.Fatal("liquidity failure dispatched reserve")
	}
	f.available = testAmount(t, 2000)
	if _, e = pipeline.Reserve(ctx, claim); e != nil {
		t.Fatal(e)
	}
	if _, e = pipeline.Construct(ctx, claim); e != nil {
		t.Fatal(e)
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	if _, e = pipeline.Fund(ctx, claim, rate, true); e != nil {
		t.Fatal(e)
	}
	if _, e = pipeline.Sign(ctx, claim, true); e != nil {
		t.Fatal(e)
	}
	if _, e = pipeline.Validate(ctx, claim); e != nil {
		t.Fatal(e)
	}
	if _, e = pipeline.Broadcast(ctx, claim, true); e != nil {
		t.Fatal(e)
	}
	if confirmed, e := pipeline.Reconcile(ctx, claim); e != nil || confirmed.state != "CONFIRMED" {
		t.Fatal(e)
	}
	if f.calls["sign"] != 1 || f.calls["broadcast"] != 1 || f.calls["liquidity-stage"] != 7 {
		t.Fatal("specialized pipeline gates", f.calls)
	}
}
func TestMerchantPayoutBatchNamespacedMembersAndRepeatedDestinations(t *testing.T) {
	p, f, limits := payoutControllerFixture(t)
	ctx := context.Background()
	var expected []string
	for _, id := range []string{"one", "two"} {
		original, e := p.Authorize(ctx, PayoutAuthorization{LocalID: id, Destination: f.destination, Amount: testAmount(t, 100), FeeLimits: limits, Authorize: true})
		if e != nil {
			t.Fatal(e)
		}
		expected = append(expected, original.operation)
		if e = p.Enqueue(ctx, id, true, true); e != nil {
			t.Fatal(e)
		}
	}
	preview, e := p.PreviewSchedule(ctx, nil, 2)
	if e != nil || len(preview) != 1 || len(preview[0]) != 2 || preview[0][0] != "one" || preview[0][1] != "two" {
		t.Fatal("namespaced schedule", preview, e)
	}
	request := PayoutBatchAuthorization{LocalID: "batch", PayoutIDs: []string{"two", "one"}, FeeLimits: limits, Authorize: true}
	batch, e := p.AuthorizeBatch(ctx, request)
	if e != nil || batch.kind != "PAYOUT_BATCH" || len(f.members) != 2 || f.members[0] != expected[1] || f.members[1] != expected[0] {
		t.Fatal("member ordering/identity", e)
	}
	request.PayoutIDs = []string{"one", "two"}
	if _, e = p.AuthorizeBatch(ctx, request); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("immutable membership replaced", e)
	}
	f.queue = append(f.queue, "foreign-operation")
	if _, e = p.PreviewSchedule(ctx, nil, 2); e == nil {
		t.Fatal("foreign operation leaked into merchant schedule")
	}
	if f.calls["sign"] != 0 || f.calls["broadcast"] != 0 {
		t.Fatal("schedule or batch authorization spent")
	}
}
func TestMerchantFinanceGrantRechecksPolicyAndRevocationPerStage(t *testing.T) {
	p, f, limits := payoutControllerFixture(t)
	ctx := context.Background()
	processor, _ := NewProcessor(p.finance.store, "payout-app")
	if _, e := processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: AuthorizedCustodialProcessor, SpendingPolicyID: f.policy, CustodyAuthorizationID: "explicit-custody"}, true); e != nil {
		t.Fatal(e)
	}
	if _, e := processor.AssignWallet(ctx, "merchant-a", "finance", []string{"monitor", "spend"}, true); e != nil {
		t.Fatal(e)
	}
	admin, _ := NewAccessAdmin(processor)
	client, e := admin.Grant(ctx, "merchant-a", "actor", "grant", []Permission{Read, AuthorizeTreasury, Prepare, Fund, Sign, Submit, Reconcile}, true)
	if e != nil {
		t.Fatal(e)
	}
	api, e := NewFinanceAPI(ctx, client, p)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = api.AuthorizePayout(ctx, PayoutAuthorization{LocalID: "app", Destination: f.destination, Amount: testAmount(t, 100), FeeLimits: limits, Authorize: true}); e != nil {
		t.Fatal(e)
	}
	pipeline, e := api.Pipeline(ctx, "app")
	if e != nil {
		t.Fatal(e)
	}
	claim, e := pipeline.Claim(ctx)
	if e != nil {
		t.Fatal(e)
	}
	f.policy = "different-policy"
	if _, e = pipeline.Reserve(ctx, claim); e == nil {
		t.Fatal("changed approval policy")
	}
	f.policy = "explicit-owner-authorization-v1"
	if _, e = pipeline.Reserve(ctx, claim); e != nil {
		t.Fatal(e)
	}
	if e = admin.Revoke(ctx, "merchant-a", "actor", "grant", true); e != nil {
		t.Fatal(e)
	}
	if _, e = pipeline.Construct(ctx, claim); e == nil {
		t.Fatal("retained pipeline bypassed revocation")
	}
	if f.calls["construct"] != 0 || f.calls["sign"] != 0 {
		t.Fatal("revoked stage dispatched")
	}
}
func TestMerchantFinanceConcurrentIntentAndCrossScopeIsolation(t *testing.T) {
	p, _, limits := payoutControllerFixture(t)
	ctx := context.Background()
	original, e := p.Authorize(ctx, PayoutAuthorization{LocalID: "original", Destination: p.allowed[0], Amount: testAmount(t, 100), FeeLimits: limits, Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	if e = p.finance.store.Register(ctx, "merchant-b", nil, true); e != nil {
		t.Fatal(e)
	}
	processor, _ := NewProcessor(p.finance.store, "scopes")
	if _, e = processor.Configure(ctx, "merchant-b", ProcessorPolicy{Mode: SingleMerchant}, true); e != nil {
		t.Fatal(e)
	}
	admin, _ := NewAccessAdmin(processor)
	client, e := admin.Grant(ctx, "merchant-b", "actor", "read", []Permission{Read}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = NewFinanceAPI(ctx, client, p); e == nil {
		t.Fatal("cross merchant controller retained")
	}
	gateway, _ := NewProcessor(p.finance.store, "watch-scope")
	if _, e = gateway.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: WatchOnlyGateway}, true); e != nil {
		t.Fatal(e)
	}
	watchAdmin, _ := NewAccessAdmin(gateway)
	watchClient, e := watchAdmin.Grant(ctx, "merchant-a", "gateway", "read", []Permission{Read}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = NewFinanceAPI(ctx, watchClient, p); e == nil {
		t.Fatal("gateway retained finance owner")
	}
	var wg sync.WaitGroup
	failures := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			terms := map[string]any{"immutable": "same"}
			_, e := p.finance.intent(ctx, "competing", "PAYOUT", terms)
			if e != nil {
				failures <- e
			}
		}()
	}
	wg.Wait()
	close(failures)
	if len(failures) != 0 {
		t.Fatal("idempotent competing intent failed")
	}
	if original.operation == "" {
		t.Fatal("missing original")
	}
}
