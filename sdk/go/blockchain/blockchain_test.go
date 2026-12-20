// SPDX-License-Identifier: MIT
package blockchain

import (
	"context"
	"encoding/json"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"strings"
	"sync/atomic"
	"testing"
)

var tipText = strings.Repeat("12", 32)
var blockText = strings.Repeat("34", 32)

func chainFixture(t *testing.T, override func(rpctest.Request) (rpctest.Reply, bool)) (*Client, *rpc.Client) {
	t.Helper()
	_, root := rpctest.New(t, func(request rpctest.Request) rpctest.Reply {
		if override != nil {
			if reply, ok := override(request); ok {
				return reply
			}
		}
		switch request.Method {
		case "getbestblockhash":
			return rpctest.Reply{Result: tipText}
		case "getblockchaininfo":
			return rpctest.Reply{Result: map[string]any{"chain": "regtest", "bestblockhash": tipText, "blocks": 178, "headers": 178, "initialblockdownload": false, "pruned": false, "verificationprogress": json.Number("1"), "difficulty": json.Number("0.000000000000000123456789"), "chainwork": strings.Repeat("00", 31) + "ff"}}
		case "getblockheader":
			hash := request.Named["blockhash"].(string)
			h := 178
			if hash == blockText {
				h = 170
			}
			return rpctest.Reply{Result: map[string]any{"hash": hash, "height": h, "confirmations": 179 - h}}
		case "getblockhash":
			h := request.Named["height"].(json.Number)
			if h.String() == "170" {
				return rpctest.Reply{Result: blockText}
			}
			return rpctest.Reply{Result: tipText}
		case "getblockcount":
			return rpctest.Reply{Result: 178}
		case "getblock":
			return rpctest.Reply{Result: map[string]any{"hash": blockText, "height": 170, "confirmations": 9, "tx": []any{strings.Repeat("56", 32)}}}
		case "getmininginfo", "getmempoolinfo", "getdeploymentinfo":
			return rpctest.Reply{Result: map[string]any{"owned": true}}
		case "getpeerinfo":
			return rpctest.Reply{Result: []any{map[string]any{"id": 1}}}
		default:
			return rpctest.Reply{Code: -32601}
		}
	})
	client, e := New(root)
	if e != nil {
		t.Fatal(e)
	}
	return client, root
}
func TestSourceAwareBlockchainObservations(t *testing.T) {
	c, _ := chainFixture(t, nil)
	o, e := c.Observation(context.Background())
	if e != nil || !o.Synchronized() || o.Height != 178 || o.Difficulty.String() != "0.000000000000000123456789" {
		t.Fatal("exact chain observation", e)
	}
	if (ChainObservation{}).Synchronized() {
		t.Fatal("zero observation established readiness")
	}
	work, e := c.Chainwork(context.Background())
	if e != nil || work.Int64() != 255 {
		t.Fatal("chainwork", e)
	}
	work.SetInt64(0)
	again, _ := c.Chainwork(context.Background())
	if again.Int64() != 255 {
		t.Fatal("mutable chainwork alias")
	}
	state, _, e := c.HistoricalAvailability(context.Background(), 179)
	if e != nil || state != NotDownloaded {
		t.Fatal("future history availability", e)
	}
	hash, _ := id.ParseBlockHash(blockText)
	confirmation, e := c.Confirmations(context.Background(), hash)
	if e != nil || !confirmation.Active || confirmation.Confirmations != 9 || confirmation.Atomic || confirmation.Source != "core_rpc_multi_call_checked" {
		t.Fatal("confirmation anchor evidence", e)
	}
	block, e := c.Block(context.Background(), hash, 1)
	if e != nil || len(block.Transactions()) != 1 {
		t.Fatal("block", e)
	}
	block.Transactions()[0] = nil
	if block.Transactions()[0] == nil {
		t.Fatal("mutable transaction list alias")
	}
	if _, e = c.Block(context.Background(), hash, 0); e == nil {
		t.Fatal("decoded invalid verbosity")
	}
	for _, fn := range []func(context.Context) (map[string]any, error){c.Mining, c.Mempool, c.Activations} {
		if _, e := fn(context.Background()); e != nil {
			t.Fatal(e)
		}
	}
	if peers, e := c.Peers(context.Background()); e != nil || len(peers) != 1 {
		t.Fatal(e)
	}
}
func TestReorganizationInvalidatesMultiCallObservations(t *testing.T) {
	var calls atomic.Int32
	c, _ := chainFixture(t, func(request rpctest.Request) (rpctest.Reply, bool) {
		if request.Method == "getbestblockhash" && calls.Add(1) > 1 {
			return rpctest.Reply{Result: strings.Repeat("78", 32)}, true
		}
		return rpctest.Reply{}, false
	})
	hash, _ := id.ParseBlockHash(blockText)
	if _, e := c.Confirmations(context.Background(), hash); !errors.Is(e, sdk.REORGANIZATION_DETECTED) {
		t.Fatal("changed tip accepted", e)
	}
}
func TestBoundedHashIterationAndZeroClient(t *testing.T) {
	c, _ := chainFixture(t, nil)
	page, e := c.BlockHashes(context.Background(), 170, 172, 2)
	if e != nil || len(page) != 2 || page[0].Height != 170 || page[0].Hash.String() != blockText {
		t.Fatal("bounded checked iteration", e)
	}
	if _, e = c.BlockHashes(context.Background(), 0, 1001, 1000); e == nil {
		t.Fatal("iteration bound bypass")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = c.BlockHashes(ctx, 170, 172, 2); e == nil {
		t.Fatal("cancellation ignored")
	}
	var zero *Client
	if _, e = zero.Height(context.Background()); e == nil {
		t.Fatal("zero client")
	}
	if _, e = New(nil); e == nil {
		t.Fatal("nil constructor")
	}
}
func TestCoinbaseEligibilityAndUnknownUTXO(t *testing.T) {
	for _, test := range []struct {
		created, candidate int64
		expected           bool
	}{{100, 199, false}, {100, 200, true}, {100, 201, true}, {0, 99, false}, {0, 100, true}, {100, 99, false}} {
		got, e := CoinbaseMature(test.created, test.candidate)
		if e != nil || got != test.expected {
			t.Fatal("candidate consensus maturity", test, e)
		}
	}
	if id.Confirmations(100).WalletEligible(true) || !id.Confirmations(101).WalletEligible(true) {
		t.Fatal("normal wallet policy changed")
	}
	yes, no := true, false
	for _, test := range []struct {
		found    *bool
		spent    bool
		expected UTXOState
	}{{&yes, false, Unspent}, {&no, false, UnknownUTXO}, {&no, true, Spent}, {nil, false, UnknownUTXO}, {&yes, true, Inconsistent}} {
		if ObservationState(test.found, test.spent) != test.expected {
			t.Fatal("UTXO uncertainty")
		}
	}
	_, root := chainFixture(t, func(request rpctest.Request) (rpctest.Reply, bool) {
		if request.Method == "gettxout" {
			return rpctest.Reply{Result: nil}, true
		}
		return rpctest.Reply{}, false
	})
	utxo, e := NewUTXO(root)
	if e != nil {
		t.Fatal(e)
	}
	o, e := utxo.Lookup(context.Background(), id.Outpoint{}, true)
	if e != nil || o.State != UnknownUTXO || o.Amount != nil || o.Mature() != nil {
		t.Fatal("missing gettxout fabricated spent/funds", e)
	}
}
func TestUTXOSentinelRejectsIncompleteFinancialEnumeration(t *testing.T) {
	_, root := chainFixture(t, func(request rpctest.Request) (rpctest.Reply, bool) {
		switch request.Method {
		case "listlockunspent":
			return rpctest.Reply{Result: []any{}}, true
		case "listunspent":
			options := request.Parameters[4].(map[string]any)
			if options["maximumCount"].(json.Number).String() != "2" {
				t.Error("missing bounded sentinel request")
			}
			return rpctest.Reply{Result: []any{map[string]any{}, map[string]any{}}}, true
		}
		return rpctest.Reply{}, false
	})
	wallet, e := root.ForWallet("owned")
	if e != nil {
		t.Fatal(e)
	}
	defer wallet.Close()
	utxo, e := NewUTXO(wallet)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = utxo.WalletUnspent(context.Background(), UTXOOptions{MaximumOutputs: 1}); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("silent truncation of financial enumeration", e)
	}
}
