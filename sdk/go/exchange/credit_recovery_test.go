// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"testing"
)

func TestExplicitCreditReconciliationRetainsReceiptAndRequiresIndependentEvidence(t *testing.T) {
	w := withdrawalControllers(t)
	ctx := context.Background()
	a := w.service.accounting
	if _, e := a.RequestCredit(ctx, w.funding.ID().String(), 0, "original-credit", true); e != nil {
		t.Fatal(e)
	}
	units, _ := amounts.New(10000)
	receipt := LedgerReceipt{ID: "original-external-receipt", Amount: units}
	if _, e := a.RecordCreditReceipt(ctx, "original-credit", receipt, true); e != nil {
		t.Fatal(e)
	}
	w.f.mu.Lock()
	w.f.ready = false
	w.f.mu.Unlock()
	if _, e := a.Reconcile(ctx, 128); e == nil {
		t.Fatal("missing readiness permitted")
	}
	attest := []CreditReceiptAttestation{{OperationID: "original-credit", Receipt: receipt}}
	if _, e := a.ReconcileCreditReceipts(ctx, attest, true); e == nil {
		t.Fatal("cleared incomplete evidence")
	}
	w.f.mu.Lock()
	w.f.ready = true
	w.f.mu.Unlock()
	if _, e := a.ReconcileCreditReceipts(ctx, attest, false); !errors.Is(e, sdk.AMBIGUOUS_BROADCAST) {
		t.Fatal("implicit reconciliation", e)
	}
	forged := []CreditReceiptAttestation{{OperationID: "original-credit", Receipt: LedgerReceipt{ID: "replacement-receipt", Amount: units}}}
	if _, e := a.ReconcileCreditReceipts(ctx, forged, true); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("replaced external effect", e)
	}
	rows, e := a.ReconcileCreditReceipts(ctx, attest, true)
	if e != nil || len(rows) != 1 || rows[0].State() != "SETTLED" {
		t.Fatal("original explicit revalidation", e)
	}
	if _, e = a.ReconcileCreditReceipts(ctx, attest, true); e != nil {
		t.Fatal("idempotent operator review", e)
	}
	drainAccounting(t, a)
	stored, e := rows[0].Receipt()
	if e != nil || stored["receipt_id"] != receipt.ID {
		t.Fatal("receipt rewritten", e)
	}
	if w.sent != 0 || w.signed != 0 || w.funded != 0 {
		t.Fatal("reconciliation executed finance")
	}
}
