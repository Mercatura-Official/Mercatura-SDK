// SPDX-License-Identifier: MIT
// Package sqlite binds the already approved SQLite engine. It is internal, owns
// private local files and explicit native resources, and never authorizes spending.
package sqlite

import (
	"context"
	"errors"
	"sync"
	"time"
)

type OpenMode uint8

const (
	CreateOrOpen OpenMode = iota
	Exclusive
	Existing
)

type Options struct {
	BusyMilliseconds, CacheKiB, MaximumValueBytes, MaximumQueryBytes int
	MaximumDatabaseBytes                                             int64
	MinimumFreeBytes                                                 uint64
	Timeout                                                          time.Duration
	Mode                                                             OpenMode
	AllowZeroMinimumFree, NoBusyWait                                 bool
}

// EngineError retains a numeric SQLite disposition without exposing SQL, bound
// values or database contents. Shared SDK errors remain discoverable by wrapping.
type EngineError struct {
	status int
	cause  error
}

func (e *EngineError) Error() string { return e.cause.Error() }
func (e *EngineError) Unwrap() error { return e.cause }
func (e *EngineError) Code() int     { return e.status }
func IsConstraint(err error) bool {
	var e *EngineError
	return errors.As(err, &e) && e.status&255 == 19
}

func DefaultOptions() Options {
	return Options{BusyMilliseconds: 5000, CacheKiB: 8192, MaximumValueBytes: 32 << 20, MaximumQueryBytes: 64 << 20, MinimumFreeBytes: 64 << 20, Timeout: 60 * time.Second}
}

type DB struct{ state *backend }
type Result struct {
	Changes, LastInsertID int64
	Committed             bool
}
type Page struct {
	Rows [][]any
	More bool
}

// TransactionResult records positive completion evidence. Both false means no
// proof from this return value. SQLite can automatically roll back an interrupted
// write before explicit rollback; callers must not infer commit or rollback from
// cancellation alone and may establish state through a subsequent owned read.
type TransactionResult struct{ Committed, RolledBack bool }
type Tx struct {
	db     *DB
	ctx    context.Context
	mu     sync.Mutex
	active bool
}

type DiskUsage struct{ TotalBytes, FreeBytes uint64 }

// SnapshotOptions bounds a read-consistent offline SQLite copy, not live database
// interchange. The destination must be a new file in an owned private directory.
type SnapshotOptions struct {
	MaximumBytes         int64
	PagesPerStep         int
	MinimumFreeBytes     uint64
	AllowZeroMinimumFree bool
}
