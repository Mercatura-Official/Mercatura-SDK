// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

func TestWebhookCrashChild(t *testing.T) {
	root := os.Getenv("SDK10_WEBHOOK_CRASH_DIRECTORY")
	if root == "" {
		t.Skip("owned notification crash child explicitly requested")
	}
	ctx := context.Background()
	_, service, stream, _, _, _ := notificationFixture(t, 128)
	createEventInvoice(t, service, "interrupted-original-event")
	secrets := notificationCollection(t, "notify", 30)
	endpoint, e := NewWebhookEndpoint(os.Getenv("SDK10_WEBHOOK_CRASH_URL"), WebhookEndpointOptions{PermittedPrivateIPs: []string{"127.0.0.1"}})
	if e != nil {
		t.Fatal(e)
	}
	ca, e := os.ReadFile(filepath.Join(root, "owned-ca.pem"))
	if e != nil {
		t.Fatal(e)
	}
	transport, e := NewPinnedWebhookHTTPS(endpoint, PinnedWebhookOptions{TrustedCA: ca})
	if e != nil {
		t.Fatal(e)
	}
	defer transport.Close()
	if e = RegisterWebhook(ctx, stream, "crash-original", endpoint, "notify", WebhookRetryPolicy{}, true); e != nil {
		t.Fatal(e)
	}
	dispatcher, e := NewWebhookDispatcher(ctx, stream, "crash-original", secrets, WebhookDispatcherOptions{Transport: transport, Clock: func(context.Context) (int64, error) { return 1700000000, nil }})
	if e != nil {
		t.Fatal(e)
	}
	defer dispatcher.Close()
	merchantLiveWrite(t, filepath.Join(root, "READY.json"), map[string]any{"owner": "SDK10_WEBHOOK_SIGKILL", "nonce": os.Getenv("SDK10_WEBHOOK_CRASH_NONCE"), "stage": "BEFORE_EXPLICIT_STEP"})
	_, e = dispatcher.Step(ctx, 1)
	t.Fatal("owned parent failed to kill original dispatched sender", e)
}

func TestWebhookSIGKILLAfterReceiverCommitRetainsAttemptAndDeduplicatesRetry(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("durable notification qualification requires cgo")
	}
	base := os.Getenv("SDK10_WEBHOOK_PROCESS_ROOT")
	if base == "" {
		base = t.TempDir()
	}
	if e := os.MkdirAll(base, 0700); e != nil {
		t.Fatal(e)
	}
	root, e := os.MkdirTemp(base, "owned-")
	if e != nil {
		t.Fatal(e)
	}
	var nonce [16]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		t.Fatal(e)
	}
	text := hex.EncodeToString(nonce[:])
	merchantLiveWrite(t, filepath.Join(root, "OWNER.json"), map[string]any{"owner": "SDK10_WEBHOOK_SIGKILL", "nonce": text})
	receiver, _, _, _, _, _ := notificationFixture(t, 128)
	ctx := context.Background()
	secrets := notificationCollection(t, "notify", 30)
	inbox, e := NewWebhookInbox(ctx, receiver, "merchant-a", "notification-tests", "notify", secrets, true)
	if e != nil {
		t.Fatal(e)
	}
	var clock atomic.Int64
	clock.Store(1700000000)
	var calls atomic.Int64
	arrived := make(chan struct{}, 1)
	_, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, e := io.ReadAll(r.Body)
		if e != nil {
			t.Error(e)
			return
		}
		now := clock.Load()
		record, e := inbox.Accept(r.Context(), r.Header, body, &now)
		if e != nil {
			t.Error("owned receiver authentication/persistence", e)
			w.WriteHeader(400)
			return
		}
		if calls.Add(1) == 1 {
			arrived <- struct{}{}
			<-r.Context().Done()
			return
		}
		if !record.Duplicate() {
			t.Error("restarted sender lost original receiver identity")
		}
		w.WriteHeader(204)
	}))
	if e = os.WriteFile(filepath.Join(root, "owned-ca.pem"), ca, 0600); e != nil {
		t.Fatal(e)
	}
	record, e := endpoint.Record()
	if e != nil {
		t.Fatal(e)
	}
	executable, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	log, e := os.OpenFile(filepath.Join(root, "child.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer log.Close()
	child := exec.Command(executable, "-test.run=^TestWebhookCrashChild$", "-test.v", "-test.timeout=60s")
	child.Env = append(os.Environ(), "SDK10_WEBHOOK_CRASH_DIRECTORY="+root, "SDK10_WEBHOOK_CRASH_NONCE="+text, "SDK10_WEBHOOK_CRASH_URL="+record["url"].(string))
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
	select {
	case <-arrived:
	case e := <-done:
		ended = true
		t.Fatal("owned sender ended before durable remote receipt", e)
	case <-time.After(15 * time.Second):
		t.Fatal("owned sender did not reach receiver commit")
	}
	ready := merchantLiveRead(t, filepath.Join(root, "READY.json"))
	if ready["nonce"] != text {
		t.Fatal("owned child marker mismatch")
	}
	if e = child.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	e = <-done
	ended = true
	var exit *exec.ExitError
	if !errors.As(e, &exit) {
		t.Fatal("actual killed sender process missing", e)
	}
	status, ok := exit.Sys().(syscall.WaitStatus)
	if !ok || status.Signal() != syscall.SIGKILL {
		t.Fatal("actual SIGKILL not observed")
	}
	owner, e := exchange.OpenStore(ctx, filepath.Join(root, "exchange.sqlite"), exchange.StoragePolicy{})
	if e != nil {
		t.Fatal("sender durable reopen", e)
	}
	defer owner.Close()
	profile, _ := network.New(network.Regtest, network.Options{})
	identity, _ := exchange.NewIdentity("notification-tests", profile)
	store, e := NewStore(ctx, owner, identity)
	if e != nil {
		t.Fatal(e)
	}
	eventIdentity, e := EventIdentity(store, "merchant-a")
	if e != nil {
		t.Fatal(e)
	}
	eventStore, e := events.OpenStore(ctx, filepath.Join(root, "events.sqlite"), eventIdentity, events.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer eventStore.Close()
	stream, e := NewEventStream(ctx, store, "merchant-a", eventStore)
	if e != nil {
		t.Fatal(e)
	}
	transport := webhookPostFixture(t, endpoint, ca)
	dispatcher, e := NewWebhookDispatcher(ctx, stream, "crash-original", secrets, WebhookDispatcherOptions{Transport: transport, Clock: func(context.Context) (int64, error) { return clock.Load(), nil }})
	if e != nil {
		t.Fatal(e)
	}
	defer dispatcher.Close()
	e = store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT state,attempts FROM m_delivery WHERE instance=? AND merchant=? AND subscription=?", store.instance, "merchant-a", "crash-original")
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != "SENDING" || row[1] != int64(1) {
			return invalid()
		}
		return nil
	})
	if e != nil {
		t.Fatal("crash erased durable dispatched attempt", e)
	}
	pending, e := inbox.Pending(ctx, 0, 128)
	if e != nil || len(pending) != 1 {
		t.Fatal("crash incorrectly proved non-delivery", e)
	}
	originalSequence, originalID, originalBody := pending[0].Sequence(), pending[0].EventID(), string(pending[0].ExactBody())
	clock.Store(1700000016)
	out, e := dispatcher.Step(ctx, 1)
	if e != nil || len(out) != 1 || out[0].State != "DEFERRED" || out[0].NextAt == nil || *out[0].NextAt != 1700000031 || calls.Load() != 1 {
		t.Fatal("interrupted lease ignored approved retry delay", out, e)
	}
	clock.Store(1700000031)
	out, e = dispatcher.Step(ctx, 1)
	if e != nil || len(out) != 1 || out[0].State != "ACKED" || out[0].Attempts != 2 || out[0].EventID != originalID || calls.Load() != 2 {
		t.Fatal("restarted original notification retry", out, e)
	}
	pending, e = inbox.Pending(ctx, 0, 128)
	if e != nil || len(pending) != 1 || pending[0].Sequence() != originalSequence || string(pending[0].ExactBody()) != originalBody {
		t.Fatal("process interruption duplicated receiver effect", e)
	}
	merchantLiveWrite(t, filepath.Join(root, "RESULT.json"), map[string]any{"status": "PASS", "actual_sigkill": true, "child_pid": child.Process.Pid, "stage": "SENDING_AFTER_REMOTE_INBOX_COMMIT", "original_event_and_body_preserved": true, "receiver_pending_effects": 1, "original_attempts": 2, "automatic_financial_action": false, "native_memory_safety_claim": false})
}
