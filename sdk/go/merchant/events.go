// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	canonicalwire "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// Event retains the exact original canonical merchant body and stable ID.
// Delivery sequence belongs to the separate durable consumer stream. Replays
// are at least once and never authorize signing, spending, refunds or fulfillment.
type Event struct {
	id, kind, sequence, body string
	replay                   bool
}

func (e Event) ID() string        { return e.id }
func (e Event) Type() string      { return e.kind }
func (e Event) Sequence() string  { return e.sequence }
func (e Event) ExactBody() []byte { return []byte(e.body) }
func (e Event) Replay() bool      { return e.replay }
func (Event) String() string      { return "MerchantEvent([CONTENTS REDACTED])" }
func (e Event) GoString() string  { return e.String() }
func EventIdentity(store *Store, merchant string) (events.Identity, error) {
	if e := store.valid(); e != nil {
		return events.Identity{}, e
	}
	if identifiers(merchant) != nil {
		return events.Identity{}, invalid()
	}
	digest, e := recordHash([]any{store.instance, merchant})
	if e != nil {
		return events.Identity{}, e
	}
	return events.LocalIdentity(store.identity.Network(), "sdk8-"+digest, "merchant-notifications", "MERCHANT_OUTBOX_V1", map[string]string{"instance": store.instance, "merchant": merchant})
}

// EventStream borrows a scoped public merchant reader and a dedicated qualified
// event store. Commit saves the original source cursor/proof with outer events;
// interruption after that commit only repeats bounded outbox release.
type EventStream struct {
	*InvoiceReader
	events *events.Store
}

func NewEventStream(ctx context.Context, store *Store, merchant string, eventStore *events.Store) (*EventStream, error) {
	reader, e := NewInvoiceReader(ctx, store, merchant)
	if e != nil {
		return nil, e
	}
	identity, e := EventIdentity(store, merchant)
	if e != nil {
		return nil, e
	}
	if eventStore == nil || !eventStore.Identity().Equal(identity) {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	return &EventStream{reader, eventStore}, nil
}
func (s *EventStream) validEvents() error {
	if s == nil || s.InvoiceReader == nil || s.events == nil {
		return invalid()
	}
	if e := s.valid(); e != nil {
		return e
	}
	identity, e := EventIdentity(s.store, s.merchant)
	if e != nil {
		return e
	}
	if !s.events.Identity().Equal(identity) {
		return financial(sdk.NETWORK_MISMATCH)
	}
	return nil
}

func (s *EventStream) validateBody(value map[string]any) (string, string, error) {
	if len(value) != 9 {
		return "", "", invalid()
	}
	version, e := integer(value["schema_version"])
	if e != nil || version != 1 || value["source_type"] != "LOCAL_OPERATION" {
		return "", "", invalid()
	}
	observed, e := integer(value["observed_at"])
	if e != nil || utc(observed) != nil {
		return "", "", invalid()
	}
	payload, e := mapAt(value, "payload")
	if e != nil {
		return "", "", e
	}
	invoice, ok := payload["invoice_id"].(string)
	if !ok || identifiers(invoice) != nil {
		return "", "", invalid()
	}
	if value["source_id"] != s.store.instance || value["stream_id"] != s.merchant || payload["merchant_id"] != s.merchant || value["genesis_hash"] != s.store.identity.Network().GenesisHash() {
		return "", "", financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	id, ok := value["event_id"].(string)
	if !ok || len(id) != 64 {
		return "", "", invalid()
	}
	digest, e := hex.DecodeString(id)
	if e != nil || hex.EncodeToString(digest) != id {
		return "", "", invalid()
	}
	kind, ok := value["event_type"].(string)
	if !ok || identifiers(kind) != nil {
		return "", "", invalid()
	}
	return id, kind, nil
}
func sourceProof(row []any) (string, error) {
	if len(row) != 4 {
		return "", invalid()
	}
	body, ok := row[3].(string)
	if !ok || len(body) > 262144 {
		return "", invalid()
	}
	raw, e := canonicalwire.Encode(row, 1<<20)
	if e != nil {
		return "", e
	}
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:]), nil
}

type PublishProgress struct {
	Published, Released int
	SourceAfter         int64
	Complete            bool
}

func (s *EventStream) Publish(ctx context.Context, maximum int) (out PublishProgress, err error) {
	if e := s.validEvents(); e != nil {
		return out, e
	}
	if maximum == 0 {
		maximum = 128
	}
	if maximum < 1 || maximum > 128 || maximum > s.store.owner.Policy().MaximumPageSize() {
		return out, invalid()
	}
	snapshot, e := s.events.Snapshot(ctx)
	if e != nil {
		return out, e
	}
	after := int64(0)
	if value, present := snapshot.State["sdk8_outbox_after"]; present {
		after, e = integer(value)
		if e != nil || after < 0 {
			return out, invalid()
		}
	}
	var rows [][]any
	e = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		if after > 0 {
			prior, e := one(tx, "SELECT sequence,event,kind,body FROM m_outbox WHERE instance=? AND merchant=? AND sequence=?", s.store.instance, s.merchant, after)
			if e != nil {
				return e
			}
			proof, e := sourceProof(prior)
			if e != nil {
				return e
			}
			if snapshot.State["sdk8_outbox_proof"] != proof {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
		}
		page, e := tx.Query("SELECT sequence,event,kind,body FROM m_outbox WHERE instance=? AND merchant=? AND sequence>? ORDER BY sequence LIMIT ?", maximum, s.store.instance, s.merchant, after, maximum)
		rows = page.Rows
		return e
	})
	if e != nil {
		return out, e
	}
	batch := []events.PendingEvent{}
	for _, row := range rows {
		seq, e := integer(row[0])
		if e != nil || seq <= after {
			return out, invalid()
		}
		id, ok := row[1].(string)
		if !ok {
			return out, invalid()
		}
		kind, ok := row[2].(string)
		if !ok {
			return out, invalid()
		}
		body, ok := row[3].(string)
		if !ok {
			return out, invalid()
		}
		value, e := object(body)
		if e != nil {
			return out, e
		}
		bodyID, bodyKind, e := s.validateBody(value)
		if e != nil {
			return out, e
		}
		if bodyID != id || bodyKind != kind {
			return out, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		batch = append(batch, events.PendingEvent{Type: "MERCHANT_NOTIFICATION", Payload: value})
		after = seq
	}
	if len(batch) > 0 {
		proof, e := sourceProof(rows[len(rows)-1])
		if e != nil {
			return out, e
		}
		snapshot.State["sdk8_outbox_after"] = after
		snapshot.State["sdk8_outbox_proof"] = proof
		if e = s.events.Commit(ctx, snapshot, batch); e != nil {
			return out, e
		}
	}
	err = s.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT sequence FROM m_outbox WHERE instance=? AND merchant=? AND published=0 AND sequence<=? ORDER BY sequence LIMIT ?", maximum, s.store.instance, s.merchant, after, maximum)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			sequence, e := integer(row[0])
			if e != nil {
				return e
			}
			if _, e = tx.Exec("UPDATE m_outbox SET published=1 WHERE sequence=?", sequence); e != nil {
				return e
			}
		}
		out = PublishProgress{len(batch), len(page.Rows), after, len(rows) < maximum && len(page.Rows) < maximum}
		return nil
	})
	if err != nil && len(batch) > 0 {
		return out, completedProjectionError(err)
	}
	return
}
func (s *EventStream) Subscribe(ctx context.Context, consumer string) error {
	if e := s.validEvents(); e != nil {
		return e
	}
	if identifiers(consumer) != nil {
		return invalid()
	}
	return s.events.Subscribe(ctx, consumer)
}
func (s *EventStream) CloseSubscription(ctx context.Context, consumer string) error {
	if e := s.validEvents(); e != nil {
		return e
	}
	return s.events.CloseSubscription(ctx, consumer)
}
func (s *EventStream) Read(ctx context.Context, consumer string, limit int) (out []Event, err error) {
	if e := s.validEvents(); e != nil {
		return nil, e
	}
	if limit < 1 || limit > 128 {
		return nil, invalid()
	}
	rows, e := s.events.Read(ctx, consumer, limit)
	if e != nil {
		return nil, e
	}
	for _, row := range rows {
		value, e := row.Payload()
		if e != nil {
			return nil, e
		}
		if row.Type != "MERCHANT_NOTIFICATION" {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		id, kind, e := s.validateBody(value)
		if e != nil {
			return nil, e
		}
		body, e := canonical(value)
		if e != nil {
			return nil, e
		}
		out = append(out, Event{id, kind, row.Sequence, body, row.Replay})
	}
	return out, nil
}
func (s *EventStream) Acknowledge(ctx context.Context, consumer, sequence string) error {
	if e := s.validEvents(); e != nil {
		return e
	}
	return s.events.Acknowledge(ctx, consumer, sequence)
}

// DispatchCallbacks is synchronous and caller-driven. The trusted callback must
// honor ctx. A failed callback records retry evidence and is never acknowledged.
func (s *EventStream) DispatchCallbacks(ctx context.Context, consumer string, maximum int, callback func(context.Context, Event) error) (int, error) {
	if callback == nil {
		return 0, invalid()
	}
	rows, e := s.Read(ctx, consumer, maximum)
	if e != nil {
		return 0, e
	}
	count := 0
	for _, event := range rows {
		if e = cancelled(ctx); e != nil {
			return count, e
		}
		if e = callback(ctx, event); e != nil {
			return count, errors.Join(e, s.events.DeliveryFailed(ctx, consumer, event.sequence))
		}
		if e = s.Acknowledge(ctx, consumer, event.sequence); e != nil {
			return count, e
		}
		count++
	}
	return count, nil
}
func (EventStream) String() string      { return "MerchantEventStream([PUBLIC CONTENTS REDACTED])" }
func (s *EventStream) GoString() string { return s.String() }

type EventsAPI struct {
	client *Client
	stream *EventStream
}

func NewEventsAPI(client *Client, stream *EventStream) (*EventsAPI, error) {
	if e := client.valid(); e != nil {
		return nil, e
	}
	if e := stream.validEvents(); e != nil {
		return nil, e
	}
	scope := client.scope
	if stream.store.owner != scope.store.owner || stream.store.instance != scope.store.instance || stream.merchant != scope.merchant {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	return &EventsAPI{client, stream}, nil
}
func (a *EventsAPI) consumer(name string) (string, error) {
	if a == nil || a.client == nil || a.stream == nil || identifiers(name) != nil {
		return "", invalid()
	}
	if e := a.client.valid(); e != nil {
		return "", e
	}
	digest, e := recordHash([]any{a.client.scope.deployment, a.client.actor, a.client.grant, name})
	return "merchant-app-" + digest, e
}
func (a *EventsAPI) Publish(ctx context.Context, maximum int) (PublishProgress, error) {
	if a == nil || a.client == nil || a.stream == nil {
		return PublishProgress{}, invalid()
	}
	if e := a.client.Require(ctx, Notify, false); e != nil {
		return PublishProgress{}, e
	}
	return a.stream.Publish(ctx, maximum)
}
func (a *EventsAPI) Subscribe(ctx context.Context, consumer string) error {
	name, e := a.consumer(consumer)
	if e != nil {
		return e
	}
	if e = a.client.Require(ctx, Events, false); e != nil {
		return e
	}
	return a.stream.Subscribe(ctx, name)
}
func (a *EventsAPI) Read(ctx context.Context, consumer string, limit int) ([]Event, error) {
	name, e := a.consumer(consumer)
	if e != nil {
		return nil, e
	}
	if e = a.client.Require(ctx, Events, false); e != nil {
		return nil, e
	}
	return a.stream.Read(ctx, name, limit)
}
func (a *EventsAPI) Acknowledge(ctx context.Context, consumer, sequence string) error {
	name, e := a.consumer(consumer)
	if e != nil {
		return e
	}
	if e = a.client.Require(ctx, Events, false); e != nil {
		return e
	}
	return a.stream.Acknowledge(ctx, name, sequence)
}

// CloseSubscription remains allowed after grant revocation; it grants no access.
func (a *EventsAPI) CloseSubscription(ctx context.Context, consumer string) error {
	name, e := a.consumer(consumer)
	if e != nil {
		return e
	}
	return a.stream.CloseSubscription(ctx, name)
}
func (EventsAPI) String() string      { return "MerchantEventsAPI([PUBLIC GRANT REDACTED])" }
func (a *EventsAPI) GoString() string { return a.String() }
