// SPDX-License-Identifier: MIT
package psbt

import (
	"bytes"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// This deliberately synthetic structural seed has no asserted native ownership
// or valid signature. The fuzzer qualifies bounded parsing/field roundtrips only.
func FuzzGroupedPSBTStructure(f *testing.F) {
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		f.Fatal(e)
	}
	foreign, e := id.ParseTransactionID(strings.Repeat("73", 32))
	if e != nil {
		f.Fatal(e)
	}
	input, e := wire.NewInput(id.Outpoint{Transaction: foreign}, 0xffffffff, nil, nil)
	if e != nil {
		f.Fatal(e)
	}
	address, e := addresses.New(profile, 3, bytes.Repeat([]byte{1}, 32))
	if e != nil {
		f.Fatal(e)
	}
	value, _ := amounts.New(100)
	recipient, _ := wire.NewRecipient(address, value)
	previous, e := wire.Unsigned(profile, []wire.Input{input}, []wire.Recipient{recipient}, 0)
	if e != nil {
		f.Fatal(e)
	}
	input, e = wire.NewInput(id.Outpoint{Transaction: previous.ID()}, 0xffffffff, nil, nil)
	if e != nil {
		f.Fatal(e)
	}
	value, _ = amounts.New(99)
	recipient, _ = wire.NewRecipient(address, value)
	transaction, e := wire.Unsigned(profile, []wire.Input{input}, []wire.Recipient{recipient}, 0)
	if e != nil {
		f.Fatal(e)
	}
	member, e := mercaweave.NewMember(0, bytes.Repeat([]byte{2}, 1952), bytes.Repeat([]byte{3}, 32))
	if e != nil {
		f.Fatal(e)
	}
	container, e := PrepareGrouped(transaction, []wire.Transaction{previous}, []mercaweave.Member{member}, [][]byte{nil})
	if e != nil {
		f.Fatal(e)
	}
	seed, e := container.Bytes()
	if e != nil {
		f.Fatal(e)
	}
	f.Add(seed)
	f.Add([]byte("psbt\xff"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		c, e := ParseBytes(data)
		if e != nil {
			return
		}
		if e = c.ValidateGrouped(); e != nil {
			return
		}
		encoded, e := c.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		roundtrip, e := ParseBytes(encoded)
		if e != nil {
			t.Fatal(e)
		}
		if e = roundtrip.ValidateGrouped(); e != nil {
			t.Fatal("accepted grouped metadata changed on roundtrip", e)
		}
		again, e := roundtrip.Bytes()
		if e != nil || !bytes.Equal(again, encoded) {
			t.Fatal("grouped PSBT canonical encoding unstable", e)
		}
	})
}
