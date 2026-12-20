// SPDX-License-Identifier: MIT
package rpc

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"math/big"
	"strings"
	"testing"
)

//go:embed testdata/transport.json
var transportVectors []byte

func TestSharedResponseAndNumericVectors(t *testing.T) {
	var vectors struct {
		Categories struct {
			Valid, Invalid []struct{ ID, Body string }
			Numeric        []struct{ Token, Expected string }
		}
	}
	var raw map[string]json.RawMessage
	var root struct {
		Categories map[string]json.RawMessage `json:"categories"`
	}
	if e := json.Unmarshal(transportVectors, &root); e != nil {
		t.Fatal(e)
	}
	raw = root.Categories
	if e := json.Unmarshal(raw["response_valid"], &vectors.Categories.Valid); e != nil {
		t.Fatal(e)
	}
	if e := json.Unmarshal(raw["response_invalid"], &vectors.Categories.Invalid); e != nil {
		t.Fatal(e)
	}
	if e := json.Unmarshal(raw["numeric_precision"], &vectors.Categories.Numeric); e != nil {
		t.Fatal(e)
	}
	for name, cases := range map[string][]struct{ ID, Body string }{"valid": vectors.Categories.Valid, "invalid": vectors.Categories.Invalid} {
		for i, v := range cases {
			t.Run(fmt.Sprintf("%s/%02d", name, i), func(t *testing.T) {
				_, e := (Codec{}).DecodeResponse([]byte(v.Body), v.ID)
				if (e == nil) != (name == "valid") {
					t.Fatal("envelope parity", e, v.Body)
				}
			})
		}
	}
	for i, v := range vectors.Categories.Numeric {
		t.Run(fmt.Sprintf("number/%02d", i), func(t *testing.T) {
			value, e := (Codec{}).Decode([]byte(v.Token))
			if e != nil {
				t.Fatal(e)
			}
			n, ok := value.(json.Number)
			actual, aok := new(big.Rat).SetString(n.String())
			expected, eok := new(big.Rat).SetString(v.Expected)
			if !ok || n.String() != v.Token || !aok || !eok || actual.Cmp(expected) != 0 {
				t.Fatal("lost exact numeric token", value)
			}
		})
	}
}
func TestStrictCodecBoundaries(t *testing.T) {
	for _, raw := range []string{`{"a":1,"\u0061":2}`, `{"n":NaN}`, `1 2`, `"\ud800"`, `"\udc00"`, `"\ud800\u0000"`, string([]byte{'"', 255, '"'}), strings.Repeat("[", 65) + strings.Repeat("]", 65), strings.Repeat("9", 257)} {
		if _, e := (Codec{}).Decode([]byte(raw)); e == nil {
			t.Fatal("unsafe JSON", raw)
		}
	}
	if _, e := (Codec{}).Decode([]byte(`"\ud83d\ude00"`)); e != nil {
		t.Fatal("valid UTF16 pair rejected", e)
	}
	for _, value := range []any{float64(1), float32(1), json.Number("NaN"), json.Number("01"), struct{ N float64 }{1}, map[int]string{1: "bad"}} {
		if _, e := (Codec{}).Encode(value); e == nil {
			t.Fatal("unsafe encode type")
		}
	}
	a, _ := amounts.New(amounts.MaxMoney)
	raw, e := (Codec{}).Encode([]any{a, json.Number("18446744073709551615")})
	if e != nil || string(raw) != "[9999999999999999.99,18446744073709551615]" {
		t.Fatal("exact money encode", string(raw), e)
	}
	var nested any = []any{}
	for range 64 {
		nested = []any{nested}
	}
	if _, e := (Codec{}).Encode(nested); e == nil {
		t.Fatal("excess encode nesting")
	}
	if _, e := (Codec{RequestLimit: 4}).Encode("abcdef"); e == nil {
		t.Fatal("request limit")
	}
	if _, e := (Codec{ResponseLimit: 2}).Decode([]byte("null")); e == nil {
		t.Fatal("response limit")
	}
	if (Response{}).Successful() {
		t.Fatal("zero response successful")
	}
	params := map[string]any{"nested": []any{json.Number("100")}}
	raw, e = (Codec{}).Encode(requestObject(Request{"help", params}, "safe-id"))
	if e != nil || !bytes.Contains(raw, []byte("100")) {
		t.Fatal(e)
	}
}
func TestBatchCorrelationAndUnknownFields(t *testing.T) {
	c := Codec{}
	for name, body := range map[string]string{"valid": `[{"jsonrpc":"2.0","id":"b","result":null},{"jsonrpc":"2.0","id":"a","result":1,"future":{"x":2}}]`, "missing": `[{"jsonrpc":"2.0","id":"a","result":1}]`, "duplicate": `[{"jsonrpc":"2.0","id":"a","result":1},{"jsonrpc":"2.0","id":"a","result":2}]`, "unknown": `[{"jsonrpc":"2.0","id":"z","result":1}]`} {
		t.Run(name, func(t *testing.T) {
			r, e := c.batch([]byte(body), []string{"a", "b"})
			if name != "valid" {
				if e == nil {
					t.Fatal("invalid batch accepted")
				}
				return
			}
			if e != nil || r[0].ID() != "a" || r[1].ID() != "b" || r[1].Result() != nil || !r[1].Successful() {
				t.Fatal("order/null", e)
			}
			additional := r[0].AdditionalFields()
			additional["future"].(map[string]any)["x"] = nil
			if r[0].AdditionalFields()["future"].(map[string]any)["x"] == nil {
				t.Fatal("mutable additional fields")
			}
		})
	}
	r, e := c.DecodeResponse([]byte(`{"jsonrpc":"2.0","id":"x","error":{"code":-5,"message":"SECRET","data":{"password":"SECRET"}}}`), "x")
	if e != nil || r.Successful() || r.Error() == nil || !r.ErrorDataPresent() || r.ErrorData() != "[REDACTED]" || strings.Contains(fmt.Sprint(r), "SECRET") {
		t.Fatal("error redaction", e)
	}
}
func TestSharedWalletRouting(t *testing.T) {
	var root struct {
		Categories map[string]json.RawMessage `json:"categories"`
	}
	_ = json.Unmarshal(transportVectors, &root)
	var cases []struct {
		Wallet   any    `json:"wallet"`
		Expected string `json:"expected"`
		Valid    *bool  `json:"valid"`
	}
	_ = json.Unmarshal(root.Categories["wallet_routing"], &cases)
	n, _ := network.New(network.Regtest, network.Options{})
	endpoint, _ := NewEndpoint(n, EndpointOptions{})
	for i, v := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			wallet, ok := v.Wallet.(string)
			if !ok {
				return
			}
			scoped, e := endpoint.ForWallet(wallet)
			valid := v.Expected != ""
			if !valid {
				if e == nil {
					t.Fatal("invalid wallet accepted")
				}
				return
			}
			if e != nil || scoped.Path() != v.Expected {
				t.Fatal("wallet route", scoped.Path(), v.Expected, e)
			}
		})
	}
}
func FuzzCodecNoPanic(f *testing.F) {
	for _, s := range []string{`{"jsonrpc":"2.0","id":"a","result":18446744073709551615}`, `{"a":1,"a":2}`, `"\ud800"`, `[1e-20]`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > 1<<16 {
			return
		}
		codec := Codec{ResponseLimit: 1 << 16}
		v, e := codec.Decode([]byte(text))
		if e != nil {
			return
		}
		raw, e := codec.Encode(v)
		if e != nil {
			t.Fatal("valid exact JSON could not encode", e)
		}
		if _, e = codec.Decode(raw); e != nil {
			t.Fatal("encode/decode mismatch", e)
		}
	})
}
