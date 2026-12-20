// SPDX-License-Identifier: MIT
package sqlite

import (
	"bytes"
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func owned(t *testing.T) *DB {
	t.Helper()
	if !Available() {
		t.Skip("SQLite unavailable in RPC-only build; native provider qualification runs with cgo")
	}
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	db, e := Open(context.Background(), filepath.Join(dir, "state.sqlite"), Options{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := db.Close(); e != nil {
			t.Error(e)
		}
	})
	return db
}
func TestSQLiteExactValuesAndBounds(t *testing.T) {
	db := owned(t)
	ctx := context.Background()
	if _, e := db.Exec(ctx, "CREATE TABLE exact_values(i INTEGER PRIMARY KEY,t TEXT,b BLOB)"); e != nil {
		t.Fatal(e)
	}
	for _, n := range []int64{-9223372036854775808, 0, 9223372036854775807} {
		if _, e := db.Exec(ctx, "INSERT INTO exact_values VALUES(?,?,?)", n, "18446744073709551615", []byte{0, 255, 1}); e != nil {
			t.Fatal(e)
		}
	}
	page, e := db.Query(ctx, "SELECT i,t,b FROM exact_values ORDER BY i", 3)
	if e != nil || page.More || len(page.Rows) != 3 || page.Rows[0][0].(int64) != -9223372036854775808 || page.Rows[2][0].(int64) != 9223372036854775807 || page.Rows[0][1] != "18446744073709551615" || !bytes.Equal(page.Rows[0][2].([]byte), []byte{0, 255, 1}) {
		t.Fatal("exact integer/blob mapping", page, e)
	}
	page, e = db.Query(ctx, "SELECT i FROM exact_values ORDER BY i", 2)
	if e != nil || !page.More || len(page.Rows) != 2 {
		t.Fatal("bounded sentinel", e)
	}
	if _, e = db.Exec(ctx, "INSERT INTO exact_values VALUES(?,?,?)", uint64(18446744073709551615), "bad", []byte{}); e == nil {
		t.Fatal("wide unsigned silently narrowed")
	}
	if _, e = db.Query(ctx, "SELECT CAST(1 AS REAL)", 1); e == nil {
		t.Fatal("float accounting silently accepted")
	}
	if e = db.Integrity(ctx); e != nil {
		t.Fatal(e)
	}
}
func TestSQLiteTransactionsRollbackCommitAndPanic(t *testing.T) {
	db := owned(t)
	ctx := context.Background()
	_, e := db.Exec(ctx, "CREATE TABLE claims(id TEXT PRIMARY KEY)")
	if e != nil {
		t.Fatal(e)
	}
	abort := errors.New("synthetic rollback")
	status, e := db.Transaction(ctx, func(tx *Tx) error {
		_, e := tx.Exec("INSERT INTO claims VALUES(?)", "rollback")
		if e != nil {
			return e
		}
		return abort
	})
	if !errors.Is(e, abort) || status.Committed || !status.RolledBack {
		t.Fatal("rollback proof", status, e)
	}
	status, e = db.Transaction(ctx, func(tx *Tx) error { _, e := tx.Exec("INSERT INTO claims VALUES(?)", "committed"); return e })
	if e != nil || !status.Committed {
		t.Fatal("commit proof", status, e)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("panic suppressed")
			}
		}()
		_, _ = db.Transaction(ctx, func(tx *Tx) error {
			if _, e := tx.Exec("INSERT INTO claims VALUES(?)", "panicked"); e != nil {
				t.Fatal(e)
			}
			panic("owned fixture")
		})
	}()
	page, e := db.Query(ctx, "SELECT id FROM claims", 10)
	if e != nil || len(page.Rows) != 1 || page.Rows[0][0] != "committed" {
		t.Fatal("panic left active changes", page, e)
	}
}
func TestSQLiteActualCancellationAndPostInterruptUse(t *testing.T) {
	db := owned(t)
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	_, e := db.Query(ctx, "WITH RECURSIVE n(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM n WHERE x<1000000000) SELECT sum(x) FROM n", 1)
	if e == nil {
		t.Fatal("expensive query not interrupted")
	}
	var typed *sdk.Error
	if !errors.As(e, &typed) {
		t.Fatal("unstructured cancellation", e)
	}
	page, e := db.Query(context.Background(), "SELECT 1", 1)
	if e != nil || len(page.Rows) != 1 || page.Rows[0][0].(int64) != 1 {
		t.Fatal("interruption damaged connection", e)
	}
}
func TestSQLiteConcurrentClaims(t *testing.T) {
	db := owned(t)
	ctx := context.Background()
	if _, e := db.Exec(ctx, "CREATE TABLE claims(id TEXT PRIMARY KEY)"); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	results := make(chan bool, 16)
	for range 16 {
		wg.Go(func() { _, e := db.Exec(ctx, "INSERT INTO claims VALUES(?)", "permanent"); results <- e == nil })
	}
	wg.Wait()
	close(results)
	success := 0
	for ok := range results {
		if ok {
			success++
		}
	}
	if success != 1 {
		t.Fatal("duplicate financial claim", success)
	}
}
