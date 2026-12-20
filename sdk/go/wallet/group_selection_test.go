// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func groupSelectionFixture(t *testing.T, kinds ...Kind) (*GroupManager, *ownedWalletProvider, []id.Outpoint) {
	t.Helper()
	library := walletNative(t)
	ctx := context.Background()
	profile, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	zero := time.Duration(0)
	kind := Private
	if len(kinds) > 0 {
		kind = kinds[0]
	}
	wallet, e := CreateEncrypted(ctx, filepath.Join(dir, "wallet.sqlite"), profile, []byte("owned synthetic password"), library, kind, EncryptedOptions{AutomaticLock: &zero})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { wallet.Close() })
	if e := wallet.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	groups, e := NewGroupManager(wallet.state.database, GroupManagerOptions{Wallet: wallet})
	if e != nil {
		t.Fatal(e)
	}
	first, e := groups.Create(ctx, "funded-first", GroupCreateOptions{Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	second, e := groups.Create(ctx, "funded-second", GroupCreateOptions{Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	manager, e := NewGroupAddressManager(groups)
	if e != nil {
		t.Fatal(e)
	}
	var destination []string
	for i, g := range []WalletGroup{first, first, second} {
		a, e := manager.Allocate(ctx, []string{"member-a", "member-b", "member-c"}[i], g, true)
		if e != nil {
			t.Fatal(e)
		}
		destination = append(destination, a.Address())
	}
	standard, e := NewAddressManager(wallet.state.database, wallet)
	if e != nil {
		t.Fatal(e)
	}
	a, e := standard.Allocate(ctx, "funded-standard", DeriveOptions{})
	if e != nil {
		t.Fatal(e)
	}
	destination = append(destination, a.Address)
	chain := &syntheticChain{network: wallet.state.identity.Network(), sequence: 1}
	provider := &ownedWalletProvider{chain}
	var points []id.Outpoint
	for i, units := range []int64{3000, 3000, 50, 1000} {
		address, e := addresses.Parse(destination[i], chain.network)
		if e != nil {
			t.Fatal(e)
		}
		foreign, _ := id.ParseTransactionID(strings.Repeat([]string{"11", "22", "33", "44"}[i], 32))
		funding := syntheticTransaction(t, chain.network, id.Outpoint{Transaction: foreign}, address, units)
		chain.appendBlock(t, destination[i], funding)
		points = append(points, id.Outpoint{Transaction: funding.ID()})
	}
	syncToCompletion(t, wallet.state.database, provider, 16, 200)
	return groups, provider, points
}
func groupRequest(t *testing.T, numerator, denominator, target int64) SelectionRequest {
	t.Helper()
	rate, e := amounts.NewFeeRate(numerator, denominator)
	if e != nil {
		t.Fatal(e)
	}
	value, _ := amounts.New(target)
	max, _ := amounts.New(10000)
	return SelectionRequest{Target: value, FeeRate: rate, BaseSize: 150, MaximumFee: max}
}

func TestGroupSelectionBoundedStrategiesPoolEconomicsAndManualOrder(t *testing.T) {
	groups, provider, points := groupSelectionFixture(t)
	ctx := context.Background()
	selector, e := NewGroupCoinSelector(groups, provider, GroupSelectionPolicy{}, transactions.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := selector.Plan(ctx, groupRequest(t, 1, 1, 100))
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.outputs) != 2 || len(plan.groups) != 2 || plan.groups[0].group != plan.groups[1].group || plan.total.Units() != 6000 {
		t.Fatal("amortized group economics", plan.Approval())
	}
	metrics, e := plan.Metrics()
	if e != nil || metrics.Serialized() != 150+82+2+5301+39 || metrics.SigopCost() != 6 || plan.fee.Units() != metrics.Effective() {
		t.Fatal("exact group fee/weight/cost", metrics, e)
	}
	pub := plan.GroupInputs()[0].PublicKey()
	pub[0] ^= 1
	if bytes.Equal(pub, plan.GroupInputs()[0].PublicKey()) {
		t.Fatal("mutable public metadata")
	}
	if plan.Approval()["group_inputs_sha256"] == "" {
		t.Fatal("missing public metadata binding")
	}
	for _, strategy := range []string{"automatic", "prefer_mercaweave", "lowest_estimated_fee", "standard_only", "selected_groups", "manual", "consolidation"} {
		policy := GroupSelectionPolicy{Strategy: strategy}
		if strategy == "selected_groups" {
			policy.SelectedGroups = []string{plan.groups[0].group}
		}
		s, e := NewGroupCoinSelector(groups, provider, policy, transactions.TransactionResources{})
		if e != nil {
			t.Fatal(e)
		}
		r := groupRequest(t, 1, 1000, 50)
		if strategy == "manual" {
			r.ExplicitInputs = []id.Outpoint{points[3], points[1], points[0]}
		}
		p, e := s.Plan(ctx, r)
		if e != nil {
			t.Fatalf("%s: %v", strategy, e)
		}
		if strategy == "standard_only" && len(p.groups) != 0 {
			t.Fatal("standard-only included group")
		}
		if strategy == "selected_groups" && (len(p.groups) != len(p.outputs) || p.groups[0].group != plan.groups[0].group) {
			t.Fatal("selected group escaped")
		}
		if strategy == "manual" {
			if len(p.outputs) != 3 {
				t.Fatal("manual inputs omitted")
			}
			for i, point := range r.ExplicitInputs {
				if p.outputs[i].Observation.point != point {
					t.Fatal("manual input order changed")
				}
			}
		}
		if strategy == "consolidation" && len(p.outputs) != 4 {
			t.Fatal("bounded consolidation omitted economic inputs", len(p.outputs))
		}
	}
	small, e := NewGroupCoinSelector(groups, provider, GroupSelectionPolicy{MaximumCandidates: 1}, transactions.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = small.Plan(ctx, groupRequest(t, 1, 1, 100)); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("candidate sentinel", e)
	}
	r := groupRequest(t, 1, 1000, 50)
	r.ExplicitInputs = []id.Outpoint{points[0], points[0]}
	if _, e = selector.Plan(ctx, r); !errors.Is(e, sdk.DUPLICATE_INPUT) {
		t.Fatal("duplicate explicit inputs", e)
	}
	if _, e = NewGroupCoinSelector(groups, provider, GroupSelectionPolicy{SelectedGroups: []string{plan.groups[0].group}}, transactions.TransactionResources{}); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("unapplied policy", e)
	}
}

func TestGroupSelectionSharedClaimFencingAndRevokedCustody(t *testing.T) {
	groups, provider, _ := groupSelectionFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	selector, e := NewGroupCoinSelector(groups, provider, GroupSelectionPolicy{}, transactions.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := selector.Plan(ctx, groupRequest(t, 1, 1, 100))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = selector.Reserve(ctx, "denied", plan, map[string]any{"purpose": "owned group qualification"}, false); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal(e)
	}
	forged := plan
	forged.groups = append([]GroupInput(nil), plan.groups...)
	forged.groups[0].nonce = bytes.Repeat([]byte{42}, 32)
	if _, e = selector.Reserve(ctx, "changed", forged, map[string]any{"purpose": "owned"}, true); !errors.Is(e, sdk.INVALID_TRANSACTION_BALANCE) {
		t.Fatal("metadata not rechecked", e)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	reservations := make(chan InputReservation, 2)
	for _, op := range []string{"claim-a", "claim-b"} {
		wg.Go(func() {
			r, e := selector.Reserve(ctx, op, plan, map[string]any{"purpose": "owned"}, true)
			if e == nil {
				reservations <- r
			}
			results <- e
		})
	}
	wg.Wait()
	close(results)
	close(reservations)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatal("overlapping claim winners", success)
	}
	for r := range reservations {
		if len(r.InputSequences) != 2 {
			t.Fatal("incomplete group reservation")
		}
		if e = selector.CancelUnsigned(ctx, r, true); e != nil {
			t.Fatal(e)
		}
	}
	if e = groups.wallet.Lock(); e != nil {
		t.Fatal(e)
	}
	if _, e = selector.Reserve(ctx, "after-lock", plan, map[string]any{"purpose": "owned"}, true); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("revoked group authority", e)
	}
}
