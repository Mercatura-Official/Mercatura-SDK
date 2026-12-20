// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
)

func notificationFixture(t *testing.T, maximumPending int) (*Store, *InvoiceService, *EventStream, *events.Store, string, string) {
	t.Helper()
	if !sqlite.Available() {
		t.Skip("notification durable state requires cgo")
	}
	ctx := context.Background()
	dir := os.Getenv("SDK10_WEBHOOK_CRASH_DIRECTORY")
	if dir == "" {
		dir = t.TempDir()
	} else {
		owner := merchantLiveRead(t, filepath.Join(dir, "OWNER.json"))
		if owner["owner"] != "SDK10_WEBHOOK_SIGKILL" || owner["nonce"] != os.Getenv("SDK10_WEBHOOK_CRASH_NONCE") {
			t.Fatal("owned notification crash path rejected")
		}
	}
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "exchange.sqlite")
	policy, e := exchange.NewStoragePolicy(exchange.StorageOptions{MaximumPendingEvents: maximumPending})
	if e != nil {
		t.Fatal(e)
	}
	owner, e := exchange.OpenStore(ctx, path, policy)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { owner.Close() })
	profile, _ := network.New(network.Regtest, network.Options{})
	identity, _ := exchange.NewIdentity("notification-tests", profile)
	store, e := NewStore(ctx, owner, identity)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Register(ctx, "merchant-a", nil, true); e != nil {
		t.Fatal(e)
	}
	binding, e := NewWalletBinding("receiving", profile, PrivateWallet, "owned-public-source", []string{"monitor", "issue"})
	if e != nil {
		t.Fatal(e)
	}
	if e = store.BindWallet(ctx, "merchant-a", binding, true); e != nil {
		t.Fatal(e)
	}
	issuer := &fixtureIssuer{binding: binding, originals: map[string]addresses.Address{}}
	allocator, e := NewAddressAllocator(ctx, store, "merchant-a", issuer)
	if e != nil {
		t.Fatal(e)
	}
	hash, _ := id.ParseBlockHash(strings.Repeat("1", 64))
	provider := &fixtureProvider{profile: profile, status: wallet.ProviderStatus{Network: profile, Height: 150, BlockHash: hash, Synchronized: true, CoreVersion: 10004}}
	service, e := NewInvoiceService(ctx, allocator, provider, InvoicePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	var stream *EventStream
	var eventStore *events.Store
	var eventPath string
	if os.Getenv("SDK10_WEBHOOK_CRASH_DIRECTORY") == "" {
		stream, eventStore, eventPath = eventFixture(t, store, events.StoragePolicy{})
	} else {
		identity, e := EventIdentity(store, "merchant-a")
		if e != nil {
			t.Fatal(e)
		}
		eventPath = filepath.Join(dir, "events.sqlite")
		eventStore, e = events.OpenStore(ctx, eventPath, identity, events.StoragePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { eventStore.Close() })
		stream, e = NewEventStream(ctx, store, "merchant-a", eventStore)
		if e != nil {
			t.Fatal(e)
		}
	}
	return store, service, stream, eventStore, path, eventPath
}

func TestWebhookCompetingHandlesAndCancellationRetainUncertainOriginalDelivery(t *testing.T) {
	store, service, stream, _, _, _ := notificationFixture(t, 128)
	ctx := context.Background()
	createEventInvoice(t, service, "uncertain-event")
	secrets := notificationCollection(t, "notify", 27)
	inbox, e := NewWebhookInbox(ctx, store, "merchant-a", store.instance, "notify", secrets, true)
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
			t.Error(e)
			w.WriteHeader(400)
			return
		}
		if calls.Add(1) == 1 {
			arrived <- struct{}{}
			<-r.Context().Done()
			return
		}
		if !record.Duplicate() {
			t.Error("uncertain first delivery was lost")
		}
		w.WriteHeader(204)
	}))
	transport := webhookPostFixture(t, endpoint, ca)
	if e = RegisterWebhook(ctx, stream, "uncertain", endpoint, "notify", WebhookRetryPolicy{}, true); e != nil {
		t.Fatal(e)
	}
	options := WebhookDispatcherOptions{Transport: transport, Clock: func(context.Context) (int64, error) { return clock.Load(), nil }}
	first, e := NewWebhookDispatcher(ctx, stream, "uncertain", secrets, options)
	if e != nil {
		t.Fatal(e)
	}
	defer first.Close()
	second, e := NewWebhookDispatcher(ctx, stream, "uncertain", secrets, options)
	if e != nil {
		t.Fatal(e)
	}
	defer second.Close()
	caller, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		out []WebhookDeliveryOutcome
		e   error
	}
	done := make(chan result, 1)
	go func() { out, e := first.Step(caller, 1); done <- result{out, e} }()
	select {
	case <-arrived:
	case <-time.After(3 * time.Second):
		t.Fatal("first actual delivery not observed")
	}
	observed, e := second.Step(ctx, 1)
	if e != nil || len(observed) != 1 || observed[0].State != "DEFERRED" || calls.Load() != 1 {
		t.Fatal("competing handle bypassed original lease", observed, e)
	}
	cancel()
	var completed result
	select {
	case completed = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("cancellation failed to persist uncertain attempt")
	}
	if completed.e != nil || len(completed.out) != 1 || completed.out[0].State != "RETRY_WAIT" || completed.out[0].Attempts != 1 {
		t.Fatal("cancellation discarded durable attempt", completed.e)
	}
	pending, e := inbox.Pending(ctx, 0, 128)
	if e != nil || len(pending) != 1 {
		t.Fatal("canceled call incorrectly proved no delivery", e)
	}
	clock.Store(*completed.out[0].NextAt)
	observed, e = second.Step(ctx, 1)
	if e != nil || len(observed) != 1 || observed[0].State != "ACKED" || observed[0].Attempts != 2 || calls.Load() != 2 {
		t.Fatal("original notification retry", observed, e)
	}
	pending, e = inbox.Pending(ctx, 0, 128)
	if e != nil || len(pending) != 1 {
		t.Fatal("receiver dedup lost original uncertain receipt", e)
	}
}

func TestWebhookExpiredLeaseFencesStaleWorkerBeforeFinalProjection(t *testing.T) {
	store, service, stream, _, _, _ := notificationFixture(t, 128)
	ctx := context.Background()
	createEventInvoice(t, service, "stale-event")
	secrets := notificationCollection(t, "notify", 28)
	var clock atomic.Int64
	clock.Store(1700000000)
	var calls atomic.Int64
	arrived := make(chan struct{}, 1)
	finish := make(chan struct{})
	defer close(finish)
	_, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		if calls.Add(1) == 1 {
			arrived <- struct{}{}
			<-finish
		}
		w.WriteHeader(204)
	}))
	transport := webhookPostFixture(t, endpoint, ca)
	if e := RegisterWebhook(ctx, stream, "stale", endpoint, "notify", WebhookRetryPolicy{}, true); e != nil {
		t.Fatal(e)
	}
	options := WebhookDispatcherOptions{Transport: transport, Clock: func(context.Context) (int64, error) { return clock.Load(), nil }}
	first, e := NewWebhookDispatcher(ctx, stream, "stale", secrets, options)
	if e != nil {
		t.Fatal(e)
	}
	defer first.Close()
	second, e := NewWebhookDispatcher(ctx, stream, "stale", secrets, options)
	if e != nil {
		t.Fatal(e)
	}
	defer second.Close()
	done := make(chan error, 1)
	go func() { _, e := first.Step(ctx, 1); done <- e }()
	select {
	case <-arrived:
	case <-time.After(3 * time.Second):
		t.Fatal("original worker did not send")
	}
	clock.Store(1700000016)
	out, e := second.Step(ctx, 1)
	if e != nil || len(out) != 1 || out[0].State != "DEFERRED" || out[0].NextAt == nil || *out[0].NextAt != 1700000031 {
		t.Fatal("recovered uncertain lease did not retain retry delay", out, e)
	}
	finish <- struct{}{}
	select {
	case e = <-done:
		if !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
			t.Fatal("stale completion overwrote current lease", e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("stale worker did not finish")
	}
	clock.Store(1700000031)
	out, e = second.Step(ctx, 1)
	if e != nil || len(out) != 1 || out[0].State != "ACKED" || out[0].Attempts != 2 || calls.Load() != 2 {
		t.Fatal("fenced original retry did not recover", out, e)
	}
	_ = store
}

func TestWebhookApplicationNotifyRevocationAndImmutableConfiguration(t *testing.T) {
	store, service, stream, _, _, _ := notificationFixture(t, 128)
	ctx := context.Background()
	createEventInvoice(t, service, "scoped-notification")
	var calls atomic.Int64
	_, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		calls.Add(1)
		w.WriteHeader(204)
	}))
	transport := webhookPostFixture(t, endpoint, ca)
	secrets := notificationCollection(t, "notify", 29)
	if e := RegisterWebhook(ctx, stream, "scoped", endpoint, "notify", WebhookRetryPolicy{}, false); e == nil {
		t.Fatal("unapproved webhook registration")
	}
	if e := RegisterWebhook(ctx, stream, "scoped", endpoint, "notify", WebhookRetryPolicy{}, true); e != nil {
		t.Fatal(e)
	}
	if e := RegisterWebhook(ctx, stream, "scoped", endpoint, "notify", WebhookRetryPolicy{}, false); e != nil {
		t.Fatal("original idempotent configuration", e)
	}
	if e := RegisterWebhook(ctx, stream, "scoped", endpoint, "other", WebhookRetryPolicy{}, true); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("original dedicated secret ref changed", e)
	}
	dispatcher, e := NewWebhookDispatcher(ctx, stream, "scoped", secrets, WebhookDispatcherOptions{Transport: transport})
	if e != nil {
		t.Fatal(e)
	}
	defer dispatcher.Close()
	processor, e := NewProcessor(store, "watch-notification-gateway")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: WatchOnlyGateway}, true); e != nil {
		t.Fatal(e)
	}
	admin, e := NewAccessAdmin(processor)
	if e != nil {
		t.Fatal(e)
	}
	client, e := admin.Grant(ctx, "merchant-a", "owned-gateway", "notify-v1", []Permission{Notify}, true)
	if e != nil {
		t.Fatal(e)
	}
	api, e := NewWebhookAPI(ctx, client, dispatcher)
	if e != nil {
		t.Fatal(e)
	}
	if e = admin.Revoke(ctx, "merchant-a", "owned-gateway", "notify-v1", true); e != nil {
		t.Fatal(e)
	}
	if _, e = api.Step(ctx, 1); e == nil || calls.Load() != 0 {
		t.Fatal("revoked application delivered notification")
	}
	client, e = admin.Grant(ctx, "merchant-a", "owned-gateway", "notify-v2", []Permission{Notify}, true)
	if e != nil {
		t.Fatal(e)
	}
	api, e = NewWebhookAPI(ctx, client, dispatcher)
	if e != nil {
		t.Fatal(e)
	}
	out, e := api.Step(ctx, 1)
	if e != nil || len(out) != 1 || out[0].State != "ACKED" || calls.Load() != 1 {
		t.Fatal("explicit new watch-only notification grant", out, e)
	}
	if e = store.Register(ctx, "merchant-b", nil, true); e != nil {
		t.Fatal(e)
	}
	if _, e = processor.Configure(ctx, "merchant-b", ProcessorPolicy{Mode: WatchOnlyGateway}, true); e != nil {
		t.Fatal(e)
	}
	foreign, e := admin.Grant(ctx, "merchant-b", "owned-gateway", "notify-v2", []Permission{Notify}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = NewWebhookAPI(ctx, foreign, dispatcher); !errors.Is(e, sdk.NETWORK_MISMATCH) {
		t.Fatal("notification controller crossed merchant scope", e)
	}
}
func notificationBody(t *testing.T, store *Store, merchant, sender, event string) []byte {
	t.Helper()
	body, e := canonical(map[string]any{"schema_version": int64(1), "event_id": event, "event_type": "INVOICE_CREATED", "genesis_hash": store.identity.Network().GenesisHash(), "source_id": sender, "source_type": "LOCAL_OPERATION", "stream_id": merchant, "observed_at": int64(1700000000), "payload": map[string]any{"merchant_id": merchant, "invoice_id": "original-invoice", "amount_base_units": "9007199254740993", "note": "MercaWeave café"}})
	if e != nil {
		t.Fatal(e)
	}
	return []byte(body)
}
func notificationCollection(t *testing.T, reference string, value byte) *NotificationSecrets {
	t.Helper()
	secrets, e := NewNotificationSecrets(map[string]*WebhookSecret{reference: notificationSecret(t, value)})
	if e != nil {
		t.Fatal(e)
	}
	return secrets
}

func TestWebhookInboxAuthenticatesBeforeParsingPermanentDedupAndRestart(t *testing.T) {
	store, _, _, _, path, _ := notificationFixture(t, 4)
	ctx := context.Background()
	secrets := notificationCollection(t, "merchant-a-notify", 21)
	inbox, e := NewWebhookInbox(ctx, store, "merchant-a", "trusted-sender", "merchant-a-notify", secrets, true)
	if e != nil {
		t.Fatal(e)
	}
	now := int64(1700000000)
	secret, _ := secrets.Get("merchant-a-notify")
	body := notificationBody(t, store, "merchant-a", "trusted-sender", "stable-notification")
	headers, e := WebhookHeaders(secret, uint64(now), "stable-notification", body)
	if e != nil {
		t.Fatal(e)
	}
	first, e := inbox.Accept(ctx, headers, body, &now)
	if e != nil || first.Duplicate() || first.Acknowledged() || first.Sequence() < 1 {
		t.Fatal("new authenticated inbox record", e)
	}
	body[0] = 'X'
	if first.ExactBody()[0] != '{' {
		t.Fatal("mutable inbox body")
	}
	body = first.ExactBody()
	now += 15
	headers, e = WebhookHeaders(secret, uint64(now), first.EventID(), body)
	if e != nil {
		t.Fatal(e)
	}
	duplicate, e := inbox.Accept(ctx, headers, body, &now)
	if e != nil || !duplicate.Duplicate() || duplicate.Acknowledged() || duplicate.Sequence() != first.Sequence() {
		t.Fatal("retry created another notification", e)
	}
	if _, e = inbox.Accept(ctx, headers, append(body, ' '), &now); e == nil {
		t.Fatal("changed unauthenticated body accepted")
	}
	changed, e := WebhookHeaders(secret, uint64(now), first.EventID(), append(body, ' '))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = inbox.Accept(ctx, changed, append(body, ' '), &now); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("stable identity replaced original exact bytes", e)
	}
	bad := headers.Clone()
	bad.Set("X-Mercatura-Signature", strings.Repeat("0", 96))
	if _, e = inbox.Accept(ctx, bad, []byte("not json"), &now); e == nil {
		t.Fatal("unauthenticated input interpreted")
	}
	if e = store.owner.Close(); e != nil {
		t.Fatal(e)
	}
	owner, e := exchange.OpenStore(ctx, path, exchange.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer owner.Close()
	reopened, e := NewStore(ctx, owner, store.identity)
	if e != nil {
		t.Fatal(e)
	}
	inbox, e = NewWebhookInbox(ctx, reopened, "merchant-a", "trusted-sender", "merchant-a-notify", secrets, false)
	if e != nil {
		t.Fatal(e)
	}
	pending, e := inbox.Pending(ctx, 0, 1)
	if e != nil || len(pending) != 1 || pending[0].Sequence() != first.Sequence() || string(pending[0].ExactBody()) != string(first.ExactBody()) {
		t.Fatal("pending effect did not survive restart", e)
	}
	if e = inbox.Acknowledge(ctx, first.Sequence()); e != nil {
		t.Fatal(e)
	}
	again, e := inbox.Accept(ctx, headers, first.ExactBody(), &now)
	if e != nil || !again.Duplicate() || !again.Acknowledged() || again.Sequence() != first.Sequence() {
		t.Fatal("ACK erased permanent duplicate prevention", e)
	}
	if pending, e = inbox.Pending(ctx, 0, 128); e != nil || len(pending) != 0 {
		t.Fatal("ACK pending replay", e)
	}
}

func TestWebhookInboxMerchantSecretScopeAndPendingPressureAreIndependent(t *testing.T) {
	store, _, _, _, _, _ := notificationFixture(t, 2)
	ctx := context.Background()
	if e := store.Register(ctx, "merchant-b", nil, true); e != nil {
		t.Fatal(e)
	}
	a := notificationCollection(t, "secret-a", 22)
	b := notificationCollection(t, "secret-b", 23)
	inA, e := NewWebhookInbox(ctx, store, "merchant-a", "sender", "secret-a", a, true)
	if e != nil {
		t.Fatal(e)
	}
	inB, e := NewWebhookInbox(ctx, store, "merchant-b", "sender", "secret-b", b, true)
	if e != nil {
		t.Fatal(e)
	}
	now := int64(1700000000)
	secretA, _ := a.Get("secret-a")
	secretB, _ := b.Get("secret-b")
	for index, event := range []string{"one", "two", "three"} {
		body := notificationBody(t, store, "merchant-a", "sender", event)
		headers, _ := WebhookHeaders(secretA, uint64(now), event, body)
		_, e = inA.Accept(ctx, headers, body, &now)
		if index < 2 && e != nil || index == 2 && !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
			t.Fatal("bounded pending pressure", index, e)
		}
	}
	body := notificationBody(t, store, "merchant-a", "sender", "one")
	headers, _ := WebhookHeaders(secretA, uint64(now), "one", body)
	if _, e = inB.Accept(ctx, headers, body, &now); e == nil {
		t.Fatal("cross-merchant secret accepted")
	}
	headers, _ = WebhookHeaders(secretB, uint64(now), "one", body)
	if _, e = inB.Accept(ctx, headers, body, &now); e == nil {
		t.Fatal("authenticated body crossed merchant scope")
	}
	body = notificationBody(t, store, "merchant-b", "sender", "one")
	headers, _ = WebhookHeaders(secretB, uint64(now), "one", body)
	accepted, e := inB.Accept(ctx, headers, body, &now)
	if e != nil || accepted.Duplicate() {
		t.Fatal("separate merchant quota/identity", e)
	}
	if _, e = NewWebhookInbox(ctx, store, "merchant-a", "sender", "different-secret", notificationCollection(t, "different-secret", 24), true); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("immutable inbox secret reference changed", e)
	}
	pending, e := inA.Pending(ctx, 0, 1)
	if e != nil || len(pending) != 1 {
		t.Fatal(e)
	}
	if e = inA.Acknowledge(ctx, pending[0].Sequence()); e != nil {
		t.Fatal(e)
	}
	body = notificationBody(t, store, "merchant-a", "sender", "three")
	headers, _ = WebhookHeaders(secretA, uint64(now), "three", body)
	if _, e = inA.Accept(ctx, headers, body, &now); e != nil {
		t.Fatal("pending quota became a lifetime record ceiling", e)
	}
}

func TestWebhookOwnedTLSDuplicateRetryFreshTimestampAndDurableRestart(t *testing.T) {
	store, service, stream, eventStore, _, eventPath := notificationFixture(t, 128)
	ctx := context.Background()
	createEventInvoice(t, service, "real-tls-event")
	secrets := notificationCollection(t, "merchant-notify", 25)
	inbox, e := NewWebhookInbox(ctx, store, "merchant-a", store.instance, "merchant-notify", secrets, true)
	if e != nil {
		t.Fatal(e)
	}
	var clock atomic.Int64
	clock.Store(1700000000)
	var calls atomic.Int64
	var mu sync.Mutex
	times := []uint64{}
	bodies := []string{}
	ids := []string{}
	_, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, e := io.ReadAll(io.LimitReader(r.Body, MaximumWebhookBodyBytes+1))
		if e != nil {
			t.Error(e)
			w.WriteHeader(500)
			return
		}
		now := clock.Load()
		accepted, e := inbox.Accept(r.Context(), r.Header, body, &now)
		if e != nil {
			t.Error("actual durable receiver", e)
			w.WriteHeader(400)
			return
		}
		secret, _ := secrets.Get("merchant-notify")
		verified, e := VerifyWebhook(secret, r.Header, body, uint64(now))
		if e != nil {
			t.Error(e)
		}
		mu.Lock()
		times = append(times, verified.Timestamp())
		bodies = append(bodies, string(body))
		ids = append(ids, accepted.EventID())
		mu.Unlock()
		number := calls.Add(1)
		if number == 1 {
			w.WriteHeader(503)
			return
		}
		if !accepted.Duplicate() {
			t.Error("retry did not retain durable event identity")
		}
		w.WriteHeader(204)
	}))
	transport := webhookPostFixture(t, endpoint, ca)
	if e = RegisterWebhook(ctx, stream, "owned-retry", endpoint, "merchant-notify", WebhookRetryPolicy{}, true); e != nil {
		t.Fatal(e)
	}
	options := WebhookDispatcherOptions{Transport: transport, Clock: func(context.Context) (int64, error) { return clock.Load(), nil }}
	dispatcher, e := NewWebhookDispatcher(ctx, stream, "owned-retry", secrets, options)
	if e != nil {
		t.Fatal(e)
	}
	result, e := dispatcher.Step(ctx, 1)
	if e != nil || len(result) != 1 || result[0].State != "RETRY_WAIT" || result[0].Attempts != 1 || result[0].NextAt == nil || *result[0].NextAt != 1700000015 {
		t.Fatal("initial durable retry", result, e)
	}
	if calls.Load() != 1 {
		t.Fatal("unexpected application background work")
	}
	clock.Store(1700000014)
	result, e = dispatcher.Step(ctx, 1)
	if e != nil || result[0].State != "DEFERRED" || calls.Load() != 1 {
		t.Fatal("retry before approved delay", e)
	}
	if e = dispatcher.Close(); e != nil {
		t.Fatal(e)
	}
	if e = eventStore.Close(); e != nil {
		t.Fatal(e)
	}
	identity, e := EventIdentity(store, "merchant-a")
	if e != nil {
		t.Fatal(e)
	}
	eventStore, e = events.OpenStore(ctx, eventPath, identity, events.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer eventStore.Close()
	stream, e = NewEventStream(ctx, store, "merchant-a", eventStore)
	if e != nil {
		t.Fatal(e)
	}
	dispatcher, e = NewWebhookDispatcher(ctx, stream, "owned-retry", secrets, options)
	if e != nil {
		t.Fatal(e)
	}
	defer dispatcher.Close()
	clock.Store(1700000015)
	result, e = dispatcher.Step(ctx, 1)
	if e != nil || len(result) != 1 || result[0].State != "ACKED" || result[0].Attempts != 2 || calls.Load() != 2 {
		t.Fatal("reopened original retry", result, e)
	}
	mu.Lock()
	if len(times) != 2 || times[0] == times[1] || ids[0] != ids[1] || bodies[0] != bodies[1] {
		t.Error("retry changed body/identity or reused timestamp")
	}
	mu.Unlock()
	pending, e := inbox.Pending(ctx, 0, 128)
	if e != nil || len(pending) != 1 {
		t.Fatal("receiver duplicate produced extra application effects", e)
	}
	if result, e = dispatcher.Step(ctx, 1); e != nil || len(result) != 0 || calls.Load() != 2 {
		t.Fatal("ACK replayed notification", result, e)
	}
	invoice, found, e := service.Get(ctx, "real-tls-event")
	if e != nil || !found || invoice.state != AwaitingPayment {
		t.Fatal("notification changed invoice/financial state", e)
	}
}

func TestWebhookSixAttemptsExactDelaysExhaustionAndExplicitFailureAcknowledgement(t *testing.T) {
	store, service, stream, _, _, _ := notificationFixture(t, 128)
	ctx := context.Background()
	createEventInvoice(t, service, "exhausted-event")
	var calls atomic.Int64
	_, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		calls.Add(1)
		w.WriteHeader(500)
	}))
	transport := webhookPostFixture(t, endpoint, ca)
	secrets := notificationCollection(t, "notify", 26)
	if e := RegisterWebhook(ctx, stream, "exhaustion", endpoint, "notify", WebhookRetryPolicy{}, true); e != nil {
		t.Fatal(e)
	}
	var clock atomic.Int64
	clock.Store(1700000000)
	dispatcher, e := NewWebhookDispatcher(ctx, stream, "exhaustion", secrets, WebhookDispatcherOptions{Transport: transport, Clock: func(context.Context) (int64, error) { return clock.Load(), nil }})
	if e != nil {
		t.Fatal(e)
	}
	defer dispatcher.Close()
	delays := []int64{15, 60, 300, 900, 3600}
	for attempt := 1; attempt <= 6; attempt++ {
		before := clock.Load()
		out, e := dispatcher.Step(ctx, 1)
		if e != nil || len(out) != 1 || out[0].Attempts != attempt {
			t.Fatal("attempt sequence", out, e)
		}
		if attempt < 6 {
			if out[0].State != "RETRY_WAIT" || out[0].NextAt == nil || *out[0].NextAt != before+delays[attempt-1] {
				t.Fatal("approved delay sequence", out)
			}
			clock.Store(*out[0].NextAt)
		} else if out[0].State != "EXHAUSTED" || out[0].NextAt != nil {
			t.Fatal("sixth attempt did not exhaust")
		}
	}
	if out, e := dispatcher.Step(ctx, 16); e != nil || len(out) != 1 || out[0].State != "EXHAUSTED" || calls.Load() != 6 {
		t.Fatal("exhaustion allowed automatic extra attempt", e)
	}
	if e = dispatcher.AcknowledgeFailure(ctx, false); e == nil {
		t.Fatal("unapproved failure acknowledgement")
	}
	if e = dispatcher.AcknowledgeFailure(ctx, true); e != nil {
		t.Fatal(e)
	}
	if out, e := dispatcher.Step(ctx, 16); e != nil || len(out) != 0 || calls.Load() != 6 {
		t.Fatal("failure acknowledgement relabeled delivery success", e)
	}
	if _, e = NewWebhookDispatcher(ctx, stream, "exhaustion", notificationCollection(t, "other", 26), WebhookDispatcherOptions{Transport: transport}); e == nil {
		t.Fatal("missing dedicated secret accepted")
	}
	_ = store
}
