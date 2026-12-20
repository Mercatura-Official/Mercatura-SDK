// SPDX-License-Identifier: MIT
package wire

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"testing"
)

func sample(t testing.TB) Transaction {
	t.Helper()
	p, _ := network.New(network.Regtest, network.Options{})
	a, _ := addresses.New(p, 2, make([]byte, 32))
	amount, _ := amounts.New(12345)
	recipient, _ := NewRecipient(a, amount)
	id, _ := id.ParseTransactionID("0102030405060708091011121314151617181920212223242526272829303132")
	input, _ := NewInput(Outpoint{Transaction: id, Index: 4294967294}, 4294967293, nil, nil)
	tx, e := Unsigned(p, []Input{input}, []Recipient{recipient, recipient}, 19)
	if e != nil {
		t.Fatal(e)
	}
	return tx
}
func TestOrderedWireIdentityAndMeasurement(t *testing.T) {
	tx := sample(t)
	raw := tx.Raw()
	if len(tx.Outputs()) != 2 || tx.Outputs()[0].Index() != 0 || tx.Outputs()[1].Index() != 1 || !bytes.Equal(tx.Outputs()[0].Script(), tx.Outputs()[1].Script()) {
		t.Fatal("repeated recipients changed")
	}
	decoded, e := Decode(raw, Limits{})
	if e != nil || decoded.ID() != tx.ID() || decoded.WitnessID() != WitnessTransactionID(tx.ID()) || !bytes.Equal(decoded.Raw(), raw) {
		t.Fatal("unsigned round trip", e)
	}
	if got := hex.EncodeToString(raw[5:37]); got != "3231302928272625242322212019181716151413121110090807060504030201" {
		t.Fatal("display/wire byte order", got)
	}
	if tx.Metrics().Weight() != 4*int64(len(raw)) || tx.PolicyWeight() != 4*int64(len(raw)) || tx.VerificationCost().Present {
		t.Fatal("measurement distinctions")
	}
	raw[0] = 255
	if tx.Raw()[0] != 2 {
		t.Fatal("mutable wire alias")
	}
	out := tx.Outputs()[0].Script()
	out[0] = 0
	if tx.Outputs()[0].Script()[0] != 0x52 {
		t.Fatal("mutable script alias")
	}
}
func TestWitnessAndExactReserialization(t *testing.T) {
	tx := sample(t)
	witness := [][][]byte{{{1, 2, 3}, {4, 5}}}
	raw, e := Serialize(tx, witness, MaxRawBytes)
	if e != nil {
		t.Fatal(e)
	}
	decoded, e := Decode(raw, Limits{})
	if e != nil || decoded.ID() != tx.ID() || decoded.WitnessID() == WitnessTransactionID(tx.ID()) {
		t.Fatal("witness identity", e)
	}
	if decoded.Metrics().Stripped() != int64(len(tx.Raw())) || decoded.Metrics().Weight() != 3*int64(len(tx.Raw()))+int64(len(raw)) || decoded.PolicyWeight() != 4*int64(len(raw)) {
		t.Fatal("conventional diagnostic vs full-byte policy")
	}
	stripped, e := Serialize(decoded, make([][][]byte, 1), MaxRawBytes)
	if e != nil || !bytes.Equal(stripped, tx.Raw()) {
		t.Fatal("witness stripping", e)
	}
	if _, e = Decode(append(raw, 0), Limits{}); e == nil {
		t.Fatal("trailing bytes accepted")
	}
}
func TestCompactCanonicalAndBounds(t *testing.T) {
	for _, n := range []uint64{0, 1, 252, 253, 254, 65535, 65536, 4294967295, 4294967296, ^uint64(0)} {
		t.Run(hex.EncodeToString(Compact(n)), func(t *testing.T) {
			r, _ := NewReader(Compact(n), 100)
			got, e := r.Compact(n)
			if e != nil || got != n || r.Remaining() != 0 {
				t.Fatal("roundtrip", e)
			}
			if n > 0 {
				r, _ = NewReader(Compact(n), 100)
				if _, e = r.Compact(n - 1); e == nil {
					t.Fatal("count bound")
				}
			}
		})
	}
	for _, raw := range [][]byte{{253, 1, 0}, {254, 255, 255, 0, 0}, {255, 255, 255, 255, 255, 0, 0, 0, 0}, {253}, {254, 1}, {255, 1}} {
		r, _ := NewReader(raw, 100)
		if _, e := r.Compact(^uint64(0)); e == nil {
			t.Fatal("noncanonical/truncated compact accepted")
		}
	}
}
func TestWireRejectsMalformedFinancialContainers(t *testing.T) {
	tx := sample(t)
	raw := tx.Raw()
	for i := 0; i < len(raw); i++ {
		if _, e := Decode(raw[:i], Limits{}); e == nil {
			t.Fatalf("accepted truncated length %d", i)
		}
	}
	duplicate := []Input{tx.Inputs()[0], tx.Inputs()[0]}
	if _, _, e := Encode(2, duplicate, tx.Outputs(), 0, nil, MaxRawBytes); !errors.Is(e, sdk.DUPLICATE_INPUT) {
		t.Fatal("duplicate input", e)
	}
	overflow := bytes.Clone(raw)
	binary.LittleEndian.PutUint64(overflow[47:55], uint64(amounts.MaxMoney)+1)
	if _, e := Decode(overflow, Limits{}); e == nil {
		t.Fatal("oversized amount")
	}
	if _, e := Decode(raw, Limits{MaximumBytes: len(raw) - 1}); e == nil {
		t.Fatal("bytes limit")
	}
	if _, e := Decode(raw, Limits{MaximumOutputs: 1}); e == nil {
		t.Fatal("output limit")
	}
	noncanonical := append(bytes.Clone(raw[:4]), 253, 1, 0)
	noncanonical = append(noncanonical, raw[5:]...)
	if _, e := Decode(noncanonical, Limits{}); e == nil {
		t.Fatal("nonminimal input count")
	}
	if _, e := Serialize(Transaction{}, nil, 100); e == nil {
		t.Fatal("zero transaction")
	}
}
func FuzzWireDecode(f *testing.F) {
	tx := sample(f)
	f.Add(tx.Raw())
	signed, _ := Serialize(tx, [][][]byte{{{1, 2, 3}}}, MaxRawBytes)
	f.Add(signed)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 65536 {
			return
		}
		tx, e := Decode(raw, Limits{MaximumBytes: 65536, MaximumInputs: 1000, MaximumOutputs: 1000})
		if e != nil {
			return
		}
		encoded, e := Serialize(tx, nil, 65536)
		if e != nil || !bytes.Equal(encoded, raw) {
			t.Fatal("accepted non-roundtrip transaction", e)
		}
	})
}
