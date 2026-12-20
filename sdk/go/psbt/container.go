// SPDX-License-Identifier: MIT
// Package psbt parses bounded portable PSBTv0 containers. Parsing never grants
// signing authority, establishes ownership, or proves current chain validity.
package psbt

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
	"sort"
)

const MaximumBytes = 8 << 20
const MaximumEntries = 4096

// Entry is caller-owned. Constructors copy every key and value.
type Entry struct{ Key, Value []byte }

// Container owns immutable maps and an independently decoded unsigned transaction.
// Its zero value is invalid. Unknown proprietary fields are preserved exactly.
type Container struct {
	globals         []Entry
	inputs, outputs [][]Entry
	unsigned        wire.Transaction
	valid           bool
}

func invalid() error { return failure.New(sdk.INVALID_PSBT) }
func entriesCopy(v []Entry) []Entry {
	r := make([]Entry, len(v))
	for i, e := range v {
		r[i] = Entry{bytes.Clone(e.Key), bytes.Clone(e.Value)}
	}
	return r
}
func mapsCopy(v [][]Entry) [][]Entry {
	r := make([][]Entry, len(v))
	for i, e := range v {
		r[i] = entriesCopy(e)
	}
	return r
}
func (c Container) Valid() bool                { return c.valid }
func (c Container) Global() []Entry            { return entriesCopy(c.globals) }
func (c Container) Inputs() [][]Entry          { return mapsCopy(c.inputs) }
func (c Container) Outputs() [][]Entry         { return mapsCopy(c.outputs) }
func (c Container) Unsigned() wire.Transaction { return c.unsigned }
func (c Container) String() string             { return "PSBT([CONTENTS REDACTED])" }
func (c Container) GoString() string           { return c.String() }

// DecodeEncoding validates bounded canonical Base64 and PSBT magic. Core may use
// this envelope with a zero-input draft; full Parse additionally requires a real
// unsigned transaction with at least one ordinary input.
func DecodeEncoding(text string) ([]byte, error) {
	if len(text) < 8 || len(text) > ((MaximumBytes+2)/3)*4 {
		return nil, invalid()
	}
	raw, e := base64.StdEncoding.Strict().DecodeString(text)
	if e != nil || len(raw) > MaximumBytes || !bytes.HasPrefix(raw, []byte{'p', 's', 'b', 't', 255}) || base64.StdEncoding.EncodeToString(raw) != text {
		return nil, invalid()
	}
	return raw, nil
}
func readMap(r *wire.Reader) ([]Entry, error) {
	entries := []Entry{}
	seen := map[string]bool{}
	for {
		key, e := r.Blob(10000)
		if e != nil {
			return nil, e
		}
		if len(key) == 0 {
			break
		}
		if len(entries) >= MaximumEntries {
			return nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		if seen[string(key)] {
			return nil, invalid()
		}
		seen[string(key)] = true
		value, e := r.Blob(MaximumBytes)
		if e != nil {
			return nil, e
		}
		if _, _, e = Field(key); e != nil {
			return nil, e
		}
		if e := validateProprietary(key, value); e != nil {
			return nil, e
		}
		entries = append(entries, Entry{key, value})
	}
	sort.Slice(entries, func(i, j int) bool { return bytes.Compare(entries[i].Key, entries[j].Key) < 0 })
	return entries, nil
}

// Field separates a minimally encoded field type from its key data.
func Field(key []byte) (uint64, []byte, error) {
	if len(key) == 0 || len(key) > 10000 {
		return 0, nil, invalid()
	}
	r, e := wire.NewReader(key, 10000)
	if e != nil {
		return 0, nil, e
	}
	kind, e := r.Compact(^uint64(0))
	if e != nil {
		return 0, nil, e
	}
	data, e := r.Take(r.Remaining())
	return kind, data, e
}
func Parse(text string) (Container, error) {
	raw, e := DecodeEncoding(text)
	if e != nil {
		return Container{}, e
	}
	return ParseBytes(raw)
}
func ParseBytes(raw []byte) (Container, error) {
	if len(raw) < 6 || len(raw) > MaximumBytes || !bytes.Equal(raw[:5], []byte{'p', 's', 'b', 't', 255}) {
		return Container{}, invalid()
	}
	r, e := wire.NewReader(raw, MaximumBytes)
	if e != nil {
		return Container{}, e
	}
	_, _ = r.Take(5)
	globals, e := readMap(r)
	if e != nil {
		return Container{}, e
	}
	var unsigned []byte
	for _, entry := range globals {
		kind, data, e := Field(entry.Key)
		if e != nil {
			return Container{}, e
		}
		switch kind {
		case 0:
			if len(data) != 0 || unsigned != nil {
				return Container{}, invalid()
			}
			unsigned = entry.Value
		case 251:
			if len(data) != 0 || len(entry.Value) != 4 || binary.LittleEndian.Uint32(entry.Value) != 0 {
				return Container{}, invalid()
			}
		}
	}
	if unsigned == nil {
		return Container{}, invalid()
	}
	tx, e := wire.Decode(unsigned, wire.Limits{MaximumBytes: MaximumBytes, MaximumInputs: 1000, MaximumOutputs: 1000})
	if e != nil {
		return Container{}, e
	}
	if tx.Version() != 2 {
		return Container{}, invalid()
	}
	for _, input := range tx.Inputs() {
		if input.Coinbase() || len(input.ScriptSig()) != 0 || len(input.Witness()) != 0 {
			return Container{}, invalid()
		}
	}
	inputs := make([][]Entry, len(tx.Inputs()))
	outputs := make([][]Entry, len(tx.Outputs()))
	for i := range inputs {
		inputs[i], e = readMap(r)
		if e != nil {
			return Container{}, e
		}
	}
	for i := range outputs {
		outputs[i], e = readMap(r)
		if e != nil {
			return Container{}, e
		}
	}
	if r.Remaining() != 0 {
		return Container{}, invalid()
	}
	return Container{globals, inputs, outputs, tx, true}, nil
}
func encodeMap(dst []byte, entries []Entry) ([]byte, error) {
	for _, entry := range entries {
		size := len(entry.Key) + len(entry.Value) + len(wire.Compact(uint64(len(entry.Key)))) + len(wire.Compact(uint64(len(entry.Value))))
		if size > MaximumBytes-len(dst)-1 {
			return nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		dst = append(dst, wire.Compact(uint64(len(entry.Key)))...)
		dst = append(dst, entry.Key...)
		dst = append(dst, wire.Compact(uint64(len(entry.Value)))...)
		dst = append(dst, entry.Value...)
	}
	return append(dst, 0), nil
}
func (c Container) Bytes() ([]byte, error) {
	if !c.valid {
		return nil, invalid()
	}
	raw := []byte{'p', 's', 'b', 't', 255}
	var e error
	raw, e = encodeMap(raw, c.globals)
	if e != nil {
		return nil, e
	}
	for _, maps := range [][][]Entry{c.inputs, c.outputs} {
		for _, entries := range maps {
			raw, e = encodeMap(raw, entries)
			if e != nil {
				return nil, e
			}
		}
	}
	return raw, nil
}
func (c Container) Encoded() (string, error) {
	raw, e := c.Bytes()
	if e != nil {
		return "", e
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}

// New validates through the same parser; no unchecked maps enter a Container.
func New(globals []Entry, inputs, outputs [][]Entry) (Container, error) {
	if len(inputs) > 1000 || len(outputs) > 1000 {
		return Container{}, invalid()
	}
	all := make([][]Entry, 0, 1+len(inputs)+len(outputs))
	all = append(all, globals)
	all = append(all, inputs...)
	all = append(all, outputs...)
	raw := []byte{'p', 's', 'b', 't', 255}
	for _, entries := range all {
		if len(entries) > MaximumEntries {
			return Container{}, invalid()
		}
		var e error
		raw, e = encodeMap(raw, entries)
		if e != nil {
			return Container{}, e
		}
	}
	return ParseBytes(raw)
}

// Merge preserves unknown fields and rejects conflicting evidence. The unsigned
// transaction must be byte-identical; merging never signs or changes recipients.
func (c Container) Merge(other Container) (Container, error) {
	if !c.valid || !other.valid || !bytes.Equal(c.unsigned.Raw(), other.unsigned.Raw()) {
		return Container{}, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	combine := func(a, b []Entry) ([]Entry, error) {
		m := map[string][]byte{}
		for _, entry := range a {
			m[string(entry.Key)] = entry.Value
		}
		for _, entry := range b {
			if before, ok := m[string(entry.Key)]; ok && !bytes.Equal(before, entry.Value) {
				return nil, invalid()
			}
			m[string(entry.Key)] = entry.Value
		}
		r := make([]Entry, 0, len(m))
		for k, v := range m {
			r = append(r, Entry{[]byte(k), v})
		}
		return r, nil
	}
	g, e := combine(c.globals, other.globals)
	if e != nil {
		return Container{}, e
	}
	ins := make([][]Entry, len(c.inputs))
	outs := make([][]Entry, len(c.outputs))
	for i := range ins {
		ins[i], e = combine(c.inputs[i], other.inputs[i])
		if e != nil {
			return Container{}, e
		}
	}
	for i := range outs {
		outs[i], e = combine(c.outputs[i], other.outputs[i])
		if e != nil {
			return Container{}, e
		}
	}
	return New(g, ins, outs)
}

func validateProprietary(key, value []byte) error {
	kind, data, e := Field(key)
	if e != nil {
		return e
	}
	if kind != 252 {
		return nil
	}
	r, e := wire.NewReader(data, 10000)
	if e != nil {
		return e
	}
	identifier, e := r.Blob(10000)
	if e != nil {
		return e
	}
	subtype, e := r.Compact(^uint64(0))
	if e != nil {
		return e
	}
	if bytes.Equal(identifier, []byte("Mercatura")) && (subtype == 1 || subtype == 2) {
		size := 1952
		if subtype == 2 {
			size = 3309
		}
		if r.Remaining() != 0 || len(value) != size {
			return invalid()
		}
	}
	return nil
}
