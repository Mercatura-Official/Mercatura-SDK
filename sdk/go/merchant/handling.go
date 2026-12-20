// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math/big"
	"strconv"
	"sync"
	"time"
)

// InvoiceFunding is a public disposition observation. ACCEPT policy never
// authorizes fulfillment, spending, signing, a refund or an inferred destination.
type InvoiceFunding struct {
	Requested                                  amounts.Amount
	EverObserved, KnownActive, EverLate        string
	CurrentActive, CurrentLate, CurrentSettled *string
	Funding, Timing                            string
	Expired, SourceCurrent                     bool
	ReviewReasons                              []string
}

func (f InvoiceFunding) RemainingRequested() (*string, error) {
	if f.CurrentActive == nil {
		return nil, nil
	}
	active, e := total(*f.CurrentActive)
	if e != nil {
		return nil, e
	}
	n := new(big.Int).Sub(big.NewInt(f.Requested.Units()), active)
	if n.Sign() < 0 {
		n.SetInt64(0)
	}
	text := n.String()
	return &text, nil
}
func (f InvoiceFunding) Excess() (*string, error) {
	if f.CurrentActive == nil {
		return nil, nil
	}
	active, e := total(*f.CurrentActive)
	if e != nil {
		return nil, e
	}
	n := new(big.Int).Sub(active, big.NewInt(f.Requested.Units()))
	if n.Sign() < 0 {
		n.SetInt64(0)
	}
	text := n.String()
	return &text, nil
}
func (f InvoiceFunding) Record() (map[string]any, error) {
	for _, v := range []string{f.EverObserved, f.KnownActive, f.EverLate} {
		if _, e := total(v); e != nil {
			return nil, e
		}
	}
	remaining, e := f.RemainingRequested()
	if e != nil {
		return nil, e
	}
	excess, e := f.Excess()
	if e != nil {
		return nil, e
	}
	optional := func(v *string) any {
		if v == nil {
			return nil
		}
		return *v
	}
	return cloneRecord(map[string]any{"requested_base_units": strconv.FormatInt(f.Requested.Units(), 10), "ever_observed_base_units": f.EverObserved, "known_active_base_units": f.KnownActive, "current_active_base_units": optional(f.CurrentActive), "current_late_base_units": optional(f.CurrentLate), "ever_late_base_units": f.EverLate, "current_settled_base_units": optional(f.CurrentSettled), "remaining_requested_base_units": optional(remaining), "excess_base_units": optional(excess), "funding": f.Funding, "timing": f.Timing, "expired": f.Expired, "review_reasons": append([]string{}, f.ReviewReasons...), "source_current": f.SourceCurrent, "spending_authorized": false, "refund_authorized": false, "fulfillment_authorized": false})
}
func (InvoiceFunding) String() string     { return "MerchantInvoiceFunding([CONTENTS REDACTED])" }
func (f InvoiceFunding) GoString() string { return f.String() }

// PaymentHandling borrows public monitor/settlement state and never retains an
// issuer, private wallet or signer. All processing is explicit and bounded.
type PaymentHandling struct {
	engine *SettlementEngine
	name   string
	gate   *sync.Mutex
}

func NewPaymentHandling(engine *SettlementEngine) (*PaymentHandling, error) {
	if e := engine.valid(); e != nil {
		return nil, e
	}
	m := engine.monitor
	digest, e := recordHash([]any{m.source.Key(), m.source.WalletID()})
	if e != nil {
		return nil, e
	}
	return &PaymentHandling{engine, "activity-" + digest, &sync.Mutex{}}, nil
}
func (h *PaymentHandling) valid() error {
	if h == nil || h.engine == nil || h.gate == nil {
		return invalid()
	}
	return h.engine.valid()
}
func (h *PaymentHandling) checkpoint(tx *sqlite.Tx) (int64, map[string]any, error) {
	m := h.engine.monitor
	rev, v, e := m.store.checkpoint(tx, m.merchant, h.name, map[string]any{"version": int64(1), "source": m.source.Key(), "after": int64(0), "complete": false, "stamp": nil})
	if e != nil {
		return 0, nil, e
	}
	if !same(v["version"], int64(1)) || v["source"] != m.source.Key() {
		return 0, nil, invalid()
	}
	after, e := integer(v["after"])
	if e != nil || after < 0 {
		return 0, nil, invalid()
	}
	if _, ok := v["complete"].(bool); !ok {
		return 0, nil, invalid()
	}
	if e = validateStamp(v["stamp"]); e != nil {
		return 0, nil, e
	}
	return rev, v, nil
}
func (h *PaymentHandling) hold(ctx context.Context) error {
	if ctx == nil {
		return invalid()
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	m := h.engine.monitor
	return m.store.atomic(cleanup, true, func(tx *sqlite.Tx) error {
		rev, v, e := h.checkpoint(tx)
		if e != nil {
			return e
		}
		v["complete"] = false
		return m.store.saveCheckpoint(tx, m.merchant, h.name, rev, v)
	})
}
func (h *PaymentHandling) ready(tx *sqlite.Tx, snapshot ReceiptSourceSnapshot) (bool, error) {
	current, _, e := h.engine.current(tx, snapshot)
	return current, e
}
func (h *PaymentHandling) policy(tx *sqlite.Tx, invoice Invoice) (HandlingPolicy, error) {
	m := h.engine.monitor
	row, e := one(tx, "SELECT policy FROM m_invoice_handling WHERE instance=? AND merchant=? AND invoice=?", m.store.instance, m.merchant, invoice.id)
	if e != nil {
		return HandlingPolicy{}, e
	}
	allocation, found, e := m.store.allocation(tx, m.merchant, invoice.id)
	if e != nil {
		return HandlingPolicy{}, e
	}
	if !found {
		return HandlingPolicy{}, invalid()
	}
	request, e := allocation.Request()
	if e != nil {
		return HandlingPolicy{}, e
	}
	details, e := mapAt(request, "details")
	if e != nil {
		return HandlingPolicy{}, e
	}
	application, e := mapAt(details, "application")
	if e != nil {
		return HandlingPolicy{}, e
	}
	original, e := mapAt(application, "invoice_request")
	if e != nil {
		return HandlingPolicy{}, e
	}
	expected := original["handling_policy"]
	defaultPolicy, e := (HandlingPolicy{}).Record()
	if e != nil {
		return HandlingPolicy{}, e
	}
	if expected == nil {
		expected = defaultPolicy
	}
	value := defaultPolicy
	if row != nil {
		text, ok := row[0].(string)
		if !ok {
			return HandlingPolicy{}, invalid()
		}
		value, e = object(text)
		if e != nil {
			return HandlingPolicy{}, e
		}
	}
	if len(value) != 3 || !same(value, expected) {
		return HandlingPolicy{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	version, e := integer(value["version"])
	if e != nil {
		return HandlingPolicy{}, e
	}
	late, ok := value["late_payments"].(string)
	if !ok {
		return HandlingPolicy{}, invalid()
	}
	excess, ok := value["excess_payments"].(string)
	if !ok {
		return HandlingPolicy{}, invalid()
	}
	return (HandlingPolicy{late, excess, version}).normalized()
}
func (h *PaymentHandling) Policy(ctx context.Context, invoice string) (out HandlingPolicy, err error) {
	if e := h.valid(); e != nil {
		return out, e
	}
	m := h.engine.monitor
	err = m.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		record, found, e := m.invoice(tx, invoice)
		if e != nil {
			return e
		}
		if !found || record.wallet != m.source.WalletID() {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		out, e = h.policy(tx, record)
		return e
	})
	return
}
func (h *PaymentHandling) Step(ctx context.Context, maximum int) (out Progress, err error) {
	if e := h.valid(); e != nil {
		return out, e
	}
	m := h.engine.monitor
	if maximum == 0 {
		maximum = 128
	}
	if maximum < 1 || maximum > 1000 || maximum > m.store.owner.Policy().MaximumPageSize() {
		return out, invalid()
	}
	if !h.gate.TryLock() {
		return out, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer h.gate.Unlock()
	defer func() {
		if err != nil {
			if e := h.hold(ctx); e != nil {
				err = errors.Join(err, e)
			}
		}
	}()
	incoming, e := h.engine.Step(ctx, maximum)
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
		e = h.hold(ctx)
		return Progress{Reason: "SOURCE_OR_SETTLEMENT_INCOMPLETE"}, e
	}
	var revision int64
	var value map[string]any
	var rows []existingReceipt
	e = m.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		ready, e := h.ready(tx, snapshot)
		if e != nil {
			return e
		}
		if !ready {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		revision, value, e = h.checkpoint(tx)
		if e != nil {
			return e
		}
		after, e := integer(value["after"])
		if e != nil {
			return e
		}
		page, e := tx.Query("SELECT receipt FROM m_receipt_projections WHERE source=? AND receipt>? ORDER BY receipt LIMIT ?", maximum, m.source.Key(), after, maximum)
		if e != nil {
			return e
		}
		for _, r := range page.Rows {
			receipt, e := integer(r[0])
			if e != nil {
				return e
			}
			row, e := one(tx, "SELECT sequence,invoice,units,txid,vout FROM m_receipts WHERE sequence=? AND instance=? AND merchant=?", receipt, m.store.instance, m.merchant)
			if e != nil {
				return e
			}
			existing, e := existingFrom(row)
			if e != nil {
				return e
			}
			rows = append(rows, existing)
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
		if records[i] == nil || records[i].Status == "UNKNOWN" {
			return out, financial(sdk.FINANCIAL_READINESS_FAILED)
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
		actual, _, e := h.checkpoint(tx)
		if e != nil {
			return e
		}
		ready, e := h.ready(tx, snapshot)
		if e != nil {
			return e
		}
		if actual != revision || !ready {
			return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		for i, row := range rows {
			if e = m.apply(tx, records[i], &row); e != nil {
				return e
			}
			value["after"] = row.sequence
		}
		ready, e = h.ready(tx, snapshot)
		if e != nil {
			return e
		}
		complete := len(rows) < maximum && ready
		value["complete"] = complete
		value["stamp"] = stamp
		if e = m.store.saveCheckpoint(tx, m.merchant, h.name, revision, value); e != nil {
			return e
		}
		out = Progress{Complete: complete, Processed: len(rows), Reason: "BOUNDED_ACTIVITY_WORK"}
		if complete {
			out.Reason = "READY"
		}
		return nil
	})
	return
}
func (h *PaymentHandling) Snapshot(ctx context.Context, invoice string, now *int64) (out InvoiceFunding, err error) {
	if e := h.valid(); e != nil {
		return out, e
	}
	timestamp, e := currentUTC(now)
	if e != nil {
		return out, e
	}
	m := h.engine.monitor
	snapshot, e := m.source.Snapshot(ctx)
	if e != nil {
		return out, e
	}
	stamp, e := snapshot.Stamp()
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
		policy, e := h.policy(tx, record)
		if e != nil {
			return e
		}
		_, progress, e := h.checkpoint(tx)
		if e != nil {
			return e
		}
		ready, e := h.ready(tx, snapshot)
		if e != nil {
			return e
		}
		current := progress["complete"] == true && same(progress["stamp"], stamp) && ready
		totals, e := m.totals(tx, invoice, current, "")
		if e != nil {
			return e
		}
		current = current && totals.SourceCurrent
		row, e := one(tx, "SELECT active,late_active,ever_late FROM m_invoice_activity WHERE instance=? AND merchant=? AND invoice=?", m.store.instance, m.merchant, invoice)
		if e != nil {
			return e
		}
		values := []string{"0", "0", "0"}
		if row != nil {
			for i := range 3 {
				text, ok := row[i].(string)
				if !ok {
					return invalid()
				}
				if _, e = total(text); e != nil {
					return e
				}
				values[i] = text
			}
		}
		settled, e := one(tx, "SELECT units FROM m_settlement_totals WHERE instance=? AND merchant=? AND invoice=?", m.store.instance, m.merchant, invoice)
		if e != nil {
			return e
		}
		eligible := "0"
		if settled != nil {
			var ok bool
			eligible, ok = settled[0].(string)
			if !ok {
				return invalid()
			}
			if _, e = total(eligible); e != nil {
				return e
			}
		}
		active, e := total(values[0])
		if e != nil {
			return e
		}
		observed, e := total(totals.KnownObserved)
		if e != nil {
			return e
		}
		requested := big.NewInt(record.amount.Units())
		funding := "UNKNOWN"
		if current {
			switch active.Cmp(requested) {
			case -1:
				funding = "PARTIAL"
				if active.Sign() == 0 {
					funding = "UNPAID"
				}
			case 0:
				funding = "EXACT"
			case 1:
				funding = "EXCESS"
			}
		}
		expired := timestamp >= record.expires
		timing := "ACTIVE"
		if values[2] != "0" {
			timing = "LATE_DISCOVERY"
		} else if expired && current && observed.Sign() == 0 {
			timing = "EXPIRED_UNPAID"
		} else if expired {
			timing = "EXPIRED_WITH_RECEIPTS_OR_UNKNOWN"
		}
		reasons := []string{}
		if !current {
			reasons = append(reasons, "RECONCILIATION_REQUIRED")
		}
		if values[2] != "0" && policy.LatePayments == "REVIEW" {
			reasons = append(reasons, "LATE_DISCOVERY_REQUIRES_REVIEW")
		}
		if current && active.Cmp(requested) > 0 && policy.ExcessPayments == "REVIEW" {
			reasons = append(reasons, "EXCESS_REQUIRES_REVIEW")
		}
		if current && observed.Cmp(active) > 0 {
			reasons = append(reasons, "REORGANIZED_RECEIPT_HISTORY")
		}
		if expired && current && active.Sign() > 0 && active.Cmp(requested) < 0 {
			reasons = append(reasons, "EXPIRED_PARTIAL_PAYMENT")
		}
		if current && active.Sign() > 0 && record.state == Cancelled {
			reasons = append(reasons, "CANCELLED_INVOICE_RECEIVED_FUNDS")
		}
		out = InvoiceFunding{Requested: record.amount, EverObserved: totals.KnownObserved, KnownActive: values[0], EverLate: values[2], Funding: funding, Timing: timing, Expired: expired, SourceCurrent: current, ReviewReasons: reasons}
		if current {
			a, l, v := values[0], values[1], eligible
			out.CurrentActive = &a
			out.CurrentLate = &l
			out.CurrentSettled = &v
		}
		return nil
	})
	return
}
func (PaymentHandling) String() string      { return "MerchantPaymentHandling([PUBLIC CONTENTS REDACTED])" }
func (h *PaymentHandling) GoString() string { return h.String() }
