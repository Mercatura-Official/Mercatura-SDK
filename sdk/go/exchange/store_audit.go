// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"math/big"
	"strings"
)

// CoreAuditState compares durable source transaction identities with normalized
// Core wallet history. Complete is local audit coverage, not wallet readiness.
type CoreAuditState struct {
	Phase, Cursor                         string
	Unexpected, Missing, Unknown, Pending int64
	Complete                              bool
	Samples                               map[string][]string
}

func (a CoreAuditState) record() map[string]any {
	return map[string]any{"phase": a.Phase, "cursor": a.Cursor, "unexpected": a.Unexpected, "missing": a.Missing, "unknown": a.Unknown}
}
func coreAuditState(tx *sqlite.Tx, instance, alias string) (out CoreAuditState, err error) {
	r, e := one(tx, "SELECT value,digest,pending FROM ex_core_audit_state WHERE instance=? AND alias=?", instance, alias)
	if e != nil {
		return out, e
	}
	bad := financial(sdk.FINANCIAL_READINESS_FAILED)
	if len(r) != 3 {
		return out, bad
	}
	m, e := asMap(r[0])
	if e != nil || len(m) != 5 {
		return out, bad
	}
	var ok bool
	out.Phase, ok = m["phase"].(string)
	if !ok || out.Phase != "BOOTSTRAP" && out.Phase != "COMPLETE" {
		return out, bad
	}
	out.Cursor, ok = m["cursor"].(string)
	if !ok {
		return out, bad
	}
	if out.Cursor != "" {
		if _, e = id.ParseTransactionID(out.Cursor); e != nil {
			return out, bad
		}
	}
	for key, target := range map[string]*int64{"unexpected": &out.Unexpected, "missing": &out.Missing, "unknown": &out.Unknown} {
		*target, e = number(m[key])
		if e != nil || *target < 0 {
			return out, bad
		}
	}
	out.Pending, ok = r[2].(int64)
	if !ok || out.Pending < 0 {
		return out, bad
	}
	digest, e := historyDigest(instance, alias, m)
	if e != nil || r[1] != digest {
		return out, bad
	}
	exists, e := one(tx, "SELECT 1 FROM ex_core_audit_work WHERE instance=? AND alias=? LIMIT 1", instance, alias)
	if e != nil {
		return out, e
	}
	if (out.Pending > 0) != (exists != nil) {
		return out, bad
	}
	out.Complete = out.Phase == "COMPLETE" && out.Pending == 0
	return out, nil
}
func (s *Store) AdvanceCoreAudit(ctx context.Context, instance, alias string, maximumRows int) (out CoreAuditState, err error) {
	if identifiers(instance, alias) != nil || maximumRows < 1 || maximumRows > s.Policy().MaximumPageSize() {
		return out, invalid()
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, e := coreAuditState(tx, instance, alias)
		if e != nil {
			return e
		}
		if state.Phase == "BOOTSTRAP" {
			p, e := tx.Query("SELECT txid FROM ex_recon_txrefs WHERE instance=? AND alias=? AND txid>? ORDER BY txid LIMIT ?", maximumRows, instance, alias, state.Cursor, maximumRows)
			if e != nil {
				return e
			}
			for _, r := range p.Rows {
				if _, e = tx.Exec("INSERT INTO ex_core_audit_work(instance,alias,txid) VALUES (?,?,?) ON CONFLICT(instance,alias,txid) DO NOTHING", instance, alias, r[0]); e != nil {
					return e
				}
			}
			if len(p.Rows) < maximumRows {
				state.Phase = "COMPLETE"
				state.Cursor = ""
			} else {
				state.Cursor = p.Rows[len(p.Rows)-1][0].(string)
			}
		}
		work, e := tx.Query("SELECT sequence,txid FROM ex_core_audit_work WHERE instance=? AND alias=? ORDER BY sequence LIMIT ?", maximumRows, instance, alias, maximumRows)
		if e != nil {
			return e
		}
		counts := map[string]*int64{"UNEXPECTED": &state.Unexpected, "MISSING": &state.Missing, "UNKNOWN": &state.Unknown}
		for _, job := range work.Rows {
			native, e := one(tx, "SELECT status FROM ex_history_transactions WHERE instance=? AND alias=? AND txid=?", instance, alias, job[1])
			if e != nil {
				return e
			}
			reference, e := one(tx, "SELECT 1 FROM ex_recon_txrefs WHERE instance=? AND alias=? AND txid=?", instance, alias, job[1])
			if e != nil {
				return e
			}
			status := "KNOWN"
			switch {
			case native != nil && native[0] == "UNKNOWN":
				status = "UNKNOWN"
			case native != nil && reference == nil:
				status = "UNEXPECTED"
			case native == nil && reference != nil:
				status = "MISSING"
			}
			old, e := one(tx, "SELECT status FROM ex_core_audit_items WHERE instance=? AND alias=? AND txid=?", instance, alias, job[1])
			if e != nil {
				return e
			}
			if old != nil && old[0] != "KNOWN" {
				key, ok := old[0].(string)
				if !ok {
					return invalid()
				}
				target, ok := counts[key]
				if !ok || *target < 1 {
					return financial(sdk.FINANCIAL_READINESS_FAILED)
				}
				*target--
			}
			if status != "KNOWN" {
				target := counts[status]
				if *target == math.MaxInt64 {
					return financial(sdk.STORAGE_ERROR)
				}
				*target++
			}
			if _, e = tx.Exec("INSERT INTO ex_core_audit_items VALUES (?,?,?,?) ON CONFLICT(instance,alias,txid) DO UPDATE SET status=excluded.status", instance, alias, job[1], status); e != nil {
				return e
			}
			if _, e = tx.Exec("DELETE FROM ex_core_audit_work WHERE sequence=?", job[0]); e != nil {
				return e
			}
		}
		value := state.record()
		raw, e := Canonical(value)
		if e != nil {
			return e
		}
		digest, e := historyDigest(instance, alias, value)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_core_audit_state SET value=?,digest=? WHERE instance=? AND alias=?", raw, digest, instance, alias); e != nil {
			return e
		}
		out, e = coreAuditState(tx, instance, alias)
		if e != nil {
			return e
		}
		out.Samples = map[string][]string{}
		for _, status := range []string{"UNEXPECTED", "MISSING", "UNKNOWN"} {
			p, e := tx.Query("SELECT txid FROM ex_core_audit_items WHERE instance=? AND alias=? AND status=? ORDER BY txid LIMIT 128", 128, instance, alias, status)
			if e != nil {
				return e
			}
			values := []string{}
			for _, r := range p.Rows {
				values = append(values, r[0].(string))
			}
			out.Samples[strings.ToLower(status)] = values
		}
		return nil
	})
	return
}

// AccountingEvidence fences a report to the exact source and history revisions
// independently observed by the controller. Nil can record only an unready report.
type AccountingEvidence struct{ SourceRevision, HistoryRevision int64 }

func exactAggregate(value any) (*big.Int, error) {
	if n, e := number(value); e == nil {
		return big.NewInt(n), nil
	}
	text, ok := value.(string)
	if !ok || len(text) < 1 || len(text) > 129 {
		return nil, invalid()
	}
	digits := text
	if text[0] == '-' {
		digits = text[1:]
		if digits == "" {
			return nil, invalid()
		}
	}
	if len(digits) > 1 && digits[0] == '0' {
		return nil, invalid()
	}
	for _, c := range []byte(digits) {
		if c < '0' || c > '9' {
			return nil, invalid()
		}
	}
	n, ok := new(big.Int).SetString(text, 10)
	if !ok || n.String() != text {
		return nil, invalid()
	}
	return n, nil
}
func (s *Store) RecordAccountingReport(ctx context.Context, instance, alias string, report any, evidence *AccountingEvidence) error {
	if identifiers(instance, alias) != nil {
		return invalid()
	}
	payload, e := Canonical(report)
	if e != nil {
		return e
	}
	m, e := asMap(payload)
	if e != nil {
		return e
	}
	status, ok := m["status"].(string)
	if !ok || status != "READY" && status != "RECONCILING" && status != "RECONCILIATION_REQUIRED" {
		return invalid()
	}
	var observed AccountingEvidence
	if evidence != nil {
		observed = *evidence
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if status == "READY" {
			if evidence == nil {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			if e := verifyAccountingSnapshot(tx, instance, alias, m, observed); e != nil {
				return e
			}
		}
		if _, e = tx.Exec("INSERT INTO ex_accounting_gates VALUES (?,?,?,?) ON CONFLICT(instance,alias) DO UPDATE SET status=excluded.status,report=excluded.report", instance, alias, status, payload); e != nil {
			return e
		}
		if status == "RECONCILIATION_REQUIRED" {
			epoch, e := one(tx, "SELECT epoch FROM ex_wallet_financial_epochs WHERE instance=? AND alias=?", instance, alias)
			if e != nil {
				return e
			}
			if len(epoch) != 1 {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			n, ok := epoch[0].(int64)
			if !ok || n < 0 || n == math.MaxInt64 {
				return financial(sdk.STORAGE_ERROR)
			}
			_, e = tx.Exec("INSERT INTO ex_wallet_financial_epochs VALUES (?,?,1) ON CONFLICT(instance,alias) DO UPDATE SET epoch=epoch+1", instance, alias)
		}
		return e
	})
}

// verifyAccountingSnapshot checks independent protocol/storage evidence. It does
// not clear any financial hold, invoke an external ledger or authorize spending.
func verifyAccountingSnapshot(tx *sqlite.Tx, instance, alias string, m map[string]any, observed AccountingEvidence) error {
	if observed.SourceRevision < 0 || observed.HistoryRevision < 0 {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	source, e := sourceState(tx, instance, alias)
	if e != nil {
		return e
	}
	history, e := historyState(tx, instance, alias)
	if e != nil {
		return e
	}
	audit, e := coreAuditState(tx, instance, alias)
	if e != nil {
		return e
	}
	count, e := number(m["native_core_txcount"])
	if e != nil {
		return e
	}
	blocked, e := settlementBlocked(tx, instance, alias)
	if e != nil {
		return e
	}
	monitor, e := monitorState(tx, instance, alias)
	if e != nil {
		return e
	}
	historyComplete, e := historyReady(tx, instance, alias, count)
	if e != nil {
		return e
	}
	if !source.LocalComplete || source.Revision != observed.SourceRevision || history.Revision != observed.HistoryRevision || history.Known != count || !historyComplete || blocked || !audit.Complete || audit.Unexpected != 0 || audit.Missing != 0 || audit.Unknown != 0 || monitor.Status != "READY" || m["tip"] != monitor.Tip {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	expected := new(big.Int)
	incoming, ok := new(big.Int).SetString(source.Totals["incoming"], 10)
	if !ok {
		return invalid()
	}
	outgoing, ok := new(big.Int).SetString(source.Totals["outgoing"], 10)
	if !ok {
		return invalid()
	}
	expected.Sub(incoming, outgoing)
	actual, e := exactAggregate(m["actual_wallet_units"])
	if e != nil {
		return e
	}
	reported, e := exactAggregate(m["expected_wallet_units"])
	if e != nil {
		return e
	}
	difference, e := exactAggregate(m["difference_units"])
	if e != nil {
		return e
	}
	if actual.Cmp(expected) != 0 || reported.Cmp(expected) != 0 || difference.Sign() != 0 || m["alias"] != alias {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return nil
}
