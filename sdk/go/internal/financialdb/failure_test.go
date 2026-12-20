// SPDX-License-Identifier: MIT
package financialdb

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"os"
	osExec "os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHistoricalEventConsumerPrefixAndGap(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	manifest := os.Getenv("SDK10_STORAGE_EVENT_MANIFEST")
	if manifest == "" {
		t.Skip("maintainer-owned legacy event context runs separately")
	}
	raw, e := os.ReadFile(manifest)
	if e != nil {
		t.Fatal(e)
	}
	var fixtures struct {
		Files []struct{ Kind, File, SHA256 string }
	}
	if e = json.Unmarshal(raw, &fixtures); e != nil || len(fixtures.Files) != 2 {
		t.Fatal("event fixtures", e)
	}
	for _, fixture := range fixtures.Files {
		t.Run(fixture.Kind, func(t *testing.T) {
			path, digest := fixturePath(t, fixture.File)
			if digest != fixture.SHA256 {
				t.Fatal("event source hash changed")
			}
			db, e := Open(context.Background(), path, "exchange", "", sqlite.Options{}, time.Minute)
			if fixture.Kind == "gap" {
				if e == nil {
					db.Close()
					t.Fatal("incomplete event prefix silently accepted")
				}
				if !errors.Is(e, sdk.UNQUALIFIED_COMPATIBILITY) {
					t.Fatal("gap lost compatibility error", e)
				}
				before, e := sqlite.Open(context.Background(), path, sqlite.Options{Mode: sqlite.Existing})
				if e != nil {
					t.Fatal(e)
				}
				defer before.Close()
				p, e := before.Query(context.Background(), "PRAGMA user_version", 1)
				if e != nil || len(p.Rows) != 1 || p.Rows[0][0] != int64(8) {
					t.Fatal("failed gap migration did not roll back", e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			defer db.Close()
			p, e := db.Query(context.Background(), "SELECT consumer,cursor FROM ex_consumer_offsets ORDER BY consumer", 2)
			if e != nil || p.More || len(p.Rows) != 2 || p.Rows[0][0] != "first" || p.Rows[0][1] != int64(2) || p.Rows[1][0] != "second" || p.Rows[1][1] != int64(1) {
				t.Fatal("legacy consumer replay positions changed", e)
			}
			p, e = db.Query(context.Background(), "SELECT event,event_sequence,deliveries FROM ex_replay_pending ORDER BY event_sequence", 2)
			if e != nil || p.More || len(p.Rows) != 2 || p.Rows[0][0] != "event1" || p.Rows[0][1] != int64(1) || p.Rows[0][2] != int64(1) || p.Rows[1][0] != "event2" || p.Rows[1][1] != int64(2) || p.Rows[1][2] != int64(1) {
				t.Fatal("pending durable replay changed", e)
			}
			p, e = db.Query(context.Background(), "SELECT sum(units) FROM ex_deposits", 1)
			if e != nil || p.Rows[0][0] != int64(27021597764222979) {
				t.Fatal("wide exact historical accounting changed", e)
			}
		})
	}
}

type observingExecutor struct {
	executor
	after func(executor, string) error
}

func (o observingExecutor) Exec(sql string, args ...any) (sqlite.Result, error) {
	r, e := o.executor.Exec(sql, args...)
	if e == nil && o.after != nil {
		e = o.after(o.executor, sql)
	}
	return r, e
}
func crashFixture(t testing.TB, kind string) (historicalFixture, string) {
	t.Helper()
	manifest := os.Getenv("SDK10_STORAGE_FIXTURE_MANIFEST")
	if manifest == "" {
		t.Skip("owned historical process-failure qualification executes separately")
	}
	raw, e := os.ReadFile(manifest)
	if e != nil {
		t.Fatal(e)
	}
	var record struct{ Fixtures []historicalFixture }
	if e = json.Unmarshal(raw, &record); e != nil {
		t.Fatal(e)
	}
	wanted := 4
	if kind == "exchange" {
		wanted = 8
	}
	for _, f := range record.Fixtures {
		if f.Kind == kind && f.Version == wanted {
			path, digest := fixturePath(t, f.File)
			if digest != f.SHA256 {
				t.Fatal("owned historical source changed")
			}
			return f, path
		}
	}
	t.Fatal("missing owned crash fixture")
	return historicalFixture{}, ""
}
func executeMigration(ctx context.Context, db *sqlite.DB, c catalogue, s storeSchema, kind string, version int, observer func(executor, string) error) (sqlite.TransactionResult, error) {
	if kind == "wallet" {
		for _, sql := range []string{"PRAGMA foreign_keys=OFF", "PRAGMA legacy_alter_table=ON"} {
			if _, e := db.Exec(ctx, sql); e != nil {
				return sqlite.TransactionResult{}, e
			}
		}
	}
	return db.Transaction(ctx, func(tx *sqlite.Tx) error {
		observed := observingExecutor{tx, observer}
		var e error
		if kind == "wallet" {
			e = migrateWallet(observed, c, s, version, "")
		} else {
			e = migrateExchange(observed, c, s, version)
		}
		if e != nil {
			return e
		}
		return exec(observed, fmt.Sprintf("PRAGMA user_version=%d", s.Version))
	})
}
func mutationTarget(kind, sql string) bool {
	if kind == "wallet" {
		return sql == "ALTER TABLE wallet_addresses RENAME TO __sdk7_previous_addresses"
	}
	return strings.HasPrefix(sql, "CREATE TABLE ex_consumer_offsets ")
}
func TestOwnedMigrationProcessChild(t *testing.T) {
	path := os.Getenv("SDK10_MIGRATION_CHILD")
	if path == "" {
		t.Skip("owned process helper; parent establishes interruption evidence")
	}
	kind := os.Getenv("SDK10_MIGRATION_KIND")
	if kind != "wallet" && kind != "exchange" {
		t.Fatal("invalid owned helper kind")
	}
	marker, e := os.ReadFile(filepath.Join(filepath.Dir(path), "OWNER"))
	if e != nil || string(marker) != os.Getenv("SDK10_MIGRATION_OWNER") {
		t.Fatal("owned helper marker mismatch", e)
	}
	db, e := sqlite.Open(context.Background(), path, sqlite.Options{Mode: sqlite.Existing})
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	c := schemaCatalogue(t)
	version := 4
	if kind == "exchange" {
		version = 8
	}
	_, e = executeMigration(context.Background(), db, c, c.Stores[kind], kind, version, func(_ executor, sql string) error {
		if mutationTarget(kind, sql) {
			fmt.Println("SDK10_OWNED_MUTATION_DISPATCHED")
			select {}
		}
		return nil
	})
	t.Fatal("owned process fixture did not reach interruption boundary", e)
}
func TestActualProcessTerminationDuringHistoricalMigration(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	for _, kind := range []string{"wallet", "exchange"} {
		t.Run(kind, func(t *testing.T) {
			fixture, path := crashFixture(t, kind)
			owner := fmt.Sprintf("sdk10-owned-%d-%d", os.Getpid(), time.Now().UnixNano())
			if e := os.WriteFile(filepath.Join(filepath.Dir(path), "OWNER"), []byte(owner), 0600); e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			command := osExec.CommandContext(ctx, os.Args[0], "-test.run=^TestOwnedMigrationProcessChild$", "-test.timeout=14s")
			command.Env = append(os.Environ(), "SDK10_MIGRATION_CHILD="+path, "SDK10_MIGRATION_KIND="+kind, "SDK10_MIGRATION_OWNER="+owner)
			pipe, e := command.StdoutPipe()
			if e != nil {
				t.Fatal(e)
			}
			var stderr strings.Builder
			command.Stderr = &stderr
			if e = command.Start(); e != nil {
				t.Fatal(e)
			}
			observed := false
			scanner := bufio.NewScanner(pipe)
			for scanner.Scan() {
				if scanner.Text() == "SDK10_OWNED_MUTATION_DISPATCHED" {
					observed = true
					break
				}
			}
			if !observed {
				command.Wait()
				t.Fatal("owned child never dispatched historical mutation", stderr.String())
			}
			if e = command.Process.Kill(); e != nil {
				t.Fatal(e)
			}
			if e = command.Wait(); e == nil {
				t.Fatal("owned child was not actually killed")
			}
			original, e := sqlite.Open(context.Background(), path, sqlite.Options{Mode: sqlite.Existing})
			if e != nil {
				t.Fatal("rollback-journal recovery", e)
			}
			p, e := original.Query(context.Background(), "PRAGMA user_version", 1)
			if e != nil || p.Rows[0][0] != int64(fixture.Version) {
				t.Fatal("killed migration committed partial version", e)
			}
			c := schemaCatalogue(t)
			_, e = original.ReadTransaction(context.Background(), func(tx *sqlite.Tx) error {
				actual, e := existing(tx, "")
				if kind == "exchange" {
					actual, e = existing(tx, "table")
				}
				if e != nil {
					return e
				}
				expected, e := texts(c, c.Stores[kind].History[fmt.Sprint(fixture.Version)])
				if e != nil {
					return e
				}
				if !matches(actual, expected) {
					t.Fatal("killed migration lost original schema objects")
				}
				return nil
			})
			original.Close()
			if e != nil {
				t.Fatal(e)
			}
			completed, e := Open(context.Background(), path, kind, "", sqlite.Options{}, time.Minute)
			if e != nil {
				t.Fatal("actual killed migration could not resume", e)
			}
			completed.Close()
			t.Log("owned process killed after real SQL mutation; original schema recovered and migration resumed")
		})
	}
}
func TestActualMigrationSQLFailureRollsBackOriginalSchema(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	for _, kind := range []string{"wallet", "exchange"} {
		t.Run(kind, func(t *testing.T) {
			fixture, path := crashFixture(t, kind)
			db, e := sqlite.Open(context.Background(), path, sqlite.Options{Mode: sqlite.Existing})
			if e != nil {
				t.Fatal(e)
			}
			defer db.Close()
			c := schemaCatalogue(t)
			injected := false
			result, e := executeMigration(context.Background(), db, c, c.Stores[kind], kind, fixture.Version, func(tx executor, sql string) error {
				if mutationTarget(kind, sql) {
					injected = true
					_, e := tx.Exec("INSERT INTO __sdk10_owned_missing_table VALUES(1)")
					return e
				}
				return nil
			})
			if !injected || e == nil || result.Committed || !result.RolledBack {
				t.Fatal("migration SQL failure lacked actual rollback", e)
			}
			p, e := db.Query(context.Background(), "PRAGMA user_version", 1)
			if e != nil || p.Rows[0][0] != int64(fixture.Version) {
				t.Fatal("SQL failure changed version", e)
			}
		})
	}
}
