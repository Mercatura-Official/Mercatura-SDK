// SPDX-License-Identifier: MIT
package merchant

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func notificationSecret(t *testing.T, value byte) *WebhookSecret {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = value
	}
	secret, e := NewWebhookSecret(key)
	if e != nil {
		t.Fatal(e)
	}
	return secret
}

func TestWebhookApprovedFourCrossLanguageReferenceVectors(t *testing.T) {
	path := filepath.Join("testdata", "sdk8_webhook_reference_vectors.json")
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var vectors struct {
		Cases []struct{ Name, SecretHex, Timestamp, Event, EventHex, BodyHex, FrameHex, MAC string }
	}
	var data struct {
		Cases []map[string]string `json:"cases"`
	}
	if e = json.Unmarshal(raw, &data); e != nil || len(data.Cases) != 4 {
		t.Fatal(e)
	}
	for _, row := range data.Cases {
		vectors.Cases = append(vectors.Cases, struct{ Name, SecretHex, Timestamp, Event, EventHex, BodyHex, FrameHex, MAC string }{row["name"], row["secret_hex"], row["timestamp_uint64_decimal"], row["event_id_utf8"], row["event_id_hex"], row["body_hex"], row["frame_hex"], row["hmac_sha3_384_hex"]})
	}
	for _, row := range vectors.Cases {
		t.Run(row.Name, func(t *testing.T) {
			key, e := hex.DecodeString(row.SecretHex)
			if e != nil {
				t.Fatal(e)
			}
			secret, e := NewWebhookSecret(key)
			if e != nil {
				t.Fatal(e)
			}
			timestamp, e := strconv.ParseUint(row.Timestamp, 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			body, e := hex.DecodeString(row.BodyHex)
			if e != nil {
				t.Fatal(e)
			}
			frame, e := WebhookFrame(timestamp, row.Event, body)
			if e != nil || hex.EncodeToString(frame) != row.FrameHex || hex.EncodeToString([]byte(row.Event)) != row.EventHex {
				t.Fatal("approved frame mismatch", e)
			}
			mac, e := WebhookMAC(secret, timestamp, row.Event, body)
			if e != nil || mac != row.MAC {
				t.Fatal("approved established HMAC mismatch", e)
			}
		})
	}
}

func TestWebhookAuthenticationExactBytesCanonicalHeadersAndTimestampBounds(t *testing.T) {
	secret := notificationSecret(t, 0xa5)
	body := []byte(`{"amount_base_units":"9007199254740993","label":"MercaWeave café"}`)
	headers, e := WebhookHeaders(secret, 1000, "stable-event", body)
	if e != nil {
		t.Fatal(e)
	}
	for _, now := range []uint64{700, 1000, 1300} {
		verified, e := VerifyWebhook(secret, headers, body, now)
		if e != nil || verified.Timestamp() != 1000 || verified.EventID() != "stable-event" || string(verified.ExactBody()) != string(body) {
			t.Fatal("inclusive tolerance and exact body", now, e)
		}
		copied := verified.ExactBody()
		copied[0] = 'X'
		if verified.ExactBody()[0] != '{' {
			t.Fatal("mutable verified body")
		}
	}
	for _, now := range []uint64{699, 1301, math.MaxUint64} {
		if _, e = VerifyWebhook(secret, headers, body, now); e == nil {
			t.Fatal("outside inclusive timestamp tolerance")
		}
	}
	if _, e = VerifyWebhook(secret, headers, append(append([]byte{}, body...), ' '), 1000); e == nil {
		t.Fatal("body was parsed or reserialized before authentication")
	}
	maximum, e := WebhookHeaders(secret, math.MaxUint64, "max-event", nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = VerifyWebhook(secret, maximum, nil, math.MaxUint64-300); e != nil {
		t.Fatal("unsigned timestamp overflow", e)
	}
	if _, e = VerifyWebhook(secret, maximum, nil, math.MaxUint64-301); e == nil {
		t.Fatal("unsigned skew boundary")
	}
	for _, kind := range []string{"duplicate-case", "duplicate-value", "timestamp-leading-zero", "timestamp-plus", "timestamp-negative", "timestamp-overflow", "version", "uppercase-code", "short-code", "unicode-id", "too-many-headers"} {
		t.Run(kind, func(t *testing.T) {
			h := headers.Clone()
			switch kind {
			case "duplicate-case":
				h["x-mercatura-event-id"] = []string{"stable-event"}
			case "duplicate-value":
				h["X-Mercatura-Event-Id"] = []string{"stable-event", "stable-event"}
			case "timestamp-leading-zero":
				h.Set("X-Mercatura-Timestamp", "01000")
			case "timestamp-plus":
				h.Set("X-Mercatura-Timestamp", "+1000")
			case "timestamp-negative":
				h.Set("X-Mercatura-Timestamp", "-1")
			case "timestamp-overflow":
				h.Set("X-Mercatura-Timestamp", "18446744073709551616")
			case "version":
				h.Set("X-Mercatura-Version", "2")
			case "uppercase-code":
				h.Set("X-Mercatura-Signature", strings.ToUpper(h.Get("X-Mercatura-Signature")))
			case "short-code":
				h.Set("X-Mercatura-Signature", strings.Repeat("a", 94))
			case "unicode-id":
				h.Set("X-Mercatura-Event-Id", "event-货币")
			case "too-many-headers":
				for i := 0; i < 129; i++ {
					h[fmt.Sprint("ignored-", i)] = []string{"x"}
				}
			}
			if _, e := VerifyWebhook(secret, h, body, 1000); e == nil {
				t.Fatal("malformed authenticated headers accepted")
			}
		})
	}
	lower := http.Header{}
	for name, values := range headers {
		lower[strings.ToLower(name)] = values
	}
	if _, e = VerifyWebhook(secret, lower, body, 1000); e != nil {
		t.Fatal("case-insensitive headers", e)
	}
}

func TestWebhookImmutableDedicatedSecretsAndWireResourceBounds(t *testing.T) {
	key := []byte(strings.Repeat("k", 32))
	secret, e := NewWebhookSecret(key)
	if e != nil {
		t.Fatal(e)
	}
	original, e := WebhookMAC(secret, 0, "id", nil)
	if e != nil {
		t.Fatal(e)
	}
	key[0] = 'x'
	again, e := WebhookMAC(secret, 0, "id", nil)
	if e != nil || original != again {
		t.Fatal("secret retained caller-managed bytes", e)
	}
	for _, size := range []int{0, 31, 4097} {
		if _, e = NewWebhookSecret(make([]byte, size)); e == nil {
			t.Fatal("invalid dedicated secret size")
		}
	}
	serialized, e := json.Marshal(secret)
	if e != nil || strings.Contains(string(serialized), strings.Repeat("k", 20)) || strings.Contains(fmt.Sprintf("%#v %+v", secret, secret), strings.Repeat("k", 20)) {
		t.Fatal("notification key exposed")
	}
	if _, e = WebhookMAC(nil, 0, "id", nil); e == nil {
		t.Fatal("nil secret")
	}
	if _, e = WebhookMAC(&WebhookSecret{}, 0, "id", nil); e == nil {
		t.Fatal("zero secret")
	}
	for _, id := range []string{"", string([]byte{0xff}), strings.Repeat("a", 65536)} {
		if _, e = WebhookFrame(0, id, nil); e == nil {
			t.Fatal("framing identifier bound")
		}
	}
	frame, e := WebhookFrame(math.MaxUint64, strings.Repeat("a", 65535), make([]byte, MaximumWebhookBodyBytes))
	if e != nil || len(frame) != len(webhookPrefix)+8+2+65535+4+MaximumWebhookBodyBytes {
		t.Fatal("maximum framing sizes", e)
	}
	if _, e = WebhookFrame(0, "id", make([]byte, MaximumWebhookBodyBytes+1)); e == nil {
		t.Fatal("body byte bound")
	}
}

func TestWebhookRetryPolicyApprovedDefaultsAndBoundedConfiguration(t *testing.T) {
	policy, e := NewWebhookRetryPolicy(WebhookRetryOptions{})
	if e != nil {
		t.Fatal(e)
	}
	record, e := policy.Record()
	if e != nil || record["maximum_attempts"].(json.Number).String() != "6" || record["timeout_seconds"].(json.Number).String() != "10" {
		t.Fatal(e)
	}
	want := []int64{15, 60, 300, 900, 3600}
	delays := policy.DelaysSeconds()
	for i, d := range delays {
		if d != want[i] {
			t.Fatal("approved retry delay")
		}
	}
	delays[0] = 0
	if policy.DelaysSeconds()[0] != 15 {
		t.Fatal("mutable policy")
	}
	if _, e = NewWebhookRetryPolicy(WebhookRetryOptions{MaximumAttempts: 1, DelaysSeconds: []int64{}}); e != nil {
		t.Fatal("explicit single attempt policy", e)
	}
	for _, options := range []WebhookRetryOptions{{MaximumAttempts: 7}, {MaximumAttempts: 2, DelaysSeconds: []int64{14}}, {MaximumAttempts: 3, DelaysSeconds: []int64{60, 15}}, {TimeoutSeconds: 31}, {MaximumBodyBytes: MaximumWebhookBodyBytes + 1}, {MaximumResponseBytes: 65537}} {
		if _, e = NewWebhookRetryPolicy(options); e == nil {
			t.Fatal("unqualified retry configuration")
		}
	}
}
