// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math/big"
)

// CreditReceiptAttestation reaffirms an original external receipt after operator
// review. It grants no new ledger effect and cannot replace the permanent receipt.
type CreditReceiptAttestation struct {
	OperationID string
	Receipt     LedgerReceipt
}

// ReconcileCreditReceipts explicitly revalidates up to128 original ledger effects
// against complete current ownership, settlement, Core history, source accounting,
// balances and journal evidence. It clears only those receipt holds. Other holds
// and execution barriers remain independent. No external ledger is called, and no
// credit, reversal or transaction is created. Interrupted batches are idempotent.
func (a *AccountingService) ReconcileCreditReceipts(ctx context.Context, attestations []CreditReceiptAttestation, authorize bool) ([]FinancialRecord, error) {
	if e := a.valid(); e != nil {
		return nil, e
	}
	ctx, release, e := a.registry.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if !authorize {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if len(attestations) < 1 || len(attestations) > 128 {
		return nil, invalid()
	}
	type attested struct{ id, receipt string }
	values := make([]attested, 0, len(attestations))
	seen := map[string]bool{}
	for _, v := range attestations {
		if identifiers(v.OperationID) != nil || seen[v.OperationID] {
			return nil, invalid()
		}
		seen[v.OperationID] = true
		record, e := v.Receipt.record()
		if e != nil {
			return nil, e
		}
		text, e := Canonical(record)
		if e != nil {
			return nil, e
		}
		values = append(values, attested{v.OperationID, text})
	}
	work, e := a.engine.Advance(ctx, 128)
	if e != nil {
		return nil, e
	}
	if !work.Complete {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e = a.store.BeginSourceReconciliation(ctx, a.instance, a.alias); e != nil {
		return nil, e
	}
	var source SourceReconciliationState
	for range 3 {
		source, e = a.store.AdvanceSourceReconciliation(ctx, a.instance, a.alias, 128)
		if e != nil {
			return nil, e
		}
		if source.LocalComplete {
			break
		}
	}
	if !source.LocalComplete {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	audit, e := a.store.AdvanceCoreAudit(ctx, a.instance, a.alias, 128)
	if e != nil {
		return nil, e
	}
	if !audit.Complete || audit.Missing != 0 || audit.Unknown != 0 || audit.Unexpected != 0 {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	tip, _, wallet, e := a.monitor.accounting(ctx)
	if e != nil {
		return nil, e
	}
	balances, e := wallet.Balances(ctx)
	if e != nil {
		return nil, e
	}
	if !balances.Available || balances.Trusted == nil || balances.UnconfirmedPending == nil || balances.Immature == nil {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	actual := new(big.Int).Add(big.NewInt(balances.Trusted.Units()), big.NewInt(balances.UnconfirmedPending.Units()))
	actual.Add(actual, big.NewInt(balances.Immature.Units()))
	totals, e := parseTotals(source.Totals, false)
	if e != nil {
		return nil, e
	}
	expected := new(big.Int).Sub(totals["incoming"], totals["outgoing"])
	if actual.Cmp(expected) != 0 {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	info, e := wallet.Info(ctx)
	if e != nil {
		return nil, e
	}
	count, e := number(info.AdditionalFields()["txcount"])
	if e != nil {
		return nil, e
	}
	history, e := a.store.HistoryState(ctx, a.instance, a.alias)
	if e != nil {
		return nil, e
	}
	unresolved, e := a.registry.journal.HasUnresolved(ctx)
	if e != nil {
		return nil, e
	}
	if unresolved {
		return nil, financial(sdk.RECONCILIATION_REQUIRED)
	}
	current, e := callHash(ctx, a.monitor.client, "getbestblockhash", nil)
	if e != nil {
		return nil, e
	}
	if current != tip {
		return nil, financial(sdk.REORGANIZATION_DETECTED)
	}
	proof := map[string]any{"alias": a.alias, "tip": tip, "native_core_txcount": count, "actual_wallet_units": aggregateWire(actual), "expected_wallet_units": aggregateWire(expected), "difference_units": int64(0)}
	encodedProof, e := Canonical(proof)
	if e != nil {
		return nil, e
	}
	proof, e = asMap(encodedProof)
	if e != nil {
		return nil, e
	}
	out := make([]FinancialRecord, 0, len(values))
	e = a.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := verifyAccountingSnapshot(tx, a.instance, a.alias, proof, AccountingEvidence{source.Revision, history.Revision}); e != nil {
			return e
		}
		claimed := map[string]bool{}
		for _, v := range values {
			operation, e := creditAlias(tx, a.instance, v.id)
			if e != nil {
				return e
			}
			if claimed[operation] {
				return invalid()
			}
			claimed[operation] = true
			row, found, e := financialRow(tx, a.instance, operation)
			if e != nil {
				return e
			}
			if !found || row.alias != a.alias || row.kind != "DEPOSIT_CREDIT" || row.receipt == "" || row.state == "REVERSED" {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			original, e := row.Receipt()
			if e != nil {
				return e
			}
			originalText, e := Canonical(original)
			if e != nil {
				return e
			}
			if originalText != v.receipt {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			details, e := row.Details()
			if e != nil {
				return e
			}
			vout, e := number(details["vout"])
			if e != nil {
				return e
			}
			settled, e := one(tx, "SELECT evaluation FROM ex_settlements WHERE instance=? AND genesis=? AND txid=? AND vout=?", a.instance, details["genesis"], details["txid"], vout)
			if e != nil {
				return e
			}
			if len(settled) != 1 {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			evaluation, e := asMap(settled[0])
			if e != nil {
				return e
			}
			if evaluation["eligible"] != true {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			if _, e = tx.Exec("UPDATE ex_financial_ops SET state='SETTLED' WHERE instance=? AND id=?", a.instance, operation); e != nil {
				return e
			}
			if e = releaseFinancialEpoch(tx, a.instance, operation); e != nil {
				return e
			}
			record, _, e := financialRow(tx, a.instance, operation)
			if e != nil {
				return e
			}
			out = append(out, record)
		}
		return nil
	})
	return out, e
}
