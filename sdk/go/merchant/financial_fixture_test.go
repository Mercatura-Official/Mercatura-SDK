// SPDX-License-Identifier: MIT
package merchant

// This owned test engine exercises merchant composition against the ACTUAL
// qualified SQLite financial provider. Its short hex markers are deliberately
// not real transactions or signatures. No RPC, signing or publication occurs.
// Independent owned-Core/native execution remains a separate mandatory gate.

import (
	"context"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"strings"
	"sync"
	"testing"
)

type financialFixture struct {
	mu         sync.Mutex
	store      *Store
	binding    WalletBinding
	calls      map[string]int
	operations map[string]int
	ambiguous  bool
	cancelSign context.CancelFunc
	policy     string
	ready      bool
}

func newFinancialFixture(t *testing.T, store *Store) *financialFixture {
	t.Helper()
	ctx := context.Background()
	source := "owned synthetic public finance source"
	binding, e := NewWalletBinding("finance", store.identity.Network(), RPCBacked, source, []string{"monitor", "spend"})
	if e != nil {
		t.Fatal(e)
	}
	if e = store.BindWallet(ctx, "merchant-a", binding, true); e != nil {
		t.Fatal(e)
	}
	if e = store.owner.BindNode(ctx, store.instance, exchange.NodeBinding{NodeID: "synthetic-node", Host: "127.0.0.1", Port: 58875, Scheme: "http", Network: store.identity.Network()}); e != nil {
		t.Fatal(e)
	}
	anchor := testAddress(t, store.identity.Network(), 231)
	if e = store.owner.BindWallet(ctx, store.instance, exchange.WalletRegistration{Alias: "finance", NodeID: "synthetic-node", Wallet: "owned-synthetic-finance", Anchor: anchor.String(), Roles: []string{"hot"}, Custody: "online_signer"}); e != nil {
		t.Fatal(e)
	}
	return &financialFixture{store: store, binding: binding, calls: map[string]int{}, operations: map[string]int{}, policy: "explicit-owner-authorization-v1", ready: true}
}
func (f *financialFixture) hit(stage string) { f.mu.Lock(); defer f.mu.Unlock(); f.calls[stage]++ }
func (f *financialFixture) MerchantFinance(ctx context.Context, p merchantaccess.Permit) (exchange.MerchantFinanceBinding, error) {
	if !p.Valid() {
		return exchange.MerchantFinanceBinding{}, invalid()
	}
	return exchange.MerchantFinanceBinding{Store: f.store.owner, Identity: f.store.identity, WalletAlias: "finance", SourceIdentity: f.binding.source, ApprovalPolicyID: f.policy}, cancelled(ctx)
}
func (f *financialFixture) MerchantRequireReady(ctx context.Context, p merchantaccess.Permit) error {
	if !p.Valid() {
		return invalid()
	}
	if !f.ready {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return cancelled(ctx)
}
func (f *financialFixture) MerchantFeePreview(ctx context.Context, p merchantaccess.Permit, a addresses.Address, v amounts.Amount, l amounts.FeeLimits, r amounts.FeeRate) (amounts.FeeQuote, string, error) {
	if e := f.MerchantRequireReady(ctx, p); e != nil {
		return amounts.FeeQuote{}, "", e
	}
	size, e := amounts.NewFeeSize(1000, 100, 1, 20)
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	quote, e := amounts.NewFeeQuote(r, size, true)
	return quote, strings.Repeat("a", 64), e
}
func (f *financialFixture) view(ctx context.Context, operation string) (exchange.WithdrawalObservation, error) {
	row, found, e := f.store.owner.Withdrawal(ctx, f.store.instance, operation)
	if e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	if !found {
		return exchange.WithdrawalObservation{}, invalid()
	}
	return exchange.WithdrawalObservation{OperationID: operation, State: row.State(), TxID: row.TxID()}, nil
}
func (f *financialFixture) Authorize(ctx context.Context, o exchange.WithdrawalAuthorization) (exchange.WithdrawalObservation, error) {
	if !o.Authorize || o.WalletAlias != "finance" {
		return exchange.WithdrawalObservation{}, invalid()
	}
	f.hit("authorize")
	details := map[string]any{"units": o.Amount.Units(), "genesis": f.store.identity.Network().GenesisHash(), "node": "synthetic-node", "wallet_alias": "finance", "destination": o.Destination.String(), "script": hexScript(o.Destination.ScriptPubKey()), "maximum_network_fee": o.FeeLimits.MaximumFee().Units()}
	if _, e := f.store.owner.RecordFinancialOperation(ctx, f.store.instance, "finance", o.OperationID, "WITHDRAWAL", details, amounts.Amount{}); e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	approved := map[string]any{}
	for k, v := range details {
		approved[k] = v
	}
	approved["maximum_rate"] = []any{o.FeeLimits.MaximumRate().Numerator(), o.FeeLimits.MaximumRate().Denominator()}
	if _, e := f.store.owner.AuthorizeWithdrawal(ctx, f.store.instance, o.OperationID, approved); e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	f.mu.Lock()
	if _, ok := f.operations[o.OperationID]; !ok {
		f.operations[o.OperationID] = len(f.operations) + 1
	}
	f.mu.Unlock()
	return f.view(ctx, o.OperationID)
}
func (f *financialFixture) Claim(ctx context.Context, operation string) (exchange.OperationClaim, error) {
	f.hit("claim")
	return f.store.owner.ClaimWithdrawal(ctx, f.store.instance, operation)
}
func (f *financialFixture) Reserve(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
	f.hit("reserve")
	row, found, e := f.store.owner.Withdrawal(ctx, f.store.instance, c.OperationID())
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
	maximum, e := number(approved["maximum_network_fee"])
	if e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	required, e := amounts.New(units + maximum)
	if e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	value, _ := amounts.New(100000)
	limit, _ := amounts.New(amounts.MaxMoney)
	f.mu.Lock()
	sequence := f.operations[c.OperationID()]
	f.mu.Unlock()
	candidate := exchange.InputCandidate{TxID: fmt.Sprintf("%064x", sequence), Amount: value, Script: "5220" + strings.Repeat("1", 64)}
	if _, e = f.store.owner.ReserveWithdrawal(ctx, f.store.instance, c, []exchange.InputCandidate{candidate}, required, limit); e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	return f.view(ctx, c.OperationID())
}
func (f *financialFixture) transition(ctx context.Context, c exchange.OperationClaim, from, to string, update exchange.WithdrawalUpdate) (exchange.WithdrawalObservation, error) {
	if _, e := f.store.owner.TransitionWithdrawal(ctx, f.store.instance, c, []string{from}, to, update); e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	return f.view(ctx, c.OperationID())
}
func (f *financialFixture) Construct(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
	f.hit("construct")
	raw := "00aa"
	return f.transition(ctx, c, "RESERVED", "CONSTRUCTED", exchange.WithdrawalUpdate{Raw: &raw})
}
func (f *financialFixture) Fund(ctx context.Context, c exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (exchange.WithdrawalObservation, error) {
	if !authorize || !rate.Valid() {
		return exchange.WithdrawalObservation{}, invalid()
	}
	f.hit("fund")
	raw := "00aabb"
	fee, _ := amounts.New(6)
	change := int64(1)
	return f.transition(ctx, c, "CONSTRUCTED", "FUNDED", exchange.WithdrawalUpdate{Raw: &raw, Fee: &fee, ChangePosition: &change, Mapping: []any{map[string]any{"output": int64(0)}}})
}
func (f *financialFixture) Sign(ctx context.Context, c exchange.OperationClaim, authorize bool) (exchange.WithdrawalObservation, error) {
	if !authorize {
		return exchange.WithdrawalObservation{}, invalid()
	}
	f.hit("sign")
	raw := "00aabbcc"
	txid := strings.Repeat("a", 64)
	wtxid := strings.Repeat("b", 64)
	result, e := f.transition(ctx, c, "FUNDED", "SIGNED", exchange.WithdrawalUpdate{Raw: &raw, TxID: &txid, WitnessTxID: &wtxid})
	if e != nil {
		return result, e
	}
	if f.cancelSign != nil {
		if e = f.store.owner.HoldWithdrawal(ctx, f.store.instance, c); e != nil {
			return result, e
		}
		f.cancelSign()
		return result, completedProjectionError(context.Canceled)
	}
	return result, nil
}
func (f *financialFixture) Validate(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
	f.hit("validate")
	return f.transition(ctx, c, "SIGNED", "VALIDATED", exchange.WithdrawalUpdate{})
}
func (f *financialFixture) Broadcast(ctx context.Context, c exchange.OperationClaim, authorize bool) (exchange.WithdrawalObservation, error) {
	if !authorize {
		return exchange.WithdrawalObservation{}, invalid()
	}
	f.hit("broadcast")
	submission := "synthetic-publication-original"
	result, e := f.transition(ctx, c, "VALIDATED", "SUBMISSION_PREPARED", exchange.WithdrawalUpdate{Submission: &submission})
	if e != nil {
		return result, e
	}
	if f.ambiguous {
		if e = f.store.owner.HoldWithdrawal(ctx, f.store.instance, c); e != nil {
			return result, e
		}
		return result, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	return f.transition(ctx, c, "SUBMISSION_PREPARED", "SUBMITTED", exchange.WithdrawalUpdate{})
}
func (f *financialFixture) Reconcile(ctx context.Context, c exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
	f.hit("reconcile")
	row, found, e := f.store.owner.Withdrawal(ctx, f.store.instance, c.OperationID())
	if e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	if !found {
		return exchange.WithdrawalObservation{}, invalid()
	}
	if row.State() != "CONFIRMED" {
		if _, e = f.store.owner.TransitionWithdrawal(ctx, f.store.instance, c, []string{row.State()}, "CONFIRMED", exchange.WithdrawalUpdate{}); e != nil {
			return exchange.WithdrawalObservation{}, e
		}
	}
	if _, e := f.store.owner.ConfirmWithdrawalObservation(ctx, f.store.instance, c, "CONFIRMED"); e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	return f.view(ctx, c.OperationID())
}
func (f *financialFixture) Cancel(ctx context.Context, c exchange.OperationClaim, authorize bool) (exchange.WithdrawalObservation, error) {
	if !authorize {
		return exchange.WithdrawalObservation{}, invalid()
	}
	f.hit("cancel")
	if e := f.store.owner.CancelWithdrawal(ctx, f.store.instance, c); e != nil {
		return exchange.WithdrawalObservation{}, e
	}
	return f.view(ctx, c.OperationID())
}
func (f *financialFixture) RecoverSubmission(ctx context.Context, operation string, authorize bool) (exchange.OperationClaim, error) {
	if !authorize {
		return exchange.OperationClaim{}, invalid()
	}
	f.hit("recover")
	row, found, e := f.store.owner.Withdrawal(ctx, f.store.instance, operation)
	if e != nil {
		return exchange.OperationClaim{}, e
	}
	if !found {
		return exchange.OperationClaim{}, invalid()
	}
	return f.store.owner.RecoverSubmissionClaim(ctx, f.store.instance, row)
}
