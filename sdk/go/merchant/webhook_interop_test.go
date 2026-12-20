// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Explicit maintainer fixture only; Python/Node are never application dependencies.
func TestWebhookPortableExport(t *testing.T) {
	root := os.Getenv("SDK10_WEBHOOK_EXPORT")
	if root == "" {
		t.Skip("explicit maintainer output required")
	}
	if e := os.MkdirAll(root, 0700); e != nil {
		t.Fatal(e)
	}
	store, _, _, _, _, _ := notificationFixture(t, 128)
	body := notificationBody(t, store, "merchant-a", store.instance, strings.Repeat("a", 64))
	secret := notificationSecret(t, 31)
	headers, e := WebhookHeaders(secret, 1700000000, strings.Repeat("a", 64), body)
	if e != nil {
		t.Fatal(e)
	}
	flat := map[string]string{}
	for k := range headers {
		flat[k] = headers.Get(k)
	}
	policy, e := (WebhookRetryPolicy{}).Record()
	if e != nil {
		t.Fatal(e)
	}
	merchantLiveWrite(t, filepath.Join(root, "GO.json"), map[string]any{"status": "PASS", "secret_hex": strings.Repeat("1f", 32), "body_hex": hex.EncodeToString(body), "headers": flat, "policy": policy})
}
func TestWebhookPortableReversePythonAndTypeScript(t *testing.T) {
	root := os.Getenv("SDK10_WEBHOOK_REVERSE")
	if root == "" {
		t.Skip("explicit maintainer input required")
	}
	store, _, _, _, _, _ := notificationFixture(t, 128)
	ctx := context.Background()
	secrets := notificationCollection(t, "portable", 31)
	inbox, e := NewWebhookInbox(ctx, store, "merchant-a", store.instance, "portable", secrets, true)
	if e != nil {
		t.Fatal(e)
	}
	var sequence int64
	for index, language := range []string{"PYTHON", "TYPESCRIPT"} {
		t.Run(language, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, language+".json"))
			if e != nil {
				t.Fatal(e)
			}
			var result struct {
				Status  string
				BodyHex string `json:"body_hex"`
				Headers map[string]string
			}
			if e = json.Unmarshal(raw, &result); e != nil || result.Status != "PASS" {
				t.Fatal(e)
			}
			body, e := hex.DecodeString(result.BodyHex)
			if e != nil {
				t.Fatal(e)
			}
			headers := http.Header{}
			for k, v := range result.Headers {
				headers.Set(k, v)
			}
			now := int64(1700000015 + index)
			receipt, e := inbox.Accept(ctx, headers, body, &now)
			if e != nil || receipt.Duplicate() != (index > 0) {
				t.Fatal("reverse language original body/dedup", e)
			}
			if index == 0 {
				sequence = receipt.Sequence()
			} else if receipt.Sequence() != sequence {
				t.Fatal("reverse retry changed permanent identity")
			}
		})
	}
	pending, e := inbox.Pending(ctx, 0, 128)
	if e != nil || len(pending) != 1 {
		t.Fatal("reverse source independently duplicated effect", e)
	}
}

func FuzzWebhookCanonicalHeadersAndExactBody(f *testing.F) {
	f.Add("1700000000", "stable-event", []byte(`{"amount":"9007199254740993"}`))
	f.Add("18446744073709551615", "event", []byte{0, 255})
	f.Add("+1", "bad", []byte{})
	secret, _ := NewWebhookSecret([]byte(strings.Repeat("f", 32)))
	f.Fuzz(func(t *testing.T, timestamp, event string, body []byte) {
		if len(timestamp) > 32 || len(event) > 256 || len(body) > 4096 {
			return
		}
		headers := http.Header{"X-Mercatura-Version": []string{"1"}, "X-Mercatura-Timestamp": []string{timestamp}, "X-Mercatura-Event-Id": []string{event}, "X-Mercatura-Signature": []string{strings.Repeat("0", 96)}}
		if _, e := VerifyWebhook(secret, headers, body, 1700000000); e == nil {
			t.Fatal("synthetic zero code accepted")
		}
		if identifiers(event) != nil {
			return
		}
		headers, e := WebhookHeaders(secret, 1700000000, event, body)
		if e != nil {
			t.Fatal(e)
		}
		v, e := VerifyWebhook(secret, headers, body, 1700000300)
		if e != nil || string(v.ExactBody()) != string(body) || v.EventID() != event {
			t.Fatal("functional canonical round trip", e)
		}
	})
}
