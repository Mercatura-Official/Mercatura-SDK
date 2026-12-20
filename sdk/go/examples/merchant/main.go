// SPDX-License-Identifier: MIT
// This regtest-only public metadata example owns no wallet and spends no funds.
package main

import (
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/merchant"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"os"
)

func run() error {
	profile, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		return e
	}
	value, e := amounts.Parse("1.25")
	if e != nil {
		return e
	}
	// Public sample programs are not issued receiving addresses. Real merchants
	// obtain permanent ownership through the explicitly authorized issuer APIs.
	for _, version := range []byte{2, 3} {
		program := make([]byte, 32)
		program[0] = version
		destination, e := addresses.New(profile, version, program)
		if e != nil {
			return e
		}
		request, e := merchant.NewPaymentURI(destination, &value, "Regtest sample", "Standard PQ or eligible MercaWeave groups", []string{"amount"})
		if e != nil {
			return e
		}
		parsed, e := merchant.ParsePaymentURI(request.Text(), profile)
		if e != nil {
			return e
		}
		qr, e := parsed.QRPayload()
		if e != nil {
			return e
		}
		fmt.Printf("witness_version=%d request=%s qr_bytes=%d\n", version, parsed.Text(), len(qr.Data()))
	}
	policy, e := (merchant.InvoicePolicy{}).SettlementPolicy()
	if e != nil {
		return e
	}
	fmt.Printf("merchant_confirmations=%d financial_authorization=false\n", policy.Confirmations)
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
