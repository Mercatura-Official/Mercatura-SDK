// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"sort"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// GroupSelectionPolicy controls bounded deterministic heuristics, not global
// fee optimization. Zero selects automatic, 4096 candidates, 128 inputs, pages
// of 128, one confirmation (101 for coinbase), and 16 strategy trials.
type GroupSelectionPolicy struct {
	Strategy                                                                                string
	MaximumCandidates, MaximumInputs, PageSize, MinimumConfirmations, MaximumStrategyTrials int
	SelectedGroups                                                                          []string
}

func groupStrategy(s string) bool {
	switch s {
	case "automatic", "prefer_mercaweave", "lowest_estimated_fee", "standard_only", "selected_groups", "manual", "consolidation":
		return true
	}
	return false
}
func (p GroupSelectionPolicy) normalized() (GroupSelectionPolicy, error) {
	if p.Strategy == "" {
		p.Strategy = "automatic"
	}
	if p.MaximumCandidates == 0 {
		p.MaximumCandidates = 4096
	}
	if p.MaximumInputs == 0 {
		p.MaximumInputs = 128
	}
	if p.PageSize == 0 {
		p.PageSize = 128
	}
	if p.MinimumConfirmations == 0 {
		p.MinimumConfirmations = 1
	}
	if p.MaximumStrategyTrials == 0 {
		p.MaximumStrategyTrials = 16
	}
	if !groupStrategy(p.Strategy) || p.MaximumCandidates < 1 || p.MaximumCandidates > 65536 || p.MaximumInputs < 1 || p.MaximumInputs > 1000 || p.PageSize < 1 || p.PageSize > 4096 || p.MinimumConfirmations < 1 || int64(p.MinimumConfirmations) > 2147483647 || p.MaximumStrategyTrials < 1 || p.MaximumStrategyTrials > 256 || len(p.SelectedGroups) > 256 || (len(p.SelectedGroups) > 0) != (p.Strategy == "selected_groups") {
		return p, walletError(sdk.INVALID_PARAMETER)
	}
	seen := map[string]bool{}
	for _, v := range p.SelectedGroups {
		if !uuidPattern.MatchString(v) || seen[v] {
			return p, walletError(sdk.INVALID_PARAMETER)
		}
		seen[v] = true
	}
	p.SelectedGroups = append([]string(nil), p.SelectedGroups...)
	return p, nil
}

// GroupInput is immutable verified public authorization metadata for one output.
// Zero is invalid. Values are obtained through a qualified selection plan.
type GroupInput struct {
	sequence      int64
	group         string
	public, nonce []byte
}

func (v GroupInput) OutputSequence() int64 { return v.sequence }
func (v GroupInput) GroupID() string       { return v.group }
func (v GroupInput) PublicKey() []byte     { return bytes.Clone(v.public) }
func (v GroupInput) Nonce() []byte         { return bytes.Clone(v.nonce) }

// GroupSelectionPlan is an immutable estimate and grants no spending authority.
// Embedded Standard PQ observations retain their original input ordering.
type GroupSelectionPlan struct {
	SelectionPlan
	groups    []GroupInput
	resources transactions.TransactionResources
	limited   bool
}

func (p GroupSelectionPlan) GroupInputs() []GroupInput                    { return append([]GroupInput(nil), p.groups...) }
func (p GroupSelectionPlan) CandidateLimitReached() bool                  { return p.limited }
func (p GroupSelectionPlan) Resources() transactions.TransactionResources { return p.resources }
func (p GroupSelectionPlan) Metrics() (amounts.FeeSize, error) {
	return groupSelectionMetrics(p.base, len(p.outputs), p.groups)
}
func groupResourceApproval(r transactions.TransactionResources) map[string]any {
	o := r.Options()
	return map[string]any{"maximum_bytes": o.MaximumBytes, "maximum_weight": o.MaximumWeight, "maximum_verification_cost": o.MaximumVerificationCost, "maximum_inputs": o.MaximumInputs, "maximum_outputs": o.MaximumOutputs}
}
func (p GroupSelectionPlan) Approval() map[string]any {
	a := p.SelectionPlan.Approval()
	rows := make([]any, len(p.groups))
	for i, v := range p.groups {
		rows[i] = []any{v.sequence, v.group, hex.EncodeToString(v.public), hex.EncodeToString(v.nonce)}
	}
	encoded, _ := json.Marshal(rows)
	a["group_inputs_sha256"] = shaHex(encoded)
	a["resources"] = groupResourceApproval(p.resources)
	return a
}
func groupSelectionMetrics(base int64, count int, entries []GroupInput) (amounts.FeeSize, error) {
	if base < 10 || base > 400000 || count < 0 || count > 1000 || len(entries) > count {
		return amounts.FeeSize{}, walletError(sdk.INVALID_PARAMETER)
	}
	keys := map[string]int{}
	seen := map[int64]bool{}
	for _, v := range entries {
		if v.sequence < 1 || !uuidPattern.MatchString(v.group) || len(v.public) != 1952 || len(v.nonce) != 32 || seen[v.sequence] {
			return amounts.FeeSize{}, walletError(sdk.INVALID_PARAMETER)
		}
		seen[v.sequence] = true
		keys[string(v.public)]++
		if keys[string(v.public)] > 1024 {
			return amounts.FeeSize{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
	}
	witness, e := amounts.AuthorizationWitnessSize(int64(count-len(entries)), int64(len(keys)), int64(len(entries)))
	if e != nil {
		return amounts.FeeSize{}, e
	}
	cost, e := amounts.AuthorizationCost(int64(count-len(entries)), int64(len(keys)), int64(len(entries)))
	if e != nil {
		return amounts.FeeSize{}, e
	}
	stripped := base + 41*int64(count) + int64(len(wire.Compact(uint64(count)))) - 1
	return amounts.NewFeeSize(stripped+2+witness, stripped, cost, 20)
}

// GroupCoinSelector borrows explicit group custody and a public provider. Its
// bounded read-only previews start no worker; only Reserve claims inputs.
// Watch-only previews never acquire an independent private owner.
type GroupCoinSelector struct {
	groups    *GroupManager
	source    *CoinSelector
	policy    GroupSelectionPolicy
	resources transactions.TransactionResources
}

func NewGroupCoinSelector(groups *GroupManager, provider BlockchainProvider, policy GroupSelectionPolicy, resources transactions.TransactionResources) (*GroupCoinSelector, error) {
	if groups == nil || groups.database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	p, e := policy.normalized()
	if e != nil {
		return nil, e
	}
	if int64(p.MaximumInputs) > resources.Options().MaximumInputs {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	s, e := NewCoinSelector(groups.database, provider, SelectionPolicy{MaximumCandidates: p.MaximumCandidates, MaximumInputs: p.MaximumInputs, PageSize: p.PageSize})
	if e != nil {
		return nil, e
	}
	return &GroupCoinSelector{groups, s, p, resources}, nil
}
func (s *GroupCoinSelector) describe(ctx context.Context, tx *sqlite.Tx, row StoredOutput) (*GroupInput, error) {
	r, e := dbOne(tx, "SELECT CASE WHEN typeof(script)='blob' AND length(script)=34 THEN script END FROM wallet_addresses WHERE sequence=?", row.Observation.address)
	if e != nil {
		return nil, e
	}
	if len(r) != 1 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	script, ok := r[0].([]byte)
	if !ok || len(script) != 34 || script[1] != 32 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if script[0] == 0x52 {
		return nil, nil
	}
	if script[0] != 0x53 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	r, e = dbOne(tx, "SELECT g.record_id,CASE WHEN typeof(m.nonce)='blob' AND length(m.nonce)=32 THEN m.nonce END FROM wallet_group_members m JOIN wallet_groups g ON g.sequence=m.group_sequence WHERE m.address_sequence=?", row.Observation.address)
	if e != nil {
		return nil, e
	}
	if len(r) != 2 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	groupID, ok := r[0].(string)
	if !ok {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	nonce, ok := r[1].([]byte)
	if !ok || len(nonce) != 32 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	group, found, e := s.groups.store.lookupTx(tx, groupID)
	if e != nil {
		return nil, e
	}
	if !found || group.State != "READY" {
		return nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	if s.groups.library == nil {
		return nil, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	public, e := s.groups.library.ImportPublicKey(ctx, group.PublicKey)
	if e != nil {
		return nil, e
	}
	defer public.Close()
	genesis, e := native.GenesisFromNetwork(s.groups.database.state.identity.Network())
	if e != nil {
		return nil, e
	}
	commitment, e := public.MercaWeaveCommitment(ctx, genesis, nonce)
	if e != nil {
		return nil, e
	}
	if !bytes.Equal(commitment, script[2:]) {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return &GroupInput{row.Sequence, group.RecordID, bytes.Clone(group.PublicKey), bytes.Clone(nonce)}, nil
}
func (s *GroupCoinSelector) eligible(tx *sqlite.Tx, row StoredOutput, height int64) (bool, error) {
	v := row.Observation
	minimum := int64(s.policy.MinimumConfirmations)
	if v.coinbase && minimum < 101 {
		minimum = 101
	}
	if v.state != OutputConfirmed || v.height == nil || height-*v.height+1 < minimum {
		return false, nil
	}
	r, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_reservations WHERE output_sequence=? AND active=1) OR EXISTS(SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1)", row.Sequence, v.point.Transaction.String(), v.point.Index)
	return r == nil, e
}
func (s *GroupCoinSelector) allowed(v *GroupInput) bool {
	if s.policy.Strategy == "standard_only" {
		return v == nil
	}
	if s.policy.Strategy == "selected_groups" {
		if v == nil {
			return false
		}
		for _, g := range s.policy.SelectedGroups {
			if g == v.group {
				return true
			}
		}
		return false
	}
	return true
}

type groupCandidate struct {
	row           StoredOutput
	authorization *GroupInput
}

func (s *GroupCoinSelector) Plan(ctx context.Context, request SelectionRequest) (GroupSelectionPlan, error) {
	var empty GroupSelectionPlan
	if s == nil || s.source == nil || ctx == nil {
		return empty, walletError(sdk.INVALID_CONFIGURATION)
	}
	if request.Target.Units() <= 0 || !request.FeeRate.Valid() || request.BaseSize < 10 || request.BaseSize > 400000 {
		return empty, walletError(sdk.INVALID_PARAMETER)
	}
	explicit := request.ExplicitInputs != nil
	if explicit && (len(request.ExplicitInputs) < 1 || len(request.ExplicitInputs) > s.policy.MaximumInputs) || !explicit && s.policy.Strategy == "manual" {
		return empty, walletError(sdk.INVALID_PARAMETER)
	}
	points := append([]id.Outpoint(nil), request.ExplicitInputs...)
	seen := map[id.Outpoint]bool{}
	for _, p := range points {
		if seen[p] {
			return empty, walletError(sdk.DUPLICATE_INPUT)
		}
		seen[p] = true
	}
	if len(points) > s.policy.MaximumCandidates {
		return empty, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	balance, e := s.source.synchronizer.Balances(ctx)
	if e != nil {
		return empty, e
	}
	if !balance.CompleteAtAnchor {
		return empty, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	var candidates []groupCandidate
	var height, revision int64
	var hash id.BlockHash
	more := false
	e = s.groups.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		if len(r) != 4 || r[0] != "READY" {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		height, e = rowNumber(r, 1)
		if e != nil {
			return e
		}
		revision, e = rowNumber(r, 3)
		if e != nil {
			return e
		}
		text, ok := r[2].(string)
		if !ok {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		hash, e = id.ParseBlockHash(text)
		if e != nil {
			return e
		}
		for _, id := range s.policy.SelectedGroups {
			g, found, e := s.groups.store.lookupTx(tx, id)
			if e != nil {
				return e
			}
			if !found || g.State != "READY" {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
		}
		examined := 0
		var cursor *[2]int64
		for examined < s.policy.MaximumCandidates {
			limit := min(s.policy.PageSize, s.policy.MaximumCandidates-examined)
			var rows []StoredOutput
			if explicit {
				for _, p := range points {
					r, e := dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE txid=? AND vout=?", p.Transaction.String(), p.Index)
					if e != nil {
						return e
					}
					if r == nil {
						return walletError(sdk.MISSING_PREVOUT)
					}
					v, e := storedOutput(r)
					if e != nil {
						return e
					}
					rows = append(rows, v)
				}
			} else {
				rows, e = s.source.candidatePage(tx, cursor, limit)
				if e != nil {
					return e
				}
			}
			for _, row := range rows {
				examined++
				next := [2]int64{row.Observation.amount.Units(), row.Sequence}
				cursor = &next
				eligible, e := s.eligible(tx, row, height)
				if e != nil {
					return e
				}
				if !eligible {
					if explicit {
						return walletError(sdk.ACCOUNTING_INCOMPLETE)
					}
					continue
				}
				entry, e := s.describe(ctx, tx, row)
				if e != nil {
					return e
				}
				if !s.allowed(entry) {
					if explicit {
						return walletError(sdk.ACCOUNTING_INCOMPLETE)
					}
					continue
				}
				candidates = append(candidates, groupCandidate{row, entry})
			}
			if explicit || len(rows) < limit {
				break
			}
		}
		if !explicit && examined >= s.policy.MaximumCandidates {
			rows, e := s.source.candidatePage(tx, cursor, 1)
			if e != nil {
				return e
			}
			more = len(rows) > 0
		}
		return nil
	})
	if e != nil {
		return empty, e
	}
	return s.choose(request, candidates, height, revision, hash, more, explicit)
}

func (s *GroupCoinSelector) choose(request SelectionRequest, candidates []groupCandidate, height, revision int64, hash id.BlockHash, more, manual bool) (GroupSelectionPlan, error) {
	var empty GroupSelectionPlan
	bundles := map[string][]groupCandidate{}
	for _, c := range candidates {
		if c.authorization != nil {
			k := string(c.authorization.public)
			bundles[k] = append(bundles[k], c)
		}
	}
	groups := make([][]groupCandidate, 0, len(bundles))
	for _, g := range bundles {
		groups = append(groups, g)
	}
	sum := func(g []groupCandidate) *big.Int {
		n := new(big.Int)
		for _, c := range g {
			n.Add(n, big.NewInt(c.row.Observation.amount.Units()))
		}
		return n
	}
	sort.Slice(groups, func(i, j int) bool {
		a := sum(groups[i]).Cmp(sum(groups[j]))
		if a != 0 {
			return a > 0
		}
		return groups[i][0].row.Sequence < groups[j][0].row.Sequence
	})
	var standard, groupFirst []groupCandidate
	for _, c := range candidates {
		if c.authorization == nil {
			standard = append(standard, c)
		}
	}
	for _, g := range groups {
		groupFirst = append(groupFirst, g...)
	}
	groupFirst = append(groupFirst, standard...)
	orders := [][]groupCandidate{candidates}
	if !manual {
		switch s.policy.Strategy {
		case "prefer_mercaweave":
			orders = [][]groupCandidate{groupFirst}
		case "automatic", "lowest_estimated_fee":
			orders = append(orders, standard, groupFirst)
			orders = append(orders, groups[:min(len(groups), s.policy.MaximumStrategyTrials)]...)
		}
	}
	orders = orders[:min(len(orders), s.policy.MaximumStrategyTrials)]
	var best *GroupSelectionPlan
	var firstError error
	for _, order := range orders {
		plan, e := s.attempt(request, order, height, revision, hash, more, manual)
		if e != nil {
			if firstError == nil {
				firstError = e
			}
			continue
		}
		if plan == nil {
			continue
		}
		if best == nil || groupPlanLess(*plan, *best) {
			best = plan
		}
	}
	if best != nil {
		return *best, nil
	}
	if firstError != nil {
		return empty, firstError
	}
	if more {
		return empty, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return empty, walletError(sdk.INSUFFICIENT_FUNDS)
}
func groupPlanLess(a, b GroupSelectionPlan) bool {
	if a.fee != b.fee {
		return a.fee.Units() < b.fee.Units()
	}
	if len(a.outputs) != len(b.outputs) {
		return len(a.outputs) < len(b.outputs)
	}
	for i := range a.outputs {
		if a.outputs[i].Sequence != b.outputs[i].Sequence {
			return a.outputs[i].Sequence < b.outputs[i].Sequence
		}
	}
	return false
}
func (s *GroupCoinSelector) attempt(request SelectionRequest, order []groupCandidate, height, revision int64, hash id.BlockHash, more, manual bool) (*GroupSelectionPlan, error) {
	var chosen []StoredOutput
	var entries []GroupInput
	var total amounts.Amount
	var result *GroupSelectionPlan
	seen := map[int64]bool{}
	seenKeys := map[string]bool{}
	uneconomic := map[string]bool{}
	bundles := map[string][]groupCandidate{}
	for _, c := range order {
		if c.authorization != nil {
			key := string(c.authorization.public)
			bundles[key] = append(bundles[key], c)
		}
	}
	for _, c := range order {
		key := ""
		if c.authorization != nil {
			key = string(c.authorization.public)
		}
		if seen[c.row.Sequence] || c.authorization != nil && uneconomic[key] {
			continue
		}
		bundle := []groupCandidate{c}
		if !manual && c.authorization != nil && !seenKeys[key] {
			bundle = bundles[key]
		}
		var trial []StoredOutput
		var added []GroupInput
		units := new(big.Int)
		baseline := request.BaseSize
		if len(chosen) > 0 {
			m, e := groupSelectionMetrics(request.BaseSize, len(chosen), entries)
			if e != nil {
				return nil, e
			}
			baseline = m.Effective()
		}
		var metrics amounts.FeeSize
		economic := false
		for _, candidate := range bundle {
			if seen[candidate.row.Sequence] {
				continue
			}
			trial = append(trial, candidate.row)
			units.Add(units, big.NewInt(candidate.row.Observation.amount.Units()))
			if candidate.authorization != nil {
				added = append(added, *candidate.authorization)
			}
			combined := append(append([]GroupInput(nil), entries...), added...)
			var e error
			metrics, e = groupSelectionMetrics(request.BaseSize, len(chosen)+len(trial), combined)
			if e != nil {
				return nil, e
			}
			left := new(big.Int).Mul(units, big.NewInt(request.FeeRate.Denominator()))
			right := new(big.Int).Mul(big.NewInt(metrics.Effective()-baseline), big.NewInt(request.FeeRate.Numerator()))
			economic = left.Cmp(right) > 0
			if manual || economic {
				break
			}
		}
		if len(trial) == 0 {
			continue
		}
		if len(chosen)+len(trial) > s.policy.MaximumInputs {
			return nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		if e := s.resources.Validate(metrics, metrics.SigopCost()); e != nil {
			return nil, e
		}
		if metrics.Serialized() > int64(s.groups.database.Policy().MaximumTransactionBytes()) {
			return nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		if !manual && !economic {
			if c.authorization != nil {
				uneconomic[key] = true
			}
			continue
		}
		for _, row := range trial {
			var e error
			total, e = total.Add(row.Observation.amount)
			if e != nil {
				return nil, walletError(sdk.INVALID_TRANSACTION_BALANCE)
			}
			seen[row.Sequence] = true
		}
		chosen = append(chosen, trial...)
		entries = append(entries, added...)
		for _, v := range added {
			seenKeys[string(v.public)] = true
		}
		fee, e := request.FeeRate.Fee(metrics.Effective())
		if e != nil {
			return nil, e
		}
		if fee.Units() > request.MaximumFee.Units() {
			return nil, walletError(sdk.FEE_LIMIT_EXCEEDED)
		}
		required, e := request.Target.Add(fee)
		if e != nil {
			return nil, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
		result = nil
		if total.Units() >= required.Units() {
			identity := s.groups.database.state.identity
			p := GroupSelectionPlan{SelectionPlan{identity.WalletID(), identity.Network().GenesisHash(), append([]StoredOutput(nil), chosen...), request.Target, fee, request.MaximumFee, total, metrics.Serialized(), request.BaseSize, height, revision, request.FeeRate, hash, s.policy.Strategy}, append([]GroupInput(nil), entries...), s.resources, more}
			result = &p
			if !manual && s.policy.Strategy != "consolidation" {
				return result, nil
			}
		}
	}
	return result, nil
}

// Reserve revalidates public authorization metadata, exact fees, current chain
// and native private ownership before the shared durable one-time claim.
func (s *GroupCoinSelector) Reserve(ctx context.Context, operation string, plan GroupSelectionPlan, intent map[string]any, authorize bool) (InputReservation, error) {
	var zero InputReservation
	if !authorize {
		return zero, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if s == nil || s.groups == nil || s.groups.wallet == nil {
		return zero, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	if !operationPattern.MatchString(operation) || intent == nil || plan.walletID != s.groups.database.state.identity.WalletID() || plan.genesis != s.groups.database.state.identity.Network().GenesisHash() || len(plan.outputs) < 1 || len(plan.outputs) > s.policy.MaximumInputs || plan.strategy != s.policy.Strategy || plan.resources.Options() != s.resources.Options() {
		return zero, walletError(sdk.INVALID_PARAMETER)
	}
	var entries []GroupInput
	var total amounts.Amount
	e := s.groups.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		seen := map[int64]bool{}
		for _, row := range plan.outputs {
			if seen[row.Sequence] {
				return walletError(sdk.DUPLICATE_INPUT)
			}
			seen[row.Sequence] = true
			eligible, e := s.eligible(tx, row, plan.height)
			if e != nil {
				return e
			}
			if !eligible {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			v, e := s.describe(ctx, tx, row)
			if e != nil {
				return e
			}
			if !s.allowed(v) {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			if v != nil {
				entries = append(entries, *v)
			}
			total, e = total.Add(row.Observation.amount)
			if e != nil {
				return walletError(sdk.INVALID_TRANSACTION_BALANCE)
			}
		}
		return nil
	})
	if e != nil {
		return zero, e
	}
	if len(entries) != len(plan.groups) {
		return zero, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	for i, v := range entries {
		old := plan.groups[i]
		if v.sequence != old.sequence || v.group != old.group || !bytes.Equal(v.public, old.public) || !bytes.Equal(v.nonce, old.nonce) {
			return zero, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
	}
	metrics, e := plan.Metrics()
	if e != nil {
		return zero, e
	}
	if e = s.resources.Validate(metrics, metrics.SigopCost()); e != nil {
		return zero, e
	}
	fee, e := plan.rate.Fee(metrics.Effective())
	if e != nil {
		return zero, e
	}
	required, e := plan.target.Add(fee)
	if e != nil || total != plan.total || metrics.Serialized() != plan.size || fee != plan.fee || fee.Units() > plan.maximumFee.Units() || plan.total.Units() < required.Units() {
		return zero, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	return s.source.reservePlan(ctx, operation, plan.SelectionPlan, s.groups.wallet, intent, plan.Approval(), func(ctx context.Context, use custodyUse) error {
		seen := map[string]bool{}
		for _, v := range plan.groups {
			if seen[v.group] {
				continue
			}
			seen[v.group] = true
			g, found, e := s.groups.store.lookup(ctx, v.group)
			if e != nil {
				return e
			}
			if !found {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if e = s.groups.withOwnedGroupKey(ctx, use, g, func(context.Context, *native.MasterSeed, *native.SecretKey, *native.PublicKey) error { return nil }); e != nil {
				return e
			}
		}
		return nil
	})
}
func (s *GroupCoinSelector) Reservation(ctx context.Context, operation, claim string) (InputReservation, error) {
	if s == nil || s.source == nil {
		return InputReservation{}, walletError(sdk.INVALID_PARAMETER)
	}
	return s.source.Reservation(ctx, operation, claim)
}
func (s *GroupCoinSelector) CancelUnsigned(ctx context.Context, reservation InputReservation, authorize bool) error {
	if s == nil || s.source == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return s.source.CancelUnsigned(ctx, reservation, authorize)
}
