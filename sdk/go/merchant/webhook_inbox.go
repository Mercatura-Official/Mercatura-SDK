// SPDX-License-Identifier: MIT
package merchant

import (
	"bytes"
	"context"
	"math"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// NotificationSecrets is an immutable bounded collection of dedicated secret
// references. Fetch vault material before construction; no application service,
// wallet, RPC credential or provider callback is retained. Zero is invalid.
type NotificationSecrets struct{ values map[string]*WebhookSecret }

func NewNotificationSecrets(values map[string]*WebhookSecret) (*NotificationSecrets, error) {
	if len(values) < 1 || len(values) > 128 {
		return nil, invalid()
	}
	copied := make(map[string]*WebhookSecret, len(values))
	for reference, secret := range values {
		if identifiers(reference) != nil || secret.valid() != nil {
			return nil, invalid()
		}
		copied[reference] = secret
	}
	return &NotificationSecrets{copied}, nil
}
func (s *NotificationSecrets) Get(reference string) (*WebhookSecret, error) {
	if s == nil || len(s.values) < 1 || len(s.values) > 128 || identifiers(reference) != nil {
		return nil, invalid()
	}
	secret, ok := s.values[reference]
	if !ok {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e := secret.valid(); e != nil {
		return nil, e
	}
	return secret, nil
}
func (NotificationSecrets) String() string      { return "MerchantNotificationSecrets([REDACTED])" }
func (s *NotificationSecrets) GoString() string { return s.String() }

func notificationConfiguration(ctx context.Context, store *Store, merchant, name string, value map[string]any, authorize bool) error {
	if store.valid() != nil || identifiers(merchant, name) != nil {
		return invalid()
	}
	encoded, e := canonical(value)
	if e != nil {
		return e
	}
	return store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := store.merchant(tx, merchant, false); e != nil {
			return e
		}
		row, e := one(tx, "SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?", store.instance, merchant, name)
		if e != nil {
			return e
		}
		if row != nil {
			if len(row) != 2 || row[0] != int64(0) || row[1] != encoded {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		if !authorize {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		_, e = tx.Exec("INSERT INTO m_checkpoints VALUES (?,?,?,0,?)", store.instance, merchant, name, encoded)
		return e
	})
}

// InboxNotification retains exact authenticated bytes and a permanent local
// identity. Duplicate pending effects can be replayed; acknowledgement requires
// the application's independently authorized, idempotent notification effect.
type InboxNotification struct {
	sequence                int64
	event, body             string
	duplicate, acknowledged bool
}

func (n InboxNotification) Sequence() int64    { return n.sequence }
func (n InboxNotification) EventID() string    { return n.event }
func (n InboxNotification) ExactBody() []byte  { return []byte(n.body) }
func (n InboxNotification) Duplicate() bool    { return n.duplicate }
func (n InboxNotification) Acknowledged() bool { return n.acknowledged }
func (InboxNotification) String() string       { return "MerchantInboxNotification([BODY REDACTED])" }
func (n InboxNotification) GoString() string   { return n.String() }

// WebhookInbox borrows only public merchant storage and dedicated notification
// secrets. It never mutates invoices, settlement, wallet state or financial
// authority. Permanent deduplication survives ACK, reopen and restart.
type WebhookInbox struct {
	*InvoiceReader
	sender, reference, configuration string
	secrets                          *NotificationSecrets
}

func NewWebhookInbox(ctx context.Context, store *Store, merchant, sender, secretReference string, secrets *NotificationSecrets, authorize bool) (*WebhookInbox, error) {
	reader, e := NewInvoiceReader(ctx, store, merchant)
	if e != nil {
		return nil, e
	}
	if identifiers(sender, secretReference) != nil {
		return nil, invalid()
	}
	if _, e = secrets.Get(secretReference); e != nil {
		return nil, e
	}
	digest, e := recordHash([]any{sender})
	if e != nil {
		return nil, e
	}
	name := "webhook-inbox-" + digest
	value := map[string]any{"version": int64(1), "sender": sender, "secret_ref": secretReference}
	if e = notificationConfiguration(ctx, store, merchant, name, value, authorize); e != nil {
		return nil, e
	}
	encoded, e := canonical(value)
	if e != nil {
		return nil, e
	}
	return &WebhookInbox{reader, sender, secretReference, encoded, secrets}, nil
}
func (s *WebhookInbox) validInbox() error {
	if s == nil || s.InvoiceReader == nil || s.secrets == nil || identifiers(s.sender, s.reference) != nil {
		return invalid()
	}
	return s.valid()
}
func (s *WebhookInbox) checkConfiguration(tx *sqlite.Tx) error {
	if _, e := s.store.merchant(tx, s.merchant, false); e != nil {
		return e
	}
	digest, e := recordHash([]any{s.sender})
	if e != nil {
		return e
	}
	row, e := one(tx, "SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?", s.store.instance, s.merchant, "webhook-inbox-"+digest)
	if e != nil {
		return e
	}
	if len(row) != 2 || row[0] != int64(0) || row[1] != s.configuration {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return nil
}

// Accept authenticates the original bytes before JSON parsing and atomically
// records PENDING state. A cancellation racing commit never establishes rollback;
// retry the exact stable event and body to recover its existing durable identity.
func (s *WebhookInbox) Accept(ctx context.Context, headers http.Header, body []byte, now *int64) (out InboxNotification, err error) {
	if e := s.validInbox(); e != nil {
		return out, e
	}
	if e := cancelled(ctx); e != nil {
		return out, e
	}
	observed, e := currentUTC(now)
	if e != nil {
		return out, e
	}
	secret, e := s.secrets.Get(s.reference)
	if e != nil {
		return out, e
	}
	verified, e := VerifyWebhook(secret, headers, body, uint64(observed))
	if e != nil {
		return out, e
	}
	exact := verified.ExactBody()
	if !utf8.Valid(exact) {
		return out, invalid()
	}
	decoded, e := (rpc.Codec{ResponseLimit: MaximumWebhookBodyBytes, DepthLimit: 32, NumericLimit: 256}).Decode(exact)
	if e != nil {
		return out, e
	}
	value, e := rpc.Object(decoded)
	if e != nil {
		return out, e
	}
	version, e := integer(value["schema_version"])
	if e != nil || version != 1 {
		return out, invalid()
	}
	payload, e := mapAt(value, "payload")
	if e != nil {
		return out, e
	}
	if value["event_id"] != verified.EventID() || value["source_id"] != s.sender || value["stream_id"] != s.merchant || value["genesis_hash"] != s.store.identity.Network().GenesisHash() || payload["merchant_id"] != s.merchant {
		return out, invalid()
	}
	err = s.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := s.checkConfiguration(tx); e != nil {
			return e
		}
		row, e := one(tx, "SELECT sequence,body,state,latest_timestamp FROM m_notification_inbox WHERE instance=? AND merchant=? AND sender=? AND event=?", s.store.instance, s.merchant, s.sender, verified.EventID())
		if e != nil {
			return e
		}
		if row == nil {
			maximum := s.store.backend.MaximumPending
			if maximum < 1 {
				return invalid()
			}
			full, e := one(tx, "SELECT 1 FROM m_notification_inbox WHERE instance=? AND merchant=? AND sender=? AND state='PENDING' ORDER BY sequence LIMIT 1 OFFSET ?", s.store.instance, s.merchant, s.sender, maximum-1)
			if e != nil {
				return e
			}
			if full != nil {
				return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			result, e := tx.Exec("INSERT INTO m_notification_inbox(instance,merchant,sender,event,body,first_seen,latest_timestamp,state) VALUES (?,?,?,?,?,?,?,'PENDING')", s.store.instance, s.merchant, s.sender, verified.EventID(), exact, observed, strconv.FormatUint(verified.Timestamp(), 10))
			if e != nil {
				return e
			}
			if result.LastInsertID < 1 {
				return invalid()
			}
			out = InboxNotification{result.LastInsertID, verified.EventID(), string(exact), false, false}
			return nil
		}
		sequence, e := integer(row[0])
		if e != nil || sequence < 1 {
			return invalid()
		}
		saved, ok := row[1].([]byte)
		if !ok || !bytes.Equal(saved, exact) {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		state, ok := row[2].(string)
		if !ok || state != "PENDING" && state != "ACKED" {
			return invalid()
		}
		text, ok := row[3].(string)
		if !ok {
			return invalid()
		}
		latest, e := strconv.ParseUint(text, 10, 64)
		if e != nil || strconv.FormatUint(latest, 10) != text {
			return invalid()
		}
		if verified.Timestamp() > latest {
			latest = verified.Timestamp()
		}
		if _, e = tx.Exec("UPDATE m_notification_inbox SET latest_timestamp=? WHERE sequence=?", strconv.FormatUint(latest, 10), sequence); e != nil {
			return e
		}
		out = InboxNotification{sequence, verified.EventID(), string(exact), true, state == "ACKED"}
		return nil
	})
	return
}
func (s *WebhookInbox) Pending(ctx context.Context, after int64, limit int) (out []InboxNotification, err error) {
	if e := s.validInbox(); e != nil {
		return nil, e
	}
	if after < 0 || limit < 1 || limit > 128 || limit > s.store.owner.Policy().MaximumPageSize() {
		return nil, invalid()
	}
	err = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		if e := s.checkConfiguration(tx); e != nil {
			return e
		}
		page, e := tx.Query("SELECT sequence,event,body FROM m_notification_inbox WHERE instance=? AND merchant=? AND sender=? AND state='PENDING' AND sequence>? ORDER BY sequence LIMIT ?", limit, s.store.instance, s.merchant, s.sender, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			sequence, e := integer(row[0])
			if e != nil || sequence < 1 {
				return invalid()
			}
			event, ok := row[1].(string)
			if !ok || identifiers(event) != nil {
				return invalid()
			}
			body, ok := row[2].([]byte)
			if !ok || len(body) > MaximumWebhookBodyBytes {
				return invalid()
			}
			out = append(out, InboxNotification{sequence, event, string(body), true, false})
		}
		return nil
	})
	return
}
func (s *WebhookInbox) Acknowledge(ctx context.Context, sequence int64) error {
	if e := s.validInbox(); e != nil {
		return e
	}
	if sequence < 1 {
		return invalid()
	}
	return s.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := s.checkConfiguration(tx); e != nil {
			return e
		}
		result, e := tx.Exec("UPDATE m_notification_inbox SET state='ACKED' WHERE instance=? AND merchant=? AND sender=? AND sequence=?", s.store.instance, s.merchant, s.sender, sequence)
		if e != nil {
			return e
		}
		if result.Changes != 1 {
			return invalid()
		}
		return nil
	})
}
func (WebhookInbox) String() string      { return "MerchantWebhookInbox([PUBLIC SCOPE REDACTED])" }
func (s *WebhookInbox) GoString() string { return s.String() }

func notificationLater(now, seconds int64) (int64, error) {
	if now < 0 || seconds < 0 || now > math.MaxInt64-seconds {
		return 0, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return now + seconds, nil
}
func notificationNow(ctx context.Context, clock func(context.Context) (int64, error)) (int64, error) {
	if e := cancelled(ctx); e != nil {
		return 0, e
	}
	value := time.Now().Unix()
	if clock != nil {
		var e error
		value, e = clock(ctx)
		if e != nil {
			return 0, e
		}
	}
	return value, utc(value)
}
