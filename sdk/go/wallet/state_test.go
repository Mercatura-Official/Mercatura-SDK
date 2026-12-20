// SPDX-License-Identifier: MIT
package wallet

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
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func stateFixture(t *testing.T) (*Database, *StateStore, AddressRecord) {
	t.Helper()
	d := databaseFixture(t, WatchOnly)
	identity, _ := d.Identity()
	address, e := addresses.New(identity.Network(), 2, make([]byte, 32))
	if e != nil {
		t.Fatal(e)
	}
	r, e := d.RegisterAddress(context.Background(), "owned-address", address, AddressRegistration{Origin: WatchOnlyOrigin})
	if e != nil {
		t.Fatal(e)
	}
	s, e := NewStateStore(d)
	if e != nil {
		t.Fatal(e)
	}
	return d, s, r
}
func TestObservedOutputPermanentIdentityOptimisticVersionAndBucket(t *testing.T) {
	d, s, address := stateFixture(t)
	ctx := context.Background()
	txid, _ := id.ParseTransactionID(strings.Repeat("12", 32))
	point := id.Outpoint{Transaction: txid, Index: 7}
	amount, _ := amounts.New(123)
	height := int64(1)
	block, _ := id.ParseBlockHash(strings.Repeat("23", 32))
	if e := d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE wallet_sync SET height=100,block_hash=?", block.String())
		return e
	}); e != nil {
		t.Fatal(e)
	}
	observed, e := NewOutputObservation(point, amount, address.Sequence, OutputConfirmed, &height, &block, true, nil)
	if e != nil {
		t.Fatal(e)
	}
	height = 900
	block = id.BlockHash{} // Caller mutations cannot alter the observation.
	r, e := s.ObserveOutput(ctx, observed, nil)
	if e != nil || r.Version != 0 || *r.Observation.Height() != 1 {
		t.Fatal(r, e)
	}
	repeat, e := s.ObserveOutput(ctx, observed, nil)
	if e != nil || repeat.Sequence != r.Sequence || repeat.Version != 0 {
		t.Fatal(repeat, e)
	}
	e = d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		values, _, e := balanceTotals(tx)
		if e == nil && (values[2].Int64() != 123 || values[0].Sign() != 0) {
			return fmt.Errorf("100 confirmations prematurely mature: %v", values)
		}
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := tx.Exec("UPDATE wallet_sync SET height=101"); e != nil {
			return e
		}
		return refreshOutputBucket(tx, r.Sequence)
	}); e != nil {
		t.Fatal(e)
	}
	e = d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		values, _, e := balanceTotals(tx)
		if e == nil && (values[0].Int64() != 123 || values[2].Sign() != 0) {
			return fmt.Errorf("101 confirmation maturity: %v", values)
		}
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	amount2, _ := amounts.New(124)
	changed, _ := NewOutputObservation(point, amount2, address.Sequence, OutputConfirmed, observed.Height(), observed.BlockHash(), true, nil)
	if _, e = s.ObserveOutput(ctx, changed, &r.Version); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("rewritten immutable amount", e)
	}
	spender, _ := id.ParseTransactionID(strings.Repeat("34", 32))
	spent, _ := NewOutputObservation(point, amount, address.Sequence, OutputSpent, observed.Height(), observed.BlockHash(), true, &spender)
	if _, e = s.ObserveOutput(ctx, spent, nil); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("missing expected version", e)
	}
	next, e := s.ObserveOutput(ctx, spent, &r.Version)
	if e != nil || next.Version != 1 {
		t.Fatal(next, e)
	}
	if _, e = s.ObserveOutput(ctx, observed, &r.Version); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("stale version", e)
	}
	page, e := s.OutputPage(ctx, 0, 1, OutputSpent)
	if e != nil || len(page) != 1 || page[0].Sequence != r.Sequence {
		t.Fatal(page, e)
	}
	end, e := s.OutputPage(ctx, r.Sequence, 1, "")
	if e != nil || len(end) != 0 {
		t.Fatal(end, e)
	}
	audits, e := s.AuditPage(ctx, 0, 128)
	if e != nil || len(audits) != 2 {
		t.Fatal("idempotent observations appended audits", len(audits), e)
	}
}
func TestExactWalletLedgerAboveIndividualMoneyBoundAndCorruption(t *testing.T) {
	d, s, address := stateFixture(t)
	ctx := context.Background()
	amount, _ := amounts.New(amounts.MaxMoney)
	for i := 0; i < 12; i++ {
		txid, _ := id.ParseTransactionID(fmt.Sprintf("%064x", i+1))
		v, _ := NewOutputObservation(id.Outpoint{Transaction: txid}, amount, address.Sequence, OutputUnconfirmed, nil, nil, false, nil)
		if _, e := s.ObserveOutput(ctx, v, nil); e != nil {
			t.Fatal(e)
		}
	}
	if e := d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		values, _, e := balanceTotals(tx)
		if e == nil && values[1].String() != "11999999999999999988" {
			return fmt.Errorf("aggregate truncated: %v", values[1])
		}
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if e := d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE wallet_balance_totals SET confirmed='01'")
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if e := d.atomic(ctx, false, func(tx *sqlite.Tx) error { _, _, e := balanceTotals(tx); return e }); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
		t.Fatal("noncanonical accounting", e)
	}
}
func TestOperationIntentIdempotencyCopiesAndConcurrentConflict(t *testing.T) {
	_, s, _ := stateFixture(t)
	ctx := context.Background()
	approval := map[string]any{"reason": "explicit application intent", "units": "9007199254740993"}
	first, e := s.RecordOperation(ctx, "permanent-operation", "PAYMENT", approval)
	if e != nil {
		t.Fatal(e)
	}
	approval["units"] = "0"
	decoded, e := first.Approval()
	if e != nil || decoded["units"] != "9007199254740993" {
		t.Fatal(decoded, e)
	}
	decoded["units"] = "1"
	again, _ := first.Approval()
	if again["units"] != "9007199254740993" {
		t.Fatal("mutable approval")
	}
	var wg sync.WaitGroup
	failures := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := s.RecordOperation(ctx, "permanent-operation", "PAYMENT", again)
			if e != nil || r.Sequence != first.Sequence || r.State != "APPROVED" {
				failures <- fmt.Errorf("idempotency: %v", e)
			}
		}()
	}
	wg.Wait()
	close(failures)
	for e := range failures {
		t.Error(e)
	}
	if _, e = s.RecordOperation(ctx, "permanent-operation", "PAYMENT", approval); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("conflicting approval", e)
	}
	ops, e := s.OperationPage(ctx, 0, 1)
	if e != nil || len(ops) != 1 || ops[0].Claim != "" {
		t.Fatal(ops, e)
	}
	audit, e := s.AuditPage(ctx, 0, 128)
	if e != nil || len(audit) != 1 {
		t.Fatal(len(audit), e)
	}
}
func TestApplicationCheckpointsCannotEstablishInternalReadiness(t *testing.T) {
	d, s, _ := stateFixture(t)
	ctx := context.Background()
	value := map[string]any{"done": true}
	if _, e := s.SaveCheckpoint(ctx, "__sdk6_recovery", value, nil, true); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("internal checkpoint write", e)
	}
	rev, e := s.SaveCheckpoint(ctx, "consumer-checkpoint", value, nil, true)
	if e != nil || rev != 0 {
		t.Fatal(rev, e)
	}
	if _, e = s.SaveCheckpoint(ctx, "consumer-checkpoint", value, nil, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal(e)
	}
	rev, e = s.SaveCheckpoint(ctx, "consumer-checkpoint", value, &rev, true)
	if e != nil || rev != 1 {
		t.Fatal(rev, e)
	}
	record, found, e := s.Checkpoint(ctx, "consumer-checkpoint")
	if e != nil || !found || record.Revision != 1 || !record.Complete {
		t.Fatal(record, found, e)
	}
	if e = d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT state FROM wallet_sync")
		if e == nil && row[0] == "READY" {
			return fmt.Errorf("application established readiness")
		}
		return e
	}); e != nil {
		t.Fatal(e)
	}
}
func TestHistoricalObservationPreservesUnknownAndImmutableOriginalEvidence(t *testing.T) {
	_, s, _ := stateFixture(t)
	ctx := context.Background()
	txid, _ := id.ParseTransactionID(strings.Repeat("45", 32))
	height := int64(6)
	block, _ := id.ParseBlockHash(strings.Repeat("56", 32))
	fee, _ := amounts.New(9)
	v := TransactionObservation{txid, OutputConfirmed, &height, &block, &fee}
	r, e := s.ObserveTransaction(ctx, v, nil)
	if e != nil {
		t.Fatal(e)
	}
	v.State = OutputUnknown
	v.Height = nil
	v.BlockHash = nil
	if _, e = s.ObserveTransaction(ctx, v, nil); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal(e)
	}
	next, e := s.ObserveTransaction(ctx, v, &r.Version)
	if e != nil || next.Version != 1 {
		t.Fatal(next, e)
	}
	page, e := s.HistoryPage(ctx, 0, 1)
	if e != nil || len(page) != 1 || page[0].Observation.State != OutputUnknown || page[0].Observation.Fee.Units() != 9 {
		t.Fatal(page, e)
	}
	if _, found, e := s.SignedEvidence(ctx, "unknown-operation"); e != nil || found {
		t.Fatal("invented signed evidence", found, e)
	}
}
