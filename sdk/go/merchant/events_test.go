// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"fmt"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func eventFixture(t *testing.T, store *Store, policy events.StoragePolicy) (*EventStream, *events.Store, string) {
	t.Helper()
	ctx := context.Background()
	identity, e := EventIdentity(store, "merchant-a")
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "events.sqlite")
	eventStore, e := events.OpenStore(ctx, path, identity, policy)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { eventStore.Close() })
	stream, e := NewEventStream(ctx, store, "merchant-a", eventStore)
	if e != nil {
		t.Fatal(e)
	}
	return stream, eventStore, path
}
func createEventInvoice(t *testing.T, service *InvoiceService, id string) Invoice {
	t.Helper()
	invoice, e := service.Create(context.Background(), CreateInvoiceOptions{InvoiceID: id, OrderReference: id, Amount: testAmount(t, 1), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	return invoice
}
func TestMerchantEventOriginalBodyDurableReplayAndIndependentConsumers(t *testing.T) {
	s, service, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	invoice := createEventInvoice(t, service, "event-one")
	stream, eventStore, path := eventFixture(t, s, events.StoragePolicy{})
	for _, consumer := range []string{"first", "second"} {
		if e := stream.Subscribe(ctx, consumer); e != nil {
			t.Fatal(e)
		}
	}
	progress, e := stream.Publish(ctx, 1)
	if e != nil || progress.Published != 1 || progress.Released != 1 {
		t.Fatal(progress, e)
	}
	rows, e := stream.Read(ctx, "first", 1)
	if e != nil || len(rows) != 1 || rows[0].kind != "INVOICE_CREATED" || rows[0].replay {
		t.Fatal("first delivery", e)
	}
	original := rows[0]
	body, e := object(string(original.ExactBody()))
	if e != nil {
		t.Fatal(e)
	}
	payload, _ := mapAt(body, "payload")
	if payload["invoice_id"] != invoice.id || payload["amount_base_units"] != "1" || body["source_type"] != "LOCAL_OPERATION" || body["event_id"] != original.id {
		t.Fatal("original wire body")
	}
	copy := original.ExactBody()
	copy[0] = 'X'
	if original.ExactBody()[0] != '{' {
		t.Fatal("mutable body")
	}
	if e = stream.Acknowledge(ctx, "first", original.sequence); e != nil {
		t.Fatal(e)
	}
	if rows, e = stream.Read(ctx, "first", 1); e != nil || len(rows) != 0 {
		t.Fatal("ack replay", e)
	}
	rows, e = stream.Read(ctx, "second", 1)
	if e != nil || len(rows) != 1 || rows[0].id != original.id {
		t.Fatal("independent consumer", e)
	}
	if e = eventStore.Close(); e != nil {
		t.Fatal(e)
	}
	identity, _ := EventIdentity(s, "merchant-a")
	reopened, e := events.OpenStore(ctx, path, identity, events.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	stream, e = NewEventStream(ctx, s, "merchant-a", reopened)
	if e != nil {
		t.Fatal(e)
	}
	rows, e = stream.Read(ctx, "second", 1)
	if e != nil || len(rows) != 1 || rows[0].id != original.id || rows[0].body != original.body || !rows[0].replay {
		t.Fatal("restart changed original", e)
	}
	if e = stream.Acknowledge(ctx, "second", original.sequence); e != nil {
		t.Fatal(e)
	}
	progress, e = stream.Publish(ctx, 1)
	if e != nil || progress.Published != 0 {
		t.Fatal("duplicate source event", e)
	}
}
func TestMerchantEventPostCommitReleaseFailureResumesOriginalCursor(t *testing.T) {
	s, service, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	createEventInvoice(t, service, "event-interrupted")
	stream, eventStore, _ := eventFixture(t, s, events.StoragePolicy{})
	if e := stream.Subscribe(ctx, "consumer"); e != nil {
		t.Fatal(e)
	}
	borrowed := *s
	backend := *s.backend
	originalAtomic := backend.Atomic
	backend.Atomic = func(ctx context.Context, write bool, body func(*sqlite.Tx) error) error {
		if write {
			return context.Canceled
		}
		return originalAtomic(ctx, write, body)
	}
	borrowed.backend = &backend
	interrupted, e := NewEventStream(ctx, &borrowed, "merchant-a", eventStore)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = interrupted.Publish(ctx, 1); e == nil {
		t.Fatal("release failure absent")
	} else {
		var structured *sdk.Error
		if !errors.As(e, &structured) || structured.Outcome() != m.Completed || !structured.ReconciliationRequired() {
			t.Fatal("completed event commit reported as rollback", e)
		}
	}
	progress, e := stream.Publish(ctx, 1)
	if e != nil || progress.Published != 0 || progress.Released != 1 {
		t.Fatal("resumed source release", progress, e)
	}
	rows, e := stream.Read(ctx, "consumer", 2)
	if e != nil || len(rows) != 1 {
		t.Fatal("duplicate event after commit", len(rows), e)
	}
}
func TestMerchantEventSourceProofSupportsLargeBodiesAndRejectsCorruption(t *testing.T) {
	s, service, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	invoice := createEventInvoice(t, service, "large-event")
	payload := map[string]any{}
	for n := range 100 {
		payload[fmt.Sprintf("field-%03d", n)] = strings.Repeat("x", 100)
	}
	if e := s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		return service.event(tx, "RECONCILIATION_REQUIRED", invoice.id, 1, payload, 1)
	}); e != nil {
		t.Fatal(e)
	}
	stream, eventStore, _ := eventFixture(t, s, events.StoragePolicy{})
	if _, e := stream.Publish(ctx, 128); e != nil {
		t.Fatal("bounded source proof rejected valid large original body", e)
	}
	snapshot, e := eventStore.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	snapshot.State["sdk8_outbox_proof"] = strings.Repeat("0", 64)
	if e = eventStore.Commit(ctx, snapshot, nil); e != nil {
		t.Fatal(e)
	}
	if _, e = stream.Publish(ctx, 128); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("tampered source continuation", e)
	}
}
func TestMerchantEventApplicationRevocationAndConsumerSeparation(t *testing.T) {
	s, service, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	createEventInvoice(t, service, "application-event")
	stream, _, _ := eventFixture(t, s, events.StoragePolicy{})
	processor, _ := NewProcessor(s, "event-apps")
	if _, e := processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: WatchOnlyGateway}, true); e != nil {
		t.Fatal(e)
	}
	admin, _ := NewAccessAdmin(processor)
	clients := []*Client{}
	for _, actor := range []string{"one", "two"} {
		client, e := admin.Grant(ctx, "merchant-a", actor, "notifications", []Permission{Events, Notify}, true)
		if e != nil {
			t.Fatal(e)
		}
		clients = append(clients, client)
	}
	first, _ := NewEventsAPI(clients[0], stream)
	second, _ := NewEventsAPI(clients[1], stream)
	if e := first.Subscribe(ctx, "same-name"); e != nil {
		t.Fatal(e)
	}
	if e := second.Subscribe(ctx, "same-name"); e != nil {
		t.Fatal(e)
	}
	if _, e := first.Publish(ctx, 128); e != nil {
		t.Fatal(e)
	}
	rows, e := first.Read(ctx, "same-name", 1)
	if e != nil || len(rows) != 1 {
		t.Fatal(e)
	}
	if e = first.Acknowledge(ctx, "same-name", rows[0].sequence); e != nil {
		t.Fatal(e)
	}
	other, e := second.Read(ctx, "same-name", 1)
	if e != nil || len(other) != 1 || other[0].id != rows[0].id {
		t.Fatal("cross-app acknowledgement", e)
	}
	if e = admin.Revoke(ctx, "merchant-a", "two", "notifications", true); e != nil {
		t.Fatal(e)
	}
	if _, e = second.Read(ctx, "same-name", 1); e == nil {
		t.Fatal("revoked event read")
	}
	if e = second.CloseSubscription(ctx, "same-name"); e != nil {
		t.Fatal("revocation blocked cleanup", e)
	}
}

func TestMerchantEventsRejectMalformedVersionSourceAndIdentityBeforeDelivery(t *testing.T) {
	for _, field := range []string{"schema_version", "source_type", "observed_at", "event_id", "invoice_id", "unexpected"} {
		t.Run(field, func(t *testing.T) {
			s, service, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
			createEventInvoice(t, service, "strict-event")
			stream, eventStore, _ := eventFixture(t, s, events.StoragePolicy{})
			ctx := context.Background()
			e := s.atomic(ctx, true, func(tx *sqlite.Tx) error {
				row, e := one(tx, "SELECT sequence,body FROM m_outbox WHERE instance=? AND merchant=? ORDER BY sequence LIMIT 1", s.instance, "merchant-a")
				if e != nil {
					return e
				}
				value, e := object(row[1].(string))
				if e != nil {
					return e
				}
				value["event_id"] = strings.Repeat("f", 64)
				switch field {
				case "schema_version":
					value[field] = int64(2)
				case "source_type":
					value[field] = "RPC_POLLING"
				case "observed_at":
					value[field] = int64(-1)
				case "event_id":
					value[field] = strings.Repeat("G", 64)
				case "invoice_id":
					value["payload"].(map[string]any)[field] = ""
				case "unexpected":
					value[field] = true
				}
				body, e := canonical(value)
				if e != nil {
					return e
				}
				_, e = tx.Exec("INSERT INTO m_outbox(instance,merchant,event,kind,body) VALUES (?,?,?,?,?)", s.instance, "merchant-a", value["event_id"], value["event_type"], body)
				return e
			})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = stream.Publish(ctx, 128); e == nil {
				t.Fatal("malformed original notification published")
			}
			snapshot, e := eventStore.Snapshot(ctx)
			if e != nil || snapshot.Revision != 0 {
				t.Fatal("rejected source changed durable consumer state", e)
			}
		})
	}
}
