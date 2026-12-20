// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"errors"
	"math"
	"slices"
	"time"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

// ConsolidationService explicitly transfers fixed approved inputs between owned
// registered roles. It preserves customer deposits and original transfer/receipt
// evidence. Scheduled execution needs exchange opt-in, source opt-in, an immutable
// authorized job, its due time and one permanent claim; no worker is installed.
type ConsolidationService struct {
	*WithdrawalService
	target  *AccountingService
	planner *ConsolidationPlanner
	policy  ConsolidationPolicy
}

func NewConsolidationService(ctx context.Context, registry *WalletRegistry, accounting, target *AccountingService, policy ConsolidationPolicy, options WithdrawalOptions) (*ConsolidationService, error) {
	if target == nil || target.registry != registry || accounting == nil || accounting.registry != registry {
		return nil, invalid()
	}
	if e := target.valid(); e != nil {
		return nil, e
	}
	base, e := NewWithdrawalService(ctx, registry, accounting, options)
	if e != nil {
		return nil, e
	}
	planner, e := NewConsolidationPlanner(ctx, registry, accounting.alias, target.alias, policy)
	if e != nil {
		return nil, e
	}
	service := &ConsolidationService{base, target, planner, policy.normalized()}
	base.purpose = "CONSOLIDATION"
	base.role = "deposit"
	base.spendingReady = func(ctx context.Context, alias string, group bool) (bool, error) {
		binding, _, _, close, e := registry.binding(ctx, alias)
		if e != nil {
			return false, e
		}
		close()
		health, e := registry.Health(ctx, alias, HealthOptions{MercaWeave: group})
		if e != nil {
			return false, e
		}
		return binding.Custody == "online_signer" && health.MonitoringReady && health.CoreSignerReady && health.BackupStatus == "HASH_VERIFIED", nil
	}
	base.extraGate = service.gate
	return service, nil
}
func (s *ConsolidationService) gate(ctx context.Context, row WithdrawalRecord, spending bool) error {
	approved, e := row.Approved()
	if e != nil {
		return e
	}
	if approved["purpose"] != "CONSOLIDATION" || approved["wallet_alias"] != s.accounting.alias || approved["target_alias"] != s.target.alias {
		return financial(sdk.DUPLICATE_OPERATION)
	}
	if spending && row.state != "" {
		if value, exists := approved["scheduled"]; exists {
			scheduled, ok := value.(bool)
			if !ok {
				return invalid()
			}
			if scheduled {
				deadline, e := number(approved["not_before"])
				if e != nil || deadline < 0 {
					return invalid()
				}
				if time.Now().Unix() < deadline {
					return financial(sdk.AMBIGUOUS_BROADCAST)
				}
			}
		}
	}
	if spending && (row.state == "SIGNED" || row.state == "VALIDATED") {
		return consolidationSignedLimits(row)
	}
	return nil
}
func consolidationSignedLimits(row WithdrawalRecord) error {
	approved, e := row.Approved()
	if e != nil {
		return e
	}
	limits, ok := approved["consolidation_limits"].(map[string]any)
	if !ok {
		return invalid()
	}
	serialized, e := number(limits["maximum_serialized_bytes"])
	if e != nil || serialized < 1 || serialized > transactions.MaxRawBytes {
		return invalid()
	}
	weight, e := number(limits["maximum_weight"])
	if e != nil || weight < 1 || weight > 400000 {
		return invalid()
	}
	cost, e := number(limits["maximum_verification_cost"])
	if e != nil || cost < 1 || cost > 16000 {
		return invalid()
	}
	raw, e := rpc.HexBytes(row.raw, transactions.MaxRawBytes)
	if e != nil {
		return e
	}
	transaction, e := transactions.Decode(raw, transactions.Limits{MaximumBytes: transactions.MaxRawBytes})
	if e != nil {
		return e
	}
	inputs, e := withdrawalInputs(row)
	if e != nil {
		return e
	}
	measured, e := MeasureAuthorization(transaction, inputs)
	if e != nil {
		return e
	}
	if measured.SerializedBytes > serialized || transaction.Metrics().Weight() > weight || measured.VerificationCost > cost {
		return financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	return nil
}
func (s *ConsolidationService) Preview(ctx context.Context, rate amounts.FeeRate, limits amounts.FeeLimits) (ConsolidationPreview, bool, error) {
	if s == nil || s.planner == nil {
		return ConsolidationPreview{}, false, invalid()
	}
	return s.planner.Preview(ctx, rate, limits)
}
func (s *ConsolidationService) freshInputs(ctx context.Context, values []InputCandidate) ([]InputCandidate, error) {
	optimizer, e := NewMercaWeaveOptimizer(s.registry, s.accounting.alias)
	if e != nil {
		return nil, e
	}
	_, _, _, candidates, complete, close, e := optimizer.snapshot(ctx)
	if e != nil {
		return nil, e
	}
	defer close()
	if !complete {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	byPoint := map[string]InputCandidate{}
	for _, candidate := range candidates {
		byPoint[fmtPoint(candidate.TxID, candidate.Vout)] = candidate
	}
	if _, e = candidateRecords(values); e != nil {
		return nil, e
	}
	for _, value := range values {
		candidate, exists := byPoint[fmtPoint(value.TxID, value.Vout)]
		if !exists || candidate != value {
			return nil, financial(sdk.RECONCILIATION_REQUIRED)
		}
	}
	return slices.Clone(values), nil
}

type ConsolidationAuthorization struct {
	OperationID      string
	Preview          ConsolidationPreview
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	NotBefore        *int64
	Authorize        bool
}

func (s *ConsolidationService) Authorize(ctx context.Context, request ConsolidationAuthorization) (WithdrawalObservation, error) {
	if s == nil || s.WithdrawalService == nil || s.target == nil {
		return WithdrawalObservation{}, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	preview := request.Preview
	if !request.Authorize {
		return WithdrawalObservation{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(request.OperationID) != nil || preview.source != s.accounting.alias || preview.target != s.target.alias || !preview.destination.Valid() || len(preview.inputs) < s.policy.minimumInputs || len(preview.inputs) > s.policy.maximumInputs || !request.FeeLimits.Valid() {
		return WithdrawalObservation{}, invalid()
	}
	values, e := s.freshInputs(ctx, preview.inputs)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	total := amounts.Amount{}
	for _, value := range values {
		total, e = total.Add(value.Amount)
		if e != nil {
			return WithdrawalObservation{}, e
		}
	}
	if total != preview.total {
		return WithdrawalObservation{}, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	amount, e := total.Subtract(request.FeeLimits.MaximumFee())
	if e != nil || amount.Units() == 0 {
		return WithdrawalObservation{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if amount.Compare(s.limits.MaximumTransaction) > 0 || total.Compare(s.limits.MaximumPending) > 0 {
		return WithdrawalObservation{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	source, e := s.registry.Select(ctx, "deposit", s.accounting.alias)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	target, e := s.registry.Select(ctx, "hot", s.target.alias)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	destination, e := addresses.Parse(target.Anchor, s.registry.exchange.Identity().Network())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if !destination.Equal(preview.destination) {
		return WithdrawalObservation{}, financial(sdk.NETWORK_MISMATCH)
	}
	if s.target.alias != s.accounting.alias {
		if _, e = s.target.RequireReady(ctx); e != nil {
			return WithdrawalObservation{}, e
		}
	}
	scope, e := NetworkScope(destination.Network())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	records, e := candidateRecords(values)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	approved := map[string]any{"purpose": "CONSOLIDATION", "genesis": destination.Network().GenesisHash(), "node": s.registry.exchange.NodeID(), "wallet_alias": s.accounting.alias, "target_alias": s.target.alias, "destination": destination.String(), "script": hex.EncodeToString(destination.ScriptPubKey()), "units": amount.Units(), "maximum_network_fee": request.FeeLimits.MaximumFee().Units(), "maximum_rate": []any{request.FeeLimits.MaximumRate().Numerator(), request.FeeLimits.MaximumRate().Denominator()}, "scope": scope, "change": source.Anchor, "customer_charge": 0, "policy": s.approvalID, "consolidation_inputs": records, "consolidation_limits": map[string]any{"maximum_serialized_bytes": s.policy.serialized, "maximum_weight": s.policy.weight, "maximum_verification_cost": s.policy.cost}}
	if request.NotBefore != nil {
		deadline := *request.NotBefore
		if deadline < 0 {
			return WithdrawalObservation{}, invalid()
		}
		previous, found, e := s.store.ConsolidationDeadline(ctx, s.instance, s.accounting.alias)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		if found {
			if previous > math.MaxInt64-s.policy.interval {
				return WithdrawalObservation{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
			}
			deadline = max(deadline, previous+s.policy.interval)
		}
		approved["scheduled"] = true
		approved["not_before"] = deadline
		approved["schedule_interval_seconds"] = s.policy.interval
	}
	approved, e = s.approve(ctx, approved, request.ApprovalEvidence)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	payload, e := Canonical(approved)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	inputPayload, e := Canonical(records)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	_, _, close, e := s.wallet(ctx, WithdrawalRecord{operation: request.OperationID, approved: payload, inputs: inputPayload}, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	close()
	tip, e := callHash(ctx, s.registry.exchange.state.rpc, "getbestblockhash", nil)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if tip != preview.tip {
		return WithdrawalObservation{}, financial(sdk.REORGANIZATION_DETECTED)
	}
	if e = s.store.ProtectInternalDestination(ctx, s.instance, s.target.alias, destination); e != nil {
		return WithdrawalObservation{}, e
	}
	row, e := s.store.AuthorizeInternalTransfer(ctx, s.instance, request.OperationID, approved)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
func (s *ConsolidationService) Due(ctx context.Context, limit int) ([]string, error) {
	if s == nil || s.WithdrawalService == nil {
		return nil, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	return s.store.DueConsolidations(ctx, s.instance, s.accounting.alias, time.Now().Unix(), limit)
}
func (s *ConsolidationService) RunScheduled(ctx context.Context, operation string, rate amounts.FeeRate, authorize bool) (out WithdrawalObservation, err error) {
	if s == nil || s.WithdrawalService == nil {
		return out, invalid()
	}
	ctx, release, err := s.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if !authorize || !s.policy.automatic || !s.registry.exchange.Policy().AutomaticSweeping {
		return out, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	row, found, e := s.store.Withdrawal(ctx, s.instance, operation)
	if e != nil {
		return out, e
	}
	if !found || row.state != "AUTHORIZED" {
		return out, financial(sdk.DUPLICATE_OPERATION)
	}
	approved, e := row.Approved()
	if e != nil {
		return out, e
	}
	if approved["scheduled"] != true {
		return out, financial(sdk.DUPLICATE_OPERATION)
	}
	fees, e := withdrawalFees(row)
	if e != nil {
		return out, e
	}
	comparison, e := rate.Compare(fees.MaximumRate())
	if e != nil || comparison > 0 {
		return out, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	claim, e := s.Claim(ctx, operation)
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = s.hold(ctx, claim, err)
		}
	}()
	if _, e = s.Reserve(ctx, claim); e != nil {
		return out, e
	}
	if _, e = s.Construct(ctx, claim); e != nil {
		return out, e
	}
	if _, e = s.Fund(ctx, claim, rate, true); e != nil {
		return out, e
	}
	if _, e = s.Sign(ctx, claim, true); e != nil {
		return out, e
	}
	if _, e = s.Validate(ctx, claim); e != nil {
		return out, e
	}
	return s.Broadcast(ctx, claim, true)
}
func (s *ConsolidationService) Reserve(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error) {
	if s == nil || s.WithdrawalService == nil {
		return WithdrawalObservation{}, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	row, e := s.row(ctx, claim, []string{"CLAIMED"})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	_, _, close, e := s.wallet(ctx, row, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	close()
	approved, e := row.Approved()
	if e != nil {
		return WithdrawalObservation{}, e
	}
	list, ok := approved["consolidation_inputs"].([]any)
	if !ok {
		return WithdrawalObservation{}, invalid()
	}
	values, e := candidatesFrom(list)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	values, e = s.freshInputs(ctx, values)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	units, e := validatedAmount(approved["units"])
	if e != nil {
		return WithdrawalObservation{}, e
	}
	amount, _ := amounts.New(units)
	fees, e := withdrawalFees(row)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	required, e := amount.Add(fees.MaximumFee())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	total := amounts.Amount{}
	for _, value := range values {
		total, e = total.Add(value.Amount)
		if e != nil {
			return WithdrawalObservation{}, e
		}
	}
	if total != required {
		return WithdrawalObservation{}, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	row, e = s.store.ReserveWithdrawal(ctx, s.instance, claim, values, required, s.limits.MaximumPending)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
func (s *ConsolidationService) observeTarget(ctx context.Context, claim OperationClaim) error {
	row, e := s.row(ctx, claim, []string{"SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"})
	if e != nil {
		return e
	}
	if s.accounting.alias == s.target.alias {
		return nil
	}
	tip, height, _, e := s.target.monitor.accounting(ctx)
	if e != nil {
		return e
	}
	client := s.target.monitor.client
	value, e := callObject(ctx, client, "gettransaction", []any{row.txid})
	if e != nil {
		return e
	}
	raw, e := rpc.HexBytes(value["hex"], transactions.MaxRawBytes)
	if e != nil {
		return e
	}
	transaction, e := transactions.Decode(raw, transactions.Limits{MaximumBytes: transactions.MaxRawBytes})
	if e != nil {
		return e
	}
	if value["txid"] != row.txid || hex.EncodeToString(transaction.Raw()) != row.raw || transaction.WitnessID().String() != row.wtxid || row.change == nil {
		return financial(sdk.RECONCILIATION_REQUIRED)
	}
	mapping, e := s.verify(row, transaction, *row.change)
	if e != nil {
		return e
	}
	if len(mapping) != 1 {
		return financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	count, e := number(value["confirmations"])
	if e != nil || count < 0 {
		return financial(sdk.RECONCILIATION_REQUIRED)
	}
	conflicts, ok := value["walletconflicts"].([]any)
	if !ok || len(conflicts) != 0 {
		return financial(sdk.RECONCILIATION_REQUIRED)
	}
	block := ""
	if count > 0 {
		hash, e := rpc.HashIdentifier(value["blockhash"])
		if e != nil {
			return e
		}
		block = hash.String()
		header, e := callObject(ctx, client, "getblockheader", []any{block})
		if e != nil {
			return e
		}
		h, e := number(header["height"])
		if e != nil {
			return e
		}
		confirmations, e := number(header["confirmations"])
		if e != nil || header["hash"] != block || height-h+1 != count || confirmations != count {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		active, e := callHash(ctx, client, "getblockhash", []any{h})
		if e != nil {
			return e
		}
		if active != block {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
	}
	recipient := mapping[0].(map[string]any)
	index := recipient["vout"].(uint32)
	units, e := currentInteger(recipient["units"])
	if e != nil {
		return e
	}
	amount, e := amounts.New(units)
	if e != nil {
		return e
	}
	script := recipient["script"].(string)
	if count == 0 {
		utxo, e := blockchain.NewUTXO(client)
		if e != nil {
			return e
		}
		output, e := utxo.Lookup(ctx, transactions.Outpoint{Transaction: transaction.ID(), Index: index}, true)
		if e != nil {
			return e
		}
		if output.State != blockchain.Unspent || output.Confirmations == nil || *output.Confirmations != 0 || output.Coinbase == nil || *output.Coinbase || output.BestBlockHash.String() != tip || output.Amount == nil || *output.Amount != amount || output.Script == nil || hex.EncodeToString(output.Script.Raw()) != script {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
	}
	current, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return e
	}
	if current != tip {
		return financial(sdk.REORGANIZATION_DETECTED)
	}
	return s.store.ObserveInternalReceipt(ctx, s.instance, claim, RecipientReceipt{TxID: row.txid, Amount: amount, Script: script, Vout: index, Confirmations: count, BlockHash: block})
}
func (s *ConsolidationService) receiptOrHold(ctx context.Context, claim OperationClaim) error {
	if e := s.observeTarget(ctx, claim); e != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		held := s.store.HoldWithdrawal(cleanup, s.instance, claim)
		report := s.store.RecordAccountingReport(cleanup, s.instance, s.target.alias, map[string]any{"status": "RECONCILIATION_REQUIRED", "reasons": []string{"internal_transfer_receipt_unavailable"}}, nil)
		combined := errors.Join(e, held, report)
		wrapped, _ := sdk.New(sdk.RECONCILIATION_REQUIRED, sdk.Options{Outcome: m.Ambiguous, ReconciliationRequired: true, FinanciallySensitive: true, Cause: combined})
		return wrapped
	}
	return nil
}
func (s *ConsolidationService) Broadcast(ctx context.Context, claim OperationClaim, authorize bool) (WithdrawalObservation, error) {
	if s == nil || s.WithdrawalService == nil {
		return WithdrawalObservation{}, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	result, e := s.WithdrawalService.Broadcast(ctx, claim, authorize)
	if e != nil {
		return result, e
	}
	if e = s.receiptOrHold(ctx, claim); e != nil {
		result.State = "RECONCILIATION_REQUIRED"
		return result, e
	}
	return result, nil
}
func (s *ConsolidationService) Reconcile(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error) {
	if s == nil || s.WithdrawalService == nil {
		return WithdrawalObservation{}, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	result, e := s.WithdrawalService.Reconcile(ctx, claim)
	if e != nil {
		return result, e
	}
	if result.State == "SUBMITTED" || result.State == "CONFIRMED" {
		if e = s.receiptOrHold(ctx, claim); e != nil {
			result.State = "RECONCILIATION_REQUIRED"
			return result, e
		}
	}
	return result, nil
}
