// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// FinancialRecord is immutable durable accounting evidence. No receipt proves
// chain finality or independently authorizes another financial operation.
type FinancialRecord struct {
	id, alias, kind, state, details, receipt, txid string
	fee, charge                                    amounts.Amount
}

func (r FinancialRecord) ID() string                       { return r.id }
func (r FinancialRecord) Alias() string                    { return r.alias }
func (r FinancialRecord) Kind() string                     { return r.kind }
func (r FinancialRecord) State() string                    { return r.state }
func (r FinancialRecord) TxID() string                     { return r.txid }
func (r FinancialRecord) NetworkFee() amounts.Amount       { return r.fee }
func (r FinancialRecord) CustomerCharge() amounts.Amount   { return r.charge }
func (r FinancialRecord) Details() (map[string]any, error) { return asMap(r.details) }
func (r FinancialRecord) Receipt() (map[string]any, error) {
	if r.receipt == "" {
		return nil, nil
	}
	return asMap(r.receipt)
}
func (r FinancialRecord) String() string   { return "ExchangeFinancialRecord([CONTENTS REDACTED])" }
func (r FinancialRecord) GoString() string { return r.String() }
func financialRow(tx *sqlite.Tx, instance, operation string) (out FinancialRecord, found bool, err error) {
	r, e := one(tx, "SELECT id,alias,kind,details,state,receipt,txid,network_fee,customer_charge,reconciliation_epoch FROM ex_financial_ops WHERE instance=? AND id=?", instance, operation)
	if e != nil || r == nil {
		return out, false, e
	}
	if len(r) != 10 {
		return out, false, invalid()
	}
	fields := make([]string, 7)
	for i := range 7 {
		if r[i] != nil {
			var ok bool
			fields[i], ok = r[i].(string)
			if !ok {
				return out, false, invalid()
			}
		}
	}
	out = FinancialRecord{id: fields[0], alias: fields[1], kind: fields[2], details: fields[3], state: fields[4], receipt: fields[5], txid: fields[6]}
	epoch, e := one(tx, "SELECT epoch FROM ex_wallet_financial_epochs WHERE instance=? AND alias=?", instance, out.alias)
	if e != nil {
		return out, false, e
	}
	if len(epoch) != 1 {
		return out, false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	current, ok := epoch[0].(int64)
	if !ok || current < 0 {
		return out, false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	prior, ok := r[9].(int64)
	if !ok || prior < 0 || prior > current {
		return out, false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if prior < current && (out.state == "PENDING" || out.state == "SETTLED") {
		out.state = "RECONCILIATION_REQUIRED"
	}
	for i, target := range []*amounts.Amount{&out.fee, &out.charge} {
		n, ok := r[7+i].(int64)
		if !ok {
			return out, false, invalid()
		}
		*target, e = amounts.New(n)
		if e != nil {
			return out, false, e
		}
	}
	if _, e = out.Details(); e != nil {
		return out, false, e
	}
	if _, e = out.Receipt(); e != nil {
		return out, false, e
	}
	return out, true, nil
}
func (s *Store) FinancialOperation(ctx context.Context, instance, operation string) (out FinancialRecord, found bool, err error) {
	if identifiers(instance, operation) != nil {
		return out, false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		out, found, e = financialRow(tx, instance, operation)
		return e
	})
	return
}
func (s *Store) FinancialOperations(ctx context.Context, instance, alias string) (out []FinancialRecord, err error) {
	if identifiers(instance, alias) != nil {
		return nil, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		n := s.state.policy.limits.materialized
		p, e := tx.Query("SELECT id FROM ex_financial_ops WHERE instance=? AND alias=? ORDER BY id LIMIT ?", n, instance, alias, n+1)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.STORAGE_ERROR)
		}
		for _, r := range p.Rows {
			row, found, e := financialRow(tx, instance, r[0].(string))
			if e != nil {
				return e
			}
			if !found {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			out = append(out, row)
		}
		return nil
	})
	return
}
func (s *Store) RecordFinancialOperation(ctx context.Context, instance, alias, operation, kind string, details any, customerCharge amounts.Amount) (out FinancialRecord, err error) {
	if identifiers(instance, alias, operation) != nil || kind != "DEPOSIT_CREDIT" && kind != "WITHDRAWAL" && kind != "WITHDRAWAL_BATCH" {
		return out, invalid()
	}
	payload, e := Canonical(details)
	if e != nil {
		return out, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		prior, found, e := financialRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if found {
			if prior.alias != alias || prior.kind != kind || prior.details != payload || prior.charge != customerCharge {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			out = prior
			return nil
		}
		r, e := one(tx, "SELECT 1 FROM ex_credit_aliases WHERE instance=? AND id=?", instance, operation)
		if e != nil {
			return e
		}
		if r != nil {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if e = s.capacity(tx, "ex_financial_ops"); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state,customer_charge) VALUES (?,?,?,?,?,'PENDING',?)", instance, operation, alias, kind, payload, customerCharge.Units()); e != nil {
			return e
		}
		out, _, e = financialRow(tx, instance, operation)
		return e
	})
	return
}
func accountingGate(tx *sqlite.Tx, instance, alias string) (status, report string, found bool, err error) {
	r, e := one(tx, "SELECT status,report FROM ex_accounting_gates WHERE instance=? AND alias=?", instance, alias)
	if e != nil || r == nil {
		return "", "", false, e
	}
	status, ok := r[0].(string)
	if !ok {
		return "", "", false, invalid()
	}
	report, ok = r[1].(string)
	if !ok {
		return "", "", false, invalid()
	}
	if _, e = asMap(report); e != nil {
		return "", "", false, e
	}
	return status, report, true, nil
}

type AccountingGate struct {
	Status string
	report string
}

func (g AccountingGate) Report() (map[string]any, error) { return asMap(g.report) }
func (g AccountingGate) String() string                  { return "ExchangeAccountingGate([CONTENTS REDACTED])" }
func (s *Store) AccountingGate(ctx context.Context, instance, alias string) (out AccountingGate, found bool, err error) {
	if identifiers(instance, alias) != nil {
		return out, false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		out.Status, out.report, found, e = accountingGate(tx, instance, alias)
		return e
	})
	return
}
func financialHold(tx *sqlite.Tx, instance, alias string) (bool, error) {
	blocked, e := settlementBlocked(tx, instance, alias)
	if e != nil || blocked {
		return blocked, e
	}
	probes := []struct {
		sql  string
		args []any
	}{
		{"SELECT 1 FROM ex_withdrawals INDEXED BY ex_submission_pending WHERE instance=? AND state='SUBMISSION_PREPARED' LIMIT 1", []any{instance}},
		{"SELECT 1 FROM ex_financial_ops INDEXED BY ex_internal_unverified WHERE instance=? AND alias=? AND kind='INTERNAL_TRANSFER' AND txid IS NOT NULL AND receipt IS NULL LIMIT 1", []any{instance, alias}},
		{"SELECT 1 FROM ex_financial_ops INDEXED BY ex_treasury_unverified WHERE instance=? AND alias=? AND kind IN ('TREASURY_OUT','TREASURY_IN') AND txid IS NOT NULL AND receipt IS NULL LIMIT 1", []any{instance, alias}},
		{"SELECT 1 FROM ex_financial_ops WHERE instance=? AND alias=? AND state='RECONCILIATION_REQUIRED' LIMIT 1", []any{instance, alias}},
	}
	for _, probe := range probes {
		r, e := one(tx, probe.sql, probe.args...)
		if e != nil {
			return false, e
		}
		if r != nil {
			return true, nil
		}
	}
	epoch, e := one(tx, "SELECT epoch FROM ex_wallet_financial_epochs WHERE instance=? AND alias=?", instance, alias)
	if e != nil {
		return false, e
	}
	if epoch == nil {
		return false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	r, e := one(tx, "SELECT 1 FROM ex_financial_ops WHERE instance=? AND alias=? AND reconciliation_epoch<? AND state IN ('PENDING','SETTLED') LIMIT 1", instance, alias, epoch[0])
	return r != nil, e
}
func (s *Store) FinancialHoldExists(ctx context.Context, instance, alias string) (out bool, err error) {
	if identifiers(instance, alias) != nil {
		return true, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, e = financialHold(tx, instance, alias); return e })
	if err != nil {
		out = true
	}
	return
}
func releaseFinancialEpoch(tx *sqlite.Tx, instance, operation string) error {
	_, e := tx.Exec("UPDATE ex_financial_ops SET reconciliation_epoch=coalesce((SELECT epoch FROM ex_wallet_financial_epochs e WHERE e.instance=ex_financial_ops.instance AND e.alias=ex_financial_ops.alias),0) WHERE instance=? AND id=?", instance, operation)
	return e
}

// CreditRequest permanently deduplicates the deposit identity across operation
// aliases. It records an external ledger request, never an executed customer credit.
func (s *Store) CreditRequest(ctx context.Context, instance, alias, operation string, deposit Deposit, details any) (out FinancialRecord, err error) {
	if identifiers(instance, alias, operation) != nil {
		return out, invalid()
	}
	payload, e := Canonical(details)
	if e != nil {
		return out, e
	}
	d := deposit
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		existing, e := one(tx, "SELECT operation FROM ex_credit_aliases WHERE instance=? AND id=?", instance, operation)
		if e != nil {
			return e
		}
		old, e := one(tx, "SELECT operation FROM ex_credit_requests WHERE genesis=? AND txid=? AND vout=?", d.Genesis, d.TxID, d.Vout)
		if e != nil {
			return e
		}
		if existing != nil && (old == nil || old[0] != existing[0]) {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if old != nil {
			prior, found, e := financialRow(tx, instance, old[0].(string))
			if e != nil {
				return e
			}
			if !found || prior.alias != alias || prior.details != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			occupied, found, e := financialRow(tx, instance, operation)
			if e != nil {
				return e
			}
			if found && occupied.id != prior.id {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			if _, e = tx.Exec("INSERT OR IGNORE INTO ex_credit_aliases VALUES (?,?,?)", instance, operation, prior.id); e != nil {
				return e
			}
			out = prior
			return nil
		}
		_, occupied, e := financialRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if occupied {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		owner, e := one(tx, "SELECT units FROM ex_deposits WHERE instance=? AND alias=? AND genesis=? AND txid=? AND vout=?", instance, alias, d.Genesis, d.TxID, d.Vout)
		if e != nil {
			return e
		}
		if len(owner) != 1 || owner[0] != d.Amount.Units() {
			return financial(sdk.NETWORK_MISMATCH)
		}
		policy, e := one(tx, "SELECT evaluation FROM ex_settlements WHERE instance=? AND genesis=? AND txid=? AND vout=?", instance, d.Genesis, d.TxID, d.Vout)
		if e != nil {
			return e
		}
		m, e := monitorState(tx, instance, alias)
		if e != nil {
			return e
		}
		gate, _, _, e := accountingGate(tx, instance, alias)
		if e != nil {
			return e
		}
		blocked, e := settlementBlocked(tx, instance, alias)
		if e != nil {
			return e
		}
		if blocked || policy == nil || m.Status != "READY" || gate != "READY" {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		evaluation, e := asMap(policy[0])
		if e != nil {
			return e
		}
		if evaluation["eligible"] != true {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		if e = s.capacity(tx, "ex_financial_ops"); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state) VALUES (?,?,?,'DEPOSIT_CREDIT',?,'PENDING')", instance, operation, alias, payload); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_credit_requests VALUES (?,?,?,?,?)", instance, d.Genesis, d.TxID, d.Vout, operation); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_credit_aliases VALUES (?,?,?)", instance, operation, operation); e != nil {
			return e
		}
		event, e := asMap(payload)
		if e != nil {
			return e
		}
		event["operation_id"] = operation
		if e = s.appendEvent(tx, instance, d.Genesis, d.TxID, d.Vout, "CREDIT_REQUESTED", event); e != nil {
			return e
		}
		out, _, e = financialRow(tx, instance, operation)
		return e
	})
	return
}
func creditAlias(tx *sqlite.Tx, instance, operation string) (string, error) {
	r, e := one(tx, "SELECT operation FROM ex_credit_aliases WHERE instance=? AND id=?", instance, operation)
	if e != nil {
		return "", e
	}
	if r != nil {
		return r[0].(string), nil
	}
	return operation, nil
}

// LedgerReceipt describes an external effect already executed. Recording it is
// independent of current network readiness so a lost connection cannot lose an
// actual customer ledger effect. Unready effects remain under reconciliation.
type LedgerReceipt struct {
	ID     string
	Amount amounts.Amount
}

func (r LedgerReceipt) record() (map[string]any, error) {
	if identifiers(r.ID) != nil {
		return nil, invalid()
	}
	return map[string]any{"receipt_id": r.ID, "units": r.Amount.Units()}, nil
}
func (s *Store) FinancialReceipt(ctx context.Context, instance, operation string, receipt LedgerReceipt, reconciliationReady bool) (out FinancialRecord, err error) {
	if identifiers(instance, operation) != nil {
		return out, invalid()
	}
	value, e := receipt.record()
	if e != nil {
		return out, e
	}
	payload, e := Canonical(value)
	if e != nil {
		return out, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		id, e := creditAlias(tx, instance, operation)
		if e != nil {
			return e
		}
		old, found, e := financialRow(tx, instance, id)
		if e != nil {
			return e
		}
		if !found || old.kind != "DEPOSIT_CREDIT" {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if old.receipt != "" {
			saved, e := old.Receipt()
			if e != nil {
				return e
			}
			delete(saved, "reversal")
			text, e := Canonical(saved)
			if e != nil {
				return e
			}
			if text != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			out = old
			return nil
		}
		details, e := old.Details()
		if e != nil {
			return e
		}
		units, e := number(details["units"])
		if e != nil {
			return e
		}
		if units != receipt.Amount.Units() {
			return financial(sdk.INVALID_TRANSACTION_BALANCE)
		}
		gate, _, _, e := accountingGate(tx, instance, old.alias)
		if e != nil {
			return e
		}
		monitor, e := one(tx, "SELECT status FROM ex_monitors WHERE instance=? AND alias=?", instance, old.alias)
		if e != nil {
			return e
		}
		blocked, e := settlementBlocked(tx, instance, old.alias)
		if e != nil {
			return e
		}
		vout, e := number(details["vout"])
		if e != nil {
			return e
		}
		eligible, e := one(tx, "SELECT evaluation FROM ex_settlements WHERE instance=? AND genesis=? AND txid=? AND vout=?", instance, details["genesis"], details["txid"], vout)
		if e != nil {
			return e
		}
		state := "RECONCILIATION_REQUIRED"
		if !blocked && reconciliationReady && len(monitor) == 1 && monitor[0] == "READY" && gate == "READY" && old.state == "PENDING" && eligible != nil {
			m, e := asMap(eligible[0])
			if e != nil {
				return e
			}
			if m["eligible"] == true {
				state = "SETTLED"
			}
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET receipt=?,state=? WHERE instance=? AND id=?", payload, state, instance, id); e != nil {
			return e
		}
		out, _, e = financialRow(tx, instance, id)
		return e
	})
	return
}
func (s *Store) FinancialReversalReceipt(ctx context.Context, instance, operation string, receipt LedgerReceipt) (out FinancialRecord, err error) {
	if identifiers(instance, operation) != nil {
		return out, invalid()
	}
	value, e := receipt.record()
	if e != nil {
		return out, e
	}
	payload, e := Canonical(value)
	if e != nil {
		return out, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		id, e := creditAlias(tx, instance, operation)
		if e != nil {
			return e
		}
		old, found, e := financialRow(tx, instance, id)
		if e != nil {
			return e
		}
		if !found || old.kind != "DEPOSIT_CREDIT" || old.receipt == "" {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		details, e := old.Details()
		if e != nil {
			return e
		}
		units, e := number(details["units"])
		if e != nil {
			return e
		}
		if units != receipt.Amount.Units() {
			return financial(sdk.INVALID_TRANSACTION_BALANCE)
		}
		saved, e := old.Receipt()
		if e != nil {
			return e
		}
		if v, exists := saved["reversal"]; exists {
			text, e := Canonical(v)
			if e != nil {
				return e
			}
			if text != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			out = old
			return nil
		}
		saved["reversal"] = value
		updated, e := Canonical(saved)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET receipt=?,state='REVERSED' WHERE instance=? AND id=?", updated, instance, id); e != nil {
			return e
		}
		out, _, e = financialRow(tx, instance, id)
		return e
	})
	return
}
