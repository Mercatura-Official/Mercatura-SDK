// SPDX-License-Identifier: MIT
package merchant

import (
	"crypto/hmac"
	"crypto/sha3"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const WebhookTimestampTolerance uint64 = 300
const MaximumWebhookBodyBytes = 262144
const webhookPrefix = "Mercatura/MerchantWebhook/v1\x00"

var webhookAuthNames = []string{"x-mercatura-version", "x-mercatura-timestamp", "x-mercatura-event-id", "x-mercatura-signature"}

// WebhookSecret is immutable dedicated notification material, never a wallet
// handle or financial authority. Zero is invalid. Construction copies key bytes;
// no accessor or serialization exposes them. Provision separately from custody.
type WebhookSecret struct{ key string }

// NewWebhookSecret copies32..4096 dedicated notification-secret bytes. It owns
// no native resource, starts no worker and never consults wallet/RPC credentials.
func NewWebhookSecret(key []byte) (*WebhookSecret, error) {
	if len(key) < 32 || len(key) > 4096 {
		return nil, invalid()
	}
	return &WebhookSecret{string(key)}, nil
}
func (s *WebhookSecret) valid() error {
	if s == nil || len(s.key) < 32 || len(s.key) > 4096 {
		return invalid()
	}
	return nil
}
func (WebhookSecret) String() string     { return "MerchantWebhookSecret([REDACTED])" }
func (s WebhookSecret) GoString() string { return s.String() }

// VerifiedWebhook is an immutable authenticated observation. It grants no
// spending, fulfillment, recipient-selection or financial-reconciliation power.
type VerifiedWebhook struct {
	event     string
	timestamp uint64
	body      string
}

func (v VerifiedWebhook) EventID() string   { return v.event }
func (v VerifiedWebhook) Timestamp() uint64 { return v.timestamp }
func (v VerifiedWebhook) ExactBody() []byte { return []byte(v.body) }
func (VerifiedWebhook) String() string      { return "VerifiedMerchantWebhook([BODY REDACTED])" }
func (v VerifiedWebhook) GoString() string  { return v.String() }

// WebhookFrame implements the approved v1 length-framed wire primitive. It
// preserves arbitrary valid UTF8 IDs and binary bodies without normalization.
// The HTTP profile separately restricts event IDs to the established SDK grammar.
func WebhookFrame(timestamp uint64, eventID string, body []byte) ([]byte, error) {
	if !utf8.ValidString(eventID) || len(eventID) < 1 || len(eventID) > 65535 || len(body) > MaximumWebhookBodyBytes {
		return nil, invalid()
	}
	frame := make([]byte, len(webhookPrefix)+8+2+len(eventID)+4+len(body))
	position := copy(frame, webhookPrefix)
	binary.BigEndian.PutUint64(frame[position:], timestamp)
	position += 8
	binary.BigEndian.PutUint16(frame[position:], uint16(len(eventID)))
	position += 2
	position += copy(frame[position:], eventID)
	binary.BigEndian.PutUint32(frame[position:], uint32(len(body)))
	position += 4
	copy(frame[position:], body)
	return frame, nil
}
func webhookCode(secret *WebhookSecret, timestamp uint64, eventID string, body []byte) ([]byte, error) {
	if e := secret.valid(); e != nil {
		return nil, e
	}
	frame, e := WebhookFrame(timestamp, eventID, body)
	if e != nil {
		return nil, e
	}
	mac := hmac.New(func() hash.Hash { return sha3.New384() }, []byte(secret.key))
	_, _ = mac.Write(frame)
	return mac.Sum(nil), nil
}

// WebhookMAC returns the canonical96 lowercase hex HMAC-SHA3-384 code.
func WebhookMAC(secret *WebhookSecret, timestamp uint64, eventID string, body []byte) (string, error) {
	code, e := webhookCode(secret, timestamp, eventID, body)
	if e != nil {
		return "", e
	}
	return hex.EncodeToString(code), nil
}

// WebhookHeaders authenticates a fresh delivery timestamp and the exact original
// stable event ID/body. Retries must preserve the ID/body and call this again.
func WebhookHeaders(secret *WebhookSecret, timestamp uint64, eventID string, body []byte) (http.Header, error) {
	if identifiers(eventID) != nil {
		return nil, invalid()
	}
	code, e := WebhookMAC(secret, timestamp, eventID, body)
	if e != nil {
		return nil, e
	}
	headers := http.Header{}
	headers.Set("X-Mercatura-Version", "1")
	headers.Set("X-Mercatura-Timestamp", strconv.FormatUint(timestamp, 10))
	headers.Set("X-Mercatura-Event-Id", eventID)
	headers.Set("X-Mercatura-Signature", code)
	return headers, nil
}
func webhookHeaderValues(headers http.Header, onlyAuthentication bool) (map[string]string, error) {
	if len(headers) > 128 {
		return nil, invalid()
	}
	values := map[string]string{}
	count := 0
	for name, entries := range headers {
		count += len(entries)
		if count > 128 {
			return nil, invalid()
		}
		lower := strings.ToLower(name)
		recognized := contains(webhookAuthNames, lower)
		if !recognized {
			if onlyAuthentication {
				return nil, invalid()
			}
			continue
		}
		if len(entries) != 1 {
			return nil, invalid()
		}
		if _, seen := values[lower]; seen {
			return nil, invalid()
		}
		value := entries[0]
		if len(value) > 2048 {
			return nil, invalid()
		}
		for _, c := range value {
			if c < 32 || c > 126 {
				return nil, invalid()
			}
		}
		values[lower] = value
	}
	if len(values) != 4 {
		return nil, invalid()
	}
	return values, nil
}

// VerifyWebhook authenticates the exact body before interpretation. Canonical
// fixed-length codes use constant-time comparison. Skew300seconds is inclusive;
// uint64 subtraction is ordered to avoid overflow, including above signed64.
func VerifyWebhook(secret *WebhookSecret, headers http.Header, body []byte, now uint64) (VerifiedWebhook, error) {
	if len(body) > MaximumWebhookBodyBytes {
		return VerifiedWebhook{}, invalid()
	}
	snapshot := string(body)
	values, e := webhookHeaderValues(headers, false)
	if e != nil {
		return VerifiedWebhook{}, e
	}
	if values["x-mercatura-version"] != "1" {
		return VerifiedWebhook{}, invalid()
	}
	event := values["x-mercatura-event-id"]
	if identifiers(event) != nil {
		return VerifiedWebhook{}, invalid()
	}
	text := values["x-mercatura-timestamp"]
	timestamp, e := strconv.ParseUint(text, 10, 64)
	if e != nil || strconv.FormatUint(timestamp, 10) != text {
		return VerifiedWebhook{}, invalid()
	}
	signature := values["x-mercatura-signature"]
	if len(signature) != 96 {
		return VerifiedWebhook{}, invalid()
	}
	received, e := hex.DecodeString(signature)
	if e != nil || hex.EncodeToString(received) != signature {
		return VerifiedWebhook{}, invalid()
	}
	expected, e := webhookCode(secret, timestamp, event, []byte(snapshot))
	if e != nil {
		return VerifiedWebhook{}, e
	}
	sameCode := hmac.Equal(expected, received)
	var skew uint64
	if now >= timestamp {
		skew = now - timestamp
	} else {
		skew = timestamp - now
	}
	if !sameCode || skew > WebhookTimestampTolerance {
		return VerifiedWebhook{}, invalid()
	}
	return VerifiedWebhook{event, timestamp, snapshot}, nil
}

type WebhookRetryOptions struct {
	MaximumAttempts                        int
	DelaysSeconds                          []int64
	TimeoutSeconds                         int64
	MaximumBodyBytes, MaximumResponseBytes int
}

// WebhookRetryPolicy is immutable. Zero selects the approved six attempts,
// 15/60/300/900/3600-second retry delays,10-second deadline,256KiB body and64KiB
// entire HTTP response budget. Configuration can only narrow qualified bounds.
type WebhookRetryPolicy struct {
	attempts       int
	delays         []int64
	timeout        int64
	body, response int
}

func NewWebhookRetryPolicy(o WebhookRetryOptions) (WebhookRetryPolicy, error) {
	p := WebhookRetryPolicy{6, []int64{15, 60, 300, 900, 3600}, 10, MaximumWebhookBodyBytes, 65536}
	if o.MaximumAttempts != 0 {
		p.attempts = o.MaximumAttempts
	}
	if o.DelaysSeconds != nil {
		p.delays = append([]int64{}, o.DelaysSeconds...)
	}
	if o.TimeoutSeconds != 0 {
		p.timeout = o.TimeoutSeconds
	}
	if o.MaximumBodyBytes != 0 {
		p.body = o.MaximumBodyBytes
	}
	if o.MaximumResponseBytes != 0 {
		p.response = o.MaximumResponseBytes
	}
	if p.attempts < 1 || p.attempts > 6 || len(p.delays) != p.attempts-1 || p.timeout < 1 || p.timeout > 30 || p.body < 1 || p.body > MaximumWebhookBodyBytes || p.response < 1 || p.response > 65536 {
		return WebhookRetryPolicy{}, invalid()
	}
	previous := int64(15)
	for _, delay := range p.delays {
		if delay < previous || delay > 3600 {
			return WebhookRetryPolicy{}, invalid()
		}
		previous = delay
	}
	return p, nil
}
func (p WebhookRetryPolicy) normalized() (WebhookRetryPolicy, error) {
	if p.attempts == 0 {
		return NewWebhookRetryPolicy(WebhookRetryOptions{})
	}
	return NewWebhookRetryPolicy(WebhookRetryOptions{p.attempts, p.delays, p.timeout, p.body, p.response})
}
func (p WebhookRetryPolicy) Record() (map[string]any, error) {
	p, e := p.normalized()
	if e != nil {
		return nil, e
	}
	return cloneRecord(map[string]any{"maximum_attempts": int64(p.attempts), "delays_seconds": append([]int64{}, p.delays...), "timeout_seconds": p.timeout, "maximum_body_bytes": int64(p.body), "maximum_response_bytes": int64(p.response)})
}
func (p WebhookRetryPolicy) MaximumAttempts() int { p, _ = p.normalized(); return p.attempts }
func (p WebhookRetryPolicy) DelaysSeconds() []int64 {
	p, _ = p.normalized()
	return append([]int64{}, p.delays...)
}
func (p WebhookRetryPolicy) TimeoutSeconds() int64 { p, _ = p.normalized(); return p.timeout }
func (WebhookRetryPolicy) String() string {
	return "MerchantWebhookRetryPolicy(bounded, notification-only)"
}
func (p WebhookRetryPolicy) GoString() string { return p.String() }
