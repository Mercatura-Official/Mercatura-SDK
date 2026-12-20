// SPDX-License-Identifier: MIT
package wallet

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"testing"
)

func FuzzCanonicalPublicIdentity(f *testing.F) {
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		f.Fatal(e)
	}
	identity, e := NewIdentity("40000000-0000-4000-8000-000000000008", WatchOnly, profile, "")
	if e != nil {
		f.Fatal(e)
	}
	record, e := identity.Encode()
	if e != nil {
		f.Fatal(e)
	}
	f.Add(record)
	f.Add(`{"wallet_id":"invalid"}`)
	f.Fuzz(func(t *testing.T, record string) {
		if len(record) > 4096 {
			return
		}
		identity, e := DecodeIdentity(record)
		if e != nil {
			return
		}
		encoded, e := identity.Encode()
		if e != nil || encoded != record || !identity.Valid() {
			t.Fatal("invalid public identity roundtrip", e)
		}
	})
}
