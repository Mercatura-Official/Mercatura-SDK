// SPDX-License-Identifier: MIT
package sqlite

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

func TestSQLiteNativeSnapshotPreservesExactSchemaValuesAndExclusiveDestination(t *testing.T) {
	source := owned(t)
	ctx := context.Background()
	if _, e := source.Exec(ctx, "CREATE TABLE durable(id INTEGER PRIMARY KEY,payload BLOB,units TEXT)"); e != nil {
		t.Fatal(e)
	}
	if _, e := source.Exec(ctx, "INSERT INTO durable VALUES(1,?,?)", []byte{0, 255, 9}, "11999999999999999988"); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(filepath.Dir(source.Path()), "snapshot.sqlite")
	if e := source.Snapshot(ctx, path, SnapshotOptions{PagesPerStep: 1}); e != nil {
		t.Fatal(e)
	}
	snapshot, e := Open(ctx, path, Options{Mode: Existing})
	if e != nil {
		t.Fatal(e)
	}
	defer snapshot.Close()
	if e = snapshot.Integrity(ctx); e != nil {
		t.Fatal(e)
	}
	page, e := snapshot.Query(ctx, "SELECT id,hex(payload),units FROM durable", 1)
	if e != nil || len(page.Rows) != 1 || page.Rows[0][0] != int64(1) || page.Rows[0][1] != "00FF09" || page.Rows[0][2] != "11999999999999999988" {
		t.Fatal(page, e)
	}
	if _, e = source.Exec(ctx, "INSERT INTO durable VALUES(2,?,?)", []byte{1}, "1"); e != nil {
		t.Fatal(e)
	}
	page, e = snapshot.Query(ctx, "SELECT count(*) FROM durable", 1)
	if e != nil || page.Rows[0][0] != int64(1) {
		t.Fatal("snapshot changed after live source write", page, e)
	}
	before, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = source.Snapshot(ctx, path, SnapshotOptions{}); e == nil {
		t.Fatal("existing snapshot overwritten")
	}
	after, e := os.ReadFile(path)
	if e != nil || string(after) != string(before) {
		t.Fatal("exclusive snapshot failure changed original", e)
	}
}
func TestSQLiteSnapshotBoundsAndCancellationDoNotClaimCompleteCopy(t *testing.T) {
	source := owned(t)
	ctx := context.Background()
	if _, e := source.Exec(ctx, "CREATE TABLE large(id INTEGER PRIMARY KEY,payload BLOB)"); e != nil {
		t.Fatal(e)
	}
	if _, e := source.Exec(ctx, "WITH RECURSIVE n(i) AS(VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<512) INSERT INTO large SELECT i,zeroblob(65536) FROM n"); e != nil {
		t.Fatal(e)
	}
	dir := filepath.Dir(source.Path())
	bounded := filepath.Join(dir, "bounded.sqlite")
	if e := source.Snapshot(ctx, bounded, SnapshotOptions{MaximumBytes: 1048576}); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("snapshot size bound", e)
	}
	if _, e := os.Lstat(bounded); !os.IsNotExist(e) {
		t.Fatal("oversized source created destination", e)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	path := filepath.Join(dir, "preadmission.sqlite")
	if e := source.Snapshot(canceled, path, SnapshotOptions{}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if _, e := os.Lstat(path); !os.IsNotExist(e) {
		t.Fatal("predispatch cancellation wrote destination", e)
	}
	active, cancel := context.WithCancel(ctx)
	defer cancel()
	path = filepath.Join(dir, "interrupted.sqlite")
	done := make(chan error, 1)
	go func() { done <- source.Snapshot(active, path, SnapshotOptions{PagesPerStep: 1}) }()
	deadline := time.Now().Add(5 * time.Second)
	observed := false
	for time.Now().Before(deadline) {
		if _, e := os.Lstat(path); e == nil {
			observed = true
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !observed {
		t.Fatal("owned snapshot did not start")
	}
	cancel()
	if e := <-done; !errors.Is(e, context.Canceled) {
		t.Fatal("interrupted copy reported success", e)
	}
	if e := source.Integrity(ctx); e != nil {
		t.Fatal(e)
	}
	page, e := source.Query(ctx, "SELECT count(*) FROM large", 1)
	if e != nil || page.Rows[0][0] != int64(512) {
		t.Fatal("source altered by interrupted snapshot", page, e)
	}
}
