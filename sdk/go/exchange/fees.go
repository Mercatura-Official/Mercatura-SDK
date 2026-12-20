// SPDX-License-Identifier: MIT
package exchange

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"math/big"
	"sort"
)

// FeePolicy separates exact recipient obligations, customer service charges and
// network fees. No policy deducts a fee from the approved recipient amount.
// Zero selects exchange-paid, proportional allocation with no service charge.
type FeePolicy struct {
	Payer, Allocation string
	FixedCharge       amounts.Amount
}

func (p FeePolicy) normalized() (FeePolicy, error) {
	if p.Payer == "" {
		p.Payer = "exchange"
	}
	if p.Allocation == "" {
		p.Allocation = "proportional"
	}
	if p.Payer != "exchange" && p.Payer != "customer" || p.Allocation != "equal" && p.Allocation != "proportional" {
		return p, invalid()
	}
	return p, nil
}
func (p FeePolicy) Record() (map[string]any, error) {
	p, e := p.normalized()
	if e != nil {
		return nil, e
	}
	return map[string]any{"payer": p.Payer, "allocation": p.Allocation, "fixed_charge_units": p.FixedCharge.Units(), "deduct_from_payout": false}, nil
}
func (p FeePolicy) CustomerDebitLimit(payout, maximumFee amounts.Amount) (amounts.Amount, error) {
	p, e := p.normalized()
	if e != nil {
		return amounts.Amount{}, e
	}
	n, e := payout.Add(p.FixedCharge)
	if e != nil {
		return amounts.Amount{}, e
	}
	if p.Payer == "customer" {
		return n.Add(maximumFee)
	}
	return n, nil
}
func approvedFeePolicy(approved map[string]any) (FeePolicy, error) {
	charge := int64(0)
	var e error
	if v, ok := approved["customer_charge"]; ok {
		charge, e = number(v)
		if e != nil {
			return FeePolicy{}, e
		}
	}
	amount, e := amounts.New(charge)
	if e != nil {
		return FeePolicy{}, e
	}
	v, exists := approved["fee_policy"]
	if !exists {
		return FeePolicy{FixedCharge: amount}.normalized()
	}
	m, ok := v.(map[string]any)
	if !ok || m["deduct_from_payout"] != false {
		return FeePolicy{}, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	fixed, e := number(m["fixed_charge_units"])
	if e != nil || fixed != charge {
		return FeePolicy{}, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	payer, ok := m["payer"].(string)
	if !ok {
		return FeePolicy{}, invalid()
	}
	method, ok := m["allocation"].(string)
	if !ok {
		return FeePolicy{}, invalid()
	}
	return (FeePolicy{Payer: payer, Allocation: method, FixedCharge: amount}).normalized()
}

// ProportionalAllocation uses exact largest remainders, with operation identity
// as the deterministic tie breaker. Every returned share is individually valid;
// bounded wide intermediates avoid overflow in amount * weight and weight sums.
func ProportionalAllocation(total amounts.Amount, weights map[string]amounts.Amount) (map[string]amounts.Amount, error) {
	if len(weights) < 1 || len(weights) > 1000 {
		return nil, invalid()
	}
	denominator := new(big.Int)
	keys := make([]string, 0, len(weights))
	for operation, weight := range weights {
		if identifiers(operation) != nil || weight.Units() == 0 {
			return nil, invalid()
		}
		keys = append(keys, operation)
		denominator.Add(denominator, big.NewInt(weight.Units()))
	}
	sort.Strings(keys)
	type fraction struct {
		id        string
		remainder *big.Int
	}
	fractions := make([]fraction, 0, len(keys))
	floors := map[string]int64{}
	sum := int64(0)
	for _, key := range keys {
		product := new(big.Int).Mul(big.NewInt(total.Units()), big.NewInt(weights[key].Units()))
		quotient, remainder := new(big.Int), new(big.Int)
		quotient.QuoRem(product, denominator, remainder)
		if !quotient.IsInt64() {
			return nil, invalid()
		}
		floors[key] = quotient.Int64()
		sum += quotient.Int64()
		fractions = append(fractions, fraction{key, remainder})
	}
	sort.Slice(fractions, func(i, j int) bool {
		c := fractions[i].remainder.Cmp(fractions[j].remainder)
		if c == 0 {
			return fractions[i].id < fractions[j].id
		}
		return c > 0
	})
	left := total.Units() - sum
	if left < 0 || left >= int64(len(fractions)) && left != 0 {
		return nil, invalid()
	}
	for i := int64(0); i < left; i++ {
		floors[fractions[i].id]++
	}
	out := map[string]amounts.Amount{}
	for _, key := range keys {
		v, e := amounts.New(floors[key])
		if e != nil {
			return nil, e
		}
		out[key] = v
	}
	return out, nil
}

type FeeMember struct {
	OperationID string
	Amount      amounts.Amount
}

func AllocateNetworkFee(total amounts.Amount, members []FeeMember, method string) (map[string]amounts.Amount, error) {
	if method != "equal" && method != "proportional" || len(members) < 1 || len(members) > 1000 {
		return nil, invalid()
	}
	weights := map[string]amounts.Amount{}
	one, _ := amounts.New(1)
	for _, member := range members {
		if _, exists := weights[member.OperationID]; exists {
			return nil, invalid()
		}
		weight := member.Amount
		if method == "equal" {
			weight = one
		}
		weights[member.OperationID] = weight
	}
	return ProportionalAllocation(total, weights)
}
