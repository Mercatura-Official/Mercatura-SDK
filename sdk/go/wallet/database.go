// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/financialdb"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"sync"
	"sync/atomic"
)

// Database owns one private SQLite connection with permanent immutable wallet
// identity. Copies share state; Close revokes aliases and drains accepted calls.
// Zero is closed. It stores encrypted custody and public state, never plaintext keys.
type Database struct{ state *databaseState }
type databaseState struct {
	mu         sync.RWMutex
	closed     bool
	db         *sqlite.DB
	identity   Identity
	policy     StoragePolicy
	lifeMu     sync.Mutex
	closing    bool
	leases     sync.WaitGroup
	done       chan struct{}
	closeError error
}
type databaseLeaseKey struct{}
type databaseLease struct {
	state  *databaseState
	active atomic.Bool
}

// leaseContext keeps durable evidence writable until accepted financial work has
// retained completed bytes. Close revokes new leases and waits for existing ones.
func (d *Database) leaseContext(ctx context.Context) (context.Context, func(), error) {
	if ctx == nil {
		return nil, nil, walletError(sdk.INVALID_PARAMETER)
	}
	if d == nil || d.state == nil {
		return nil, nil, walletError(sdk.WALLET_NOT_LOADED)
	}
	s := d.state
	if lease, ok := ctx.Value(databaseLeaseKey{}).(*databaseLease); ok && lease.state == s {
		if !lease.active.Load() {
			return nil, nil, walletError(sdk.WALLET_NOT_LOADED)
		}
		return ctx, func() {}, nil
	}
	s.lifeMu.Lock()
	if s.closing {
		s.lifeMu.Unlock()
		return nil, nil, walletError(sdk.WALLET_NOT_LOADED)
	}
	s.leases.Add(1)
	s.lifeMu.Unlock()
	lease := &databaseLease{state: s}
	lease.active.Store(true)
	var once sync.Once
	return context.WithValue(ctx, databaseLeaseKey{}, lease), func() { once.Do(func() { lease.active.Store(false); s.leases.Done() }) }, nil
}

func walletError(code sdk.Code) error { return failure.New(code) }
func storeError(err error) error {
	if err == nil {
		return nil
	}
	if sqlite.IsConstraint(err) {
		return walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	var typed *sdk.Error
	if errors.As(err, &typed) && typed.Code() == sdk.STORAGE_ERROR {
		wrapped, _ := sdk.New(sdk.RESOURCE_LIMIT_EXCEEDED, sdk.Options{Outcome: typed.Outcome(), Cause: err})
		return wrapped
	}
	return err
}

// CreateDatabase exclusively creates a wallet file in an existing owned private
// directory. Existing files are never replaced, initialized or reassigned.
func CreateDatabase(ctx context.Context, path string, identity Identity, policy StoragePolicy) (*Database, error) {
	if !identity.Valid() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	encoded, e := identity.Encode()
	if e != nil {
		return nil, e
	}
	return openDatabase(ctx, path, encoded, policy)
}

// OpenDatabase opens an existing wallet, qualifies historical migrations and
// preserves its identity. Opening never establishes synchronization or readiness.
func OpenDatabase(ctx context.Context, path string, policy StoragePolicy) (*Database, error) {
	return openDatabase(ctx, path, "", policy)
}
func openDatabase(ctx context.Context, path, identity string, policy StoragePolicy) (*Database, error) {
	policy = policy.normalized()
	db, e := financialdb.Open(ctx, path, "wallet", identity, policy.sqlOptions(), policy.limits.migration)
	if e != nil {
		return nil, storeError(e)
	}
	p, e := db.Query(ctx, "SELECT id,CASE WHEN typeof(payload)='text' AND length(payload)<=4096 THEN payload ELSE NULL END FROM wallet_identity WHERE singleton=1", 1)
	if e != nil || p.More || len(p.Rows) != 1 {
		db.Close()
		if e != nil {
			return nil, storeError(e)
		}
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	payload, ok := p.Rows[0][1].(string)
	if !ok {
		db.Close()
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	id, e := DecodeIdentity(payload)
	if e != nil || id.WalletID() != p.Rows[0][0] {
		db.Close()
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return &Database{&databaseState{db: db, identity: id, policy: policy, done: make(chan struct{})}}, nil
}
func (d *Database) atomic(ctx context.Context, write bool, body func(*sqlite.Tx) error) error {
	if ctx == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	if d == nil || d.state == nil {
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	ctx, release, e := d.leaseContext(ctx)
	if e != nil {
		return e
	}
	defer release()
	s := d.state
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	opCtx, cancel := context.WithTimeout(ctx, s.policy.limits.operation)
	defer cancel()
	if write {
		if e := s.db.Space(); e != nil {
			return storeError(e)
		}
	}
	if write {
		_, e = s.db.Transaction(opCtx, body)
	} else {
		_, e = s.db.ReadTransaction(opCtx, body)
	}
	return storeError(e)
}
func dbOne(tx *sqlite.Tx, sql string, args ...any) ([]any, error) {
	p, e := tx.Query(sql, 1, args...)
	if e != nil {
		return nil, e
	}
	if p.More {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if len(p.Rows) == 0 {
		return nil, nil
	}
	return p.Rows[0], nil
}
func (d *Database) Identity() (Identity, error) {
	if d == nil || d.state == nil {
		return Identity{}, walletError(sdk.WALLET_NOT_LOADED)
	}
	d.state.mu.RLock()
	defer d.state.mu.RUnlock()
	if d.state.closed {
		return Identity{}, walletError(sdk.WALLET_NOT_LOADED)
	}
	return d.state.identity, nil
}
func (d *Database) Closed() bool {
	if d == nil || d.state == nil {
		return true
	}
	d.state.lifeMu.Lock()
	defer d.state.lifeMu.Unlock()
	return d.state.closing
}
func (d *Database) Close() error {
	if d == nil || d.state == nil {
		return nil
	}
	s := d.state
	s.lifeMu.Lock()
	if s.closing {
		done := s.done
		s.lifeMu.Unlock()
		<-done
		return s.closeError
	}
	s.closing = true
	s.lifeMu.Unlock()
	s.leases.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.closeError = s.db.Close()
	close(s.done)
	return s.closeError
}
func (d *Database) Policy() StoragePolicy {
	if d == nil || d.state == nil {
		return StoragePolicy{}
	}
	return d.state.policy
}
func (d *Database) StorageStatus(ctx context.Context) (StorageStatus, error) {
	var status StorageStatus
	e := d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		size, e := dbOne(tx, "PRAGMA page_size")
		if e != nil {
			return e
		}
		count, e := dbOne(tx, "PRAGMA page_count")
		if e != nil {
			return e
		}
		if len(size) != 1 || len(count) != 1 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		page, ok := size[0].(int64)
		if !ok || page < 1 || page > 65536 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		pages, ok := count[0].(int64)
		if !ok || pages < 0 || pages > 4294967294 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		disk, e := d.state.db.DiskUsage()
		if e != nil {
			return e
		}
		p := d.state.policy.limits
		status = StorageStatus{SchemaVersion: 16, Status: "OK", DatabaseBytes: page * pages, MaximumDatabaseBytes: p.maximum, FilesystemFreeBytes: disk.FreeBytes, UsedPercentKnown: p.maximum != 0, CacheKiB: p.cache, PageSize: p.page, MaximumPageSize: p.maximumPage, Retention: "Permanent ownership, authorization and signed/submission evidence; no automatic eviction"}
		if p.maximum != 0 {
			status.UsedPercent = status.DatabaseBytes * 100 / p.maximum
		}
		if disk.FreeBytes < uint64(p.minimum) || status.UsedPercentKnown && status.UsedPercent >= int64(p.critical) {
			status.Status = "CRITICAL"
		} else if status.UsedPercentKnown && status.UsedPercent >= int64(p.warning) {
			status.Status = "WARNING"
		}
		return nil
	})
	return status, e
}
