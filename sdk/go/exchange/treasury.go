// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"errors"
	"slices"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

type TreasuryOptions struct {
	WithdrawalOptions   WithdrawalOptions
	CustodyVerifier     *ConfiguredOfflineVerifier
	AllowedDestinations []addresses.Address
	LiquidityPolicy     LiquidityPolicy
}

// TreasuryService owns no cold wallet RPC/key handle. It borrows only the online
// registry and immutable public custody pins. OfflineCoreSigner runs separately;
// portable public requests and signed PSBT artifacts cross the custody boundary.
type TreasuryService struct {
	*WithdrawalService
	verifier  *ConfiguredOfflineVerifier
	allowed   []addresses.Address
	liquidity *LiquidityMonitor
}

func NewTreasuryService(ctx context.Context, registry *WalletRegistry, accounting *AccountingService, options TreasuryOptions) (*TreasuryService, error) {
	if registry == nil || registry.exchange == nil || accounting == nil || options.CustodyVerifier == nil || len(options.AllowedDestinations) < 1 || len(options.AllowedDestinations) > 1000 {
		return nil, invalid()
	}
	allowed := slices.Clone(options.AllowedDestinations)
	for _, address := range allowed {
		if !address.Valid() || !address.Network().Equal(registry.exchange.Identity().Network()) {
			return nil, invalid()
		}
	}
	base, e := NewWithdrawalService(ctx, registry, accounting, options.WithdrawalOptions)
	if e != nil {
		return nil, e
	}
	liquidity, e := NewLiquidityMonitor(ctx, registry, accounting.alias, options.LiquidityPolicy)
	if e != nil {
		return nil, e
	}
	service := &TreasuryService{base, options.CustodyVerifier, allowed, liquidity}
	base.purpose = "TREASURY_OUT"
	base.extraGate = func(ctx context.Context, row WithdrawalRecord, _ bool) error {
		approved, e := row.Approved()
		if e != nil {
			return e
		}
		custody, ok := approved["custody_id"].(string)
		if !ok {
			return invalid()
		}
		digest, ok := approved["manifest_digest"].(string)
		if !ok {
			return invalid()
		}
		_, e = service.profile(ctx, custody, digest)
		return e
	}
	return service, nil
}
func (s *TreasuryService) RegisterCustody(ctx context.Context, manifest OfflineCustodyManifest, authorize bool) error {
	if s == nil || s.WithdrawalService == nil || s.verifier == nil {
		return invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return e
	}
	defer release()
	if !authorize {
		return financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if !manifest.Valid() || !manifest.options.OwnerAnchor.Network().Equal(s.registry.exchange.Identity().Network()) {
		return financial(sdk.NETWORK_MISMATCH)
	}
	if _, e = s.verifier.Verify(manifest); e != nil {
		return e
	}
	_, wallet, client, close, e := s.registry.binding(ctx, s.accounting.alias)
	if e != nil {
		return e
	}
	defer close()
	validator, e := addresses.NewClient(client)
	if e != nil {
		return e
	}
	for _, address := range manifest.options.Addresses {
		recognized, e := validator.Validate(ctx, address)
		if e != nil {
			return e
		}
		if !recognized.CoreValid {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		info, e := wallet.AddressInfo(ctx, address)
		if e != nil {
			return e
		}
		if info["ismine"] != false {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	return s.store.BindCustodyProfile(ctx, s.instance, manifest, s.verifier)
}
func (s *TreasuryService) profile(ctx context.Context, custody, digest string) (OfflineCustodyManifest, error) {
	profile, found, e := s.store.CustodyProfile(ctx, s.instance, custody)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	if !found || digest != "" && profile.Digest != digest {
		return OfflineCustodyManifest{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	record, e := profile.Record()
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	manifest, e := manifestFrom(record, s.registry.exchange.Identity().Network())
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	verification, e := s.verifier.Verify(manifest)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	saved, e := profile.Verification()
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	if !sameCanonical(verification, saved) {
		return OfflineCustodyManifest{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return manifest, nil
}
func (s *TreasuryService) terms(ctx context.Context, operation, custody string, destination addresses.Address, amount amounts.Amount, limits amounts.FeeLimits, direction string, evidence any) (map[string]any, error) {
	if identifiers(operation, custody) != nil || amount.Units() == 0 || !limits.Valid() || !destination.Valid() || direction != "HOT_TO_COLD" && direction != "COLD_TO_HOT" {
		return nil, invalid()
	}
	budget, e := amount.Add(limits.MaximumFee())
	if e != nil {
		return nil, e
	}
	if amount.Compare(s.limits.MaximumTransaction) > 0 || budget.Compare(s.limits.MaximumPending) > 0 {
		return nil, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	profile, e := s.profile(ctx, custody, "")
	if e != nil {
		return nil, e
	}
	binding, e := s.registry.Select(ctx, "hot", s.accounting.alias)
	if e != nil {
		return nil, e
	}
	if direction == "HOT_TO_COLD" && (!containsAddress(s.allowed, destination) || !containsAddress(profile.options.Addresses, destination)) {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if direction == "COLD_TO_HOT" && destination.String() != binding.Anchor {
		return nil, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if !destination.Network().Equal(s.registry.exchange.Identity().Network()) {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	purpose, change := "TREASURY_OUT", binding.Anchor
	if direction == "COLD_TO_HOT" {
		purpose, change = "TREASURY_IN", profile.options.OwnerAnchor.String()
	}
	scope, e := NetworkScope(destination.Network())
	if e != nil {
		return nil, e
	}
	return s.approve(ctx, map[string]any{"operation_id": operation, "instance": s.instance, "purpose": purpose, "direction": direction, "custody_id": custody, "manifest_digest": profile.Digest(), "genesis": destination.Network().GenesisHash(), "node": s.registry.exchange.NodeID(), "wallet_alias": s.accounting.alias, "scope": scope, "destination": destination.String(), "script": hex.EncodeToString(destination.ScriptPubKey()), "units": amount.Units(), "maximum_network_fee": limits.MaximumFee().Units(), "maximum_rate": []any{limits.MaximumRate().Numerator(), limits.MaximumRate().Denominator()}, "change": change, "customer_charge": 0, "policy": s.approvalID}, evidence)
}

type TreasuryAuthorization struct {
	OperationID, CustodyID string
	Destination            addresses.Address
	Amount                 amounts.Amount
	FeeLimits              amounts.FeeLimits
	ApprovalEvidence       any
	Authorize              bool
}

func (s *TreasuryService) Authorize(ctx context.Context, request TreasuryAuthorization) (WithdrawalObservation, error) {
	if s == nil || s.WithdrawalService == nil {
		return WithdrawalObservation{}, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	if !request.Authorize {
		return WithdrawalObservation{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	approved, e := s.terms(ctx, request.OperationID, request.CustodyID, request.Destination, request.Amount, request.FeeLimits, "HOT_TO_COLD", request.ApprovalEvidence)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	liquidity, e := s.liquidity.Observe(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	budget, e := request.Amount.Add(request.FeeLimits.MaximumFee())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if liquidity.Available == nil || liquidity.Available.Units() < budget.Units() || liquidity.Available.Units()-budget.Units() < s.liquidity.policy.Minimum.Units() {
		return WithdrawalObservation{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	payload, e := Canonical(approved)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	_, _, close, e := s.wallet(ctx, WithdrawalRecord{operation: request.OperationID, approved: payload}, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	close()
	row, e := s.store.AuthorizeTreasury(ctx, s.instance, request.OperationID, approved)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}

type ReplenishmentRequest struct {
	OperationID, CustodyID string
	Amount                 amounts.Amount
	FeeLimits              amounts.FeeLimits
	ApprovalEvidence       any
	Authorize              bool
}

func (s *TreasuryService) RequestReplenishment(ctx context.Context, request ReplenishmentRequest) (TreasuryEnvelope, error) {
	if s == nil || s.WithdrawalService == nil {
		return TreasuryEnvelope{}, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	defer release()
	if !request.Authorize {
		return TreasuryEnvelope{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if e = s.store.RequireExecutionEnabled(ctx, s.instance); e != nil {
		return TreasuryEnvelope{}, e
	}
	if _, e = s.accounting.RequireReady(ctx); e != nil {
		return TreasuryEnvelope{}, e
	}
	binding, e := s.registry.Select(ctx, "hot", s.accounting.alias)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	target, e := addresses.Parse(binding.Anchor, s.registry.exchange.Identity().Network())
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if e = s.store.ProtectInternalDestination(ctx, s.instance, s.accounting.alias, target); e != nil {
		return TreasuryEnvelope{}, e
	}
	approved, e := s.terms(ctx, request.OperationID, request.CustodyID, target, request.Amount, request.FeeLimits, "COLD_TO_HOT", request.ApprovalEvidence)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if _, e = s.store.AuthorizeTreasury(ctx, s.instance, request.OperationID, approved); e != nil {
		return TreasuryEnvelope{}, e
	}
	return NewTreasuryEnvelope(approved)
}
func (s *TreasuryService) inRow(ctx context.Context, claim OperationClaim, states []string) (WithdrawalRecord, error) {
	row, e := s.row(ctx, claim, states)
	if e != nil {
		return row, e
	}
	approved, e := row.Approved()
	if e != nil {
		return row, e
	}
	if approved["purpose"] != "TREASURY_IN" || approved["wallet_alias"] != s.accounting.alias {
		return row, financial(sdk.NETWORK_MISMATCH)
	}
	custody, ok := approved["custody_id"].(string)
	if !ok {
		return row, invalid()
	}
	digest, ok := approved["manifest_digest"].(string)
	if !ok {
		return row, invalid()
	}
	_, e = s.profile(ctx, custody, digest)
	return row, e
}
func (s *TreasuryService) ClaimReplenishment(ctx context.Context, operation string) (OperationClaim, error) {
	if s == nil || s.WithdrawalService == nil {
		return OperationClaim{}, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return OperationClaim{}, e
	}
	defer release()
	if e = s.store.RequireExecutionEnabled(ctx, s.instance); e != nil {
		return OperationClaim{}, e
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
	if approved["purpose"] != "TREASURY_IN" || approved["wallet_alias"] != s.accounting.alias {
		return OperationClaim{}, financial(sdk.DUPLICATE_OPERATION)
	}
	custody, ok := approved["custody_id"].(string)
	if !ok {
		return OperationClaim{}, invalid()
	}
	digest, ok := approved["manifest_digest"].(string)
	if !ok {
		return OperationClaim{}, invalid()
	}
	if _, e = s.profile(ctx, custody, digest); e != nil {
		return OperationClaim{}, e
	}
	if _, e = s.accounting.RequireReady(ctx); e != nil {
		return OperationClaim{}, e
	}
	return s.store.ClaimWithdrawal(ctx, s.instance, operation)
}
func (s *TreasuryService) ImportReplenishment(ctx context.Context, claim OperationClaim, envelope TreasuryEnvelope, authorize bool) (out WithdrawalObservation, err error) {
	if s == nil || s.WithdrawalService == nil {
		return out, invalid()
	}
	ctx, release, err := s.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if !authorize {
		return out, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if e := s.store.RequireExecutionEnabled(ctx, s.instance); e != nil {
		return out, e
	}
	row, e := s.inRow(ctx, claim, []string{"CLAIMED"})
	if e != nil {
		return out, e
	}
	approved, e := row.Approved()
	if e != nil {
		return out, e
	}
	artifact, e := envelope.Record()
	if e != nil {
		return out, e
	}
	digest, e := recordDigest(approved)
	if e != nil {
		return out, e
	}
	if artifact["operation_id"] != claim.operation || artifact["manifest_digest"] != approved["manifest_digest"] || artifact["request_digest"] != digest {
		return out, financial(sdk.DUPLICATE_OPERATION)
	}
	_, _, client, close, e := s.registry.binding(ctx, s.accounting.alias)
	if e != nil {
		return out, e
	}
	defer close()
	tx, e := transactions.New(client, s.registry.journal)
	if e != nil {
		return out, e
	}
	psbt, ok := artifact["psbt"].(string)
	if !ok {
		return out, invalid()
	}
	final, e := tx.PSBTFinalize(ctx, psbt)
	if e != nil {
		return out, e
	}
	if final.Complete == nil || !*final.Complete || final.Transaction == nil {
		return out, financial(sdk.TRANSACTION_POLICY_REJECTED)
	}
	transaction := *final.Transaction
	profile, e := s.profile(ctx, approved["custody_id"].(string), approved["manifest_digest"].(string))
	if e != nil {
		return out, e
	}
	scripts := map[string]bool{}
	for _, address := range profile.options.Addresses {
		scripts[hex.EncodeToString(address.ScriptPubKey())] = true
	}
	tip, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return out, e
	}
	spent, e := tx.SpentOutputs(ctx, transaction)
	if e != nil {
		return out, e
	}
	utxo, e := blockchain.NewUTXO(client)
	if e != nil {
		return out, e
	}
	candidates := make([]InputCandidate, 0, len(spent))
	for _, output := range spent {
		observed, e := utxo.Lookup(ctx, output.Outpoint(), true)
		if e != nil {
			return out, e
		}
		script := hex.EncodeToString(output.Script())
		if !scripts[script] || observed.State != blockchain.Unspent || observed.Confirmations == nil || *observed.Confirmations < 1 || observed.Coinbase == nil || *observed.Coinbase && *observed.Confirmations < 101 || observed.BestBlockHash.String() != tip || observed.Amount == nil || *observed.Amount != output.Amount() || observed.Script == nil || hex.EncodeToString(observed.Script.Raw()) != script {
			return out, financial(sdk.RECONCILIATION_REQUIRED)
		}
		candidates = append(candidates, InputCandidate{TxID: output.Outpoint().Transaction.String(), Vout: output.Outpoint().Index, Amount: output.Amount(), Script: script})
	}
	records, e := candidateRecords(candidates)
	if e != nil {
		return out, e
	}
	encoded, e := Canonical(records)
	if e != nil {
		return out, e
	}
	hypothetical := row
	hypothetical.inputs = encoded
	position, e := number(artifact["change_position"])
	if e != nil {
		return out, e
	}
	mapping, e := s.verify(hypothetical, transaction, position)
	if e != nil {
		return out, e
	}
	balance, e := withdrawalBalance(hypothetical, transaction)
	if e != nil {
		return out, e
	}
	limits, e := withdrawalFees(row)
	if e != nil {
		return out, e
	}
	if e = limits.Validate(balance.Fee(), transaction.Metrics().Serialized()); e != nil {
		return out, e
	}
	measurement, e := MeasureAuthorization(transaction, candidates)
	if e != nil {
		return out, e
	}
	if transaction.Metrics().Weight() > 400000 || measurement.VerificationCost > 16000 {
		return out, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	accepted, e := tx.TestAcceptance(ctx, transaction.Raw(), limits)
	if e != nil {
		return out, e
	}
	current, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return out, e
	}
	if accepted["allowed"] != true || current != tip {
		return out, financial(sdk.TRANSACTION_POLICY_REJECTED)
	}
	if _, e = s.store.ReserveExactInputs(ctx, s.instance, claim, candidates, s.limits.MaximumPending); e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = s.hold(ctx, claim, err)
		}
	}()
	raw, txid, wtxid := hex.EncodeToString(transaction.Raw()), transaction.ID().String(), transaction.WitnessID().String()
	fee := balance.Fee()
	update := WithdrawalUpdate{Raw: &raw, Fee: &fee, TxID: &txid, WitnessTxID: &wtxid, ChangePosition: &position, Mapping: mapping}
	for _, transition := range [][2]string{{"RESERVED", "CONSTRUCTED"}, {"CONSTRUCTED", "FUNDED"}, {"FUNDED", "SIGNED"}, {"SIGNED", "VALIDATED"}} {
		if _, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{transition[0]}, transition[1], update); e != nil {
			return out, e
		}
	}
	row, _, e = s.store.Withdrawal(ctx, s.instance, claim.operation)
	if e != nil {
		return out, e
	}
	return withdrawalView(row)
}
func (s *TreasuryService) receipt(ctx context.Context, claim OperationClaim) error {
	row, found, e := s.store.Withdrawal(ctx, s.instance, claim.operation)
	if e != nil {
		return e
	}
	if !found {
		return financial(sdk.DUPLICATE_OPERATION)
	}
	if e = withdrawalOwner(row, claim, []string{"SUBMISSION_PREPARED", "SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"}); e != nil {
		return e
	}
	mapping, e := row.Mapping()
	if e != nil {
		return e
	}
	list, ok := mapping.([]any)
	if !ok || len(list) != 1 {
		return financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	recipient, ok := list[0].(map[string]any)
	if !ok {
		return invalid()
	}
	index, e := number(recipient["vout"])
	if e != nil || index < 0 || index > 4294967295 {
		return invalid()
	}
	units, e := validatedAmount(recipient["units"])
	if e != nil {
		return e
	}
	amount, _ := amounts.New(units)
	script, ok := recipient["script"].(string)
	if !ok {
		return invalid()
	}
	tip, height, _, e := s.accounting.monitor.accounting(ctx)
	if e != nil {
		return e
	}
	client := s.accounting.monitor.client
	value, e := callObject(ctx, client, "gettransaction", []any{row.txid})
	count := int64(0)
	if e != nil {
		var typed *sdk.Error
		if !errors.As(e, &typed) {
			return e
		}
		code, ok := typed.CoreRPCCode()
		if !ok || code != -5 {
			return e
		}
	} else {
		raw, e := rpc.HexBytes(value["hex"], transactions.MaxRawBytes)
		if e != nil {
			return e
		}
		transaction, e := transactions.Decode(raw, transactions.Limits{MaximumBytes: transactions.MaxRawBytes})
		if e != nil {
			return e
		}
		if hex.EncodeToString(transaction.Raw()) != row.raw || transaction.WitnessID().String() != row.wtxid {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		count, e = number(value["confirmations"])
		if e != nil || count < 0 {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		if count > 0 {
			block, e := rpc.HashIdentifier(value["blockhash"])
			if e != nil {
				return e
			}
			header, e := callObject(ctx, client, "getblockheader", []any{block.String()})
			if e != nil {
				return e
			}
			h, e := number(header["height"])
			if e != nil {
				return e
			}
			confirmations, e := number(header["confirmations"])
			if e != nil || confirmations != count || height-h+1 != count {
				return financial(sdk.RECONCILIATION_REQUIRED)
			}
			active, e := callHash(ctx, client, "getblockhash", []any{h})
			if e != nil {
				return e
			}
			if active != block.String() {
				return financial(sdk.RECONCILIATION_REQUIRED)
			}
		}
	}
	if count == 0 {
		utxo, e := blockchain.NewUTXO(client)
		if e != nil {
			return e
		}
		txid, e := transactions.ParseTransactionID(row.txid)
		if e != nil {
			return e
		}
		output, e := utxo.Lookup(ctx, transactions.Outpoint{Transaction: txid, Index: uint32(index)}, true)
		if e != nil {
			return e
		}
		if output.State != blockchain.Unspent || output.BestBlockHash.String() != tip || output.Amount == nil || *output.Amount != amount || output.Script == nil || hex.EncodeToString(output.Script.Raw()) != script || output.Confirmations == nil {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		count = *output.Confirmations
	}
	current, e := callHash(ctx, client, "getbestblockhash", nil)
	if e != nil {
		return e
	}
	if current != tip {
		return financial(sdk.REORGANIZATION_DETECTED)
	}
	return s.store.RecordTreasuryReceipt(ctx, s.instance, claim, RecipientReceipt{TxID: row.txid, Tip: tip, Amount: amount, Script: script, Vout: uint32(index), Confirmations: count})
}
func (s *TreasuryService) receiptOrHold(ctx context.Context, claim OperationClaim) error {
	if e := s.receipt(ctx, claim); e != nil {
		held := s.hold(ctx, claim, e)
		wrapped, _ := sdk.New(sdk.RECONCILIATION_REQUIRED, sdk.Options{Outcome: m.Ambiguous, ReconciliationRequired: true, FinanciallySensitive: true, Cause: held})
		return wrapped
	}
	return nil
}
func (s *TreasuryService) Broadcast(ctx context.Context, claim OperationClaim, authorize bool) (WithdrawalObservation, error) {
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
func (s *TreasuryService) BroadcastReplenishment(ctx context.Context, claim OperationClaim, authorize bool) (out WithdrawalObservation, err error) {
	if s == nil || s.WithdrawalService == nil {
		return out, invalid()
	}
	ctx, release, err := s.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if !authorize {
		return out, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if e := s.store.RequireExecutionEnabled(ctx, s.instance); e != nil {
		return out, e
	}
	row, e := s.inRow(ctx, claim, []string{"VALIDATED"})
	if e != nil {
		return out, e
	}
	if _, e = s.accounting.RequireReady(ctx); e != nil {
		return out, e
	}
	_, _, client, close, e := s.registry.binding(ctx, s.accounting.alias)
	if e != nil {
		return out, e
	}
	defer close()
	tx, e := transactions.New(client, s.registry.journal)
	if e != nil {
		return out, e
	}
	raw, e := rpc.HexBytes(row.raw, transactions.MaxRawBytes)
	if e != nil {
		return out, e
	}
	transaction, e := tx.Decode(ctx, raw)
	if e != nil {
		return out, e
	}
	if transaction.ID().String() != row.txid || transaction.WitnessID().String() != row.wtxid || row.change == nil {
		return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if _, e = s.verify(row, transaction, *row.change); e != nil {
		return out, e
	}
	balance, e := withdrawalBalance(row, transaction)
	if e != nil {
		return out, e
	}
	limits, e := withdrawalFees(row)
	if e != nil {
		return out, e
	}
	if e = limits.Validate(balance.Fee(), transaction.Metrics().Serialized()); e != nil {
		return out, e
	}
	submission, e := s.journalID(claim.operation, "broadcast")
	if e != nil {
		return out, e
	}
	if _, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{"VALIDATED"}, "SUBMISSION_PREPARED", WithdrawalUpdate{Submission: &submission}); e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = s.hold(ctx, claim, err)
		}
	}()
	actual, e := tx.Broadcast(ctx, raw, transactions.FinancialOptions{Authorize: true, OperationID: submission, Limits: limits})
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = completedStageError(err)
		}
	}()
	if actual.String() != row.txid {
		return out, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	record, e := s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{"SUBMISSION_PREPARED"}, "SUBMITTED", WithdrawalUpdate{})
	if e != nil {
		return out, e
	}
	out, e = withdrawalView(record)
	if e != nil {
		return out, e
	}
	if e = s.receiptOrHold(ctx, claim); e != nil {
		out.State = "RECONCILIATION_REQUIRED"
		return out, e
	}
	return out, nil
}
func (s *TreasuryService) Reconcile(ctx context.Context, claim OperationClaim) (out WithdrawalObservation, err error) {
	if s == nil || s.WithdrawalService == nil {
		return out, invalid()
	}
	ctx, release, err := s.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	row, found, e := s.store.Withdrawal(ctx, s.instance, claim.operation)
	if e != nil {
		return out, e
	}
	if !found {
		return out, financial(sdk.DUPLICATE_OPERATION)
	}
	approved, e := row.Approved()
	if e != nil {
		return out, e
	}
	if approved["purpose"] != "TREASURY_IN" {
		out, e = s.WithdrawalService.Reconcile(ctx, claim)
		if e != nil {
			return out, e
		}
		if out.State == "SUBMITTED" || out.State == "CONFIRMED" {
			if e = s.receiptOrHold(ctx, claim); e != nil {
				out.State = "RECONCILIATION_REQUIRED"
				return out, e
			}
		}
		return out, nil
	}
	row, e = s.inRow(ctx, claim, []string{"SUBMISSION_PREPARED", "SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"})
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			err = s.hold(ctx, claim, err)
		}
	}()
	_, _, client, close, e := s.registry.binding(ctx, s.accounting.alias)
	if e != nil {
		return out, e
	}
	defer close()
	tx, e := transactions.New(client, s.registry.journal)
	if e != nil {
		return out, e
	}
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
	var evidence *transactions.JournalRecord
	if row.submission != "" {
		evidence, e = s.registry.journal.Evidence(ctx, row.submission)
		if e != nil {
			return out, e
		}
	}
	if evidence == nil || evidence.Kind != "broadcast" || evidence.Evidence()["raw"] != row.raw {
		return held()
	}
	status, e := tx.Reconcile(ctx, row.submission)
	if e != nil {
		return out, e
	}
	if status != transactions.MempoolObserved && status != transactions.Confirmed || row.state == "CONFIRMED" && status != transactions.Confirmed {
		return held()
	}
	if e = s.receipt(ctx, claim); e != nil {
		return out, e
	}
	target := "SUBMITTED"
	if status == transactions.Confirmed {
		target = "CONFIRMED"
	}
	if row.state != target {
		row, e = s.store.TransitionWithdrawal(ctx, s.instance, claim, []string{row.state}, target, WithdrawalUpdate{})
		if e != nil {
			return out, e
		}
	} else {
		row, e = s.store.ConfirmWithdrawalObservation(ctx, s.instance, claim, target)
		if e != nil {
			return out, e
		}
	}
	return withdrawalView(row)
}
func (s *TreasuryService) RecoverReplenishment(ctx context.Context, operation string, authorize bool) (OperationClaim, error) {
	if s == nil || s.WithdrawalService == nil {
		return OperationClaim{}, invalid()
	}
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
	if approved["purpose"] != "TREASURY_IN" || approved["node"] != s.registry.exchange.NodeID() || !sameCanonical(approved["scope"], scope) || approved["wallet_alias"] != s.accounting.alias {
		return OperationClaim{}, financial(sdk.NETWORK_MISMATCH)
	}
	if _, _, _, e = s.accounting.monitor.accounting(ctx); e != nil {
		return OperationClaim{}, e
	}
	if _, e = s.profile(ctx, approved["custody_id"].(string), approved["manifest_digest"].(string)); e != nil {
		return OperationClaim{}, e
	}
	return s.store.RecoverSubmissionClaim(ctx, s.instance, row)
}
