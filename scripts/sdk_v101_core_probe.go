// SPDX-License-Identifier: MIT
// Read-only consumer of the local final-release regtest harness.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"os"
	"time"
)

func check(ok bool, err error) {
	if err != nil {
		panic(err)
	}
	if !ok {
		panic("Core release probe assertion failed")
	}
}
func main() {
	var cfg struct {
		Port                uint16
		Cookie, Wallet, Raw string
		Height              int64
		Private             bool
	}
	raw, err := os.ReadFile(os.Args[1])
	check(true, err)
	check(true, json.Unmarshal(raw, &cfg))
	n, err := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	check(true, err)
	endpoint, err := rpc.NewEndpoint(n, rpc.EndpointOptions{Port: cfg.Port})
	check(true, err)
	credentials, err := rpc.NewCookieCredentials(cfg.Cookie)
	check(true, err)
	c, err := rpc.New(endpoint, credentials, rpc.Config{Timeout: 15 * time.Second, DisableRetries: true})
	check(true, err)
	defer c.Close()
	ctx := context.Background()
	typed, err := rpc.NewTyped(c)
	check(true, err)
	info, err := typed.NetworkInfo(ctx)
	check(info.Version == 10005, err)
	height, err := c.Call(ctx, "getblockcount", nil)
	check(height == json.Number(fmt.Sprint(cfg.Height)), err)
	_, err = c.Capability(ctx, "getprivatebroadcastinfo")
	check(true, err)
	decoded, err := c.Call(ctx, "decoderawtransaction", []any{cfg.Raw})
	check(true, err)
	outputs := decoded.(map[string]any)["vout"].([]any)
	first := outputs[0].(map[string]any)
	second := outputs[1].(map[string]any)
	check(first["value"].(json.Number).String() == "1.00", nil)
	check(first["scriptPubKey"].(map[string]any)["hex"] == second["scriptPubKey"].(map[string]any)["hex"], nil)
	w, err := c.ForWallet(cfg.Wallet)
	check(true, err)
	defer w.Close()
	wi, err := w.Call(ctx, "getwalletinfo", nil)
	check(true, err)
	check(wi.(map[string]any)["accounting_complete"] == true, nil)
	rows, err := w.Call(ctx, "listtransactions", []any{"*", 3, 0})
	check(true, err)
	check(len(rows.([]any)) == 3, nil)
	limit := int64(1)
	page, err := typed.PrivateBroadcastInfo(ctx, rpc.PrivateBroadcastOptions{Limit: &limit})
	check(true, err)
	if cfg.Private {
		check(len(page.Transactions) == 1 && page.NextCursor != "", nil)
		next, err := typed.PrivateBroadcastInfo(ctx, rpc.PrivateBroadcastOptions{Limit: &limit, Cursor: page.NextCursor})
		check(true, err)
		check(len(next.Transactions) == 1 && next.NextCursor == "" && next.Transactions[0].TxID != page.Transactions[0].TxID, nil)
	} else {
		check(len(page.Transactions) == 0, nil)
	}
	fmt.Println("PASS final Core RPC discovery, exact amounts, repeated outputs, wallet history, private pages")
}
