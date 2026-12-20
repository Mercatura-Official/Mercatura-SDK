// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/journalaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func TestSealedJournalLeaseRejectsZeroPermitAndDrainsCompletedEvidence(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("owned SQLite journal requires cgo")
	}
	ctx := context.Background()
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "journal.sqlite")
	journal, e := NewJournal(ctx, path, JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = journal.LeaseOwned(journalaccess.Permit{}); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("zero permit", e)
	}
	scope, e := journal.LeaseOwned(journalaccess.Controller())
	if e != nil {
		t.Fatal(e)
	}
	closed := make(chan error, 1)
	go func() { closed <- journal.Close() }()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		journal.mu.Lock()
		closing := journal.closing
		journal.mu.Unlock()
		if closing {
			break
		}
		time.Sleep(time.Millisecond)
	}
	evidence := map[string]any{"scope": map[string]any{"wallet_id": "owned-public-fixture"}, "operation": "owned-evidence", "raw": "00", "txid": "public-only"}
	if e = scope.Prepare(ctx, "mca6:owned-evidence", "broadcast", evidence); e != nil {
		t.Fatal("accepted lease lost after external close", e)
	}
	if e = scope.Record(ctx, "mca6:owned-evidence", "COMPLETED"); e != nil {
		t.Fatal(e)
	}
	select {
	case e := <-closed:
		t.Fatal("journal closed before owned evidence lease ended", e)
	default:
	}
	if e = scope.Close(); e != nil {
		t.Fatal(e)
	}
	if e = <-closed; e != nil {
		t.Fatal(e)
	}
	if _, e = scope.Evidence(ctx, "mca6:owned-evidence"); e == nil {
		t.Fatal("closed scope reused")
	}
	reopened, e := NewJournal(ctx, path, JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	record, e := reopened.Evidence(ctx, "mca6:owned-evidence")
	if e != nil || record == nil || record.State != "COMPLETED" {
		t.Fatal(record, e)
	}
}
