// SPDX-License-Identifier: MIT
package exchange

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"testing"
)

func FuzzCanonicalExchangeRoundtrip(f *testing.F) {
	for _, value := range []string{`{"units":9007199254740993}`, `[null,true,-9223372036854775808,"\ud83d\ude00"]`, `{"units":1.1}`, `{}`} {
		f.Add([]byte(value))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 4096 {
			return
		}
		value, e := (rpc.Codec{ResponseLimit: 4096, DepthLimit: 17, NumericLimit: 20}).Decode(raw)
		if e != nil {
			return
		}
		text, e := Canonical(value)
		if e != nil {
			return
		}
		parsed, e := decoded(text)
		if e != nil {
			t.Fatal("canonical record failed validation", e)
		}
		again, e := Canonical(parsed)
		if e != nil || again != text {
			t.Fatal("canonical record changed", e)
		}
	})
}
