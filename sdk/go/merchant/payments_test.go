// SPDX-License-Identifier: MIT
package merchant

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"math"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

type fixtureSource struct {
	mu           sync.Mutex
	binding      WalletBinding
	key          string
	snapshot     ReceiptSourceSnapshot
	records      map[id.Outpoint]ReceiptObservation
	log          []receiptEvent
	changeOnRead bool
}

func (s *fixtureSource) Network() network.Parameters       { return s.binding.network }
func (s *fixtureSource) WalletID() string                  { return s.binding.wallet }
func (s *fixtureSource) SourceIdentity() string            { return s.binding.source }
func (s *fixtureSource) Key() string                       { return s.key }
func (s *fixtureSource) Advance(ctx context.Context) error { return cancelled(ctx) }
func (s *fixtureSource) Snapshot(ctx context.Context) (ReceiptSourceSnapshot, error) {
	if e := cancelled(ctx); e != nil {
		return ReceiptSourceSnapshot{}, e
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.changeOnRead {
		s.snapshot.Revision++
	}
	return s.snapshot, nil
}
func (s *fixtureSource) Outpoint(ctx context.Context, p id.Outpoint, snapshot ReceiptSourceSnapshot) (*ReceiptObservation, error) {
	if e := cancelled(ctx); e != nil {
		return nil, e
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[p]
	if !ok {
		return nil, nil
	}
	record.Script = bytes.Clone(record.Script)
	record.Tip = snapshot.Tip
	if record.Status == "CONFIRMED" {
		if record.Height == nil || *record.Height > snapshot.Height {
			return nil, financial(sdk.RECONCILIATION_REQUIRED)
		}
		height := *record.Height
		count := snapshot.Height - height + 1
		yes := true
		record.Height = &height
		record.Confirmations = &count
		record.ActiveChain = &yes
	}
	return &record, nil
}
func (s *fixtureSource) events(ctx context.Context, after int64, proof string, limit int) ([]receiptEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if after < 0 || after > int64(len(s.log)) {
		return nil, invalid()
	}
	if after > 0 && s.log[after-1].proof != proof {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	end := min(after+int64(limit), int64(len(s.log)))
	return append([]receiptEvent{}, s.log[after:end]...), nil
}
func (s *fixtureSource) eventObservation(ctx context.Context, event receiptEvent, snapshot ReceiptSourceSnapshot) (*ReceiptObservation, error) {
	point, found, e := eventPoint(event)
	if e != nil || !found {
		return nil, e
	}
	return s.Outpoint(ctx, point, snapshot)
}
func (s *fixtureSource) acknowledge(tx *sqlite.Tx, event receiptEvent) error { return nil }
func (s *fixtureSource) invoicePage(ctx context.Context, evidence map[string]any, after any, limit int, snapshot ReceiptSourceSnapshot, script []byte) ([]receiptPageRow, error) {
	s.mu.Lock()
	keys := []id.Outpoint{}
	for point, record := range s.records {
		if bytes.Equal(record.Script, script) {
			keys = append(keys, point)
		}
	}
	s.mu.Unlock()
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
	lower := int64(0)
	if after != nil {
		var e error
		lower, e = integer(after)
		if e != nil {
			return nil, e
		}
	}
	rows := []receiptPageRow{}
	for i := int(lower); i < len(keys) && len(rows) < limit; i++ {
		record, e := s.Outpoint(ctx, keys[i], snapshot)
		if e != nil {
			return nil, e
		}
		rows = append(rows, receiptPageRow{int64(i + 1), record})
	}
	return rows, nil
}
func (s *fixtureSource) put(t *testing.T, record ReceiptObservation) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	record.Tip = s.snapshot.Tip
	if e := record.validate(); e != nil {
		t.Fatal(e)
	}
	s.records[record.Outpoint] = record
	sequence := int64(len(s.log) + 1)
	s.log = append(s.log, receiptEvent{sequence, fmt.Sprintf("%064x", sequence), "OUTPUT_OBSERVED", map[string]any{"txid": record.Outpoint.Transaction.String(), "vout": int64(record.Outpoint.Index)}})
	s.snapshot.Revision++
	s.snapshot.HighWater = sequence
}
func (s *fixtureSource) tip(height int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot.Height = height
	s.snapshot.Tip = fmt.Sprintf("%064x", height)
	s.snapshot.Revision++
}
func paymentsFixture(t *testing.T, policy exchange.StoragePolicy) (*Store, *InvoiceService, *fixtureSource, *PaymentMonitor, *SettlementEngine, *PaymentHandling) {
	t.Helper()
	s, service, issuer, _ := invoiceFixture(t, policy)
	key, e := recordHash([]any{s.identity.Network().GenesisHash(), "NATIVE_WALLET_AUDIT", issuer.binding.wallet})
	if e != nil {
		t.Fatal(e)
	}
	source := &fixtureSource{binding: issuer.binding, key: key, snapshot: ReceiptSourceSnapshot{Ready: true, Height: 105, Tip: fmt.Sprintf("%064x", 105)}, records: map[id.Outpoint]ReceiptObservation{}}
	monitor, e := NewPaymentMonitor(context.Background(), s, "merchant-a", source)
	if e != nil {
		t.Fatal(e)
	}
	engine, e := NewSettlementEngine(monitor)
	if e != nil {
		t.Fatal(e)
	}
	handling, e := NewPaymentHandling(engine)
	if e != nil {
		t.Fatal(e)
	}
	return s, service, source, monitor, engine, handling
}
func paymentRecord(t *testing.T, invoice Invoice, n int, units int64, confirmed bool) ReceiptObservation {
	t.Helper()
	tx, _ := id.ParseTransactionID(fmt.Sprintf("%064x", n))
	count := int64(0)
	active := false
	record := ReceiptObservation{Outpoint: id.Outpoint{Transaction: tx}, Amount: testAmount(t, units), Script: invoice.address.ScriptPubKey(), Status: "UNCONFIRMED", Confirmations: &count, ActiveChain: &active, Tip: fmt.Sprintf("%064x", 105)}
	if confirmed {
		height := int64(100)
		count = 6
		active = true
		record.Status = "CONFIRMED"
		record.Height = &height
		record.BlockHash = strings.Repeat("a", 64)
	}
	return record
}
func drain(t *testing.T, step func(context.Context, int) (Progress, error), maximum int) {
	t.Helper()
	for n := 0; n < 100; n++ {
		progress, e := step(context.Background(), maximum)
		if e != nil {
			t.Fatal("bounded step", n, e)
		}
		if progress.Complete {
			return
		}
	}
	t.Fatal("bounded work failed to complete")
}

func TestMerchantPartialExcessSixConfirmationSettlementAndReplay(t *testing.T) {
	_, service, source, monitor, engine, handling := paymentsFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	invoice, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "payments", OrderReference: "payments", Amount: testAmount(t, 100), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	first := paymentRecord(t, invoice, 1, 40, false)
	source.put(t, first)
	drain(t, handling.Step, 1)
	funding, e := handling.Snapshot(ctx, "payments", nil)
	if e != nil || !funding.SourceCurrent || funding.Funding != "PARTIAL" || *funding.CurrentActive != "40" || *funding.CurrentSettled != "0" {
		t.Fatal("partial payment", funding, e)
	}
	second := paymentRecord(t, invoice, 2, 70, true)
	source.put(t, second)
	drain(t, handling.Step, 1)
	funding, e = handling.Snapshot(ctx, "payments", nil)
	if e != nil || funding.Funding != "EXCESS" || *funding.CurrentActive != "110" || *funding.CurrentSettled != "70" || !contains(funding.ReviewReasons, "EXCESS_REQUIRES_REVIEW") {
		t.Fatal("excess", funding, e)
	}
	remaining, _ := funding.RemainingRequested()
	excess, _ := funding.Excess()
	if *remaining != "0" || *excess != "10" {
		t.Fatal("exact obligation")
	}
	totals, e := engine.Totals(ctx, "payments")
	if e != nil || totals.KnownObserved != "110" || totals.SDKAccounted != "110" || totals.Settled == nil || *totals.Settled != "70" {
		t.Fatal("totals", totals, e)
	}
	reader, e := NewPaymentReader(ctx, service.store, "merchant-a")
	if e != nil {
		t.Fatal(e)
	}
	readOnly, e := reader.Totals(ctx, "payments")
	if e != nil || readOnly.CurrentConfirmed != nil || readOnly.Settled != nil || readOnly.SourceCurrent {
		t.Fatal("public historical reader invented freshness", e)
	}
	records, e := reader.Payments(ctx, "payments", 0, 1)
	if e != nil || len(records) != 1 {
		t.Fatal(e)
	}
	after, _ := number(records[0]["sequence"])
	page, e := reader.Payments(ctx, "payments", after, 1)
	if e != nil || len(page) != 1 {
		t.Fatal("bounded receipt page", e)
	}
	reopened, e := NewPaymentMonitor(ctx, service.store, "merchant-a", source)
	if e != nil {
		t.Fatal(e)
	}
	drain(t, reopened.Step, 1)
	afterReplay, e := reopened.Totals(ctx, "payments")
	if e != nil || afterReplay.KnownObserved != "110" {
		t.Fatal("duplicate permanent receipt", e)
	}
	source.tip(104)
	drain(t, engine.Step, 1)
	settlement, e := engine.Settlement(ctx, "payments")
	if e != nil || !settlement.Current || settlement.KnownEligible != "0" {
		t.Fatal("height decrease did not revoke", settlement, e)
	}
	source.tip(105)
	drain(t, engine.Step, 1)
	settlement, e = engine.Settlement(ctx, "payments")
	if e != nil || settlement.KnownEligible != "70" {
		t.Fatal("restored eligibility", e)
	}
	_ = monitor
}

func TestMerchantUnknownReceiptsPreserveOriginalObligationsAndHolds(t *testing.T) {
	_, service, source, monitor, engine, handling := paymentsFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	invoice, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "unknown", OrderReference: "unknown", Amount: testAmount(t, 100), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	record := paymentRecord(t, invoice, 3, 100, true)
	source.put(t, record)
	drain(t, handling.Step, 2)
	record.Status = "UNKNOWN"
	record.Height = nil
	record.BlockHash = ""
	record.Confirmations = nil
	record.ActiveChain = nil
	source.put(t, record)
	for n := 0; n < 6; n++ {
		if _, e = monitor.Step(ctx, 2); e != nil {
			t.Fatal(e)
		}
	}
	totals, e := monitor.Totals(ctx, "unknown")
	if e != nil || totals.KnownObserved != "100" || totals.SDKAccounted != "100" || totals.UnknownReceipts != 1 || totals.CurrentConfirmed != nil || totals.SourceCurrent {
		t.Fatal("unknown lost evidence", totals, e)
	}
	settlement, e := engine.Settlement(ctx, "unknown")
	if e != nil || settlement.Current || settlement.CurrentEligible != nil || settlement.KnownEligible != "100" {
		t.Fatal("unknown invented failure/readiness", settlement, e)
	}
	funding, e := handling.Snapshot(ctx, "unknown", nil)
	if e != nil || funding.SourceCurrent || funding.Funding != "UNKNOWN" || funding.KnownActive != "100" {
		t.Fatal("unknown activity", funding, e)
	}
	original, found, e := service.Get(ctx, "unknown")
	if e != nil || !found || original.amount.Units() != 100 {
		t.Fatal("obligation lost", e)
	}
	record = paymentRecord(t, invoice, 3, 100, false)
	record.Status = "CONFLICTED"
	count := int64(-1)
	record.Confirmations = &count
	source.put(t, record)
	drain(t, handling.Step, 2)
	funding, e = handling.Snapshot(ctx, "unknown", nil)
	if e != nil || funding.Funding != "UNPAID" || funding.EverObserved != "100" || funding.KnownActive != "0" || !contains(funding.ReviewReasons, "REORGANIZED_RECEIPT_HISTORY") {
		t.Fatal("conflict permanence", funding, e)
	}
	if _, e = service.Cancel(ctx, "unknown", true); e == nil {
		t.Fatal("cancellation after receipt")
	}
}

func TestMerchantLateDiscoveryAndExplicitAcceptNeverAuthorizeRefund(t *testing.T) {
	_, service, source, _, _, handling := paymentsFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	past := time.Now().Unix() - 2000
	for _, accept := range []bool{false, true} {
		name := fmt.Sprintf("late-%t", accept)
		o := CreateInvoiceOptions{InvoiceID: name, OrderReference: name, Amount: testAmount(t, 50), CreatedAt: &past, Authorize: true}
		if accept {
			o.Handling = &HandlingPolicy{LatePayments: "ACCEPT", ExcessPayments: "ACCEPT"}
		}
		invoice, e := service.Create(ctx, o)
		if e != nil {
			t.Fatal(e)
		}
		record := paymentRecord(t, invoice, 10+int(issuerBool(accept)), 60, true)
		source.put(t, record)
		drain(t, handling.Step, 2)
		funding, e := handling.Snapshot(ctx, name, nil)
		if e != nil || funding.Funding != "EXCESS" || funding.Timing != "LATE_DISCOVERY" || !funding.Expired {
			t.Fatal(funding, e)
		}
		if contains(funding.ReviewReasons, "LATE_DISCOVERY_REQUIRES_REVIEW") == accept {
			t.Fatal("late policy")
		}
		wire, e := funding.Record()
		if e != nil || wire["spending_authorized"] != false || wire["refund_authorized"] != false || wire["fulfillment_authorized"] != false {
			t.Fatal("implicit financial authority", e)
		}
		original, _, e := service.Get(ctx, name)
		if e != nil || original.state != Expired || original.amount.Units() != 50 {
			t.Fatal("late receipt replaced obligation", e)
		}
	}
}
func issuerBool(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func TestMerchantReceiptIdentityAndFreshnessMismatchFailClosed(t *testing.T) {
	_, service, source, monitor, _, _ := paymentsFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	invoice, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "identity", OrderReference: "identity", Amount: testAmount(t, 100), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	record := paymentRecord(t, invoice, 20, 100, true)
	source.put(t, record)
	drain(t, monitor.Step, 4)
	record.Amount = testAmount(t, 101)
	source.put(t, record)
	if _, e = monitor.Step(ctx, 4); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("output identity replacement", e)
	}
	totals, e := monitor.Totals(ctx, "identity")
	if e != nil || totals.SourceCurrent || totals.KnownObserved != "100" {
		t.Fatal("failed transaction/hold", e)
	}
	source.mu.Lock()
	source.records[record.Outpoint] = paymentRecord(t, invoice, 20, 100, true)
	source.changeOnRead = true
	source.mu.Unlock()
	if _, e = monitor.Step(ctx, 4); !errors.Is(e, sdk.RECONCILIATION_REQUIRED) {
		t.Fatal("racing snapshot", e)
	}
	source.mu.Lock()
	source.changeOnRead = false
	source.mu.Unlock()
	drain(t, monitor.Step, 4)
}

func TestMerchantAggregateAccountingAndCoinbasePolicy(t *testing.T) {
	_, service, source, _, engine, handling := paymentsFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	invoice, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "aggregate", OrderReference: "aggregate", Amount: testAmount(t, 1), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	for n := 1; n <= 12; n++ {
		record := paymentRecord(t, invoice, 100+n, 999999999999999999, true)
		source.put(t, record)
	}
	drain(t, handling.Step, 4)
	totals, e := engine.Totals(ctx, "aggregate")
	if e != nil || totals.SDKAccounted != "11999999999999999988" || totals.Settled == nil || *totals.Settled != totals.SDKAccounted {
		t.Fatal("aggregate overflow/truncation", totals, e)
	}
	coinbase, e := service.Create(ctx, CreateInvoiceOptions{InvoiceID: "coinbase", OrderReference: "coinbase", Amount: testAmount(t, 1), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	record := paymentRecord(t, coinbase, 200, 1, true)
	record.Coinbase = true
	height := int64(5)
	record.Height = &height
	source.put(t, record)
	source.tip(104)
	drain(t, engine.Step, 4)
	settlement, e := engine.Settlement(ctx, "coinbase")
	if e != nil || !settlement.Current || settlement.KnownEligible != "0" {
		t.Fatal("100 normal wallet maturity", e)
	}
	source.tip(105)
	drain(t, engine.Step, 4)
	settlement, e = engine.Settlement(ctx, "coinbase")
	if e != nil || settlement.KnownEligible != "1" {
		t.Fatal("101 normal wallet maturity", e)
	}
}

func TestMerchantReceiptSnapshotAndObservationBoundaries(t *testing.T) {
	for _, snapshot := range []ReceiptSourceSnapshot{{Ready: true, Height: -1, Tip: strings.Repeat("a", 64)}, {Ready: true, Height: math.MaxInt32 + 1, Tip: strings.Repeat("a", 64)}, {Ready: true, Height: 1}, {Height: -2}, {Revision: -1}} {
		if _, e := snapshot.Stamp(); e == nil {
			t.Fatal("bad snapshot")
		}
	}
	if _, e := (ReceiptSourceSnapshot{Height: -1}).Stamp(); e != nil {
		t.Fatal("initial unavailable snapshot", e)
	}
	var monitor PaymentMonitor
	var settlement SettlementEngine
	var handling PaymentHandling
	for n, f := range []func() error{func() error { _, e := monitor.Step(context.Background(), 1); return e }, func() error { _, e := settlement.Step(context.Background(), 1); return e }, func() error { _, e := handling.Step(context.Background(), 1); return e }} {
		if e := f(); e == nil {
			t.Fatal("zero accepted", n)
		}
	}
}
