// SPDX-License-Identifier: MIT
// Bech32m follows pinned Core encoding; see BECH32_LICENSE.txt.
// Package addresses recognizes native Standard PQ and MercaWeave destinations.
// The zero Address is invalid. Parsing alone grants no ownership or readiness.
package addresses

import (
	"bytes"
	"encoding/json"
	sdkerrors "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"strings"
)

type Kind string

const (
	StandardPQ Kind = "STANDARD_PQ"
	MercaWeave Kind = "MERCAWEAVE"
	Unknown    Kind = "UNKNOWN"
)

func Recognize(version, size int) Kind {
	if size == 32 {
		if version == 2 {
			return StandardPQ
		}
		if version == 3 {
			return MercaWeave
		}
	}
	return Unknown
}
func polymod(values []byte) uint32 {
	check := uint32(1)
	generators := [5]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	for _, v := range values {
		top := check >> 25
		check = (check&0x1ffffff)<<5 ^ uint32(v)
		for i, g := range generators {
			if top>>i&1 != 0 {
				check ^= g
			}
		}
	}
	return check
}
func expand(hrp string) []byte {
	v := make([]byte, 0, 2*len(hrp)+1)
	for i := range len(hrp) {
		v = append(v, hrp[i]>>5)
	}
	v = append(v, 0)
	for i := range len(hrp) {
		v = append(v, hrp[i]&31)
	}
	return v
}
func convert(data []byte, source, target uint, pad bool) ([]byte, error) {
	var accumulator uint32
	available := uint(0)
	result := []byte{}
	mask := uint32(1<<target - 1)
	for _, v := range data {
		if uint32(v)>>source != 0 {
			return nil, failure.New(sdkerrors.INVALID_ADDRESS)
		}
		accumulator = (accumulator<<source | uint32(v)) & uint32(1<<(source+target-1)-1)
		available += source
		for available >= target {
			available -= target
			result = append(result, byte(accumulator>>available&mask))
		}
	}
	if pad {
		if available != 0 {
			result = append(result, byte(accumulator<<(target-available)&mask))
		}
	} else if available >= source || accumulator<<(target-available)&mask != 0 {
		return nil, failure.New(sdkerrors.INVALID_ADDRESS)
	}
	return result, nil
}

type Address struct {
	network network.Parameters
	version byte
	program [32]byte
}

// New constructs an immutable native address from a copied 32-byte program.
func New(params network.Parameters, version byte, program []byte) (Address, error) {
	if !params.Valid() || Recognize(int(version), len(program)) == Unknown {
		return Address{}, failure.New(sdkerrors.INVALID_ADDRESS)
	}
	a := Address{network: params, version: version}
	copy(a.program[:], program)
	return a, nil
}
func (a Address) Valid() bool                 { return a.network.Valid() && Recognize(int(a.version), 32) != Unknown }
func (a Address) Network() network.Parameters { return a.network }
func (a Address) WitnessVersion() byte        { return a.version }
func (a Address) Program() []byte             { return bytes.Clone(a.program[:]) }
func (a Address) Kind() Kind {
	if !a.Valid() {
		return Unknown
	}
	return Recognize(int(a.version), 32)
}
func (a Address) String() string {
	if !a.Valid() {
		return ""
	}
	hrp := a.network.Bech32HRP()
	encoded, _ := convert(a.program[:], 8, 5, true)
	values := append([]byte{a.version}, encoded...)
	check := polymod(append(append(expand(hrp), values...), 0, 0, 0, 0, 0, 0)) ^ checksumConstant
	for i := range 6 {
		values = append(values, byte(check>>uint(5*(5-i))&31))
	}
	var out strings.Builder
	out.WriteString(hrp)
	out.WriteByte('1')
	for _, v := range values {
		out.WriteByte(charset[v])
	}
	return out.String()
}
func (a Address) MarshalJSON() ([]byte, error) {
	if !a.Valid() {
		return nil, failure.New(sdkerrors.INVALID_ADDRESS)
	}
	return json.Marshal(a.String())
}
func (a Address) ScriptPubKey() []byte {
	if !a.Valid() {
		return nil
	}
	return append([]byte{0x50 + a.version, 32}, a.program[:]...)
}
func (a Address) Equal(b Address) bool {
	return a.Valid() && b.Valid() && a.version == b.version && a.program == b.program && a.network.Equal(b.network)
}

// Parse verifies checksum, native witness version, exact length and network HRP.
// Fully uppercase encoding is accepted and normalized; mixed case is rejected.
func Parse(text string, params network.Parameters) (Address, error) {
	if !params.Valid() || len(text) < 8 || len(text) > 90 || text != strings.ToLower(text) && text != strings.ToUpper(text) {
		return Address{}, failure.New(sdkerrors.INVALID_ADDRESS)
	}
	for _, c := range []byte(text) {
		if c < 33 || c > 126 {
			return Address{}, failure.New(sdkerrors.INVALID_ADDRESS)
		}
	}
	text = strings.ToLower(text)
	at := strings.LastIndexByte(text, '1')
	if at < 1 || at+7 > len(text) {
		return Address{}, failure.New(sdkerrors.INVALID_ADDRESS)
	}
	hrp := text[:at]
	if hrp != params.Bech32HRP() {
		return Address{}, failure.New(sdkerrors.NETWORK_MISMATCH)
	}
	values := make([]byte, 0, len(text)-at-1)
	for _, c := range []byte(text[at+1:]) {
		i := strings.IndexByte(charset, c)
		if i < 0 {
			return Address{}, failure.New(sdkerrors.INVALID_ADDRESS)
		}
		values = append(values, byte(i))
	}
	if polymod(append(expand(hrp), values...)) != checksumConstant {
		return Address{}, failure.New(sdkerrors.INVALID_ADDRESS)
	}
	payload := values[:len(values)-6]
	if len(payload) < 1 {
		return Address{}, failure.New(sdkerrors.INVALID_ADDRESS)
	}
	program, e := convert(payload[1:], 5, 8, false)
	if e != nil {
		return Address{}, e
	}
	return New(params, payload[0], program)
}

// ScriptPubKey preserves arbitrary observed scripts; only native v2/v3 scripts
// can be converted into supported payment destinations. Zero is an empty script.
type ScriptPubKey struct{ raw []byte }

func NewScriptPubKey(raw []byte) (ScriptPubKey, error) {
	if len(raw) > 16777216 {
		return ScriptPubKey{}, failure.New(sdkerrors.RESOURCE_LIMIT_EXCEEDED)
	}
	return ScriptPubKey{bytes.Clone(raw)}, nil
}
func (s ScriptPubKey) Raw() []byte { return bytes.Clone(s.raw) }
func (s ScriptPubKey) Kind() Kind {
	if len(s.raw) == 34 && s.raw[1] == 32 {
		return Recognize(int(s.raw[0])-0x50, 32)
	}
	return Unknown
}
func (s ScriptPubKey) Address(params network.Parameters) (Address, error) {
	if s.Kind() == Unknown {
		return Address{}, failure.New(sdkerrors.INVALID_ADDRESS)
	}
	return New(params, s.raw[0]-0x50, s.raw[2:])
}
