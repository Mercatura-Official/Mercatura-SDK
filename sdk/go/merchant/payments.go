// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"math/big"
	"strconv"
	"sync"
	"time"
)

// PaymentTotals distinguishes historical observations from current authoritative
// projections. Nil optional values mean unavailable, never zero or permission.
type PaymentTotals struct {
	Requested                                   amounts.Amount
	KnownObserved, SDKAccounted, KnownConfirmed string
	CurrentConfirmed, Settled, Refunded         *string
	UnknownReceipts                             int64
	SourceCurrent                               bool
	RecordedTip                                 string
}

func (t PaymentTotals) Record() (map[string]any, error) {
	var current, settled, refunded, tip any
	if t.CurrentConfirmed != nil {
		current = *t.CurrentConfirmed
	}
	if t.Settled != nil {
		settled = *t.Settled
	}
	if t.Refunded != nil {
		refunded = *t.Refunded
	}
	if t.RecordedTip != "" {
		tip = t.RecordedTip
	}
	for _, s := range []string{t.KnownObserved, t.SDKAccounted, t.KnownConfirmed} {
		if _, e := total(s); e != nil {
			return nil, e
		}
	}
	for _, v := range []*string{t.CurrentConfirmed, t.Settled, t.Refunded} {
		if v != nil {
			if _, e := total(*v); e != nil {
				return nil, e
			}
		}
	}
	if t.UnknownReceipts < 0 {
		return nil, invalid()
	}
	return cloneRecord(map[string]any{"requested_base_units": strconv.FormatInt(t.Requested.Units(), 10), "known_observed_base_units": t.KnownObserved, "sdk_accounted_base_units": t.SDKAccounted, "known_confirmed_base_units": t.KnownConfirmed, "current_confirmed_base_units": current, "settled_base_units": settled, "refunded_base_units": refunded, "unknown_receipts": t.UnknownReceipts, "source_current": t.SourceCurrent, "recorded_tip": tip})
}
func (PaymentTotals) String() string     { return "MerchantPaymentTotals([CONTENTS REDACTED])" }
func (t PaymentTotals) GoString() string { return t.String() }

// PaymentReader retains only scoped public storage, never a provider or issuer.
type PaymentReader struct{ *InvoiceReader }

func NewPaymentReader(ctx context.Context, store *Store, merchant string) (*PaymentReader, error) {
	r, e := NewInvoiceReader(ctx, store, merchant)
	if e != nil {
		return nil, e
	}
	return &PaymentReader{r}, nil
}
func (r *PaymentReader) Payments(ctx context.Context, invoice string, after int64, limit int) (out []map[string]any, err error) {
	if r == nil || r.InvoiceReader == nil || r.valid() != nil || after < 0 || limit < 1 || limit > r.store.owner.Policy().MaximumPageSize() {
		return nil, invalid()
	}
	err = r.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		_, found, e := r.invoice(tx, invoice)
		if e != nil {
			return e
		}
		if !found {
			return invalid()
		}
		page, e := tx.Query("SELECT sequence,genesis,txid,vout,units,script,original,observation FROM m_receipts WHERE instance=? AND merchant=? AND invoice=? AND sequence>? ORDER BY sequence LIMIT ?", limit, r.store.instance, r.merchant, invoice, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			sequence, e := integer(row[0])
			if e != nil {
				return e
			}
			vout, e := integer(row[3])
			if e != nil || vout < 0 || vout > math.MaxUint32 {
				return invalid()
			}
			units, e := integer(row[4])
			if e != nil {
				return e
			}
			if _, e = amounts.New(units); e != nil {
				return e
			}
			original, ok := row[6].(string)
			if !ok {
				return invalid()
			}
			o, e := object(original)
			if e != nil {
				return e
			}
			observation, ok := row[7].(string)
			if !ok {
				return invalid()
			}
			v, e := object(observation)
			if e != nil {
				return e
			}
			record, e := cloneRecord(map[string]any{"sequence": sequence, "genesis": row[1], "txid": row[2], "vout": vout, "amount_base_units": strconv.FormatInt(units, 10), "script": row[5], "original": o, "observation": v})
			if e != nil {
				return e
			}
			out = append(out, record)
		}
		return nil
	})
	return
}
func (r *PaymentReader) totals(tx *sqlite.Tx, invoice string, current bool, tip string) (out PaymentTotals, err error) {
	record, found, e := r.invoice(tx, invoice)
	if e != nil {
		return out, e
	}
	if !found {
		return out, invalid()
	}
	out = PaymentTotals{Requested: record.amount, KnownObserved: "0", KnownConfirmed: "0", SDKAccounted: "0", RecordedTip: tip}
	row, e := one(tx, "SELECT observed,confirmed,accounted,unknown FROM m_totals WHERE instance=? AND merchant=? AND invoice=?", r.store.instance, r.merchant, invoice)
	if e != nil {
		return out, e
	}
	if row != nil {
		dest := []*string{&out.KnownObserved, &out.KnownConfirmed, &out.SDKAccounted}
		for i, target := range dest {
			text, ok := row[i].(string)
			if !ok {
				return out, invalid()
			}
			if _, e := total(text); e != nil {
				return out, e
			}
			*target = text
		}
		out.UnknownReceipts, e = integer(row[3])
		if e != nil || out.UnknownReceipts < 0 {
			return out, invalid()
		}
	}
	out.SourceCurrent = current && out.UnknownReceipts == 0
	if out.SourceCurrent {
		copy := out.KnownConfirmed
		out.CurrentConfirmed = &copy
	}
	return out, nil
}
func (r *PaymentReader) Totals(ctx context.Context, invoice string) (out PaymentTotals, err error) {
	if r == nil || r.InvoiceReader == nil || r.valid() != nil {
		return out, invalid()
	}
	err = r.store.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, e = r.totals(tx, invoice, false, ""); return e })
	return
}

// Progress describes bounded local work and carries no financial authority.
type Progress struct {
	Complete  bool
	Processed int
	Reason    string
}

// PaymentMonitor composes a sealed public receipt source and scoped public
// ledger. Step is explicit and bounded. Copies share admission; it owns no worker.
type PaymentMonitor struct {
	*PaymentReader
	source ReceiptSource
	name   string
	gate   *sync.Mutex
}

func NewPaymentMonitor(ctx context.Context, store *Store, merchant string, source ReceiptSource) (*PaymentMonitor, error) {
	if source == nil || store.valid() != nil || !source.Network().Equal(store.identity.Network()) {
		return nil, invalid()
	}
	reader, e := NewPaymentReader(ctx, store, merchant)
	if e != nil {
		return nil, e
	}
	binding, e := store.Wallet(ctx, merchant, source.WalletID())
	if e != nil {
		return nil, e
	}
	if binding.source != source.SourceIdentity() || !contains(binding.capabilities, "monitor") {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	if core, ok := source.(*CoreReceiptSource); ok {
		if core.store.owner != store.owner || core.store.instance != store.instance || core.merchant != merchant {
			return nil, financial(sdk.NETWORK_MISMATCH)
		}
	}
	name, e := recordHash([]any{source.Key(), source.WalletID()})
	if e != nil {
		return nil, e
	}
	return &PaymentMonitor{reader, source, "receipts-" + name, &sync.Mutex{}}, nil
}
func (m *PaymentMonitor) validMonitor() error {
	if m == nil || m.PaymentReader == nil || m.InvoiceReader == nil || m.source == nil || m.gate == nil {
		return invalid()
	}
	return m.valid()
}
func validateStamp(v any) error {
	if v == nil {
		return nil
	}
	stamp, ok := v.(map[string]any)
	if !ok || len(stamp) != 4 {
		return invalid()
	}
	for _, key := range []string{"height", "revision", "high_water"} {
		n, e := integer(stamp[key])
		if e != nil || n < 0 || key == "height" && n > math.MaxInt32 {
			return invalid()
		}
	}
	tip, ok := stamp["tip"].(string)
	if !ok {
		return invalid()
	}
	_, e := id.ParseBlockHash(tip)
	return e
}
func (m *PaymentMonitor) checkpoint(tx *sqlite.Tx) (int64, map[string]any, error) {
	rev, v, e := m.store.checkpoint(tx, m.merchant, m.name, map[string]any{"format_version": int64(1), "source_key": m.source.Key(), "event_cursor": int64(0), "event_proof": nil, "outbox_cursor": int64(0), "replay": nil, "complete": false, "stamp": nil, "reason": "INITIALIZING"})
	if e != nil {
		return 0, nil, e
	}
	if !same(v["format_version"], int64(1)) || v["source_key"] != m.source.Key() {
		return 0, nil, invalid()
	}
	for _, k := range []string{"event_cursor", "outbox_cursor"} {
		n, e := integer(v[k])
		if e != nil || n < 0 {
			return 0, nil, invalid()
		}
	}
	if _, ok := v["complete"].(bool); !ok {
		return 0, nil, invalid()
	}
	if e = validateStamp(v["stamp"]); e != nil {
		return 0, nil, e
	}
	cursor, _ := integer(v["event_cursor"])
	if cursor == 0 {
		if v["event_proof"] != nil {
			return 0, nil, invalid()
		}
	} else {
		proof, ok := v["event_proof"].(string)
		if !ok || len(proof) < 1 || len(proof) > 256 {
			return 0, nil, invalid()
		}
	}
	if v["replay"] != nil {
		replay, ok := v["replay"].(map[string]any)
		if !ok || len(replay) != 4 {
			return 0, nil, invalid()
		}
		invoice, ok := replay["invoice"].(string)
		if !ok || identifiers(invoice) != nil || replay["phase"] != "SOURCE_OUTPUTS" && replay["phase"] != "EXISTING_RECEIPTS" {
			return 0, nil, invalid()
		}
		after, e := integer(replay["receipt_after"])
		if e != nil || after < 0 {
			return 0, nil, invalid()
		}
		if a := replay["after"]; a != nil {
			switch m.source.(type) {
			case *NativeReceiptSource:
				n, e := integer(a)
				if e != nil || n < 1 {
					return 0, nil, invalid()
				}
			case *CoreReceiptSource:
				values, ok := a.([]any)
				if !ok || len(values) != 2 {
					return 0, nil, invalid()
				}
				text, ok := values[0].(string)
				if !ok {
					return 0, nil, invalid()
				}
				if _, e := id.ParseTransactionID(text); e != nil {
					return 0, nil, e
				}
				index, e := integer(values[1])
				if e != nil || index < 0 || index > math.MaxUint32 {
					return 0, nil, invalid()
				}
			}
		}
	}
	return rev, v, nil
}
func (m *PaymentMonitor) hold(ctx context.Context, reason string) error {
	if ctx == nil {
		return invalid()
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return m.store.atomic(cleanup, true, func(tx *sqlite.Tx) error {
		revision, value, e := m.checkpoint(tx)
		if e != nil {
			return e
		}
		value["complete"] = false
		value["reason"] = reason
		return m.store.saveCheckpoint(tx, m.merchant, m.name, revision, value)
	})
}
func (m *PaymentMonitor) amounts(tx *sqlite.Tx, invoice string, observed, confirmed, accounted *big.Int, unknown int64) ([]string, error) {
	row, e := one(tx, "SELECT observed,confirmed,accounted,unknown FROM m_totals WHERE instance=? AND merchant=? AND invoice=?", m.store.instance, m.merchant, invoice)
	if e != nil {
		return nil, e
	}
	values := []string{"0", "0", "0"}
	oldUnknown := int64(0)
	if row != nil {
		for i := range 3 {
			v, ok := row[i].(string)
			if !ok {
				return nil, invalid()
			}
			values[i] = v
		}
		oldUnknown, e = integer(row[3])
		if e != nil {
			return nil, e
		}
	}
	for i, delta := range []*big.Int{observed, confirmed, accounted} {
		values[i], e = totalAdd(values[i], delta)
		if e != nil {
			return nil, e
		}
	}
	if oldUnknown < 0 || unknown > 0 && oldUnknown > math.MaxInt64-unknown || unknown < 0 && oldUnknown < -unknown {
		return nil, financial(sdk.ARITHMETIC_OVERFLOW)
	}
	updatedUnknown := oldUnknown + unknown
	if updatedUnknown < 0 {
		return nil, invalid()
	}
	_, e = tx.Exec("INSERT INTO m_totals VALUES (?,?,?,?,?,?,?) ON CONFLICT(instance,merchant,invoice) DO UPDATE SET observed=excluded.observed,confirmed=excluded.confirmed,accounted=excluded.accounted,unknown=excluded.unknown", m.store.instance, m.merchant, invoice, values[0], values[1], values[2], updatedUnknown)
	return values, e
}

type existingReceipt struct {
	sequence int64
	invoice  string
	units    int64
	point    id.Outpoint
}

func existingFrom(row []any) (existingReceipt, error) {
	if len(row) != 5 {
		return existingReceipt{}, invalid()
	}
	seq, e := integer(row[0])
	if e != nil || seq < 1 {
		return existingReceipt{}, invalid()
	}
	invoice, ok := row[1].(string)
	if !ok || identifiers(invoice) != nil {
		return existingReceipt{}, invalid()
	}
	units, e := integer(row[2])
	if e != nil || units < 1 {
		return existingReceipt{}, invalid()
	}
	text, ok := row[3].(string)
	if !ok {
		return existingReceipt{}, invalid()
	}
	txid, e := id.ParseTransactionID(text)
	if e != nil {
		return existingReceipt{}, e
	}
	index, e := integer(row[4])
	if e != nil || index < 0 || index > math.MaxUint32 {
		return existingReceipt{}, invalid()
	}
	return existingReceipt{seq, invoice, units, id.Outpoint{Transaction: txid, Index: uint32(index)}}, nil
}
func projection(tx *sqlite.Tx, receipt int64, source string) (proven, unknown int64, confirmed *big.Int, err error) {
	row, e := one(tx, "SELECT proven,confirmed,unknown,source FROM m_receipt_projections WHERE receipt=?", receipt)
	if e != nil {
		return 0, 0, nil, e
	}
	confirmed = new(big.Int)
	if row == nil {
		return 0, 0, confirmed, nil
	}
	if row[3] != source {
		return 0, 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	proven, e = integer(row[0])
	if e != nil || proven < 0 || proven > 1 {
		return 0, 0, nil, invalid()
	}
	text, ok := row[1].(string)
	if !ok {
		return 0, 0, nil, invalid()
	}
	confirmed, e = total(text)
	if e != nil {
		return 0, 0, nil, e
	}
	unknown, e = integer(row[2])
	if e != nil || unknown < 0 || unknown > 1 {
		return 0, 0, nil, invalid()
	}
	return proven, unknown, confirmed, nil
}
func (m *PaymentMonitor) apply(tx *sqlite.Tx, record *ReceiptObservation, existing *existingReceipt) error {
	if record == nil {
		if existing == nil {
			return nil
		}
		proven, oldUnknown, confirmed, e := projection(tx, existing.sequence, m.source.Key())
		if e != nil {
			return e
		}
		if _, e = m.amounts(tx, existing.invoice, new(big.Int), new(big.Int).Neg(confirmed), new(big.Int), 1-oldUnknown); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO m_receipt_projections VALUES (?,?,?,?,?,?) ON CONFLICT(receipt) DO UPDATE SET confirmed=excluded.confirmed,unknown=excluded.unknown,tip=excluded.tip", existing.sequence, m.source.Key(), proven, "0", int64(1), nil); e != nil {
			return e
		}
		_, e = tx.Exec("INSERT OR IGNORE INTO m_settlement_work VALUES (?,?)", existing.sequence, m.source.Key())
		return e
	}
	if e := record.validate(); e != nil {
		return e
	}
	if existing != nil && (existing.point != record.Outpoint || existing.units != record.Amount.Units()) {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	script := hexScript(record.Script)
	genesis := m.store.identity.Network().GenesisHash()
	point := record.Outpoint
	identity, e := one(tx, "SELECT units,script,original FROM m_receipts WHERE genesis=? AND txid=? AND vout=?", genesis, point.Transaction.String(), int64(point.Index))
	if e != nil {
		return e
	}
	if identity != nil {
		original, ok := identity[2].(string)
		if !ok {
			return invalid()
		}
		o, e := object(original)
		if e != nil {
			return e
		}
		if identity[0] != record.Amount.Units() || identity[1] != script || o["coinbase"] != record.Coinbase {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	if record.Amount.Units() == 0 {
		return nil
	}
	owner, e := one(tx, "SELECT a.merchant,a.invoice,i.wallet FROM m_addresses a JOIN m_allocations i ON a.instance=i.instance AND a.merchant=i.merchant AND a.invoice=i.invoice WHERE a.instance=? AND a.genesis=? AND a.script=?", m.store.instance, genesis, script)
	if e != nil {
		return e
	}
	if owner == nil {
		if len(record.IssuanceOperation) >= 15 && record.IssuanceOperation[:15] == "merchant-issue-" {
			pending, e := one(tx, "SELECT 1 FROM m_allocations WHERE operation=?", record.IssuanceOperation)
			if e != nil {
				return e
			}
			if pending == nil {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
		}
		return nil
	}
	if owner[0] != m.merchant || owner[2] != m.source.WalletID() {
		return nil
	}
	invoice, ok := owner[1].(string)
	if !ok {
		return invalid()
	}
	inv, found, e := m.invoice(tx, invoice)
	if e != nil {
		return e
	}
	if !found {
		return nil
	}
	prior, e := one(tx, "SELECT sequence,instance,merchant,invoice,units,script,original,observation FROM m_receipts WHERE genesis=? AND txid=? AND vout=?", genesis, point.Transaction.String(), int64(point.Index))
	if e != nil {
		return e
	}
	now := time.Now().Unix()
	obs, e := record.Observation()
	if e != nil {
		return e
	}
	observation, e := canonical(obs)
	if e != nil {
		return e
	}
	var receipt int64
	var original map[string]any
	if prior != nil {
		if prior[1] != m.store.instance || prior[2] != m.merchant || prior[3] != invoice || prior[4] != record.Amount.Units() || prior[5] != script {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		receipt, e = integer(prior[0])
		if e != nil {
			return e
		}
		text, ok := prior[6].(string)
		if !ok {
			return invalid()
		}
		original, e = object(text)
		if e != nil {
			return e
		}
		if original["coinbase"] != record.Coinbase {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		if prior[7] != observation {
			if _, e = tx.Exec("UPDATE m_receipts SET observation=? WHERE sequence=?", observation, receipt); e != nil {
				return e
			}
		}
	} else {
		original = map[string]any{"coinbase": record.Coinbase, "first_merchant_observed_at": now, "discovery_source": m.source.Key(), "observed_after_expiry": now >= inv.expires, "broadcast_time_known": false}
		text, e := canonical(original)
		if e != nil {
			return e
		}
		result, e := tx.Exec("INSERT INTO m_receipts(instance,merchant,invoice,genesis,txid,vout,units,script,original,observation) VALUES (?,?,?,?,?,?,?,?,?,?)", m.store.instance, m.merchant, invoice, genesis, point.Transaction.String(), int64(point.Index), record.Amount.Units(), script, text, observation)
		if e != nil {
			return e
		}
		receipt = result.LastInsertID
	}
	proven, oldUnknown, oldConfirmed, e := projection(tx, receipt, m.source.Key())
	if e != nil {
		return e
	}
	confirmed := int64(0)
	if record.Status == "CONFIRMED" && record.ActiveChain != nil && *record.ActiveChain {
		confirmed = record.Amount.Units()
	}
	unknown := int64(0)
	if record.Status == "UNKNOWN" {
		unknown = 1
	}
	first := proven == 0
	delta := new(big.Int)
	if first {
		delta.SetInt64(record.Amount.Units())
	}
	updated, e := m.amounts(tx, invoice, delta, new(big.Int).Sub(big.NewInt(confirmed), oldConfirmed), delta, unknown-oldUnknown)
	if e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO m_receipt_projections VALUES (?,?,?,?,?,?) ON CONFLICT(receipt) DO UPDATE SET proven=excluded.proven,confirmed=excluded.confirmed,unknown=excluded.unknown,tip=excluded.tip", receipt, m.source.Key(), int64(1), strconv.FormatInt(confirmed, 10), unknown, record.Tip); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT OR IGNORE INTO m_settlement_work VALUES (?,?)", receipt, m.source.Key()); e != nil {
		return e
	}
	if first {
		effect, e := recordHash([]any{m.store.instance, m.merchant, genesis, point.Transaction.String(), int64(point.Index), "SDK_RECEIPT_RECORDED"})
		if e != nil {
			return e
		}
		details, e := canonical(map[string]any{"txid": point.Transaction.String(), "vout": int64(point.Index), "amount_base_units": strconv.FormatInt(record.Amount.Units(), 10)})
		if e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO m_effects(instance,merchant,invoice,id,kind,details) VALUES (?,?,?,?,?,?)", m.store.instance, m.merchant, invoice, effect, "SDK_RECEIPT_RECORDED", details); e != nil {
			return e
		}
		if inv.revision == math.MaxInt64 {
			return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		revision := inv.revision + 1
		if e = m.event(tx, "PAYMENT_DETECTED", invoice, revision, map[string]any{"txid": point.Transaction.String(), "vout": int64(point.Index), "amount_base_units": strconv.FormatInt(record.Amount.Units(), 10)}, now); e != nil {
			return e
		}
		state := inv.state
		switch state {
		case Created, AwaitingPayment, PaymentDetected, PartiallyPaid, Confirming:
			n, e := total(updated[0])
			if e != nil {
				return e
			}
			state = Confirming
			if n.Cmp(big.NewInt(inv.amount.Units())) < 0 {
				state = PartiallyPaid
			}
		}
		if _, e = tx.Exec("UPDATE m_invoices SET state=?,revision=? WHERE instance=? AND merchant=? AND id=?", string(state), revision, m.store.instance, m.merchant, invoice); e != nil {
			return e
		}
	}
	return m.updateActivity(tx, receipt, invoice, record, original)
}
func (m *PaymentMonitor) Step(ctx context.Context, maximum int) (out Progress, err error) {
	if e := m.validMonitor(); e != nil {
		return out, e
	}
	if maximum == 0 {
		maximum = 128
	}
	if maximum < 1 || maximum > 1000 || maximum > m.store.owner.Policy().MaximumPageSize() {
		return out, invalid()
	}
	if !m.gate.TryLock() {
		return out, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer m.gate.Unlock()
	defer func() {
		if err != nil {
			if e := m.hold(ctx, "RECONCILIATION_REQUIRED"); e != nil {
				err = errors.Join(err, e)
			}
		}
	}()
	if e := m.source.Advance(ctx); e != nil {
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
	if !snapshot.Ready {
		e = m.hold(ctx, "SOURCE_HISTORY_OR_RECOVERY_INCOMPLETE")
		return Progress{Reason: "SOURCE_HISTORY_OR_RECOVERY_INCOMPLETE"}, e
	}
	var revision int64
	var value map[string]any
	var oldRows []existingReceipt
	var addressEvidence map[string]any
	var script []byte
	var outbox [][]any
	e = m.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		revision, value, e = m.checkpoint(tx)
		if e != nil {
			return e
		}
		if value["replay"] != nil {
			replay := value["replay"].(map[string]any)
			invoice := replay["invoice"].(string)
			if replay["phase"] == "EXISTING_RECEIPTS" {
				after, e := integer(replay["receipt_after"])
				if e != nil {
					return e
				}
				page, e := tx.Query("SELECT sequence,invoice,units,txid,vout FROM m_receipts WHERE instance=? AND merchant=? AND invoice=? AND sequence>? ORDER BY sequence LIMIT ?", maximum, m.store.instance, m.merchant, invoice, after, maximum)
				if e != nil {
					return e
				}
				for _, row := range page.Rows {
					existing, e := existingFrom(row)
					if e != nil {
						return e
					}
					oldRows = append(oldRows, existing)
				}
			}
			row, e := one(tx, "SELECT evidence,script FROM m_addresses WHERE instance=? AND merchant=? AND invoice=?", m.store.instance, m.merchant, invoice)
			if e != nil {
				return e
			}
			if len(row) != 2 {
				return invalid()
			}
			text, ok := row[0].(string)
			if !ok {
				return invalid()
			}
			addressEvidence, e = object(text)
			if e != nil {
				return e
			}
			text, ok = row[1].(string)
			if !ok {
				return invalid()
			}
			script, e = decodeScript(text)
			return e
		}
		after, e := integer(value["outbox_cursor"])
		if e != nil {
			return e
		}
		page, e := tx.Query("SELECT sequence,kind,body FROM m_outbox WHERE instance=? AND merchant=? AND sequence>? ORDER BY sequence LIMIT ?", maximum, m.store.instance, m.merchant, after, maximum)
		outbox = page.Rows
		return e
	})
	if e != nil {
		return out, e
	}
	oldObservations := make([]*ReceiptObservation, len(oldRows))
	for i, row := range oldRows {
		oldObservations[i], e = m.source.Outpoint(ctx, row.point, snapshot)
		if e != nil {
			return out, e
		}
	}
	var replayRows []receiptPageRow
	if value["replay"] != nil {
		replay := value["replay"].(map[string]any)
		if replay["phase"] == "SOURCE_OUTPUTS" {
			replayRows, e = m.source.invoicePage(ctx, addressEvidence, replay["after"], maximum, snapshot, script)
			if e != nil {
				return out, e
			}
		}
	}
	after, e := integer(value["event_cursor"])
	if e != nil {
		return out, e
	}
	proof := ""
	if value["event_proof"] != nil {
		proof = value["event_proof"].(string)
	}
	events, e := m.source.events(ctx, after, proof, maximum)
	if e != nil {
		return out, e
	}
	observations := make([]*ReceiptObservation, len(events))
	for i, event := range events {
		observations[i], e = m.source.eventObservation(ctx, event, snapshot)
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
		actual, _, e := m.checkpoint(tx)
		if e != nil {
			return e
		}
		if actual != revision {
			return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		for i, row := range oldRows {
			if e = m.apply(tx, oldObservations[i], &row); e != nil {
				return e
			}
			value["replay"].(map[string]any)["receipt_after"] = row.sequence
		}
		if value["replay"] != nil {
			replay := value["replay"].(map[string]any)
			switch replay["phase"] {
			case "EXISTING_RECEIPTS":
				if len(oldRows) < maximum {
					value["replay"] = nil
				}
			case "SOURCE_OUTPUTS":
				for _, row := range replayRows {
					if e = m.apply(tx, row.record, nil); e != nil {
						return e
					}
					replay["after"] = row.cursor
				}
				if len(replayRows) < maximum {
					replay["phase"] = "EXISTING_RECEIPTS"
					replay["receipt_after"] = int64(0)
				}
			}
		}
		consumed := 0
		for _, row := range outbox {
			sequence, e := integer(row[0])
			if e != nil {
				return e
			}
			kind, ok := row[1].(string)
			if !ok {
				return invalid()
			}
			body, ok := row[2].(string)
			if !ok {
				return invalid()
			}
			value["outbox_cursor"] = sequence
			consumed++
			if kind == "INVOICE_CREATED" {
				event, e := object(body)
				if e != nil {
					return e
				}
				payload, e := mapAt(event, "payload")
				if e != nil {
					return e
				}
				invoice, ok := payload["invoice_id"].(string)
				if !ok {
					return invalid()
				}
				assignment, found, e := m.store.allocation(tx, m.merchant, invoice)
				if e != nil {
					return e
				}
				if found && assignment.wallet == m.source.WalletID() {
					value["replay"] = map[string]any{"invoice": invoice, "phase": "SOURCE_OUTPUTS", "after": nil, "receipt_after": int64(0)}
					break
				}
			}
		}
		for i, event := range events {
			if event.sequence < 1 || len(event.proof) < 1 || len(event.proof) > 256 {
				return invalid()
			}
			if e = m.apply(tx, observations[i], nil); e != nil {
				return e
			}
			if e = m.source.acknowledge(tx, event); e != nil {
				return e
			}
			value["event_cursor"] = event.sequence
			value["event_proof"] = event.proof
		}
		latest, e := counter(tx, "SELECT coalesce(max(sequence),0) FROM m_outbox WHERE instance=? AND merchant=?", m.store.instance, m.merchant)
		if e != nil {
			return e
		}
		unknown, e := one(tx, "SELECT 1 FROM m_receipt_projections WHERE source=? AND unknown=1 LIMIT 1", m.source.Key())
		if e != nil {
			return e
		}
		cursor, e := integer(value["event_cursor"])
		if e != nil {
			return e
		}
		outboxCursor, e := integer(value["outbox_cursor"])
		if e != nil {
			return e
		}
		complete := unknown == nil && value["replay"] == nil && cursor >= snapshot.HighWater && outboxCursor >= latest
		reason := "BOUNDED_REPLAY"
		if complete {
			reason = "READY"
		} else if unknown != nil {
			reason = "RECEIPT_DATA_UNKNOWN"
		}
		value["complete"] = complete
		value["stamp"] = stamp
		value["reason"] = reason
		if e = m.store.saveCheckpoint(tx, m.merchant, m.name, revision, value); e != nil {
			return e
		}
		out = Progress{complete, len(oldRows) + len(replayRows) + len(events) + consumed, reason}
		return nil
	})
	return
}
func (m *PaymentMonitor) current(tx *sqlite.Tx, snapshot ReceiptSourceSnapshot) (bool, error) {
	_, v, e := m.checkpoint(tx)
	if e != nil {
		return false, e
	}
	stamp, e := snapshot.Stamp()
	if e != nil {
		return false, e
	}
	latest, e := counter(tx, "SELECT coalesce(max(sequence),0) FROM m_outbox WHERE instance=? AND merchant=?", m.store.instance, m.merchant)
	if e != nil {
		return false, e
	}
	cursor, e := integer(v["outbox_cursor"])
	if e != nil {
		return false, e
	}
	return snapshot.Ready && v["complete"] == true && same(v["stamp"], stamp) && cursor >= latest, nil
}
func (m *PaymentMonitor) Totals(ctx context.Context, invoice string) (out PaymentTotals, err error) {
	if e := m.validMonitor(); e != nil {
		return out, e
	}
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
		current, e := m.current(tx, snapshot)
		if e != nil {
			return e
		}
		_, v, e := m.checkpoint(tx)
		if e != nil {
			return e
		}
		tip := ""
		if stamp, ok := v["stamp"].(map[string]any); ok {
			tip, _ = stamp["tip"].(string)
		}
		out, e = m.totals(tx, invoice, current, tip)
		return e
	})
	return
}
func (PaymentMonitor) String() string      { return "MerchantPaymentMonitor([PUBLIC CONTENTS REDACTED])" }
func (m *PaymentMonitor) GoString() string { return m.String() }
