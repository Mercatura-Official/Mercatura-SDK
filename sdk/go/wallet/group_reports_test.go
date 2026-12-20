// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func finishGroupReport(t *testing.T, m *GroupMonitor, group *WalletGroup, address *GroupAddress, restart bool) GroupBalanceSnapshot {
	t.Helper()
	for i := 0; i < 300; i++ {
		result, e := m.Balances(context.Background(), group, address, restart && i == 0)
		if e != nil {
			t.Fatal(e)
		}
		if result.Processed > m.policy.RecordsPerStep {
			t.Fatal("report exceeded per-call budget", result.Processed)
		}
		if result.State != "SCANNING" {
			return result
		}
	}
	t.Fatal("bounded report did not finish")
	return GroupBalanceSnapshot{}
}
func TestGroupMonitoringBoundedScopesRestartReservationAndNoPrivateOwner(t *testing.T) {
	g, provider, _ := groupSelectionFixture(t)
	ctx := context.Background()
	m, e := NewGroupMonitor(g, provider, GroupBalancePolicy{RecordsPerStep: 2}, SyncPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	// The controller stores a database and public synchronizer, not GroupManager
	// or Encrypted; a locked owner cannot disable these public observations.
	if e = g.wallet.Lock(); e != nil {
		t.Fatal(e)
	}
	all := finishGroupReport(t, m, nil, nil, false)
	if !all.CompleteAtAnchor || all.Available == nil || all.Confirmed.String() != "6050" || all.Available.String() != "6050" {
		t.Fatal("all-group accounting", all)
	}
	global, e := m.WalletBalances(ctx)
	if e != nil || global.Confirmed.String() != "7050" {
		t.Fatal("Standard PQ funds omitted from wallet total", global, e)
	}
	groups, e := g.Page(ctx, GroupPageOptions{})
	if e != nil {
		t.Fatal(e)
	}
	group := groups[0]
	one := finishGroupReport(t, m, &group, nil, false)
	if one.Confirmed.String() != "6000" {
		t.Fatal("group scope", one)
	}
	a, _ := NewGroupAddressManager(g)
	members, e := a.Page(ctx, group, -1, 2)
	if e != nil || len(members) != 2 {
		t.Fatal(e)
	}
	single := finishGroupReport(t, m, &group, &members[1], false)
	if single.Confirmed.String() != "3000" {
		t.Fatal("member scope", single)
	}
	foreign, _ := id.ParseTransactionID(strings.Repeat("77", 32))
	address, e := addresses.Parse(members[0].Address(), provider.network)
	if e != nil {
		t.Fatal(e)
	}
	funding := syntheticTransaction(t, provider.network, id.Outpoint{Transaction: foreign}, address, 20)
	provider.appendBlock(t, "new owned group deposit", funding)
	syncToCompletion(t, g.database, provider, 16, 200)
	stale, e := m.Balances(ctx, nil, nil, false)
	if e != nil || stale.State != "STALE_RESTART_REQUIRED" || stale.Available != nil {
		t.Fatal("stale report granted readiness", stale, e)
	}
	fresh := finishGroupReport(t, m, nil, nil, true)
	if fresh.Available == nil || fresh.Available.String() != "6070" {
		t.Fatal("explicit durable restart", fresh)
	}
	if e = g.wallet.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	selector, e := NewGroupCoinSelector(g, provider, GroupSelectionPolicy{}, transactions.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := selector.Plan(ctx, groupRequest(t, 1, 1, 100))
	if e != nil {
		t.Fatal(e)
	}
	reservation, e := selector.Reserve(ctx, "report-reservation", plan, map[string]any{"purpose": "owned report qualification"}, true)
	if e != nil {
		t.Fatal(e)
	}
	held := finishGroupReport(t, m, nil, nil, true)
	if held.Reserved.String() != "6000" || held.Available == nil || held.Available.String() != "70" {
		t.Fatal("reserved group funds available", held)
	}
	if e = selector.CancelUnsigned(ctx, reservation, true); e != nil {
		t.Fatal(e)
	}
	forged := members[0]
	forged.groupID = groups[1].RecordID()
	if _, e = m.Balances(ctx, &group, &forged, false); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("address scope crossed", e)
	}
}

func TestGroupMonitoringCorruptReportCreatesDurableAccountingHold(t *testing.T) {
	g, provider, _ := groupSelectionFixture(t)
	ctx := context.Background()
	m, e := NewGroupMonitor(g, provider, GroupBalancePolicy{RecordsPerStep: 1}, SyncPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Balances(ctx, nil, nil, false); e != nil {
		t.Fatal(e)
	}
	e = g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		value, e := internalCheckpoint(tx, "__sdk7_balances:all")
		if e != nil {
			return e
		}
		totals, e := requestMap(value, "totals")
		if e != nil {
			return e
		}
		totals["confirmed"] = "-1"
		return saveInternalCheckpoint(tx, "__sdk7_balances:all", value, false)
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Balances(ctx, nil, nil, false); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
		t.Fatal("corrupt group accounting accepted", e)
	}
	global, e := m.WalletBalances(ctx)
	if e != nil || global.CompleteAtAnchor || global.Available != nil {
		t.Fatal("corruption hold did not persist", global, e)
	}
}

func TestGroupConsolidationPreviewIsBoundedNotAuthorityAndUsesSharedSigner(t *testing.T) {
	g, provider, _ := groupSelectionFixture(t)
	ctx := context.Background()
	groups, e := g.Page(ctx, GroupPageOptions{})
	if e != nil {
		t.Fatal(e)
	}
	addressesManager, _ := NewGroupAddressManager(g)
	members, e := addressesManager.Page(ctx, groups[0], -1, 1)
	if e != nil || len(members) != 1 {
		t.Fatal(e)
	}
	destination, e := addresses.Parse(members[0].Address(), provider.network)
	if e != nil {
		t.Fatal(e)
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	maximum, _ := amounts.New(30)
	maxRate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, maxRate)
	planner, e := NewGroupConsolidationPlanner(g, provider, GroupConsolidationPolicy{}, GroupSelectionPolicy{}, transactions.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	preview, e := planner.Preview(ctx, destination, rate, limits, nil)
	if e != nil {
		t.Fatal(e)
	}
	if preview.FinancialAuthorization() || preview.ReservationCreated() || !preview.OwnedDestination || preview.Funding.change != nil || len(preview.Funding.selection.outputs) != 4 || preview.Funding.encodedFee.Units() != 17 {
		t.Fatal("consolidation policy", preview)
	}
	e = g.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT (SELECT count(*) FROM wallet_operations)+(SELECT count(*) FROM wallet_reservations)+(SELECT count(*) FROM wallet_psbt_artifacts)")
		if e == nil && row[0] != int64(0) {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return e
	})
	if e != nil {
		t.Fatal("preview created financial action", e)
	}
	external, _ := addresses.New(provider.network, 2, bytes.Repeat([]byte{0x91}, 32))
	if _, e = planner.Preview(ctx, external, rate, limits, nil); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("external destination allowed implicitly", e)
	}
	signer, e := NewGroupSigner(g, provider, GroupSelectionPolicy{Strategy: "consolidation"}, transactions.TransactionResources{}, amounts.FeeRate{})
	if e != nil {
		t.Fatal(e)
	}
	reservation, e := signer.Approve(ctx, "explicit-owned-consolidation", preview.Funding, true)
	if e != nil {
		t.Fatal(e)
	}
	signed, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
	if e != nil || signed.State() != "SIGNED" {
		t.Fatal("shared explicit consolidation signing", signed.State(), e)
	}
}
