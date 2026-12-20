// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func journalPath(t *testing.T) string {
	t.Helper()
	if !sqlite.Available() {
		t.Skip("durable native SQLite journal qualification runs separately from cgo-disabled RPC")
	}
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	return filepath.Join(dir, "journal.sqlite")
}
func journal(t *testing.T) *Journal {
	t.Helper()
	j, e := NewJournal(context.Background(), journalPath(t), JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := j.Close(); e != nil {
			t.Error(e)
		}
	})
	return j
}
func TestJournalDurableClaimsEvidenceAndHold(t *testing.T) {
	j := journal(t)
	ctx := context.Background()
	evidence := map[string]any{"scope": map[string]any{"network": "regtest", "wallet": "scope+日本語", "height": int64(178)}, "raw": "010203"}
	if e := j.prepareHeld(ctx, "permanent:1", "broadcast", evidence); e != nil {
		t.Fatal(e)
	}
	if e := j.prepareHeld(ctx, "other:1", "broadcast", evidence); !errors.Is(e, sdk.RECONCILIATION_REQUIRED) {
		t.Fatal("unresolved hold", e)
	}
	if e := j.recordHeld(ctx, "permanent:1", "COMPLETED"); e != nil {
		t.Fatal(e)
	}
	if e := j.prepareHeld(ctx, "permanent:1", "broadcast", evidence); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("permanent duplicate", e)
	}
	record, e := j.Evidence(ctx, "permanent:1")
	if e != nil || record == nil || record.State != "COMPLETED" || record.Evidence()["raw"] != "010203" {
		t.Fatal("original evidence", e)
	}
	record.Evidence()["raw"] = "changed"
	again, e := j.Evidence(ctx, "permanent:1")
	if e != nil || again.Evidence()["raw"] != "010203" {
		t.Fatal("evidence alias")
	}
	if _, e = j.db.Exec(ctx, "DELETE FROM operations"); e == nil {
		t.Fatal("evidence deletion allowed")
	}
	if _, e = j.db.Exec(ctx, "UPDATE operations SET evidence='changed'"); e == nil {
		t.Fatal("evidence mutation allowed")
	}
	status, e := j.StorageStatus(ctx)
	if e != nil || status.Operations != 1 || status.Unresolved || status.Status == "" || status.DatabaseBytes < 1 || status.MaximumOperations != nil {
		t.Fatal("capacity metadata", status, e)
	}
	path := j.db.Path()
	if e = j.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := NewJournal(ctx, path, JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	record, e = reopened.Evidence(ctx, "permanent:1")
	if e != nil || record == nil || record.Evidence()["raw"] != "010203" {
		t.Fatal("reopen evidence", e)
	}
}
func TestJournalHistoricalSchemaVersions(t *testing.T) {
	for version := 0; version <= 3; version++ {
		t.Run(string(rune('0'+version)), func(t *testing.T) {
			path := journalPath(t)
			ctx := context.Background()
			db, e := sqlite.Open(ctx, path, sqlite.Options{})
			if e != nil {
				t.Fatal(e)
			}
			if version >= 1 {
				if _, e = db.Exec(ctx, journalSchema[0]); e != nil {
					t.Fatal(e)
				}
			}
			if version >= 2 {
				if _, e = db.Exec(ctx, journalSchema[1]); e != nil {
					t.Fatal(e)
				}
			}
			if version == 3 {
				if _, e = db.Exec(ctx, journalSchema[2]); e != nil {
					t.Fatal(e)
				}
				if _, e = db.Exec(ctx, "INSERT INTO journal_capacity VALUES (1,0)"); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = db.Exec(ctx, "PRAGMA user_version="+string(rune('0'+version))); e != nil {
				t.Fatal(e)
			}
			if e = db.Close(); e != nil {
				t.Fatal(e)
			}
			j, e := NewJournal(ctx, path, JournalPolicy{})
			if e != nil {
				t.Fatal(e)
			}
			defer j.Close()
			status, e := j.StorageStatus(ctx)
			if e != nil || status.SchemaVersion != 4 || status.Operations != 0 {
				t.Fatal("historical migration", e)
			}
		})
	}
}
func TestJournalConcurrentHandlesAndCloseDrain(t *testing.T) {
	path := journalPath(t)
	ctx := context.Background()
	first, e := NewJournal(ctx, path, JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer first.Close()
	second, e := NewJournal(ctx, path, JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer second.Close()
	results := make(chan bool, 2)
	var wg sync.WaitGroup
	for _, j := range []*Journal{first, second} {
		wg.Go(func() { results <- j.prepareHeld(ctx, "same", "sign", map[string]any{"scope": nil}) == nil })
	}
	wg.Wait()
	close(results)
	count := 0
	for ok := range results {
		if ok {
			count++
		}
	}
	if count != 1 {
		t.Fatal("duplicate durable claims", count)
	}
	release, e := first.retain()
	if e != nil {
		t.Fatal(e)
	}
	closed := make(chan error, 1)
	go func() { closed <- first.Close() }()
	select {
	case <-closed:
		t.Fatal("close released active financial lease")
	case <-time.After(10 * time.Millisecond):
	}
	release()
	select {
	case e := <-closed:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("close did not drain")
	}
	if _, e = first.retain(); e == nil {
		t.Fatal("closed journal accepted authority")
	}
}
func TestJournalRecoveryScopeAndUnknownSchemaFailClosed(t *testing.T) {
	j := journal(t)
	ctx := context.Background()
	scope := map[string]any{"network": "regtest", "wallet": nil, "mercaweave_height": int64(0)}
	if e := j.prepareHeld(ctx, "restore", "wallet_mutation", map[string]any{"scope": scope, "method": "restorewallet", "wallet": "restored日本語"}); e != nil {
		t.Fatal(e)
	}
	target := map[string]any{"network": "regtest", "wallet": "restored日本語", "mercaweave_height": int64(0)}
	found, e := j.HasRecoveryScope(ctx, target)
	if e != nil || !found {
		t.Fatal("restoration did not retain exact scope", e)
	}
	if e = j.recordHeld(ctx, "restore", "COMPLETED"); e != nil {
		t.Fatal(e)
	}
	if e = j.prepareHeld(ctx, "must-hold", "broadcast", map[string]any{"scope": target}); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("restoration implicitly established readiness", e)
	}
	if e = j.completeRecoveryHeld(ctx, target); e != nil {
		t.Fatal(e)
	}
	if _, e = j.db.Exec(ctx, "CREATE TABLE unrelated(id INTEGER)"); e != nil {
		t.Fatal(e)
	}
	path := j.db.Path()
	if e = j.Close(); e != nil {
		t.Fatal(e)
	}
	if bad, e := NewJournal(ctx, path, JournalPolicy{}); e == nil {
		bad.Close()
		t.Fatal("unknown schema object accepted")
	}
}
func TestJournalHistoricalRecordsAndSchemaObjectsPreserved(t *testing.T) {
	for version := 1; version <= 3; version++ {
		t.Run(string(rune('0'+version)), func(t *testing.T) {
			path := journalPath(t)
			ctx := context.Background()
			db, e := sqlite.Open(ctx, path, sqlite.Options{})
			if e != nil {
				t.Fatal(e)
			}
			for _, sql := range journalSchema[:version] {
				if _, e = db.Exec(ctx, sql); e != nil {
					t.Fatal(e)
				}
			}
			payload := "{\"raw\":\"retained-original\",\"scope\":{\"network\":\"regtest\",\"wallet\":\"historical\"}}"
			digest := sha256.Sum256([]byte(payload))
			if _, e = db.Exec(ctx, "INSERT INTO operations VALUES (?,?,?,?,?)", "historical", "broadcast", payload, hex.EncodeToString(digest[:]), "COMPLETED"); e != nil {
				t.Fatal(e)
			}
			if version >= 2 {
				if _, e = db.Exec(ctx, "INSERT INTO wallet_recovery VALUES (?)", "{\"network\":\"regtest\",\"wallet\":\"historical\"}"); e != nil {
					t.Fatal(e)
				}
			}
			if version == 3 {
				if _, e = db.Exec(ctx, "INSERT INTO journal_capacity VALUES (1,1)"); e != nil {
					t.Fatal(e)
				}
				for _, sql := range journalSchema[3:] {
					if _, e = db.Exec(ctx, sql); e != nil {
						t.Fatal(e)
					}
				}
			}
			if _, e = db.Exec(ctx, "PRAGMA user_version="+string(rune('0'+version))); e != nil {
				t.Fatal(e)
			}
			db.Close()
			journal, e := NewJournal(ctx, path, JournalPolicy{})
			if e != nil {
				t.Fatal(e)
			}
			defer journal.Close()
			record, e := journal.Evidence(ctx, "historical")
			if e != nil || record == nil || record.Digest != hex.EncodeToString(digest[:]) || record.State != "COMPLETED" || record.Evidence()["raw"] != "retained-original" {
				t.Fatal("historical identity/evidence changed", e)
			}
			status, e := journal.StorageStatus(ctx)
			if e != nil || status.Operations != 1 || status.SchemaVersion != 4 {
				t.Fatal("historical capacity identity changed", e)
			}
			objects, e := journal.db.Query(ctx, "SELECT sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%'", len(journalObjects))
			if e != nil || objects.More || len(objects.Rows) != len(journalObjects) {
				t.Fatal("exact schema-object preservation", e)
			}
			if version >= 2 {
				hold, e := journal.HasRecoveryScope(ctx, map[string]any{"network": "regtest", "wallet": "historical"})
				if e != nil || !hold {
					t.Fatal("historical recovery hold lost", e)
				}
			}
		})
	}
}
func TestJournalCurrentSchemaCannotSilentlyRecreateMissingSigningTable(t *testing.T) {
	path := journalPath(t)
	j, e := NewJournal(context.Background(), path, JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	j.Close()
	db, e := sqlite.Open(context.Background(), path, sqlite.Options{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(context.Background(), "DROP TABLE operation_results"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	if reopened, e := NewJournal(context.Background(), path, JournalPolicy{}); e == nil {
		reopened.Close()
		t.Fatal("missing current durable result table silently recreated")
	}
}
