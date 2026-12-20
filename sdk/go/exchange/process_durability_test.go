// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestExchangeProcessKillChild(t *testing.T) {
	root := os.Getenv("SDK10_EXCHANGE_CRASH_DIRECTORY")
	if root == "" {
		t.Skip("owned crash child not requested")
	}
	w := withdrawalControllers(t)
	claim := prepareWithdrawal(t, w)
	ctx := context.Background()
	mode := os.Getenv("SDK10_EXCHANGE_CRASH_STAGE")
	if mode == "SUBMISSION_PREPARED" {
		submission, e := w.service.journalID(claim.operation, "broadcast")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.f.store.TransitionWithdrawal(ctx, w.service.instance, claim, []string{"VALIDATED"}, mode, WithdrawalUpdate{Submission: &submission}); e != nil {
			t.Fatal(e)
		}
	} else if mode != "VALIDATED" {
		t.Fatal("unknown crash stage")
	}
	row, _, e := w.f.store.Withdrawal(ctx, w.service.instance, claim.operation)
	if e != nil {
		t.Fatal(e)
	}
	treasuryLiveWrite(t, filepath.Join(root, "READY.json"), map[string]any{"stage": row.state, "operation": claim.operation, "token": claim.token, "raw": row.raw, "txid": row.txid, "wtxid": row.wtxid, "reserved": row.reserved, "instance": w.service.instance})
	<-time.After(60 * time.Second)
	t.Fatal("owned parent did not interrupt child")
}

func TestExchangeActualSIGKILLPreservesOriginalSigningClaimsAndPreparedEvidence(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("owned crash SQLite requires cgo")
	}
	base := os.Getenv("SDK10_EXCHANGE_PROCESS_ROOT")
	if base == "" {
		base = t.TempDir()
	}
	if e := os.MkdirAll(base, 0700); e != nil {
		t.Fatal(e)
	}
	executable, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, stage := range []string{"VALIDATED", "SUBMISSION_PREPARED"} {
		t.Run(stage, func(t *testing.T) {
			root, e := os.MkdirTemp(base, "owned-")
			if e != nil {
				t.Fatal(e)
			}
			var nonce [16]byte
			if _, e = rand.Read(nonce[:]); e != nil {
				t.Fatal(e)
			}
			text := hex.EncodeToString(nonce[:])
			treasuryLiveWrite(t, filepath.Join(root, "OWNER.json"), map[string]any{"owner": "SDK10_EXCHANGE_SIGKILL", "nonce": text})
			log, e := os.OpenFile(filepath.Join(root, "child.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				t.Fatal(e)
			}
			defer log.Close()
			child := exec.Command(executable, "-test.run=^TestExchangeProcessKillChild$", "-test.v", "-test.timeout=90s")
			child.Env = append(os.Environ(), "SDK10_EXCHANGE_CRASH_DIRECTORY="+root, "SDK10_EXCHANGE_CRASH_NONCE="+text, "SDK10_EXCHANGE_CRASH_STAGE="+stage)
			child.Stdout = log
			child.Stderr = log
			if e = child.Start(); e != nil {
				t.Fatal(e)
			}
			done := make(chan error, 1)
			go func() { done <- child.Wait() }()
			killed := false
			defer func() {
				if !killed {
					child.Process.Kill()
					<-done
				}
			}()
			deadline := time.NewTimer(45 * time.Second)
			defer deadline.Stop()
			ticker := time.NewTicker(25 * time.Millisecond)
			defer ticker.Stop()
			var ready map[string]any
		wait:
			for {
				select {
				case e := <-done:
					killed = true
					t.Fatal("owned child ended before interruption", e)
				case <-deadline.C:
					t.Fatal("owned child did not reach durable stage")
				case <-ticker.C:
					raw, e := os.ReadFile(filepath.Join(root, "READY.json"))
					if e == nil {
						_ = raw
						ready = treasuryLiveRead(t, filepath.Join(root, "READY.json"))
						break wait
					}
				}
			}
			if e = child.Process.Kill(); e != nil {
				t.Fatal(e)
			}
			e = <-done
			killed = true
			var exit *exec.ExitError
			if !errors.As(e, &exit) {
				t.Fatal("actual process kill not observed", e)
			}
			store, e := OpenStore(context.Background(), filepath.Join(root, "exchange.sqlite"), StoragePolicy{})
			if e != nil {
				t.Fatal("reopen after kill", e)
			}
			defer store.Close()
			instance := ready["instance"].(string)
			operation := ready["operation"].(string)
			row, found, e := store.Withdrawal(context.Background(), instance, operation)
			if e != nil || !found || row.state != stage || row.raw != ready["raw"] || row.txid != ready["txid"] || row.wtxid != ready["wtxid"] || row.reserved < 1 {
				t.Fatal("original durable state lost", e)
			}
			if _, e = store.ClaimWithdrawal(context.Background(), instance, operation); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
				t.Fatal("killed worker claim replayed", e)
			}
			claim, e := NewOperationClaim(operation, ready["token"].(string))
			if e != nil {
				t.Fatal(e)
			}
			if stage == "SUBMISSION_PREPARED" {
				if row.submission == "" {
					t.Fatal("prepared journal identity lost")
				}
				if e = store.CancelWithdrawal(context.Background(), instance, claim); e == nil {
					t.Fatal("missing local response treated as non-submission")
				}
			}
			journal, e := transactions.NewJournal(context.Background(), filepath.Join(root, "journal.sqlite"), transactions.JournalPolicy{})
			if e != nil {
				t.Fatal(e)
			}
			defer journal.Close()
			digest, e := recordDigest([]any{instance, "owned-node", operation, "sign"})
			if e != nil {
				t.Fatal(e)
			}
			artifact, e := journal.ResultEvidence(context.Background(), "sdk4-wd-"+digest)
			if e != nil || artifact["hex"] != row.raw {
				t.Fatal("completed original signature response lost", e)
			}
			summary := map[string]any{"status": "PASS", "stage": stage, "actual_sigkill": true, "child_pid": child.Process.Pid, "original_signed_evidence_retained": true, "permanent_claim_retained": true, "no_financial_replay": true, "native_memory_safety_claim": false}
			raw, e := json.MarshalIndent(summary, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(root, "RESULT.json"), raw, 0600); e != nil {
				t.Fatal(e)
			}
		})
	}
}
