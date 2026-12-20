// SPDX-License-Identifier: MIT
package merchant

import (
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"math/big"
	"strconv"
	"time"
)

func hexScript(v []byte) string { return hex.EncodeToString(v) }
func decodeScript(v string) ([]byte, error) {
	raw, e := hex.DecodeString(v)
	if e != nil || len(raw) != 34 || hexScript(raw) != v {
		return nil, invalid()
	}
	return raw, nil
}
func (m *PaymentMonitor) updateActivity(tx *sqlite.Tx, receipt int64, invoice string, record *ReceiptObservation, original map[string]any) error {
	late, ok := original["observed_after_expiry"].(bool)
	if !ok {
		return invalid()
	}
	lateInt := int64(0)
	if late {
		lateInt = 1
	}
	prior, e := one(tx, "SELECT source,active,late FROM m_receipt_activity WHERE receipt=?", receipt)
	if e != nil {
		return e
	}
	before := new(big.Int)
	if prior != nil {
		if prior[0] != m.source.Key() || prior[2] != lateInt {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		text, ok := prior[1].(string)
		if !ok {
			return invalid()
		}
		before, e = total(text)
		if e != nil {
			return e
		}
	}
	active := new(big.Int).Set(before)
	if record.Status != "UNKNOWN" {
		active.SetInt64(0)
		if record.Status == "CONFIRMED" || record.Status == "UNCONFIRMED" {
			active.SetInt64(record.Amount.Units())
		}
	}
	row, e := one(tx, "SELECT active,late_active,ever_late FROM m_invoice_activity WHERE instance=? AND merchant=? AND invoice=?", m.store.instance, m.merchant, invoice)
	if e != nil {
		return e
	}
	previous := []string{"0", "0", "0"}
	if row != nil {
		for i := range 3 {
			v, ok := row[i].(string)
			if !ok {
				return invalid()
			}
			previous[i] = v
			if _, e = total(v); e != nil {
				return e
			}
		}
	}
	delta := new(big.Int).Sub(active, before)
	lateDelta := new(big.Int)
	if late {
		lateDelta.Set(delta)
	}
	everDelta := new(big.Int)
	if prior == nil && late {
		everDelta.SetInt64(record.Amount.Units())
	}
	updated := make([]string, 3)
	for i, d := range []*big.Int{delta, lateDelta, everDelta} {
		updated[i], e = totalAdd(previous[i], d)
		if e != nil {
			return e
		}
	}
	if _, e = tx.Exec("INSERT INTO m_receipt_activity VALUES (?,?,?,?) ON CONFLICT(receipt) DO UPDATE SET active=excluded.active", receipt, m.source.Key(), active.String(), lateInt); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO m_invoice_activity VALUES (?,?,?,?,?,?) ON CONFLICT(instance,merchant,invoice) DO UPDATE SET active=excluded.active,late_active=excluded.late_active,ever_late=excluded.ever_late", m.store.instance, m.merchant, invoice, updated[0], updated[1], updated[2]); e != nil {
		return e
	}
	inv, found, e := m.invoice(tx, invoice)
	if e != nil {
		return e
	}
	if !found {
		return invalid()
	}
	beforeTotal, e := total(previous[0])
	if e != nil {
		return e
	}
	afterTotal, e := total(updated[0])
	if e != nil {
		return e
	}
	requested := big.NewInt(inv.amount.Units())
	kinds := []string{}
	if delta.Sign() > 0 {
		if afterTotal.Cmp(requested) < 0 {
			kinds = append(kinds, "PARTIAL_PAYMENT")
		}
		if beforeTotal.Cmp(requested) < 0 && afterTotal.Cmp(requested) >= 0 {
			kinds = append(kinds, "REQUESTED_AMOUNT_RECEIVED")
		}
		if afterTotal.Cmp(requested) > 0 {
			kinds = append(kinds, "EXCESS_PAYMENT")
		}
	} else if delta.Sign() < 0 {
		kinds = append(kinds, "RECONCILIATION_REQUIRED")
	}
	if prior == nil && late {
		kinds = append(kinds, "LATE_PAYMENT_DISCOVERED")
	}
	revision := inv.revision
	for _, kind := range kinds {
		if revision == math.MaxInt64 {
			return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		revision++
		if e = m.event(tx, kind, invoice, revision, map[string]any{"receipt": receipt, "txid": record.Outpoint.Transaction.String(), "vout": int64(record.Outpoint.Index), "active_base_units": updated[0], "requested_base_units": strconv.FormatInt(inv.amount.Units(), 10), "observed_after_expiry": late, "broadcast_time_known": false}, time.Now().Unix()); e != nil {
			return e
		}
	}
	if len(kinds) > 0 {
		_, e = tx.Exec("UPDATE m_invoices SET revision=? WHERE instance=? AND merchant=? AND id=?", revision, m.store.instance, m.merchant, invoice)
	}
	return e
}
