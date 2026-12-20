// SPDX-License-Identifier: MIT
// Package events provides bounded durable at-least-once observations. Events,
// replay, callbacks and notifications never authorize signing or financial work.
package events

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"regexp"
	"strconv"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

func invalid() error      { return failure.New(sdk.INVALID_PARAMETER) }
func storageError() error { return failure.New(sdk.STORAGE_ERROR) }
func required() error     { return failure.New(sdk.RECONCILIATION_REQUIRED) }
func checkContext(ctx context.Context) error {
	if ctx == nil {
		return invalid()
	}
	if ctx.Err() != nil {
		code := sdk.REQUEST_CANCELLED
		if ctx.Err() == context.DeadlineExceeded {
			code = sdk.REQUEST_DEADLINE_EXCEEDED
		}
		e, _ := sdk.New(code, sdk.Options{Cause: ctx.Err()})
		return e
	}
	return nil
}
func encode(value any, maximum int) (string, error) {
	raw, e := canonical.Encode(value, maximum)
	return string(raw), e
}
func decode(text string, maximum int) (any, error) {
	if len(text) > maximum {
		return nil, storageError()
	}
	return (rpc.Codec{ResponseLimit: int64(maximum), DepthLimit: 32, NumericLimit: 256}).Decode([]byte(text))
}
func object(text string, maximum int) (map[string]any, error) {
	value, e := decode(text, maximum)
	if e != nil {
		return nil, e
	}
	m, ok := value.(map[string]any)
	if !ok {
		return nil, invalid()
	}
	return m, nil
}
func signed(value any) (int64, error) {
	n, ok := value.(json.Number)
	if !ok {
		return 0, invalid()
	}
	v, e := n.Int64()
	if e != nil {
		return 0, invalid()
	}
	return v, nil
}
func unsigned(value any) (uint64, error) {
	n, ok := value.(json.Number)
	if !ok {
		return 0, invalid()
	}
	v, e := strconv.ParseUint(n.String(), 10, 64)
	if e != nil || strconv.FormatUint(v, 10) != n.String() {
		return 0, invalid()
	}
	return v, nil
}
func sequenceKey(sequence uint64) []byte {
	raw := make([]byte, 8)
	binary.BigEndian.PutUint64(raw, sequence)
	return raw
}
func sequenceNumber(value any) (uint64, error) {
	raw, ok := value.([]byte)
	if !ok || len(raw) != 8 {
		return 0, storageError()
	}
	return binary.BigEndian.Uint64(raw), nil
}
func newEventID() (string, error) {
	var raw [16]byte
	if _, e := rand.Read(raw[:]); e != nil {
		return "", failure.New(sdk.SECURE_RANDOMNESS_UNAVAILABLE)
	}
	raw[6] = raw[6]&15 | 64
	raw[8] = raw[8]&63 | 128
	return hex.EncodeToString(raw[:]), nil
}

// Identity permanently binds a noncredential stream to endpoint, wallet and full
// network/challenge/activation identity. Zero is invalid.
type Identity struct{ record string }

func StreamIdentity(endpoint rpc.Endpoint, sourceID, streamID string) (Identity, error) {
	if !endpoint.Valid() || !identifierPattern.MatchString(sourceID) || !identifierPattern.MatchString(streamID) || len(endpoint.Wallet()) > 128 {
		return Identity{}, invalid()
	}
	p := endpoint.Network()
	activation := func(name string) any {
		a, e := p.ActivationHeight(name)
		if e != nil || !a.Scheduled {
			return nil
		}
		return a.Height
	}
	var wallet, challenge any
	if endpoint.Wallet() != "" {
		wallet = endpoint.Wallet()
	}
	if c := p.ExpectedSignetChallenge(); len(c) > 0 {
		challenge = hex.EncodeToString(c)
	}
	record, e := encode(map[string]any{"genesis_hash": p.GenesisHash(), "network": string(p.Name()), "source_id": sourceID, "stream_id": streamID, "host": endpoint.Host(), "port": endpoint.Port(), "scheme": endpoint.Scheme(), "wallet": wallet, "signet_challenge": challenge, "mercahash_v2_height": activation("mercahash_v2"), "mercaweave_height": activation("mercaweave"), "witness_resource_height": activation("witness_resource")}, 4096)
	if e != nil {
		return Identity{}, e
	}
	return Identity{record}, nil
}

// LocalIdentity binds a public durable outbox to its full network/challenge and
// activation profile, explicit kind and bounded immutable application scope.
// It creates no store, network connection or worker and grants no financial right.
func LocalIdentity(profile network.Parameters, sourceID, streamID, kind string, scope map[string]string) (Identity, error) {
	if !profile.Valid() || !identifierPattern.MatchString(sourceID) || !identifierPattern.MatchString(streamID) || !identifierPattern.MatchString(kind) || len(scope) < 1 || len(scope) > 16 {
		return Identity{}, invalid()
	}
	record := map[string]any{"genesis_hash": profile.GenesisHash(), "network": string(profile.Name()), "source_id": sourceID, "stream_id": streamID, "kind": kind}
	activation := func(feature string) any {
		value, e := profile.ActivationHeight(feature)
		if e != nil || !value.Scheduled {
			return nil
		}
		return value.Height
	}
	var challenge any
	if c := profile.ExpectedSignetChallenge(); len(c) > 0 {
		challenge = hex.EncodeToString(c)
	}
	record["network_context"] = map[string]any{"mercahash_v2_height": activation("mercahash_v2"), "mercaweave_height": activation("mercaweave"), "witness_resource_height": activation("witness_resource"), "signet_challenge": challenge}
	for key, value := range scope {
		if !identifierPattern.MatchString(key) || !identifierPattern.MatchString(value) {
			return Identity{}, invalid()
		}
		if _, exists := record[key]; exists {
			return Identity{}, invalid()
		}
		record[key] = value
	}
	text, e := encode(record, 4096)
	if e != nil {
		return Identity{}, e
	}
	return Identity{text}, nil
}
func (i Identity) Valid() bool                     { return i.record != "" }
func (i Identity) Equal(other Identity) bool       { return i.Valid() && i.record == other.record }
func (i Identity) Record() (map[string]any, error) { return object(i.record, 4096) }
func (i Identity) String() string                  { return "EventIdentity([CONTENTS REDACTED])" }
func (i Identity) GoString() string                { return i.String() }

// Event is immutable original wire evidence plus a local replay observation.
// ExactBody returns original bytes, independent of subsequent delivery retries.
type Event struct {
	ID, Type, Sequence string
	Replay             bool
	record             string
}

func (e Event) Record() (map[string]any, error) {
	m, err := object(e.record, 263168)
	if err != nil {
		return nil, err
	}
	m["replay"] = e.Replay
	return m, nil
}
func (e Event) ExactBody() []byte { return []byte(e.record) }
func (e Event) Payload() (map[string]any, error) {
	m, err := object(e.record, 263168)
	if err != nil {
		return nil, err
	}
	v, ok := m["payload"].(map[string]any)
	if !ok {
		return nil, invalid()
	}
	return v, nil
}
func (e Event) String() string   { return "Event([CONTENTS REDACTED])" }
func (e Event) GoString() string { return e.String() }

type PendingEvent struct {
	Type    string
	Payload map[string]any
}

// Snapshot is a copied local optimistic state. Commit validates both revision
// and previous event sequence. It grants no financial readiness or authority.
type Snapshot struct {
	Revision int64
	State    map[string]any
}
type Checkpoint struct{ record string }

func (c Checkpoint) Record() (map[string]any, error) { return object(c.record, 4<<20) }
func (c Checkpoint) Ready() bool {
	m, e := c.Record()
	return e == nil && m["recovery_state"] == "READY" && m["reconciliation_required"] == false
}
func (c Checkpoint) String() string   { return "EventCheckpoint([CONTENTS REDACTED])" }
func (c Checkpoint) GoString() string { return c.String() }
func validateSnapshot(state map[string]any) (map[string]any, error) {
	text, e := encode(state, 4<<20)
	if e != nil {
		return nil, e
	}
	m, e := object(text, 4<<20)
	if e != nil {
		return nil, e
	}
	format, e := signed(m["format_version"])
	if e != nil || format != 1 {
		return nil, storageError()
	}
	if _, e = unsigned(m["sequence"]); e != nil {
		return nil, e
	}
	history, ok := m["history"].(map[string]any)
	if !ok || len(history) > 2048 {
		return nil, storageError()
	}
	transactions, ok := m["transactions"].(map[string]any)
	if !ok || len(transactions) > 4096 {
		return nil, storageError()
	}
	for height, value := range history {
		n, e := strconv.ParseInt(height, 10, 32)
		if e != nil || n < 0 || strconv.FormatInt(n, 10) != height {
			return nil, storageError()
		}
		hash, ok := value.(string)
		if !ok {
			return nil, storageError()
		}
		if _, e = id.ParseBlockHash(hash); e != nil {
			return nil, e
		}
	}
	for hash := range transactions {
		if _, e = id.ParseTransactionID(hash); e != nil {
			return nil, e
		}
	}
	if c := m["checkpoint"]; c != nil {
		checkpoint, ok := c.(map[string]any)
		if !ok {
			return nil, storageError()
		}
		height, e := signed(checkpoint["block_height"])
		if e != nil || height < 0 || height > 2147483647 {
			return nil, storageError()
		}
		hash, ok := checkpoint["block_hash"].(string)
		if !ok {
			return nil, storageError()
		}
		if _, e = id.ParseBlockHash(hash); e != nil {
			return nil, e
		}
		if checkpoint["recovery_state"] != "READY" && checkpoint["recovery_state"] != "RECONCILING" && checkpoint["recovery_state"] != "RECONCILIATION_REQUIRED" {
			return nil, storageError()
		}
		if _, ok = checkpoint["accounting_complete"].(bool); !ok {
			return nil, storageError()
		}
		if _, ok = checkpoint["reconciliation_required"].(bool); !ok {
			return nil, storageError()
		}
	}
	return m, nil
}
