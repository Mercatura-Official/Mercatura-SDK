// SPDX-License-Identifier: MIT
package wallet

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"regexp"
)

type Kind string

const (
	Private       Kind = "PRIVATE"
	WatchOnly     Kind = "WATCH_ONLY"
	OfflineSigner Kind = "OFFLINE_SIGNER"
	RPCBacked     Kind = "RPC_BACKED"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var operationPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,128}$`)
var commitmentPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func uuid() (string, error) {
	var raw [16]byte
	if _, e := rand.Read(raw[:]); e != nil {
		return "", failure.New(sdk.SECURE_RANDOMNESS_UNAVAILABLE)
	}
	raw[6] = raw[6]&15 | 64
	raw[8] = raw[8]&63 | 128
	h := hex.EncodeToString(raw[:])
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:], nil
}

// Identity is immutable public wallet identity. Zero is invalid. It proves
// neither possession of a private root, backup completeness nor financial readiness.
type Identity struct {
	id      string
	kind    Kind
	network network.Parameters
	root    string
}

// NewIdentity requires a canonical UUIDv4, explicit network and custody kind.
// Private/offline identities require a 32-byte root commitment in lowercase hex;
// watch-only/RPC-backed identities require an empty root commitment.
func NewIdentity(id string, kind Kind, profile network.Parameters, rootCommitment string) (Identity, error) {
	if !uuidPattern.MatchString(id) || !profile.Valid() {
		return Identity{}, failure.New(sdk.INVALID_PARAMETER)
	}
	switch kind {
	case Private, OfflineSigner:
		if !commitmentPattern.MatchString(rootCommitment) {
			return Identity{}, failure.New(sdk.INVALID_PARAMETER)
		}
	case WatchOnly, RPCBacked:
		if rootCommitment != "" {
			return Identity{}, failure.New(sdk.INVALID_PARAMETER)
		}
	default:
		return Identity{}, failure.New(sdk.INVALID_PARAMETER)
	}
	return Identity{id, kind, profile, rootCommitment}, nil
}
func (i Identity) Valid() bool                 { return i.id != "" && i.network.Valid() }
func (i Identity) WalletID() string            { return i.id }
func (i Identity) Kind() Kind                  { return i.kind }
func (i Identity) Network() network.Parameters { return i.network }
func (i Identity) RootCommitment() string      { return i.root }
func (i Identity) Equal(other Identity) bool {
	return i.Valid() && other.Valid() && i.id == other.id && i.kind == other.kind && i.root == other.root && i.network.Equal(other.network)
}
func activationRecord(profile network.Parameters, feature string) any {
	a, _ := profile.ActivationHeight(feature)
	if !a.Scheduled {
		return nil
	}
	return a.Height
}
func (i Identity) Record() (map[string]any, error) {
	if !i.Valid() {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	var root, challenge any
	if i.root != "" {
		root = i.root
	}
	if c := i.network.SignetChallenge(); c != nil {
		challenge = hex.EncodeToString(c)
	}
	return map[string]any{"wallet_id": i.id, "kind": string(i.kind), "root_commitment": root, "network": map[string]any{"network": string(i.network.Name()), "genesis_hash": i.network.GenesisHash(), "mercahash_v2_height": activationRecord(i.network, "mercahash_v2"), "mercaweave_height": activationRecord(i.network, "mercaweave"), "witness_resource_height": activationRecord(i.network, "witness_resource"), "signet_challenge": challenge}}, nil
}
func (i Identity) Encode() (string, error) {
	record, e := i.Record()
	if e != nil {
		return "", e
	}
	raw, e := canonical.Encode(record, 4096)
	return string(raw), e
}
func (i Identity) MarshalJSON() ([]byte, error) { raw, e := i.Encode(); return []byte(raw), e }

// DecodeIdentity accepts exactly the canonical shared public identity encoding.
func DecodeIdentity(text string) (Identity, error) {
	bad := func() (Identity, error) { return Identity{}, failure.New(sdk.INVALID_RECOVERY_RECORD) }
	if len(text) > 4096 {
		return bad()
	}
	value, e := (rpc.Codec{ResponseLimit: 4096, DepthLimit: 8}).Decode([]byte(text))
	if e != nil {
		return bad()
	}
	record, ok := value.(map[string]any)
	if !ok {
		return bad()
	}
	n, ok := record["network"].(map[string]any)
	if !ok {
		return bad()
	}
	name, ok := n["network"].(string)
	if !ok {
		return bad()
	}
	genesis, ok := n["genesis_hash"].(string)
	if !ok {
		return bad()
	}
	options := network.Options{GenesisHash: genesis}
	for key, target := range map[string]**network.Activation{"mercahash_v2_height": &options.MercahashV2, "mercaweave_height": &options.MercaWeave, "witness_resource_height": &options.WitnessResource} {
		a := &network.Activation{}
		v, present := n[key]
		if !present {
			return bad()
		}
		if v != nil {
			number, ok := v.(json.Number)
			if !ok {
				return bad()
			}
			height, e := number.Int64()
			if e != nil {
				return bad()
			}
			a.Scheduled = true
			a.Height = height
		}
		*target = a
	}
	if v, exists := n["signet_challenge"]; !exists {
		return bad()
	} else if v != nil {
		s, ok := v.(string)
		if !ok || s == "" {
			return bad()
		}
		options.SignetChallenge, e = hex.DecodeString(s)
		if e != nil || hex.EncodeToString(options.SignetChallenge) != s {
			return bad()
		}
	}
	profile, e := network.New(network.Name(name), options)
	if e != nil {
		return bad()
	}
	id, ok := record["wallet_id"].(string)
	if !ok {
		return bad()
	}
	kind, ok := record["kind"].(string)
	if !ok {
		return bad()
	}
	root := ""
	if v, present := record["root_commitment"]; !present {
		return bad()
	} else if v != nil {
		var ok bool
		root, ok = v.(string)
		if !ok {
			return bad()
		}
	}
	identity, e := NewIdentity(id, Kind(kind), profile, root)
	if e != nil {
		return bad()
	}
	encoded, e := identity.Encode()
	if e != nil || encoded != text {
		return bad()
	}
	return identity, nil
}
