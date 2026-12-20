// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"strings"
	"time"
)

func initialHistory() map[string]any {
	return map[string]any{"phase": "BOOTSTRAP", "offset": 0, "last_count": 0, "watch_after": "", "audit_after": "", "reorg_ancestor": nil, "reorg_after": []any{-1, ""}, "event_work": nil, "tip": nil, "height": 0}
}
func validateHistory(value any) (map[string]any, error) {
	text, e := Canonical(value)
	if e != nil {
		return nil, e
	}
	m, e := asMap(text)
	if e != nil {
		return nil, e
	}
	if len(m) != len(initialHistory()) {
		return nil, invalid()
	}
	for key := range initialHistory() {
		if _, ok := m[key]; !ok {
			return nil, invalid()
		}
	}
	switch m["phase"] {
	case "BOOTSTRAP", "HEAD", "HELD":
	default:
		return nil, invalid()
	}
	for _, key := range []string{"offset", "last_count", "height"} {
		n, e := number(m[key])
		if e != nil || n < 0 || n > math.MaxInt32 {
			return nil, invalid()
		}
	}
	for _, key := range []string{"watch_after", "audit_after"} {
		s, ok := m[key].(string)
		if !ok {
			return nil, invalid()
		}
		if s != "" {
			if _, e = id.ParseHash256(s); e != nil {
				return nil, e
			}
		}
	}
	if v := m["tip"]; v != nil {
		s, ok := v.(string)
		if !ok {
			return nil, invalid()
		}
		if _, e = id.ParseBlockHash(s); e != nil {
			return nil, e
		}
	}
	if v := m["reorg_ancestor"]; v != nil {
		n, e := number(v)
		if e != nil || n < 0 || n > math.MaxInt32 {
			return nil, invalid()
		}
	}
	cursor, ok := m["reorg_after"].([]any)
	if !ok || len(cursor) != 2 {
		return nil, invalid()
	}
	height, e := number(cursor[0])
	if e != nil || height < -1 || height > math.MaxInt32 {
		return nil, invalid()
	}
	hash, ok := cursor[1].(string)
	if !ok {
		return nil, invalid()
	}
	if hash != "" {
		if _, e = id.ParseHash256(hash); e != nil {
			return nil, e
		}
	}
	if v := m["event_work"]; v != nil {
		work, ok := v.(map[string]any)
		if !ok || len(work) != 3 {
			return nil, invalid()
		}
		sequence, ok := work["sequence"].(string)
		if !ok || len(sequence) < 1 || len(sequence) > 128 {
			return nil, invalid()
		}
		for _, c := range []byte(sequence) {
			if c < '0' || c > '9' {
				return nil, invalid()
			}
		}
		block, ok := work["block"].(string)
		if !ok {
			return nil, invalid()
		}
		if _, e = id.ParseBlockHash(block); e != nil {
			return nil, e
		}
		n, e := number(work["position"])
		if e != nil || n < 0 {
			return nil, invalid()
		}
	}
	return m, nil
}
func historyDigest(instance, alias string, value any) (string, error) {
	return recordDigest([]any{instance, alias, value})
}

type HistorySnapshot struct {
	Revision, Known int64
	value           string
}

func (h HistorySnapshot) Value() (map[string]any, error) { return asMap(h.value) }
func (h HistorySnapshot) String() string                 { return "ExchangeHistory([CONTENTS REDACTED])" }
func (h HistorySnapshot) GoString() string               { return h.String() }
func historyState(tx *sqlite.Tx, instance, alias string) (out HistorySnapshot, err error) {
	r, e := one(tx, "SELECT revision,value,digest,known,count_digest FROM ex_history_state WHERE instance=? AND alias=?", instance, alias)
	if e != nil {
		return out, e
	}
	bad := financial(sdk.FINANCIAL_READINESS_FAILED)
	if len(r) != 5 {
		return out, bad
	}
	var ok bool
	out.Revision, ok = r[0].(int64)
	if !ok || out.Revision < 0 {
		return out, bad
	}
	out.value, ok = r[1].(string)
	if !ok {
		return out, bad
	}
	m, e := asMap(out.value)
	if e != nil {
		return out, bad
	}
	m, e = validateHistory(m)
	if e != nil {
		return out, bad
	}
	digest, e := historyDigest(instance, alias, m)
	if e != nil || r[2] != digest {
		return out, bad
	}
	out.Known, ok = r[3].(int64)
	if !ok || out.Known < 0 {
		return out, bad
	}
	digest, e = historyDigest(instance, alias, out.Known)
	if e != nil || r[4] != digest {
		return out, bad
	}
	exists, e := one(tx, "SELECT 1 FROM ex_history_transactions WHERE instance=? AND alias=? LIMIT 1", instance, alias)
	if e != nil {
		return out, e
	}
	if (out.Known > 0) != (exists != nil) {
		return out, bad
	}
	return out, nil
}
func (s *Store) BeginHistory(ctx context.Context, instance, alias string) error {
	if identifiers(instance, alias) != nil {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		exists, e := one(tx, "SELECT 1 FROM ex_history_state WHERE instance=? AND alias=?", instance, alias)
		if e != nil {
			return e
		}
		if exists != nil {
			audit, e := one(tx, "SELECT 1 FROM ex_core_audit_state WHERE instance=? AND alias=?", instance, alias)
			if e != nil {
				return e
			}
			if audit == nil {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			return nil
		}
		value := initialHistory()
		raw, e := Canonical(value)
		if e != nil {
			return e
		}
		digest, e := historyDigest(instance, alias, value)
		if e != nil {
			return e
		}
		countDigest, e := historyDigest(instance, alias, 0)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_history_state(instance,alias,revision,value,digest,count_digest) VALUES (?,?,0,?,?,?)", instance, alias, raw, digest, countDigest); e != nil {
			return e
		}
		audit := map[string]any{"phase": "BOOTSTRAP", "cursor": "", "unexpected": 0, "missing": 0, "unknown": 0}
		raw, e = Canonical(audit)
		if e != nil {
			return e
		}
		digest, e = historyDigest(instance, alias, audit)
		if e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO ex_core_audit_state(instance,alias,value,digest) VALUES (?,?,?,?)", instance, alias, raw, digest)
		return e
	})
}
func (s *Store) HistoryState(ctx context.Context, instance, alias string) (out HistorySnapshot, err error) {
	if identifiers(instance, alias) != nil {
		return out, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, e = historyState(tx, instance, alias); return e })
	return
}
func (s *Store) HistoryTarget(ctx context.Context, instance, alias string) (out int64, err error) {
	if identifiers(instance, alias) != nil {
		return 0, invalid()
	}
	out = 24
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT policy FROM ex_settlement_policies WHERE instance=? AND alias=?", instance, alias)
		if e != nil || r == nil {
			return e
		}
		m, e := asMap(r[0])
		if e != nil {
			return e
		}
		n, e := number(m["confirmations"])
		if e != nil || n < 1 || n > 1000000 {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		out = n
		tiers, ok := m["tiers"].([]any)
		if !ok || len(tiers) > 128 {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		for _, v := range tiers {
			tier, ok := v.(map[string]any)
			if !ok {
				return invalid()
			}
			n, e = number(tier["confirmations"])
			if e != nil || n < 1 || n > 1000000 {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			out = max(out, n)
		}
		return nil
	})
	return
}

// HistoryLease fences only read-only monitoring work. Expiry never applies to
// financial operation claims, signing, reservations or ambiguous submissions.
type HistoryLease struct{ token string }

func (h HistoryLease) Token() string    { return h.token }
func (h HistoryLease) String() string   { return "ExchangeHistoryLease(opaque)" }
func (h HistoryLease) GoString() string { return h.String() }
func (s *Store) HistoryClaim(ctx context.Context, instance, alias string, seconds int64) (out HistoryLease, err error) {
	if identifiers(instance, alias) != nil || seconds < 1 || seconds > 3600 {
		return out, invalid()
	}
	token, e := newToken()
	if e != nil {
		return out, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := historyState(tx, instance, alias); e != nil {
			return e
		}
		now := time.Now().Unix()
		r, e := tx.Exec("UPDATE ex_history_state SET owner=?,lease=? WHERE instance=? AND alias=? AND (owner IS NULL OR lease<?)", token, now+seconds, instance, alias, now)
		if e == nil && r.Changes != 1 {
			return financial(sdk.STORAGE_ERROR)
		}
		return e
	})
	if err == nil {
		out = HistoryLease{token}
	}
	return
}
func historyOwner(tx *sqlite.Tx, instance, alias string, lease HistoryLease) error {
	if !tokenPattern.MatchString(lease.token) {
		return invalid()
	}
	r, e := one(tx, "SELECT owner,lease FROM ex_history_state WHERE instance=? AND alias=?", instance, alias)
	if e != nil {
		return e
	}
	if len(r) != 2 || r[0] != lease.token {
		return financial(sdk.STORAGE_ERROR)
	}
	deadline, ok := r[1].(int64)
	if !ok || deadline < time.Now().Unix() {
		return financial(sdk.STORAGE_ERROR)
	}
	return nil
}
func (s *Store) HistoryRelease(ctx context.Context, instance, alias string, lease HistoryLease) error {
	if identifiers(instance, alias) != nil || !tokenPattern.MatchString(lease.token) {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE ex_history_state SET owner=NULL,lease=0 WHERE instance=? AND alias=? AND owner=?", instance, alias, lease.token)
		return e
	})
}
func (s *Store) HistorySave(ctx context.Context, instance, alias string, lease HistoryLease, revision int64, value any) error {
	if identifiers(instance, alias) != nil || revision < 0 || revision == math.MaxInt64 {
		return invalid()
	}
	m, e := validateHistory(value)
	if e != nil {
		return e
	}
	raw, e := Canonical(m)
	if e != nil {
		return e
	}
	digest, e := historyDigest(instance, alias, m)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := historyOwner(tx, instance, alias, lease); e != nil {
			return e
		}
		r, e := tx.Exec("UPDATE ex_history_state SET value=?,digest=?,revision=revision+1,lease=? WHERE instance=? AND alias=? AND revision=?", raw, digest, time.Now().Unix()+120, instance, alias, revision)
		if e == nil && r.Changes != 1 {
			return financial(sdk.STORAGE_ERROR)
		}
		return e
	})
}
func (s *Store) HistoryContains(ctx context.Context, instance, alias, txid string) (out bool, err error) {
	if identifiers(instance, alias) != nil {
		return false, invalid()
	}
	if _, e := id.ParseTransactionID(txid); e != nil {
		return false, e
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT 1 FROM ex_history_transactions WHERE instance=? AND alias=? AND txid=?", instance, alias, txid)
		out = r != nil
		return e
	})
	return
}

type HistoryPageOptions struct {
	Kind        string
	AfterTxID   string
	AfterHeight int64
	Limit       int
	Ancestor    *int64
}
type HistoryPageRecord struct {
	TxID   string
	Height int64
}

func (s *Store) HistoryPage(ctx context.Context, instance, alias string, options HistoryPageOptions) (out []HistoryPageRecord, err error) {
	if identifiers(instance, alias) != nil || options.Limit < 1 || options.Limit > s.Policy().MaximumPageSize() {
		return nil, invalid()
	}
	if options.Kind == "" {
		options.Kind = "all"
	}
	if options.AfterTxID != "" {
		if _, e := id.ParseTransactionID(options.AfterTxID); e != nil {
			return nil, e
		}
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		sql := ""
		args := []any{instance, alias}
		if options.Kind == "affected" {
			if options.Ancestor == nil || *options.Ancestor < 0 || *options.Ancestor > math.MaxInt32 || options.AfterHeight < -1 {
				return invalid()
			}
			lowerHeight, lowerID := *options.Ancestor, strings.Repeat("f", 64)
			if options.AfterHeight > lowerHeight || options.AfterHeight == lowerHeight && options.AfterTxID > lowerID {
				lowerHeight, lowerID = options.AfterHeight, options.AfterTxID
			}
			sql = "SELECT txid,block_height FROM ex_history_transactions INDEXED BY ex_history_height WHERE instance=? AND alias=? AND (block_height,txid)>(?,?) ORDER BY block_height,txid LIMIT ?"
			args = append(args, lowerHeight, lowerID, options.Limit)
		} else {
			if options.Kind != "all" && options.Kind != "watch" {
				return invalid()
			}
			sql = "SELECT txid FROM ex_history_transactions WHERE instance=? AND alias=?"
			if options.Kind == "watch" {
				sql += " AND watch=1"
			}
			sql += " AND txid>? ORDER BY txid LIMIT ?"
			args = append(args, options.AfterTxID, options.Limit)
		}
		p, e := tx.Query(sql, options.Limit, args...)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			record := HistoryPageRecord{TxID: r[0].(string), Height: -1}
			if len(r) == 2 {
				record.Height = r[1].(int64)
			}
			out = append(out, record)
		}
		return nil
	})
	return
}

type HistoryOutput struct {
	Vout     uint32
	Amount   amounts.Amount
	Script   string
	Coinbase bool
}

func (s *Store) HistoryObserve(ctx context.Context, instance, alias string, lease HistoryLease, txid string, observation DepositObservation, blockHeight *int64, watch bool, outputs []HistoryOutput) error {
	if identifiers(instance, alias) != nil || len(outputs) > 10000 || blockHeight != nil && (*blockHeight < 0 || *blockHeight > math.MaxInt32) {
		return invalid()
	}
	if _, e := id.ParseTransactionID(txid); e != nil {
		return e
	}
	value, e := observation.record()
	if e != nil {
		return e
	}
	payload, e := Canonical(value)
	if e != nil {
		return e
	}
	outputs = append([]HistoryOutput{}, outputs...)
	seen := map[uint32]bool{}
	for _, output := range outputs {
		raw, e := hex.DecodeString(output.Script)
		if e != nil || len(raw) != 34 || hex.EncodeToString(raw) != output.Script || seen[output.Vout] {
			return invalid()
		}
		seen[output.Vout] = true
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := historyOwner(tx, instance, alias, lease); e != nil {
			return e
		}
		state, e := historyState(tx, instance, alias)
		if e != nil {
			return e
		}
		old, e := one(tx, "SELECT observation FROM ex_history_transactions WHERE instance=? AND alias=? AND txid=?", instance, alias, txid)
		if e != nil {
			return e
		}
		var height any
		if blockHeight != nil {
			height = *blockHeight
		}
		flag := 0
		if watch {
			flag = 1
		}
		if _, e = tx.Exec("INSERT INTO ex_history_transactions VALUES (?,?,?,?,?,?,?) ON CONFLICT(instance,alias,txid) DO UPDATE SET observation=excluded.observation,block_height=excluded.block_height,watch=excluded.watch,status=excluded.status", instance, alias, txid, payload, height, flag, observation.Status); e != nil {
			return e
		}
		if old == nil {
			if state.Known == math.MaxInt64 {
				return financial(sdk.STORAGE_ERROR)
			}
			count := state.Known + 1
			digest, e := historyDigest(instance, alias, count)
			if e != nil {
				return e
			}
			if _, e = tx.Exec("UPDATE ex_history_state SET known=?,count_digest=? WHERE instance=? AND alias=?", count, digest, instance, alias); e != nil {
				return e
			}
		}
		scope, e := one(tx, "SELECT identity FROM ex_instances WHERE id=?", instance)
		if e != nil {
			return e
		}
		if len(scope) != 1 {
			return financial(sdk.NETWORK_MISMATCH)
		}
		m, e := asMap(scope[0])
		if e != nil {
			return e
		}
		genesis, ok := m["genesis"].(string)
		if !ok {
			return invalid()
		}
		if len(outputs) == 0 && old != nil && observation.Status == "UNKNOWN" {
			p, e := tx.Query("SELECT vout,script,units,coinbase FROM ex_history_outputs WHERE instance=? AND alias=? AND txid=? ORDER BY vout LIMIT 10001", 10000, instance, alias, txid)
			if e != nil {
				return e
			}
			if p.More {
				return financial(sdk.STORAGE_ERROR)
			}
			for _, r := range p.Rows {
				a, e := amounts.New(r[2].(int64))
				if e != nil {
					return e
				}
				outputs = append(outputs, HistoryOutput{uint32(r[0].(int64)), a, r[1].(string), r[3] == int64(1)})
			}
		}
		for _, output := range outputs {
			coin := int64(0)
			if output.Coinbase {
				coin = 1
			}
			existing, e := one(tx, "SELECT script,units,coinbase FROM ex_history_outputs WHERE instance=? AND alias=? AND txid=? AND vout=?", instance, alias, txid, output.Vout)
			if e != nil {
				return e
			}
			if existing != nil {
				if existing[0] != output.Script || existing[1] != output.Amount.Units() || existing[2] != coin {
					return financial(sdk.DUPLICATE_OPERATION)
				}
			} else {
				if _, e = tx.Exec("INSERT INTO ex_history_outputs VALUES (?,?,?,?,?,?,?)", instance, alias, txid, output.Vout, output.Script, output.Amount.Units(), coin); e != nil {
					return e
				}
			}
			owner, e := one(tx, "SELECT id FROM ex_allocations WHERE genesis=? AND script=? AND instance=? AND alias=? AND customer IS NOT NULL", genesis, output.Script, instance, alias)
			if e != nil {
				return e
			}
			if owner != nil {
				d := Deposit{Genesis: genesis, TxID: txid, Vout: output.Vout, Amount: output.Amount, Coinbase: output.Coinbase, Observation: observation}
				if e = s.recognizeDeposit(tx, instance, alias, owner[0].(string), d); e != nil {
					return e
				}
			}
		}
		_, e = tx.Exec("UPDATE ex_history_state SET lease=? WHERE instance=? AND alias=?", time.Now().Unix()+120, instance, alias)
		return e
	})
}
func (s *Store) HistoryMatchAddresses(ctx context.Context, instance, alias string, lease HistoryLease, limit int, height int64) (out bool, err error) {
	if identifiers(instance, alias) != nil || limit < 1 || limit > s.Policy().MaximumPageSize() || height < 0 || height > math.MaxInt32 {
		return false, invalid()
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := historyOwner(tx, instance, alias, lease); e != nil {
			return e
		}
		work, e := one(tx, "SELECT sequence,allocation,after_txid,after_vout FROM ex_history_addresses WHERE instance=? AND alias=? ORDER BY sequence LIMIT 1", instance, alias)
		if e != nil {
			return e
		}
		if work == nil {
			out = true
			return nil
		}
		owner, found, e := allocationRow(tx, instance, work[1].(string))
		if e != nil {
			return e
		}
		if !found || owner.state != "READY" {
			return nil
		}
		p, e := tx.Query("SELECT o.txid,o.vout,o.units,o.coinbase,t.observation,t.block_height FROM ex_history_outputs o INDEXED BY ex_history_output_script JOIN ex_history_transactions t ON t.instance=o.instance AND t.alias=o.alias AND t.txid=o.txid WHERE o.instance=? AND o.alias=? AND o.script=? AND (o.txid,o.vout)>(?,?) ORDER BY o.txid,o.vout LIMIT ?", limit, instance, alias, owner.script, work[2], work[3], limit)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			m, e := asMap(r[4])
			if e != nil {
				return e
			}
			o, e := observationFrom(m)
			if e != nil {
				return e
			}
			if o.Status == "CONFIRMED" && r[5] != nil {
				block, ok := r[5].(int64)
				if !ok || block < 0 || block > height {
					return financial(sdk.RECONCILIATION_REQUIRED)
				}
				count := height - block + 1
				o.Confirmations = &count
			}
			a, e := amounts.New(r[2].(int64))
			if e != nil {
				return e
			}
			d := Deposit{Genesis: owner.genesis, TxID: r[0].(string), Vout: uint32(r[1].(int64)), Amount: a, Coinbase: r[3] == int64(1), Observation: o}
			if e = s.recognizeDeposit(tx, instance, alias, owner.id, d); e != nil {
				return e
			}
		}
		if len(p.Rows) < limit {
			_, e = tx.Exec("DELETE FROM ex_history_addresses WHERE sequence=?", work[0])
		} else {
			last := p.Rows[len(p.Rows)-1]
			_, e = tx.Exec("UPDATE ex_history_addresses SET after_txid=?,after_vout=? WHERE sequence=?", last[0], last[1], work[0])
		}
		if e != nil {
			return e
		}
		pending, e := one(tx, "SELECT 1 FROM ex_history_addresses WHERE instance=? AND alias=? LIMIT 1", instance, alias)
		out = pending == nil
		return e
	})
	return
}
func historyReady(tx *sqlite.Tx, instance, alias string, coreCount int64) (bool, error) {
	state, e := historyState(tx, instance, alias)
	if e != nil {
		return false, e
	}
	m, e := state.Value()
	if e != nil {
		return false, e
	}
	if m["phase"] != "HEAD" || m["reorg_ancestor"] != nil || m["event_work"] != nil || state.Known != coreCount {
		return false, nil
	}
	for _, sql := range []string{"SELECT 1 FROM ex_history_addresses WHERE instance=? AND alias=? LIMIT 1", "SELECT 1 FROM ex_history_transactions WHERE instance=? AND alias=? AND status='UNKNOWN' LIMIT 1", "SELECT 1 FROM ex_allocations INDEXED BY ex_allocation_unready WHERE instance=? AND alias=? AND customer IS NOT NULL AND script IS NOT NULL AND state!='READY' LIMIT 1"} {
		r, e := one(tx, sql, instance, alias)
		if e != nil {
			return false, e
		}
		if r != nil {
			return false, nil
		}
	}
	return true, nil
}
func (s *Store) HistoryReady(ctx context.Context, instance, alias string, coreCount int64) (out bool, err error) {
	if identifiers(instance, alias) != nil || coreCount < 0 || coreCount > math.MaxInt32 {
		return false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		out, e = historyReady(tx, instance, alias, coreCount)
		return e
	})
	return
}
