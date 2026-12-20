// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestJournalOwnedInterruptionChild(t *testing.T) {
	mode := os.Getenv("SDK10_JOURNAL_PROCESS_CHILD")
	if mode == "" {
		t.Skip("owned interruption child helper; parent qualifies actual process kills")
	}
	path := os.Getenv("SDK10_JOURNAL_PROCESS_DATABASE")
	marker := os.Getenv("SDK10_JOURNAL_PROCESS_MARKER")
	j, e := NewJournal(context.Background(), path, JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer j.Close()
	wait := func() {
		if e := os.WriteFile(marker, []byte("durable checkpoint"), 0600); e != nil {
			t.Fatal(e)
		}
		for {
			time.Sleep(time.Second)
		}
	}
	switch mode {
	case "uncommitted":
		_, e = j.db.Transaction(context.Background(), func(tx *sqlite.Tx) error {
			if _, e := tx.Exec("INSERT INTO operations VALUES ('interrupted','sign','{}','uncommitted','PREPARED')"); e != nil {
				return e
			}
			wait()
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	case "committed":
		if e = j.prepareHeld(context.Background(), "interrupted", "sign", map[string]any{"scope": nil, "raw": "original"}); e != nil {
			t.Fatal(e)
		}
		if e = j.saveResultHeld(context.Background(), "interrupted", "signrawtransactionwithwallet", map[string]any{"hex": "010203", "complete": true}); e != nil {
			t.Fatal(e)
		}
		wait()
	default:
		t.Fatal("unknown owned mode")
	}
}
func TestJournalActualProcessInterruption(t *testing.T) {
	for _, mode := range []string{"uncommitted", "committed"} {
		t.Run(mode, func(t *testing.T) {
			path := journalPath(t)
			j, e := NewJournal(context.Background(), path, JournalPolicy{})
			if e != nil {
				t.Fatal(e)
			}
			if e = j.Close(); e != nil {
				t.Fatal(e)
			}
			marker := filepath.Join(filepath.Dir(path), "child-marker")
			command := exec.Command(os.Args[0], "-test.run=^TestJournalOwnedInterruptionChild$", "-test.timeout=30s")
			command.Env = append(os.Environ(), "SDK10_JOURNAL_PROCESS_CHILD="+mode, "SDK10_JOURNAL_PROCESS_DATABASE="+path, "SDK10_JOURNAL_PROCESS_MARKER="+marker)
			if e = command.Start(); e != nil {
				t.Fatal(e)
			}
			waited := false
			t.Cleanup(func() {
				if !waited {
					command.Process.Kill()
					command.Wait()
				}
			})
			deadline := time.Now().Add(10 * time.Second)
			for {
				if _, e = os.Stat(marker); e == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("owned child did not reach actual transaction interruption point")
				}
				time.Sleep(5 * time.Millisecond)
			}
			if e = command.Process.Kill(); e != nil {
				t.Fatal(e)
			}
			_ = command.Wait()
			waited = true
			reopened, e := NewJournal(context.Background(), path, JournalPolicy{})
			if e != nil {
				t.Fatal("reopen after real process interruption", e)
			}
			defer reopened.Close()
			record, e := reopened.Evidence(context.Background(), "interrupted")
			if e != nil {
				t.Fatal(e)
			}
			status, e := reopened.StorageStatus(context.Background())
			if e != nil {
				t.Fatal(e)
			}
			if mode == "uncommitted" {
				if record != nil || status.Operations != 0 {
					t.Fatal("uncommitted transaction survived kill")
				}
			} else {
				artifact, e := reopened.ResultEvidence(context.Background(), "interrupted")
				if e != nil || record == nil || record.State != "PREPARED" || artifact["hex"] != "010203" || status.Operations != 1 || !status.Unresolved {
					t.Fatal("committed signing evidence lost or false rollback", e)
				}
			}
		})
	}
}
