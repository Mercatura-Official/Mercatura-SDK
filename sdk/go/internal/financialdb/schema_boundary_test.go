// SPDX-License-Identifier: MIT
package financialdb

import (
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestConcurrentInitializationUsesOneAcceptedSchema(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	dir := ownedDirectory(t, "concurrent-init")
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "exchange.sqlite")
	var workers sync.WaitGroup
	failures := make(chan error, 8)
	for range 8 {
		workers.Go(func() {
			db, e := Open(context.Background(), path, "exchange", "", sqlite.Options{}, time.Minute)
			if e != nil {
				failures <- e
				return
			}
			db.Close()
		})
	}
	workers.Wait()
	close(failures)
	for e := range failures {
		t.Error(e)
	}
	db, e := Open(context.Background(), path, "exchange", "", sqlite.Options{}, time.Minute)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	p, e := db.Query(context.Background(), "SELECT count(*) FROM ex_event_sequence_guard", 1)
	if e != nil || p.Rows[0][0] != int64(1) {
		t.Fatal("initialization duplicated durable sentinel", e)
	}
}
func TestCurrentSchemaObjectsAndApplicationCannotBeSilentlyRepaired(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	for name, sql := range map[string]string{"extra_object": "CREATE TABLE __sdk10_unapproved_object(id INTEGER)", "missing_index": "DROP INDEX ex_financial_state", "foreign_application": "PRAGMA application_id=1", "future_version": "PRAGMA user_version=23"} {
		t.Run(name, func(t *testing.T) {
			dir := ownedDirectory(t, "schema-boundary")
			os.Chmod(dir, 0700)
			path := filepath.Join(dir, "exchange.sqlite")
			db, e := Open(context.Background(), path, "exchange", "", sqlite.Options{}, time.Minute)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = db.Exec(context.Background(), sql); e != nil {
				t.Fatal(e)
			}
			db.Close()
			opened, e := Open(context.Background(), path, "exchange", "", sqlite.Options{}, time.Minute)
			if e == nil {
				opened.Close()
				t.Fatal("current schema silently accepted or repaired")
			}
			if !errors.Is(e, sdk.UNQUALIFIED_COMPATIBILITY) {
				t.Fatal("incompatible schema lost shared identifier", e)
			}
		})
	}
}
func TestCancellationBeforeDatabaseDispatchCreatesNoFile(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	path := filepath.Join(dir, "cancelled.sqlite")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if db, e := Open(ctx, path, "exchange", "", sqlite.Options{}, time.Minute); !errors.Is(e, sdk.REQUEST_CANCELLED) {
		if db != nil {
			db.Close()
		}
		t.Fatal("pre-dispatch cancellation misclassified", e)
	}
	if _, e := os.Lstat(path); !os.IsNotExist(e) {
		t.Fatal("cancelled constructor created durable state", e)
	}
}
