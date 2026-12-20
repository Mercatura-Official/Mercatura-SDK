// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func webhookConsumer(stream *EventStream, subscription string) (string, error) {
	digest, e := recordHash([]any{stream.store.instance, stream.merchant, subscription})
	return "webhook-" + digest, e
}
func webhookConfigurationName(subscription string) (string, error) {
	digest, e := recordHash([]any{subscription})
	return "webhook-" + digest, e
}

// RegisterWebhook explicitly records immutable endpoint, secret-reference and
// bounded retry policy, then subscribes its durable consumer. It sends nothing.
func RegisterWebhook(ctx context.Context, stream *EventStream, subscription string, endpoint WebhookEndpoint, secretReference string, policy WebhookRetryPolicy, authorize bool) error {
	if e := stream.validEvents(); e != nil {
		return e
	}
	if identifiers(subscription, secretReference) != nil || !endpoint.Valid() {
		return invalid()
	}
	p, e := policy.Record()
	if e != nil {
		return e
	}
	target, e := endpoint.Record()
	if e != nil {
		return e
	}
	name, e := webhookConfigurationName(subscription)
	if e != nil {
		return e
	}
	if e = notificationConfiguration(ctx, stream.store, stream.merchant, name, map[string]any{"version": int64(1), "subscription": subscription, "endpoint": target, "secret_ref": secretReference, "policy": p}, authorize); e != nil {
		return e
	}
	consumer, e := webhookConsumer(stream, subscription)
	if e != nil {
		return e
	}
	return stream.Subscribe(ctx, consumer)
}
func notificationStrings(value any) ([]string, error) {
	entries, ok := value.([]any)
	if !ok {
		return nil, invalid()
	}
	out := make([]string, len(entries))
	for i, v := range entries {
		var ok bool
		out[i], ok = v.(string)
		if !ok {
			return nil, invalid()
		}
	}
	return out, nil
}
func webhookPolicyFrom(value map[string]any) (WebhookRetryPolicy, error) {
	if len(value) != 5 {
		return WebhookRetryPolicy{}, invalid()
	}
	attempts, e := integer(value["maximum_attempts"])
	if e != nil || attempts < 1 || attempts > 6 {
		return WebhookRetryPolicy{}, invalid()
	}
	timeout, e := integer(value["timeout_seconds"])
	if e != nil {
		return WebhookRetryPolicy{}, e
	}
	body, e := integer(value["maximum_body_bytes"])
	if e != nil || body < 1 || body > MaximumWebhookBodyBytes {
		return WebhookRetryPolicy{}, invalid()
	}
	response, e := integer(value["maximum_response_bytes"])
	if e != nil || response < 1 || response > 65536 {
		return WebhookRetryPolicy{}, invalid()
	}
	entries, ok := value["delays_seconds"].([]any)
	if !ok || len(entries) > 5 {
		return WebhookRetryPolicy{}, invalid()
	}
	delays := make([]int64, len(entries))
	for i, v := range entries {
		delays[i], e = integer(v)
		if e != nil {
			return WebhookRetryPolicy{}, e
		}
	}
	return NewWebhookRetryPolicy(WebhookRetryOptions{int(attempts), delays, timeout, int(body), int(response)})
}
func webhookEndpointFrom(value map[string]any) (WebhookEndpoint, error) {
	if len(value) != 3 {
		return WebhookEndpoint{}, invalid()
	}
	url, ok := value["url"].(string)
	if !ok {
		return WebhookEndpoint{}, invalid()
	}
	pins, e := notificationStrings(value["pinned_ips"])
	if e != nil {
		return WebhookEndpoint{}, e
	}
	permitted, e := notificationStrings(value["permitted_private_ips"])
	if e != nil {
		return WebhookEndpoint{}, e
	}
	return NewWebhookEndpoint(url, WebhookEndpointOptions{pins, permitted})
}

type WebhookDispatcherOptions struct {
	// Transport is borrowed. Nil creates an owned default verified transport.
	Transport *PinnedWebhookHTTPS
	// Clock is a trusted context-aware UTC-second source; nil uses time.Now.
	Clock func(context.Context) (int64, error)
}
type WebhookDeliveryOutcome struct {
	EventID, State string
	Attempts       int
	NextAt         *int64
	HTTPStatus     *int
}

func (WebhookDeliveryOutcome) String() string {
	return "MerchantWebhookDeliveryOutcome([CONTENTS REDACTED])"
}
func (o WebhookDeliveryOutcome) GoString() string { return o.String() }

// WebhookDispatcher owns no wallet and starts no worker. Each explicit Step is
// bounded; durable leases fence competing handles and retain uncertain attempts.
// Close cancels/drains its calls and closes only an automatically owned transport.
// Exact stable event/body bytes survive retries; delivery is at least once.
type WebhookDispatcher struct{ state *webhookDispatcherState }
type webhookDispatcherState struct {
	mu                                                     sync.Mutex
	gate                                                   sync.Mutex
	closed                                                 bool
	work                                                   sync.WaitGroup
	ctx                                                    context.Context
	cancel                                                 context.CancelFunc
	stream                                                 *EventStream
	subscription, consumer, reference, name, configuration string
	secrets                                                *NotificationSecrets
	endpoint                                               WebhookEndpoint
	policy                                                 WebhookRetryPolicy
	transport                                              *PinnedWebhookHTTPS
	ownsTransport                                          bool
	clock                                                  func(context.Context) (int64, error)
}

func NewWebhookDispatcher(ctx context.Context, stream *EventStream, subscription string, secrets *NotificationSecrets, options WebhookDispatcherOptions) (*WebhookDispatcher, error) {
	if e := stream.validEvents(); e != nil {
		return nil, e
	}
	if identifiers(subscription) != nil || secrets == nil {
		return nil, invalid()
	}
	name, e := webhookConfigurationName(subscription)
	if e != nil {
		return nil, e
	}
	var configuration string
	e = stream.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?", stream.store.instance, stream.merchant, name)
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != int64(0) {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		text, ok := row[1].(string)
		if !ok || len(text) > 16384 {
			return invalid()
		}
		configuration = text
		return nil
	})
	if e != nil {
		return nil, e
	}
	record, e := object(configuration)
	if e != nil || len(record) != 5 {
		return nil, invalid()
	}
	version, e := integer(record["version"])
	if e != nil || version != 1 || record["subscription"] != subscription {
		return nil, invalid()
	}
	endpointRecord, e := mapAt(record, "endpoint")
	if e != nil {
		return nil, e
	}
	endpoint, e := webhookEndpointFrom(endpointRecord)
	if e != nil {
		return nil, e
	}
	policyRecord, e := mapAt(record, "policy")
	if e != nil {
		return nil, e
	}
	policy, e := webhookPolicyFrom(policyRecord)
	if e != nil {
		return nil, e
	}
	reference, ok := record["secret_ref"].(string)
	if !ok || identifiers(reference) != nil {
		return nil, invalid()
	}
	if _, e = secrets.Get(reference); e != nil {
		return nil, e
	}
	transport := options.Transport
	owns := transport == nil
	if owns {
		transport, e = NewPinnedWebhookHTTPS(endpoint, PinnedWebhookOptions{})
		if e != nil {
			return nil, e
		}
	} else if !transport.Endpoint().Equal(endpoint) {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	consumer, e := webhookConsumer(stream, subscription)
	if e != nil {
		if owns {
			transport.Close()
		}
		return nil, e
	}
	if e = stream.Subscribe(ctx, consumer); e != nil {
		if owns {
			transport.Close()
		}
		return nil, e
	}
	lifetime, cancel := context.WithCancel(context.Background())
	return &WebhookDispatcher{&webhookDispatcherState{ctx: lifetime, cancel: cancel, stream: stream, subscription: subscription, consumer: consumer, reference: reference, name: name, configuration: configuration, secrets: secrets, endpoint: endpoint, policy: policy, transport: transport, ownsTransport: owns, clock: options.Clock}}, nil
}
func (d *WebhookDispatcher) Close() error {
	if d == nil || d.state == nil {
		return nil
	}
	s := d.state
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		s.cancel()
	}
	s.mu.Unlock()
	if s.ownsTransport {
		s.transport.Close()
	}
	s.work.Wait()
	return nil
}
func (d *WebhookDispatcher) begin(ctx context.Context) (context.Context, func(), error) {
	if e := cancelled(ctx); e != nil {
		return nil, nil, e
	}
	if d == nil || d.state == nil {
		return nil, nil, invalid()
	}
	s := d.state
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, nil, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if !s.gate.TryLock() {
		s.mu.Unlock()
		return nil, nil, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	s.work.Add(1)
	s.mu.Unlock()
	work, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	stop := context.AfterFunc(s.ctx, func() { cancel(); close(done) })
	return work, func() {
		cancel()
		if !stop() {
			<-done
		}
		s.gate.Unlock()
		s.work.Done()
	}, nil
}
func (s *webhookDispatcherState) check(tx *sqlite.Tx) error {
	if _, e := s.stream.store.merchant(tx, s.stream.merchant, false); e != nil {
		return e
	}
	row, e := one(tx, "SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?", s.stream.store.instance, s.stream.merchant, s.name)
	if e != nil {
		return e
	}
	if len(row) != 2 || row[0] != int64(0) || row[1] != s.configuration {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return nil
}

func (s *webhookDispatcherState) load(tx *sqlite.Tx, event Event) (string, int, map[string]any, error) {
	if e := s.check(tx); e != nil {
		return "", 0, nil, e
	}
	digest := sha256.Sum256(event.ExactBody())
	fingerprint := hex.EncodeToString(digest[:])
	row, e := one(tx, "SELECT state,attempts,details FROM m_delivery WHERE instance=? AND merchant=? AND subscription=? AND event=?", s.stream.store.instance, s.stream.merchant, s.subscription, event.ID())
	if e != nil {
		return "", 0, nil, e
	}
	if row == nil {
		return "RETRY_WAIT", 0, map[string]any{"version": int64(1), "sequence": event.Sequence(), "body_sha256": fingerprint, "next_at": int64(0), "lease_until": nil, "token": nil, "last_timestamp": nil, "http_status": nil}, nil
	}
	state, ok := row[0].(string)
	if !ok || !contains([]string{"SENDING", "RETRY_WAIT", "ACKED", "EXHAUSTED", "FAILURE_ACKED"}, state) {
		return "", 0, nil, invalid()
	}
	attempts, e := integer(row[1])
	if e != nil || attempts < 1 || attempts > int64(s.policy.attempts) {
		return "", 0, nil, invalid()
	}
	text, ok := row[2].(string)
	if !ok || len(text) > 16384 {
		return "", 0, nil, invalid()
	}
	details, e := object(text)
	if e != nil || len(details) != 8 {
		return "", 0, nil, invalid()
	}
	version, e := integer(details["version"])
	if e != nil || version != 1 || details["sequence"] != event.Sequence() || details["body_sha256"] != fingerprint {
		return "", 0, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	for _, name := range []string{"next_at", "lease_until", "last_timestamp"} {
		value, present := details[name]
		if !present {
			return "", 0, nil, invalid()
		}
		if value != nil {
			n, e := integer(value)
			if e != nil || utc(n) != nil {
				return "", 0, nil, invalid()
			}
		}
	}
	if status := details["http_status"]; status != nil {
		n, e := integer(status)
		if e != nil || n < 100 || n > 599 {
			return "", 0, nil, invalid()
		}
	}
	if state == "SENDING" {
		token, ok := details["token"].(string)
		raw, e := hex.DecodeString(token)
		if !ok || e != nil || len(raw) != 16 || hex.EncodeToString(raw) != token || details["lease_until"] == nil || details["last_timestamp"] == nil || details["next_at"] != nil {
			return "", 0, nil, invalid()
		}
	} else if details["token"] != nil || details["lease_until"] != nil {
		return "", 0, nil, invalid()
	}
	if state == "RETRY_WAIT" && details["next_at"] == nil || state != "RETRY_WAIT" && details["next_at"] != nil || state == "EXHAUSTED" && int(attempts) != s.policy.attempts {
		return "", 0, nil, invalid()
	}
	if state == "ACKED" {
		status, e := integer(details["http_status"])
		if e != nil || status < 200 || status >= 300 {
			return "", 0, nil, invalid()
		}
	}
	return state, int(attempts), details, nil
}
func (s *webhookDispatcherState) save(tx *sqlite.Tx, event Event, state string, attempts int, details map[string]any) error {
	text, e := canonical(details)
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO m_delivery VALUES (?,?,?,?,?,?,?) ON CONFLICT(instance,merchant,subscription,event) DO UPDATE SET state=excluded.state,attempts=excluded.attempts,details=excluded.details", s.stream.store.instance, s.stream.merchant, s.subscription, event.ID(), state, int64(attempts), text)
	return e
}
func webhookOutcome(event Event, state string, attempts int, details map[string]any) (WebhookDeliveryOutcome, error) {
	out := WebhookDeliveryOutcome{EventID: event.ID(), State: state, Attempts: attempts}
	if value := details["next_at"]; value != nil {
		n, e := integer(value)
		if e != nil {
			return out, e
		}
		out.NextAt = &n
	}
	if value := details["http_status"]; value != nil {
		n, e := integer(value)
		if e != nil {
			return out, e
		}
		status := int(n)
		out.HTTPStatus = &status
	}
	return out, nil
}

// Step attempts at most16 notifications synchronously, preserving head-of-line
// ordering. A failed/uncertain POST consumes an attempt and waits durably. A
// recovered SENDING lease never implies non-delivery; receiver dedup is required.
func (d *WebhookDispatcher) Step(ctx context.Context, maximumEvents int) (out []WebhookDeliveryOutcome, err error) {
	if maximumEvents < 1 || maximumEvents > 16 {
		return nil, invalid()
	}
	ctx, release, e := d.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	s := d.state
	for range maximumEvents {
		batch, e := s.stream.Read(ctx, s.consumer, 1)
		if e != nil {
			return out, e
		}
		if len(batch) == 0 {
			if _, e = s.stream.Publish(ctx, 128); e != nil {
				return out, e
			}
			batch, e = s.stream.Read(ctx, s.consumer, 1)
			if e != nil {
				return out, e
			}
		}
		if len(batch) == 0 {
			break
		}
		event := batch[0]
		now, e := notificationNow(ctx, s.clock)
		if e != nil {
			return out, e
		}
		var state string
		var attempts int
		var details map[string]any
		acknowledge, deferred := false, false
		claimToken := ""
		e = s.stream.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
			var e error
			state, attempts, details, e = s.load(tx, event)
			if e != nil {
				return e
			}
			if state == "ACKED" || state == "FAILURE_ACKED" {
				acknowledge = true
				return nil
			}
			if state == "SENDING" {
				until, e := integer(details["lease_until"])
				if e != nil {
					return e
				}
				if now < until {
					deferred = true
					details["next_at"] = until
					state = "DEFERRED"
					return nil
				}
				state = "EXHAUSTED"
				var next any
				if attempts < s.policy.attempts {
					state = "RETRY_WAIT"
					n, e := notificationLater(now, s.policy.delays[attempts-1])
					if e != nil {
						return e
					}
					next = n
				}
				details["next_at"] = next
				details["lease_until"] = nil
				details["token"] = nil
				if e = s.save(tx, event, state, attempts, details); e != nil {
					return e
				}
			}
			if state == "EXHAUSTED" {
				deferred = true
				return nil
			}
			next, e := integer(details["next_at"])
			if e != nil {
				return e
			}
			if now < next {
				state = "DEFERRED"
				deferred = true
				return nil
			}
			if len(event.body) > s.policy.body {
				return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			claimToken, e = token()
			if e != nil {
				return e
			}
			lease, e := notificationLater(now, s.policy.timeout+5)
			if e != nil {
				return e
			}
			attempts++
			details["next_at"] = nil
			details["lease_until"] = lease
			details["token"] = claimToken
			details["last_timestamp"] = now
			details["http_status"] = nil
			state = "SENDING"
			return s.save(tx, event, state, attempts, details)
		})
		if e != nil {
			return out, e
		}
		if acknowledge {
			if e = s.stream.Acknowledge(ctx, s.consumer, event.Sequence()); e != nil {
				return out, e
			}
			outcome, e := webhookOutcome(event, state, attempts, details)
			if e != nil {
				return out, e
			}
			out = append(out, outcome)
			continue
		}
		if deferred {
			outcome, e := webhookOutcome(event, state, attempts, details)
			if e != nil {
				return out, e
			}
			out = append(out, outcome)
			break
		}
		var status *int
		if s.transport.Endpoint().Equal(s.endpoint) {
			if secret, e := s.secrets.Get(s.reference); e == nil {
				if headers, e := WebhookHeaders(secret, uint64(now), event.ID(), event.ExactBody()); e == nil {
					if result, e := s.transport.Post(ctx, headers, event.ExactBody(), s.policy); e == nil {
						value := result.Status
						status = &value
					}
				}
			}
		}
		// Attempt state already exists. A caller cancellation or completed delivery
		// must not discard evidence; bounded independent cleanup persists the result.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		finished, e := notificationNow(cleanup, s.clock)
		if e != nil {
			cancel()
			return out, e
		}
		if finished < now {
			finished = now
		}
		e = s.stream.store.atomic(cleanup, true, func(tx *sqlite.Tx) error {
			actual, count, latest, e := s.load(tx, event)
			if e != nil {
				return e
			}
			if actual != "SENDING" || count != attempts || latest["token"] != claimToken {
				return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			success := status != nil && *status >= 200 && *status < 300
			state = "RETRY_WAIT"
			if success {
				state = "ACKED"
			} else if attempts >= s.policy.attempts {
				state = "EXHAUSTED"
			}
			latest["token"] = nil
			latest["lease_until"] = nil
			latest["http_status"] = nil
			if status != nil {
				latest["http_status"] = int64(*status)
			}
			latest["next_at"] = nil
			if state == "RETRY_WAIT" {
				next, e := notificationLater(finished, s.policy.delays[attempts-1])
				if e != nil {
					return e
				}
				latest["next_at"] = next
			}
			details = latest
			return s.save(tx, event, state, attempts, latest)
		})
		if e == nil && state == "ACKED" {
			e = s.stream.Acknowledge(cleanup, s.consumer, event.Sequence())
		}
		cancel()
		if e != nil {
			return out, e
		}
		outcome, e := webhookOutcome(event, state, attempts, details)
		if e != nil {
			return out, e
		}
		out = append(out, outcome)
		if state != "ACKED" {
			break
		}
	}
	return out, nil
}

// AcknowledgeFailure explicitly releases an exhausted notification. It performs
// no financial action and never turns an exhausted event into delivered success.
func (d *WebhookDispatcher) AcknowledgeFailure(ctx context.Context, authorize bool) error {
	if !authorize {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	ctx, release, e := d.begin(ctx)
	if e != nil {
		return e
	}
	defer release()
	s := d.state
	batch, e := s.stream.Read(ctx, s.consumer, 1)
	if e != nil {
		return e
	}
	if len(batch) != 1 {
		return invalid()
	}
	event := batch[0]
	e = s.stream.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, attempts, details, e := s.load(tx, event)
		if e != nil {
			return e
		}
		if state != "EXHAUSTED" && state != "FAILURE_ACKED" {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return s.save(tx, event, "FAILURE_ACKED", attempts, details)
	})
	if e != nil {
		return e
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.stream.Acknowledge(cleanup, s.consumer, event.Sequence())
}
func (WebhookDispatcher) String() string      { return "MerchantWebhookDispatcher([PUBLIC SCOPE REDACTED])" }
func (d *WebhookDispatcher) GoString() string { return d.String() }

// WebhookAPI is the deployed application boundary; every call rechecks NOTIFY,
// merchant identity and the durable grant. The owner-side dispatcher remains
// separate from trusted application administration and carries no custody key.
type WebhookAPI struct {
	client     *Client
	dispatcher *WebhookDispatcher
}

func NewWebhookAPI(ctx context.Context, client *Client, dispatcher *WebhookDispatcher) (*WebhookAPI, error) {
	if e := client.valid(); e != nil {
		return nil, e
	}
	if dispatcher == nil || dispatcher.state == nil {
		return nil, invalid()
	}
	s := dispatcher.state
	if client.scope.store.owner != s.stream.store.owner || client.scope.store.instance != s.stream.store.instance || client.scope.merchant != s.stream.merchant {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	if e := client.Require(ctx, Notify, false); e != nil {
		return nil, e
	}
	return &WebhookAPI{client, dispatcher}, nil
}
func (a *WebhookAPI) Step(ctx context.Context, maximum int) ([]WebhookDeliveryOutcome, error) {
	if a == nil || a.client == nil || a.dispatcher == nil {
		return nil, invalid()
	}
	if e := a.client.Require(ctx, Notify, false); e != nil {
		return nil, e
	}
	return a.dispatcher.Step(ctx, maximum)
}
func (a *WebhookAPI) AcknowledgeFailure(ctx context.Context, authorize bool) error {
	if a == nil || a.client == nil || a.dispatcher == nil {
		return invalid()
	}
	if e := a.client.Require(ctx, Notify, false); e != nil {
		return e
	}
	return a.dispatcher.AcknowledgeFailure(ctx, authorize)
}
func (WebhookAPI) String() string      { return "MerchantWebhookAPI([PUBLIC GRANT REDACTED])" }
func (a *WebhookAPI) GoString() string { return a.String() }
