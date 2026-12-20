// SPDX-License-Identifier: MIT
package merchant

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

var webhookURLPattern = regexp.MustCompile(`^https://([^/?#]+)(/[^?#]*)?(\?[^#]*)?$`)
var webhookDNSLabel = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
var webhookPrivatePrefixes = func() []netip.Prefix {
	values := []string{"0.0.0.0/8", "10.0.0.0/8", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24", "192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "100.64.0.0/10", "::1/128", "::/128", "64:ff9b:1::/48", "100::/64", "2001::/23", "2001:db8::/32", "2002::/16", "fc00::/7", "fe80::/10"}
	out := make([]netip.Prefix, len(values))
	for n, v := range values {
		out[n] = netip.MustParsePrefix(v)
	}
	return out
}()

func webhookIP(text string) (netip.Addr, error) {
	if strings.Contains(text, "%") {
		return netip.Addr{}, invalid()
	}
	value, e := netip.ParseAddr(text)
	if e != nil {
		return netip.Addr{}, invalid()
	}
	return value, nil
}
func webhookIPText(address netip.Addr) string {
	if address.Is4In6() {
		v := address.As16()
		return "::ffff:" + strconv.FormatUint(uint64(v[12])<<8|uint64(v[13]), 16) + ":" + strconv.FormatUint(uint64(v[14])<<8|uint64(v[15]), 16)
	}
	return address.String()
}
func webhookPublicIP(address netip.Addr) bool {
	effective := address.Unmap()
	for _, prefix := range webhookPrivatePrefixes {
		if prefix.Contains(effective) {
			return false
		}
	}
	return true
}
func webhookProhibitedIP(address netip.Addr) bool {
	effective := address.Unmap()
	return address.IsUnspecified() || effective.IsUnspecified() || address.IsMulticast() || effective.IsMulticast() || effective.IsLinkLocalUnicast() || effective.IsLinkLocalMulticast()
}

type WebhookEndpointOptions struct{ PinnedIPs, PermittedPrivateIPs []string }

// WebhookEndpoint is immutable administrator-approved routing. Hostnames require
// explicit IP pins; no runtime DNS, proxy or redirect is used. Private addresses
// require exact allowlisting; link-local/metadata, multicast and unspecified
// addresses are prohibited even if allowlisted. Zero is invalid.
type WebhookEndpoint struct {
	url, host, path, record string
	port                    uint16
	pins                    []netip.Addr
}

func NewWebhookEndpoint(url string, options WebhookEndpointOptions) (WebhookEndpoint, error) {
	if len(url) < 1 || len(url) > 2048 || strings.Contains(url, "\\") {
		return WebhookEndpoint{}, invalid()
	}
	for _, r := range url {
		if r < 33 || r > 126 {
			return WebhookEndpoint{}, invalid()
		}
	}
	match := webhookURLPattern.FindStringSubmatch(url)
	if match == nil || strings.Contains(match[1], "@") {
		return WebhookEndpoint{}, invalid()
	}
	authority := match[1]
	host, portText := authority, ""
	if strings.HasPrefix(authority, "[") {
		end := strings.IndexByte(authority, ']')
		if end < 0 {
			return WebhookEndpoint{}, invalid()
		}
		host = authority[1:end]
		suffix := authority[end+1:]
		if suffix != "" {
			if !strings.HasPrefix(suffix, ":") || len(suffix) < 2 {
				return WebhookEndpoint{}, invalid()
			}
			portText = suffix[1:]
		}
		address, e := webhookIP(host)
		if e != nil || !address.Is6() {
			return WebhookEndpoint{}, invalid()
		}
	} else if colon := strings.IndexByte(authority, ':'); colon >= 0 {
		if strings.Contains(authority[colon+1:], ":") {
			return WebhookEndpoint{}, invalid()
		}
		host = authority[:colon]
		portText = authority[colon+1:]
		if portText == "" {
			return WebhookEndpoint{}, invalid()
		}
	}
	host = strings.ToLower(host)
	port := uint64(443)
	if portText != "" {
		for _, c := range portText {
			if c < '0' || c > '9' {
				return WebhookEndpoint{}, invalid()
			}
		}
		var e error
		port, e = strconv.ParseUint(portText, 10, 16)
		if e != nil || port == 0 {
			return WebhookEndpoint{}, invalid()
		}
	}
	literal, literalError := webhookIP(host)
	if literalError != nil {
		if len(host) > 253 || host == "" {
			return WebhookEndpoint{}, invalid()
		}
		for _, label := range strings.Split(host, ".") {
			if !webhookDNSLabel.MatchString(label) {
				return WebhookEndpoint{}, invalid()
			}
		}
	}
	if len(options.PermittedPrivateIPs) > 8 {
		return WebhookEndpoint{}, invalid()
	}
	allowed := map[netip.Addr]bool{}
	permitted := []string{}
	for _, text := range options.PermittedPrivateIPs {
		ip, e := webhookIP(text)
		if e != nil {
			return WebhookEndpoint{}, e
		}
		allowed[ip] = true
		permitted = append(permitted, webhookIPText(ip))
	}
	pins := append([]string{}, options.PinnedIPs...)
	if len(pins) == 0 && literalError == nil {
		pins = []string{webhookIPText(literal)}
	}
	if len(pins) < 1 || len(pins) > 4 {
		return WebhookEndpoint{}, invalid()
	}
	seen := map[netip.Addr]bool{}
	addresses := []netip.Addr{}
	normalized := []string{}
	for _, text := range pins {
		ip, e := webhookIP(text)
		if e != nil || seen[ip] || webhookProhibitedIP(ip) || !webhookPublicIP(ip) && !allowed[ip] || literalError == nil && ip != literal {
			return WebhookEndpoint{}, invalid()
		}
		seen[ip] = true
		addresses = append(addresses, ip)
		normalized = append(normalized, webhookIPText(ip))
	}
	record, e := canonical(map[string]any{"url": url, "pinned_ips": normalized, "permitted_private_ips": permitted})
	if e != nil {
		return WebhookEndpoint{}, e
	}
	path := match[2]
	if path == "" {
		path = "/"
	}
	path += match[3]
	return WebhookEndpoint{url, host, path, record, uint16(port), addresses}, nil
}
func (e WebhookEndpoint) Valid() bool { return e.record != "" && e.port != 0 && len(e.pins) > 0 }
func (e WebhookEndpoint) Record() (map[string]any, error) {
	if !e.Valid() {
		return nil, invalid()
	}
	return object(e.record)
}
func (e WebhookEndpoint) Equal(other WebhookEndpoint) bool {
	return e.Valid() && other.Valid() && e.record == other.record
}
func (WebhookEndpoint) String() string     { return "MerchantWebhookEndpoint([ROUTING REDACTED])" }
func (e WebhookEndpoint) GoString() string { return e.String() }

type WebhookHTTPResult struct {
	Status, ResponseBytes int
	TLSVersion            string
}

func (WebhookHTTPResult) String() string     { return "MerchantWebhookHTTPResult([CONTENTS REDACTED])" }
func (r WebhookHTTPResult) GoString() string { return r.String() }

type PinnedWebhookOptions struct{ TrustedCA []byte }

// PinnedWebhookHTTPS owns bounded outbound notification sockets: one active,
// at most16 waiting, no background worker, no keep-alive or automatic replay.
// Close cancels/drains accepted calls and is shared by aliases. Caller inputs
// must remain unmodified during a call. Zero is closed/invalid.
type PinnedWebhookHTTPS struct{ state *webhookHTTPSState }
type webhookHTTPSState struct {
	mu            sync.Mutex
	closed        bool
	endpoint      WebhookEndpoint
	tls           *tls.Config
	slots, active chan struct{}
	done          chan struct{}
	work          sync.WaitGroup
	connections   map[net.Conn]bool
}

func NewPinnedWebhookHTTPS(endpoint WebhookEndpoint, options PinnedWebhookOptions) (*PinnedWebhookHTTPS, error) {
	if !endpoint.Valid() || len(options.TrustedCA) > 1<<20 || options.TrustedCA != nil && len(options.TrustedCA) == 0 {
		return nil, invalid()
	}
	config := &tls.Config{MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS13, ServerName: endpoint.host}
	if options.TrustedCA != nil {
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(append([]byte{}, options.TrustedCA...)) {
			return nil, invalid()
		}
		config.RootCAs = roots
	}
	return &PinnedWebhookHTTPS{&webhookHTTPSState{endpoint: endpoint, tls: config, slots: make(chan struct{}, 17), active: make(chan struct{}, 1), done: make(chan struct{}), connections: map[net.Conn]bool{}}}, nil
}
func (p *PinnedWebhookHTTPS) Endpoint() WebhookEndpoint {
	if p == nil || p.state == nil {
		return WebhookEndpoint{}
	}
	return p.state.endpoint
}
func (p *PinnedWebhookHTTPS) Close() error {
	if p == nil || p.state == nil {
		return nil
	}
	s := p.state
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.done)
	}
	connections := make([]net.Conn, 0, len(s.connections))
	for c := range s.connections {
		connections = append(connections, c)
	}
	s.mu.Unlock()
	for _, c := range connections {
		_ = c.Close()
	}
	s.work.Wait()
	return nil
}
func (p *PinnedWebhookHTTPS) admit(ctx context.Context) (func(), error) {
	if e := cancelled(ctx); e != nil {
		return nil, e
	}
	if p == nil || p.state == nil {
		return nil, invalid()
	}
	s := p.state
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	select {
	case s.slots <- struct{}{}:
		s.work.Add(1)
	default:
		s.mu.Unlock()
		return nil, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	s.mu.Unlock()
	releaseWaiting := func() { <-s.slots; s.work.Done() }
	select {
	case s.active <- struct{}{}:
	case <-ctx.Done():
		releaseWaiting()
		return nil, cancelled(ctx)
	case <-s.done:
		releaseWaiting()
		return nil, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		<-s.active
		releaseWaiting()
		return nil, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return func() { <-s.active; releaseWaiting() }, nil
}
func (p *PinnedWebhookHTTPS) register(connection net.Conn) error {
	s := p.state
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		connection.Close()
		return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	s.connections[connection] = true
	return nil
}
func (p *PinnedWebhookHTTPS) unregister(connection net.Conn) {
	connection.Close()
	s := p.state
	s.mu.Lock()
	delete(s.connections, connection)
	s.mu.Unlock()
}
func webhookIOError(ctx context.Context) error {
	if ctx != nil && ctx.Err() != nil {
		return cancelled(ctx)
	}
	return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
}

type webhookBudgetReader struct {
	reader            io.Reader
	maximum, received int
}

// Preserve raw response-header multiplicity before net/http normalizes it.
// Identical duplicate lengths and length/transfer-encoding ambiguity are still
// rejected under the accepted bounded HTTPS profile.
func webhookResponse(reader *bufio.Reader) (*http.Response, error) {
	for informational := 0; ; informational++ {
		if informational > 16 {
			return nil, invalid()
		}
		var header bytes.Buffer
		lengths, encodings := 0, 0
		for lineNumber := 0; ; lineNumber++ {
			line, e := reader.ReadString('\n')
			if e != nil {
				return nil, e
			}
			header.WriteString(line)
			if line == "\r\n" {
				break
			}
			if !strings.HasSuffix(line, "\r\n") {
				return nil, invalid()
			}
			if lineNumber == 0 {
				continue
			}
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
				return nil, invalid()
			}
			colon := strings.IndexByte(line, ':')
			if colon < 1 {
				return nil, invalid()
			}
			name := strings.ToLower(line[:colon])
			value := strings.TrimSpace(line[colon+1:])
			if name == "content-length" {
				lengths++
				n, e := strconv.ParseUint(value, 10, 64)
				if e != nil || strconv.FormatUint(n, 10) != value || lengths > 1 {
					return nil, invalid()
				}
			}
			if name == "transfer-encoding" {
				encodings++
				if encodings > 1 {
					return nil, invalid()
				}
			}
		}
		if lengths > 0 && encodings > 0 {
			return nil, invalid()
		}
		combined := bufio.NewReader(io.MultiReader(bytes.NewReader(header.Bytes()), reader))
		response, e := http.ReadResponse(combined, &http.Request{Method: "POST"})
		if e != nil {
			return nil, e
		}
		if response.StatusCode >= 100 && response.StatusCode < 200 && response.StatusCode != 101 {
			response.Body.Close()
			// ReadResponse can prefetch original bytes; retain its buffered reader
			// across informational responses without charging the bytes twice.
			reader = combined
			continue
		}
		return response, nil
	}
}

func (r *webhookBudgetReader) Read(p []byte) (int, error) {
	remaining := r.maximum - r.received
	if remaining < 0 {
		return 0, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if len(p) > remaining+1 {
		p = p[:remaining+1]
	}
	n, e := r.reader.Read(p)
	r.received += n
	if r.received > r.maximum {
		return n, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return n, e
}

// Post uses one absolute context deadline for queueing, TCP, TLS, writing and
// complete bounded response parsing. Another pin is attempted only after a TCP
// connection failure before any TLS/request dispatch; uncertainty never causes
// an automatic replay. HTTP redirects are returned without following them.
func (p *PinnedWebhookHTTPS) Post(ctx context.Context, headers http.Header, body []byte, policy WebhookRetryPolicy) (WebhookHTTPResult, error) {
	if e := cancelled(ctx); e != nil {
		return WebhookHTTPResult{}, e
	}
	policy, e := policy.normalized()
	if e != nil || len(body) > policy.body {
		return WebhookHTTPResult{}, invalid()
	}
	values, e := webhookHeaderValues(headers, true)
	if e != nil {
		return WebhookHTTPResult{}, e
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(policy.timeout)*time.Second)
	defer cancel()
	release, e := p.admit(ctx)
	if e != nil {
		return WebhookHTTPResult{}, e
	}
	defer release()
	payload := string(body)
	endpoint := p.state.endpoint
	authority := endpoint.host
	if strings.Contains(authority, ":") {
		authority = "[" + authority + "]"
	}
	if endpoint.port != 443 {
		authority += ":" + strconv.FormatUint(uint64(endpoint.port), 10)
	}
	var request strings.Builder
	request.WriteString("POST " + endpoint.path + " HTTP/1.1\r\nHost: " + authority + "\r\nContent-Type: application/json\r\nContent-Length: " + strconv.Itoa(len(payload)) + "\r\nConnection: close\r\nUser-Agent: mercatura-sdk/1.0.0-dev\r\n")
	for _, name := range webhookAuthNames {
		request.WriteString(http.CanonicalHeaderKey(name) + ": " + values[name] + "\r\n")
	}
	request.WriteString("\r\n")
	request.WriteString(payload)
	encoded := request.String()
	for _, pin := range endpoint.pins {
		if e := cancelled(ctx); e != nil {
			return WebhookHTTPResult{}, e
		}
		dialer := net.Dialer{}
		raw, e := dialer.DialContext(ctx, "tcp", net.JoinHostPort(webhookIPText(pin), strconv.FormatUint(uint64(endpoint.port), 10)))
		if e != nil {
			if ctx.Err() != nil {
				return WebhookHTTPResult{}, webhookIOError(ctx)
			}
			continue
		}
		if e = p.register(raw); e != nil {
			return WebhookHTTPResult{}, e
		}
		result, e := p.exchange(ctx, raw, encoded, policy)
		p.unregister(raw)
		return result, e
	}
	return WebhookHTTPResult{}, webhookIOError(ctx)
}
func (p *PinnedWebhookHTTPS) exchange(ctx context.Context, raw net.Conn, request string, policy WebhookRetryPolicy) (WebhookHTTPResult, error) {
	deadline, _ := ctx.Deadline()
	if e := raw.SetDeadline(deadline); e != nil {
		return WebhookHTTPResult{}, webhookIOError(ctx)
	}
	stopped := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { raw.Close(); close(stopped) })
	defer func() {
		if !stop() {
			<-stopped
		}
	}()
	secure := tls.Client(raw, p.state.tls)
	if e := secure.HandshakeContext(ctx); e != nil {
		return WebhookHTTPResult{}, webhookIOError(ctx)
	}
	version := secure.ConnectionState().Version
	tlsVersion := "TLSv1.2"
	if version == tls.VersionTLS13 {
		tlsVersion = "TLSv1.3"
	} else if version != tls.VersionTLS12 {
		return WebhookHTTPResult{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if _, e := io.WriteString(secure, request); e != nil {
		return WebhookHTTPResult{}, webhookIOError(ctx)
	}
	budget := &webhookBudgetReader{reader: secure, maximum: policy.response}
	reader := bufio.NewReaderSize(budget, 4096)
	response, e := webhookResponse(reader)
	if e != nil {
		return WebhookHTTPResult{}, webhookIOError(ctx)
	}
	// Closing a response without draining cannot initiate another connection;
	// this transport owns exactly this one socket and closes it on every return.
	defer response.Body.Close()
	if response.StatusCode < 100 || response.StatusCode > 599 || budget.received > policy.response {
		return WebhookHTTPResult{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if response.StatusCode >= 300 && response.StatusCode < 400 {
		return WebhookHTTPResult{response.StatusCode, budget.received, tlsVersion}, nil
	}
	if response.ContentLength > int64(policy.response) || strings.ToLower(response.Header.Get("Content-Encoding")) != "" && strings.ToLower(response.Header.Get("Content-Encoding")) != "identity" {
		return WebhookHTTPResult{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	_, e = io.Copy(io.Discard, response.Body)
	if e != nil || budget.received > policy.response {
		if e != nil && !errors.Is(e, io.EOF) {
			return WebhookHTTPResult{}, webhookIOError(ctx)
		}
		return WebhookHTTPResult{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return WebhookHTTPResult{response.StatusCode, budget.received, tlsVersion}, nil
}
func (PinnedWebhookHTTPS) String() string      { return "PinnedMerchantWebhookHTTPS([ROUTING REDACTED])" }
func (p *PinnedWebhookHTTPS) GoString() string { return p.String() }
