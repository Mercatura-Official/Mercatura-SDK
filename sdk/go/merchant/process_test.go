// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

func TestMerchantActualCrashChild(t *testing.T) {
	root := os.Getenv("SDK10_MERCHANT_CRASH_DIRECTORY")
	if root == "" {
		t.Skip("owned crash child explicitly requested")
	}
	stage := os.Getenv("SDK10_MERCHANT_CRASH_STAGE")
	ctx := context.Background()
	ready := map[string]any{"stage": stage}
	switch stage {
	case "INVOICE_COMMITTED":
		s, service, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
		invoice := createEventInvoice(t, service, "crash-original-invoice")
		record, e := invoice.CanonicalRecord()
		if e != nil {
			t.Fatal(e)
		}
		allocation, found, e := s.Allocation(ctx, "merchant-a", invoice.id)
		if e != nil || !found {
			t.Fatal(e)
		}
		ready["invoice"] = record
		ready["invoice_id"] = invoice.id
		ready["allocation_operation"] = allocation.OperationID()
		ready["address"] = invoice.address.String()
	case "REFUND_VALIDATED":
		service, _, invoice, limits, rate := refundControllerFixture(t)
		claim := prepareRefund(t, service, invoice, "crash-original-refund", 60, limits)
		signRefund(t, service, "crash-original-refund", claim, rate)
		row, found, e := service.store.owner.Withdrawal(ctx, service.store.instance, claim.OperationID())
		if e != nil || !found || row.State() != "VALIDATED" {
			t.Fatal(e)
		}
		ready["invoice_id"] = invoice.id
		ready["operation"] = claim.OperationID()
		ready["token"] = claim.Token()
		ready["raw_synthetic_marker"] = row.SignedOrConstructedBytes()
		ready["reserved_units"] = row.ReservedUnits()
	default:
		t.Fatal("unknown owned crash stage")
	}
	merchantLiveWrite(t, filepath.Join(root, "READY.json"), ready)
	<-time.After(60 * time.Second)
	t.Fatal("owned parent failed to interrupt child")
}

func TestMerchantSIGKILLRetainsPermanentInvoicesBudgetsClaimsAndOutbox(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("qualified SQLite requires cgo")
	}
	base := os.Getenv("SDK10_MERCHANT_PROCESS_ROOT")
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
	for _, stage := range []string{"INVOICE_COMMITTED", "REFUND_VALIDATED"} {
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
			merchantLiveWrite(t, filepath.Join(root, "OWNER.json"), map[string]any{"owner": "SDK10_MERCHANT_SIGKILL", "nonce": text})
			log, e := os.OpenFile(filepath.Join(root, "child.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				t.Fatal(e)
			}
			defer log.Close()
			child := exec.Command(executable, "-test.run=^TestMerchantActualCrashChild$", "-test.v", "-test.timeout=90s")
			child.Env = append(os.Environ(), "SDK10_MERCHANT_CRASH_DIRECTORY="+root, "SDK10_MERCHANT_CRASH_NONCE="+text, "SDK10_MERCHANT_CRASH_STAGE="+stage)
			child.Stdout = log
			child.Stderr = log
			if e = child.Start(); e != nil {
				t.Fatal(e)
			}
			done := make(chan error, 1)
			go func() { done <- child.Wait() }()
			ended := false
			defer func() {
				if !ended {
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
					ended = true
					t.Fatal("child exited before durable interruption", e)
				case <-deadline.C:
					t.Fatal("child did not reach durable stage")
				case <-ticker.C:
					if _, e := os.Stat(filepath.Join(root, "READY.json")); e == nil {
						ready = merchantLiveRead(t, filepath.Join(root, "READY.json"))
						break wait
					}
				}
			}
			if e = child.Process.Kill(); e != nil {
				t.Fatal(e)
			}
			e = <-done
			ended = true
			var exit *exec.ExitError
			if !errors.As(e, &exit) {
				t.Fatal("actual process kill missing", e)
			}
			status, ok := exit.Sys().(syscall.WaitStatus)
			if !ok || status.Signal() != syscall.SIGKILL {
				t.Fatal("actual SIGKILL not observed")
			}
			owner, e := exchange.OpenStore(context.Background(), filepath.Join(root, "exchange.sqlite"), exchange.StoragePolicy{})
			if e != nil {
				t.Fatal("durable reopen", e)
			}
			defer owner.Close()
			profile, _ := network.New(network.Regtest, network.Options{})
			identity, _ := exchange.NewIdentity("merchant-tests", profile)
			store, e := NewStore(context.Background(), owner, identity)
			if e != nil {
				t.Fatal(e)
			}
			reader, e := NewInvoiceReader(context.Background(), store, "merchant-a")
			if e != nil {
				t.Fatal(e)
			}
			invoice, found, e := reader.Get(context.Background(), ready["invoice_id"].(string))
			if e != nil || !found {
				t.Fatal("permanent invoice lost", e)
			}
			allocation, found, e := store.Allocation(context.Background(), "merchant-a", invoice.id)
			if e != nil || !found || allocation.state != "READY" || allocation.address.String() != invoice.address.String() {
				t.Fatal("permanent ownership lost", e)
			}
			if stage == "INVOICE_COMMITTED" {
				if allocation.OperationID() != ready["allocation_operation"] || invoice.address.String() != ready["address"] {
					t.Fatal("original issuance replaced")
				}
				record, e := invoice.CanonicalRecord()
				if e != nil || !same(record, ready["invoice"]) {
					t.Fatal("original invoice changed", e)
				}
			} else {
				operation := ready["operation"].(string)
				row, found, e := owner.Withdrawal(context.Background(), store.instance, operation)
				if e != nil || !found || row.State() != "VALIDATED" || row.SignedOrConstructedBytes() != ready["raw_synthetic_marker"] || row.ReservedUnits() < 1 {
					t.Fatal("durable original financial claim lost", e)
				}
				if _, e = owner.ClaimWithdrawal(context.Background(), store.instance, operation); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
					t.Fatal("killed financial claim replayed", e)
				}
				e = store.atomic(context.Background(), false, func(tx *sqlite.Tx) error {
					refunds, e := one(tx, "SELECT state,engine_operation FROM m_refunds WHERE instance=? AND merchant=? AND id=?", store.instance, "merchant-a", "crash-original-refund")
					if e != nil {
						return e
					}
					if len(refunds) != 2 || refunds[0] != "VALIDATED" || refunds[1] != operation {
						return invalid()
					}
					// Permanent budget evidence remains, even with no application response.
					name, e := recordHash([]any{"merchant-a", invoice.id})
					if e != nil {
						return e
					}
					_, budget, e := store.checkpoint(tx, "merchant-a", "refund-budget-"+name, nil)
					if e != nil {
						return e
					}
					if budget["reserved"] != "60" || budget["submitted"] != "0" {
						return invalid()
					}
					return nil
				})
				if e != nil {
					t.Fatal("durable invoice refund budget lost", e)
				}
			}
			e = store.atomic(context.Background(), false, func(tx *sqlite.Tx) error {
				n, e := counter(tx, "SELECT COUNT(*) FROM m_outbox WHERE instance=? AND merchant=?", store.instance, "merchant-a")
				if e != nil {
					return e
				}
				if n < 1 {
					return invalid()
				}
				return nil
			})
			if e != nil {
				t.Fatal("permanent outbox lost", e)
			}
			merchantLiveWrite(t, filepath.Join(root, "RESULT.json"), map[string]any{"status": "PASS", "stage": stage, "actual_sigkill": true, "child_pid": child.Process.Pid, "permanent_invoice_ownership_and_outbox": true, "financial_marker_only_no_crypto_validity_claim": stage == "REFUND_VALIDATED", "native_memory_safety_claim": false})
		})
	}
}
