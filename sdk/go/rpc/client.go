// SPDX-License-Identifier: MIT
package rpc

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	stderrors "errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/reference"
	"io"
	randv2 "math/rand/v2"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ConnectionState describes transport evidence; Ready does not establish wallet
// financial readiness, recovery, synchronization or authorization.
type ConnectionState uint32

const (
	Disconnected ConnectionState = iota
	Connecting
	Verifying
	Ready
	Degraded
	Closed
)

func (s ConnectionState) String() string {
	switch s {
	case Connecting:
		return "CONNECTING"
	case Verifying:
		return "VERIFYING"
	case Ready:
		return "READY"
	case Degraded:
		return "DEGRADED"
	case Closed:
		return "CLOSED"
	default:
		return "DISCONNECTED"
	}
}

type timedConnection struct {
	net.Conn
	ctx        context.Context
	inactivity time.Duration
}

func (c *timedConnection) deadline() time.Time {
	at := time.Now().Add(c.inactivity)
	if deadline, ok := c.ctx.Deadline(); ok && deadline.Before(at) {
		at = deadline
	}
	return at
}
func (c *timedConnection) Read(p []byte) (int, error) {
	if e := c.SetReadDeadline(c.deadline()); e != nil {
		return 0, e
	}
	return c.Conn.Read(p)
}
func (c *timedConnection) Write(p []byte) (int, error) {
	if e := c.SetWriteDeadline(c.deadline()); e != nil {
		return 0, e
	}
	return c.Conn.Write(p)
}

type socket struct {
	io     *timedConnection
	reader *bufio.Reader
	last   time.Time
	dead   bool
}
type rootClient struct {
	endpoint       Endpoint
	credentials    CredentialProvider
	config         Config
	mu             sync.Mutex
	all            map[*socket]struct{}
	idle           chan *socket
	slots, pending chan struct{}
	life           context.Context
	cancel         context.CancelFunc
	closed         bool
	state          atomic.Uint32
	chain          map[string]any
	node           map[string]any
	prefix         string
	sequence       atomic.Uint64
}

// Client owns a bounded pool of explicitly verified physical connections. New is
// lazy; Close is explicit and idempotent. Wallet children share their root pool;
// closing a child cancels only its work, while closing the root cancels all scopes.
type Client struct {
	root     *rootClient
	endpoint Endpoint
	life     context.Context
	cancel   context.CancelFunc
	closed   atomic.Bool
}

func New(endpoint Endpoint, credentials CredentialProvider, config Config) (*Client, error) {
	if !endpoint.Valid() || endpoint.wallet != "" || credentials == nil {
		return nil, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
	}
	config, e := config.normalized()
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, 16)
	if _, e = rand.Read(nonce); e != nil {
		return nil, failure(sdk.SECURE_RANDOMNESS_UNAVAILABLE, m.NotSubmitted)
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &rootClient{endpoint: endpoint, credentials: credentials, config: config, all: map[*socket]struct{}{}, idle: make(chan *socket, config.Connections), slots: make(chan struct{}, config.Connections), pending: make(chan struct{}, config.Connections+config.Queued), life: ctx, cancel: cancel, prefix: hex.EncodeToString(nonce)}
	return &Client{root: r, endpoint: endpoint, life: ctx, cancel: cancel}, nil
}
func (c *Client) Endpoint() Endpoint {
	if c == nil {
		return Endpoint{}
	}
	return c.endpoint
}
func (c *Client) State() ConnectionState {
	if c == nil || c.root == nil || c.closed.Load() || c.root.life.Err() != nil {
		return Closed
	}
	return ConnectionState(c.root.state.Load())
}

// ResponseLimit reports the immutable configured per-response byte ceiling.
// A zero client reports zero and remains unusable.
func (c *Client) ResponseLimit() int64 {
	if c == nil || c.root == nil {
		return 0
	}
	return c.root.config.Codec.ResponseLimit
}
func (c *Client) FinanciallyReady() bool { return false }
func (c *Client) Synchronized() bool {
	if c.State() != Ready {
		return false
	}
	c.root.mu.Lock()
	defer c.root.mu.Unlock()
	a, ok := integer(c.root.chain["blocks"])
	b, ok2 := integer(c.root.chain["headers"])
	return ok && ok2 && a >= 0 && a == b && c.root.chain["initialblockdownload"] == false
}
func (c *Client) ForWallet(name string) (*Client, error) {
	if c.State() == Closed {
		return nil, failure(sdk.CLIENT_CLOSED, m.NotSubmitted)
	}
	endpoint, e := c.endpoint.ForWallet(name)
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithCancel(c.root.life)
	return &Client{root: c.root, endpoint: endpoint, life: ctx, cancel: cancel}, nil
}
func (c *Client) String() string   { return "RPCClient([CONNECTION AND CONTENTS REDACTED])" }
func (c *Client) GoString() string { return c.String() }
func (c *Client) Close() error {
	if c == nil || c.root == nil || c.closed.Swap(true) {
		return nil
	}
	c.cancel()
	if c.endpoint.wallet != "" {
		return nil
	}
	r := c.root
	r.cancel()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	r.state.Store(uint32(Closed))
	for socket := range r.all {
		_ = socket.io.Close()
		delete(r.all, socket)
	}
	return nil
}
func (r *rootClient) id() string { return r.prefix + "-" + strconv.FormatUint(r.sequence.Add(1), 10) }
func integer(value any) (int64, bool) {
	n, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	v, e := strconv.ParseInt(n.String(), 10, 64)
	return v, e == nil
}
func remap(err error, outcome m.ExecutionOutcome, sensitive bool) error {
	var original *sdk.Error
	if !stderrors.As(err, &original) {
		return failure(sdk.INTERNAL_ERROR, outcome)
	}
	options := sdk.Options{Outcome: outcome, FinanciallySensitive: sensitive, ReconciliationRequired: original.ReconciliationRequired(), Cause: original.Unwrap(), Context: original.Context(), Compatibility: original.Compatibility()}
	if n, ok := original.CoreRPCCode(); ok {
		options.CoreRPCCode = &n
	}
	if n, ok := original.HTTPStatus(); ok {
		options.HTTPStatus = &n
	}
	e, invalid := sdk.New(original.Code(), options)
	if invalid != nil {
		return failure(sdk.INTERNAL_ERROR, outcome)
	}
	return e
}
func transportFailure(ctx context.Context, code sdk.Code, sent bool) error {
	outcome := m.NotSubmitted
	if sent {
		outcome = m.Ambiguous
	}
	cause := ctx.Err()
	if cause == nil {
		if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
			cause = context.DeadlineExceeded
		}
	}
	if cause == context.Canceled {
		code = sdk.REQUEST_CANCELLED
	} else if cause == context.DeadlineExceeded {
		code = sdk.REQUEST_DEADLINE_EXCEEDED
	}
	e, _ := sdk.New(code, sdk.Options{Outcome: outcome, Cause: cause})
	return e
}
func ioFailure(ctx context.Context, err error, sent bool) error {
	code := sdk.CONNECTION_LOST
	var timed net.Error
	if stderrors.As(err, &timed) && timed.Timeout() {
		if sent {
			code = sdk.RESPONSE_TIMEOUT
		} else {
			code = sdk.CONNECTION_TIMEOUT
		}
	}
	return transportFailure(ctx, code, sent)
}

func (r *rootClient) discard(s *socket) {
	if s == nil {
		return
	}
	_ = s.io.Close()
	r.mu.Lock()
	delete(r.all, s)
	r.mu.Unlock()
}
func (r *rootClient) connect(ctx context.Context) (*socket, error) {
	r.state.Store(uint32(Connecting))
	var dialer ConnectionDialer = &net.Dialer{Timeout: r.config.ConnectTimeout, KeepAlive: 30 * time.Second}
	if r.config.Dialer != nil {
		dialer = r.config.Dialer
	}
	dialContext, stopDial := context.WithTimeout(ctx, r.config.ConnectTimeout)
	raw, e := dialer.DialContext(dialContext, "tcp", r.endpoint.address())
	stopDial()
	if e != nil {
		code := sdk.CONNECTION_FAILED
		var timed net.Error
		if stderrors.As(e, &timed) && timed.Timeout() {
			code = sdk.CONNECTION_TIMEOUT
		}
		return nil, transportFailure(ctx, code, false)
	}
	if !r.endpoint.https && !r.endpoint.tunnel {
		peer, ok := raw.RemoteAddr().(*net.TCPAddr)
		if !ok || !peer.IP.IsLoopback() {
			_ = raw.Close()
			return nil, failure(sdk.INSECURE_TRANSPORT, m.NotSubmitted)
		}
	}
	if r.endpoint.https {
		tlsSocket := tls.Client(raw, &tls.Config{MinVersion: tls.VersionTLS12, ServerName: r.endpoint.host, RootCAs: r.endpoint.roots})
		handshake, stop := context.WithTimeout(ctx, r.config.ConnectTimeout)
		e = tlsSocket.HandshakeContext(handshake)
		stop()
		if e != nil {
			_ = raw.Close()
			if ctx.Err() != nil {
				return nil, transportFailure(ctx, sdk.TLS_VALIDATION_FAILED, false)
			}
			return nil, failure(sdk.TLS_VALIDATION_FAILED, m.NotSubmitted)
		}
		raw = tlsSocket
	}
	s := &socket{io: &timedConnection{Conn: raw, ctx: ctx, inactivity: r.config.InactivityTimeout}}
	s.reader = bufio.NewReaderSize(s.io, 4096)
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		_ = raw.Close()
		return nil, failure(sdk.CLIENT_CLOSED, m.NotSubmitted)
	}
	r.all[s] = struct{}{}
	r.mu.Unlock()
	r.state.Store(uint32(Verifying))
	if e = r.verify(ctx, s); e != nil {
		r.discard(s)
		if r.life.Err() == nil {
			r.state.Store(uint32(Degraded))
		}
		return nil, remap(e, m.NotSubmitted, false)
	}
	r.state.Store(uint32(Ready))
	return s, nil
}

type countingWriter struct {
	writer io.Writer
	count  int64
}

func (w *countingWriter) Write(p []byte) (int, error) {
	n, e := w.writer.Write(p)
	w.count += int64(n)
	return n, e
}

// exchange owns the socket exclusively. Request.Write/ReadResponse never dial,
// reconnect or retry. Cancellation callbacks finish before pool reuse.
func (r *rootClient) exchange(ctx context.Context, s *socket, path string, payload []byte) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, transportFailure(ctx, sdk.REQUEST_CANCELLED, false)
	}
	credentials, e := r.credentials.Credentials(ctx, false)
	if e != nil || !credentials.valid() {
		return nil, failure(sdk.CREDENTIALS_UNAVAILABLE, m.NotSubmitted)
	}
	s.io.ctx = ctx
	finished := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { _ = s.io.Close(); close(finished) })
	defer func() {
		if !stop() {
			<-finished
		}
	}()
	request, e := http.NewRequestWithContext(ctx, "POST", r.endpoint.url(path), bytes.NewReader(payload))
	if e != nil {
		return nil, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
	}
	request.Header.Set("Authorization", credentials.header())
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept-Encoding", "identity")
	writer := &countingWriter{writer: s.io}
	if e = request.Write(writer); e != nil {
		return nil, ioFailure(ctx, e, writer.count > 0)
	}
	// Bound headers independently before net/http parses them.
	header := make([]byte, 0, 4096)
	for {
		line, err := s.reader.ReadSlice('\n')
		if len(header)+len(line) > 65536 {
			return nil, failure(sdk.RESPONSE_SIZE_LIMIT_EXCEEDED, m.Ambiguous)
		}
		header = append(header, line...)
		if err == bufio.ErrBufferFull {
			continue
		}
		if err != nil {
			return nil, ioFailure(ctx, err, true)
		}
		if bytes.Equal(line, []byte("\r\n")) {
			break
		}
	}
	response, e := http.ReadResponse(bufio.NewReader(io.MultiReader(bytes.NewReader(header), s.reader)), request)
	if e != nil {
		return nil, failure(sdk.INVALID_RPC_RESPONSE, m.Ambiguous)
	}
	if response.StatusCode != 200 {
		status := uint16(response.StatusCode)
		code := sdk.HTTP_ERROR
		outcome := m.Ambiguous
		switch {
		case status == 401:
			code = sdk.AUTHENTICATION_FAILED
			outcome = m.Rejected
		case status == 403:
			code = sdk.AUTHORIZATION_FAILED
			outcome = m.Rejected
		case status >= 300 && status < 400:
			code = sdk.REDIRECT_REJECTED
		}
		err, _ := sdk.New(code, sdk.Options{Outcome: outcome, HTTPStatus: &status})
		return nil, err
	}
	if encoding := response.Header.Get("Content-Encoding"); encoding != "" && encoding != "identity" {
		return nil, failure(sdk.INVALID_RPC_RESPONSE, m.Ambiguous)
	}
	if response.ContentLength > r.config.Codec.ResponseLimit {
		return nil, failure(sdk.RESPONSE_SIZE_LIMIT_EXCEEDED, m.Ambiguous)
	}
	raw, e := io.ReadAll(io.LimitReader(response.Body, r.config.Codec.ResponseLimit+1))
	if e != nil {
		return nil, ioFailure(ctx, e, true)
	}
	if int64(len(raw)) > r.config.Codec.ResponseLimit {
		return nil, failure(sdk.RESPONSE_SIZE_LIMIT_EXCEEDED, m.Ambiguous)
	}
	if response.Close {
		s.dead = true
		_ = s.io.Close()
	} else {
		_ = response.Body.Close()
	}
	return raw, nil
}
func (r *rootClient) verify(ctx context.Context, s *socket) error {
	query := func(method string, params any) (any, error) {
		id := r.id()
		payload, e := r.config.Codec.Encode(requestObject(Request{method, params}, id))
		if e != nil {
			return nil, e
		}
		raw, e := r.exchange(ctx, s, "/", payload)
		if e != nil {
			return nil, e
		}
		v, e := r.config.Codec.Decode(raw)
		if e != nil {
			return nil, e
		}
		response, e := r.config.Codec.response(v, id, false)
		if e != nil {
			return nil, e
		}
		if response.rpcError != nil {
			return nil, response.rpcError
		}
		return response.result, nil
	}
	chainValue, e := query("getblockchaininfo", nil)
	if e != nil {
		return e
	}
	genesisValue, e := query("getblockhash", []any{0})
	if e != nil {
		return e
	}
	nodeValue, e := query("getnetworkinfo", nil)
	if e != nil {
		return e
	}
	chain, ok := chainValue.(map[string]any)
	node, ok2 := nodeValue.(map[string]any)
	genesis, ok3 := genesisValue.(string)
	if !ok || !ok2 || !ok3 {
		return failure(sdk.INVALID_RPC_RESPONSE, m.NotSubmitted)
	}
	name, ok := chain["chain"].(string)
	if !ok {
		return failure(sdk.INVALID_RPC_RESPONSE, m.NotSubmitted)
	}
	var challenge []byte
	if r.endpoint.network.ExpectedSignetChallenge() != nil {
		text, ok := chain["signet_challenge"].(string)
		if !ok || len(text) > 20000 || len(text)%2 != 0 {
			return failure(sdk.NETWORK_CONFIGURATION_MISMATCH, m.NotSubmitted)
		}
		challenge, e = hex.DecodeString(text)
		if e != nil {
			return failure(sdk.NETWORK_CONFIGURATION_MISMATCH, m.NotSubmitted)
		}
	}
	if e = r.endpoint.network.VerifyIdentity(name, genesis, challenge); e != nil {
		return failure(sdk.NETWORK_MISMATCH, m.NotSubmitted)
	}
	version, ok := integer(node["version"])
	if !ok || !reference.SupportsCoreVersion(version) {
		return failure(sdk.UNSUPPORTED_CORE_VERSION, m.NotSubmitted)
	}
	blocks, ok := integer(chain["blocks"])
	headers, ok2 := integer(chain["headers"])
	if !ok || !ok2 || blocks < 0 || headers < 0 {
		return failure(sdk.INVALID_RPC_RESPONSE, m.NotSubmitted)
	}
	if _, ok := chain["initialblockdownload"].(bool); !ok {
		return failure(sdk.INVALID_RPC_RESPONSE, m.NotSubmitted)
	}
	if len(r.config.RequiredMethods) > 0 {
		value, err := query("help", nil)
		if err != nil {
			return failure(sdk.CAPABILITY_UNAVAILABLE, m.NotSubmitted)
		}
		text, ok := value.(string)
		if !ok || len(text) > 16777216 {
			return failure(sdk.INVALID_RESPONSE_FIELD, m.NotSubmitted)
		}
		names := helpNames(text)
		for _, method := range r.config.RequiredMethods {
			if !names[method] {
				return failure(sdk.CAPABILITY_UNAVAILABLE, m.NotSubmitted)
			}
		}
	}

	r.mu.Lock()
	r.chain = chain
	r.node = node
	r.mu.Unlock()
	return nil
}
func (c *Client) admit(ctx context.Context) (func(), error) {
	r := c.root
	select {
	case r.pending <- struct{}{}:
	default:
		return nil, failure(sdk.QUEUE_LIMIT_EXCEEDED, m.NotSubmitted)
	}
	timer := time.NewTimer(r.config.PoolTimeout)
	defer timer.Stop()
	select {
	case r.slots <- struct{}{}:
		return func() { <-r.slots; <-r.pending }, nil
	case <-ctx.Done():
		<-r.pending
		return nil, transportFailure(ctx, sdk.REQUEST_CANCELLED, false)
	case <-c.life.Done():
		<-r.pending
		return nil, failure(sdk.CLIENT_CLOSED, m.NotSubmitted)
	case <-timer.C:
		<-r.pending
		return nil, failure(sdk.POOL_ACQUISITION_TIMEOUT, m.NotSubmitted)
	}
}
func (c *Client) invoke(parent context.Context, requests []Request, controlled bool) ([]Response, error) {
	if c.State() == Closed {
		return nil, failure(sdk.CLIENT_CLOSED, m.NotSubmitted)
	}
	if parent == nil {
		return nil, failure(sdk.INVALID_PARAMETER, m.NotSubmitted)
	}
	r := c.root
	if len(requests) < 1 || len(requests) > r.config.Codec.BatchLimit {
		return nil, failure(sdk.BATCH_LIMIT_EXCEEDED, m.NotSubmitted)
	}
	requests = append([]Request(nil), requests...)
	readonly := true
	sensitive := false
	path := "/"
	for _, request := range requests {
		if e := validateRequest(request); e != nil {
			return nil, e
		}
		info, known := MethodInfo(request.Method)
		if !known {
			return nil, failure(sdk.UNSUPPORTED_RPC_METHOD, m.NotSubmitted)
		}
		if !controlled && info.ExecutionClass != "read_only" {
			return nil, failure(sdk.UNQUALIFIED_COMPATIBILITY, m.NotSubmitted)
		}
		readonly = readonly && info.ExecutionClass == "read_only"
		sensitive = sensitive || controlled && info.ExecutionClass != "mutation"
		if info.WalletScope == "wallet_required" {
			if c.endpoint.wallet == "" {
				return nil, failure(sdk.WALLET_REQUIRED, m.NotSubmitted)
			}
			path = c.endpoint.Path()
		}
	}
	if len(requests) > 1 && !readonly {
		return nil, failure(sdk.UNQUALIFIED_COMPATIBILITY, m.NotSubmitted)
	}
	ctx, cancel := context.WithTimeout(parent, r.config.Timeout)
	defer cancel()
	stop := context.AfterFunc(c.life, cancel)
	defer stop()
	release, e := c.admit(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if ctx.Err() != nil {
		return nil, transportFailure(ctx, sdk.REQUEST_CANCELLED, false)
	}
	ids := make([]string, len(requests))
	objects := make([]any, len(requests))
	for i, request := range requests {
		ids[i] = r.id()
		objects[i] = requestObject(request, ids[i])
	}
	var payload []byte
	if len(requests) == 1 {
		payload, e = r.config.Codec.Encode(objects[0])
	} else {
		payload, e = r.config.Codec.Encode(objects)
	}
	if e != nil {
		return nil, e
	}
	attempts := r.config.Retries
	if controlled || len(requests) > 1 {
		attempts = 0
	}
	refreshed := false
	for attempt := 0; ; attempt++ {
		e = nil
		if c.State() == Closed {
			return nil, failure(sdk.CLIENT_CLOSED, m.NotSubmitted)
		}
		var s *socket
		select {
		case s = <-r.idle:
			if time.Since(s.last) > r.config.IdleLifetime {
				r.discard(s)
				s = nil
			}
		default:
		}
		if s == nil {
			s, e = r.connect(ctx)
		}
		var raw []byte
		if e == nil {
			raw, e = r.exchange(ctx, s, path, payload)
		}
		if e == nil {
			var responses []Response
			if len(requests) > 1 {
				responses, e = r.config.Codec.batch(raw, ids)
			} else {
				var value any
				value, e = r.config.Codec.Decode(raw)
				if e == nil {
					var response Response
					response, e = r.config.Codec.response(value, ids[0], sensitive)
					responses = []Response{response}
				}
			}
			if e == nil {
				s.last = time.Now()
				r.mu.Lock()
				closed := r.closed
				r.mu.Unlock()
				if closed || s.dead {
					r.discard(s)
				} else {
					r.idle <- s
				}
				if requests[0].Method == "getblockchaininfo" && len(responses) == 1 && responses[0].rpcError == nil {
					if chain, ok := responses[0].result.(map[string]any); ok {
						r.mu.Lock()
						r.chain = chain
						r.mu.Unlock()
					}
				}
				return responses, nil
			}
		}
		r.discard(s)
		if r.life.Err() == nil {
			r.state.Store(uint32(Degraded))
		}
		var typed *sdk.Error
		if !stderrors.As(e, &typed) {
			e = failure(sdk.INTERNAL_ERROR, m.Ambiguous)
			typed = e.(*sdk.Error)
		}
		if controlled {
			return nil, remap(e, typed.Outcome(), sensitive)
		}
		if readonly && !refreshed && typed.Code() == sdk.AUTHENTICATION_FAILED && typed.Outcome() == m.Rejected && attempt < attempts {
			switch r.credentials.(type) {
			case CookieCredentials, *CookieCredentials:
				if _, refreshErr := r.credentials.Credentials(ctx, true); refreshErr == nil {
					refreshed = true
					continue
				}
			}
		}
		transient := typed.Category() == sdk.Transport && (typed.Code() == sdk.CONNECTION_FAILED || typed.Code() == sdk.CONNECTION_TIMEOUT || typed.Code() == sdk.RESPONSE_TIMEOUT || typed.Code() == sdk.REQUEST_DEADLINE_EXCEEDED || typed.Code() == sdk.CONNECTION_LOST || typed.Code() == sdk.POOL_ACQUISITION_TIMEOUT)
		if !readonly || !transient || attempt >= attempts || ctx.Err() != nil {
			return nil, e
		}
		delay := time.Duration(400+randv2.Int64N(201)) * time.Millisecond * (1 << attempt)
		timer := time.NewTimer(min(delay, 5*time.Second))
		select {
		case <-timer.C:
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return nil, transportFailure(ctx, sdk.REQUEST_CANCELLED, typed.Outcome() != m.NotSubmitted)
		}
	}
}

// Do executes only explicitly classified read-only methods. Generic financial,
// address-issuance, wallet-mutation and unknown calls cannot bypass typed authority.
func (c *Client) Do(ctx context.Context, request Request) (Response, error) {
	responses, e := c.invoke(ctx, []Request{request}, false)
	if e != nil {
		return Response{}, e
	}
	return responses[0], responses[0].Error()
}
func (c *Client) Call(ctx context.Context, method string, params any) (any, error) {
	response, e := c.Do(ctx, Request{method, params})
	if e != nil {
		return nil, e
	}
	return response.Result(), nil
}

// Batch is read-only, bounded and correlated by ID, returning application order.
// Individual Core errors remain in each Response; batches are not atomic.
func (c *Client) Batch(ctx context.Context, requests []Request) ([]Response, error) {
	return c.invoke(ctx, requests, false)
}

// Administrative requires explicit mutation authority for the three accepted
// nonfinancial administrative operations. It never enables arbitrary financial RPC.
func (c *Client) Administrative(ctx context.Context, request Request, authorize bool) (any, error) {
	info, known := MethodInfo(request.Method)
	if !known || info.ExecutionClass != "mutation" {
		return nil, failure(sdk.UNQUALIFIED_COMPATIBILITY, m.NotSubmitted)
	}
	if !authorize {
		return nil, failure(sdk.FINANCIAL_READINESS_FAILED, m.NotSubmitted)
	}
	responses, e := c.invoke(ctx, []Request{request}, true)
	if e != nil {
		return nil, e
	}
	if e = responses[0].Error(); e != nil {
		return nil, e
	}
	return responses[0].Result(), nil
}

// CapabilityState distinguishes unknown methods from recognized unavailable RPCs.
type CapabilityState string

const (
	CapabilityAvailable   CapabilityState = "AVAILABLE"
	CapabilityUnavailable CapabilityState = "UNAVAILABLE"
	CapabilityUnsupported CapabilityState = "UNSUPPORTED"
	CapabilityUnknown     CapabilityState = "UNKNOWN"
)

func helpNames(text string) map[string]bool {
	names := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		if !capabilityLine.MatchString(line) {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) > 0 {
			name, _, _ := strings.Cut(parts[0], "(")
			names[name] = true
		}
	}
	return names
}

// Capability queries the complete Core help catalogue. Registration alone does
// not prove optional runtime availability or any wallet financial readiness.
func (c *Client) Capability(ctx context.Context, method string) (CapabilityState, error) {
	if _, known := MethodInfo(method); !known {
		return CapabilityUnsupported, nil
	}
	value, e := c.Call(ctx, "help", nil)
	if e != nil {
		var sdkError *sdk.Error
		if stderrors.As(e, &sdkError) {
			if code, ok := sdkError.CoreRPCCode(); ok && code == -32601 {
				return CapabilityUnsupported, nil
			}
		}
		return CapabilityUnknown, e
	}
	text, ok := value.(string)
	if !ok || len(text) > 16777216 {
		return CapabilityUnknown, failure(sdk.INVALID_RESPONSE_FIELD, m.Completed)
	}
	if helpNames(text)[method] {
		return CapabilityAvailable, nil
	}
	return CapabilityUnavailable, nil
}

// CoreCompatibility describes observed pinned-version compatibility, separately
// from wallet readiness and release/security qualification. A version match is
// not proof of the remote node's source identity or honesty.
type CoreCompatibility string

const (
	CompatibilityUnknown        CoreCompatibility = "UNKNOWN"
	CompatibilityReferenceMatch CoreCompatibility = "PINNED_VERSION_MATCH"
)

func (c *Client) Compatibility() CoreCompatibility {
	if c.State() != Ready {
		return CompatibilityUnknown
	}
	c.root.mu.Lock()
	defer c.root.mu.Unlock()
	version, ok := integer(c.root.node["version"])
	if ok && reference.SupportsCoreVersion(version) {
		return CompatibilityReferenceMatch
	}
	return CompatibilityUnknown
}

var capabilityLine = regexp.MustCompile(`^[a-z][a-z0-9_]*(?:\s|\(|$)`)
