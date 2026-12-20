// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

type SettlementWork struct {
	Phase                   string
	After                   PageCursor
	Pending                 int64
	NoticePending, Complete bool
	Processed               int
}

func settlementDigest(instance, alias, phase string, cursor any) (string, error) {
	return recordDigest([]any{instance, alias, phase, cursor})
}
func settlementWork(tx *sqlite.Tx, instance, alias string) (SettlementWork, bool, error) {
	r, e := one(tx, "SELECT phase,cursor,digest,pending,notice_pending FROM ex_settlement_jobs WHERE instance=? AND alias=?", instance, alias)
	if e != nil || r == nil {
		return SettlementWork{}, false, e
	}
	bad := financial(sdk.FINANCIAL_READINESS_FAILED)
	w := SettlementWork{}
	if len(r) != 5 {
		return w, false, bad
	}
	phase, ok := r[0].(string)
	if !ok || phase != "BOOTSTRAP" && phase != "COMPLETE" {
		return w, false, bad
	}
	w.Phase = phase
	raw, ok := r[1].(string)
	if !ok {
		return w, false, bad
	}
	cursor, e := decoded(raw)
	if e != nil {
		return w, false, bad
	}
	digest, e := settlementDigest(instance, alias, phase, cursor)
	if e != nil || r[2] != digest {
		return w, false, bad
	}
	if cursor != nil {
		list, ok := cursor.([]any)
		if !ok || len(list) != 2 || phase != "BOOTSTRAP" {
			return w, false, bad
		}
		key, ok := list[0].(string)
		if !ok {
			return w, false, bad
		}
		if _, e = id.ParseTransactionID(key); e != nil {
			return w, false, bad
		}
		v, e := number(list[1])
		if e != nil || v < 0 || v > int64(^uint32(0)) {
			return w, false, bad
		}
		w.After = PageCursor{Present: true, Key: key, Index: v}
	}
	w.Pending, ok = r[3].(int64)
	if !ok || w.Pending < 0 {
		return w, false, bad
	}
	notice, ok := r[4].(int64)
	if !ok || notice < 0 || notice > 1 {
		return w, false, bad
	}
	w.NoticePending = notice == 1
	exists, e := one(tx, "SELECT 1 FROM ex_settlement_queue WHERE instance=? AND alias=? LIMIT 1", instance, alias)
	if e != nil {
		return w, false, e
	}
	if (w.Pending > 0) != (exists != nil) {
		return w, false, bad
	}
	w.Complete = phase == "COMPLETE" && w.Pending == 0 && !w.NoticePending
	return w, true, nil
}
func settlementBlocked(tx *sqlite.Tx, instance, alias string) (bool, error) {
	w, found, e := settlementWork(tx, instance, alias)
	return found && !w.Complete, e
}
func beginSettlement(tx *sqlite.Tx, instance, alias string) error {
	_, ok, e := settlementWork(tx, instance, alias)
	if e != nil || ok {
		return e
	}
	digest, e := settlementDigest(instance, alias, "BOOTSTRAP", nil)
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO ex_settlement_jobs(instance,alias,phase,cursor,digest) VALUES (?,?,'BOOTSTRAP','null',?)", instance, alias, digest)
	return e
}
func (s *Store) BeginSettlementWork(ctx context.Context, instance, alias string) error {
	if identifiers(instance, alias) != nil {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error { return beginSettlement(tx, instance, alias) })
}
func (s *Store) SettlementWorkState(ctx context.Context, instance, alias string) (out SettlementWork, err error) {
	if identifiers(instance, alias) != nil {
		return out, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var ok bool
		var e error
		out, ok, e = settlementWork(tx, instance, alias)
		if e == nil && !ok {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return e
	})
	return
}
func (s *Store) BindSettlementPolicy(ctx context.Context, instance, alias string, policy ConfirmationPolicy) error {
	p, e := policy.record()
	if e != nil {
		return e
	}
	return s.bindPolicy(ctx, "ex_settlement_policies", "policy", instance, alias, p)
}
func (s *Store) settlement(tx *sqlite.Tx, instance, alias string, result SettlementEvaluation, tip string) error {
	d := result.Deposit
	r, e := one(tx, "SELECT allocation,units,coinbase FROM ex_deposits WHERE instance=? AND alias=? AND genesis=? AND txid=? AND vout=?", instance, alias, d.Genesis, d.TxID, d.Vout)
	if e != nil {
		return e
	}
	coin := int64(0)
	if d.Coinbase {
		coin = 1
	}
	if len(r) != 3 || r[1] != d.Amount.Units() || r[2] != coin {
		return financial(sdk.DUPLICATE_OPERATION)
	}
	if result.Eligible != (result.State == "ELIGIBLE") || result.RequiredConfirmations < 1 || result.RequiredConfirmations > 1000000 {
		return invalid()
	}
	payload, e := result.record()
	if e != nil {
		return e
	}
	text, e := Canonical(payload)
	if e != nil {
		return e
	}
	old, e := one(tx, "SELECT evaluation FROM ex_settlements WHERE instance=? AND genesis=? AND txid=? AND vout=?", instance, d.Genesis, d.TxID, d.Vout)
	if e != nil {
		return e
	}
	if !result.Eligible {
		if _, e = tx.Exec("UPDATE ex_financial_ops SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND id=(SELECT operation FROM ex_credit_requests WHERE instance=? AND genesis=? AND txid=? AND vout=?) AND state IN ('PENDING','SETTLED')", instance, instance, d.Genesis, d.TxID, d.Vout); e != nil {
			return e
		}
	}
	if old != nil && old[0] == text {
		_, e = tx.Exec("UPDATE ex_settlements SET tip=? WHERE instance=? AND genesis=? AND txid=? AND vout=?", tip, instance, d.Genesis, d.TxID, d.Vout)
		return e
	}
	kind := "DEPOSIT_ELIGIBILITY_CHANGED"
	if old != nil {
		m, e := asMap(old[0])
		if e != nil {
			return e
		}
		if m["eligible"] == true && !result.Eligible {
			kind = "DEPOSIT_ELIGIBILITY_REVOKED"
		}
	}
	if _, e = tx.Exec("INSERT INTO ex_settlements VALUES (?,?,?,?,?,?) ON CONFLICT(instance,genesis,txid,vout) DO UPDATE SET evaluation=excluded.evaluation,tip=excluded.tip", instance, d.Genesis, d.TxID, d.Vout, text, tip); e != nil {
		return e
	}
	return s.appendEvent(tx, instance, d.Genesis, d.TxID, d.Vout, kind, payload)
}

// AdvanceSettlementWork applies a bounded persisted work queue using the bound
// confirmation policy. It never credits an external ledger. All rows and cursor
// changes commit together; stale or incomplete monitor evidence fails closed.
func (s *Store) AdvanceSettlementWork(ctx context.Context, instance, alias, tip string, maximumRows int, policy ConfirmationPolicy) (out SettlementWork, err error) {
	if identifiers(instance, alias) != nil || maximumRows < 1 || maximumRows > s.Policy().MaximumPageSize() {
		return out, invalid()
	}
	if _, e := id.ParseBlockHash(tip); e != nil {
		return out, e
	}
	bound, e := policy.record()
	if e != nil {
		return out, e
	}
	policyText, e := Canonical(bound)
	if e != nil {
		return out, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		monitor, e := monitorState(tx, instance, alias)
		if e != nil {
			return e
		}
		if monitor.Status != "READY" || monitor.Tip != tip {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		stored, e := one(tx, "SELECT policy FROM ex_settlement_policies WHERE instance=? AND alias=?", instance, alias)
		if e != nil {
			return e
		}
		if len(stored) != 1 || stored[0] != policyText {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		w, ok, e := settlementWork(tx, instance, alias)
		if e != nil {
			return e
		}
		if !ok {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		apply := func(row []any) error {
			d, e := depositRow(row)
			if e != nil {
				return e
			}
			r, e := policy.Evaluate(d.Amount, d.Observation, d.Coinbase, true)
			if e != nil {
				return e
			}
			r.Deposit = d
			if e = s.settlement(tx, instance, alias, r, tip); e != nil {
				return e
			}
			_, e = tx.Exec("DELETE FROM ex_settlement_queue WHERE instance=? AND genesis=? AND txid=? AND vout=?", instance, d.Genesis, d.TxID, d.Vout)
			return e
		}
		var cursor any
		if w.After.Present {
			cursor = []any{w.After.Key, w.After.Index}
		}
		if w.Phase == "BOOTSTRAP" {
			sql := "SELECT genesis,txid,vout,allocation,units,coinbase,observation FROM ex_deposits WHERE instance=? AND alias=?"
			args := []any{instance, alias}
			if w.After.Present {
				sql += " AND (txid,vout)>(?,?)"
				args = append(args, w.After.Key, w.After.Index)
			}
			sql += " ORDER BY txid,vout LIMIT ?"
			args = append(args, maximumRows)
			p, e := tx.Query(sql, maximumRows, args...)
			if e != nil {
				return e
			}
			for _, row := range p.Rows {
				if e = apply(row); e != nil {
					return e
				}
			}
			out.Processed = len(p.Rows)
			if len(p.Rows) < maximumRows {
				w.Phase = "COMPLETE"
				cursor = nil
			} else {
				row := p.Rows[len(p.Rows)-1]
				cursor = []any{row[1], row[2]}
			}
		}
		if w.Phase == "COMPLETE" && out.Processed < maximumRows {
			n := maximumRows - out.Processed
			p, e := tx.Query("SELECT d.genesis,d.txid,d.vout,d.allocation,d.units,d.coinbase,d.observation FROM ex_settlement_queue q INDEXED BY ex_settlement_queue_order JOIN ex_deposits d ON d.genesis=q.genesis AND d.txid=q.txid AND d.vout=q.vout WHERE q.instance=? AND q.alias=? ORDER BY q.sequence LIMIT ?", n, instance, alias, n)
			if e != nil {
				return e
			}
			for _, row := range p.Rows {
				if e = apply(row); e != nil {
					return e
				}
			}
			out.Processed += len(p.Rows)
		}
		raw, e := Canonical(cursor)
		if e != nil {
			return e
		}
		digest, e := settlementDigest(instance, alias, w.Phase, cursor)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_settlement_jobs SET phase=?,cursor=?,digest=? WHERE instance=? AND alias=?", w.Phase, raw, digest, instance, alias); e != nil {
			return e
		}
		processed := out.Processed
		out, _, e = settlementWork(tx, instance, alias)
		out.Processed = processed
		if e != nil {
			return e
		}
		if !out.Complete {
			_, e = tx.Exec("UPDATE ex_monitors SET status='RECONCILING' WHERE instance=? AND alias=?", instance, alias)
		}
		return e
	})
	return
}
func (s *Store) SuspendSettlements(ctx context.Context, instance, alias string) error {
	if identifiers(instance, alias) != nil {
		return invalid()
	}
	e := s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		prior, e := monitorState(tx, instance, alias)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_monitors SET status='RECONCILIATION_REQUIRED' WHERE instance=? AND alias=?", instance, alias); e != nil {
			return e
		}
		if e = beginSettlement(tx, instance, alias); e != nil {
			return e
		}
		if prior.Status != "RECONCILIATION_REQUIRED" {
			_, e = tx.Exec("UPDATE ex_settlement_jobs SET notice_pending=1 WHERE instance=? AND alias=?", instance, alias)
		}
		return e
	})
	if e != nil {
		return e
	}
	return s.FlushSettlementNotice(ctx, instance, alias)
}
func (s *Store) FlushSettlementNotice(ctx context.Context, instance, alias string) error {
	if identifiers(instance, alias) != nil {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT notice_pending FROM ex_settlement_jobs WHERE instance=? AND alias=?", instance, alias)
		if e != nil || r == nil || r[0] == int64(0) {
			return e
		}
		if r[0] != int64(1) {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		anchor, e := one(tx, "SELECT genesis,txid,vout FROM ex_deposits WHERE instance=? AND alias=? ORDER BY txid,vout LIMIT 1", instance, alias)
		if e != nil {
			return e
		}
		if anchor != nil {
			if e = s.appendEvent(tx, instance, anchor[0].(string), anchor[1].(string), uint32(anchor[2].(int64)), "WALLET_SETTLEMENT_SUSPENDED", map[string]any{"wallet_alias": alias, "scope": "ALL_WALLET_DEPOSITS", "reconciliation_required": true, "anchor_is_routing_only": true, "automatic_fund_recovery": false}); e != nil {
				return e
			}
		}
		_, e = tx.Exec("UPDATE ex_settlement_jobs SET notice_pending=0 WHERE instance=? AND alias=?", instance, alias)
		return e
	})
}

// SettlementRecord retains canonical exact evaluation plus observed tip. Value
// returns a fresh snapshot; a wallet or queue hold overlays ineligibility.
type SettlementRecord struct {
	value string
	tip   string
	held  bool
}

func (r SettlementRecord) Value() (map[string]any, error) {
	m, e := asMap(r.value)
	if e != nil {
		return nil, e
	}
	m["observed_tip"] = r.tip
	if r.held {
		m["state"] = "SUSPENDED"
		m["eligible"] = false
	}
	return m, nil
}
func (r SettlementRecord) Eligible() bool {
	m, e := r.Value()
	return e == nil && m["eligible"] == true
}
func (r SettlementRecord) String() string   { return "ExchangeSettlement([CONTENTS REDACTED])" }
func (r SettlementRecord) GoString() string { return r.String() }
func (s *Store) Settlement(ctx context.Context, instance, alias, txid string, vout uint32) (out SettlementRecord, found bool, err error) {
	if identifiers(instance, alias) != nil {
		return out, false, invalid()
	}
	if _, e := id.ParseTransactionID(txid); e != nil {
		return out, false, e
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT s.evaluation,s.tip FROM ex_settlements s JOIN ex_deposits d ON s.genesis=d.genesis AND s.txid=d.txid AND s.vout=d.vout WHERE s.instance=? AND d.instance=? AND d.alias=? AND s.txid=? AND s.vout=?", instance, instance, alias, txid, vout)
		if e != nil || r == nil {
			return e
		}
		blocked, e := settlementBlocked(tx, instance, alias)
		if e != nil {
			return e
		}
		m, e := monitorState(tx, instance, alias)
		if e != nil {
			return e
		}
		out = SettlementRecord{r[0].(string), r[1].(string), blocked || m.Status != "READY"}
		found = true
		_, e = out.Value()
		return e
	})
	return
}

// Settlements is a bounded convenience. Scalable callers use indexed Deposits
// pages and point Settlement reads instead of allocating lifetime history.
func (s *Store) Settlements(ctx context.Context, instance, alias string) (out []SettlementRecord, err error) {
	if identifiers(instance, alias) != nil {
		return nil, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		n := s.state.policy.limits.materialized
		p, e := tx.Query("SELECT s.evaluation,s.tip FROM ex_settlements s JOIN ex_deposits d ON s.instance=d.instance AND s.genesis=d.genesis AND s.txid=d.txid AND s.vout=d.vout WHERE s.instance=? AND d.alias=? ORDER BY s.txid,s.vout LIMIT ?", n, instance, alias, n+1)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.STORAGE_ERROR)
		}
		blocked, e := settlementBlocked(tx, instance, alias)
		if e != nil {
			return e
		}
		m, e := monitorState(tx, instance, alias)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			v := SettlementRecord{r[0].(string), r[1].(string), blocked || m.Status != "READY"}
			if _, e = v.Value(); e != nil {
				return e
			}
			out = append(out, v)
		}
		return nil
	})
	return
}
