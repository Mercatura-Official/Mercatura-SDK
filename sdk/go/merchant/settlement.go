// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"math/big"
	"sync"
	"time"
)

// Settlement distinguishes historical eligible value from a currently complete
// chain/accounting projection. It makes no finality or spending guarantee.
type Settlement struct {
	KnownEligible         string
	CurrentEligible       *string
	RequiredConfirmations int64
	Current               bool
	RecordedTip           string
}

func (s Settlement) Record() (map[string]any, error) {
	if _, e := total(s.KnownEligible); e != nil {
		return nil, e
	}
	var eligible, tip any
	if s.CurrentEligible != nil {
		if _, e := total(*s.CurrentEligible); e != nil {
			return nil, e
		}
		eligible = *s.CurrentEligible
	}
	if s.RecordedTip != "" {
		tip = s.RecordedTip
	}
	return cloneRecord(map[string]any{"known_eligible_base_units": s.KnownEligible, "current_eligible_base_units": eligible, "required_confirmations": s.RequiredConfirmations, "current": s.Current, "recorded_tip": tip, "finality_guaranteed": false, "spending_authorized": false})
}
func (Settlement) String() string     { return "MerchantSettlement([CONTENTS REDACTED])" }
func (s Settlement) GoString() string { return s.String() }

// SettlementEngine borrows a payment monitor. Step performs bounded seed and
// due-height work; no worker, credit, transaction or financial submission starts.
type SettlementEngine struct {
	monitor *PaymentMonitor
	name    string
	gate    *sync.Mutex
}

func NewSettlementEngine(monitor *PaymentMonitor) (*SettlementEngine, error) {
	if e := monitor.validMonitor(); e != nil {
		return nil, e
	}
	digest, e := recordHash([]any{monitor.source.Key(), monitor.source.WalletID()})
	if e != nil {
		return nil, e
	}
	return &SettlementEngine{monitor, "settlement-" + digest, &sync.Mutex{}}, nil
}
func (s *SettlementEngine) valid() error {
	if s == nil || s.monitor == nil || s.gate == nil {
		return invalid()
	}
	return s.monitor.validMonitor()
}
func (s *SettlementEngine) checkpoint(tx *sqlite.Tx) (int64, map[string]any, error) {
	m := s.monitor
	revision, v, e := m.store.checkpoint(tx, m.merchant, s.name, map[string]any{"format_version": int64(1), "source_key": m.source.Key(), "seed_after": int64(0), "seed_complete": false, "complete": false, "stamp": nil, "reason": "INITIALIZING"})
	if e != nil {
		return 0, nil, e
	}
	if !same(v["format_version"], int64(1)) || v["source_key"] != m.source.Key() {
		return 0, nil, invalid()
	}
	after, e := integer(v["seed_after"])
	if e != nil || after < 0 {
		return 0, nil, invalid()
	}
	for _, k := range []string{"seed_complete", "complete"} {
		if _, ok := v[k].(bool); !ok {
			return 0, nil, invalid()
		}
	}
	if e = validateStamp(v["stamp"]); e != nil {
		return 0, nil, e
	}
	return revision, v, nil
}
func (s *SettlementEngine) hold(ctx context.Context, reason string) error {
	if ctx == nil {
		return invalid()
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	m := s.monitor
	return m.store.atomic(cleanup, true, func(tx *sqlite.Tx) error {
		rev, v, e := s.checkpoint(tx)
		if e != nil {
			return e
		}
		v["complete"] = false
		v["reason"] = reason
		return m.store.saveCheckpoint(tx, m.merchant, s.name, rev, v)
	})
}
func (s *SettlementEngine) due(tx *sqlite.Tx, height int64, limit int) (out []int64, err error) {
	if limit < 1 || limit > 1000 || height < 0 {
		return nil, invalid()
	}
	seen := map[int64]bool{}
	queries := []struct {
		sql  string
		args []any
	}{{"SELECT receipt FROM m_settlement_work WHERE source=? ORDER BY receipt LIMIT ?", []any{s.monitor.source.Key(), limit}}, {"SELECT receipt FROM m_settlements WHERE source=? AND eligible=1 AND required_height>? ORDER BY required_height,receipt LIMIT ?", []any{s.monitor.source.Key(), height, limit}}, {"SELECT receipt FROM m_settlements WHERE source=? AND eligible=0 AND required_height<=? ORDER BY required_height,receipt LIMIT ?", []any{s.monitor.source.Key(), height, limit}}}
	for _, q := range queries {
		page, e := tx.Query(q.sql, limit, q.args...)
		if e != nil {
			return nil, e
		}
		for _, row := range page.Rows {
			receipt, e := integer(row[0])
			if e != nil || receipt < 1 {
				return nil, invalid()
			}
			if !seen[receipt] {
				seen[receipt] = true
				out = append(out, receipt)
				if len(out) == limit {
					return out, nil
				}
			}
		}
	}
	return out, nil
}
func (s *SettlementEngine) ready(tx *sqlite.Tx, snapshot ReceiptSourceSnapshot) (bool, error) {
	return s.monitor.current(tx, snapshot)
}
func (s *SettlementEngine) apply(tx *sqlite.Tx, row existingReceipt, record *ReceiptObservation, snapshot ReceiptSourceSnapshot) error {
	m := s.monitor
	inv, found, e := m.invoice(tx, row.invoice)
	if e != nil {
		return e
	}
	if !found || inv.wallet != m.source.WalletID() || record == nil || record.Status == "UNKNOWN" || record.Tip != snapshot.Tip || record.Outpoint != row.point || record.Amount.Units() != row.units {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e = record.validate(); e != nil {
		return e
	}
	saved, e := one(tx, "SELECT script,original FROM m_receipts WHERE sequence=? AND instance=? AND merchant=?", row.sequence, m.store.instance, m.merchant)
	if e != nil {
		return e
	}
	if len(saved) != 2 || saved[0] != hexScript(record.Script) {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	text, ok := saved[1].(string)
	if !ok {
		return invalid()
	}
	original, e := object(text)
	if e != nil {
		return e
	}
	if original["coinbase"] != record.Coinbase {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	evaluation, e := (exchange.ConfirmationPolicy{Confirmations: inv.confirmations}).Evaluate(record.Amount, exchange.DepositObservation{Status: record.Status, Confirmations: record.Confirmations, ActiveChain: record.ActiveChain, BlockHash: record.BlockHash}, record.Coinbase, true)
	if e != nil {
		return e
	}
	if evaluation.State == "UNKNOWN" || evaluation.State == "SUSPENDED" {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	var required any
	if record.Status == "CONFIRMED" {
		required = *record.Height + evaluation.RequiredConfirmations - 1
	}
	eligible := int64(0)
	if evaluation.Eligible {
		eligible = 1
	}
	prior, e := one(tx, "SELECT source,eligible,state,revision,evidence FROM m_settlements WHERE receipt=?", row.sequence)
	if e != nil {
		return e
	}
	previous, revision := int64(0), int64(0)
	if prior != nil {
		if prior[0] != m.source.Key() {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		previous, e = integer(prior[1])
		if e != nil || previous < 0 || previous > 1 {
			return invalid()
		}
		revision, e = integer(prior[3])
		if e != nil || revision < 0 {
			return invalid()
		}
	}
	observation, e := record.Observation()
	if e != nil {
		return e
	}
	policy, e := evaluation.Record()
	if e != nil {
		return e
	}
	evidence, e := canonical(map[string]any{"verified_tip": snapshot.Tip, "receipt": row.sequence, "observation": observation, "policy": policy})
	if e != nil {
		return e
	}
	if prior == nil || prior[4] != evidence {
		if revision == math.MaxInt64 {
			return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		revision++
	}
	if _, e = tx.Exec("INSERT INTO m_settlements VALUES (?,?,?,?,?,?,?) ON CONFLICT(receipt) DO UPDATE SET required_height=excluded.required_height,eligible=excluded.eligible,state=excluded.state,revision=excluded.revision,evidence=excluded.evidence", row.sequence, m.source.Key(), required, eligible, evaluation.State, revision, evidence); e != nil {
		return e
	}
	if _, e = tx.Exec("DELETE FROM m_settlement_work WHERE receipt=? AND source=?", row.sequence, m.source.Key()); e != nil {
		return e
	}
	if previous == eligible {
		return nil
	}
	totals, e := one(tx, "SELECT units FROM m_settlement_totals WHERE instance=? AND merchant=? AND invoice=?", m.store.instance, m.merchant, row.invoice)
	if e != nil {
		return e
	}
	before := "0"
	if totals != nil {
		before, ok = totals[0].(string)
		if !ok {
			return invalid()
		}
	}
	delta := big.NewInt((eligible - previous) * row.units)
	updated, e := totalAdd(before, delta)
	if e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO m_settlement_totals VALUES (?,?,?,?) ON CONFLICT(instance,merchant,invoice) DO UPDATE SET units=excluded.units", m.store.instance, m.merchant, row.invoice, updated); e != nil {
		return e
	}
	kind := "MERCHANT_SETTLEMENT_REVERSED"
	eventKind := "CONFIRMATION_LOSS"
	if eligible == 1 {
		kind = "MERCHANT_SETTLEMENT_ELIGIBLE"
		eventKind = "SETTLEMENT"
	}
	effect, e := recordHash([]any{m.store.instance, m.merchant, row.sequence, revision, kind})
	if e != nil {
		return e
	}
	details, e := canonical(map[string]any{"receipt": row.sequence, "txid": row.point.Transaction.String(), "vout": int64(row.point.Index), "delta_base_units": delta.String(), "verified_tip": snapshot.Tip, "required_confirmations": evaluation.RequiredConfirmations})
	if e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO m_effects(instance,merchant,invoice,id,kind,details) VALUES (?,?,?,?,?,?)", m.store.instance, m.merchant, row.invoice, effect, kind, details); e != nil {
		return e
	}
	state := inv.state
	if state != Expired && state != Cancelled {
		n, e := total(updated)
		if e != nil {
			return e
		}
		if n.Cmp(big.NewInt(inv.amount.Units())) >= 0 {
			state = Paid
		} else if eligible == 0 {
			state = Reorganized
		} else {
			state = PartiallyPaid
		}
	}
	if inv.revision == math.MaxInt64 {
		return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	invoiceRevision := inv.revision + 1
	if e = m.event(tx, eventKind, row.invoice, invoiceRevision, map[string]any{"receipt": row.sequence, "txid": row.point.Transaction.String(), "vout": int64(row.point.Index), "delta_base_units": delta.String(), "settled_base_units": updated, "verified_tip": snapshot.Tip}, time.Now().Unix()); e != nil {
		return e
	}
	_, e = tx.Exec("UPDATE m_invoices SET state=?,revision=? WHERE instance=? AND merchant=? AND id=?", string(state), invoiceRevision, m.store.instance, m.merchant, row.invoice)
	return e
}
func (s *SettlementEngine) Step(ctx context.Context, maximum int) (out Progress, err error) {
	if e := s.valid(); e != nil {
		return out, e
	}
	if maximum == 0 {
		maximum = 128
	}
	m := s.monitor
	if maximum < 1 || maximum > 1000 || maximum > m.store.owner.Policy().MaximumPageSize() {
		return out, invalid()
	}
	if !s.gate.TryLock() {
		return out, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer s.gate.Unlock()
	defer func() {
		if err != nil {
			if e := s.hold(ctx, "RECONCILIATION_REQUIRED"); e != nil {
				err = errors.Join(err, e)
			}
		}
	}()
	incoming, e := m.Step(ctx, maximum)
	if e != nil {
		return out, e
	}
	snapshot, e := m.source.Snapshot(ctx)
	if e != nil {
		return out, e
	}
	stamp, e := snapshot.Stamp()
	if e != nil {
		return out, e
	}
	if !incoming.Complete || !snapshot.Ready {
		e = s.hold(ctx, "SOURCE_OR_RECEIPT_RECONCILIATION_INCOMPLETE")
		return Progress{Reason: "SOURCE_OR_RECEIPT_RECONCILIATION_INCOMPLETE"}, e
	}
	var revision int64
	var value map[string]any
	var seed []int64
	var rows []existingReceipt
	e = m.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		ready, e := s.ready(tx, snapshot)
		if e != nil {
			return e
		}
		if !ready {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		revision, value, e = s.checkpoint(tx)
		if e != nil {
			return e
		}
		if value["seed_complete"] != true {
			after, e := integer(value["seed_after"])
			if e != nil {
				return e
			}
			page, e := tx.Query("SELECT receipt FROM m_receipt_projections WHERE source=? AND receipt>? ORDER BY receipt LIMIT ?", maximum, m.source.Key(), after, maximum)
			if e != nil {
				return e
			}
			for _, row := range page.Rows {
				n, e := integer(row[0])
				if e != nil || n < 1 {
					return invalid()
				}
				seed = append(seed, n)
			}
		}
		due, e := s.due(tx, snapshot.Height, maximum)
		if e != nil {
			return e
		}
		for _, receipt := range due {
			row, e := one(tx, "SELECT sequence,invoice,units,txid,vout FROM m_receipts WHERE sequence=? AND instance=? AND merchant=?", receipt, m.store.instance, m.merchant)
			if e != nil {
				return e
			}
			r, e := existingFrom(row)
			if e != nil {
				return e
			}
			rows = append(rows, r)
		}
		return nil
	})
	if e != nil {
		return out, e
	}
	records := make([]*ReceiptObservation, len(rows))
	for i, row := range rows {
		records[i], e = m.source.Outpoint(ctx, row.point, snapshot)
		if e != nil {
			return out, e
		}
	}
	fresh, e := m.source.Snapshot(ctx)
	if e != nil {
		return out, e
	}
	freshStamp, e := fresh.Stamp()
	if e != nil {
		return out, e
	}
	if !fresh.Ready || !same(stamp, freshStamp) {
		return out, financial(sdk.RECONCILIATION_REQUIRED)
	}
	err = m.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		actual, _, e := s.checkpoint(tx)
		if e != nil {
			return e
		}
		ready, e := s.ready(tx, snapshot)
		if e != nil {
			return e
		}
		if actual != revision || !ready {
			return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		for _, receipt := range seed {
			row, e := one(tx, "SELECT 1 FROM m_settlements WHERE receipt=?", receipt)
			if e != nil {
				return e
			}
			if row == nil {
				if _, e = tx.Exec("INSERT OR IGNORE INTO m_settlement_work VALUES (?,?)", receipt, m.source.Key()); e != nil {
					return e
				}
			}
			value["seed_after"] = receipt
		}
		if len(seed) < maximum {
			value["seed_complete"] = true
		}
		for i, row := range rows {
			if e = s.apply(tx, row, records[i], snapshot); e != nil {
				return e
			}
		}
		due, e := s.due(tx, snapshot.Height, 1)
		if e != nil {
			return e
		}
		ready, e = s.ready(tx, snapshot)
		if e != nil {
			return e
		}
		complete := value["seed_complete"] == true && len(due) == 0 && ready
		reason := "BOUNDED_SETTLEMENT_WORK"
		if complete {
			reason = "READY"
		}
		value["complete"] = complete
		value["stamp"] = stamp
		value["reason"] = reason
		if e = m.store.saveCheckpoint(tx, m.merchant, s.name, revision, value); e != nil {
			return e
		}
		out = Progress{complete, len(seed) + len(rows), reason}
		return nil
	})
	return
}
func (s *SettlementEngine) current(tx *sqlite.Tx, snapshot ReceiptSourceSnapshot) (bool, map[string]any, error) {
	ready, e := s.ready(tx, snapshot)
	if e != nil {
		return false, nil, e
	}
	_, value, e := s.checkpoint(tx)
	if e != nil {
		return false, nil, e
	}
	stamp, e := snapshot.Stamp()
	if e != nil {
		return false, nil, e
	}
	due, e := s.due(tx, snapshot.Height, 1)
	return ready && value["complete"] == true && same(value["stamp"], stamp) && len(due) == 0, value, e
}
func (s *SettlementEngine) Settlement(ctx context.Context, invoice string) (out Settlement, err error) {
	if e := s.valid(); e != nil {
		return out, e
	}
	m := s.monitor
	snapshot, e := m.source.Snapshot(ctx)
	if e != nil {
		return out, e
	}
	err = m.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		record, found, e := m.invoice(tx, invoice)
		if e != nil {
			return e
		}
		if !found || record.wallet != m.source.WalletID() {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		row, e := one(tx, "SELECT units FROM m_settlement_totals WHERE instance=? AND merchant=? AND invoice=?", m.store.instance, m.merchant, invoice)
		if e != nil {
			return e
		}
		known := "0"
		if row != nil {
			var ok bool
			known, ok = row[0].(string)
			if !ok {
				return invalid()
			}
			if _, e = total(known); e != nil {
				return e
			}
		}
		current, value, e := s.current(tx, snapshot)
		if e != nil {
			return e
		}
		tip := ""
		if stamp, ok := value["stamp"].(map[string]any); ok {
			tip, _ = stamp["tip"].(string)
		}
		out = Settlement{KnownEligible: known, RequiredConfirmations: record.confirmations, Current: current, RecordedTip: tip}
		if current {
			copy := known
			out.CurrentEligible = &copy
		}
		return nil
	})
	return
}
func (s *SettlementEngine) Totals(ctx context.Context, invoice string) (PaymentTotals, error) {
	settlement, e := s.Settlement(ctx, invoice)
	if e != nil {
		return PaymentTotals{}, e
	}
	payments, e := s.monitor.Totals(ctx, invoice)
	if e != nil {
		return PaymentTotals{}, e
	}
	if payments.SourceCurrent {
		payments.Settled = settlement.CurrentEligible
	}
	return payments, nil
}
func (SettlementEngine) String() string {
	return "MerchantSettlementEngine([PUBLIC CONTENTS REDACTED])"
}
func (s *SettlementEngine) GoString() string { return s.String() }
