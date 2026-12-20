// SPDX-License-Identifier: MIT
package addresses

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"strings"
	"testing"
)

func TestInvalidAddresses(t *testing.T) {
	n, _ := network.New(network.Regtest, network.Options{})
	a, _ := New(n, 2, make([]byte, 32))
	text := a.String()
	for _, s := range []string{"", strings.Repeat("x", 91), " " + text, text[:len(text)-1] + "!", text[:4] + strings.ToUpper(text[4:]), text[:len(text)-1] + "q"} {
		if _, e := Parse(s, n); e == nil {
			t.Fatal("invalid address accepted", s)
		}
	}
	for _, v := range []byte{0, 1, 4, 16, 255} {
		if _, e := New(n, v, make([]byte, 32)); e == nil {
			t.Fatal("unsupported witness", v)
		}
	}
	for _, size := range []int{0, 31, 33} {
		if _, e := New(n, 2, make([]byte, size)); e == nil {
			t.Fatal("program length", size)
		}
	}
	if (Address{}).Valid() || (Address{}).String() != "" {
		t.Fatal("zero address")
	}
	other, _ := network.New(network.Mainnet, network.Options{})
	if _, e := Parse(text, other); e == nil {
		t.Fatal("wrong HRP")
	}
	script, _ := NewScriptPubKey(a.ScriptPubKey())
	raw := script.Raw()
	raw[0] = 0
	if script.Kind() != StandardPQ {
		t.Fatal("script alias")
	}
	for _, raw := range [][]byte{{0x51, 32}, {0x51, 32, 0}, nil} {
		s, _ := NewScriptPubKey(raw)
		if _, e := s.Address(n); e == nil {
			t.Fatal("unsupported script")
		}
	}
}
func FuzzAddressRoundtrip(f *testing.F) {
	f.Add([]byte{0, 1, 2}, false)
	f.Add(make([]byte, 32), true)
	f.Fuzz(func(t *testing.T, program []byte, grouped bool) {
		if len(program) != 32 {
			return
		}
		n, _ := network.New(network.Regtest, network.Options{})
		version := byte(2)
		if grouped {
			version = 3
		}
		a, e := New(n, version, program)
		if e != nil {
			t.Fatal(e)
		}
		b, e := Parse(a.String(), n)
		if e != nil || !b.Equal(a) {
			t.Fatal("address roundtrip", e)
		}
	})
}
