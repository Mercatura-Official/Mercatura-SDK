// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func allocationFixture(t *testing.T, s *Store, id Identity, customer, operation string, version byte) Allocation {
	t.Helper()
	ctx := context.Background()
	if e := s.BindWallet(ctx, id.InstanceID(), WalletRegistration{Alias: "deposits", NodeID: "owned-node", Wallet: "synthetic-deposit", Roles: []string{"deposit", "hot"}, Custody: "online_signer"}); e != nil {
		t.Fatal(e)
	}
	policy := StandardPQ
	if version == 3 {
		policy = MercaWeave
	}
	request := AllocationRequest{ID: operation, Alias: "deposits", Customer: customer, NodeID: "owned-node", Policy: policy}
	a, new, e := s.ReserveAllocation(ctx, id.InstanceID(), request, "label-"+operation)
	if e != nil || !new || a.State() != "RESERVED" {
		t.Fatal(a, new, e)
	}
	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = byte(len(operation) + i)
	}
	address, e := addresses.New(id.Network(), version, seed)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.AssociateAllocation(ctx, id.InstanceID(), operation, address, nil); e != nil {
		t.Fatal(e)
	}
	if e = s.FinishAllocation(ctx, id.InstanceID(), operation, map[string]any{"status": "HASH_VERIFIED", "digest": strings.Repeat("a", 64)}); e != nil {
		t.Fatal(e)
	}
	a, _, e = s.Allocation(ctx, id.InstanceID(), operation)
	if e != nil {
		t.Fatal(e)
	}
	return a
}
func TestAllocationPermanentAssignmentAndInterruptedReplay(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	a := allocationFixture(t, s, id, "customer-a", "issuance-a", 2)
	text, e := a.Address()
	if e != nil || text == "" {
		t.Fatal(e)
	}
	req := AllocationRequest{ID: "another-request", Alias: "deposits", Customer: "customer-a", NodeID: "owned-node", Policy: StandardPQ}
	b, new, e := s.ReserveAllocation(ctx, id.InstanceID(), req, "another-label")
	if e != nil || new || b.ID() != a.ID() {
		t.Fatal("same customer lost permanent assignment", e)
	}
	req.ID = "interrupted"
	req.Customer = "customer-b"
	_, new, e = s.ReserveAllocation(ctx, id.InstanceID(), req, "original-label")
	if e != nil || !new {
		t.Fatal(e)
	}
	b, new, e = s.ReserveAllocation(ctx, id.InstanceID(), req, "original-label")
	if e != nil || new || b.State() != "RESERVED" {
		t.Fatal("replay must not issue", e)
	}
	if _, e = b.Address(); e == nil {
		t.Fatal("unready address released")
	}
	req.Policy = MercaWeave
	if _, _, e = s.ReserveAllocation(ctx, id.InstanceID(), req, "original-label"); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("request identity changed", e)
	}
}
func TestAllocationPoolClaimCompetesWithoutReassignment(t *testing.T) {
	s, id := storeFixture(t)
	pool := allocationFixture(t, s, id, "", "pool-address", 3)
	if _, e := pool.Address(); e == nil {
		t.Fatal("unassigned pool address exposed")
	}
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for i := range 8 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _, e := s.ReserveAllocation(context.Background(), id.InstanceID(), AllocationRequest{ID: fmt.Sprintf("assign-%d", i), Alias: "deposits", Customer: fmt.Sprintf("customer-%d", i), NodeID: "owned-node", Policy: MercaWeave, UsePreallocated: true}, "unused")
			results <- e
		}(i)
	}
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		} else if !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
			t.Fatal(e)
		}
	}
	if success != 1 {
		t.Fatal("pool reassigned", success)
	}
}
func TestDepositOutputIdentityReorganizationAndReplay(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	a := allocationFixture(t, s, id, "customer", "issue", 2)
	for _, c := range []string{"ledger-a", "ledger-b"} {
		if e := s.SubscribeAccounting(ctx, id.InstanceID(), c); e != nil {
			t.Fatal(e)
		}
	}
	count, active := int64(24), true
	amount, _ := amounts.New(9007199254740993)
	d := Deposit{TxID: strings.Repeat("1", 64), Amount: amount, Observation: DepositObservation{Status: "CONFIRMED", Confirmations: &count, ActiveChain: &active, BlockHash: strings.Repeat("2", 64)}}
	for vout := range 2 {
		d.Vout = uint32(vout)
		for range 3 {
			if e := s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", a.ID(), d); e != nil {
				t.Fatal(e)
			}
		}
	}
	rows, e := s.Deposits(ctx, id.InstanceID(), "deposits", d.TxID)
	if e != nil || len(rows) != 2 || rows[0].Amount.Units() != 9007199254740993 {
		t.Fatal("identity or exact accounting", e)
	}
	before, e := s.AccountingEvents(ctx, id.InstanceID(), "ledger-a", 100)
	if e != nil || len(before) != 2 || before[0].Replay {
		t.Fatal(e)
	}
	again, e := s.AccountingEvents(ctx, id.InstanceID(), "ledger-a", 100)
	if e != nil || len(again) != 2 || !again[0].Replay || again[0].ID != before[0].ID {
		t.Fatal("retry identity lost", e)
	}
	other, e := s.AccountingEvents(ctx, id.InstanceID(), "ledger-b", 1)
	if e != nil || len(other) != 1 || other[0].ID != before[0].ID {
		t.Fatal("independent consumers", e)
	}
	if e = s.AcknowledgeAccounting(ctx, id.InstanceID(), "ledger-a", before[0].ID); e != nil {
		t.Fatal(e)
	}
	if e = s.AcknowledgeAccounting(ctx, id.InstanceID(), "ledger-a", before[0].ID); e != nil {
		t.Fatal("idempotent ack", e)
	}
	d.Vout = 0
	changed, _ := amounts.New(amount.Units() + 1)
	original := d.Amount
	d.Amount = changed
	if e = s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", a.ID(), d); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("immutable deposit changed", e)
	}
	d.Amount = original
	count = -1
	active = false
	d.Observation.Status = "CONFLICTED"
	if e = s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", a.ID(), d); e != nil {
		t.Fatal(e)
	}
	rows, e = s.Deposits(ctx, id.InstanceID(), "deposits", d.TxID)
	if e != nil || len(rows) != 2 || rows[0].Observation.Status != "CONFLICTED" {
		t.Fatal("reorganization lost ownership", e)
	}
}
func TestSettlementDefaultTiersCoinbaseAndDurableQueue(t *testing.T) {
	p := ConfirmationPolicy{}
	a, _ := amounts.New(100)
	count, active := int64(23), true
	o := DepositObservation{Status: "CONFIRMED", Confirmations: &count, ActiveChain: &active}
	r, e := p.Evaluate(a, o, false, true)
	if e != nil || r.Eligible || r.RequiredConfirmations != 24 {
		t.Fatal(e)
	}
	count = 24
	r, e = p.Evaluate(a, o, false, true)
	if e != nil || !r.Eligible {
		t.Fatal(e)
	}
	count = 100
	r, e = p.Evaluate(a, o, true, true)
	if e != nil || r.Eligible || !r.ConsensusCandidateEligible || r.NormalWalletEligible {
		t.Fatal(e)
	}
	count = 101
	r, e = p.Evaluate(a, o, true, true)
	if e != nil || !r.Eligible || !r.NormalWalletEligible {
		t.Fatal(e)
	}
	s, id := storeFixture(t)
	ctx := context.Background()
	allocation := allocationFixture(t, s, id, "customer", "queue-issue", 3)
	tip := strings.Repeat("a", 64)
	count = 24
	if e = s.BindMonitor(ctx, id.InstanceID(), "deposits", map[string]any{"source": "owned"}); e != nil {
		t.Fatal(e)
	}
	if e = s.UpdateMonitor(ctx, id.InstanceID(), "deposits", MonitorState{Status: "READY", Tip: tip}); e != nil {
		t.Fatal(e)
	}
	if e = s.BindSettlementPolicy(ctx, id.InstanceID(), "deposits", p); e != nil {
		t.Fatal(e)
	}
	if e = s.BeginSettlementWork(ctx, id.InstanceID(), "deposits"); e != nil {
		t.Fatal(e)
	}
	for i := range 3 {
		d := Deposit{TxID: fmt.Sprintf("%064x", i+1), Amount: a, Observation: o}
		if e = s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", allocation.ID(), d); e != nil {
			t.Fatal(e)
		}
	}
	w, e := s.AdvanceSettlementWork(ctx, id.InstanceID(), "deposits", tip, 2, p)
	if e != nil || w.Complete || w.Processed != 2 {
		t.Fatal(w, e)
	}
	first, found, e := s.Settlement(ctx, id.InstanceID(), "deposits", fmt.Sprintf("%064x", 1), 0)
	if e != nil || !found || first.Eligible() {
		t.Fatal("partial wallet eligibility exposed", e)
	}
	if e = s.UpdateMonitor(ctx, id.InstanceID(), "deposits", MonitorState{Status: "READY", Tip: tip}); e != nil {
		t.Fatal(e)
	}
	w, e = s.AdvanceSettlementWork(ctx, id.InstanceID(), "deposits", tip, 2, p)
	if e != nil || !w.Complete || w.Processed != 1 {
		t.Fatal(w, e)
	}
	first, _, e = s.Settlement(ctx, id.InstanceID(), "deposits", fmt.Sprintf("%064x", 1), 0)
	if e != nil || !first.Eligible() {
		t.Fatal("qualified eligible missing", e)
	}
	count = -1
	active = false
	o.Status = "CONFLICTED"
	if e = s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", allocation.ID(), Deposit{TxID: fmt.Sprintf("%064x", 1), Amount: a, Observation: o}); e != nil {
		t.Fatal(e)
	}
	first, _, e = s.Settlement(ctx, id.InstanceID(), "deposits", fmt.Sprintf("%064x", 1), 0)
	if e != nil || first.Eligible() {
		t.Fatal("queued reorganization did not hold prior eligible", e)
	}
}
func TestEventPressureRollsBackObservationAndPreservesWalletHold(t *testing.T) {
	policy, e := NewStoragePolicy(StorageOptions{MaximumPendingEvents: 1})
	if e != nil {
		t.Fatal(e)
	}
	s, id := storeFixture(t, policy)
	ctx := context.Background()
	a := allocationFixture(t, s, id, "customer", "pressure-issue", 2)
	amount, _ := amounts.New(1)
	count, active := int64(1), true
	d := Deposit{TxID: strings.Repeat("b", 64), Amount: amount, Observation: DepositObservation{Status: "CONFIRMED", Confirmations: &count, ActiveChain: &active}}
	if e = s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", a.ID(), d); e != nil {
		t.Fatal(e)
	}
	d.Vout = 1
	if e = s.RecognizeDeposit(ctx, id.InstanceID(), "deposits", a.ID(), d); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal(e)
	}
	rows, e := s.Deposits(ctx, id.InstanceID(), "deposits", d.TxID)
	if e != nil || len(rows) != 1 {
		t.Fatal("financial row committed without notification", e)
	}
	if e = s.BindMonitor(ctx, id.InstanceID(), "deposits", nil); e != nil {
		t.Fatal(e)
	}
	if e = s.SuspendSettlements(ctx, id.InstanceID(), "deposits"); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("pressure failure not retained", e)
	}
	m, e := s.Monitor(ctx, id.InstanceID(), "deposits")
	if e != nil || m.Status != "RECONCILIATION_REQUIRED" {
		t.Fatal("outbox failure lost durable hold", e)
	}
	w, e := s.SettlementWorkState(ctx, id.InstanceID(), "deposits")
	if e != nil || !w.NoticePending || w.Complete {
		t.Fatal(w, e)
	}
}
func TestConsumerCursorCorruptionFailsClosed(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	if e := s.SubscribeAccounting(ctx, id.InstanceID(), "ledger"); e != nil {
		t.Fatal(e)
	}
	if e := s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE ex_consumer_offsets SET digest=? WHERE instance=? AND consumer=?", strings.Repeat("0", 64), id.InstanceID(), "ledger")
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if _, e := s.AccountingEvents(ctx, id.InstanceID(), "ledger", 1); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("corrupted replay cursor accepted", e)
	}
}
