// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"slices"
	"sort"
	"strconv"
	"strings"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func authenticatedGroups(ctx context.Context, registry *WalletRegistry, wallet *transactions.CoreWallet, candidates []InputCandidate) (map[string]string, error) {
	if _, e := candidateRecords(candidates); e != nil {
		return nil, e
	}
	cache, groups := map[string]string{}, map[string]string{}
	allocator, e := NewAddressAllocator(registry)
	if e != nil {
		return nil, e
	}
	for _, candidate := range candidates {
		if strings.HasPrefix(candidate.Script, "5320") {
			group, exists := cache[candidate.Script]
			if !exists {
				raw, e := hex.DecodeString(candidate.Script)
				if e != nil {
					return nil, invalid()
				}
				script, e := addresses.NewScriptPubKey(raw)
				if e != nil {
					return nil, e
				}
				address, e := script.Address(registry.exchange.Identity().Network())
				if e != nil {
					return nil, e
				}
				value, e := allocator.proof(ctx, wallet, address, MercaWeave)
				if e != nil {
					return nil, e
				}
				text, e := Canonical(value)
				if e != nil {
					return nil, e
				}
				data, e := asMap(text)
				if e != nil {
					return nil, e
				}
				delete(data, "pq_address_index")
				delete(data, "pq_address_nonce")
				group, e = recordDigest(data)
				if e != nil {
					return nil, e
				}
				cache[candidate.Script] = group
			}
			groups[fmtPoint(candidate.TxID, candidate.Vout)] = group
		} else if !strings.HasPrefix(candidate.Script, "5220") {
			return nil, financial(sdk.MISSING_PREVOUT)
		}
	}
	return groups, nil
}

type inputEstimates struct{ Bytes, PQ, Grouped, Groups, Signatures, Cost int64 }

func estimateInputs(values []InputCandidate, groups map[string]string) (inputEstimates, error) {
	unique := map[string]bool{}
	grouped := int64(0)
	for _, v := range values {
		if group, exists := groups[fmtPoint(v.TxID, v.Vout)]; exists {
			unique[group] = true
			grouped++
		}
	}
	pq, count := int64(len(values))-grouped, int64(len(unique))
	witness, e := amounts.AuthorizationWitnessSize(pq, count, grouped)
	if e != nil {
		return inputEstimates{}, e
	}
	cost, e := amounts.AuthorizationCost(pq, count, grouped)
	if e != nil {
		return inputEstimates{}, e
	}
	return inputEstimates{41*int64(len(values)) + witness, pq, grouped, count, pq + count, cost}, nil
}
func (m inputEstimates) record() map[string]any {
	return map[string]any{"estimated_input_bytes": m.Bytes, "pq_inputs": m.PQ, "mercaweave_inputs": m.Grouped, "authorization_groups": m.Groups, "estimated_signatures": m.Signatures, "estimated_verification_cost": m.Cost}
}
func largestCandidates(candidates []InputCandidate) []InputCandidate {
	values := slices.Clone(candidates)
	sort.Slice(values, func(i, j int) bool {
		a, b := values[i], values[j]
		if a.Amount != b.Amount {
			return a.Amount.Units() > b.Amount.Units()
		}
		if a.TxID != b.TxID {
			return a.TxID < b.TxID
		}
		return a.Vout < b.Vout
	})
	return values
}
func coveringInputs(candidates []InputCandidate, required amounts.Amount) ([]InputCandidate, error) {
	total := amounts.Amount{}
	for i, v := range candidates {
		var e error
		total, e = total.Add(v.Amount)
		if e != nil {
			return nil, e
		}
		if total.Compare(required) >= 0 {
			return slices.Clone(candidates[:i+1]), nil
		}
	}
	return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
}
func compareCandidateOrder(a, b []InputCandidate) int {
	for i := range min(len(a), len(b)) {
		if a[i].TxID != b[i].TxID {
			return strings.Compare(a[i].TxID, b[i].TxID)
		}
		if a[i].Vout < b[i].Vout {
			return -1
		}
		if a[i].Vout > b[i].Vout {
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}
func economicalInputs(ctx context.Context, registry *WalletRegistry, wallet *transactions.CoreWallet, candidates []InputCandidate, required amounts.Amount) ([]InputCandidate, map[string]any, error) {
	if required.Units() == 0 {
		return nil, nil, invalid()
	}
	groups, e := authenticatedGroups(ctx, registry, wallet, candidates)
	if e != nil {
		return nil, nil, e
	}
	largest := largestCandidates(candidates)
	baseline, e := coveringInputs(largest, required)
	if e != nil {
		return nil, nil, e
	}
	best := baseline
	baselineMetrics, e := estimateInputs(baseline, groups)
	if e != nil {
		return nil, nil, e
	}
	bestMetrics := baselineMetrics
	unique := map[string]bool{}
	for _, group := range groups {
		unique[group] = true
	}
	keys := make([]string, 0, len(unique))
	for group := range unique {
		keys = append(keys, group)
	}
	sort.Strings(keys)
	for _, group := range keys {
		ordered := make([]InputCandidate, 0, len(largest))
		for _, candidate := range largest {
			if groups[fmtPoint(candidate.TxID, candidate.Vout)] == group {
				ordered = append(ordered, candidate)
			}
		}
		for _, candidate := range largest {
			if groups[fmtPoint(candidate.TxID, candidate.Vout)] != group {
				ordered = append(ordered, candidate)
			}
		}
		plan, e := coveringInputs(ordered, required)
		if e != nil {
			return nil, nil, e
		}
		metrics, e := estimateInputs(plan, groups)
		if e != nil {
			return nil, nil, e
		}
		if metrics.Bytes < bestMetrics.Bytes || metrics.Bytes == bestMetrics.Bytes && (len(plan) < len(best) || len(plan) == len(best) && compareCandidateOrder(plan, best) < 0) {
			best, bestMetrics = plan, metrics
		}
	}
	report := bestMetrics.record()
	report["baseline_estimated_input_bytes"] = baselineMetrics.Bytes
	report["globally_optimal"] = false
	report["source"] = "Core authenticated group metadata; pinned witness/container constants"
	return best, report, nil
}

// GroupInventory is a copied bounded candidate observation. Wide exact units are
// accounting aggregates, not an individual transaction amount or spending right.
type GroupInventory struct {
	Scheme                                           AddressPolicy
	GroupID                                          string
	Inputs                                           []InputCandidate
	Units                                            amounts.Aggregate
	EstimatedSignatures, EstimatedAuthorizationBytes int64
	CandidateViewComplete                            bool
}

func (g GroupInventory) String() string   { return "ExchangeGroupInventory([CONTENTS REDACTED])" }
func (g GroupInventory) GoString() string { return g.String() }

type InputPlan struct {
	WalletAlias, ObservedTip string
	inputs                   []InputCandidate
	estimates                string
}

func (p InputPlan) Inputs() []InputCandidate           { return slices.Clone(p.inputs) }
func (p InputPlan) Estimates() (map[string]any, error) { return asMap(p.estimates) }
func (p InputPlan) FinancialAuthorization() bool       { return false }
func (p InputPlan) String() string                     { return "ExchangeInputPlan([CONTENTS REDACTED])" }
func (p InputPlan) GoString() string                   { return p.String() }

// MercaWeaveOptimizer borrows only Core-backed integration resources. Inventory
// and plans never reserve inputs, sign, sweep or authorize any financial action.
type MercaWeaveOptimizer struct {
	registry *WalletRegistry
	alias    string
}

func NewMercaWeaveOptimizer(registry *WalletRegistry, alias string) (*MercaWeaveOptimizer, error) {
	if registry == nil || registry.exchange == nil || identifiers(alias) != nil {
		return nil, invalid()
	}
	return &MercaWeaveOptimizer{registry, alias}, nil
}
func (m *MercaWeaveOptimizer) snapshot(ctx context.Context) (tip string, wallet *transactions.CoreWallet, client *rpc.Client, candidates []InputCandidate, complete bool, close func(), err error) {
	close = func() {}
	if m == nil || m.registry == nil {
		return "", nil, nil, nil, false, close, invalid()
	}
	binding, wallet, client, close, e := m.registry.binding(ctx, m.alias)
	if e != nil {
		return "", nil, nil, nil, false, close, e
	}
	fail := func(e error) (string, *transactions.CoreWallet, *rpc.Client, []InputCandidate, bool, func(), error) {
		close()
		return "", nil, nil, nil, false, func() {}, e
	}
	if !slices.Contains(binding.Roles, "deposit") && !slices.Contains(binding.Roles, "hot") || binding.Custody != "online_signer" {
		return fail(financial(sdk.FINANCIAL_READINESS_FAILED))
	}
	health, e := m.registry.Health(ctx, m.alias, HealthOptions{})
	if e != nil {
		return fail(e)
	}
	unresolved, e := m.registry.journal.HasUnresolved(ctx)
	if e != nil {
		return fail(e)
	}
	if !health.MonitoringReady || !health.CoreSignerReady || health.BackupStatus != "HASH_VERIFIED" || unresolved {
		return fail(financial(sdk.FINANCIAL_READINESS_FAILED))
	}
	tip, e = callHash(ctx, m.registry.exchange.state.rpc, "getbestblockhash", nil)
	if e != nil {
		return fail(e)
	}
	utxo, e := blockchain.NewUTXO(client)
	if e != nil {
		return fail(e)
	}
	minimum := int64(1)
	page, e := utxo.WalletCandidates(ctx, blockchain.UTXOOptions{MinimumConfirmations: &minimum, MaximumOutputs: 1000, EligibleOnly: true})
	if e != nil {
		return fail(e)
	}
	candidates = make([]InputCandidate, 0, len(page.Outputs))
	for _, u := range page.Outputs {
		candidates = append(candidates, InputCandidate{TxID: u.Outpoint.Transaction.String(), Vout: u.Outpoint.Index, Amount: u.Amount, Script: hex.EncodeToString(u.Script.Raw())})
	}
	candidates, e = m.registry.exchange.state.store.UnreservedCandidates(ctx, m.registry.exchange.Identity().Network().GenesisHash(), candidates)
	if e != nil {
		return fail(e)
	}
	grouped := false
	for _, c := range candidates {
		grouped = grouped || strings.HasPrefix(c.Script, "5320")
	}
	if grouped {
		groupHealth, e := m.registry.Health(ctx, m.alias, HealthOptions{MercaWeave: true})
		if e != nil {
			return fail(e)
		}
		if !groupHealth.CoreSignerReady {
			return fail(financial(sdk.FINANCIAL_READINESS_FAILED))
		}
	}
	current, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return fail(e)
	}
	if current != tip {
		return fail(financial(sdk.REORGANIZATION_DETECTED))
	}
	return tip, wallet, client, candidates, page.Complete, close, nil
}
func (m *MercaWeaveOptimizer) Inventory(ctx context.Context) ([]GroupInventory, error) {
	if m == nil || m.registry == nil {
		return nil, invalid()
	}
	ctx, release, e := m.registry.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	tip, wallet, client, candidates, complete, close, e := m.snapshot(ctx)
	if e != nil {
		return nil, e
	}
	defer close()
	groups, e := authenticatedGroups(ctx, m.registry, wallet, candidates)
	if e != nil {
		return nil, e
	}
	type key struct {
		scheme AddressPolicy
		group  string
	}
	grouped := map[key][]InputCandidate{}
	for _, candidate := range candidates {
		k := key{scheme: StandardPQ}
		if group, exists := groups[fmtPoint(candidate.TxID, candidate.Vout)]; exists {
			k = key{MercaWeave, group}
		}
		grouped[k] = append(grouped[k], candidate)
	}
	keys := make([]key, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].scheme != keys[j].scheme {
			return keys[i].scheme < keys[j].scheme
		}
		return keys[i].group < keys[j].group
	})
	out := make([]GroupInventory, 0, len(keys))
	for _, key := range keys {
		inputs := grouped[key]
		values := make([]string, 0, len(inputs))
		for _, input := range inputs {
			values = append(values, strconv.FormatInt(input.Amount.Units(), 10))
		}
		units, e := amounts.HistoricalTotal(values, 1000, 128)
		if e != nil {
			return nil, e
		}
		pq, mw, groups := int64(len(inputs)), int64(0), int64(0)
		if key.scheme == MercaWeave {
			pq, mw, groups = 0, int64(len(inputs)), 1
		}
		witness, e := amounts.AuthorizationWitnessSize(pq, groups, mw)
		if e != nil {
			return nil, e
		}
		out = append(out, GroupInventory{Scheme: key.scheme, GroupID: key.group, Inputs: slices.Clone(inputs), Units: units, EstimatedSignatures: pq + groups, EstimatedAuthorizationBytes: witness, CandidateViewComplete: complete})
	}
	current, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return nil, e
	}
	if current != tip {
		return nil, financial(sdk.REORGANIZATION_DETECTED)
	}
	return out, nil
}
func (m *MercaWeaveOptimizer) PlanInputs(ctx context.Context, amount, maximumFee amounts.Amount, maximumInputs int) (InputPlan, error) {
	if m == nil || m.registry == nil || amount.Units() == 0 || maximumInputs < 1 || maximumInputs > 1000 {
		return InputPlan{}, invalid()
	}
	ctx, release, e := m.registry.lease(ctx)
	if e != nil {
		return InputPlan{}, e
	}
	defer release()
	required, e := amount.Add(maximumFee)
	if e != nil {
		return InputPlan{}, e
	}
	tip, wallet, client, candidates, complete, close, e := m.snapshot(ctx)
	if e != nil {
		return InputPlan{}, e
	}
	defer close()
	selected, estimates, e := economicalInputs(ctx, m.registry, wallet, candidates, required)
	if e != nil {
		return InputPlan{}, e
	}
	if len(selected) > maximumInputs {
		return InputPlan{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	pq, ok := estimates["pq_inputs"].(int64)
	if !ok {
		return InputPlan{}, invalid()
	}
	grouped := estimates["mercaweave_inputs"].(int64)
	groups := estimates["authorization_groups"].(int64)
	witness, e := amounts.AuthorizationWitnessSize(pq, groups, grouped)
	if e != nil {
		return InputPlan{}, e
	}
	estimates["estimated_authorization_bytes"] = witness
	estimates["same_input_count_standard_authorization_bytes"] = 5268 * int64(len(selected))
	estimates["required_units"] = required.Units()
	estimates["backup_recovery_verified"] = true
	estimates["claim_or_reservation_created"] = false
	estimates["candidate_view_complete"] = complete
	current, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return InputPlan{}, e
	}
	if current != tip {
		return InputPlan{}, financial(sdk.REORGANIZATION_DETECTED)
	}
	text, e := Canonical(estimates)
	if e != nil {
		return InputPlan{}, e
	}
	return InputPlan{m.alias, tip, slices.Clone(selected), text}, nil
}
func (m *MercaWeaveOptimizer) ConsolidationCandidates(ctx context.Context, minimumInputs int) ([]GroupInventory, error) {
	if minimumInputs < 2 || minimumInputs > 1000 {
		return nil, invalid()
	}
	inventory, e := m.Inventory(ctx)
	if e != nil {
		return nil, e
	}
	out := []GroupInventory{}
	for _, group := range inventory {
		if group.Scheme == MercaWeave && len(group.Inputs) >= minimumInputs && group.EstimatedAuthorizationBytes < 5268*int64(len(group.Inputs)) {
			out = append(out, group)
		}
	}
	return out, nil
}
