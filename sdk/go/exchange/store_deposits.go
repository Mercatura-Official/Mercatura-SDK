// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func recordDigest(value any) (string, error) {
	text, e := Canonical(value)
	if e != nil {
		return "", e
	}
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:]), nil
}
func asMap(text any) (map[string]any, error) {
	raw, ok := text.(string)
	if !ok {
		return nil, invalid()
	}
	v, e := decoded(raw)
	if e != nil {
		return nil, e
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, invalid()
	}
	return m, nil
}
func number(value any) (int64, error) {
	n, ok := value.(json.Number)
	if !ok {
		return 0, invalid()
	}
	v, e := n.Int64()
	if e != nil {
		return 0, invalid()
	}
	return v, nil
}
func nullable(text string) any {
	if text == "" {
		return nil
	}
	return text
}
func (s *Store) bindPolicy(ctx context.Context, table, column, instance, alias string, value any) error {
	if identifiers(instance) != nil || alias != "" && identifiers(alias) != nil {
		return invalid()
	}
	payload, e := Canonical(value)
	if e != nil {
		return e
	}
	// All callers are internal and supply literal schema identifiers.
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		sql := "SELECT " + column + " FROM " + table + " WHERE instance=?"
		args := []any{instance}
		if alias != "" {
			sql += " AND alias=?"
			args = append(args, alias)
		}
		r, e := one(tx, sql, args...)
		if e != nil {
			return e
		}
		if r != nil {
			if r[0] != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		query := "INSERT INTO " + table + " VALUES (?,?)"
		values := []any{instance, payload}
		if alias != "" {
			query = "INSERT INTO " + table + " VALUES (?,?,?)"
			values = []any{instance, alias, payload}
		}
		_, e = tx.Exec(query, values...)
		return e
	})
}
func (s *Store) BindMonitor(ctx context.Context, instance, alias string, policy any) error {
	if identifiers(instance, alias) != nil {
		return invalid()
	}
	payload, e := Canonical(policy)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT policy FROM ex_monitors WHERE instance=? AND alias=?", instance, alias)
		if e != nil {
			return e
		}
		if r != nil && r[0] != payload {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		_, e = tx.Exec("INSERT OR IGNORE INTO ex_monitors VALUES (?,?,?,'RECONCILING',NULL,NULL,'')", instance, alias, payload)
		return e
	})
}

type MonitorState struct{ Status, Tip, ScanDigest, ScanAfter string }

func monitorState(tx *sqlite.Tx, instance, alias string) (MonitorState, error) {
	r, e := one(tx, "SELECT status,tip,scan_digest,scan_after FROM ex_monitors WHERE instance=? AND alias=?", instance, alias)
	if e != nil {
		return MonitorState{}, e
	}
	if len(r) != 4 {
		return MonitorState{}, financial(sdk.UNQUALIFIED_COMPATIBILITY)
	}
	fields := make([]string, 4)
	for i, v := range r {
		if v != nil {
			var ok bool
			fields[i], ok = v.(string)
			if !ok {
				return MonitorState{}, invalid()
			}
		}
	}
	return MonitorState{fields[0], fields[1], fields[2], fields[3]}, nil
}
func (s *Store) Monitor(ctx context.Context, instance, alias string) (result MonitorState, err error) {
	if identifiers(instance, alias) != nil {
		return result, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; result, e = monitorState(tx, instance, alias); return e })
	return
}
func (s *Store) UpdateMonitor(ctx context.Context, instance, alias string, state MonitorState) error {
	if identifiers(instance, alias) != nil || state.Status != "READY" && state.Status != "RECONCILING" && state.Status != "RECONCILIATION_REQUIRED" || len(state.ScanDigest) > 4096 || len(state.ScanAfter) > 128 {
		return invalid()
	}
	if state.Tip != "" {
		if _, e := id.ParseBlockHash(state.Tip); e != nil {
			return e
		}
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := tx.Exec("UPDATE ex_monitors SET status=?,tip=?,scan_digest=?,scan_after=? WHERE instance=? AND alias=?", state.Status, nullable(state.Tip), nullable(state.ScanDigest), state.ScanAfter, instance, alias)
		if e == nil && r.Changes != 1 {
			return financial(sdk.UNQUALIFIED_COMPATIBILITY)
		}
		return e
	})
}
func (s *Store) appendEvent(tx *sqlite.Tx, instance, genesis, txid string, vout uint32, kind string, payload any) error {
	n, e := integer(tx, "SELECT count(*) FROM ex_deposit_events WHERE instance=? AND acknowledged=0", instance)
	if e != nil {
		return e
	}
	if n >= int64(s.state.policy.limits.pending) {
		return financial(sdk.STORAGE_ERROR)
	}
	body, e := Canonical(payload)
	if e != nil {
		return e
	}
	event, e := newToken()
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO ex_deposit_events(id,instance,genesis,txid,vout,kind,payload) VALUES (?,?,?,?,?,?,?)", event, instance, genesis, txid, vout, kind, body)
	return e
}
func depositRow(r []any) (Deposit, error) {
	if len(r) != 7 {
		return Deposit{}, invalid()
	}
	d := Deposit{}
	var ok bool
	d.Genesis, ok = r[0].(string)
	if !ok {
		return d, invalid()
	}
	d.TxID, ok = r[1].(string)
	if !ok {
		return d, invalid()
	}
	v, ok := r[2].(int64)
	if !ok || v < 0 || v > int64(^uint32(0)) {
		return d, invalid()
	}
	d.Vout = uint32(v)
	d.AllocationID, ok = r[3].(string)
	if !ok {
		return d, invalid()
	}
	units, ok := r[4].(int64)
	if !ok {
		return d, invalid()
	}
	var e error
	d.Amount, e = amounts.New(units)
	if e != nil {
		return d, e
	}
	coin, ok := r[5].(int64)
	if !ok || coin < 0 || coin > 1 {
		return d, invalid()
	}
	d.Coinbase = coin == 1
	m, e := asMap(r[6])
	if e != nil {
		return d, e
	}
	d.Observation, e = observationFrom(m)
	return d, e
}
func (s *Store) recognizeDeposit(tx *sqlite.Tx, instance, alias, allocation string, deposit Deposit) error {
	if _, e := id.ParseTransactionID(deposit.TxID); e != nil {
		return e
	}
	if deposit.Vout > 100000 {
		return invalid()
	}
	observation, e := deposit.Observation.record()
	if e != nil {
		return e
	}
	payload, e := Canonical(observation)
	if e != nil {
		return e
	}
	owner, ok, e := allocationRow(tx, instance, allocation)
	if e != nil {
		return e
	}
	if !ok || owner.alias != alias || owner.customer == "" || owner.script == "" {
		return financial(sdk.NETWORK_MISMATCH)
	}
	if deposit.Genesis != "" && deposit.Genesis != owner.genesis {
		return financial(sdk.NETWORK_MISMATCH)
	}
	prior, e := one(tx, "SELECT instance,alias,allocation,units,coinbase,observation FROM ex_deposits WHERE genesis=? AND txid=? AND vout=?", owner.genesis, deposit.TxID, deposit.Vout)
	if e != nil {
		return e
	}
	coin := int64(0)
	if deposit.Coinbase {
		coin = 1
	}
	kind := "DEPOSIT_DETECTED"
	if prior != nil {
		if prior[0] != instance || prior[1] != alias || prior[2] != allocation || prior[3] != deposit.Amount.Units() || prior[4] != coin {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if prior[5] == payload {
			return nil
		}
		if _, e = tx.Exec("UPDATE ex_deposits SET observation=? WHERE genesis=? AND txid=? AND vout=?", payload, owner.genesis, deposit.TxID, deposit.Vout); e != nil {
			return e
		}
		kind = "DEPOSIT_STATUS_CHANGED"
	} else {
		if e = s.capacity(tx, "ex_deposits"); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_deposits VALUES (?,?,?,?,?,?,?,?,?)", instance, owner.genesis, deposit.TxID, deposit.Vout, alias, allocation, deposit.Amount.Units(), coin, payload); e != nil {
			return e
		}
	}
	return s.appendEvent(tx, instance, owner.genesis, deposit.TxID, deposit.Vout, kind, map[string]any{"genesis": owner.genesis, "txid": deposit.TxID, "vout": deposit.Vout, "allocation": allocation, "customer": owner.customer, "units": deposit.Amount.Units(), "coinbase": deposit.Coinbase, "observation": observation})
}
func (s *Store) RecognizeDeposit(ctx context.Context, instance, alias, allocation string, deposit Deposit) error {
	if identifiers(instance, alias, allocation) != nil {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error { return s.recognizeDeposit(tx, instance, alias, allocation, deposit) })
}
func (s *Store) Deposits(ctx context.Context, instance, alias, txid string) (out []Deposit, err error) {
	if identifiers(instance, alias) != nil {
		return nil, invalid()
	}
	if txid != "" {
		if _, e := id.ParseTransactionID(txid); e != nil {
			return nil, e
		}
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		sql := "SELECT genesis,txid,vout,allocation,units,coinbase,observation FROM ex_deposits WHERE instance=? AND alias=?"
		args := []any{instance, alias}
		if txid != "" {
			sql += " AND txid=?"
			args = append(args, txid)
		}
		n := s.state.policy.limits.materialized
		sql += " ORDER BY txid,vout LIMIT ?"
		args = append(args, n+1)
		p, e := tx.Query(sql, n, args...)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.STORAGE_ERROR)
		}
		for _, r := range p.Rows {
			d, e := depositRow(r)
			if e != nil {
				return e
			}
			out = append(out, d)
		}
		return nil
	})
	return
}
