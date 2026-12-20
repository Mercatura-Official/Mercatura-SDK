// SPDX-License-Identifier: MIT
package wire

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"os"
	"strconv"
	"testing"
)

func TestThreeLanguageWireVectors(t *testing.T) {
	raw, e := os.ReadFile("testdata/interop.json")
	if e != nil {
		t.Fatal(e)
	}
	var vectors struct {
		Wire []struct {
			ID, Raw, Txid, Wtxid, Version, Locktime, Serialized, Stripped, Weight, Effective string
			Inputs                                                                           []struct {
				Txid, Index, Sequence string
				Witness               []string
			}
			Outputs []struct{ Index, Units, Script string }
		}
	}
	if e = json.Unmarshal(raw, &vectors); e != nil {
		t.Fatal(e)
	}
	for _, v := range vectors.Wire {
		t.Run(v.ID, func(t *testing.T) {
			data, e := hex.DecodeString(v.Raw)
			if e != nil {
				t.Fatal(e)
			}
			tx, e := Decode(data, Limits{})
			if e != nil {
				t.Fatal(e)
			}
			if tx.ID().String() != v.Txid || tx.WitnessID().String() != v.Wtxid || strconv.FormatUint(uint64(tx.Version()), 10) != v.Version || strconv.FormatUint(uint64(tx.Locktime()), 10) != v.Locktime || strconv.FormatInt(tx.Metrics().Serialized(), 10) != v.Serialized || strconv.FormatInt(tx.Metrics().Stripped(), 10) != v.Stripped || strconv.FormatInt(tx.Metrics().Weight(), 10) != v.Weight || strconv.FormatInt(tx.Metrics().Effective(), 10) != v.Effective {
				t.Fatal("three-language wire semantics differ")
			}
			inputs := make([]Input, len(v.Inputs))
			for i, s := range v.Inputs {
				hash, e := id.ParseTransactionID(s.Txid)
				if e != nil {
					t.Fatal(e)
				}
				index, e := strconv.ParseUint(s.Index, 10, 32)
				if e != nil {
					t.Fatal(e)
				}
				sequence, e := strconv.ParseUint(s.Sequence, 10, 32)
				if e != nil {
					t.Fatal(e)
				}
				witness := make([][]byte, len(s.Witness))
				for n, part := range s.Witness {
					witness[n], e = hex.DecodeString(part)
					if e != nil {
						t.Fatal(e)
					}
				}
				inputs[i], e = NewInput(Outpoint{Transaction: hash, Index: uint32(index)}, uint32(sequence), nil, witness)
				if e != nil {
					t.Fatal(e)
				}
			}
			outputs := make([]Output, len(v.Outputs))
			for i, o := range v.Outputs {
				units, e := strconv.ParseInt(o.Units, 10, 64)
				if e != nil {
					t.Fatal(e)
				}
				amount, e := amounts.New(units)
				if e != nil {
					t.Fatal(e)
				}
				script, e := hex.DecodeString(o.Script)
				if e != nil {
					t.Fatal(e)
				}
				outputs[i], e = NewOutput(uint32(i), amount, script)
				if e != nil {
					t.Fatal(e)
				}
			}
			version, _ := strconv.ParseUint(v.Version, 10, 32)
			locktime, _ := strconv.ParseUint(v.Locktime, 10, 32)
			encoded, _, e := Encode(uint32(version), inputs, outputs, uint32(locktime), nil, MaxRawBytes)
			if e != nil || !bytes.Equal(encoded, data) {
				t.Fatal("independently constructed Go export differs from accepted Python/TypeScript", e)
			}
		})
	}
}
