// SPDX-License-Identifier: MIT
package exchange

import (
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"math"
)

// DepositObservation is explicit chain evidence. Nil confirmations or active-chain
// membership mean unknown, never a failed transaction or reusable payment identity.
type DepositObservation struct {
	Status        string
	Confirmations *int64
	ActiveChain   *bool
	BlockHash     string
	Conflicts     []string
	ReplacedBy    string
}

func (o DepositObservation) record() (map[string]any, error) {
	switch o.Status {
	case "UNKNOWN", "UNCONFIRMED", "CONFIRMED", "CONFLICTED", "REPLACED", "ORPHANED":
	default:
		return nil, invalid()
	}
	if o.Confirmations != nil && (*o.Confirmations < math.MinInt32 || *o.Confirmations > math.MaxInt32) || len(o.Conflicts) > 128 {
		return nil, invalid()
	}
	for _, hash := range append(append([]string{}, o.Conflicts...), o.BlockHash, o.ReplacedBy) {
		if hash != "" {
			if _, e := id.ParseHash256(hash); e != nil {
				return nil, e
			}
		}
	}
	var count, active, block, replaced any
	if o.Confirmations != nil {
		count = *o.Confirmations
	}
	if o.ActiveChain != nil {
		active = *o.ActiveChain
	}
	if o.BlockHash != "" {
		block = o.BlockHash
	}
	if o.ReplacedBy != "" {
		replaced = o.ReplacedBy
	}
	conflicts := make([]string, len(o.Conflicts))
	copy(conflicts, o.Conflicts)
	return map[string]any{"status": o.Status, "confirmations": count, "active_chain": active, "block_hash": block, "conflicts": conflicts, "replaced_by": replaced}, nil
}
func observationFrom(value any) (DepositObservation, error) {
	m, ok := value.(map[string]any)
	if !ok {
		return DepositObservation{}, invalid()
	}
	o := DepositObservation{}
	o.Status, _ = m["status"].(string)
	if n, ok := m["confirmations"].(json.Number); ok {
		x, e := n.Int64()
		if e != nil {
			return o, invalid()
		}
		o.Confirmations = &x
	} else if m["confirmations"] != nil {
		return o, invalid()
	}
	if v, ok := m["active_chain"].(bool); ok {
		o.ActiveChain = &v
	} else if m["active_chain"] != nil {
		return o, invalid()
	}
	if v := m["block_hash"]; v != nil {
		o.BlockHash, ok = v.(string)
		if !ok {
			return o, invalid()
		}
	}
	if v := m["replaced_by"]; v != nil {
		o.ReplacedBy, ok = v.(string)
		if !ok {
			return o, invalid()
		}
	}
	if v := m["conflicts"]; v != nil {
		list, ok := v.([]any)
		if !ok {
			return o, invalid()
		}
		for _, v := range list {
			s, ok := v.(string)
			if !ok {
				return o, invalid()
			}
			o.Conflicts = append(o.Conflicts, s)
		}
	}
	_, e := o.record()
	return o, e
}

// Deposit identifies one permanently assigned output by genesis + TxId + vout.
// Formatting redacts the customer assignment and observation contents.
type Deposit struct {
	Genesis, TxID string
	Vout          uint32
	AllocationID  string
	Amount        amounts.Amount
	Coinbase      bool
	Observation   DepositObservation
}

func (d Deposit) String() string   { return "ExchangeDeposit([CONTENTS REDACTED])" }
func (d Deposit) GoString() string { return d.String() }

type ConfirmationTier struct {
	MinimumAmount amounts.Amount
	Confirmations int64
}

// ConfirmationPolicy defaults to 24 confirmations. Tiers must increase in amount
// without reducing confirmation requirements. Zero confirmations are prohibited.
type ConfirmationPolicy struct {
	Confirmations  int64
	Tiers          []ConfirmationTier
	MinimumDeposit amounts.Amount
}

func (p ConfirmationPolicy) normalized() (ConfirmationPolicy, error) {
	if p.Confirmations == 0 {
		p.Confirmations = 24
	}
	if p.Confirmations < 1 || p.Confirmations > 1000000 || len(p.Tiers) > 128 {
		return p, invalid()
	}
	lastAmount, lastCount := int64(0), p.Confirmations
	p.Tiers = append([]ConfirmationTier{}, p.Tiers...)
	for _, t := range p.Tiers {
		if t.MinimumAmount.Units() <= lastAmount || t.Confirmations < lastCount || t.Confirmations > 1000000 {
			return p, invalid()
		}
		lastAmount, lastCount = t.MinimumAmount.Units(), t.Confirmations
	}
	return p, nil
}
func (p ConfirmationPolicy) record() (map[string]any, error) {
	p, e := p.normalized()
	if e != nil {
		return nil, e
	}
	tiers := make([]any, 0, len(p.Tiers))
	for _, t := range p.Tiers {
		tiers = append(tiers, map[string]any{"minimum_amount": t.MinimumAmount.Units(), "confirmations": t.Confirmations})
	}
	return map[string]any{"confirmations": p.Confirmations, "minimum_deposit": p.MinimumDeposit.Units(), "tiers": tiers, "zero_confirmation_settlement": false, "coinbase_consensus_next_candidate": 100, "coinbase_normal_wallet": 101}, nil
}

// Record returns an independent exact shared policy record, with normalized
// defaults and distinct coinbase consensus and wallet-selection requirements.
func (p ConfirmationPolicy) Record() (map[string]any, error) { return p.record() }
func (p ConfirmationPolicy) Required(amount amounts.Amount, coinbase bool) (int64, error) {
	p, e := p.normalized()
	if e != nil {
		return 0, e
	}
	n := p.Confirmations
	for _, t := range p.Tiers {
		if amount.Units() >= t.MinimumAmount.Units() {
			n = t.Confirmations
		}
	}
	if coinbase && n < 101 {
		n = 101
	}
	return n, nil
}

type SettlementEvaluation struct {
	Deposit                                                        Deposit
	State                                                          string
	Eligible                                                       bool
	RequiredConfirmations                                          int64
	BelowMinimum, ConsensusCandidateEligible, NormalWalletEligible bool
	ObservedTip                                                    string
}

func (p ConfirmationPolicy) Evaluate(amount amounts.Amount, o DepositObservation, coinbase, accountingReady bool) (SettlementEvaluation, error) {
	p, e := p.normalized()
	if e != nil {
		return SettlementEvaluation{}, e
	}
	if _, e = o.record(); e != nil {
		return SettlementEvaluation{}, e
	}
	n, e := p.Required(amount, coinbase)
	if e != nil {
		return SettlementEvaluation{}, e
	}
	r := SettlementEvaluation{Deposit: Deposit{Amount: amount, Coinbase: coinbase, Observation: o}, RequiredConfirmations: n, BelowMinimum: amount.Units() < p.MinimumDeposit.Units()}
	active := o.ActiveChain != nil && *o.ActiveChain
	count := int64(0)
	if o.Confirmations != nil {
		count = *o.Confirmations
	}
	r.ConsensusCandidateEligible = coinbase && o.Confirmations != nil && count >= 100 && active
	r.NormalWalletEligible = coinbase && o.Confirmations != nil && count >= 101 && active
	switch {
	case !accountingReady:
		r.State = "SUSPENDED"
	case o.Confirmations == nil || o.ActiveChain == nil || o.Status == "UNKNOWN":
		r.State = "UNKNOWN"
	case count < 0 || o.Status == "CONFLICTED" || o.Status == "REPLACED":
		r.State = "CONFLICTED"
	case r.BelowMinimum:
		r.State = "BELOW_MINIMUM"
	case active && count >= n && o.Status == "CONFIRMED":
		r.State = "ELIGIBLE"
	default:
		r.State = "PENDING"
	}
	r.Eligible = r.State == "ELIGIBLE"
	return r, nil
}
func (r SettlementEvaluation) record() (map[string]any, error) {
	if _, e := r.Deposit.Observation.record(); e != nil {
		return nil, e
	}
	var count any
	if r.Deposit.Observation.Confirmations != nil {
		count = *r.Deposit.Observation.Confirmations
	}
	return map[string]any{"genesis": r.Deposit.Genesis, "txid": r.Deposit.TxID, "vout": r.Deposit.Vout, "state": r.State, "eligible": r.Eligible, "units": r.Deposit.Amount.Units(), "required_confirmations": r.RequiredConfirmations, "observed_confirmations": count, "below_minimum": r.BelowMinimum, "coinbase": r.Deposit.Coinbase, "coinbase_consensus_next_candidate": r.ConsensusCandidateEligible, "coinbase_normal_wallet": r.NormalWalletEligible}, nil
}

// Record returns an exact independent public eligibility projection. It grants
// no credit, spending, settlement-finality or refund authority.
func (r SettlementEvaluation) Record() (map[string]any, error) { return r.record() }
