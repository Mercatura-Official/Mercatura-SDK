// SPDX-License-Identifier: MIT
// Exchange planning only: no connection, key, wallet, reservation or spending.
package main

import (
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"os"
)

func run() error {
	profile, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		return e
	}
	identity, e := exchange.NewIdentity("example-owned-exchange", profile)
	if e != nil {
		return e
	}
	scope, e := exchange.NetworkScope(identity.Network())
	if e != nil {
		return e
	}
	policy, e := (exchange.ConfirmationPolicy{}).Record()
	if e != nil {
		return e
	}
	payout, e := amounts.New(1500)
	if e != nil {
		return e
	}
	fee, e := amounts.New(5)
	if e != nil {
		return e
	}
	members := []exchange.FeeMember{{OperationID: "same-destination-a", Amount: payout}, {OperationID: "same-destination-b", Amount: payout}, {OperationID: "same-destination-c", Amount: payout}}
	shares, e := exchange.AllocateNetworkFee(fee, members, "equal")
	if e != nil {
		return e
	}
	record := map[string]any{"network_scope": scope, "settlement_policy": policy, "ordered_recipient_obligations": 3, "same_destination_outputs_must_remain_distinct": true, "fee_shares_units": map[string]any{"a": shares[members[0].OperationID].Units(), "b": shares[members[1].OperationID].Units(), "c": shares[members[2].OperationID].Units()}, "financial_authorization": false}
	text, e := exchange.Canonical(record)
	if e != nil {
		return e
	}
	fmt.Println(text)
	fmt.Println("Regtest planning only. Eligible shared MercaWeave authorization may reduce bytes and fees; compare actual groups. Standard PQ remains available. Shared custody needs distribution, retirement and recovery planning.")
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "exchange planning failed")
		os.Exit(1)
	}
}
