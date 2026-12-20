// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"math/big"
	"slices"
	"sort"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

type ConsolidationPolicyOptions struct {
	MinimumInputs, MaximumInputs                                   int
	MinimumEligibleBalance, MinimumOutput                          amounts.Amount
	IntervalSeconds                                                *int64
	MaximumSerializedBytes, MaximumWeight, MaximumVerificationCost int64
	AutomaticSweeping                                              bool
}

// ConsolidationPolicy is immutable. Zero selects2..100inputs,one-unit minimum
// output,24hour interval,qualified Core resource ceilings and no automatic sweep.
type ConsolidationPolicy struct {
	minimumInputs, maximumInputs       int
	minimumBalance, minimumOutput      amounts.Amount
	interval, serialized, weight, cost int64
	automatic                          bool
}

func NewConsolidationPolicy(options ConsolidationPolicyOptions) (ConsolidationPolicy, error) {
	one, _ := amounts.New(1)
	p := ConsolidationPolicy{minimumInputs: 2, maximumInputs: 100, minimumOutput: one, interval: 86400, serialized: 400000, weight: 400000, cost: 16000, minimumBalance: options.MinimumEligibleBalance, automatic: options.AutomaticSweeping}
	if options.MinimumInputs != 0 {
		p.minimumInputs = options.MinimumInputs
	}
	if options.MaximumInputs != 0 {
		p.maximumInputs = options.MaximumInputs
	}
	if options.MinimumOutput.Units() != 0 {
		p.minimumOutput = options.MinimumOutput
	}
	if options.IntervalSeconds != nil {
		p.interval = *options.IntervalSeconds
	}
	if options.MaximumSerializedBytes != 0 {
		p.serialized = options.MaximumSerializedBytes
	}
	if options.MaximumWeight != 0 {
		p.weight = options.MaximumWeight
	}
	if options.MaximumVerificationCost != 0 {
		p.cost = options.MaximumVerificationCost
	}
	if p.minimumInputs < 2 || p.maximumInputs < p.minimumInputs || p.maximumInputs > 1000 || p.interval < 0 || p.interval > 31536000 || p.serialized < 1 || p.serialized > transactions.MaxRawBytes || p.weight < 1 || p.weight > 400000 || p.cost < 1 || p.cost > 16000 {
		return ConsolidationPolicy{}, invalid()
	}
	return p, nil
}
func (p ConsolidationPolicy) normalized() ConsolidationPolicy {
	if p.minimumInputs == 0 {
		p, _ = NewConsolidationPolicy(ConsolidationPolicyOptions{})
	}
	return p
}
func (p ConsolidationPolicy) Record() map[string]any {
	p = p.normalized()
	return map[string]any{"minimum_inputs": p.minimumInputs, "maximum_inputs": p.maximumInputs, "minimum_eligible_balance": p.minimumBalance.Units(), "minimum_output": p.minimumOutput.Units(), "interval_seconds": p.interval, "maximum_serialized_bytes": p.serialized, "maximum_weight": p.weight, "maximum_verification_cost": p.cost, "automatic_sweeping": p.automatic}
}

type ConsolidationPreview struct {
	source, target, tip string
	destination         addresses.Address
	inputs              []InputCandidate
	total, fee, receive amounts.Amount
	estimates           string
}

func (p ConsolidationPreview) SourceAlias() string                { return p.source }
func (p ConsolidationPreview) TargetAlias() string                { return p.target }
func (p ConsolidationPreview) ObservedTip() string                { return p.tip }
func (p ConsolidationPreview) Destination() addresses.Address     { return p.destination }
func (p ConsolidationPreview) Inputs() []InputCandidate           { return slices.Clone(p.inputs) }
func (p ConsolidationPreview) InputTotal() amounts.Amount         { return p.total }
func (p ConsolidationPreview) EstimatedFee() amounts.Amount       { return p.fee }
func (p ConsolidationPreview) EstimatedReceive() amounts.Amount   { return p.receive }
func (p ConsolidationPreview) Estimates() (map[string]any, error) { return asMap(p.estimates) }
func (p ConsolidationPreview) FinancialAuthorization() bool       { return false }
func (p ConsolidationPreview) ReservationCreated() bool           { return false }
func (p ConsolidationPreview) String() string {
	return "ExchangeConsolidationPreview([CONTENTS REDACTED])"
}
func (p ConsolidationPreview) GoString() string { return p.String() }

type ConsolidationPlanner struct {
	registry       *WalletRegistry
	source, target string
	policy         ConsolidationPolicy
}

func NewConsolidationPlanner(ctx context.Context, registry *WalletRegistry, source, target string, policy ConsolidationPolicy) (*ConsolidationPlanner, error) {
	ctx, release, e := registry.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if identifiers(source, target) != nil {
		return nil, invalid()
	}
	if _, e = registry.Select(ctx, "deposit", source); e != nil {
		return nil, e
	}
	if _, e = registry.Select(ctx, "hot", target); e != nil {
		return nil, e
	}
	return &ConsolidationPlanner{registry, source, target, policy.normalized()}, nil
}
func consolidationMetrics(values []InputCandidate, groups map[string]string, destination addresses.Address) (map[string]any, error) {
	inputs, e := estimateInputs(values, groups)
	if e != nil {
		return nil, e
	}
	script := destination.ScriptPubKey()
	outputSize := int64(8 + len(transactions.Compact(uint64(len(script)))) + len(script))
	stripped := int64(4+len(transactions.Compact(uint64(len(values))))+41*len(values)+1+4) + 2*outputSize
	witness, e := amounts.AuthorizationWitnessSize(inputs.PQ, inputs.Groups, inputs.Grouped)
	if e != nil {
		return nil, e
	}
	serialized := stripped + 2 + witness
	size, e := amounts.NewFeeSize(serialized, stripped, inputs.Cost, 20)
	if e != nil {
		return nil, e
	}
	return map[string]any{"pq_inputs": inputs.PQ, "mercaweave_inputs": inputs.Grouped, "authorization_groups": inputs.Groups, "estimated_signatures": inputs.Signatures, "estimated_serialized_bytes": serialized, "estimated_weight": size.Weight(), "estimated_verification_cost": inputs.Cost, "estimated_fee_size": size.Effective(), "estimate_only": true, "assumed_outputs": 2, "inventory_complete": true, "globally_optimal": false}, nil
}
func (p *ConsolidationPlanner) Preview(ctx context.Context, rate amounts.FeeRate, limits amounts.FeeLimits) (ConsolidationPreview, bool, error) {
	if p == nil || p.registry == nil || !rate.Valid() || !limits.Valid() {
		return ConsolidationPreview{}, false, invalid()
	}
	ctx, release, e := p.registry.lease(ctx)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	defer release()
	comparison, e := rate.Compare(limits.MaximumRate())
	if e != nil || comparison > 0 {
		return ConsolidationPreview{}, false, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if _, e = p.registry.Select(ctx, "deposit", p.source); e != nil {
		return ConsolidationPreview{}, false, e
	}
	binding, e := p.registry.Select(ctx, "hot", p.target)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	tip, e := callHash(ctx, p.registry.exchange.state.rpc, "getbestblockhash", nil)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	destination, e := addresses.Parse(binding.Anchor, p.registry.exchange.Identity().Network())
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	if destination.WitnessVersion() != 2 {
		return ConsolidationPreview{}, false, financial(sdk.NETWORK_MISMATCH)
	}
	health, e := p.registry.Health(ctx, p.target, HealthOptions{})
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	if !health.MonitoringReady || health.BackupStatus != "HASH_VERIFIED" {
		return ConsolidationPreview{}, false, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	optimizer, e := NewMercaWeaveOptimizer(p.registry, p.source)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	inventory, e := optimizer.Inventory(ctx)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	candidates := []InputCandidate{}
	groupFor := map[string]string{}
	seen, beneficial := map[string]bool{}, map[string]bool{}
	available := new(big.Int)
	for _, group := range inventory {
		if !group.CandidateViewComplete {
			return ConsolidationPreview{}, false, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		if !group.Scheme.valid() || group.Scheme == MercaWeave && group.GroupID == "" {
			return ConsolidationPreview{}, false, financial(sdk.NETWORK_MISMATCH)
		}
		for _, input := range group.Inputs {
			point := fmtPoint(input.TxID, input.Vout)
			if seen[point] || len(seen) >= 1000 {
				return ConsolidationPreview{}, false, financial(sdk.DUPLICATE_INPUT)
			}
			seen[point] = true
			candidates = append(candidates, input)
			available.Add(available, big.NewInt(input.Amount.Units()))
			if group.Scheme == MercaWeave {
				groupFor[point] = group.GroupID
				if len(group.Inputs) > 1 && group.EstimatedAuthorizationBytes < 5268*int64(len(group.Inputs)) {
					beneficial[group.GroupID] = true
				}
			}
		}
	}
	if available.Cmp(big.NewInt(p.policy.minimumBalance.Units())) < 0 {
		return ConsolidationPreview{}, false, nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		ga, gb := groupFor[fmtPoint(a.TxID, a.Vout)], groupFor[fmtPoint(b.TxID, b.Vout)]
		ba, bb := beneficial[ga], beneficial[gb]
		if ba != bb {
			return ba
		}
		if ba && ga != gb {
			return ga < gb
		}
		if a.Amount != b.Amount {
			return a.Amount.Units() < b.Amount.Units()
		}
		if a.TxID != b.TxID {
			return a.TxID < b.TxID
		}
		return a.Vout < b.Vout
	})
	selected := []InputCandidate{}
	total := amounts.Amount{}
	var estimates map[string]any
	for _, candidate := range candidates {
		if len(selected) >= p.policy.maximumInputs {
			break
		}
		proposed := append(slices.Clone(selected), candidate)
		nextTotal, e := total.Add(candidate.Amount)
		if e != nil {
			continue
		}
		unique := map[string]bool{}
		for _, v := range proposed {
			if group, ok := groupFor[fmtPoint(v.TxID, v.Vout)]; ok {
				unique[group] = true
			}
		}
		if len(unique) > 256 {
			continue
		}
		metrics, e := consolidationMetrics(proposed, groupFor, destination)
		if e != nil {
			return ConsolidationPreview{}, false, e
		}
		if metrics["estimated_serialized_bytes"].(int64) > p.policy.serialized || metrics["estimated_weight"].(int64) > p.policy.weight || metrics["estimated_verification_cost"].(int64) > p.policy.cost {
			continue
		}
		fee, e := rate.Fee(metrics["estimated_fee_size"].(int64))
		if e != nil {
			return ConsolidationPreview{}, false, e
		}
		if fee.Compare(limits.MaximumFee()) > 0 {
			continue
		}
		selected, total, estimates = proposed, nextTotal, metrics
	}
	current, e := callHash(ctx, p.registry.exchange.state.rpc, "getbestblockhash", nil)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	if current != tip {
		return ConsolidationPreview{}, false, financial(sdk.REORGANIZATION_DETECTED)
	}
	if len(selected) < p.policy.minimumInputs {
		return ConsolidationPreview{}, false, nil
	}
	fee, e := rate.Fee(estimates["estimated_fee_size"].(int64))
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	receive, e := total.Subtract(fee)
	if e != nil || receive.Compare(p.policy.minimumOutput) < 0 {
		return ConsolidationPreview{}, false, nil
	}
	estimates["available_candidate_count"] = len(candidates)
	estimates["selected_input_count"] = len(selected)
	estimates["change_script"] = "registered Standard PQ anchor"
	estimates["network_fee_payer"] = "exchange"
	estimates["customer_deposit_accounting_changed"] = false
	estimates["selected_inputs_require_revalidation"] = true
	encoded, e := Canonical(estimates)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	return ConsolidationPreview{p.source, p.target, tip, destination, slices.Clone(selected), total, fee, receive, encoded}, true, nil
}
