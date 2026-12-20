// SPDX-License-Identifier: MIT
package psbt

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
	"testing"
)

func fixture(t testing.TB) (Container, []byte) {
	t.Helper()
	coinbase, _ := wire.NewInput(id.Outpoint{Index: ^uint32(0)}, ^uint32(0), []byte{1}, nil)
	amount, _ := amounts.New(50000)
	output, _ := wire.NewOutput(0, amount, append([]byte{0x52, 0x20}, make([]byte, 32)...))
	raw, _, e := wire.Encode(2, []wire.Input{coinbase}, []wire.Output{output}, 0, nil, MaximumBytes)
	if e != nil {
		t.Fatal(e)
	}
	previous, e := wire.Decode(raw, wire.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	input, _ := wire.NewInput(id.Outpoint{Transaction: previous.ID(), Index: 0}, ^uint32(0), nil, nil)
	out, _ := wire.NewOutput(0, amount, output.Script())
	unsigned, _, e := wire.Encode(2, []wire.Input{input}, []wire.Output{out}, 0, nil, MaximumBytes)
	if e != nil {
		t.Fatal(e)
	}
	witness := make([]byte, 8)
	binary.LittleEndian.PutUint64(witness, uint64(amount.Units()))
	vector, _ := wire.Vector(output.Script())
	witness = append(witness, vector...)
	c, e := New([]Entry{{[]byte{0}, unsigned}, {[]byte{251}, make([]byte, 4)}}, [][]Entry{{{[]byte{0}, raw}, {[]byte{1}, witness}}}, [][]Entry{{}})
	if e != nil {
		t.Fatal(e)
	}
	return c, raw
}
func TestPSBTCanonicalMapsCopiesAndUnknownFields(t *testing.T) {
	c, _ := fixture(t)
	text, e := c.Encoded()
	if e != nil {
		t.Fatal(e)
	}
	again, e := Parse(text)
	if e != nil || again.Unsigned().ID() != c.Unsigned().ID() {
		t.Fatal("portable roundtrip", e)
	}
	maps := c.Inputs()
	maps[0][0].Value[0] = 9
	if c.Inputs()[0][0].Value[0] == 9 {
		t.Fatal("mutable evidence alias")
	}
	globals := c.Global()
	globals = append(globals, Entry{[]byte{250, 1}, []byte("opaque-extension")})
	extended, e := New(globals, c.Inputs(), c.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	merged, e := c.Merge(extended)
	if e != nil || len(merged.Global()) != 3 {
		t.Fatal("unknown fields lost", e)
	}
	encoded, _ := merged.Encoded()
	parsed, e := Parse(encoded)
	if e != nil || len(parsed.Global()) != 3 {
		t.Fatal("unknown roundtrip", e)
	}
	globals[2].Value = []byte("conflict")
	conflict, e := New(globals, c.Inputs(), c.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = extended.Merge(conflict); e == nil {
		t.Fatal("conflicting evidence accepted")
	}
	if (Container{}).Valid() {
		t.Fatal("zero container")
	}
}
func TestPSBTPreviousOutputEvidence(t *testing.T) {
	c, _ := fixture(t)
	spent, e := c.PreviousOutputs(true)
	if e != nil || len(spent) != 1 || spent[0].Amount().Units() != 50000 {
		t.Fatal("full previous evidence", e)
	}
	maps := c.Inputs()
	maps[0] = maps[0][1:]
	witnessOnly, e := New(c.Global(), maps, c.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = witnessOnly.PreviousOutputs(true); e == nil {
		t.Fatal("offline full previous requirement bypass")
	}
	if _, e = witnessOnly.PreviousOutputs(false); e != nil {
		t.Fatal("independently checked witness workflow", e)
	}
	maps = c.Inputs()
	maps[0][1].Value[0]++
	bad, e := New(c.Global(), maps, c.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = bad.PreviousOutputs(false); e == nil {
		t.Fatal("inconsistent previous amount accepted")
	}
	maps = c.Inputs()
	maps[0][0].Value[5]++
	bad, e = New(c.Global(), maps, c.Outputs())
	if e == nil {
		if _, e = bad.PreviousOutputs(true); e == nil {
			t.Fatal("wrong previous transaction accepted")
		}
	}
}
func TestPSBTRejectsMalformedAndDuplicateFields(t *testing.T) {
	c, _ := fixture(t)
	raw, _ := c.Bytes()
	for i := 0; i < len(raw); i++ {
		if _, e := ParseBytes(raw[:i]); e == nil {
			t.Fatalf("truncated PSBT %d accepted", i)
		}
	}
	for _, text := range []string{"", base64.StdEncoding.EncodeToString(append(raw, 0)), base64.StdEncoding.EncodeToString(raw) + "\n", base64.StdEncoding.EncodeToString([]byte("psbt!garbage"))} {
		if _, e := Parse(text); e == nil {
			t.Fatal("invalid envelope accepted")
		}
	}
	g := c.Global()
	g = append(g, g[0])
	if _, e := New(g, c.Inputs(), c.Outputs()); e == nil {
		t.Fatal("duplicate global key")
	}
	g = c.Global()
	g[1].Value = []byte{1, 0, 0, 0}
	if _, e := New(g, c.Inputs(), c.Outputs()); e == nil {
		t.Fatal("unsupported PSBT version")
	}
	g = c.Global()
	g = append(g, Entry{[]byte{0xfc, 9, 'M', 'e', 'r', 'c', 'a', 't', 'u', 'r', 'a', 1}, make([]byte, 1951)})
	if _, e := New(g, c.Inputs(), c.Outputs()); e == nil {
		t.Fatal("malformed known proprietary key")
	}
	if _, e := DecodeEncoding(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, MaximumBytes+1))); e == nil {
		t.Fatal("resource limit")
	}
}
func FuzzPSBTParse(f *testing.F) {
	c, _ := fixture(f)
	raw, _ := c.Bytes()
	f.Add(raw)
	f.Add([]byte("psbt\xff"))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 65536 {
			return
		}
		c, e := ParseBytes(raw)
		if e != nil {
			return
		}
		encoded, e := c.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		again, e := ParseBytes(encoded)
		if e != nil || !bytes.Equal(c.Unsigned().Raw(), again.Unsigned().Raw()) {
			t.Fatal("non-roundtrip accepted PSBT", e)
		}
	})
}
