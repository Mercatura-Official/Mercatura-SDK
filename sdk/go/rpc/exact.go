// SPDX-License-Identifier: MIT
package rpc

import (
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"math/big"
	"strconv"
	"strings"
)

// ExactNumber preserves bounded nonmonetary RPC decimals without binary floats.
// Its zero value is zero. Rat returns a copy; callers cannot mutate this value.
type ExactNumber struct{ token string }

func NewExactNumber(token string) (ExactNumber, error) {
	if len(token) > 256 || !numberPattern.MatchString(token) {
		return ExactNumber{}, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	if at := strings.IndexAny(token, "eE"); at >= 0 {
		exponent, e := strconv.ParseInt(token[at+1:], 10, 64)
		if e != nil || exponent < -512 || exponent > 512 {
			return ExactNumber{}, failure(sdk.RESOURCE_LIMIT_EXCEEDED, m.Ambiguous)
		}
	}
	return ExactNumber{token}, nil
}
func (n ExactNumber) String() string {
	if n.token == "" {
		return "0"
	}
	return n.token
}
func (n ExactNumber) Rat() *big.Rat                 { v, _ := new(big.Rat).SetString(n.String()); return v }
func (n ExactNumber) Sign() int                     { return n.Rat().Sign() }
func (n ExactNumber) Compare(other ExactNumber) int { return n.Rat().Cmp(other.Rat()) }
func (n ExactNumber) MarshalJSON() ([]byte, error)  { return []byte(n.String()), nil }
