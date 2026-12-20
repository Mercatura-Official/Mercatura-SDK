// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math/big"
	"strconv"
	"strings"
)

var reconciliationFields = []string{"incoming", "outgoing", "credits", "network_fees", "customer_charges", "customer_network", "internal_incoming", "internal_outgoing", "withdrawal_fees", "consolidation_fees", "treasury_fees"}

func zeroTotals() map[string]string {
	out := map[string]string{}
	for _, key := range reconciliationFields {
		out[key] = "0"
	}
	return out
}
func parseTotals(value any, historical bool) (map[string]*big.Int, error) {
	text, e := Canonical(value)
	if e != nil {
		return nil, e
	}
	m, e := asMap(text)
	if e != nil {
		return nil, e
	}
	if len(m) != len(reconciliationFields) && !(historical && len(m) == 6) {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	out := map[string]*big.Int{}
	for i, key := range reconciliationFields {
		v, exists := m[key]
		if !exists {
			if historical && len(m) == 6 && i >= 6 {
				v = "0"
			} else {
				return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
			}
		}
		s, ok := v.(string)
		if !ok || len(s) < 1 || len(s) > 128 {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		for _, c := range []byte(s) {
			if c < '0' || c > '9' {
				return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
			}
		}
		n, ok := new(big.Int).SetString(s, 10)
		if !ok {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		out[key] = n
	}
	return out, nil
}
func encodedTotals(totals map[string]*big.Int) (map[string]string, error) {
	out := map[string]string{}
	if len(totals) != len(reconciliationFields) {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	for _, key := range reconciliationFields {
		n := totals[key]
		if n == nil || n.Sign() < 0 || len(n.String()) > 128 {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		out[key] = n.String()
	}
	return out, nil
}

// SourceReconciliationState reports exact bounded local accumulation. Complete
// never establishes Core history, balance, custody or financial authorization.
type SourceReconciliationState struct {
	Phase                                string
	Pending, Revision, ProcessedRevision int64
	LocalComplete                        bool
	Totals                               map[string]string
	cursor                               any
}

func reconDigest(instance, alias, phase string, cursor any, totals map[string]string) (string, error) {
	return recordDigest([]any{instance, alias, phase, cursor, totals})
}
func sourceState(tx *sqlite.Tx, instance, alias string) (out SourceReconciliationState, err error) {
	r, e := one(tx, "SELECT revision,pending,phase,cursor,digest,totals,processed_revision FROM ex_recon_state WHERE instance=? AND alias=?", instance, alias)
	if e != nil {
		return out, e
	}
	bad := financial(sdk.FINANCIAL_READINESS_FAILED)
	if len(r) != 7 {
		return out, bad
	}
	var ok bool
	out.Revision, ok = r[0].(int64)
	if !ok || out.Revision < 0 {
		return out, bad
	}
	out.Pending, ok = r[1].(int64)
	if !ok || out.Pending < 0 {
		return out, bad
	}
	out.Phase, ok = r[2].(string)
	if !ok {
		return out, bad
	}
	raw, ok := r[3].(string)
	if !ok {
		return out, bad
	}
	out.cursor, e = decoded(raw)
	if e != nil {
		return out, bad
	}
	value, e := asMap(r[5])
	if e != nil {
		return out, bad
	}
	totals, e := parseTotals(value, false)
	if e != nil {
		return out, bad
	}
	out.Totals, e = encodedTotals(totals)
	if e != nil {
		return out, bad
	}
	out.ProcessedRevision, ok = r[6].(int64)
	if !ok || out.ProcessedRevision < -1 || out.ProcessedRevision > out.Revision {
		return out, bad
	}
	switch out.Phase {
	case "UNINITIALIZED":
		if out.cursor != nil || r[4] != "" || !sameCanonical(out.Totals, zeroTotals()) {
			return out, bad
		}
	case "DEPOSITS":
		if out.cursor != nil {
			v, ok := out.cursor.([]any)
			if !ok || len(v) != 2 {
				return out, bad
			}
			key, ok := v[0].(string)
			if !ok {
				return out, bad
			}
			if _, e = id.ParseTransactionID(key); e != nil {
				return out, bad
			}
			n, e := number(v[1])
			if e != nil || n < 0 || n > int64(^uint32(0)) {
				return out, bad
			}
		}
	case "FINANCIAL":
		if out.cursor != nil {
			key, ok := out.cursor.(string)
			if !ok || identifiers(key) != nil {
				return out, bad
			}
		}
	case "COMPLETE":
		if out.cursor != nil {
			return out, bad
		}
	default:
		return out, bad
	}
	if out.Phase != "UNINITIALIZED" {
		digest, e := reconDigest(instance, alias, out.Phase, out.cursor, out.Totals)
		if e != nil || r[4] != digest {
			return out, bad
		}
	}
	exists, e := one(tx, "SELECT 1 FROM ex_recon_work WHERE instance=? AND alias=? LIMIT 1", instance, alias)
	if e != nil {
		return out, e
	}
	if (out.Pending > 0) != (exists != nil) {
		return out, bad
	}
	out.LocalComplete = out.Phase == "COMPLETE" && out.Pending == 0 && out.ProcessedRevision == out.Revision
	return out, nil
}
func (s *Store) BeginSourceReconciliation(ctx context.Context, instance, alias string) error {
	if identifiers(instance, alias) != nil {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, e := sourceState(tx, instance, alias)
		if e != nil {
			return e
		}
		if state.Phase != "UNINITIALIZED" {
			return nil
		}
		digest, e := reconDigest(instance, alias, "DEPOSITS", nil, state.Totals)
		if e != nil {
			return e
		}
		_, e = tx.Exec("UPDATE ex_recon_state SET phase='DEPOSITS',digest=? WHERE instance=? AND alias=?", digest, instance, alias)
		return e
	})
}
func (s *Store) SourceReconciliationState(ctx context.Context, instance, alias string) (out SourceReconciliationState, err error) {
	if identifiers(instance, alias) != nil {
		return out, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, e = sourceState(tx, instance, alias); return e })
	return
}
func enqueueSource(tx *sqlite.Tx, instance, alias, kind, reference string, revision int64) error {
	_, e := tx.Exec("INSERT INTO ex_recon_work(instance,alias,kind,reference,revision) VALUES (?,?,?,?,?) ON CONFLICT(instance,alias,kind,reference) DO UPDATE SET revision=max(revision,excluded.revision)", instance, alias, kind, reference, revision)
	return e
}
func validatedAmount(value any) (int64, error) {
	v, e := number(value)
	if e != nil {
		return 0, e
	}
	_, e = amounts.New(v)
	return v, e
}
func contribution(tx *sqlite.Tx, instance, alias, kind, reference string) (out map[string]*big.Int, txid string, err error) {
	out = map[string]*big.Int{}
	for _, key := range reconciliationFields {
		out[key] = new(big.Int)
	}
	bad := financial(sdk.FINANCIAL_READINESS_FAILED)
	if kind == "deposit" {
		parts := strings.Split(reference, ":")
		if len(parts) != 3 {
			return nil, "", bad
		}
		vout, e := strconv.ParseUint(parts[2], 10, 32)
		if e != nil || strconv.FormatUint(vout, 10) != parts[2] {
			return nil, "", bad
		}
		if _, e = id.ParseHash256(parts[0]); e != nil {
			return nil, "", bad
		}
		if _, e = id.ParseTransactionID(parts[1]); e != nil {
			return nil, "", bad
		}
		r, e := one(tx, "SELECT units,observation FROM ex_deposits WHERE instance=? AND alias=? AND genesis=? AND txid=? AND vout=?", instance, alias, parts[0], parts[1], int64(vout))
		if e != nil {
			return nil, "", e
		}
		if len(r) != 2 {
			return nil, "", bad
		}
		units, ok := r[0].(int64)
		if !ok {
			return nil, "", bad
		}
		if _, e = amounts.New(units); e != nil {
			return nil, "", e
		}
		m, e := asMap(r[1])
		if e != nil {
			return nil, "", e
		}
		o, e := observationFrom(m)
		if e != nil {
			return nil, "", e
		}
		if (o.Status == "CONFIRMED" || o.Status == "UNCONFIRMED") && o.Confirmations != nil && *o.Confirmations >= 0 {
			out["incoming"].SetInt64(units)
		}
		return out, parts[1], nil
	}
	if kind != "financial" {
		return nil, "", bad
	}
	record, found, e := financialRow(tx, instance, reference)
	if e != nil {
		return nil, "", e
	}
	if !found || record.alias != alias {
		return nil, "", bad
	}
	details, e := record.Details()
	if e != nil {
		return nil, "", e
	}
	txid = record.txid
	if txid != "" {
		if _, e = id.ParseTransactionID(txid); e != nil {
			return nil, "", e
		}
	}
	units := int64(0)
	if txid != "" && record.kind != "WITHDRAWAL_BATCH" && record.kind != "DEPOSIT_CREDIT" {
		units, e = validatedAmount(details["units"])
		if e != nil {
			return nil, "", e
		}
	}
	switch record.kind {
	case "DEPOSIT_CREDIT":
		out["credits"].SetInt64(1)
	case "WITHDRAWAL":
		out["network_fees"].SetInt64(record.fee.Units())
		out["customer_charges"].SetInt64(record.charge.Units())
		if txid != "" {
			out["outgoing"].Add(big.NewInt(units), big.NewInt(record.fee.Units()))
			withdrawal, found, e := withdrawalRow(tx, instance, reference)
			if e != nil {
				return nil, "", e
			}
			if !found {
				return nil, "", bad
			}
			approved, e := withdrawal.Approved()
			if e != nil {
				return nil, "", e
			}
			policy, e := approvedFeePolicy(approved)
			if e != nil {
				return nil, "", e
			}
			if policy.Payer == "customer" {
				out["customer_network"].SetInt64(record.fee.Units())
			}
		}
	case "WITHDRAWAL_BATCH":
	case "INTERNAL_TRANSFER":
		if record.charge.Units() != 0 {
			return nil, "", bad
		}
		out["network_fees"].SetInt64(record.fee.Units())
		if txid != "" {
			out["outgoing"].SetInt64(record.fee.Units())
			if details["target_alias"] != record.alias {
				out["outgoing"].Add(out["outgoing"], big.NewInt(units))
			}
		}
	case "INTERNAL_RECEIPT":
		if record.charge.Units() != 0 {
			return nil, "", bad
		}
		if txid != "" {
			receipt, e := record.Receipt()
			if e != nil {
				return nil, "", e
			}
			count, e := number(receipt["confirmations"])
			if e != nil || count < 0 || receipt["status"] != "CONFIRMED" && receipt["status"] != "UNCONFIRMED" {
				return nil, "", bad
			}
			value, e := validatedAmount(receipt["units"])
			if e != nil || value != units {
				return nil, "", bad
			}
			out["incoming"].SetInt64(units)
		}
	case "TREASURY_OUT":
		if record.charge.Units() != 0 {
			return nil, "", bad
		}
		out["network_fees"].SetInt64(record.fee.Units())
		if txid != "" {
			out["outgoing"].Add(big.NewInt(units), big.NewInt(record.fee.Units()))
		}
	case "TREASURY_IN":
		if record.charge.Units() != 0 {
			return nil, "", bad
		}
		if txid != "" && record.receipt != "" {
			receipt, e := record.Receipt()
			if e != nil {
				return nil, "", e
			}
			count, e := number(receipt["confirmations"])
			if e != nil || count < 0 {
				return nil, "", bad
			}
			status := "UNCONFIRMED"
			if count > 0 {
				status = "CONFIRMED"
			}
			value, e := validatedAmount(receipt["units"])
			if e != nil || value != units || receipt["status"] != status || receipt["txid"] != txid {
				return nil, "", bad
			}
			out["network_fees"].SetInt64(record.fee.Units())
			out["incoming"].SetInt64(units)
		}
	default:
		return nil, "", bad
	}
	switch record.kind {
	case "INTERNAL_RECEIPT", "TREASURY_IN":
		out["internal_incoming"].Set(out["incoming"])
	case "INTERNAL_TRANSFER", "TREASURY_OUT":
		out["internal_outgoing"].Set(out["outgoing"])
	}
	switch record.kind {
	case "WITHDRAWAL":
		out["withdrawal_fees"].Set(out["network_fees"])
	case "INTERNAL_TRANSFER":
		out["consolidation_fees"].Set(out["network_fees"])
	case "TREASURY_IN", "TREASURY_OUT":
		out["treasury_fees"].Set(out["network_fees"])
	}
	return out, txid, nil
}

// AdvanceSourceReconciliation uses fixed bounded keyset/bootstrap pages and a
// trigger-maintained work queue. It replaces prior contributions rather than
// double counting observations, and retains orphaned/removed identity evidence.
func (s *Store) AdvanceSourceReconciliation(ctx context.Context, instance, alias string, maximumRows int) (out SourceReconciliationState, err error) {
	if identifiers(instance, alias) != nil || maximumRows < 1 || maximumRows > s.Policy().MaximumPageSize() {
		return out, invalid()
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, e := sourceState(tx, instance, alias)
		if e != nil {
			return e
		}
		if state.Phase == "UNINITIALIZED" {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		if state.LocalComplete {
			out = state
			return nil
		}
		phase, cursor := state.Phase, state.cursor
		if phase == "DEPOSITS" {
			sql := "SELECT genesis,txid,vout FROM ex_deposits WHERE instance=? AND alias=?"
			args := []any{instance, alias}
			if cursor != nil {
				v := cursor.([]any)
				index, e := number(v[1])
				if e != nil {
					return e
				}
				sql += " AND (txid,vout)>(?,?)"
				args = append(args, v[0], index)
			}
			sql += " ORDER BY txid,vout LIMIT ?"
			args = append(args, maximumRows)
			p, e := tx.Query(sql, maximumRows, args...)
			if e != nil {
				return e
			}
			for _, r := range p.Rows {
				reference := r[0].(string) + ":" + r[1].(string) + ":" + strconv.FormatInt(r[2].(int64), 10)
				if e = enqueueSource(tx, instance, alias, "deposit", reference, state.Revision); e != nil {
					return e
				}
			}
			cursor = nil
			if len(p.Rows) == maximumRows {
				last := p.Rows[len(p.Rows)-1]
				cursor = []any{last[1], last[2]}
			} else {
				phase = "FINANCIAL"
			}
		} else if phase == "FINANCIAL" {
			sql := "SELECT id FROM ex_financial_ops WHERE instance=? AND alias=?"
			args := []any{instance, alias}
			if cursor != nil {
				sql += " AND id>?"
				args = append(args, cursor)
			}
			sql += " ORDER BY id LIMIT ?"
			args = append(args, maximumRows)
			p, e := tx.Query(sql, maximumRows, args...)
			if e != nil {
				return e
			}
			for _, r := range p.Rows {
				if e = enqueueSource(tx, instance, alias, "financial", r[0].(string), state.Revision); e != nil {
					return e
				}
			}
			cursor = nil
			if len(p.Rows) == maximumRows {
				cursor = p.Rows[len(p.Rows)-1][0]
			} else {
				phase = "COMPLETE"
			}
		}
		totals, e := parseTotals(state.Totals, false)
		if e != nil {
			return e
		}
		jobs, e := tx.Query("SELECT sequence,kind,reference,revision FROM ex_recon_work WHERE instance=? AND alias=? ORDER BY sequence LIMIT ?", maximumRows, instance, alias, maximumRows)
		if e != nil {
			return e
		}
		for _, job := range jobs.Rows {
			revision, ok := job[3].(int64)
			if !ok || revision < 0 || revision > state.Revision {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			kind, ok := job[1].(string)
			if !ok {
				return invalid()
			}
			reference, ok := job[2].(string)
			if !ok {
				return invalid()
			}
			values, txid, e := contribution(tx, instance, alias, kind, reference)
			if e != nil {
				return e
			}
			old, e := one(tx, "SELECT contribution,txid FROM ex_recon_items WHERE instance=? AND alias=? AND kind=? AND reference=?", instance, alias, kind, reference)
			if e != nil {
				return e
			}
			previous, e := parseTotals(zeroTotals(), false)
			if e != nil {
				return e
			}
			oldtx := ""
			if old != nil {
				m, e := asMap(old[0])
				if e != nil {
					return e
				}
				previous, e = parseTotals(m, true)
				if e != nil {
					return e
				}
				if old[1] != nil {
					oldtx, ok = old[1].(string)
					if !ok {
						return invalid()
					}
				}
			}
			for _, key := range reconciliationFields {
				totals[key].Add(totals[key], values[key])
				totals[key].Sub(totals[key], previous[key])
				if totals[key].Sign() < 0 || len(totals[key].String()) > 128 {
					return financial(sdk.FINANCIAL_READINESS_FAILED)
				}
			}
			if oldtx != txid {
				if oldtx != "" {
					count, e := one(tx, "SELECT references_count FROM ex_recon_txrefs WHERE instance=? AND alias=? AND txid=?", instance, alias, oldtx)
					if e != nil {
						return e
					}
					if len(count) != 1 {
						return financial(sdk.FINANCIAL_READINESS_FAILED)
					}
					n, ok := count[0].(int64)
					if !ok || n < 1 {
						return financial(sdk.FINANCIAL_READINESS_FAILED)
					}
					if n == 1 {
						_, e = tx.Exec("DELETE FROM ex_recon_txrefs WHERE instance=? AND alias=? AND txid=?", instance, alias, oldtx)
					} else {
						_, e = tx.Exec("UPDATE ex_recon_txrefs SET references_count=references_count-1 WHERE instance=? AND alias=? AND txid=?", instance, alias, oldtx)
					}
					if e != nil {
						return e
					}
				}
				if txid != "" {
					if _, e = tx.Exec("INSERT INTO ex_recon_txrefs VALUES (?,?,?,1) ON CONFLICT(instance,alias,txid) DO UPDATE SET references_count=references_count+1", instance, alias, txid); e != nil {
						return e
					}
				}
			}
			encoded, e := encodedTotals(values)
			if e != nil {
				return e
			}
			payload, e := Canonical(encoded)
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO ex_recon_items VALUES (?,?,?,?,?,?) ON CONFLICT(instance,alias,kind,reference) DO UPDATE SET contribution=excluded.contribution,txid=excluded.txid", instance, alias, kind, reference, payload, nullable(txid)); e != nil {
				return e
			}
			if _, e = tx.Exec("DELETE FROM ex_recon_work WHERE sequence=?", job[0]); e != nil {
				return e
			}
		}
		encoded, e := encodedTotals(totals)
		if e != nil {
			return e
		}
		digest, e := reconDigest(instance, alias, phase, cursor, encoded)
		if e != nil {
			return e
		}
		rawCursor, e := Canonical(cursor)
		if e != nil {
			return e
		}
		rawTotals, e := Canonical(encoded)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_recon_state SET phase=?,cursor=?,digest=?,totals=? WHERE instance=? AND alias=?", phase, rawCursor, digest, rawTotals, instance, alias); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_recon_state SET processed_revision=revision WHERE instance=? AND alias=? AND phase='COMPLETE' AND pending=0", instance, alias); e != nil {
			return e
		}
		out, e = sourceState(tx, instance, alias)
		return e
	})
	return
}
