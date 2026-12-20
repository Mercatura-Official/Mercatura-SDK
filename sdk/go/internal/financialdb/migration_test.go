// SPDX-License-Identifier: MIT
package financialdb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type historicalFixture struct {
	Kind         string
	Version      int
	File, SHA256 string
	Snapshot     map[string]struct {
		Columns []string
		Rows    [][]json.RawMessage
	}
	Highwater *int64 `json:"wallet_address_highwater"`
}

func schemaCatalogue(t testing.TB) catalogue {
	t.Helper()
	var c catalogue
	if e := json.Unmarshal([]byte(schemaJSON), &c); e != nil {
		t.Fatal(e)
	}
	return c
}
func fixturePath(t testing.TB, source string) (string, string) {
	t.Helper()
	root, e := filepath.Abs("../../../..")
	if e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(root, source)
	raw, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(raw)
	dir := ownedDirectory(t, "migration")
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	target := filepath.Join(dir, "owned.sqlite")
	if e = os.WriteFile(target, raw, 0600); e != nil {
		t.Fatal(e)
	}
	return target, hex.EncodeToString(sum[:])
}
func ownedDirectory(t testing.TB, label string) string {
	t.Helper()
	root := os.Getenv("SDK10_STORAGE_OUTPUT_ROOT")
	if root == "" {
		return t.TempDir()
	}
	if !filepath.IsAbs(root) {
		t.Fatal("persistent evidence root must be absolute")
	}
	dir, e := os.MkdirTemp(root, label+"-")
	if e != nil {
		t.Fatal(e)
	}
	t.Log("retained owned storage fixture", dir)
	return dir
}
func snapshotValue(t testing.TB, raw json.RawMessage) any {
	t.Helper()
	var tagged map[string]string
	if json.Unmarshal(raw, &tagged) == nil {
		if v, ok := tagged["integer"]; ok {
			n, e := json.Number(v).Int64()
			if e != nil {
				t.Fatal(e)
			}
			return n
		}
		if v, ok := tagged["bytes"]; ok {
			b, e := hex.DecodeString(v)
			if e != nil {
				t.Fatal(e)
			}
			return b
		}
	}
	var v any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if e := decoder.Decode(&v); e != nil {
		t.Fatal(e)
	}
	return v
}
func TestAll36AcceptedHistoricalFinancialSchemas(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("historical SQLite qualification requires cgo")
	}
	manifest := os.Getenv("SDK10_STORAGE_FIXTURE_MANIFEST")
	if manifest == "" {
		t.Skip("maintainer-owned historical fixture context executes separately")
	}
	data, e := os.ReadFile(manifest)
	if e != nil {
		t.Fatal(e)
	}
	var record struct{ Fixtures []historicalFixture }
	if e = json.Unmarshal(data, &record); e != nil || len(record.Fixtures) != 36 {
		t.Fatal("historical inventory", e)
	}
	for _, fixture := range record.Fixtures {
		t.Run(fmt.Sprintf("%s-v%d", fixture.Kind, fixture.Version), func(t *testing.T) {
			path, digest := fixturePath(t, fixture.File)
			if digest != fixture.SHA256 {
				t.Fatal("historical source changed")
			}
			db, e := Open(context.Background(), path, fixture.Kind, "", sqlite.Options{}, 120*time.Second)
			if e != nil {
				t.Fatal("historical migration", e)
			}
			defer db.Close()
			for name, snapshot := range fixture.Snapshot {
				query := "SELECT "
				for i, column := range snapshot.Columns {
					if i > 0 {
						query += ","
					}
					query += column
				}
				query += " FROM " + name
				if fixture.Kind == "wallet" && fixture.Version < 6 && name == "wallet_checkpoints" {
					query += " WHERE name!='__sdk6_bootstrap'"
				}
				query += " ORDER BY rowid"
				page, e := db.Query(context.Background(), query, 128)
				if e != nil || page.More || len(page.Rows) != len(snapshot.Rows) {
					t.Fatalf("historical %s row preservation: %v", name, e)
				}
				for i, row := range snapshot.Rows {
					for j, value := range row {
						expected := snapshotValue(t, value)
						if fixture.Kind == "wallet" && fixture.Version == 5 && name == "wallet_sync" {
							switch snapshot.Columns[j] {
							case "state":
								expected = "UNSYNCED"
							case "revision":
								expected = expected.(int64) + 1
							}
						}
						if !reflect.DeepEqual(page.Rows[i][j], expected) {
							t.Fatalf("historical %s.%s row %d changed", name, snapshot.Columns[j], i)
						}
					}
				}
			}
			if fixture.Highwater != nil {
				p, e := db.Query(context.Background(), "SELECT seq FROM sqlite_sequence WHERE name='wallet_addresses'", 1)
				if e != nil || len(p.Rows) != 1 || p.Rows[0][0] != *fixture.Highwater {
					t.Fatal("permanent issuance high-water mark changed", e)
				}
			}
			check, e := db.Query(context.Background(), "PRAGMA foreign_key_check", 1)
			if e != nil || len(check.Rows) != 0 {
				t.Fatal("migration foreign key failure", e)
			}
			if e = db.Close(); e != nil {
				t.Fatal(e)
			}
			reopened, e := Open(context.Background(), path, fixture.Kind, "", sqlite.Options{}, 120*time.Second)
			if e != nil {
				t.Fatal("historical restart", e)
			}
			reopened.Close()
		})
	}
}

func TestFreshFinancialSchemasAndIdentityRetention(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	identity := `{"kind":"WATCH_ONLY","network":{"genesis_hash":"8e238308efb3ba26e196469434c2ec80bda15e60e99db1032ccd750e7028f685","mercahash_v2_height":1,"mercaweave_height":120,"network":"regtest","signet_challenge":null,"witness_resource_height":null},"root_commitment":null,"wallet_id":"40000000-0000-4000-8000-000000000008"}`
	for _, kind := range []string{"wallet", "exchange"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			os.Chmod(dir, 0700)
			path := filepath.Join(dir, "state.sqlite")
			id := ""
			if kind == "wallet" {
				id = identity
			}
			db, e := Open(context.Background(), path, kind, id, sqlite.Options{}, time.Minute)
			if e != nil {
				t.Fatal(e)
			}
			db.Close()
			db, e = Open(context.Background(), path, kind, "", sqlite.Options{}, time.Minute)
			if e != nil {
				t.Fatal(e)
			}
			db.Close()
			if kind == "wallet" {
				if duplicate, e := Open(context.Background(), path, kind, identity, sqlite.Options{}, time.Minute); e == nil {
					duplicate.Close()
					t.Fatal("wallet identity reassigned")
				}
			}
		})
	}
}
