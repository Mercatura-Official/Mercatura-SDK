// SPDX-License-Identifier: MIT
package addresses_test

import (
	"context"
	"encoding/hex"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"strings"
	"testing"
)

func TestCoreAddressObservationDoesNotInventOwnership(t *testing.T) {
	for _, test := range []string{"recognized", "unrecognized", "mismatched_script", "missing_boolean"} {
		t.Run(test, func(t *testing.T) {
			profile, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
			address, _ := addresses.New(profile, 3, make([]byte, 32))
			_, rpc := rpctest.New(t, func(rpctest.Request) rpctest.Reply {
				result := map[string]any{"isvalid": test != "unrecognized", "scriptPubKey": hex.EncodeToString(address.ScriptPubKey()), "ismine": true}
				if test == "mismatched_script" {
					result["scriptPubKey"] = "5220" + strings.Repeat("ff", 32)
				}
				if test == "missing_boolean" {
					delete(result, "isvalid")
				}
				return rpctest.Reply{Result: result}
			})
			client, e := addresses.NewClient(rpc)
			if e != nil {
				t.Fatal(e)
			}
			observed, e := client.Validate(context.Background(), address)
			if test == "mismatched_script" || test == "missing_boolean" {
				if e == nil {
					t.Fatal("invalid response accepted")
				}
				return
			}
			if e != nil || !observed.SyntaxValid || observed.CoreValid != (test == "recognized") || observed.Owned != nil || observed.Spendable != nil {
				t.Fatal("recognition invented financial ownership", e)
			}
			other, _ := network.New(network.Mainnet, network.Options{})
			wrong, _ := addresses.New(other, 3, make([]byte, 32))
			if _, e = client.Validate(context.Background(), wrong); !errors.Is(e, sdk.NETWORK_MISMATCH) {
				t.Fatal("network mismatch", e)
			}
		})
	}
}
