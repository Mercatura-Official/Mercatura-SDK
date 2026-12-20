// SPDX-License-Identifier: MIT
// Package sqlite binds the already approved SQLite engine. It is internal, owns
// private local files and explicit native resources, and never authorizes spending.
package sqlite

import (
	"context"
	"sync"
	"time"
)

type Options struct {
	BusyMilliseconds, CacheKiB, MaximumValueBytes, MaximumQueryBytes int
	MaximumDatabaseBytes                                             int64
	MinimumFreeBytes                                                 uint64
	Timeout                                                          time.Duration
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
type TransactionResult struct{ Committed, RolledBack bool }
type Tx struct {
	db     *DB
	ctx    context.Context
	mu     sync.Mutex
	active bool
}

type DiskUsage struct{ TotalBytes, FreeBytes uint64 }
