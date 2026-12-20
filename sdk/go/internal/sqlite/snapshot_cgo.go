//go:build cgo && linux

// SPDX-License-Identifier: MIT
package sqlite

/*
#include <sqlite3.h>
#include <stdlib.h>
*/
import "C"
import (
	"context"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"os"
	"time"
	"unsafe"
)

func snapshotOptions(o SnapshotOptions) (SnapshotOptions, error) {
	if o.MaximumBytes == 0 {
		o.MaximumBytes = 1073741824
	}
	if o.PagesPerStep == 0 {
		o.PagesPerStep = 128
	}
	if o.MinimumFreeBytes == 0 && !o.AllowZeroMinimumFree {
		o.MinimumFreeBytes = 67108864
	}
	if o.MaximumBytes < 1048576 || o.MaximumBytes > 1<<50 || o.PagesPerStep < 1 || o.PagesPerStep > 4096 || o.MinimumFreeBytes > 1<<63-1 {
		return o, failure.New(sdk.INVALID_PARAMETER)
	}
	return o, nil
}

// Snapshot copies a consistent source read transaction through sqlite3_backup.
// It creates a new destination exclusively and never shells out to an application.
func (db *DB) Snapshot(ctx context.Context, path string, options SnapshotOptions) error {
	_, e := db.ReadTransaction(ctx, func(tx *Tx) error { return tx.Snapshot(path, options) })
	return e
}

// Snapshot retains the exact current transaction view and native resources until
// every dispatched page-copy call finishes. A canceled call publishes no success.
// A partially written destination is an owned private artifact, never a backup.
func (t *Tx) Snapshot(path string, options SnapshotOptions) error {
	if t == nil {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.active || t.db == nil || t.ctx == nil {
		return failure.New(sdk.STORAGE_ERROR)
	}
	o, e := snapshotOptions(options)
	if e != nil {
		return e
	}
	if path == t.db.Path() {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	page, e := t.db.query(t.ctx, "PRAGMA page_size", 1, nil)
	if e != nil {
		return e
	}
	count, e := t.db.query(t.ctx, "PRAGMA page_count", 1, nil)
	if e != nil {
		return e
	}
	if len(page.Rows) != 1 || len(count.Rows) != 1 {
		return failure.New(sdk.STORAGE_ERROR)
	}
	pageBytes, ok := page.Rows[0][0].(int64)
	pages, pok := count.Rows[0][0].(int64)
	if !ok || !pok || pageBytes < 512 || pageBytes > 65536 || pages < 1 || pages > o.MaximumBytes/pageBytes {
		return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	target, e := Open(t.ctx, path, Options{Mode: Exclusive, MaximumDatabaseBytes: o.MaximumBytes, MinimumFreeBytes: o.MinimumFreeBytes, AllowZeroMinimumFree: true, Timeout: t.db.state.options.Timeout})
	if e != nil {
		return e
	}
	defer target.Close()
	ctx, release, e := target.enter(t.ctx)
	if e != nil {
		return e
	}
	defer release()
	name := C.CString("main")
	defer C.free(unsafe.Pointer(name))
	backup := C.sqlite3_backup_init(target.state.ptr, name, t.db.state.ptr, name)
	if backup == nil {
		return failure.New(sdk.STORAGE_ERROR)
	}
	finished := false
	defer func() {
		if !finished {
			C.sqlite3_backup_finish(backup)
		}
	}()
	for {
		if ctx.Err() != nil {
			return storage(ctx, m.NotSubmitted)
		}
		if e = target.Space(); e != nil {
			return e
		}
		code := C.sqlite3_backup_step(backup, C.int(o.PagesPerStep))
		total := int64(C.sqlite3_backup_pagecount(backup))
		if total < 0 || total > o.MaximumBytes/pageBytes {
			return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		if code == C.SQLITE_DONE {
			break
		}
		if code != C.SQLITE_OK && code != C.SQLITE_BUSY && code != C.SQLITE_LOCKED {
			return &EngineError{int(code), storage(ctx, m.NotSubmitted)}
		}
		if code != C.SQLITE_OK {
			timer := time.NewTimer(time.Millisecond)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return storage(ctx, m.NotSubmitted)
			}
		}
	}
	code := C.sqlite3_backup_finish(backup)
	finished = true
	if code != C.SQLITE_OK {
		return &EngineError{int(code), storage(ctx, m.NotSubmitted)}
	}
	if ctx.Err() != nil {
		return storage(ctx, m.NotSubmitted)
	}
	stat, _, e := private(path, Existing)
	if e != nil {
		return e
	}
	if stat.Size() < 4096 || stat.Size() > o.MaximumBytes {
		return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	file, e := os.Open(path)
	if e != nil {
		return failure.New(sdk.STORAGE_ERROR)
	}
	opened, e := file.Stat()
	if e == nil && !os.SameFile(stat, opened) {
		e = failure.New(sdk.STORAGE_ERROR)
	}
	if e == nil {
		e = file.Sync()
	}
	closeError := file.Close()
	if e != nil || closeError != nil {
		return failure.New(sdk.STORAGE_ERROR)
	}
	return nil
}
