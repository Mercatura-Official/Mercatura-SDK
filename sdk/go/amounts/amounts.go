// SPDX-License-Identifier: MIT
// Package amounts provides checked exact financial values. One MCA is 100 base
// units. No API accepts floating-point amounts. Amount's zero value is zero.
package amounts

import (
	"encoding/json"
	"fmt"
	sdkerrors "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

const maxCount int64 = 2147483647

var amountPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]{1,2})?$`)
var rpcPattern = regexp.MustCompile(`^(-?)(0|[1-9][0-9]*)(?:\.([0-9]+))?(?:[eE]([+-]?[0-9]+))?$`)

func rangeError() error { return failure.New(sdkerrors.AMOUNT_OUT_OF_RANGE) }
func checked(n int64, signed bool) error {
	low := int64(0)
	if signed {
		low = -MaxMoney
	}
	if n < low || n > MaxMoney {
		return rangeError()
	}
	return nil
}
func strict(text string, signed bool) (int64, error) {
	if len(text) > 20 {
		return 0, rangeError()
	}
	negative := strings.HasPrefix(text, "-")
	if negative {
		if !signed {
			return 0, rangeError()
		}
		text = text[1:]
	}
	if !amountPattern.MatchString(text) {
		return 0, failure.New(sdkerrors.INVALID_AMOUNT)
	}
	whole, fraction, _ := strings.Cut(text, ".")
	fraction += strings.Repeat("0", 2-len(fraction))
	w, e := strconv.ParseInt(whole, 10, 64)
	if e != nil || w > MaxMoney/100 {
		return 0, rangeError()
	}
	f, _ := strconv.ParseInt(fraction, 10, 64)
	n := w*100 + f
	if negative {
		n = -n
	}
	return n, checked(n, signed)
}

// RPCUnits decodes an exact JSON number token, including bounded exponents. It
// rejects fractional base units, NaN, infinity and binary floating-point inputs.
func RPCUnits(token string, decimals uint8, signed bool) (int64, error) {
	if len(token) > 256 || decimals > 3 {
		return 0, rangeError()
	}
	m := rpcPattern.FindStringSubmatch(token)
	if m == nil {
		return 0, failure.New(sdkerrors.INVALID_AMOUNT)
	}
	exp := new(big.Int)
	if m[4] != "" {
		if _, ok := exp.SetString(m[4], 10); !ok {
			return 0, rangeError()
		}
	}
	exp.Sub(exp, big.NewInt(int64(len(m[3]))))
	if !exp.IsInt64() || exp.Int64() < -512 || exp.Int64() > 512 {
		return 0, rangeError()
	}
	coefficient, ok := new(big.Int).SetString(m[2]+m[3], 10)
	if !ok {
		return 0, rangeError()
	}
	if m[1] == "-" {
		coefficient.Neg(coefficient)
	}
	scale := exp.Int64() + int64(decimals)
	power := new(big.Int).Exp(big.NewInt(10), big.NewInt(abs(scale)), nil)
	if scale >= 0 {
		coefficient.Mul(coefficient, power)
	} else {
		q, r := new(big.Int), new(big.Int)
		q.QuoRem(coefficient, power, r)
		if r.Sign() != 0 {
			return 0, failure.New(sdkerrors.PRECISION_LOSS)
		}
		coefficient = q
	}
	if !coefficient.IsInt64() {
		return 0, rangeError()
	}
	n := coefficient.Int64()
	return n, checked(n, signed)
}
func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
func format(n int64) string {
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	return fmt.Sprintf("%s%d.%02d", sign, n/100, n%100)
}
func multiply(a, b int64, signed bool) (int64, error) {
	if err := checked(b, signed); err != nil {
		return 0, err
	}
	n := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	if !n.IsInt64() {
		return 0, rangeError()
	}
	return n.Int64(), checked(n.Int64(), signed)
}

// Amount is an immutable nonnegative base-unit amount. Its zero value is zero.
type Amount struct{ units int64 }

// New constructs an individual amount from exact base units.
func New(units int64) (Amount, error) {
	if e := checked(units, false); e != nil {
		return Amount{}, e
	}
	return Amount{units}, nil
}

// Parse interprets canonical MCA text with at most two decimal places.
func Parse(text string) (Amount, error) {
	n, e := strict(text, false)
	if e != nil {
		return Amount{}, e
	}
	return New(n)
}

// FromRPC interprets an exact MCA JSON number token without floating point.
func FromRPC(token string) (Amount, error) {
	n, e := RPCUnits(token, 2, false)
	if e != nil {
		return Amount{}, e
	}
	return New(n)
}
func (a Amount) Units() int64   { return a.units }
func (a Amount) String() string { return format(a.units) }

// MarshalJSON emits a canonical base-unit decimal string, not an MCA number.
func (a Amount) MarshalJSON() ([]byte, error) { return json.Marshal(strconv.FormatInt(a.units, 10)) }
func (a *Amount) UnmarshalJSON(raw []byte) error {
	var text string
	if e := json.Unmarshal(raw, &text); e != nil {
		return failure.New(sdkerrors.INVALID_AMOUNT)
	}
	n, e := canonicalUnits(text, false)
	if e != nil {
		return e
	}
	v, e := New(n)
	if e == nil {
		*a = v
	}
	return e
}
func canonicalUnits(text string, signed bool) (int64, error) {
	if len(text) == 0 || len(text) > 20 {
		return 0, rangeError()
	}
	n, e := strconv.ParseInt(text, 10, 64)
	if e != nil || strconv.FormatInt(n, 10) != text {
		return 0, failure.New(sdkerrors.INVALID_AMOUNT)
	}
	return n, checked(n, signed)
}
func (a Amount) Add(b Amount) (Amount, error)      { return New(a.units + b.units) }
func (a Amount) Subtract(b Amount) (Amount, error) { return New(a.units - b.units) }
func (a Amount) Multiply(n int64) (Amount, error) {
	v, e := multiply(a.units, n, false)
	if e != nil {
		return Amount{}, e
	}
	return New(v)
}
func (a Amount) Compare(b Amount) int {
	if a.units < b.units {
		return -1
	}
	if a.units > b.units {
		return 1
	}
	return 0
}

// SignedAmount represents explicitly signed accounting changes, bounded by MaxMoney.
// It cannot be passed to APIs requiring a nonnegative payment Amount.
type SignedAmount struct{ units int64 }

func NewSigned(units int64) (SignedAmount, error) {
	if e := checked(units, true); e != nil {
		return SignedAmount{}, e
	}
	return SignedAmount{units}, nil
}
func ParseSigned(text string) (SignedAmount, error) {
	n, e := strict(text, true)
	if e != nil {
		return SignedAmount{}, e
	}
	return NewSigned(n)
}
func SignedFromRPC(token string) (SignedAmount, error) {
	n, e := RPCUnits(token, 2, true)
	if e != nil {
		return SignedAmount{}, e
	}
	return NewSigned(n)
}
func (a SignedAmount) Units() int64   { return a.units }
func (a SignedAmount) String() string { return format(a.units) }
func (a SignedAmount) MarshalJSON() ([]byte, error) {
	return json.Marshal(strconv.FormatInt(a.units, 10))
}
func (a *SignedAmount) UnmarshalJSON(raw []byte) error {
	var text string
	if e := json.Unmarshal(raw, &text); e != nil {
		return failure.New(sdkerrors.INVALID_AMOUNT)
	}
	n, e := canonicalUnits(text, true)
	if e != nil {
		return e
	}
	v, e := NewSigned(n)
	if e == nil {
		*a = v
	}
	return e
}
func (a SignedAmount) Add(b SignedAmount) (SignedAmount, error) { return NewSigned(a.units + b.units) }
func (a SignedAmount) Subtract(b SignedAmount) (SignedAmount, error) {
	return NewSigned(a.units - b.units)
}
func (a SignedAmount) Multiply(n int64) (SignedAmount, error) {
	v, e := multiply(a.units, n, true)
	if e != nil {
		return SignedAmount{}, e
	}
	return NewSigned(v)
}
func (a SignedAmount) Compare(b SignedAmount) int {
	if a.units < b.units {
		return -1
	}
	if a.units > b.units {
		return 1
	}
	return 0
}

// CheckedTotal bounds processing for one operation, retaining individual validity.
func CheckedTotal(values []Amount, limit int) (Amount, error) {
	if limit < 1 || limit > 100000 || len(values) > limit {
		return Amount{}, rangeError()
	}
	var total Amount
	for _, v := range values {
		var e error
		total, e = total.Add(v)
		if e != nil {
			return Amount{}, e
		}
	}
	return total, nil
}

// Aggregate is an immutable bounded historical aggregate that may exceed MaxMoney.
// Its zero value is zero; String and BigInt never expose mutable internal state.
type Aggregate struct{ decimal string }

func (a Aggregate) String() string {
	if a.decimal == "" {
		return "0"
	}
	return a.decimal
}
func (a Aggregate) BigInt() *big.Int             { n, _ := new(big.Int).SetString(a.String(), 10); return n }
func (a Aggregate) MarshalJSON() ([]byte, error) { return json.Marshal(a.String()) }

// HistoricalTotal bounds each batch and its exact digit size, not lifetime history.
func HistoricalTotal(values []string, maxEntries, maxDigits int) (Aggregate, error) {
	if maxEntries < 1 || maxEntries > 1000000 || maxDigits < 1 || maxDigits > 4096 || len(values) > maxEntries {
		return Aggregate{}, rangeError()
	}
	bound := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(maxDigits)), nil)
	total := new(big.Int)
	for _, text := range values {
		if len(text) > maxDigits+1 {
			return Aggregate{}, rangeError()
		}
		n, ok := new(big.Int).SetString(text, 10)
		if !ok || n.String() != text || new(big.Int).Abs(n).Cmp(bound) >= 0 {
			return Aggregate{}, rangeError()
		}
		total.Add(total, n)
		if new(big.Int).Abs(total).Cmp(bound) >= 0 {
			return Aggregate{}, rangeError()
		}
	}
	return Aggregate{total.String()}, nil
}
