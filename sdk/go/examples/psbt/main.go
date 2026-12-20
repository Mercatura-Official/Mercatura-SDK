// SPDX-License-Identifier: MIT
// Synthetic unsigned public PSBT; no wallet, native key, signing or submission.
package main

import (
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"os"
	"strings"
)

func run() error {
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		return e
	}
	a, e := addresses.New(profile, 2, make([]byte, 32))
	if e != nil {
		return e
	}
	value, e := amounts.Parse("1.00")
	if e != nil {
		return e
	}
	point, e := id.ParseOutpoint(strings.Repeat("1", 64) + ":0")
	if e != nil {
		return e
	}
	input, e := transactions.NewInput(point, ^uint32(0), nil, nil)
	if e != nil {
		return e
	}
	recipient, e := transactions.NewRecipient(a, value)
	if e != nil {
		return e
	}
	tx, e := transactions.Unsigned(profile, []transactions.Input{input}, []transactions.Recipient{recipient, recipient}, 0)
	if e != nil {
		return e
	}
	portable, e := psbt.New([]psbt.Entry{{Key: []byte{0}, Value: tx.Raw()}}, [][]psbt.Entry{{}}, [][]psbt.Entry{{}, {}})
	if e != nil {
		return e
	}
	text, e := portable.Encoded()
	if e != nil {
		return e
	}
	parsed, e := psbt.Parse(text)
	if e != nil || parsed.Unsigned().ID() != tx.ID() {
		return fmt.Errorf("public portable round trip failed: %w", e)
	}
	if len(parsed.Unsigned().Outputs()) != 2 {
		return fmt.Errorf("repeated recipients merged")
	}
	fmt.Println("PASS unsigned PSBT round trip; ordered_repeated_outputs=2; signing_authorization=false")
	fmt.Println("Real signing requires verified previous outputs and explicit authority. Eligible MercaWeave shared groups may save bytes/fees/congestion; plan shared custody, distribution, retirement and recovery. Standard PQ is the separate-authorization alternative.")
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
