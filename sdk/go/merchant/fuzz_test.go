// SPDX-License-Identifier: MIT
package merchant

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"strings"
	"testing"
)

func FuzzMerchantURIExactRoundtrip(f *testing.F) {
	profile, _ := network.New(network.Regtest, network.Options{})
	address, _ := addresses.New(profile, 2, make([]byte, 32))
	prefix := "mercatura:" + address.String()
	for _, input := range []string{prefix, prefix + "?amount=0.00", prefix + "?amount=9999999999999999.99", prefix + "?req-message=%E6%B3%A8%E6%96%87%20%F0%9F%98%80", prefix + "?label=A+B", prefix + "?label=%FF", prefix + "?amount=1&req-amount=2", prefix + "?message=" + strings.Repeat("a", 2049), ""} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input string) {
		request, e := ParsePaymentURI(input, profile)
		if e != nil {
			return
		}
		if len(request.Text()) > MaximumURIBytes || !request.Valid() {
			t.Fatal("accepted URI exceeded its immutable budget")
		}
		roundtrip, e := ParsePaymentURI(request.Text(), profile)
		if e != nil || roundtrip.Text() != request.Text() || roundtrip.Label() != request.Label() || roundtrip.Message() != request.Message() {
			t.Fatal("canonical URI changed its observable request", e)
		}
		a, present := request.Amount()
		b, presentAgain := roundtrip.Amount()
		if present != presentAgain || a.Units() != b.Units() {
			t.Fatal("exact amount or its absence changed")
		}
	})
}
