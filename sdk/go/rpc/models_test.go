// SPDX-License-Identifier: MIT
package rpc_test

import (
	"context"
	"encoding/json"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"strings"
	"testing"
)

func modelCases() []struct {
	name  string
	value map[string]any
	parse func(any) error
} {
	h := strings.Repeat("ab", 32)
	return []struct {
		name  string
		value map[string]any
		parse func(any) error
	}{
		{"chain", map[string]any{"chain": "regtest", "blocks": json.Number("178"), "headers": json.Number("179"), "bestblockhash": h, "initialblockdownload": true, "pruned": false}, func(v any) error { _, e := rpc.ParseChainInfo(v); return e }},
		{"network", map[string]any{"version": json.Number("10004"), "subversion": "owned", "protocolversion": json.Number("70016"), "networkactive": true, "connections": json.Number("1")}, func(v any) error { _, e := rpc.ParseNetworkInfo(v); return e }},
		{"header", map[string]any{"hash": h, "confirmations": json.Number("-1"), "height": json.Number("178")}, func(v any) error { _, e := rpc.ParseBlockHeader(v); return e }},
		{"utxo", map[string]any{"bestblock": h, "confirmations": json.Number("100"), "value": json.Number("9999999999999999.99"), "coinbase": true, "scriptPubKey": map[string]any{"hex": "5220" + strings.Repeat("00", 32)}}, func(v any) error { _, e := rpc.ParseUTXOInfo(v); return e }},
		{"wallet", map[string]any{"walletname": "owned", "walletversion": json.Number("1")}, func(v any) error { _, e := rpc.ParseWalletInfo(v); return e }},
		{"wallet_transaction", map[string]any{"txid": h, "amount": json.Number("-0.01"), "confirmations": json.Number("-2")}, func(v any) error { _, e := rpc.ParseWalletTransaction(v); return e }},
	}
}
func TestTypedModelsRequiredFieldsAndExactValues(t *testing.T) {
	for _, test := range modelCases() {
		t.Run(test.name, func(t *testing.T) {
			if e := test.parse(test.value); e != nil {
				t.Fatal(e)
			}
			for key := range test.value {
				t.Run("missing_"+key, func(t *testing.T) {
					copy := map[string]any{}
					for k, v := range test.value {
						if k != key {
							copy[k] = v
						}
					}
					if e := test.parse(copy); !errors.Is(e, sdk.MISSING_RESPONSE_FIELD) {
						t.Fatal("missing field identifier lost", key, e)
					}
				})
			}
			if e := test.parse([]any{}); !errors.Is(e, sdk.INVALID_RESPONSE_FIELD) {
				t.Fatal("wrong object type", e)
			}
		})
	}
}
func TestTypedModelsPreserveAbsenceAndAdditionalCopies(t *testing.T) {
	value := modelCases()[4].value
	value["opaque"] = map[string]any{"values": []any{json.Number("9007199254740993")}}
	wallet, e := rpc.ParseWalletInfo(value)
	if e != nil || wallet.Scanning().Present {
		t.Fatal("absent scanning became known", e)
	}
	extras := wallet.AdditionalFields()
	extras["opaque"].(map[string]any)["values"].([]any)[0] = nil
	if wallet.AdditionalFields()["opaque"].(map[string]any)["values"].([]any)[0] == nil {
		t.Fatal("mutable additional data alias")
	}
	value["scanning"] = nil
	if _, e = rpc.ParseWalletInfo(value); e == nil {
		t.Fatal("null scanning accepted")
	}
	value["scanning"] = false
	wallet, e = rpc.ParseWalletInfo(value)
	if e != nil || !wallet.Scanning().Present || wallet.Scanning().Value != false {
		t.Fatal("known false lost", e)
	}
	txValue := modelCases()[5].value
	tx, e := rpc.ParseWalletTransaction(txValue)
	if e != nil || tx.Amount.Units() != -1 || tx.Fee != nil || tx.Confirmations != -2 {
		t.Fatal("conflict/fee absence lost", e)
	}
	if known, e := rpc.ParseUTXOInfo(nil); e != nil || known != nil {
		t.Fatal("missing UTXO fabricated", e)
	}
}
func TestBoundedExactNonmonetaryNumbers(t *testing.T) {
	one, _ := rpc.NewExactNumber("1")
	for _, text := range []string{"1", "1.000", "10e-1", "1e0"} {
		n, e := rpc.NewExactNumber(text)
		if e != nil || n.Compare(one) != 0 {
			t.Fatal("exact comparison", e)
		}
		n.Rat().SetInt64(99)
		if n.Compare(one) != 0 {
			t.Fatal("mutable big integer alias")
		}
	}
	for _, text := range []string{"NaN", "Inf", "1e513", "1e-513", "01", "1."} {
		if _, e := rpc.NewExactNumber(text); e == nil {
			t.Fatal("noncanonical/unbounded number accepted")
		}
	}
}
func TestTypedErrorMappingAndZeroClient(t *testing.T) {
	_, client := rpctest.New(t, func(rpctest.Request) rpctest.Reply { return rpctest.Reply{Code: -32601} })
	typed, e := rpc.NewTyped(client)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = typed.NetworkInfo(context.Background()); !errors.Is(e, sdk.UNSUPPORTED_RPC_METHOD) {
		t.Fatal("Core unsupported code lost", e)
	}
	var zero *rpc.TypedClient
	if _, e = zero.ChainInfo(context.Background()); e == nil {
		t.Fatal("zero typed client")
	}
}
