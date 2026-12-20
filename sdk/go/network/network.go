// SPDX-License-Identifier: MIT
// Package network implements explicit frozen network profiles and verification.
// No default network is selected globally. A zero Parameters value is invalid.
package network

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	sdkerrors "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/reference"
	"strings"
)

type Name string

const (
	Mainnet Name = "mainnet"
	Testnet Name = "testnet"
	Signet  Name = "signet"
	Regtest Name = "regtest"
)
const ProtocolVersion = 70017
const CurrentTransactionVersion = 2

// Activation explicitly distinguishes unscheduled activation from height zero.
type Activation struct {
	Scheduled bool
	Height    int64
}

func (a Activation) validate() error {
	if a.Height < 0 || a.Height >= 2147483647 || !a.Scheduled && a.Height != 0 {
		return failure.New(sdkerrors.INVALID_BLOCK_HEIGHT)
	}
	return nil
}

// Options supplies explicit supported overrides. Nil activation pointers retain
// the network defaults; &Activation{} explicitly disables a schedule.
type Options struct {
	GenesisHash                              string
	MercahashV2, MercaWeave, WitnessResource *Activation
	SignetChallenge                          []byte
}
type profile struct {
	Genesis      string            `json:"genesis_hash"`
	Chain        string            `json:"rpc_chain"`
	HRP          string            `json:"bech32_hrp"`
	Magic        string            `json:"message_start_hex"`
	RPCPort      int               `json:"rpc_port"`
	P2PPort      int               `json:"p2p_port"`
	Initial      int64             `json:"initial_capacity_bytes"`
	Transition   *int64            `json:"capacity_4mib_height"`
	V2           *int64            `json:"mercahash_v2_height"`
	MW           *int64            `json:"mercaweave_height"`
	Witness      *int64            `json:"witness_resource_height"`
	Alternatives map[string]string `json:"alternative_genesis"`
}

// Parameters is a validated immutable network configuration. Returned byte slices
// are copies. Equality includes activation and signet challenge configuration.
type Parameters struct {
	name            Name
	profile         profile
	genesis         string
	v2, mw, witness Activation
	challenge       []byte
}

func asActivation(n *int64) Activation {
	if n == nil {
		return Activation{}
	}
	return Activation{true, *n}
}
func optional(n *Activation, def *int64) Activation {
	if n != nil {
		return *n
	}
	return asActivation(def)
}
func validHash(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}

// New constructs a recognized network. It never falls back to mainnet.
func New(name Name, options Options) (Parameters, error) {
	var ref struct {
		Networks map[Name]profile `json:"networks"`
	}
	if e := json.Unmarshal([]byte(reference.JSON), &ref); e != nil {
		return Parameters{}, e
	}
	d, ok := ref.Networks[name]
	if !ok {
		return Parameters{}, failure.New(sdkerrors.INVALID_CONFIGURATION)
	}
	p := Parameters{name: name, profile: d, genesis: options.GenesisHash, v2: optional(options.MercahashV2, d.V2), mw: optional(options.MercaWeave, d.MW), witness: optional(options.WitnessResource, d.Witness)}
	if p.genesis == "" {
		p.genesis = d.Genesis
	}
	if !validHash(p.genesis) {
		return Parameters{}, failure.New(sdkerrors.INVALID_HASH)
	}
	for _, a := range []Activation{p.v2, p.mw, p.witness} {
		if e := a.validate(); e != nil {
			return Parameters{}, e
		}
	}
	if name != Regtest {
		if p.genesis != d.Genesis || p.v2 != asActivation(d.V2) || p.mw != asActivation(d.MW) || p.witness != asActivation(d.Witness) {
			return Parameters{}, failure.New(sdkerrors.NETWORK_CONFIGURATION_MISMATCH)
		}
	} else {
		allowed := p.genesis == d.Genesis
		if p.v2.Scheduled && p.v2.Height == 0 {
			allowed = false
			for _, v := range d.Alternatives {
				if p.genesis == v {
					allowed = true
				}
			}
		}
		if !allowed || p.witness.Scheduled {
			return Parameters{}, failure.New(sdkerrors.NETWORK_CONFIGURATION_MISMATCH)
		}
	}
	if options.SignetChallenge != nil {
		if name != Signet || len(options.SignetChallenge) < 1 || len(options.SignetChallenge) > 10000 {
			return Parameters{}, failure.New(sdkerrors.NETWORK_CONFIGURATION_MISMATCH)
		}
		p.challenge = bytes.Clone(options.SignetChallenge)
	}
	return p, nil
}
func (p Parameters) Valid() bool         { return p.name != "" && validHash(p.genesis) }
func (p Parameters) Name() Name          { return p.name }
func (p Parameters) GenesisHash() string { return p.genesis }
func (p Parameters) RPCChain() string    { return p.profile.Chain }
func (p Parameters) RPCPort() int        { return p.profile.RPCPort }
func (p Parameters) P2PPort() int        { return p.profile.P2PPort }
func (p Parameters) Bech32HRP() string   { return p.profile.HRP }
func (p Parameters) GenesisBytes() []byte {
	b, _ := hex.DecodeString(p.genesis)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return b
}
func (p Parameters) SignetChallenge() []byte { return bytes.Clone(p.challenge) }
func (p Parameters) ExpectedSignetChallenge() []byte {
	if p.name != Signet {
		return nil
	}
	if p.challenge != nil {
		return bytes.Clone(p.challenge)
	}
	b, _ := hex.DecodeString("5220a61fde7ab59366186f3270da2f342cd7d05ea76b11c885d6711d55c2ae21a997")
	return b
}
func (p Parameters) MessageStart() []byte {
	if p.challenge == nil {
		b, _ := hex.DecodeString(p.profile.Magic)
		return b
	}
	n := len(p.challenge)
	prefix := []byte{byte(n)}
	if n >= 253 {
		prefix = []byte{253, byte(n), byte(n >> 8)}
	}
	sum := sha256.Sum256(append(prefix, p.challenge...))
	sum = sha256.Sum256(sum[:])
	return bytes.Clone(sum[:4])
}

// VerifyIdentity requires actual chain/genesis/challenge evidence from the node.
// Address HRP, ports and a matching reported balance are not network evidence.
func (p Parameters) VerifyIdentity(chain, genesis string, challenge []byte) error {
	if !p.Valid() || !validHash(genesis) || p.RPCChain() != chain || p.genesis != genesis {
		return failure.New(sdkerrors.NETWORK_MISMATCH)
	}
	if p.name == Signet && !bytes.Equal(p.ExpectedSignetChallenge(), challenge) {
		return failure.New(sdkerrors.NETWORK_CONFIGURATION_MISMATCH)
	}
	return nil
}
func (p Parameters) Activation(feature string, at int64) (bool, error) {
	if !p.Valid() || at < 0 {
		return false, failure.New(sdkerrors.INVALID_BLOCK_HEIGHT)
	}
	var a Activation
	switch feature {
	case "mercahash_v2":
		a = p.v2
	case "mercaweave":
		a = p.mw
	case "witness_resource":
		a = p.witness
	default:
		return false, failure.New(sdkerrors.INVALID_PARAMETER)
	}
	return a.Scheduled && at >= a.Height, nil
}
func (p Parameters) ActivationHeight(feature string) (Activation, error) {
	if !p.Valid() {
		return Activation{}, failure.New(sdkerrors.INVALID_CONFIGURATION)
	}
	switch feature {
	case "mercahash_v2":
		return p.v2, nil
	case "mercaweave":
		return p.mw, nil
	case "witness_resource":
		return p.witness, nil
	}
	return Activation{}, failure.New(sdkerrors.INVALID_PARAMETER)
}

// CapacityBytes uses absolute height and the frozen bounded doubling schedule.
func (p Parameters) CapacityBytes(at int64) (int64, error) {
	if !p.Valid() || at < 0 {
		return 0, failure.New(sdkerrors.INVALID_BLOCK_HEIGHT)
	}
	var ref struct {
		Consensus struct {
			Capacity struct {
				Initial   int64 `json:"initial_bytes"`
				Interval  int64 `json:"doubling_interval_blocks"`
				Maximum   int64 `json:"maximum_bytes"`
				Doublings int64 `json:"maximum_legacy_schedule_doublings"`
			} `json:"block_capacity"`
		} `json:"consensus"`
	}
	if e := json.Unmarshal([]byte(reference.JSON), &ref); e != nil {
		return 0, e
	}
	s := ref.Consensus.Capacity
	initial := p.profile.Initial
	if p.profile.Transition != nil && at >= *p.profile.Transition {
		initial = s.Initial
	}
	return min(initial<<min(at/s.Interval, s.Doublings), s.Maximum), nil
}
func (p Parameters) Equal(other Parameters) bool {
	return p.Valid() && other.Valid() && p.name == other.name && p.genesis == other.genesis && p.v2 == other.v2 && p.mw == other.mw && p.witness == other.witness && bytes.Equal(p.ExpectedSignetChallenge(), other.ExpectedSignetChallenge())
}

// ReferenceJSON returns a fresh exact copy of the authoritative protocol constants.
func ReferenceJSON() []byte   { return []byte(reference.JSON) }
func ReferenceSHA256() string { return reference.SHA256 }
