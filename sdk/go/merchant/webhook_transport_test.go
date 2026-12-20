// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"encoding/pem"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func ownedWebhookServer(t *testing.T, handler http.Handler) (*httptest.Server, WebhookEndpoint, []byte) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	endpoint, e := NewWebhookEndpoint(server.URL, WebhookEndpointOptions{PermittedPrivateIPs: []string{"127.0.0.1"}})
	if e != nil {
		t.Fatal(e)
	}
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	return server, endpoint, ca
}
func webhookPostFixture(t *testing.T, endpoint WebhookEndpoint, ca []byte) *PinnedWebhookHTTPS {
	t.Helper()
	transport, e := NewPinnedWebhookHTTPS(endpoint, PinnedWebhookOptions{TrustedCA: ca})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { transport.Close() })
	return transport
}
func webhookTestHeaders(t *testing.T) http.Header {
	t.Helper()
	h, e := WebhookHeaders(notificationSecret(t, 11), 1700000000, "owned-stable-event", []byte(`{}`))
	if e != nil {
		t.Fatal(e)
	}
	return h
}

func TestWebhookEndpointExplicitPinsPrivateIsolationAndAddressBounds(t *testing.T) {
	for _, row := range []struct {
		url           string
		pins, allowed []string
	}{
		{"https://8.8.8.8/notify", nil, nil}, {"https://EXAMPLE.com:443/a?b=c", []string{"8.8.8.8", "1.1.1.1"}, nil}, {"https://127.0.0.1:1234/", nil, []string{"127.0.0.1"}}, {"https://[::1]/", nil, []string{"::1"}}, {"https://[::ffff:127.0.0.1]/", nil, []string{"::ffff:7f00:1"}},
	} {
		endpoint, e := NewWebhookEndpoint(row.url, WebhookEndpointOptions{row.pins, row.allowed})
		if e != nil || !endpoint.Valid() {
			t.Fatal("explicit approved endpoint", row.url, e)
		}
		record, e := endpoint.Record()
		if e != nil || record["url"] != row.url {
			t.Fatal("immutable endpoint record", e)
		}
		row.pins = append(row.pins, "192.0.2.1")
		copy, e := endpoint.Record()
		if e != nil || !same(record, copy) {
			t.Fatal("mutable endpoint", e)
		}
	}
	for _, row := range []struct {
		url           string
		pins, allowed []string
	}{
		{"http://example.com", []string{"8.8.8.8"}, nil}, {"https://example.com", nil, nil}, {"https://user:password@example.com", []string{"8.8.8.8"}, nil}, {"https://example.com/#fragment", []string{"8.8.8.8"}, nil}, {"https://example.com:", []string{"8.8.8.8"}, nil}, {"https://example.com:0", []string{"8.8.8.8"}, nil}, {"https://example.com:65536", []string{"8.8.8.8"}, nil}, {"https://-bad.example", []string{"8.8.8.8"}, nil}, {"https://bad..example", []string{"8.8.8.8"}, nil}, {"https://example.com", []string{"8.8.8.8", "8.8.8.8"}, nil}, {"https://127.0.0.1", nil, nil}, {"https://127.0.0.1", []string{"8.8.8.8"}, []string{"127.0.0.1"}}, {"https://169.254.169.254", nil, []string{"169.254.169.254"}}, {"https://[::ffff:169.254.169.254]", nil, []string{"::ffff:a9fe:a9fe"}}, {"https://0.0.0.0", nil, []string{"0.0.0.0"}}, {"https://224.0.0.1", nil, []string{"224.0.0.1"}}, {"https://[fe80::1]", nil, []string{"fe80::1"}}, {"https://[ff02::1]", nil, []string{"ff02::1"}}, {"https://[::%zone]", nil, []string{"::"}}, {"https://example.com/\r\ninjected", []string{"8.8.8.8"}, nil},
	} {
		if _, e := NewWebhookEndpoint(row.url, WebhookEndpointOptions{row.pins, row.allowed}); e == nil {
			t.Fatal("unsafe or ambiguous endpoint", row.url)
		}
	}
	if _, e := NewPinnedWebhookHTTPS(WebhookEndpoint{}, PinnedWebhookOptions{}); e == nil {
		t.Fatal("zero endpoint")
	}
}

func TestWebhookOwnedTLSVerifiedHostNoDNSNoRedirectAndExactBody(t *testing.T) {
	var requests atomic.Int64
	body := []byte(`{ "amount_base_units" : "9007199254740993" }`)
	secret := notificationSecret(t, 17)
	server, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		observed, e := io.ReadAll(io.LimitReader(r.Body, MaximumWebhookBodyBytes+1))
		if e != nil || string(observed) != string(body) || r.Method != "POST" {
			t.Error("exact owned request", e)
		}
		if _, e := VerifyWebhook(secret, r.Header, observed, 1700000000); e != nil {
			t.Error("actual owned TLS authentication", e)
		}
		w.Header().Set("Content-Length", "2")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	}))
	headers, e := WebhookHeaders(secret, 1700000000, "owned-stable-event", body)
	if e != nil {
		t.Fatal(e)
	}
	transport := webhookPostFixture(t, endpoint, ca)
	result, e := transport.Post(context.Background(), headers, body, WebhookRetryPolicy{})
	if e != nil || result.Status != 200 || result.ResponseBytes < 2 || result.TLSVersion != "TLSv1.2" && result.TLSVersion != "TLSv1.3" {
		t.Fatal("verified owned TLS", result, e)
	}
	// httptest's actual certificate contains example.com. The transport connects
	// to the explicitly pinned socket and verifies that original DNS name.
	host, port, e := net.SplitHostPort(strings.TrimPrefix(server.URL, "https://"))
	if e != nil || host != "127.0.0.1" {
		t.Fatal(e)
	}
	named, e := NewWebhookEndpoint("https://example.com:"+port+"/", WebhookEndpointOptions{PinnedIPs: []string{host}, PermittedPrivateIPs: []string{host}})
	if e != nil {
		t.Fatal(e)
	}
	namedTransport := webhookPostFixture(t, named, ca)
	if _, e = namedTransport.Post(context.Background(), headers, body, WebhookRetryPolicy{}); e != nil {
		t.Fatal("pinned hostname TLS", e)
	}
	untrusted, e := NewPinnedWebhookHTTPS(endpoint, PinnedWebhookOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer untrusted.Close()
	if _, e = untrusted.Post(context.Background(), headers, body, WebhookRetryPolicy{}); e == nil {
		t.Fatal("untrusted certificate accepted")
	}
	wrong, e := NewWebhookEndpoint("https://wrong.invalid:"+port+"/", WebhookEndpointOptions{PinnedIPs: []string{host}, PermittedPrivateIPs: []string{host}})
	if e != nil {
		t.Fatal(e)
	}
	wrongTransport := webhookPostFixture(t, wrong, ca)
	if _, e = wrongTransport.Post(context.Background(), headers, body, WebhookRetryPolicy{}); e == nil {
		t.Fatal("hostname certificate mismatch accepted")
	}
	if requests.Load() != 2 {
		t.Fatal("unexpected DNS/pin replay or insecure request", requests.Load())
	}
	var redirects atomic.Int64
	_, redirectEndpoint, redirectCA := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirects.Add(1)
		w.Header().Set("Location", server.URL+"/not-authorized")
		w.WriteHeader(302)
	}))
	redirect := webhookPostFixture(t, redirectEndpoint, redirectCA)
	if result, e = redirect.Post(context.Background(), headers, body, WebhookRetryPolicy{}); e != nil || result.Status != 302 || redirects.Load() != 1 || requests.Load() != 2 {
		t.Fatal("redirect followed", result, e)
	}
}

func TestWebhookHTTPResponseBudgetsAndAmbiguousDisconnectNeverReplay(t *testing.T) {
	responses := []struct {
		name, raw string
		accepted  bool
		status    int
	}{
		{"too-many-informational", strings.Repeat("HTTP/1.1 100 Continue\r\n\r\n", 17) + "HTTP/1.1 204 No Content\r\nContent-Length: 0\r\n\r\n", false, 0},
		{"ok", "HTTP/1.1 204 No Content\r\nContent-Length: 0\r\n\r\n", true, 204}, {"informational", "HTTP/1.1 100 Continue\r\n\r\nHTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nOK", true, 200}, {"duplicate-length", "HTTP/1.1 200 OK\r\nContent-Length: 1\r\nContent-Length: 1\r\n\r\nx", false, 0}, {"length-transfer", "HTTP/1.1 200 OK\r\nContent-Length: 1\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n", false, 0}, {"noncanonical-length", "HTTP/1.1 200 OK\r\nContent-Length: 01\r\n\r\nx", false, 0}, {"compressed", "HTTP/1.1 200 OK\r\nContent-Length: 1\r\nContent-Encoding: gzip\r\n\r\nx", false, 0}, {"oversized", "HTTP/1.1 200 OK\r\nContent-Length: 70000\r\n\r\n", false, 0}, {"truncated", "HTTP/1.1 200 OK\r\nContent-Length: 3\r\n\r\nx", false, 0}, {"disconnect", "", false, 0},
	}
	for _, test := range responses {
		t.Run(test.name, func(t *testing.T) {
			var count atomic.Int64
			_, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count.Add(1)
				io.Copy(io.Discard, r.Body)
				connection, buffer, e := w.(http.Hijacker).Hijack()
				if e != nil {
					t.Error(e)
					return
				}
				defer connection.Close()
				buffer.WriteString(test.raw)
				buffer.Flush()
			}))
			transport := webhookPostFixture(t, endpoint, ca)
			result, e := transport.Post(context.Background(), webhookTestHeaders(t), []byte(`{}`), WebhookRetryPolicy{})
			if (e == nil) != test.accepted || test.accepted && result.Status != test.status || count.Load() != 1 {
				t.Fatal("bounded response or ambiguous retry", result, count.Load(), e)
			}
		})
	}
}

func TestWebhookCancellationCloseAndSeventeenCallAdmissionAreBounded(t *testing.T) {
	started := make(chan struct{}, 1)
	releaseServer := make(chan struct{})
	var count atomic.Int64
	_, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-releaseServer:
		case <-r.Context().Done():
		}
		w.WriteHeader(204)
	}))
	defer close(releaseServer)
	transport := webhookPostFixture(t, endpoint, ca)
	headers := webhookTestHeaders(t)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := transport.Post(canceled, headers, []byte(`{}`), WebhookRetryPolicy{}); e == nil || count.Load() != 0 {
		t.Fatal("cancellation before dispatch")
	}
	var wg sync.WaitGroup
	done := make(chan error, 17)
	for i := 0; i < 17; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := transport.Post(context.Background(), headers, []byte(`{}`), WebhookRetryPolicy{})
			done <- e
		}()
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("owned request not dispatched")
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		transport.state.mu.Lock()
		admitted := len(transport.state.slots)
		transport.state.mu.Unlock()
		if admitted == 17 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("bounded queue not filled")
		}
		time.Sleep(time.Millisecond)
	}
	if _, e := transport.Post(context.Background(), headers, []byte(`{}`), WebhookRetryPolicy{}); e == nil {
		t.Fatal("waiting queue exceeded16")
	}
	closed := make(chan error, 1)
	go func() { closed <- transport.Close() }()
	select {
	case e := <-closed:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Close failed to cancel/drain owned sockets and waiting calls")
	}
	wg.Wait()
	close(done)
	for e := range done {
		if e == nil {
			t.Fatal("closed in-flight call claimed success")
		}
	}
	if count.Load() != 1 {
		t.Fatal("queued request dispatched after Close", count.Load())
	}
	if _, e := transport.Post(context.Background(), headers, []byte(`{}`), WebhookRetryPolicy{}); e == nil {
		t.Fatal("closed transport accepted work")
	}
}

func TestWebhookAbsoluteDeadlineIncludesTLSAndResponseRead(t *testing.T) {
	started := make(chan struct{}, 1)
	_, endpoint, ca := ownedWebhookServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		started <- struct{}{}
		w.Header().Set("Content-Length", "10")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	transport := webhookPostFixture(t, endpoint, ca)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	before := time.Now()
	if _, e := transport.Post(ctx, webhookTestHeaders(t), []byte(`{}`), WebhookRetryPolicy{}); e == nil || time.Since(before) > 2*time.Second {
		t.Fatal("unbounded context-aware response read", e)
	}
	select {
	case <-started:
	default:
		t.Fatal("deadline did not exercise after-dispatch response")
	}
	// No additional outgoing socket is created by response recovery.
	if strconv.Itoa(len(transport.state.connections)) != "0" {
		t.Fatal("response socket leaked")
	}
}
