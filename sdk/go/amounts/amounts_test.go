// SPDX-License-Identifier: MIT
package amounts

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

//go:embed testdata/monetary-v1.json
var monetaryVectors []byte

func token(r json.RawMessage) string {
	if len(r) > 0 && r[0] == '"' {
		var s string
		if e := json.Unmarshal(r, &s); e != nil {
			panic(e)
		}
		return s
	}
	return string(r)
}
func number(r json.RawMessage) int64 {
	n, e := strconv.ParseInt(token(r), 10, 64)
	if e != nil {
		panic(e)
	}
	return n
}
func row(r json.RawMessage) []json.RawMessage {
	var v []json.RawMessage
	if e := json.Unmarshal(r, &v); e != nil {
		panic(e)
	}
	return v
}
func vectorBalance(r []json.RawMessage) (Balance, error) {
	in := []InputAmount{}
	out := []Amount{}
	for i, v := range row(r[0]) {
		a, e := New(number(v))
		if e != nil {
			return Balance{}, e
		}
		in = append(in, InputAmount{fmt.Sprint(i), a})
	}
	for _, v := range row(r[1]) {
		a, e := New(number(v))
		if e != nil {
			return Balance{}, e
		}
		out = append(out, a)
	}
	return TransactionBalance(in, out)
}
func TestSharedMonetaryVectors(t *testing.T) {
	var data map[string]json.RawMessage
	if e := json.Unmarshal(monetaryVectors, &data); e != nil {
		t.Fatal(e)
	}
	categories := []string{"strict_amount_valid", "strict_amount_invalid", "signed_amount_valid", "signed_amount_invalid", "canonical_format", "rpc_payment_amount_valid", "rpc_payment_amount_invalid", "fee_calculation", "fee_calculation_invalid", "fee_rate_comparison", "effective_fee_size", "authorization_witness_size", "authorization_verification_cost", "transaction_balance_valid", "transaction_balance_invalid", "checked_addition_valid", "checked_addition_invalid", "checked_subtraction_valid", "checked_subtraction_invalid", "rpc_maxfeerate_valid", "rpc_maxfeerate_invalid", "rpc_wallet_fee_rate_valid", "rpc_wallet_fee_rate_invalid"}
	total := 0
	for _, category := range categories {
		vectors := row(data[category])
		for i, v := range vectors {
			total++
			t.Run(fmt.Sprintf("%s/%03d", category, i), func(t *testing.T) {
				var got, want string
				var err error
				invalid := strings.HasSuffix(category, "invalid")
				r := []json.RawMessage{}
				if len(v) > 0 && v[0] == '[' {
					r = row(v)
				}
				switch category {
				case "strict_amount_valid", "strict_amount_invalid":
					var a Amount
					if invalid {
						a, err = Parse(token(v))
					} else {
						a, err = Parse(token(r[0]))
						want = token(r[1])
					}
					got = strconv.FormatInt(a.Units(), 10)
				case "signed_amount_valid", "signed_amount_invalid":
					var a SignedAmount
					if invalid {
						a, err = ParseSigned(token(v))
					} else {
						a, err = ParseSigned(token(r[0]))
						want = token(r[1])
					}
					got = strconv.FormatInt(a.Units(), 10)
				case "canonical_format":
					var a SignedAmount
					a, err = NewSigned(number(r[0]))
					got = a.String()
					want = token(r[1])
				case "rpc_payment_amount_valid", "rpc_payment_amount_invalid":
					var a Amount
					if invalid {
						a, err = FromRPC(token(v))
					} else {
						a, err = FromRPC(token(r[0]))
						want = token(r[1])
					}
					got = strconv.FormatInt(a.Units(), 10)
				case "fee_calculation", "fee_calculation_invalid":
					var rate FeeRate
					rate, err = NewFeeRate(number(r[0]), number(r[1]))
					if err == nil {
						var fee Amount
						fee, err = rate.Fee(number(r[2]))
						got = strconv.FormatInt(fee.Units(), 10)
					}
					if !invalid {
						want = token(r[3])
					}
				case "fee_rate_comparison":
					a, e := NewFeeRate(number(r[0]), number(r[1]))
					if e != nil {
						t.Fatal(e)
					}
					b, e := NewFeeRate(number(r[2]), number(r[3]))
					if e != nil {
						t.Fatal(e)
					}
					var n int
					n, err = a.Compare(b)
					got = strconv.Itoa(n)
					want = token(r[4])
				case "effective_fee_size":
					var s FeeSize
					s, err = NewFeeSize(number(r[0]), 0, number(r[1]), number(r[2]))
					got = strconv.FormatInt(s.Effective(), 10)
					want = token(r[3])
				case "authorization_witness_size", "authorization_verification_cost":
					var n int64
					if category == "authorization_witness_size" {
						n, err = AuthorizationWitnessSize(number(r[0]), number(r[1]), number(r[2]))
					} else {
						n, err = AuthorizationCost(number(r[0]), number(r[1]), number(r[2]))
					}
					got = strconv.FormatInt(n, 10)
					want = token(r[3])
				case "transaction_balance_valid", "transaction_balance_invalid":
					var b Balance
					b, err = vectorBalance(r)
					got = strconv.FormatInt(b.Fee().Units(), 10)
					if !invalid {
						want = token(r[2])
					}
				case "checked_addition_valid", "checked_addition_invalid", "checked_subtraction_valid", "checked_subtraction_invalid":
					var a, b, result Amount
					a, err = New(number(r[0]))
					if err == nil {
						b, err = New(number(r[1]))
					}
					if err == nil {
						if strings.Contains(category, "addition") {
							result, err = a.Add(b)
						} else {
							result, err = a.Subtract(b)
						}
					}
					got = strconv.FormatInt(result.Units(), 10)
					if !invalid {
						want = token(r[2])
					}
				case "rpc_maxfeerate_valid", "rpc_maxfeerate_invalid", "rpc_wallet_fee_rate_valid", "rpc_wallet_fee_rate_invalid":
					var rate FeeRate
					text := token(v)
					if !invalid {
						text = token(r[0])
					}
					if strings.Contains(category, "maxfeerate") {
						rate, err = MaxFeeRateFromRPC(text)
					} else {
						rate, err = WalletFeeRateFromRPC(text)
					}
					if !invalid {
						n, e := RPCUnits(text, map[bool]uint8{true: 2, false: 3}[strings.Contains(category, "maxfeerate")], false)
						if e != nil {
							t.Fatal(e)
						}
						got = strconv.FormatInt(n, 10)
						want = token(r[1])
						_ = rate
					}
				default:
					t.Fatal("unhandled category")
				}
				if invalid {
					if err == nil {
						t.Fatal("invalid vector accepted")
					}
					return
				}
				if err != nil || got != want {
					t.Fatalf("got %q error %v, want %q", got, err, want)
				}
			})
		}
	}
	if total != 183 {
		t.Fatal("shared monetary vector count drift", total)
	}
}
func TestWideAccountingAndJSON(t *testing.T) {
	a, e := HistoricalTotal([]string{"999999999999999999", "999999999999999999"}, 2, 40)
	if e != nil || a.String() != "1999999999999999998" {
		t.Fatal(a, e)
	}
	a.BigInt().SetInt64(0)
	if a.String() != "1999999999999999998" {
		t.Fatal("mutable aggregate escaped")
	}
	for _, s := range []string{"\"01\"", "\"-0\"", "1", "1.0", "null", "\"1000000000000000000\""} {
		var a Amount
		if json.Unmarshal([]byte(s), &a) == nil {
			t.Fatal("noncanonical amount accepted", s)
		}
	}
	value, _ := New(MaxMoney)
	raw, _ := json.Marshal(value)
	if string(raw) != "\"999999999999999999\"" {
		t.Fatal(string(raw))
	}
	var copy Amount
	if json.Unmarshal(raw, &copy) != nil || copy != value {
		t.Fatal("JSON round trip")
	}
	if _, e = HistoricalTotal([]string{"1000"}, 1, 3); e == nil {
		t.Fatal("digit bound")
	}
}
func TestOverflowAndFinancialInvariants(t *testing.T) {
	maxAmount, _ := New(MaxMoney)
	if _, e := maxAmount.Multiply(MaxMoney); e == nil {
		t.Fatal("overflow")
	}
	negative, _ := NewSigned(-MaxMoney)
	if _, e := negative.Multiply(MaxMoney); e == nil {
		t.Fatal("signed overflow")
	}
	if _, e := negative.Add(negative); e == nil {
		t.Fatal("signed bound")
	}
	if _, e := TransactionBalance([]InputAmount{{"same", maxAmount}, {"same", maxAmount}}, []Amount{{}}); e == nil {
		t.Fatal("duplicate input")
	}
	if _, e := (FeeRate{}).Fee(1); e == nil {
		t.Fatal("zero rate accepted")
	}
	if (FeeLimits{}).Validate(Amount{}, 1) == nil {
		t.Fatal("implicit fee authority")
	}
	if _, e := AuthorizationCost(0, 0, 1); e == nil {
		t.Fatal("group without anchor")
	}
	rate, _ := NewFeeRate(1, 1000)
	limit, _ := NewFeeLimits(Amount{}, rate)
	one, _ := New(1)
	if limit.Validate(one, 1000) == nil {
		t.Fatal("absolute limit")
	}
}
func FuzzExactAmount(f *testing.F) {
	for _, s := range []string{"0.00", "9999999999999999.99", "-1", "1e2", "0.001"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		a, e := Parse(s)
		if e != nil {
			return
		}
		if a.Units() < 0 || a.Units() > MaxMoney {
			t.Fatal("range")
		}
		b, e := Parse(a.String())
		if e != nil || b != a {
			t.Fatal("canonical round trip")
		}
	})
}
