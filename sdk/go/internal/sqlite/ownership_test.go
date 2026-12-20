// SPDX-License-Identifier: MIT
package sqlite

import (
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"os"
	"path/filepath"
	"testing"
)

func TestExplicitFileModesAndPermanentFileIdentity(t *testing.T) {
	db := owned(t)
	path := db.Path()
	db.Close()
	ctx := context.Background()
	if duplicate, e := Open(ctx, path, Options{Mode: Exclusive}); e == nil {
		duplicate.Close()
		t.Fatal("exclusive ownership overwritten")
	}
	missing := filepath.Join(filepath.Dir(path), "absent.sqlite")
	if created, e := Open(ctx, missing, Options{Mode: Existing}); e == nil {
		created.Close()
		t.Fatal("existing mode created a file")
	}
	if _, e := os.Lstat(missing); !os.IsNotExist(e) {
		t.Fatal("failed open mutated absent path", e)
	}
	alias := filepath.Join(filepath.Dir(path), "hardlink.sqlite")
	if e := os.Link(path, alias); e != nil {
		t.Fatal(e)
	}
	for _, file := range []string{path, alias} {
		if opened, e := Open(ctx, file, Options{Mode: Existing}); e == nil {
			opened.Close()
			t.Fatal("multiple names for durable state accepted")
		}
	}
	if e := os.Remove(alias); e != nil {
		t.Fatal(e)
	}
	valid, e := Open(ctx, path, Options{Mode: Existing})
	if e != nil {
		t.Fatal(e)
	}
	valid.Close()
}
func TestExistingRecordsRemainReadableUnderWritePressure(t *testing.T) {
	db := owned(t)
	ctx := context.Background()
	if _, e := db.Exec(ctx, "CREATE TABLE retained(id INTEGER PRIMARY KEY,data BLOB)"); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(ctx, "INSERT INTO retained VALUES(1,?)", []byte("original signed evidence")); e != nil {
		t.Fatal(e)
	}
	path := db.Path()
	db.Close()
	pressured, e := Open(ctx, path, Options{Mode: Existing, MinimumFreeBytes: ^uint64(0)})
	if e != nil {
		t.Fatal("existing evidence hidden by pressure", e)
	}
	defer pressured.Close()
	if e = pressured.Space(); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("write pressure not enforced", e)
	}
	p, e := pressured.Query(ctx, "SELECT data FROM retained WHERE id=1", 1)
	if e != nil || len(p.Rows) != 1 {
		t.Fatal("original evidence unreadable", e)
	}
}
func TestConstraintTranslationRetainsSafeRegistryAndEngineCode(t *testing.T) {
	db := owned(t)
	ctx := context.Background()
	if _, e := db.Exec(ctx, "CREATE TABLE permanent(id TEXT PRIMARY KEY)"); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(ctx, "INSERT INTO permanent VALUES(?)", "owned identity"); e != nil {
		t.Fatal(e)
	}
	_, e := db.Exec(ctx, "INSERT INTO permanent VALUES(?)", "owned identity")
	if !IsConstraint(e) || !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("structured uniqueness failure lost", e)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, e = db.Exec(cancelled, "INSERT INTO permanent VALUES(?)", "owned identity")
	if IsConstraint(e) || !errors.Is(e, sdk.REQUEST_CANCELLED) {
		t.Fatal("stale engine code overrode cancellation", e)
	}
}
