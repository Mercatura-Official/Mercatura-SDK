// SPDX-License-Identifier: MIT
// Package exchange provides durable exchange state and explicit financial
// controllers. Import, registration, observations and notifications never spend.
package exchange

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"math"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
var tokenPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
var coreWalletPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func invalid() error                { return failure.New(sdk.INVALID_RESPONSE_FIELD) }
func financial(code sdk.Code) error { return failure.New(code) }
func contextError(ctx context.Context) error {
	code := sdk.REQUEST_CANCELLED
	if ctx.Err() == context.DeadlineExceeded {
		code = sdk.REQUEST_DEADLINE_EXCEEDED
	}
	e, _ := sdk.New(code, sdk.Options{Cause: ctx.Err()})
	return e
}
func identifiers(values ...string) error {
	for _, v := range values {
		if !identifierPattern.MatchString(v) {
			return invalid()
		}
	}
	return nil
}

// Canonical encodes the accepted bounded ASCII exact exchange JSON format.
// Binary floating point, binary blobs and integers outside signed64 are rejected.
func Canonical(value any) (string, error) {
	nodes, characters := 0, 0
	var walk func(any, int) error
	walk = func(item any, depth int) error {
		nodes++
		if nodes > 8192 || depth > 16 {
			return invalid()
		}
		switch v := item.(type) {
		case nil, bool:
			return nil
		case []byte:
			return invalid()
		case json.Number:
			if _, e := v.Int64(); e != nil {
				return invalid()
			}
			return nil
		case string:
			n := utf8.RuneCountInString(v)
			characters += n
			if !utf8.ValidString(v) || n > 4096 || strings.ContainsRune(v, 0) || characters > 262144 {
				return invalid()
			}
			return nil
		}
		v := reflect.ValueOf(item)
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if v.Uint() > math.MaxInt64 {
				return invalid()
			}
			return nil
		case reflect.Slice, reflect.Array:
			if v.Len() > 4096 {
				return invalid()
			}
			for i := 0; i < v.Len(); i++ {
				if e := walk(v.Index(i).Interface(), depth+1); e != nil {
					return e
				}
			}
			return nil
		case reflect.Map:
			if v.Type().Key().Kind() != reflect.String || v.Len() > 4096 {
				return invalid()
			}
			for _, key := range v.MapKeys() {
				if !utf8.ValidString(key.String()) || utf8.RuneCountInString(key.String()) > 128 {
					return invalid()
				}
				if e := walk(v.MapIndex(key).Interface(), depth+1); e != nil {
					return e
				}
			}
			return nil
		}
		return invalid()
	}
	if e := walk(value, 0); e != nil {
		return "", e
	}
	raw, e := canonical.Encode(value, 262144)
	if e != nil {
		return "", invalid()
	}
	return string(raw), nil
}
func decoded(text string) (any, error) {
	if len(text) > 262144 {
		return nil, invalid()
	}
	v, e := (rpc.Codec{ResponseLimit: 262144, DepthLimit: 17, NumericLimit: 20}).Decode([]byte(text))
	if e != nil {
		return nil, invalid()
	}
	canonical, e := Canonical(v)
	if e != nil || canonical != text {
		return nil, invalid()
	}
	return v, nil
}

// Identity is immutable instance/network scope. Zero is invalid and no constructor
// creates an account, wallet, network connection or financial authorization.
type Identity struct {
	instance string
	network  network.Parameters
}

func NewIdentity(instance string, profile network.Parameters) (Identity, error) {
	if e := identifiers(instance); e != nil {
		return Identity{}, e
	}
	if !profile.Valid() {
		return Identity{}, failure.New(sdk.INVALID_CONFIGURATION)
	}
	return Identity{instance, profile}, nil
}
func (i Identity) InstanceID() string          { return i.instance }
func (i Identity) Network() network.Parameters { return i.network }
func (i Identity) Valid() bool                 { return i.instance != "" && i.network.Valid() }
func scopeActivation(profile network.Parameters, feature string) any {
	a, _ := profile.ActivationHeight(feature)
	if !a.Scheduled {
		return nil
	}
	return a.Height
}
func NetworkScope(profile network.Parameters) (map[string]any, error) {
	if !profile.Valid() {
		return nil, failure.New(sdk.INVALID_CONFIGURATION)
	}
	var challenge any
	if c := profile.ExpectedSignetChallenge(); len(c) > 0 {
		challenge = hex.EncodeToString(c)
	}
	return map[string]any{"network": string(profile.Name()), "genesis": profile.GenesisHash(), "signet_challenge": challenge, "mercahash_v2_height": scopeActivation(profile, "mercahash_v2"), "mercaweave_height": scopeActivation(profile, "mercaweave"), "witness_resource_height": scopeActivation(profile, "witness_resource"), "core_version": 10004}, nil
}

type NodeBinding struct {
	NodeID, Host, Scheme string
	Port                 uint16
	Network              network.Parameters
}

func (b NodeBinding) record() (map[string]any, error) {
	if e := identifiers(b.NodeID); e != nil {
		return nil, e
	}
	if len(b.Host) < 1 || len(b.Host) > 253 || !utf8.ValidString(b.Host) || strings.ContainsAny(b.Host, "\x00\r\n") || b.Port == 0 || (b.Scheme != "http" && b.Scheme != "https") {
		return nil, invalid()
	}
	scope, e := NetworkScope(b.Network)
	if e != nil {
		return nil, e
	}
	return map[string]any{"scope": scope, "host": b.Host, "port": b.Port, "scheme": b.Scheme, "wallet": nil}, nil
}

// Operation is a copied immutable local lifecycle record. Details returns a new
// exact JSON snapshot on each call; ordinary formatting redacts its contents.
type Operation struct{ id, node, kind, state, details string }

func (o Operation) ID() string            { return o.id }
func (o Operation) NodeID() string        { return o.node }
func (o Operation) Kind() string          { return o.kind }
func (o Operation) State() string         { return o.state }
func (o Operation) Details() (any, error) { return decoded(o.details) }
func (o Operation) String() string        { return "ExchangeOperation([CONTENTS REDACTED])" }
func (o Operation) GoString() string      { return o.String() }
func operationRow(r []any) (Operation, error) {
	if len(r) != 5 {
		return Operation{}, invalid()
	}
	fields := [5]string{}
	for i, v := range r {
		var ok bool
		fields[i], ok = v.(string)
		if !ok {
			return Operation{}, invalid()
		}
	}
	if e := identifiers(fields[0], fields[1]); e != nil {
		return Operation{}, e
	}
	if _, e := decoded(fields[4]); e != nil {
		return Operation{}, e
	}
	return Operation{fields[0], fields[1], fields[2], fields[3], fields[4]}, nil
}

// OperationClaim is an explicit opaque one-time local operation capability.
// Zero is invalid. Token access/import is explicit for durable owner recovery.
type OperationClaim struct{ operation, token string }

func NewOperationClaim(operation, token string) (OperationClaim, error) {
	if identifiers(operation) != nil || !tokenPattern.MatchString(token) {
		return OperationClaim{}, invalid()
	}
	return OperationClaim{operation, token}, nil
}
func (c OperationClaim) OperationID() string          { return c.operation }
func (c OperationClaim) Token() string                { return c.token }
func (c OperationClaim) String() string               { return "ExchangeOperationClaim(opaque)" }
func (c OperationClaim) GoString() string             { return c.String() }
func (c OperationClaim) MarshalJSON() ([]byte, error) { return nil, invalid() }
func newToken() (string, error) {
	var v [16]byte
	if _, e := rand.Read(v[:]); e != nil {
		return "", failure.New(sdk.SECURE_RANDOMNESS_UNAVAILABLE)
	}
	v[6] = v[6]&15 | 64
	v[8] = v[8]&63 | 128
	return hex.EncodeToString(v[:]), nil
}
