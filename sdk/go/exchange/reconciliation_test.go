// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func drainSource(t *testing.T, s *Store, id Identity, alias string, limit int) SourceReconciliationState {
	t.Helper()
	ctx := context.Background()
	if e := s.BeginSourceReconciliation(ctx, id.InstanceID(), alias); e != nil {
		t.Fatal(e)
	}
	for range 100 {
		state, e := s.AdvanceSourceReconciliation(ctx, id.InstanceID(), alias, limit)
		if e != nil {
			t.Fatal(e)
		}
		if state.LocalComplete {
			return state
		}
	}
	t.Fatal("bounded fixture did not complete")
	return SourceReconciliationState{}
}
func TestSourceAccountingWideTotalsAndChangedObservationReplacement(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	a := allocationFixture(t, s, id, "customer", "source-issue", 2)
	count, active := int64(24), true
	maximum, _ := amounts.New(amounts.MaxMoney)
	for i := range 12 {
		if e := s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", a.ID(), Deposit{TxID: fmt.Sprintf("%064x", i+1), Amount: maximum, Observation: DepositObservation{Status: "CONFIRMED", Confirmations: &count, ActiveChain: &active}}); e != nil {
			t.Fatal(e)
		}
	}
	state := drainSource(t, s, id, "deposits", 3)
	expected := new(big.Int).Mul(big.NewInt(amounts.MaxMoney), big.NewInt(12)).String()
	if state.Totals["incoming"] != expected {
		t.Fatal("wide aggregate truncated", state.Totals)
	}
	state.Totals["incoming"] = "external-mutation"
	again, e := s.SourceReconciliationState(ctx, id.InstanceID(), "deposits")
	if e != nil || again.Totals["incoming"] != expected {
		t.Fatal("mutable aggregate state exposed", e)
	}
	count = -1
	active = false
	if e = s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", a.ID(), Deposit{TxID: fmt.Sprintf("%064x", 1), Amount: maximum, Observation: DepositObservation{Status: "CONFLICTED", Confirmations: &count, ActiveChain: &active}}); e != nil {
		t.Fatal(e)
	}
	state, e = s.SourceReconciliationState(ctx, id.InstanceID(), "deposits")
	if e != nil || state.LocalComplete || state.Pending != 1 {
		t.Fatal("source change did not fence totals", state, e)
	}
	state = drainSource(t, s, id, "deposits", 1)
	expected = new(big.Int).Mul(big.NewInt(amounts.MaxMoney), big.NewInt(11)).String()
	if state.Totals["incoming"] != expected {
		t.Fatal("changed observation double counted", state.Totals)
	}
}
func TestHistoryLeaseFencingUnknownRetentionAndIndependentAudit(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	a := allocationFixture(t, s, id, "customer", "history-issue", 2)
	if e := s.BeginHistory(ctx, id.InstanceID(), "deposits"); e != nil {
		t.Fatal(e)
	}
	lease, e := s.HistoryClaim(ctx, id.InstanceID(), "deposits", 120)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.HistoryClaim(ctx, id.InstanceID(), "deposits", 120); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("competing monitoring owner", e)
	}
	count, active, height := int64(24), true, int64(10)
	amount, _ := amounts.New(100)
	txid := strings.Repeat("1", 64)
	if e = s.HistoryObserve(ctx, id.InstanceID(), "deposits", lease, txid, DepositObservation{Status: "CONFIRMED", Confirmations: &count, ActiveChain: &active}, &height, false, []HistoryOutput{{Amount: amount, Script: a.script}}); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Deposits(ctx, id.InstanceID(), "deposits", txid)
	if e != nil || len(rows) != 1 {
		t.Fatal("normalized output recognition", e)
	}
	if e = s.HistoryObserve(ctx, id.InstanceID(), "deposits", lease, txid, DepositObservation{Status: "UNKNOWN"}, nil, true, nil); e != nil {
		t.Fatal(e)
	}
	rows, e = s.Deposits(ctx, id.InstanceID(), "deposits", txid)
	if e != nil || len(rows) != 1 || rows[0].Observation.Status != "UNKNOWN" {
		t.Fatal("missing Core record erased original outputs", e)
	}
	state, e := s.HistoryState(ctx, id.InstanceID(), "deposits")
	if e != nil {
		t.Fatal(e)
	}
	value, e := state.Value()
	if e != nil {
		t.Fatal(e)
	}
	value["phase"] = "HEAD"
	if e = s.HistorySave(ctx, id.InstanceID(), "deposits", lease, state.Revision, value); e != nil {
		t.Fatal(e)
	}
	if e = s.HistorySave(ctx, id.InstanceID(), "deposits", lease, state.Revision, value); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("stale monitoring revision accepted", e)
	}
	ready, e := s.HistoryReady(ctx, id.InstanceID(), "deposits", 1)
	if e != nil || ready {
		t.Fatal("count equality bypassed unknown evidence", e)
	}
	drainSource(t, s, id, "deposits", 2)
	audit, e := s.AdvanceCoreAudit(ctx, id.InstanceID(), "deposits", 2)
	if e != nil || !audit.Complete || audit.Unknown != 1 || len(audit.Samples["unknown"]) != 1 {
		t.Fatal(audit, e)
	}
	if e = s.HistoryRelease(ctx, id.InstanceID(), "deposits", lease); e != nil {
		t.Fatal(e)
	}
	next, e := s.HistoryClaim(ctx, id.InstanceID(), "deposits", 120)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.HistoryObserve(ctx, id.InstanceID(), "deposits", lease, txid, DepositObservation{Status: "UNKNOWN"}, nil, true, nil); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("old monitoring worker survived lease rotation", e)
	}
	if e = s.HistoryRelease(ctx, id.InstanceID(), "deposits", next); e != nil {
		t.Fatal(e)
	}
}
func TestAccountingReportCannotUseMatchingBalanceWithoutHistoryEvidence(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	allocationFixture(t, s, id, "customer", "report-issue", 2)
	if e := s.BeginHistory(ctx, id.InstanceID(), "deposits"); e != nil {
		t.Fatal(e)
	}
	source := drainSource(t, s, id, "deposits", 2)
	if _, e := s.AdvanceCoreAudit(ctx, id.InstanceID(), "deposits", 2); e != nil {
		t.Fatal(e)
	}
	tip := strings.Repeat("a", 64)
	if e := s.BindMonitor(ctx, id.InstanceID(), "deposits", nil); e != nil {
		t.Fatal(e)
	}
	if e := s.UpdateMonitor(ctx, id.InstanceID(), "deposits", MonitorState{Status: "READY", Tip: tip}); e != nil {
		t.Fatal(e)
	}
	report := map[string]any{"status": "READY", "alias": "deposits", "native_core_txcount": 0, "tip": tip, "actual_wallet_units": 0, "expected_wallet_units": 0, "difference_units": 0}
	if e := s.RecordAccountingReport(ctx, id.InstanceID(), "deposits", report, nil); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("unfenced balance enabled readiness", e)
	}
	evidence := AccountingEvidence{SourceRevision: source.Revision, HistoryRevision: 0}
	if e := s.RecordAccountingReport(ctx, id.InstanceID(), "deposits", report, &evidence); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("bootstrap history enabled readiness", e)
	}
	lease, e := s.HistoryClaim(ctx, id.InstanceID(), "deposits", 120)
	if e != nil {
		t.Fatal(e)
	}
	h, e := s.HistoryState(ctx, id.InstanceID(), "deposits")
	if e != nil {
		t.Fatal(e)
	}
	value, _ := h.Value()
	value["phase"] = "HEAD"
	if e = s.HistorySave(ctx, id.InstanceID(), "deposits", lease, h.Revision, value); e != nil {
		t.Fatal(e)
	}
	for range 4 {
		done, e := s.HistoryMatchAddresses(ctx, id.InstanceID(), "deposits", lease, 2, 1)
		if e != nil {
			t.Fatal(e)
		}
		if done {
			break
		}
	}
	evidence.HistoryRevision = 1
	if e = s.RecordAccountingReport(ctx, id.InstanceID(), "deposits", report, &evidence); e != nil {
		t.Fatal("complete zero source/history failed", e)
	}
	if e = s.RecordAccountingReport(ctx, id.InstanceID(), "deposits", map[string]any{"status": "RECONCILIATION_REQUIRED"}, nil); e != nil {
		t.Fatal(e)
	}
	gate, found, e := s.AccountingGate(ctx, id.InstanceID(), "deposits")
	if e != nil || !found || gate.Status != "RECONCILIATION_REQUIRED" {
		t.Fatal(e)
	}
	if e = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE ex_recon_state SET digest='damaged' WHERE instance=? AND alias=?", id.InstanceID(), "deposits")
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if _, e = s.SourceReconciliationState(ctx, id.InstanceID(), "deposits"); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("corrupt accumulator accepted", e)
	}
}
