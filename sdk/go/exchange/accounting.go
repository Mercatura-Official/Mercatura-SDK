// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"math/big"
	"time"
)

// ReconciliationReport is an immutable exact report, not a trading ledger. Large
// historical aggregates are decimal strings outside signed64, never binary floats.
type ReconciliationReport struct{ record string }

func (r ReconciliationReport) Record() (map[string]any, error) { return asMap(r.record) }
func (r ReconciliationReport) Ready() bool {
	m, e := r.Record()
	return e == nil && m["status"] == "READY"
}
func (r ReconciliationReport) JSON() []byte { return []byte(r.record) }
func (r ReconciliationReport) String() string {
	return "ExchangeReconciliationReport([CONTENTS REDACTED])"
}
func (r ReconciliationReport) GoString() string { return r.String() }

// AccountingService borrows the settlement/monitoring graph. It never invokes an
// external ledger or retries its effects. Zero is invalid and owns no resources.
type AccountingService struct {
	engine          *SettlementEngine
	monitor         *DepositMonitor
	registry        *WalletRegistry
	store           *Store
	instance, alias string
}

func NewAccountingService(engine *SettlementEngine) (*AccountingService, error) {
	if engine == nil || engine.monitor == nil {
		return nil, invalid()
	}
	m := engine.monitor
	if e := m.valid(); e != nil {
		return nil, e
	}
	return &AccountingService{engine, m, m.registry, m.store, m.instance, m.alias}, nil
}
func (a *AccountingService) valid() error {
	if a == nil || a.engine == nil || a.monitor == nil || a.registry == nil {
		return invalid()
	}
	return a.monitor.valid()
}
func aggregateWire(n *big.Int) any {
	if n.IsInt64() {
		return n.Int64()
	}
	return n.String()
}
func (a *AccountingService) report(ctx context.Context, value map[string]any, evidence *AccountingEvidence) (ReconciliationReport, error) {
	text, e := Canonical(value)
	if e != nil {
		return ReconciliationReport{}, e
	}
	if e = a.store.RecordAccountingReport(ctx, a.instance, a.alias, value, evidence); e != nil {
		return ReconciliationReport{}, e
	}
	return ReconciliationReport{text}, nil
}
func (a *AccountingService) Reconcile(ctx context.Context, maximumRows int) (out ReconciliationReport, err error) {
	if e := a.valid(); e != nil {
		return out, e
	}
	ctx, release, err := a.monitor.exchange.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if maximumRows < 1 || maximumRows > a.store.Policy().MaximumPageSize() {
		return out, invalid()
	}
	waiting := func(reason string) (ReconciliationReport, error) {
		return a.report(ctx, map[string]any{"schema_version": 2, "status": "RECONCILING", "alias": a.alias, "reasons": []string{reason}, "complete_trading_ledger": false}, nil)
	}
	defer func() {
		if err != nil {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, hold := a.report(cleanup, map[string]any{"schema_version": 2, "status": "RECONCILIATION_REQUIRED", "alias": a.alias, "reasons": []string{"accounting_evidence_unavailable"}}, nil)
			cancel()
			if hold != nil {
				err = errors.Join(err, hold)
			}
		}
	}()
	settlement, e := a.engine.Advance(ctx, maximumRows)
	if e != nil {
		return out, e
	}
	if !settlement.Complete {
		return waiting("settlement_work_pending")
	}
	status, e := a.store.Monitor(ctx, a.instance, a.alias)
	if e != nil {
		return out, e
	}
	if status.Status != "READY" {
		return waiting("history_reconciliation_pending")
	}
	if e = a.store.BeginSourceReconciliation(ctx, a.instance, a.alias); e != nil {
		return out, e
	}
	var local SourceReconciliationState
	for range 3 {
		local, e = a.store.AdvanceSourceReconciliation(ctx, a.instance, a.alias, maximumRows)
		if e != nil {
			return out, e
		}
		if local.LocalComplete {
			break
		}
	}
	if !local.LocalComplete {
		return waiting("source_reconciliation_pending")
	}
	audit, e := a.store.AdvanceCoreAudit(ctx, a.instance, a.alias, maximumRows)
	if e != nil {
		return out, e
	}
	if !audit.Complete {
		return waiting("core_identity_audit_pending")
	}
	_, wallet, client, close, e := a.registry.binding(ctx, a.alias)
	if e != nil {
		return out, e
	}
	defer close()
	balances, e := wallet.Balances(ctx)
	if e != nil {
		return out, e
	}
	if !balances.Available || balances.Confirmed == nil || balances.Trusted == nil || balances.UnconfirmedPending == nil || balances.Immature == nil {
		return out, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	actual := new(big.Int).Add(big.NewInt(balances.Trusted.Units()), big.NewInt(balances.UnconfirmedPending.Units()))
	actual.Add(actual, big.NewInt(balances.Immature.Units()))
	totals, e := parseTotals(local.Totals, false)
	if e != nil {
		return out, e
	}
	expected := new(big.Int).Sub(totals["incoming"], totals["outgoing"])
	difference := new(big.Int).Sub(actual, expected)
	reasons := []string{}
	if difference.Sign() != 0 {
		reasons = append(reasons, "balance_discrepancy")
	}
	for _, entry := range []struct {
		count  int64
		reason string
	}{{audit.Unexpected, "unexpected_transactions"}, {audit.Missing, "missing_transaction_evidence"}, {audit.Unknown, "unknown_transaction_status"}} {
		if entry.count != 0 {
			reasons = append(reasons, entry.reason)
		}
	}
	unresolved, e := a.registry.journal.HasUnresolved(ctx)
	if e != nil {
		return out, e
	}
	if unresolved {
		reasons = append(reasons, "journal_reconciliation_required")
	}
	hold, e := a.store.FinancialHoldExists(ctx, a.instance, a.alias)
	if e != nil {
		return out, e
	}
	if hold {
		reasons = append(reasons, "financial_reconciliation_required")
	}
	history, e := a.store.HistoryState(ctx, a.instance, a.alias)
	if e != nil {
		return out, e
	}
	info, e := callObject(ctx, client, "getwalletinfo", nil)
	if e != nil {
		return out, e
	}
	nativeCount, e := number(info["txcount"])
	if e != nil {
		return out, e
	}
	ready, e := a.store.HistoryReady(ctx, a.instance, a.alias, nativeCount)
	if e != nil {
		return out, e
	}
	if !ready {
		return waiting("wallet_history_changed")
	}
	tip, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return out, e
	}
	if tip != status.Tip {
		return out, financial(sdk.RECONCILIATION_REQUIRED)
	}
	state := "READY"
	if len(reasons) > 0 {
		state = "RECONCILIATION_REQUIRED"
	}
	report := map[string]any{"schema_version": 2, "status": state, "alias": a.alias, "genesis": a.monitor.exchange.Identity().Network().GenesisHash(), "tip": status.Tip, "confirmed_units": balances.Confirmed.Units(), "trusted_units": balances.Trusted.Units(), "unconfirmed_units": balances.UnconfirmedPending.Units(), "immature_units": balances.Immature.Units(), "actual_wallet_units": aggregateWire(actual), "known_incoming_units": aggregateWire(totals["incoming"]), "known_outgoing_and_fee_units": aggregateWire(totals["outgoing"]), "expected_wallet_units": aggregateWire(expected), "difference_units": aggregateWire(difference), "reasons": reasons, "unexpected_transactions": audit.Samples["unexpected"], "missing_transactions": audit.Samples["missing"], "unexpected_count": audit.Unexpected, "missing_count": audit.Missing, "transaction_list_limit": 128, "credit_requests": aggregateWire(totals["credits"]), "network_fee_units": aggregateWire(totals["withdrawal_fees"]), "internal_incoming_units": aggregateWire(totals["internal_incoming"]), "internal_outgoing_and_fee_units": aggregateWire(totals["internal_outgoing"]), "consolidation_network_fee_units": aggregateWire(totals["consolidation_fees"]), "treasury_network_fee_units": aggregateWire(totals["treasury_fees"]), "customer_charge_units": aggregateWire(totals["customer_charges"]), "customer_network_charge_instructions_units": aggregateWire(totals["customer_network"]), "external_charge_execution_proven": false, "complete_trading_ledger": false, "native_core_txcount": nativeCount, "opening_balance_policy": "zero; unexplained pre-existing funds require explicit operator reconciliation", "large_aggregate_encoding": "Exact decimal strings outside signed64; never floating point"}
	return a.report(ctx, report, &AccountingEvidence{SourceRevision: local.Revision, HistoryRevision: history.Revision})
}
func (a *AccountingService) RequireReady(ctx context.Context) (ReconciliationReport, error) {
	report, e := a.Reconcile(ctx, 128)
	if e != nil {
		return report, e
	}
	if !report.Ready() {
		return report, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return report, nil
}
func (a *AccountingService) RequestCredit(ctx context.Context, txid string, vout uint32, operation string, authorize bool) (FinancialRecord, error) {
	if e := a.valid(); e != nil {
		return FinancialRecord{}, e
	}
	ctx, release, e := a.monitor.exchange.lease(ctx)
	if e != nil {
		return FinancialRecord{}, e
	}
	defer release()
	if !authorize {
		return FinancialRecord{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(operation) != nil || vout > 100000 {
		return FinancialRecord{}, invalid()
	}
	if _, e = id.ParseTransactionID(txid); e != nil {
		return FinancialRecord{}, e
	}
	if _, e = a.RequireReady(ctx); e != nil {
		return FinancialRecord{}, e
	}
	deposits, e := a.store.Deposits(ctx, a.instance, a.alias, txid)
	if e != nil {
		return FinancialRecord{}, e
	}
	var deposit Deposit
	found := false
	for _, row := range deposits {
		if row.Vout == vout {
			deposit = row
			found = true
			break
		}
	}
	eligible, hasEligibility, e := a.store.Settlement(ctx, a.instance, a.alias, txid, vout)
	if e != nil {
		return FinancialRecord{}, e
	}
	if !found || !hasEligibility || !eligible.Eligible() {
		return FinancialRecord{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	allocation, hasOwner, e := a.store.Allocation(ctx, a.instance, deposit.AllocationID)
	if e != nil {
		return FinancialRecord{}, e
	}
	if !hasOwner || allocation.customer == "" {
		return FinancialRecord{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return a.store.CreditRequest(ctx, a.instance, a.alias, operation, deposit, map[string]any{"genesis": deposit.Genesis, "txid": txid, "vout": vout, "units": deposit.Amount.Units(), "customer": allocation.customer, "allocation": deposit.AllocationID})
}
func (a *AccountingService) RecordCreditReceipt(ctx context.Context, operation string, receipt LedgerReceipt, authorize bool) (FinancialRecord, error) {
	if e := a.valid(); e != nil {
		return FinancialRecord{}, e
	}
	ctx, release, e := a.monitor.exchange.lease(ctx)
	if e != nil {
		return FinancialRecord{}, e
	}
	defer release()
	if !authorize {
		return FinancialRecord{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(operation) != nil {
		return FinancialRecord{}, invalid()
	}
	if _, e = receipt.record(); e != nil {
		return FinancialRecord{}, e
	}
	ready := false
	if report, e := a.Reconcile(ctx, 128); e == nil {
		ready = report.Ready()
	}
	// The supplied receipt attests an already executed external effect. Preserve
	// it under a bounded cleanup context even when the observation is cancelled.
	persist, finish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finish()
	return a.store.FinancialReceipt(persist, a.instance, operation, receipt, ready)
}
func (a *AccountingService) RecordCreditReversalReceipt(ctx context.Context, operation string, receipt LedgerReceipt, authorize bool) (FinancialRecord, error) {
	if e := a.valid(); e != nil {
		return FinancialRecord{}, e
	}
	if !authorize {
		return FinancialRecord{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	ctx, release, e := a.monitor.exchange.lease(ctx)
	if e != nil {
		return FinancialRecord{}, e
	}
	defer release()
	if identifiers(operation) != nil {
		return FinancialRecord{}, invalid()
	}
	if _, e = receipt.record(); e != nil {
		return FinancialRecord{}, e
	}
	persist, finish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finish()
	return a.store.FinancialReversalReceipt(persist, a.instance, operation, receipt)
}
func (a *AccountingService) RegisterWithdrawal(ctx context.Context, operation, alias string, destination addresses.Address, amount, maximumFee, customerCharge amounts.Amount, authorize bool) (FinancialRecord, error) {
	if e := a.valid(); e != nil {
		return FinancialRecord{}, e
	}
	ctx, release, e := a.monitor.exchange.lease(ctx)
	if e != nil {
		return FinancialRecord{}, e
	}
	defer release()
	if !authorize {
		return FinancialRecord{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(operation, alias) != nil || !destination.Valid() || !destination.Network().Equal(a.monitor.exchange.Identity().Network()) || amount.Units() == 0 {
		return FinancialRecord{}, invalid()
	}
	if _, e = a.registry.Select(ctx, "hot", alias); e != nil {
		return FinancialRecord{}, e
	}
	details := map[string]any{"genesis": destination.Network().GenesisHash(), "node": a.monitor.exchange.NodeID(), "wallet_alias": alias, "destination": destination.String(), "script": hex.EncodeToString(destination.ScriptPubKey()), "units": amount.Units(), "maximum_network_fee": maximumFee.Units()}
	return a.store.RecordFinancialOperation(ctx, a.instance, alias, operation, "WITHDRAWAL", details, customerCharge)
}
