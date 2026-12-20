// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/financialdb"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"sync"
	"sync/atomic"
	"time"
)

// Store owns permanent exchange, merchant and event evidence in the accepted
// SQLite schema. Copies alias ownership. Zero is closed; explicit Close drains
// accepted work. No wallet handle, private key or network service is retained.
type Store struct{ state *storeState }
type storeState struct {
	mu                                                sync.RWMutex
	closed                                            bool
	db                                                *sqlite.DB
	policy                                            StoragePolicy
	transactions, failures, lastMicros, maximumMicros atomic.Uint64
}

// OpenStore opens or initializes owned private storage and qualifies exact
// historical schema and event barriers. Caller owns Close. This authorizes no
// signing, submission, exchange credit, customer withdrawal or merchant refund.
func OpenStore(ctx context.Context, path string, policy StoragePolicy) (*Store, error) {
	policy = policy.normalized()
	db, e := financialdb.Open(ctx, path, "exchange", "", policy.sqlOptions(), policy.limits.migration)
	if e != nil {
		return nil, storeError(e)
	}
	s := &Store{&storeState{db: db, policy: policy}}
	if e = s.atomic(ctx, false, func(*sqlite.Tx) error { return nil }); e != nil {
		s.Close()
		return nil, e
	}
	return s, nil
}
func storeError(err error) error {
	var typed *sdk.Error
	if errors.As(err, &typed) && typed.Code() == sdk.RESOURCE_LIMIT_EXCEEDED {
		out, _ := sdk.New(sdk.STORAGE_ERROR, sdk.Options{Outcome: typed.Outcome(), Cause: typed})
		return out
	}
	return err
}
func one(tx *sqlite.Tx, sql string, args ...any) ([]any, error) {
	p, e := tx.Query(sql, 1, args...)
	if e != nil {
		return nil, e
	}
	if p.More {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if len(p.Rows) == 0 {
		return nil, nil
	}
	return p.Rows[0], nil
}
func integer(tx *sqlite.Tx, sql string, args ...any) (int64, error) {
	r, e := one(tx, sql, args...)
	if e != nil {
		return 0, e
	}
	if len(r) != 1 {
		return 0, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	n, ok := r[0].(int64)
	if !ok {
		return 0, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return n, nil
}
func eventIntegrity(tx *sqlite.Tx) (bool, error) {
	p, e := tx.Query("SELECT name,records FROM ex_storage_counts WHERE name IN ('ex_deposit_events','ex_event_positions','ex_event_consumers','ex_consumer_offsets','ex_wallets','ex_wallet_financial_epochs')", 6)
	if e != nil {
		return false, e
	}
	if p.More || len(p.Rows) != 6 {
		return false, nil
	}
	counts := map[string]int64{}
	for _, r := range p.Rows {
		if len(r) != 2 {
			return false, nil
		}
		name, ok := r[0].(string)
		count, good := r[1].(int64)
		if !ok || !good || count < 0 {
			return false, nil
		}
		counts[name] = count
	}
	if counts["ex_deposit_events"] != counts["ex_event_positions"] || counts["ex_event_consumers"] != counts["ex_consumer_offsets"] || counts["ex_wallets"] != counts["ex_wallet_financial_epochs"] {
		return false, nil
	}
	guard, e := one(tx, "SELECT high_water,status FROM ex_event_sequence_guard WHERE id=1")
	if e != nil {
		return false, e
	}
	maximum, e := integer(tx, "SELECT coalesce(max(sequence),0) FROM ex_event_positions")
	if e != nil {
		return false, e
	}
	minimum, e := one(tx, "SELECT min(sequence) FROM ex_event_positions")
	if e != nil {
		return false, e
	}
	if len(guard) != 2 || guard[1] != "READY" || guard[0] != maximum || len(minimum) != 1 {
		return false, nil
	}
	if minimum[0] != nil {
		n, ok := minimum[0].(int64)
		if !ok || n < 1 {
			return false, nil
		}
	}
	allocated, e := one(tx, "SELECT seq FROM sqlite_sequence WHERE name='ex_event_positions'")
	if e != nil {
		return false, e
	}
	if allocated == nil {
		if maximum != 0 {
			return false, nil
		}
	} else {
		n, ok := allocated[0].(int64)
		if !ok || n < maximum {
			return false, nil
		}
	}
	offset, e := one(tx, "SELECT 1 FROM ex_consumer_offsets WHERE cursor>? LIMIT 1", maximum)
	if e != nil {
		return false, e
	}
	return offset == nil, nil
}
func (s *Store) atomic(ctx context.Context, write bool, body func(*sqlite.Tx) error) error {
	if ctx == nil || body == nil {
		return invalid()
	}
	if s == nil || s.state == nil {
		return financial(sdk.STORAGE_ERROR)
	}
	state := s.state
	state.mu.RLock()
	defer state.mu.RUnlock()
	if state.closed {
		return financial(sdk.STORAGE_ERROR)
	}
	if write {
		if e := state.db.Space(); e != nil {
			return storeError(e)
		}
	}
	opCtx, cancel := context.WithTimeout(ctx, state.policy.limits.operation)
	defer cancel()
	start := time.Now()
	held := false
	callback := func(tx *sqlite.Tx) error {
		valid, e := eventIntegrity(tx)
		if e != nil {
			return e
		}
		if !valid {
			if write {
				_, e = tx.Exec("UPDATE ex_event_sequence_guard SET status='RECONCILIATION_REQUIRED' WHERE id=1")
				held = e == nil
				return e
			}
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return body(tx)
	}
	var e error
	if write {
		_, e = state.db.Transaction(opCtx, callback)
	} else {
		_, e = state.db.ReadTransaction(opCtx, callback)
	}
	state.transactions.Add(1)
	elapsed := uint64(time.Since(start) / time.Microsecond)
	state.lastMicros.Store(elapsed)
	for {
		old := state.maximumMicros.Load()
		if elapsed <= old || state.maximumMicros.CompareAndSwap(old, elapsed) {
			break
		}
	}
	if e != nil || held {
		state.failures.Add(1)
	}
	if held && e == nil {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return storeError(e)
}
func (s *Store) capacity(tx *sqlite.Tx, table string) error {
	maximum, configured := s.state.policy.limits.quotas[table]
	if !configured {
		return nil
	}
	n, e := integer(tx, "SELECT records FROM ex_storage_counts WHERE name=?", table)
	if e != nil {
		return e
	}
	if n < 0 || n >= maximum {
		return financial(sdk.STORAGE_ERROR)
	}
	return nil
}
func (s *Store) Policy() StoragePolicy {
	if s == nil || s.state == nil {
		return StoragePolicy{}
	}
	return s.state.policy
}
func (s *Store) Closed() bool {
	if s == nil || s.state == nil {
		return true
	}
	s.state.mu.RLock()
	defer s.state.mu.RUnlock()
	return s.state.closed
}
func (s *Store) Close() error {
	if s == nil || s.state == nil {
		return nil
	}
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if s.state.closed {
		return nil
	}
	s.state.closed = true
	return s.state.db.Close()
}
func (s *Store) String() string               { return "ExchangeStore([CONTENTS REDACTED])" }
func (s *Store) GoString() string             { return s.String() }
func (s *Store) MarshalJSON() ([]byte, error) { return nil, invalid() }
