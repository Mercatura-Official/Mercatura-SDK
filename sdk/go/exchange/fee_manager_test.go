// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/json"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"strings"
	"sync"
	"testing"
)

func TestFeeQuoteExactMinimumUnavailableEstimateAndExplicitBounds(t *testing.T) {
	var mu sync.Mutex
	estimated := false
	_, client := rpctest.New(t, func(request rpctest.Request) rpctest.Reply {
		mu.Lock()
		defer mu.Unlock()
		switch request.Method {
		case "getbestblockhash":
			return rpctest.Reply{Result: strings.Repeat("1", 64)}
		case "getnetworkinfo":
			return rpctest.Reply{Result: map[string]any{"relayfee": json.Number("0.01")}}
		case "getmempoolinfo":
			return rpctest.Reply{Result: map[string]any{"mempoolminfee": json.Number("0.02")}}
		case "estimatesmartfee":
			if estimated {
				return rpctest.Reply{Result: map[string]any{"feerate": json.Number("0.03")}}
			}
			return rpctest.Reply{Result: map[string]any{"errors": []any{"no estimate"}}}
		default:
			return rpctest.Reply{Code: -32601}
		}
	})
	manager, e := NewFeeManager(client)
	if e != nil {
		t.Fatal(e)
	}
	maximum, _ := amounts.New(10)
	maximumRate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(maximum, maximumRate)
	quote, e := manager.Quote(context.Background(), 1000, 0, QuoteOptions{Limits: limits})
	if e != nil || quote.Available || quote.NetworkFee != nil || quote.Rate != nil {
		t.Fatal("unavailable estimate silently gained fallback", e)
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	if _, e = manager.Quote(context.Background(), 1000, 0, QuoteOptions{Limits: limits, Rate: &rate}); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal("explicit below-minimum rate accepted", e)
	}
	mu.Lock()
	estimated = true
	mu.Unlock()
	quote, e = manager.Quote(context.Background(), 1000, 0, QuoteOptions{Limits: limits})
	if e != nil || !quote.Available || quote.NetworkFee == nil || quote.NetworkFee.Units() != 3 || quote.MinimumRelayRate.Numerator() != 1 || quote.MinimumRelayRate.Denominator() != 500 {
		t.Fatal("exact quote wrong", e)
	}
}
func TestStructuralMixedAuthorizationMeasurementRequiresExistingAnchor(t *testing.T) {
	f := exchangeControllers(t)
	inputs := []transactions.Input{}
	candidates := []InputCandidate{}
	amount, _ := amounts.New(100)
	for index := range 4 {
		hash, e := transactions.ParseTransactionID(strings.Repeat(string(rune('1'+index)), 64))
		if e != nil {
			t.Fatal(e)
		}
		input, e := transactions.NewInput(transactions.Outpoint{Transaction: hash, Index: 0}, ^uint32(0), nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		inputs = append(inputs, input)
		script := "5220" + strings.Repeat("0", 64)
		if index == 1 || index == 2 {
			script = "5320" + strings.Repeat("0", 64)
		}
		candidates = append(candidates, InputCandidate{TxID: hash.String(), Amount: amount, Script: script})
	}
	recipient, e := transactions.NewRecipient(f.anchor, amount)
	if e != nil {
		t.Fatal(e)
	}
	draft, e := transactions.Unsigned(f.exchange.Identity().Network(), inputs, []transactions.Recipient{recipient}, 0)
	if e != nil {
		t.Fatal(e)
	}
	witnesses := [][][]byte{{make([]byte, 3309), make([]byte, 1952)}, {make([]byte, 3309), make([]byte, 1952), make([]byte, 32)}, {make([]byte, 32), {1, 0, 0, 0}}, {make([]byte, 3309), make([]byte, 1952)}}
	raw, e := transactions.Serialize(draft, witnesses, 400000)
	if e != nil {
		t.Fatal(e)
	}
	transaction, e := transactions.Decode(raw, transactions.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	measured, e := MeasureAuthorization(transaction, candidates)
	if e != nil || measured.PQInputs != 2 || measured.MercaWeaveInputs != 2 || measured.AuthorizationGroups != 1 || measured.Signatures != 3 || measured.VerificationCost != 14 {
		t.Fatal(measured, e)
	}
	witnesses[2][1] = []byte{3, 0, 0, 0}
	raw, e = transactions.Serialize(draft, witnesses, 400000)
	if e != nil {
		t.Fatal(e)
	}
	transaction, e = transactions.Decode(raw, transactions.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = MeasureAuthorization(transaction, candidates); !errors.Is(e, sdk.INVALID_TRANSACTION_BALANCE) {
		t.Fatal("forward/non-anchor reference counted as authorization", e)
	}
}
