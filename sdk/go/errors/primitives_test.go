// SPDX-License-Identifier: MIT
package errors_test

import (
	std "errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"testing"
)

func TestPrimitiveStructuredFailures(t *testing.T) {
	_, money := amounts.Parse("0.001")
	_, profile := network.New(network.Name("unknown"), network.Options{})
	n, _ := network.New(network.Regtest, network.Options{})
	_, address := addresses.Parse("bad", n)
	_, outpoint := transactions.ParseOutpoint("bad")
	for _, err := range []error{money, profile, address, outpoint} {
		var typed *sdk.Error
		if !std.As(err, &typed) || typed.Outcome() != m.NotSubmitted || typed.Retryable() {
			t.Fatal("unstructured primitive failure", err)
		}
	}
}
