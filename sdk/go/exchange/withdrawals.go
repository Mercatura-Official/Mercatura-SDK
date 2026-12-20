// SPDX-License-Identifier: MIT
package exchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"math"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

// ApprovalPolicy receives copied immutable intent/evidence. It must honor ctx;
// implementations authorize identities only and must not execute financial work.
type ApprovalPolicy interface {
	PolicyID() string
	MinimumApprovers() int
	Approvers(context.Context, map[string]any, any) ([]string, error)
}
type ExplicitApprovalPolicy struct{}

func (ExplicitApprovalPolicy) PolicyID() string      { return "explicit-owner-authorization-v1" }
func (ExplicitApprovalPolicy) MinimumApprovers() int { return 1 }
func (ExplicitApprovalPolicy) Approvers(ctx context.Context, _ map[string]any, evidence any) ([]string, error) {
	if ctx == nil {
		return nil, invalid()
	}
	if ctx.Err() != nil {
		return nil, contextError(ctx)
	}
	if evidence != nil {
		return nil, invalid()
	}
	return []string{"explicit-owner"}, nil
}

type WithdrawalLimits struct{ MaximumTransaction, MaximumPending amounts.Amount }

func (l WithdrawalLimits) normalized() WithdrawalLimits {
	maximum, _ := amounts.New(amounts.MaxMoney)
	if l.MaximumTransaction.Units() == 0 {
		l.MaximumTransaction = maximum
	}
	if l.MaximumPending.Units() == 0 {
		l.MaximumPending = maximum
	}
	return l
}

type WithdrawalOptions struct {
	Limits         WithdrawalLimits
	ApprovalPolicy ApprovalPolicy
}
type WithdrawalObservation struct {
	OperationID, State, TxID string
	Fee                      *amounts.Amount
	mapping                  string
}

func (o WithdrawalObservation) OutputMapping() (any, error) {
	if o.mapping == "" {
		return nil, nil
	}
	return decoded(o.mapping)
}
func (o WithdrawalObservation) String() string {
	return "ExchangeWithdrawalObservation([CONTENTS REDACTED])"
}
func (o WithdrawalObservation) GoString() string { return o.String() }
func withdrawalView(row WithdrawalRecord) (WithdrawalObservation, error) {
	out := WithdrawalObservation{OperationID: row.operation, State: row.state, TxID: row.txid, mapping: row.mapping}
	if row.fee != nil {
		fee, e := amounts.New(*row.fee)
		if e != nil {
			return out, e
		}
		out.Fee = &fee
	}
	return out, nil
}

// WithdrawalService composes explicit approved Core spending with permanent
// exchange claims, reservations and submission evidence. Zero is invalid. It
// borrows resources, creates no worker and never replays an ambiguous operation.
type WithdrawalService struct {
	registry         *WalletRegistry
	accounting       *AccountingService
	store            *Store
	instance         string
	limits           WithdrawalLimits
	approval         ApprovalPolicy
	approvalID       string
	minimumApprovers int
	approvalGate     chan struct{}
	approvalPending  atomic.Int32
	purpose, role    string
	extraGate        func(context.Context, WithdrawalRecord, bool) error
	spendingReady    func(context.Context, string, bool) (bool, error)
}

func NewWithdrawalService(ctx context.Context, registry *WalletRegistry, accounting *AccountingService, options WithdrawalOptions) (*WithdrawalService, error) {
	ctx, release, e := registry.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if accounting == nil || accounting.registry != registry {
		return nil, invalid()
	}
	if e = accounting.valid(); e != nil {
		return nil, e
	}
	limits := options.Limits.normalized()
	approval := options.ApprovalPolicy
	if approval == nil {
		approval = ExplicitApprovalPolicy{}
	}
	id, count := approval.PolicyID(), approval.MinimumApprovers()
	if identifiers(id) != nil || count < 1 || count > 16 {
		return nil, invalid()
	}
	store, instance := registry.exchange.state.store, registry.exchange.Identity().InstanceID()
	if e = store.BindWithdrawalSettings(ctx, instance, map[string]any{"maximum_transaction": limits.MaximumTransaction.Units(), "maximum_pending": limits.MaximumPending.Units(), "policy_id": id, "minimum_approvers": count}); e != nil {
		return nil, e
	}
	return &WithdrawalService{registry: registry, accounting: accounting, store: store, instance: instance, limits: limits, approval: approval, approvalID: id, minimumApprovers: count, role: "hot", approvalGate: make(chan struct{}, 1)}, nil
}
func (s *WithdrawalService) valid() error {
	if s == nil || s.registry == nil || s.accounting == nil || s.store == nil || s.approval == nil || s.approvalGate == nil {
		return invalid()
	}
	return s.accounting.valid()
}
func (s *WithdrawalService) lease(ctx context.Context) (context.Context, func(), error) {
	if e := s.valid(); e != nil {
		return nil, nil, e
	}
	return s.registry.lease(ctx)
}
func (s *WithdrawalService) journalID(operation, stage string) (string, error) {
	if identifiers(operation, stage) != nil {
		return "", invalid()
	}
	digest, e := recordDigest([]any{s.instance, s.registry.exchange.NodeID(), operation, stage})
	return "sdk4-wd-" + digest, e
}
func withdrawalFees(row WithdrawalRecord) (amounts.FeeLimits, error) {
	approved, e := row.Approved()
	if e != nil {
		return amounts.FeeLimits{}, e
	}
	fee, e := validatedAmount(approved["maximum_network_fee"])
	if e != nil {
		return amounts.FeeLimits{}, e
	}
	rate, ok := approved["maximum_rate"].([]any)
	if !ok || len(rate) != 2 {
		return amounts.FeeLimits{}, invalid()
	}
	numerator, e := number(rate[0])
	if e != nil {
		return amounts.FeeLimits{}, e
	}
	denominator, e := number(rate[1])
	if e != nil {
		return amounts.FeeLimits{}, e
	}
	maximum, _ := amounts.New(fee)
	maximumRate, e := amounts.NewFeeRate(numerator, denominator)
	if e != nil {
		return amounts.FeeLimits{}, e
	}
	return amounts.NewFeeLimits(maximum, maximumRate)
}
func (s *WithdrawalService) row(ctx context.Context, claim OperationClaim, states []string) (WithdrawalRecord, error) {
	row, found, e := s.store.Withdrawal(ctx, s.instance, claim.operation)
	if e != nil {
		return row, e
	}
	if !found {
		return row, financial(sdk.DUPLICATE_OPERATION)
	}
	if e = withdrawalOwner(row, claim, states); e != nil {
		return row, e
	}
	approved, e := row.Approved()
	if e != nil {
		return row, e
	}
	scope, e := NetworkScope(s.registry.exchange.Identity().Network())
	if e != nil {
		return row, e
	}
	if approved["node"] != s.registry.exchange.NodeID() || !sameCanonical(approved["scope"], scope) {
		return row, financial(sdk.NETWORK_MISMATCH)
	}
	if _, exists := approved["members"]; exists {
		if _, e = s.store.VerifyBatchMembership(ctx, s.instance, row.operation, approved); e != nil {
			return row, e
		}
	}
	return row, nil
}
func withdrawalRequests(row WithdrawalRecord) ([]map[string]any, error) {
	approved, e := row.Approved()
	if e != nil {
		return nil, e
	}
	if _, exists := approved["members"]; exists {
		return approvedMembers(approved)
	}
	return []map[string]any{{"operation_id": row.operation, "units": approved["units"], "script": approved["script"], "destination": approved["destination"]}}, nil
}
func withdrawalInputs(row WithdrawalRecord) ([]InputCandidate, error) {
	v, e := row.Inputs()
	if e != nil {
		return nil, e
	}
	if v == nil {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok || len(list) > 1000 {
		return nil, invalid()
	}
	return candidatesFrom(list)
}
func candidatesFrom(list []any) ([]InputCandidate, error) {
	if len(list) > 1000 {
		return nil, invalid()
	}
	out := make([]InputCandidate, 0, len(list))
	for _, value := range list {
		m, ok := value.(map[string]any)
		if !ok || len(m) != 4 {
			return nil, invalid()
		}
		txid, ok := m["txid"].(string)
		if !ok {
			return nil, invalid()
		}
		script, ok := m["script"].(string)
		if !ok {
			return nil, invalid()
		}
		index, e := number(m["vout"])
		if e != nil || index < 0 || index > math.MaxUint32 {
			return nil, invalid()
		}
		units, e := validatedAmount(m["units"])
		if e != nil {
			return nil, e
		}
		a, _ := amounts.New(units)
		out = append(out, InputCandidate{txid, uint32(index), a, script})
	}
	_, e := candidateRecords(out)
	return out, e
}
func (s *WithdrawalService) checkFeeShares(row WithdrawalRecord, fee amounts.Amount) error {
	approved, e := row.Approved()
	if e != nil {
		return e
	}
	if _, exists := approved["members"]; !exists {
		return nil
	}
	members, e := approvedMembers(approved)
	if e != nil {
		return e
	}
	values := make([]FeeMember, 0, len(members))
	limits := map[string]int64{}
	for _, m := range members {
		units, e := validatedAmount(m["units"])
		if e != nil {
			return e
		}
		a, _ := amounts.New(units)
		operation := m["operation_id"].(string)
		values = append(values, FeeMember{operation, a})
		maximum, e := validatedAmount(m["maximum_network_fee"])
		if e != nil {
			return e
		}
		limits[operation] = maximum
	}
	method := "proportional"
	if value, exists := approved["fee_allocation"]; exists {
		var ok bool
		method, ok = value.(string)
		if !ok {
			return invalid()
		}
	}
	shares, e := AllocateNetworkFee(fee, values, method)
	if e != nil {
		return e
	}
	for operation, share := range shares {
		if share.Units() > limits[operation] {
			return financial(sdk.SPENDING_LIMIT_EXCEEDED)
		}
	}
	return nil
}
func (s *WithdrawalService) wallet(ctx context.Context, row WithdrawalRecord, spending bool) (*transactions.Client, *rpc.Client, func(), error) {
	empty := func() {}
	approved, e := row.Approved()
	if e != nil {
		return nil, nil, empty, e
	}
	scope, e := NetworkScope(s.registry.exchange.Identity().Network())
	if e != nil {
		return nil, nil, empty, e
	}
	if approved["node"] != s.registry.exchange.NodeID() || approved["genesis"] != s.registry.exchange.Identity().Network().GenesisHash() || !sameCanonical(approved["scope"], scope) {
		return nil, nil, empty, financial(sdk.NETWORK_MISMATCH)
	}
	purpose, _ := approved["purpose"].(string)
	if purpose != s.purpose {
		return nil, nil, empty, financial(sdk.DUPLICATE_OPERATION)
	}
	alias, ok := approved["wallet_alias"].(string)
	if !ok || alias != s.accounting.alias {
		return nil, nil, empty, financial(sdk.NETWORK_MISMATCH)
	}
	if _, e = s.registry.Select(ctx, s.role, alias); e != nil {
		return nil, nil, empty, e
	}
	_, _, client, close, e := s.registry.binding(ctx, alias)
	if e != nil {
		return nil, nil, empty, e
	}
	fail := func(e error) (*transactions.Client, *rpc.Client, func(), error) { close(); return nil, nil, empty, e }
	if !spending {
		if _, _, _, e = s.accounting.monitor.accounting(ctx); e != nil {
			return fail(e)
		}
	} else {
		if e = s.store.RequireExecutionEnabled(ctx, s.instance); e != nil {
			return fail(e)
		}
		unresolved, e := s.registry.journal.HasUnresolved(ctx)
		if e != nil {
			return fail(e)
		}
		if unresolved {
			return fail(financial(sdk.RECONCILIATION_REQUIRED))
		}
		if _, e = s.accounting.RequireReady(ctx); e != nil {
			return fail(e)
		}
		held, e := s.store.FinancialHoldExists(ctx, s.instance, alias)
		if e != nil {
			return fail(e)
		}
		if held {
			return fail(financial(sdk.FINANCIAL_READINESS_FAILED))
		}
		if _, exists := approved["members"]; exists && row.operation != "" {
			members, e := s.store.VerifyBatchMembership(ctx, s.instance, row.operation, approved)
			if e != nil {
				return fail(e)
			}
			for _, m := range members {
				if m.state != "BATCHED" {
					return fail(financial(sdk.DUPLICATE_OPERATION))
				}
			}
			if e = enforceBatchSignedLimits(ctx, s.store, s.instance, row); e != nil {
				return fail(e)
			}
		}
		requests, e := withdrawalRequests(row)
		if e != nil {
			return fail(e)
		}
		group := false
		for _, r := range requests {
			script, ok := r["script"].(string)
			if !ok {
				return fail(invalid())
			}
			group = group || strings.HasPrefix(script, "5320")
		}
		inputs, e := withdrawalInputs(row)
		if e != nil {
			return fail(e)
		}
		for _, input := range inputs {
			group = group || strings.HasPrefix(input.Script, "5320")
		}
		ready := false
		if s.spendingReady != nil {
			ready, e = s.spendingReady(ctx, alias, group)
			if e != nil {
				return fail(e)
			}
		} else {
			health, e := s.registry.Health(ctx, alias, HealthOptions{MercaWeave: group})
			if e != nil {
				return fail(e)
			}
			ready = health.WithdrawalReady
		}
		if !ready {
			return fail(financial(sdk.FINANCIAL_READINESS_FAILED))
		}
		gate, found, e := s.store.AccountingGate(ctx, s.instance, alias)
		if e != nil {
			return fail(e)
		}
		if found && gate.Status != "READY" {
			return fail(financial(sdk.FINANCIAL_READINESS_FAILED))
		}
	}
	if s.extraGate != nil {
		if e = s.extraGate(ctx, row, spending); e != nil {
			return fail(e)
		}
	}
	tx, e := transactions.New(client, s.registry.journal)
	if e != nil {
		return fail(e)
	}
	return tx, client, close, nil
}
func (s *WithdrawalService) approve(ctx context.Context, approved map[string]any, evidence any) (map[string]any, error) {
	payload, e := Canonical(evidence)
	if e != nil {
		return nil, e
	}
	copyEvidence, e := decoded(payload)
	if e != nil {
		return nil, e
	}
	raw, e := Canonical(approved)
	if e != nil {
		return nil, e
	}
	copyApproved, e := asMap(raw)
	if e != nil {
		return nil, e
	}
	if ctx == nil || s.approvalGate == nil {
		return nil, invalid()
	}
	if s.approvalPending.Add(1) > 257 {
		s.approvalPending.Add(-1)
		return nil, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer s.approvalPending.Add(-1)
	select {
	case s.approvalGate <- struct{}{}:
	case <-ctx.Done():
		return nil, contextError(ctx)
	}
	defer func() { <-s.approvalGate }()
	if s.approval.PolicyID() != s.approvalID || s.approval.MinimumApprovers() != s.minimumApprovers {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	approvers, e := s.approval.Approvers(ctx, copyApproved, copyEvidence)
	if e != nil {
		wrapped, _ := sdk.New(sdk.AMBIGUOUS_BROADCAST, sdk.Options{Cause: e})
		return nil, wrapped
	}
	if len(approvers) < s.minimumApprovers || len(approvers) > 16 {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	approvers = slices.Clone(approvers)
	sort.Strings(approvers)
	for i, approver := range approvers {
		if identifiers(approver) != nil || i > 0 && approver == approvers[i-1] {
			return nil, financial(sdk.AMBIGUOUS_BROADCAST)
		}
	}
	digest := sha256.Sum256([]byte(payload))
	approved, e = asMap(raw)
	if e != nil {
		return nil, e
	}
	approved["approvers"] = approvers
	approved["evidence_digest"] = hex.EncodeToString(digest[:])
	return approved, nil
}

type WithdrawalAuthorization struct {
	OperationID, WalletAlias string
	Destination              addresses.Address
	Amount                   amounts.Amount
	FeeLimits                amounts.FeeLimits
	CustomerCharge           amounts.Amount
	FeePolicy                FeePolicy
	ApprovalEvidence         any
	Authorize                bool
}

func (s *WithdrawalService) Authorize(ctx context.Context, request WithdrawalAuthorization) (WithdrawalObservation, error) {
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	if !request.Authorize {
		return WithdrawalObservation{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(request.OperationID, request.WalletAlias) != nil || !request.Destination.Valid() || !request.Destination.Network().Equal(s.registry.exchange.Identity().Network()) || request.Amount.Units() == 0 || !request.FeeLimits.Valid() {
		return WithdrawalObservation{}, invalid()
	}
	policy := request.FeePolicy
	if policy.FixedCharge.Units() == 0 && request.CustomerCharge.Units() != 0 {
		policy.FixedCharge = request.CustomerCharge
	}
	policy, e = policy.normalized()
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if request.CustomerCharge.Units() != 0 && request.CustomerCharge != policy.FixedCharge {
		return WithdrawalObservation{}, invalid()
	}
	debit, e := policy.CustomerDebitLimit(request.Amount, request.FeeLimits.MaximumFee())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	budget, e := request.Amount.Add(request.FeeLimits.MaximumFee())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if request.Amount.Compare(s.limits.MaximumTransaction) > 0 || budget.Compare(s.limits.MaximumPending) > 0 {
		return WithdrawalObservation{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	binding, e := s.registry.Select(ctx, "hot", request.WalletAlias)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	details := map[string]any{"genesis": request.Destination.Network().GenesisHash(), "node": s.registry.exchange.NodeID(), "wallet_alias": request.WalletAlias, "destination": request.Destination.String(), "script": hex.EncodeToString(request.Destination.ScriptPubKey()), "units": request.Amount.Units(), "maximum_network_fee": request.FeeLimits.MaximumFee().Units()}
	approved := map[string]any{}
	for key, value := range details {
		approved[key] = value
	}
	scope, e := NetworkScope(s.registry.exchange.Identity().Network())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	approved["scope"] = scope
	approved["maximum_rate"] = []any{request.FeeLimits.MaximumRate().Numerator(), request.FeeLimits.MaximumRate().Denominator()}
	approved["change"] = binding.Anchor
	approved["customer_charge"] = policy.FixedCharge.Units()
	approved["policy"] = s.approvalID
	previous, found, e := s.store.Withdrawal(ctx, s.instance, request.OperationID)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	legacy := false
	if found {
		old, e := previous.Approved()
		if e != nil {
			return WithdrawalObservation{}, e
		}
		_, current := old["fee_policy"]
		legacy = !current
		if legacy {
			oldPolicy, e := approvedFeePolicy(old)
			if e != nil {
				return WithdrawalObservation{}, e
			}
			if oldPolicy != policy {
				return WithdrawalObservation{}, financial(sdk.DUPLICATE_OPERATION)
			}
		}
	}
	if !legacy {
		record, e := policy.Record()
		if e != nil {
			return WithdrawalObservation{}, e
		}
		approved["fee_policy"] = record
		approved["maximum_customer_debit_units"] = debit.Units()
	}
	approved, e = s.approve(ctx, approved, request.ApprovalEvidence)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	text, e := Canonical(approved)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	_, client, close, e := s.wallet(ctx, WithdrawalRecord{approved: text}, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer close()
	validator, e := addresses.NewClient(client)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	observation, e := validator.Validate(ctx, request.Destination)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if !observation.CoreValid {
		return WithdrawalObservation{}, financial(sdk.NETWORK_MISMATCH)
	}
	if _, e = s.store.RecordFinancialOperation(ctx, s.instance, request.WalletAlias, request.OperationID, "WITHDRAWAL", details, policy.FixedCharge); e != nil {
		return WithdrawalObservation{}, e
	}
	row, e := s.store.AuthorizeWithdrawal(ctx, s.instance, request.OperationID, approved)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
func (s *WithdrawalService) Claim(ctx context.Context, operation string) (OperationClaim, error) {
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return OperationClaim{}, e
	}
	defer release()
	row, found, e := s.store.Withdrawal(ctx, s.instance, operation)
	if e != nil {
		return OperationClaim{}, e
	}
	if !found || row.state != "AUTHORIZED" {
		return OperationClaim{}, financial(sdk.DUPLICATE_OPERATION)
	}
	_, _, close, e := s.wallet(ctx, row, true)
	if e != nil {
		return OperationClaim{}, e
	}
	close()
	return s.store.ClaimWithdrawal(ctx, s.instance, operation)
}
func (s *WithdrawalService) Reserve(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error) {
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	row, e := s.row(ctx, claim, []string{"CLAIMED"})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	_, client, close, e := s.wallet(ctx, row, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer close()
	utxo, e := blockchain.NewUTXO(client)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	minimum := int64(1)
	page, e := utxo.WalletCandidates(ctx, blockchain.UTXOOptions{MinimumConfirmations: &minimum, MaximumOutputs: 1000, EligibleOnly: true})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	candidates := make([]InputCandidate, 0, len(page.Outputs))
	for _, u := range page.Outputs {
		candidates = append(candidates, InputCandidate{TxID: u.Outpoint.Transaction.String(), Vout: u.Outpoint.Index, Amount: u.Amount, Script: hex.EncodeToString(u.Script.Raw())})
	}
	approved, e := row.Approved()
	if e != nil {
		return WithdrawalObservation{}, e
	}
	units, e := validatedAmount(approved["units"])
	if e != nil {
		return WithdrawalObservation{}, e
	}
	fee, e := validatedAmount(approved["maximum_network_fee"])
	if e != nil {
		return WithdrawalObservation{}, e
	}
	payout, _ := amounts.New(units)
	maximum, _ := amounts.New(fee)
	required, e := payout.Add(maximum)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	row, e = s.store.ReserveWithdrawal(ctx, s.instance, claim, candidates, required, s.limits.MaximumPending)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
func (s *WithdrawalService) verify(row WithdrawalRecord, transaction transactions.Transaction, changePosition int64) ([]any, error) {
	if !transaction.Valid() || transaction.Version() != 2 || transaction.Locktime() != 0 {
		return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	selected, e := withdrawalInputs(row)
	if e != nil {
		return nil, e
	}
	points := map[string]bool{}
	for _, input := range selected {
		points[fmtPoint(input.TxID, input.Vout)] = true
	}
	inputs := transaction.Inputs()
	if len(points) != len(inputs) {
		return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	for _, input := range inputs {
		if !points[input.Outpoint().String()] || input.Sequence() != math.MaxUint32 {
			return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
		}
	}
	outputs := transaction.Outputs()
	if changePosition < -1 || changePosition >= int64(len(outputs)) {
		return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	approved, e := row.Approved()
	if e != nil {
		return nil, e
	}
	if approved["purpose"] == "CONSOLIDATION" {
		v, ok := approved["consolidation_inputs"].([]any)
		if !ok {
			return nil, invalid()
		}
		expected, e := candidatesFrom(v)
		if e != nil {
			return nil, e
		}
		left, right := largestCandidates(expected), largestCandidates(selected)
		if !slices.Equal(left, right) {
			return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
		}
	}
	changeText, ok := approved["change"].(string)
	if !ok {
		return nil, invalid()
	}
	change, e := addresses.Parse(changeText, s.registry.exchange.Identity().Network())
	if e != nil {
		return nil, e
	}
	if changePosition >= 0 && !bytes.Equal(outputs[changePosition].Script(), change.ScriptPubKey()) {
		return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	requests, e := withdrawalRequests(row)
	if e != nil {
		return nil, e
	}
	recipients := make([]transactions.Output, 0, len(outputs))
	for _, output := range outputs {
		if int64(output.Index()) != changePosition {
			recipients = append(recipients, output)
		}
	}
	if len(recipients) != len(requests) {
		return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	mapping := make([]any, 0, len(recipients))
	for i, output := range recipients {
		request := requests[i]
		units, e := validatedAmount(request["units"])
		if e != nil {
			return nil, e
		}
		script := hex.EncodeToString(output.Script())
		if units != output.Amount().Units() || request["script"] != script {
			return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
		}
		mapping = append(mapping, map[string]any{"operation_id": request["operation_id"], "vout": output.Index(), "units": units, "script": script})
	}
	return mapping, nil
}
func (s *WithdrawalService) Construct(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error) {
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	row, e := s.row(ctx, claim, []string{"RESERVED"})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	tx, _, close, e := s.wallet(ctx, row, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer close()
	selected, e := withdrawalInputs(row)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	inputs := make([]transactions.Input, 0, len(selected))
	for _, selected := range selected {
		hash, e := transactions.ParseTransactionID(selected.TxID)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		input, e := transactions.NewInput(transactions.Outpoint{Transaction: hash, Index: selected.Vout}, math.MaxUint32, nil, nil)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		inputs = append(inputs, input)
	}
	requests, e := withdrawalRequests(row)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	recipients := make([]transactions.Recipient, 0, len(requests))
	for _, r := range requests {
		text, ok := r["destination"].(string)
		if !ok {
			return WithdrawalObservation{}, invalid()
		}
		address, e := addresses.Parse(text, s.registry.exchange.Identity().Network())
		if e != nil {
			return WithdrawalObservation{}, e
		}
		units, e := validatedAmount(r["units"])
		if e != nil {
			return WithdrawalObservation{}, e
		}
		amount, _ := amounts.New(units)
		recipient, e := transactions.NewRecipient(address, amount)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		recipients = append(recipients, recipient)
	}
	approved, e := row.Approved()
	if e != nil {
		return WithdrawalObservation{}, e
	}
	var transaction transactions.Transaction
	if _, batch := approved["members"]; batch {
		transaction, e = tx.ConstructOrdered(ctx, inputs, recipients, 0)
	} else {
		transaction, e = tx.Construct(ctx, inputs, recipients, 0, false)
	}
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if _, e = s.verify(row, transaction, -1); e != nil {
		return WithdrawalObservation{}, e
	}
	raw := hex.EncodeToString(transaction.Raw())
	row, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{"RESERVED"}, "CONSTRUCTED", WithdrawalUpdate{Raw: &raw})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
func (s *WithdrawalService) hold(ctx context.Context, claim OperationClaim, cause error) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if e := s.store.HoldWithdrawal(cleanup, s.instance, claim); e != nil {
		return errors.Join(cause, e)
	}
	return cause
}
func completedStageError(cause error) error {
	code := sdk.STORAGE_ERROR
	var typed *sdk.Error
	if errors.As(cause, &typed) {
		code = typed.Code()
	}
	e, _ := sdk.New(code, sdk.Options{Outcome: m.Completed, ReconciliationRequired: true, FinanciallySensitive: true, Cause: cause})
	return e
}
func (s *WithdrawalService) Fund(ctx context.Context, claim OperationClaim, rate amounts.FeeRate, authorize bool) (out WithdrawalObservation, err error) {
	ctx, release, err := s.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if !authorize {
		return out, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	row, e := s.row(ctx, claim, []string{"CONSTRUCTED"})
	if e != nil {
		return out, e
	}
	tx, _, close, e := s.wallet(ctx, row, true)
	if e != nil {
		return out, e
	}
	defer close()
	limits, e := withdrawalFees(row)
	if e != nil {
		return out, e
	}
	comparison, e := rate.Compare(limits.MaximumRate())
	if e != nil || comparison > 0 {
		return out, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	defer func() {
		if err != nil {
			err = s.hold(ctx, claim, err)
		}
	}()
	approved, e := row.Approved()
	if e != nil {
		return out, e
	}
	change, e := addresses.Parse(approved["change"].(string), s.registry.exchange.Identity().Network())
	if e != nil {
		return out, e
	}
	raw, e := hex.DecodeString(row.raw)
	if e != nil {
		return out, e
	}
	operation, e := s.journalID(claim.operation, "fund")
	if e != nil {
		return out, e
	}
	funded, e := tx.Fund(ctx, raw, transactions.FundingOptions{FinancialOptions: transactions.FinancialOptions{Authorize: true, OperationID: operation, Limits: limits}, Change: change, Rate: rate, AddInputs: false})
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = completedStageError(err)
		}
	}()
	mapping, e := s.verify(row, funded.Transaction, funded.ChangePosition)
	if e != nil {
		return out, e
	}
	if e = s.checkFeeShares(row, funded.Fee); e != nil {
		return out, e
	}
	text := hex.EncodeToString(funded.Transaction.Raw())
	row, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{"CONSTRUCTED"}, "FUNDED", WithdrawalUpdate{Raw: &text, Fee: &funded.Fee, ChangePosition: &funded.ChangePosition, Mapping: mapping})
	if e != nil {
		return out, e
	}
	return withdrawalView(row)
}
func (s *WithdrawalService) Sign(ctx context.Context, claim OperationClaim, authorize bool) (out WithdrawalObservation, err error) {
	ctx, release, err := s.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if !authorize {
		return out, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	row, e := s.row(ctx, claim, []string{"FUNDED"})
	if e != nil {
		return out, e
	}
	tx, _, close, e := s.wallet(ctx, row, true)
	if e != nil {
		return out, e
	}
	defer close()
	raw, e := hex.DecodeString(row.raw)
	if e != nil {
		return out, e
	}
	transaction, e := tx.Decode(ctx, raw)
	if e != nil {
		return out, e
	}
	if row.change == nil {
		return out, invalid()
	}
	if _, e = s.verify(row, transaction, *row.change); e != nil {
		return out, e
	}
	limits, e := withdrawalFees(row)
	if e != nil {
		return out, e
	}
	operation, e := s.journalID(claim.operation, "sign")
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = s.hold(ctx, claim, err)
		}
	}()
	signed, e := tx.Sign(ctx, raw, transactions.FinancialOptions{Authorize: true, OperationID: operation, Limits: limits})
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = completedStageError(err)
		}
	}()
	if !signed.Complete {
		return out, financial(sdk.TRANSACTION_POLICY_REJECTED)
	}
	mapping, e := s.verify(row, signed.Transaction, *row.change)
	if e != nil {
		return out, e
	}
	text, txid, wtxid := hex.EncodeToString(signed.Transaction.Raw()), signed.Transaction.ID().String(), signed.Transaction.WitnessID().String()
	row, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{"FUNDED"}, "SIGNED", WithdrawalUpdate{Raw: &text, TxID: &txid, WitnessTxID: &wtxid, Mapping: mapping})
	if e != nil {
		return out, e
	}
	return withdrawalView(row)
}
func withdrawalBalance(row WithdrawalRecord, transaction transactions.Transaction) (amounts.Balance, error) {
	inputs, e := withdrawalInputs(row)
	if e != nil {
		return amounts.Balance{}, e
	}
	values := make([]amounts.InputAmount, 0, len(inputs))
	for _, input := range inputs {
		values = append(values, amounts.InputAmount{Outpoint: fmtPoint(input.TxID, input.Vout), Amount: input.Amount})
	}
	outputs := make([]amounts.Amount, 0, len(transaction.Outputs()))
	for _, output := range transaction.Outputs() {
		outputs = append(outputs, output.Amount())
	}
	return amounts.TransactionBalance(values, outputs)
}
func (s *WithdrawalService) Validate(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error) {
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	row, e := s.row(ctx, claim, []string{"SIGNED"})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	tx, _, close, e := s.wallet(ctx, row, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer close()
	raw, e := hex.DecodeString(row.raw)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	transaction, e := tx.Decode(ctx, raw)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if row.change == nil {
		return WithdrawalObservation{}, invalid()
	}
	if _, e = s.verify(row, transaction, *row.change); e != nil {
		return WithdrawalObservation{}, e
	}
	balance, e := withdrawalBalance(row, transaction)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if row.fee == nil || *row.fee != balance.Fee().Units() {
		return WithdrawalObservation{}, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = s.checkFeeShares(row, balance.Fee()); e != nil {
		return WithdrawalObservation{}, e
	}
	limits, e := withdrawalFees(row)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	acceptance, e := tx.TestAcceptance(ctx, raw, limits)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if acceptance["allowed"] != true {
		return WithdrawalObservation{}, financial(sdk.TRANSACTION_POLICY_REJECTED)
	}
	row, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{"SIGNED"}, "VALIDATED", WithdrawalUpdate{})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
func (s *WithdrawalService) Broadcast(ctx context.Context, claim OperationClaim, authorize bool) (out WithdrawalObservation, err error) {
	ctx, release, err := s.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if !authorize {
		return out, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	row, e := s.row(ctx, claim, []string{"VALIDATED"})
	if e != nil {
		return out, e
	}
	tx, _, close, e := s.wallet(ctx, row, true)
	if e != nil {
		return out, e
	}
	defer close()
	raw, e := hex.DecodeString(row.raw)
	if e != nil {
		return out, e
	}
	transaction, e := tx.Decode(ctx, raw)
	if e != nil {
		return out, e
	}
	if row.change == nil {
		return out, invalid()
	}
	mapping, e := s.verify(row, transaction, *row.change)
	if e != nil {
		return out, e
	}
	original, e := row.Mapping()
	if e != nil {
		return out, e
	}
	if transaction.ID().String() != row.txid || transaction.WitnessID().String() != row.wtxid || !sameCanonical(mapping, original) {
		return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	balance, e := withdrawalBalance(row, transaction)
	if e != nil {
		return out, e
	}
	if e = s.checkFeeShares(row, balance.Fee()); e != nil {
		return out, e
	}
	limits, e := withdrawalFees(row)
	if e != nil {
		return out, e
	}
	if e = limits.Validate(balance.Fee(), transaction.Metrics().Serialized()); e != nil {
		return out, e
	}
	operation, e := s.journalID(claim.operation, "broadcast")
	if e != nil {
		return out, e
	}
	if _, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{"VALIDATED"}, "SUBMISSION_PREPARED", WithdrawalUpdate{Submission: &operation}); e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = s.hold(ctx, claim, err)
		}
	}()
	txid, e := tx.Broadcast(ctx, raw, transactions.FinancialOptions{Authorize: true, OperationID: operation, Limits: limits})
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = completedStageError(err)
		}
	}()
	if txid.String() != row.txid {
		return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	row, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{"SUBMISSION_PREPARED"}, "SUBMITTED", WithdrawalUpdate{})
	if e != nil {
		return out, e
	}
	return withdrawalView(row)
}
func (s *WithdrawalService) Reconcile(ctx context.Context, claim OperationClaim) (out WithdrawalObservation, err error) {
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	row, e := s.row(ctx, claim, []string{"SUBMISSION_PREPARED", "SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer func() {
		if err != nil {
			err = s.hold(ctx, claim, err)
		}
	}()
	tx, client, close, e := s.wallet(ctx, row, false)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer close()
	held := func() (WithdrawalObservation, error) {
		if e := s.store.HoldWithdrawal(ctx, s.instance, claim); e != nil {
			return WithdrawalObservation{}, e
		}
		record, _, e := s.store.Withdrawal(ctx, s.instance, claim.operation)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		return withdrawalView(record)
	}
	if row.submission == "" {
		return held()
	}
	evidence, e := s.registry.journal.Evidence(ctx, row.submission)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if evidence == nil || evidence.Kind != "broadcast" || evidence.Evidence()["raw"] != row.raw {
		return held()
	}
	value, e := callObject(ctx, client, "gettransaction", []any{row.txid})
	if e != nil {
		var typed *sdk.Error
		if errors.As(e, &typed) {
			if code, ok := typed.CoreRPCCode(); ok && code == -5 {
				return held()
			}
		}
		return WithdrawalObservation{}, e
	}
	raw, e := rpc.HexBytes(value["hex"], transactions.MaxRawBytes)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	observed, e := tx.Decode(ctx, raw)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if observed.ID().String() != row.txid || observed.WitnessID().String() != row.wtxid || hex.EncodeToString(observed.Raw()) != row.raw {
		if e = s.store.HoldWithdrawal(ctx, s.instance, claim); e != nil {
			return WithdrawalObservation{}, e
		}
		return WithdrawalObservation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	if row.change == nil {
		return WithdrawalObservation{}, invalid()
	}
	if _, e = s.verify(row, observed, *row.change); e != nil {
		return WithdrawalObservation{}, e
	}
	tip, height, _, e := s.accounting.monitor.accounting(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	count, e := number(value["confirmations"])
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if count > 0 {
		block, e := rpc.HashIdentifier(value["blockhash"])
		if e != nil {
			return WithdrawalObservation{}, e
		}
		header, e := callObject(ctx, client, "getblockheader", []any{block.String()})
		if e != nil {
			return WithdrawalObservation{}, e
		}
		confirmations, e := number(header["confirmations"])
		if e != nil {
			return WithdrawalObservation{}, e
		}
		h, e := number(header["height"])
		if e != nil || height-h+1 != count || confirmations != count {
			return WithdrawalObservation{}, financial(sdk.RECONCILIATION_REQUIRED)
		}
		active, e := callHash(ctx, client, "getblockhash", []any{h})
		if e != nil {
			return WithdrawalObservation{}, e
		}
		if active != block.String() {
			return WithdrawalObservation{}, financial(sdk.RECONCILIATION_REQUIRED)
		}
	}
	status, e := tx.Reconcile(ctx, row.submission)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	current, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if status != transactions.MempoolObserved && status != transactions.Confirmed || current != tip {
		return held()
	}
	target := "SUBMITTED"
	if status == transactions.Confirmed {
		target = "CONFIRMED"
	}
	if row.state == target {
		record, e := s.store.ConfirmWithdrawalObservation(ctx, s.instance, claim, target)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		return withdrawalView(record)
	}
	if row.state == "CONFIRMED" {
		return held()
	}
	record, e := s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{row.state}, target, WithdrawalUpdate{})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(record)
}
func (s *WithdrawalService) RecoverSubmission(ctx context.Context, operation string, authorize bool) (OperationClaim, error) {
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return OperationClaim{}, e
	}
	defer release()
	if !authorize {
		return OperationClaim{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	row, found, e := s.store.Withdrawal(ctx, s.instance, operation)
	if e != nil {
		return OperationClaim{}, e
	}
	if !found {
		return OperationClaim{}, financial(sdk.DUPLICATE_OPERATION)
	}
	approved, e := row.Approved()
	if e != nil {
		return OperationClaim{}, e
	}
	scope, e := NetworkScope(s.registry.exchange.Identity().Network())
	if e != nil {
		return OperationClaim{}, e
	}
	if approved["node"] != s.registry.exchange.NodeID() || !sameCanonical(approved["scope"], scope) {
		return OperationClaim{}, financial(sdk.NETWORK_MISMATCH)
	}
	if _, exists := approved["members"]; exists {
		if _, e = s.store.VerifyBatchMembership(ctx, s.instance, operation, approved); e != nil {
			return OperationClaim{}, e
		}
	}
	_, _, close, e := s.wallet(ctx, row, false)
	if e != nil {
		return OperationClaim{}, e
	}
	close()
	return s.store.RecoverSubmissionClaim(ctx, s.instance, row)
}
func (s *WithdrawalService) Cancel(ctx context.Context, claim OperationClaim, authorize bool) (WithdrawalObservation, error) {
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	if !authorize {
		return WithdrawalObservation{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if _, e = s.row(ctx, claim, []string{"CLAIMED", "RESERVED", "CONSTRUCTED", "FUNDED", "SIGNED", "VALIDATED"}); e != nil {
		return WithdrawalObservation{}, e
	}
	operation, e := s.journalID(claim.operation, "broadcast")
	if e != nil {
		return WithdrawalObservation{}, e
	}
	record, e := s.registry.journal.Evidence(ctx, operation)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	unresolved, e := s.registry.journal.HasUnresolved(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if record != nil || unresolved {
		return WithdrawalObservation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	if e = s.store.CancelWithdrawal(ctx, s.instance, claim); e != nil {
		return WithdrawalObservation{}, e
	}
	row, _, e := s.store.Withdrawal(ctx, s.instance, claim.operation)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
