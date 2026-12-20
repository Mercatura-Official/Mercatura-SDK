// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func accountingControllers(t *testing.T, f *exchangeControllerFixture) (*DepositMonitor, *AccountingService) {
	t.Helper()
	ctx := context.Background()
	identity, e := DepositEventIdentity(ctx, f.registry, "hot", "deposit")
	if e != nil {
		t.Fatal(e)
	}
	eventStore, e := events.OpenStore(ctx, filepath.Join(f.root, "chain-events.sqlite"), identity, events.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { eventStore.Close() })
	monitor, e := NewDepositMonitor(ctx, f.registry, "hot", eventStore, DepositMonitorOptions{MaximumTransactions: 128})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { monitor.Close() })
	engine, e := NewSettlementEngine(ctx, monitor, ConfirmationPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	service, e := NewAccountingService(engine)
	if e != nil {
		t.Fatal(e)
	}
	return monitor, service
}
func drainAccounting(t *testing.T, service *AccountingService) ReconciliationReport {
	t.Helper()
	for i := range 32 {
		report, e := service.Reconcile(context.Background(), 128)
		if e != nil {
			t.Fatal("accounting step", i, e)
		}
		value, e := report.Record()
		if e != nil {
			t.Fatal(e)
		}
		if report.Ready() {
			return report
		}
		if value["status"] == "RECONCILIATION_REQUIRED" {
			t.Fatalf("unexpected fixture reconciliation hold: %v", value["reasons"])
		}
	}
	t.Fatal("owned small fixture failed to complete")
	return ReconciliationReport{}
}
func TestExchangeNormalizedMonitorAccountingAndExplicitCreditReorganizationHold(t *testing.T) {
	f := exchangeControllers(t)
	ctx := context.Background()
	allocated, e := f.allocator.Allocate(ctx, AllocateOptions{Request: AllocationRequest{ID: "deposit-address", Alias: "hot", Customer: "customer", Policy: StandardPQ}, BackupPath: filepath.Join(f.root, "deposit-recovery.sqlite"), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	address, e := addresses.Parse(allocated.address, f.exchange.Identity().Network())
	if e != nil {
		t.Fatal(e)
	}
	point, e := transactions.ParseTransactionID(strings.Repeat("9", 64))
	if e != nil {
		t.Fatal(e)
	}
	input, e := transactions.NewInput(transactions.Outpoint{Transaction: point, Index: 0}, ^uint32(0), nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	first, _ := amounts.New(300)
	second, _ := amounts.New(200)
	recipient1, _ := transactions.NewRecipient(address, first)
	recipient2, _ := transactions.NewRecipient(address, second)
	transaction, e := transactions.Unsigned(f.exchange.Identity().Network(), []transactions.Input{input}, []transactions.Recipient{recipient1, recipient2}, 0)
	if e != nil {
		t.Fatal(e)
	}
	txid := transaction.ID().String()
	// Synthetic authoritative RPC observations exercise recognition and accounting;
	// no transaction is signed, broadcast, mined or represented as a live Core test.
	f.mu.Lock()
	f.transactions[txid] = map[string]any{"txid": txid, "hex": hex.EncodeToString(transaction.Raw()), "confirmations": 24, "blockhash": f.blockHash(155), "walletconflicts": []any{}}
	f.balance = 500
	f.mu.Unlock()
	_, service := accountingControllers(t, f)
	report := drainAccounting(t, service)
	value, e := report.Record()
	if e != nil || value["known_incoming_units"].(json.Number).String() != "500" {
		t.Fatal("exact source report", e)
	}
	deposits, e := f.store.Deposits(ctx, f.exchange.Identity().InstanceID(), "hot", txid)
	if e != nil || len(deposits) != 2 {
		t.Fatal("repeated destination outputs merged", e)
	}
	operations, e := f.store.FinancialOperations(ctx, f.exchange.Identity().InstanceID(), "hot")
	if e != nil || len(operations) != 0 {
		t.Fatal("monitor automatically credited funds", e)
	}
	if _, e = service.RequestCredit(ctx, txid, 0, "credit-denied", false); !errors.Is(e, sdk.AMBIGUOUS_BROADCAST) {
		t.Fatal("implicit ledger authorization", e)
	}
	credit, e := service.RequestCredit(ctx, txid, 0, "credit-original", true)
	if e != nil || credit.State() != "PENDING" {
		t.Fatal("explicit credit request", e)
	}
	alias, e := service.RequestCredit(ctx, txid, 0, "credit-alias", true)
	if e != nil || alias.ID() != credit.ID() {
		t.Fatal("deposit credit duplicate identity", e)
	}
	receipt, e := service.RecordCreditReceipt(ctx, "credit-alias", LedgerReceipt{ID: "ledger-receipt", Amount: first}, true)
	if e != nil || receipt.State() != "SETTLED" {
		t.Fatal("external receipt", e)
	}
	f.mu.Lock()
	f.transactions[txid]["confirmations"] = -1
	f.balance = 0
	f.mu.Unlock()
	var held ReconciliationReport
	for range 4 {
		held, e = service.Reconcile(ctx, 128)
		if e != nil {
			t.Fatal(e)
		}
		if m, _ := held.Record(); m["status"] == "RECONCILIATION_REQUIRED" {
			break
		}
	}
	if held.Ready() {
		t.Fatal("revoked settlement remained ready")
	}
	credit, found, e := f.store.FinancialOperation(ctx, f.exchange.Identity().InstanceID(), credit.ID())
	if e != nil || !found || credit.State() != "RECONCILIATION_REQUIRED" {
		t.Fatal("reorganization lost permanent credit hold", e)
	}
	saved, e := credit.Receipt()
	if e != nil || saved["receipt_id"] != "ledger-receipt" {
		t.Fatal("original executed ledger evidence lost", e)
	}
	if _, exists := saved["reversal"]; exists {
		t.Fatal("automatic reversal performed")
	}
	reversed, e := service.RecordCreditReversalReceipt(ctx, credit.ID(), LedgerReceipt{ID: "operator-reversal", Amount: first}, true)
	if e != nil || reversed.State() != "REVERSED" {
		t.Fatal(e)
	}
}
func TestActualLedgerReceiptSurvivesCancelledObservation(t *testing.T) {
	f := exchangeControllers(t)
	_, service := accountingControllers(t, f)
	ctx := context.Background()
	amount, _ := amounts.New(100)
	details := map[string]any{"genesis": f.exchange.Identity().Network().GenesisHash(), "txid": strings.Repeat("1", 64), "vout": 0, "units": 100}
	if _, e := f.store.RecordFinancialOperation(ctx, f.exchange.Identity().InstanceID(), "hot", "already-executed", "DEPOSIT_CREDIT", details, amounts.Amount{}); e != nil {
		t.Fatal(e)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	receipt, e := service.RecordCreditReceipt(cancelled, "already-executed", LedgerReceipt{ID: "external-effect", Amount: amount}, true)
	if e != nil || receipt.State() != "RECONCILIATION_REQUIRED" {
		t.Fatal("cancelled observation lost actual external effect", e)
	}
	again, e := service.RecordCreditReceipt(cancelled, "already-executed", LedgerReceipt{ID: "external-effect", Amount: amount}, true)
	if e != nil || again.ID() != receipt.ID() {
		t.Fatal("receipt replay changed external identity", e)
	}
	if _, e = service.RecordCreditReceipt(cancelled, "already-executed", LedgerReceipt{ID: "different-effect", Amount: amount}, true); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("external effect was replaced", e)
	}
}
