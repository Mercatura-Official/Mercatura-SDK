// SPDX-License-Identifier: MIT
package rpc

import (
	"context"
	"crypto/x509"
	"encoding/json"
	std "errors"
	"fmt"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type localFixture struct {
	badChallenge       atomic.Int32
	badVersion         atomic.Bool
	maintenanceVersion atomic.Bool
	password           atomic.Value
	server             *httptest.Server
	network            network.Parameters
	mu                 sync.Mutex
	sequences          map[string][]string
	violation          string
	calls              atomic.Int64
	wrong              atomic.Bool
	closeNext          atomic.Bool
	override           func(http.ResponseWriter, *http.Request, map[string]any) bool
}

func fixture(t *testing.T, params network.Parameters, secure bool) *localFixture {
	t.Helper()
	f := &localFixture{network: params, sequences: map[string][]string{}}
	f.password.Store("synthetic-password")
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "user" || p != f.password.Load().(string) {
			w.WriteHeader(401)
			return
		}
		var value any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if e := decoder.Decode(&value); e != nil {
			w.WriteHeader(400)
			return
		}
		handle := func(request map[string]any) map[string]any {
			method, _ := request["method"].(string)
			id := request["id"]
			f.mu.Lock()
			steps := f.sequences[r.RemoteAddr]
			if len(steps) < 3 {
				expected := []string{"getblockchaininfo", "getblockhash", "getnetworkinfo"}[len(steps)]
				if method != expected || r.URL.EscapedPath() != "/" {
					f.violation = "operation before per-socket verification"
				}
				f.sequences[r.RemoteAddr] = append(steps, method)
			}
			verified := len(steps) >= 3
			f.mu.Unlock()
			if verified {
				f.calls.Add(1)
				if f.override != nil && f.override(w, r, request) {
					return nil
				}
			}
			var result any
			switch method {
			case "getblockchaininfo":
				chain := f.network.RPCChain()
				if f.wrong.Load() {
					chain = "WRONG"
				}
				result = map[string]any{"chain": chain, "blocks": json.Number("178"), "headers": json.Number("178"), "initialblockdownload": false}
				if challenge := f.network.ExpectedSignetChallenge(); challenge != nil {
					if f.badChallenge.Load() != 2 {
						text := fmt.Sprintf("%x", challenge)
						if f.badChallenge.Load() == 1 {
							text = "52"
						}
						result.(map[string]any)["signet_challenge"] = text
					}
				}
			case "getblockhash":
				result = f.network.GenesisHash()
			case "getnetworkinfo":
				version := json.Number("10004")
				if f.badVersion.Load() {
					version = json.Number("10006")
				} else if f.maintenanceVersion.Load() {
					version = json.Number("10005")
				}
				result = map[string]any{"version": version}
			case "getblockcount":
				result = json.Number("9007199254740993")
			case "getwalletinfo":
				result = map[string]any{"route": r.URL.EscapedPath(), "private_keys_enabled": false}
			case "help":
				result = "getblockcount\ngetblockchaininfo\ngetnetworkinfo\ngetblockhash\nhelp\ngetwalletinfo\n"
			default:
				result = nil
			}
			return map[string]any{"jsonrpc": "2.0", "id": id, "result": result}
		}
		if list, ok := value.([]any); ok {
			results := []any{}
			for i := len(list) - 1; i >= 0; i-- {
				results = append(results, handle(list[i].(map[string]any)))
			}
			_ = json.NewEncoder(w).Encode(results)
			return
		}
		if f.closeNext.Swap(false) {
			w.Header().Set("Connection", "close")
		}
		result := handle(value.(map[string]any))
		if result != nil {
			_ = json.NewEncoder(w).Encode(result)
		}
	})
	if secure {
		f.server = httptest.NewTLSServer(handler)
	} else {
		f.server = httptest.NewServer(handler)
	}
	t.Cleanup(func() {
		f.server.Close()
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.violation != "" {
			t.Error(f.violation)
		}
	})
	return f
}
func (f *localFixture) client(t *testing.T, config Config, trusted bool) *Client {
	t.Helper()
	parsed, e := url.Parse(f.server.URL)
	if e != nil {
		t.Fatal(e)
	}
	port, _ := strconv.ParseUint(parsed.Port(), 10, 16)
	options := EndpointOptions{Host: parsed.Hostname(), Port: uint16(port), HTTPS: parsed.Scheme == "https"}
	if options.HTTPS && trusted {
		options.TLSRoots = x509.NewCertPool()
		options.TLSRoots.AddCert(f.server.Certificate())
	}
	endpoint, e := NewEndpoint(f.network, options)
	if e != nil {
		t.Fatal(e)
	}
	credentials, _ := NewCredentials("user", "synthetic-password")
	provider, _ := StaticCredentials(credentials)
	client, e := New(endpoint, provider, config)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}
func checkCode(t *testing.T, err error, code sdk.Code) *sdk.Error {
	t.Helper()
	var typed *sdk.Error
	if !std.As(err, &typed) || !std.Is(err, code) {
		t.Fatalf("got %v want code %d", err, code)
	}
	return typed
}
func TestPhysicalConnectionVerificationAndWalletScope(t *testing.T) {
	params, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, params, false)
	client := f.client(t, Config{Connections: 1, DisableRetries: true}, true)
	if client.State() != Disconnected || client.FinanciallyReady() {
		t.Fatal("construction side effect")
	}
	value, e := client.Call(context.Background(), "getblockcount", nil)
	if e != nil || value.(json.Number).String() != "9007199254740993" || client.State() != Ready || !client.Synchronized() || client.FinanciallyReady() {
		t.Fatal("verified RPC evidence", value, e)
	}
	wallet, e := client.ForWallet("scope +/?#é")
	if e != nil {
		t.Fatal(e)
	}
	defer wallet.Close()
	value, e = wallet.Call(context.Background(), "getwalletinfo", nil)
	if e != nil || value.(map[string]any)["route"] != wallet.Endpoint().Path() {
		t.Fatal("wallet routing", value, e)
	}
	if _, e = client.Call(context.Background(), "getwalletinfo", nil); e == nil {
		t.Fatal("wallet fallback")
	}
	f.mu.Lock()
	count := len(f.sequences)
	f.mu.Unlock()
	if count != 1 {
		t.Fatal("unbounded or unreused connections", count)
	}
	_ = wallet.Close()
	if _, e = wallet.Call(context.Background(), "getblockcount", nil); e == nil {
		t.Fatal("closed wallet")
	}
	if _, e = client.Call(context.Background(), "getblockcount", nil); e != nil {
		t.Fatal("child close affected root", e)
	}
}
func TestSDK3RPC001SocketReplacementIdentity(t *testing.T) {
	params, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, params, false)
	client := f.client(t, Config{Connections: 1, DisableRetries: true}, true)
	if _, e := client.Call(context.Background(), "getblockcount", nil); e != nil {
		t.Fatal(e)
	}
	f.closeNext.Store(true)
	if _, e := client.Call(context.Background(), "getblockcount", nil); e != nil {
		t.Fatal(e)
	}
	f.wrong.Store(true)
	_, e := client.Call(context.Background(), "getblockcount", nil)
	checkCode(t, e, sdk.NETWORK_MISMATCH)
	if f.calls.Load() != 2 {
		t.Fatal("operation reached unverified replacement")
	}
	f.mu.Lock()
	count := len(f.sequences)
	f.mu.Unlock()
	if count != 2 {
		t.Fatal("expected replaced physical socket", count)
	}
}
func TestSDK3NET002DefaultAndCustomSignet(t *testing.T) {
	for _, challenge := range [][]byte{nil, {0x51}, make([]byte, 253)} {
		t.Run(fmt.Sprint(len(challenge)), func(t *testing.T) {
			p, e := network.New(network.Signet, network.Options{SignetChallenge: challenge})
			if e != nil {
				t.Fatal(e)
			}
			f := fixture(t, p, false)
			client := f.client(t, Config{DisableRetries: true}, true)
			if _, e := client.Call(context.Background(), "getblockcount", nil); e != nil {
				t.Fatal(e)
			}
			if client.State() != Ready {
				t.Fatal("signet not verified")
			}
		})
	}
}
func TestTLSAndAuthentication(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, true)
	untrusted := f.client(t, Config{DisableRetries: true}, false)
	_, e := untrusted.Call(context.Background(), "getblockcount", nil)
	checkCode(t, e, sdk.TLS_VALIDATION_FAILED)
	trusted := f.client(t, Config{DisableRetries: true}, true)
	if _, e = trusted.Call(context.Background(), "getblockcount", nil); e != nil {
		t.Fatal("owned TLS", e)
	}
	wrong, _ := NewCredentials("user", "WRONG-SECRET")
	provider, _ := StaticCredentials(wrong)
	bad, e := New(trusted.Endpoint(), provider, Config{DisableRetries: true})
	if e != nil {
		t.Fatal(e)
	}
	defer bad.Close()
	_, e = bad.Call(context.Background(), "getblockcount", nil)
	checkCode(t, e, sdk.AUTHENTICATION_FAILED)
	if strings.Contains(fmt.Sprintf("%v %#v", e, wrong), "WRONG-SECRET") {
		t.Fatal("credential leak")
	}
	if f.calls.Load() != 1 {
		t.Fatal("auth failure dispatched application work")
	}
}
func TestCancellationFinancialAmbiguityAndNoReplay(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	entered := make(chan struct{})
	released := make(chan struct{})
	defer close(released)
	var sends atomic.Int64
	f.override = func(w http.ResponseWriter, r *http.Request, o map[string]any) bool {
		if o["method"] != "sendrawtransaction" {
			return false
		}
		sends.Add(1)
		close(entered)
		select {
		case <-released:
		case <-r.Context().Done():
		}
		return true
	}
	client := f.client(t, Config{Connections: 1}, true)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, e := client.invoke(ctx, []Request{{"sendrawtransaction", []any{"owned-mock-only"}}}, true)
		done <- e
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("dispatch did not occur")
	}
	cancel()
	select {
	case e := <-done:
		typed := checkCode(t, e, sdk.REQUEST_CANCELLED)
		if typed.Outcome() != m.Ambiguous || !typed.ReconciliationRequired() || !std.Is(e, context.Canceled) {
			t.Fatal("lost uncertain execution", e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancellation goroutine leaked")
	}
	if sends.Load() != 1 {
		t.Fatal("financial replay")
	}
	before, cancelBefore := context.WithCancel(context.Background())
	cancelBefore()
	_, e := client.invoke(before, []Request{{"sendrawtransaction", []any{"owned-mock-only"}}}, true)
	typed := checkCode(t, e, sdk.REQUEST_CANCELLED)
	if typed.Outcome() != m.NotSubmitted || sends.Load() != 1 {
		t.Fatal("before dispatch outcome")
	}
	_, e = client.Call(context.Background(), "sendrawtransaction", []any{"must-not-dispatch"})
	checkCode(t, e, sdk.UNQUALIFIED_COMPATIBILITY)
}
func TestBoundedQueueAndRootClose(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	entered := make(chan struct{}, 1)
	released := make(chan struct{})
	defer close(released)
	f.override = func(w http.ResponseWriter, r *http.Request, o map[string]any) bool {
		if o["method"] == "getblockcount" {
			select {
			case entered <- struct{}{}:
			default:
			}
			select {
			case <-released:
			case <-r.Context().Done():
			}
			return true
		}
		return false
	}
	client := f.client(t, Config{Connections: 1, Queued: 1, DisableRetries: true}, true)
	done := make(chan error, 2)
	go func() { _, e := client.Call(context.Background(), "getblockcount", nil); done <- e }()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("fixture not entered")
	}
	go func() { _, e := client.Call(context.Background(), "getblockcount", nil); done <- e }()
	deadline := time.Now().Add(time.Second)
	for len(client.root.pending) < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	_, e := client.Call(context.Background(), "getblockcount", nil)
	checkCode(t, e, sdk.QUEUE_LIMIT_EXCEEDED)
	_ = client.Close()
	for range 2 {
		select {
		case e := <-done:
			if e == nil {
				t.Fatal("close claimed success")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("pending work leaked")
		}
	}
	if client.State() != Closed {
		t.Fatal("state")
	}
}
func TestOwnedBatchAndPublicFinancialBoundary(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	client := f.client(t, Config{DisableRetries: true}, true)
	responses, e := client.Batch(context.Background(), []Request{{"getblockcount", nil}, {"help", map[string]any{"value": json.Number("18446744073709551615")}}})
	if e != nil || len(responses) != 2 || responses[0].Result().(json.Number).String() != "9007199254740993" {
		t.Fatal("batch order", e)
	}
	for _, method := range []string{"sendrawtransaction", "walletprocesspsbt", "getnewaddress", "createwallet", "unknown"} {
		if _, e := client.Call(context.Background(), method, nil); e == nil {
			t.Fatal("financial bypass", method)
		}
	}
	if _, e = client.Batch(context.Background(), []Request{{"getblockcount", nil}, {"sendrawtransaction", nil}}); e == nil {
		t.Fatal("financial batch bypass")
	}
	if _, e = client.Administrative(context.Background(), Request{"ping", nil}, false); e == nil {
		t.Fatal("admin implicit authorization")
	}
	if _, e = client.Administrative(context.Background(), Request{"ping", nil}, true); e != nil {
		t.Fatal("admin explicit authorization", e)
	}
	if len(Catalogue()) != 160 {
		t.Fatal("catalogue")
	}
	Catalogue()[0].Name = "MUTATED"
	if Catalogue()[0].Name == "MUTATED" {
		t.Fatal("catalogue alias")
	}
}
func TestCookieOwnershipRotationAndSecretDiagnostics(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cookie")
	if e := os.WriteFile(path, []byte("user:synthetic-password\n"), 0600); e != nil {
		t.Fatal(e)
	}
	provider, e := NewCookieCredentials(path)
	if e != nil {
		t.Fatal(e)
	}
	credentials, e := provider.Credentials(context.Background(), false)
	if runtime.GOOS != "linux" {
		checkCode(t, e, sdk.INSECURE_CREDENTIAL_STORAGE)
		if credentials.valid() {
			t.Fatal("unsupported cookie provider returned credentials")
		}
		return
	}
	if e != nil || !credentials.valid() {
		t.Fatal("owned cookie", e)
	}
	if e = os.WriteFile(path, []byte("user:changed-password"), 0600); e != nil {
		t.Fatal(e)
	}
	rotated, e := provider.Credentials(context.Background(), true)
	if e != nil || rotated.header() == credentials.header() {
		t.Fatal("rotation")
	}
	for _, v := range []any{provider, credentials, staticCredentials{credentials}} {
		raw, _ := json.Marshal(v)
		if strings.Contains(fmt.Sprintf("%v %#v %s", v, v, raw), "password") {
			t.Fatal("secret diagnostic leak")
		}
	}
	if e = os.Chmod(path, 0644); e != nil {
		t.Fatal(e)
	}
	_, e = provider.Credentials(context.Background(), false)
	checkCode(t, e, sdk.INSECURE_CREDENTIAL_STORAGE)
	if e = os.Chmod(path, 0600); e != nil {
		t.Fatal(e)
	}
	link := filepath.Join(dir, "link")
	if e = os.Symlink(path, link); e != nil {
		t.Fatal(e)
	}
	symlink, _ := NewCookieCredentials(link)
	_, e = symlink.Credentials(context.Background(), false)
	checkCode(t, e, sdk.INVALID_COOKIE)
}

func TestReadOnlyRetryMalformedAndResourceFailure(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	var mode atomic.Int32
	var failed atomic.Bool
	f.override = func(w http.ResponseWriter, r *http.Request, o map[string]any) bool {
		if o["method"] != "getblockcount" {
			return false
		}
		switch mode.Load() {
		case 0:
			if !failed.Swap(true) {
				conn, _, e := w.(http.Hijacker).Hijack()
				if e == nil {
					_ = conn.Close()
				}
				return true
			}
		case 1:
			_, _ = w.Write([]byte("{invalid-json"))
			return true
		case 2:
			w.Header().Set("Content-Length", "1025")
			_, _ = w.Write([]byte(strings.Repeat("x", 1025)))
			return true
		case 3:
			w.Header().Set("Location", "https://unowned.invalid/")
			w.WriteHeader(302)
			return true
		}
		return false
	}
	client := f.client(t, Config{Connections: 1, Retries: 1, Codec: Codec{ResponseLimit: 1024}}, true)
	if _, e := client.Call(context.Background(), "getblockcount", nil); e != nil {
		t.Fatal("read-only retry", e)
	}
	if f.calls.Load() != 2 {
		t.Fatal("read-only retry count")
	}
	for _, test := range []struct {
		mode int32
		code sdk.Code
	}{{1, sdk.INVALID_JSON}, {2, sdk.RESPONSE_SIZE_LIMIT_EXCEEDED}, {3, sdk.REDIRECT_REJECTED}} {
		mode.Store(test.mode)
		before := f.calls.Load()
		_, e := client.Call(context.Background(), "getblockcount", nil)
		checkCode(t, e, test.code)
		if f.calls.Load() != before+1 {
			t.Fatal("invalid response retried")
		}
	}
}
func TestRejectMissingChallengeAndWrongCore(t *testing.T) {
	for _, mode := range []int32{1, 2} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			p, _ := network.New(network.Signet, network.Options{})
			f := fixture(t, p, false)
			f.badChallenge.Store(mode)
			client := f.client(t, Config{DisableRetries: true}, true)
			_, e := client.Call(context.Background(), "getblockcount", nil)
			var typed *sdk.Error
			if !std.As(e, &typed) || typed.Outcome() != m.NotSubmitted || client.State() == Ready || f.calls.Load() != 0 {
				t.Fatal("bad signet identity reached application", e)
			}
		})
	}
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	f.badVersion.Store(true)
	client := f.client(t, Config{DisableRetries: true}, true)
	_, e := client.Call(context.Background(), "getblockcount", nil)
	checkCode(t, e, sdk.UNSUPPORTED_CORE_VERSION)
	if f.calls.Load() != 0 {
		t.Fatal("wrong Core version dispatched application")
	}
}
func TestMaintenanceCoreVersion(t *testing.T) {
	profile, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, profile, false)
	f.maintenanceVersion.Store(true)
	client := f.client(t, Config{DisableRetries: true}, true)
	if _, err := client.Call(context.Background(), "getblockcount", nil); err != nil {
		t.Fatal(err)
	}
	if client.Compatibility() != CompatibilityReferenceMatch || client.FinanciallyReady() {
		t.Fatal("compatibility and financial readiness must remain separate")
	}
}

func TestCapabilitiesAndRequiredAvailability(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	client := f.client(t, Config{DisableRetries: true, RequiredMethods: []string{"getblockcount"}}, true)
	for method, want := range map[string]CapabilityState{"getblockcount": CapabilityAvailable, "getzmqnotifications": CapabilityUnavailable, "unknown": CapabilityUnsupported} {
		got, e := client.Capability(context.Background(), method)
		if e != nil || got != want {
			t.Fatal("capability", method, got, e)
		}
	}
	if client.Compatibility() != CompatibilityReferenceMatch || client.FinanciallyReady() {
		t.Fatal("compatibility/readiness conflated")
	}
	missing := f.client(t, Config{DisableRetries: true, RequiredMethods: []string{"getzmqnotifications"}}, true)
	_, e := missing.Call(context.Background(), "getblockcount", nil)
	checkCode(t, e, sdk.CAPABILITY_UNAVAILABLE)
}
func TestCookieDefinitiveReadOnlyRefresh(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	path := filepath.Join(t.TempDir(), "cookie")
	if e := os.WriteFile(path, []byte("user:synthetic-password"), 0600); e != nil {
		t.Fatal(e)
	}
	var changed atomic.Bool
	f.override = func(w http.ResponseWriter, r *http.Request, o map[string]any) bool {
		if o["method"] == "getblockcount" && !changed.Swap(true) {
			if e := os.WriteFile(path, []byte("user:changed-password"), 0600); e != nil {
				w.WriteHeader(500)
				return true
			}
			f.password.Store("changed-password")
			w.WriteHeader(401)
			return true
		}
		return false
	}
	template := f.client(t, Config{DisableRetries: true}, true)
	provider, _ := NewCookieCredentials(path)
	client, e := New(template.Endpoint(), provider, Config{Connections: 1, Retries: 1})
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	_, e = client.Call(context.Background(), "getblockcount", nil)
	if runtime.GOOS != "linux" {
		failure := checkCode(t, e, sdk.CREDENTIALS_UNAVAILABLE)
		if failure.Outcome() != m.NotSubmitted || f.calls.Load() != 0 || changed.Load() {
			t.Fatal("unsupported cookie provider dispatched RPC")
		}
		return
	}
	if e != nil || f.calls.Load() != 2 {
		t.Fatal("definitive cookie refresh", e, f.calls.Load())
	}
}

type countingDialer struct {
	count  atomic.Int64
	dialer net.Dialer
}

func (d *countingDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	d.count.Add(1)
	return d.dialer.DialContext(ctx, network, address)
}
func TestInjectedDialerStillVerifiesPhysicalConnection(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	dialer := &countingDialer{}
	client := f.client(t, Config{Connections: 1, DisableRetries: true, Dialer: dialer}, true)
	for range 2 {
		if _, e := client.Call(context.Background(), "getblockcount", nil); e != nil {
			t.Fatal(e)
		}
	}
	if dialer.count.Load() != 1 {
		t.Fatal("injected connection was not reused")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, steps := range f.sequences {
		if len(steps) != 3 {
			t.Fatal("injected transport bypassed verifier")
		}
	}
}
func TestPoolTimeoutAndFinancialDeadline(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	defer close(release)
	f.override = func(w http.ResponseWriter, r *http.Request, o map[string]any) bool {
		if o["method"] == "getblockcount" || o["method"] == "sendrawtransaction" {
			entered <- struct{}{}
			select {
			case <-release:
			case <-r.Context().Done():
			}
			return true
		}
		return false
	}
	client := f.client(t, Config{Connections: 1, Queued: 2, PoolTimeout: 20 * time.Millisecond, DisableRetries: true}, true)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, e := client.Call(ctx, "getblockcount", nil); done <- e }()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("no dispatch")
	}
	_, e := client.Call(context.Background(), "getblockcount", nil)
	checkCode(t, e, sdk.POOL_ACQUISITION_TIMEOUT)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("pending request did not cancel")
	}
	financial, stop := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer stop()
	_, e = client.invoke(financial, []Request{{"sendrawtransaction", []any{"owned-mock-only"}}}, true)
	typed := checkCode(t, e, sdk.REQUEST_DEADLINE_EXCEEDED)
	if typed.Outcome() != m.Ambiguous || !typed.ReconciliationRequired() || !std.Is(e, context.DeadlineExceeded) {
		t.Fatal("financial deadline lost ambiguity", e)
	}
}
func TestInactivityTimeoutIsDistinctFromTotalDeadline(t *testing.T) {
	p, _ := network.New(network.Regtest, network.Options{})
	f := fixture(t, p, false)
	f.override = func(w http.ResponseWriter, r *http.Request, o map[string]any) bool {
		if o["method"] == "sendrawtransaction" {
			<-r.Context().Done()
			return true
		}
		return false
	}
	client := f.client(t, Config{Connections: 1, DisableRetries: true, Timeout: time.Second, InactivityTimeout: 20 * time.Millisecond}, true)
	if _, e := client.Call(context.Background(), "getnetworkinfo", nil); e != nil {
		t.Fatal(e)
	}
	_, e := client.invoke(context.Background(), []Request{{"sendrawtransaction", []any{"owned-mock-only"}}}, true)
	typed := checkCode(t, e, sdk.RESPONSE_TIMEOUT)
	if typed.Outcome() != m.Ambiguous || !typed.ReconciliationRequired() || std.Is(e, context.DeadlineExceeded) {
		t.Fatal("inactivity/total deadline distinction", e)
	}
}
