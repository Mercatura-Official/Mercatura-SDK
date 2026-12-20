// SPDX-License-Identifier: MIT
package rpc_test

import (
	"context"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"os"
	"strconv"
	"testing"
	"time"
)

// Fixture lifecycle is maintainer-controlled. This test never starts a node,
// issues addresses, signs, mines or submits transactions.
func TestOwnedCoreRPC(t *testing.T) {
	path := os.Getenv("SDK10_LIVE_CONFIG")
	if path == "" {
		t.Skip("owned Core fixture qualification runs separately with SDK10_LIVE_CONFIG")
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var cfg struct {
		Owner  string `json:"owner"`
		Port   uint16 `json:"port"`
		Cookie string `json:"cookie"`
		Wallet string `json:"wallet"`
		Height int64  `json:"height"`
		Tip    string `json:"tip"`
	}
	if e = json.Unmarshal(raw, &cfg); e != nil || cfg.Owner != "SDK10_OWNED_READ_ONLY" || cfg.Port < 1024 || cfg.Cookie == "" || cfg.Wallet != "sdk8-merchant-rpc" || cfg.Height < 178 {
		t.Fatal("owned fixture configuration rejected")
	}
	params, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		t.Fatal(e)
	}
	endpoint, e := rpc.NewEndpoint(params, rpc.EndpointOptions{Port: cfg.Port})
	if e != nil {
		t.Fatal(e)
	}
	credentials, e := rpc.NewCookieCredentials(cfg.Cookie)
	if e != nil {
		t.Fatal(e)
	}
	client, e := rpc.New(endpoint, credentials, rpc.Config{Timeout: 15 * time.Second, DisableRetries: true, RequiredMethods: []string{"getblockcount", "getblockchaininfo", "getblockhash", "getwalletinfo"}})
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	ctx := context.Background()
	t.Run("chain_and_physical_identity", func(t *testing.T) {
		value, e := client.Call(ctx, "getblockcount", nil)
		if e != nil || value.(json.Number).String() != strconv.FormatInt(cfg.Height, 10) {
			t.Fatal("owned chain height", e)
		}
		value, e = client.Call(ctx, "getbestblockhash", nil)
		if e != nil || value != cfg.Tip || client.Compatibility() != rpc.CompatibilityReferenceMatch || !client.Synchronized() || client.FinanciallyReady() {
			t.Fatal("owned identity/readiness", e)
		}
	})
	t.Run("wallet_and_exact_balance", func(t *testing.T) {
		wallet, e := client.ForWallet(cfg.Wallet)
		if e != nil {
			t.Fatal(e)
		}
		defer wallet.Close()
		value, e := wallet.Call(ctx, "getwalletinfo", nil)
		if e != nil || value.(map[string]any)["accounting_complete"] != true {
			t.Fatal("authoritative wallet accounting", e)
		}
		value, e = wallet.Call(ctx, "getbalance", nil)
		if e != nil {
			t.Fatal(e)
		}
		number, ok := value.(json.Number)
		if !ok {
			t.Fatal("balance lost exact token")
		}
		if _, e = amounts.FromRPC(number.String()); e != nil {
			t.Fatal("exact live balance", e)
		}
		if _, e = wallet.Call(ctx, "getnewaddress", nil); e == nil {
			t.Fatal("raw issuance bypass")
		}
	})
	t.Run("batch_and_runtime_capability", func(t *testing.T) {
		responses, e := client.Batch(ctx, []rpc.Request{{Method: "getblockcount"}, {Method: "getbestblockhash"}})
		if e != nil || len(responses) != 2 || responses[0].Result().(json.Number).String() != strconv.FormatInt(cfg.Height, 10) || responses[1].Result() != cfg.Tip {
			t.Fatal("live batch correlation", e)
		}
		available, e := client.Capability(ctx, "getblockcount")
		if e != nil || available != rpc.CapabilityAvailable {
			t.Fatal("runtime capability", e)
		}
		missing, e := client.Capability(ctx, "getzmqnotifications")
		if e != nil || missing != rpc.CapabilityUnavailable {
			t.Fatal("optional ZMQ disabled restriction", e)
		}
	})
	t.Run("fresh_socket_reverification", func(t *testing.T) {
		other, e := rpc.New(endpoint, credentials, rpc.Config{DisableRetries: true})
		if e != nil {
			t.Fatal(e)
		}
		defer other.Close()
		if _, e = other.Call(ctx, "getblockcount", nil); e != nil || other.State() != rpc.Ready {
			t.Fatal("fresh physical connection", e)
		}
	})
}
