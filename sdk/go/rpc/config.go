// SPDX-License-Identifier: MIT
package rpc

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"net"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Credentials are opaque, immutable and redacted in all ordinary diagnostics.
// Their zero value is invalid. Managed-language erasure is not guaranteed.
type Credentials struct{ username, password string }

func safeCredential(s string) bool {
	if len(s) < 1 || len(s) > 4096 || !utf8.ValidString(s) {
		return false
	}
	for _, c := range s {
		if c < 32 || c == 127 {
			return false
		}
	}
	return true
}
func NewCredentials(username, password string) (Credentials, error) {
	if !safeCredential(username) || !safeCredential(password) || strings.Contains(username, ":") {
		return Credentials{}, failure(sdk.CREDENTIALS_UNAVAILABLE, m.NotSubmitted)
	}
	return Credentials{username, password}, nil
}
func (c Credentials) valid() bool {
	return safeCredential(c.username) && safeCredential(c.password) && !strings.Contains(c.username, ":")
}
func (c Credentials) header() string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(c.username+":"+c.password))
}
func (c Credentials) String() string               { return "Credentials([REDACTED])" }
func (c Credentials) GoString() string             { return c.String() }
func (c Credentials) Format(s fmt.State, v rune)   { fmt.Fprint(s, c.String()) }
func (c Credentials) MarshalJSON() ([]byte, error) { return json.Marshal("[REDACTED]") }

// CredentialProvider supplies explicit credentials within the operation context.
// Implementations must respect cancellation and never log credential contents.
type CredentialProvider interface {
	Credentials(context.Context, bool) (Credentials, error)
}
type staticCredentials struct{ value Credentials }

func (s staticCredentials) Credentials(ctx context.Context, _ bool) (Credentials, error) {
	if ctx == nil || ctx.Err() != nil || !s.value.valid() {
		return Credentials{}, failure(sdk.CREDENTIALS_UNAVAILABLE, m.NotSubmitted)
	}
	return s.value, nil
}
func (s staticCredentials) String() string               { return "StaticCredentials([REDACTED])" }
func (s staticCredentials) GoString() string             { return s.String() }
func (s staticCredentials) MarshalJSON() ([]byte, error) { return json.Marshal("[REDACTED]") }
func StaticCredentials(value Credentials) (CredentialProvider, error) {
	if !value.valid() {
		return nil, failure(sdk.CREDENTIALS_UNAVAILABLE, m.NotSubmitted)
	}
	return staticCredentials{value}, nil
}

// EnvironmentCredentials reads the named environment variables only when called.
type EnvironmentCredentials struct{ UsernameVariable, PasswordVariable string }

var variablePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)

func (e EnvironmentCredentials) Credentials(ctx context.Context, _ bool) (Credentials, error) {
	if ctx == nil || ctx.Err() != nil || !variablePattern.MatchString(e.UsernameVariable) || !variablePattern.MatchString(e.PasswordVariable) {
		return Credentials{}, failure(sdk.CREDENTIALS_UNAVAILABLE, m.NotSubmitted)
	}
	return NewCredentials(os.Getenv(e.UsernameVariable), os.Getenv(e.PasswordVariable))
}

// ApplicationCredentials adapts a context-aware callback. Callback errors are
// replaced with sanitized SDK errors rather than exposing arbitrary error text.
type ApplicationCredentials func(context.Context) (Credentials, error)

func (a ApplicationCredentials) Credentials(ctx context.Context, _ bool) (Credentials, error) {
	if a == nil || ctx == nil || ctx.Err() != nil {
		return Credentials{}, failure(sdk.CREDENTIAL_PROVIDER_FAILED, m.NotSubmitted)
	}
	c, e := a(ctx)
	if e != nil || !c.valid() {
		return Credentials{}, failure(sdk.CREDENTIAL_PROVIDER_FAILED, m.NotSubmitted)
	}
	return c, nil
}

// CookieCredentials reopens and validates a bounded owned private cookie for each
// request, so rotation is observed without persisting plaintext credentials.
// Cookie filesystem qualification is currently Linux only.
type CookieCredentials struct{ path string }

func NewCookieCredentials(path string) (CookieCredentials, error) {
	if path == "" || len(path) > 4096 || strings.ContainsRune(path, 0) {
		return CookieCredentials{}, failure(sdk.INVALID_COOKIE, m.NotSubmitted)
	}
	return CookieCredentials{path}, nil
}
func (c CookieCredentials) String() string               { return "CookieCredentials([REDACTED])" }
func (c CookieCredentials) GoString() string             { return c.String() }
func (c CookieCredentials) MarshalJSON() ([]byte, error) { return json.Marshal("[REDACTED]") }
func (c CookieCredentials) Credentials(ctx context.Context, _ bool) (Credentials, error) {
	if ctx == nil || ctx.Err() != nil {
		return Credentials{}, failure(sdk.CREDENTIALS_UNAVAILABLE, m.NotSubmitted)
	}
	return readCookie(c.path)
}

// EndpointOptions configures one explicit immutable RPC authority. Remote plain
// HTTP requires an explicitly established private tunnel; the SDK cannot verify
// the external tunnel's security. HTTPS always validates certificate and hostname.
type EndpointOptions struct {
	Host          string
	Port          uint16
	HTTPS         bool
	PrivateTunnel bool
	TLSRoots      *x509.CertPool
}
type Endpoint struct {
	network       network.Parameters
	host          string
	port          uint16
	https, tunnel bool
	wallet        string
	roots         *x509.CertPool
}

var hostPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9.-]*[A-Za-z0-9])?$`)

func NewEndpoint(params network.Parameters, options EndpointOptions) (Endpoint, error) {
	host := options.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := options.Port
	if port == 0 {
		port = uint16(params.RPCPort())
	}
	if !params.Valid() || port == 0 || len(host) > 253 || net.ParseIP(host) == nil && !hostPattern.MatchString(host) {
		return Endpoint{}, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
	}
	loopback := strings.EqualFold(host, "localhost")
	if ip := net.ParseIP(host); ip != nil {
		loopback = ip.IsLoopback()
	}
	if !options.HTTPS && !loopback && !options.PrivateTunnel {
		return Endpoint{}, failure(sdk.INSECURE_TRANSPORT, m.NotSubmitted)
	}
	p := Endpoint{network: params, host: host, port: port, https: options.HTTPS, tunnel: options.PrivateTunnel}
	if options.TLSRoots != nil {
		if !options.HTTPS {
			return Endpoint{}, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
		}
		p.roots = options.TLSRoots.Clone()
	}
	return p, nil
}
func (e Endpoint) Valid() bool                 { return e.network.Valid() && e.host != "" && e.port != 0 }
func (e Endpoint) Network() network.Parameters { return e.network }
func (e Endpoint) Host() string                { return e.host }
func (e Endpoint) Port() uint16                { return e.port }
func (e Endpoint) Wallet() string              { return e.wallet }

// Scheme exposes noncredential transport identity for permanent application
// bindings. Invalid zero endpoints return an empty string.
func (e Endpoint) Scheme() string {
	if !e.Valid() {
		return ""
	}
	if e.https {
		return "https"
	}
	return "http"
}
func (e Endpoint) ForWallet(name string) (Endpoint, error) {
	if !e.Valid() || e.wallet != "" || len(name) < 1 || len(name) > 256 || !utf8.ValidString(name) {
		return Endpoint{}, failure(sdk.INVALID_WALLET_NAME, m.NotSubmitted)
	}
	for _, v := range name {
		if v < 32 || v == 127 {
			return Endpoint{}, failure(sdk.INVALID_WALLET_NAME, m.NotSubmitted)
		}
	}
	e.wallet = name
	return e, nil
}
func (e Endpoint) Path() string {
	if e.wallet == "" {
		return "/"
	}
	var out strings.Builder
	out.WriteString("/wallet/")
	const digits = "0123456789ABCDEF"
	for _, b := range []byte(e.wallet) {
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.ContainsRune("-._~", rune(b)) {
			out.WriteByte(b)
		} else {
			out.WriteByte('%')
			out.WriteByte(digits[b>>4])
			out.WriteByte(digits[b&15])
		}
	}
	return out.String()
}
func (e Endpoint) address() string { return net.JoinHostPort(e.host, fmt.Sprint(e.port)) }
func (e Endpoint) url(path string) string {
	scheme := "http"
	if e.https {
		scheme = "https"
	}
	return scheme + "://" + e.address() + path
}
func (e Endpoint) String() string   { return "RPCEndpoint([AUTHORITY REDACTED])" }
func (e Endpoint) GoString() string { return e.String() }

// Config's zero fields select frozen transport defaults. Explicit DisableRetries
// distinguishes zero retries from the default two read-only retries.
// ConnectionDialer is an optional trusted application/test injection boundary.
// Each return must be a new exclusively owned physical connection; implementations
// must honor context and must never reconnect within an existing net.Conn. The
// SDK independently verifies every returned connection and owns its Close.
type ConnectionDialer interface {
	DialContext(context.Context, string, string) (net.Conn, error)
}

type Config struct {
	Dialer                                                                ConnectionDialer
	Codec                                                                 Codec
	Timeout, ConnectTimeout, InactivityTimeout, IdleLifetime, PoolTimeout time.Duration
	Connections, Queued, Retries                                          int
	DisableRetries                                                        bool
	RequiredMethods                                                       []string
}

func (c Config) normalized() (Config, error) {
	var e error
	c.Codec, e = c.Codec.limits()
	if e != nil {
		return c, e
	}
	if c.Timeout == 0 {
		c.Timeout = 60 * time.Second
	}
	if c.ConnectTimeout == 0 {
		c.ConnectTimeout = 5 * time.Second
	}
	if c.InactivityTimeout == 0 {
		c.InactivityTimeout = 30 * time.Second
	}
	if c.IdleLifetime == 0 {
		c.IdleLifetime = 60 * time.Second
	}
	if c.PoolTimeout == 0 {
		c.PoolTimeout = 5 * time.Second
	}
	for _, d := range []time.Duration{c.Timeout, c.ConnectTimeout, c.InactivityTimeout, c.IdleLifetime, c.PoolTimeout} {
		if d <= 0 || d > 24*time.Hour {
			return c, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
		}
	}
	if c.Connections == 0 {
		c.Connections = 4
	}
	if c.Queued == 0 {
		c.Queued = 256
	}
	if c.Connections < 1 || c.Connections > 4 || c.Queued < 1 || c.Queued > 256 || c.Retries < 0 || c.Retries > 2 {
		return c, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
	}
	if c.DisableRetries {
		c.Retries = 0
	} else if c.Retries == 0 {
		c.Retries = 2
	}
	if len(c.RequiredMethods) > 160 {
		return c, failure(sdk.INVALID_CONFIGURATION, m.NotSubmitted)
	}
	c.RequiredMethods = append([]string(nil), c.RequiredMethods...)
	for _, name := range c.RequiredMethods {
		if _, ok := MethodInfo(name); !ok {
			return c, failure(sdk.UNSUPPORTED_RPC_METHOD, m.NotSubmitted)
		}
	}
	return c, nil
}
