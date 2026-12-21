// SPDX-License-Identifier: MIT
package exchange

import (
	"bytes"
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/reference"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"math"
	"slices"
)

// OfflineCoreSigner runs separately on the operator's offline custody system.
// It borrows only that explicitly selected wallet RPC/journal and holds no online
// exchange service. Constructor assertions do not constitute physical-isolation
// proof. Every signing operation rechecks networkactive=false and zero peers.
type OfflineCoreSigner struct {
	client  *rpc.Client
	journal *transactions.Journal
	wallet  *transactions.CoreWallet
	tx      *transactions.Client
	allowed []addresses.Address
}

func NewOfflineCoreSigner(client *rpc.Client, journal *transactions.Journal, allowedHotDestinations []addresses.Address, assertOfflineOperator bool) (*OfflineCoreSigner, error) {
	if !assertOfflineOperator {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if client == nil || client.Endpoint().Wallet() == "" || len(allowedHotDestinations) > 1000 {
		return nil, invalid()
	}
	allowedHotDestinations = slices.Clone(allowedHotDestinations)
	for _, address := range allowedHotDestinations {
		if !address.Valid() || !address.Network().Equal(client.Endpoint().Network()) {
			return nil, invalid()
		}
	}
	wallet, e := transactions.NewCoreWallet(client, journal)
	if e != nil {
		return nil, e
	}
	tx, e := transactions.New(client, journal)
	if e != nil {
		return nil, e
	}
	return &OfflineCoreSigner{client, journal, wallet, tx, allowedHotDestinations}, nil
}
func (s *OfflineCoreSigner) ready(ctx context.Context, group bool) error {
	if s == nil || s.client == nil || s.wallet == nil || s.tx == nil {
		return invalid()
	}
	info, e := callObject(ctx, s.client, "getnetworkinfo", nil)
	if e != nil {
		return e
	}
	version, e := number(info["version"])
	if e != nil {
		return e
	}
	connections, e := number(info["connections"])
	if e != nil || !reference.SupportsCoreVersion(version) || info["networkactive"] != false || connections != 0 {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	ready, e := s.wallet.Readiness(ctx, group)
	if e != nil {
		return e
	}
	if !ready.Ready {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return nil
}

type ExportManifestOptions struct {
	CustodyID                               string
	Anchor                                  addresses.Address
	Addresses                               []addresses.Address
	BackupPath, RecoveryTestID, OperationID string
	Authorize                               bool
}

func (s *OfflineCoreSigner) ExportManifest(ctx context.Context, options ExportManifestOptions) (OfflineCustodyManifest, error) {
	if s == nil || s.client == nil {
		return OfflineCustodyManifest{}, invalid()
	}
	if !options.Authorize {
		return OfflineCustodyManifest{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if len(options.Addresses) < 1 || len(options.Addresses) > 1000 {
		return OfflineCustodyManifest{}, invalid()
	}
	group := false
	for _, address := range options.Addresses {
		group = group || address.WitnessVersion() == 3
	}
	if e := s.ready(ctx, group); e != nil {
		return OfflineCustodyManifest{}, e
	}
	for _, address := range slices.Clone(options.Addresses) {
		if !address.Valid() || !address.Network().Equal(s.client.Endpoint().Network()) {
			return OfflineCustodyManifest{}, financial(sdk.NETWORK_MISMATCH)
		}
		info, e := s.wallet.AddressInfo(ctx, address)
		if e != nil {
			return OfflineCustodyManifest{}, e
		}
		if info["ismine"] != true || info["scriptPubKey"] != hex.EncodeToString(address.ScriptPubKey()) {
			return OfflineCustodyManifest{}, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	verifier, e := NewLocalBackupVerifier(true, 0)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	if e = verifier.Preflight(ctx, options.BackupPath); e != nil {
		return OfflineCustodyManifest{}, e
	}
	if _, e = s.wallet.Backup(ctx, options.BackupPath, transactions.WalletOperation{Authorize: true, OperationID: options.OperationID}); e != nil {
		return OfflineCustodyManifest{}, e
	}
	backup, e := verifier.Verify(ctx, options.BackupPath)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	chain, e := callObject(ctx, s.client, "getblockchaininfo", nil)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	tip, e := rpc.HashIdentifier(chain["bestblockhash"])
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	height, e := number(chain["blocks"])
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	return NewOfflineCustodyManifest(OfflineManifestOptions{CustodyID: options.CustodyID, OwnerAnchor: options.Anchor, Addresses: options.Addresses, BackupSHA256: backup.Digest, RecoveryTestID: options.RecoveryTestID, SnapshotTip: tip.String(), SnapshotHeight: height})
}

type OfflineReplenishmentOptions struct {
	Rate           amounts.FeeRate
	BackupPath     string
	InputAddresses []addresses.Address
	Authorize      bool
}

func containsAddress(values []addresses.Address, address addresses.Address) bool {
	return slices.ContainsFunc(values, func(value addresses.Address) bool { return value.Equal(address) })
}
func (s *OfflineCoreSigner) SignReplenishment(ctx context.Context, envelope TreasuryEnvelope, manifest OfflineCustodyManifest, options OfflineReplenishmentOptions) (out TreasuryEnvelope, err error) {
	if s == nil || s.client == nil {
		return TreasuryEnvelope{}, invalid()
	}
	if !options.Authorize {
		return TreasuryEnvelope{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	request, e := envelope.Record()
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if !manifest.Valid() || request["manifest_digest"] != manifest.Digest() {
		return TreasuryEnvelope{}, financial(sdk.DUPLICATE_OPERATION)
	}
	scope, e := NetworkScope(s.client.Endpoint().Network())
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if !sameCanonical(request["scope"], scope) || !manifest.options.OwnerAnchor.Network().Equal(s.client.Endpoint().Network()) {
		return TreasuryEnvelope{}, financial(sdk.NETWORK_MISMATCH)
	}
	operation, ok := request["operation_id"].(string)
	if !ok || identifiers(operation) != nil {
		return TreasuryEnvelope{}, invalid()
	}
	group := false
	for _, address := range manifest.options.Addresses {
		group = group || address.WitnessVersion() == 3
	}
	if e = s.ready(ctx, group); e != nil {
		return TreasuryEnvelope{}, e
	}
	if request["direction"] != "COLD_TO_HOT" || request["purpose"] != "TREASURY_IN" {
		return TreasuryEnvelope{}, financial(sdk.DUPLICATE_OPERATION)
	}
	text, ok := request["destination"].(string)
	if !ok {
		return TreasuryEnvelope{}, invalid()
	}
	destination, e := addresses.Parse(text, s.client.Endpoint().Network())
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if !containsAddress(s.allowed, destination) {
		return TreasuryEnvelope{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	verifier, e := NewLocalBackupVerifier(true, 0)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	backup, e := verifier.Verify(ctx, options.BackupPath)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if backup.Digest != manifest.options.BackupSHA256 {
		return TreasuryEnvelope{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	owner, e := s.wallet.AddressInfo(ctx, manifest.options.OwnerAnchor)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if owner["ismine"] != true {
		return TreasuryEnvelope{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	payload, e := Canonical(request)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	row := WithdrawalRecord{approved: payload}
	limits, e := withdrawalFees(row)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	comparison, e := options.Rate.Compare(limits.MaximumRate())
	if e != nil || comparison > 0 {
		return TreasuryEnvelope{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	units, e := validatedAmount(request["units"])
	if e != nil || units == 0 {
		return TreasuryEnvelope{}, invalid()
	}
	amount, _ := amounts.New(units)
	required, e := amount.Add(limits.MaximumFee())
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	selected := slices.Clone(options.InputAddresses)
	if selected == nil {
		selected = slices.Clone(manifest.options.Addresses)
	}
	if len(selected) < 1 || len(selected) > 1000 {
		return TreasuryEnvelope{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	allowed := map[string]bool{}
	for _, address := range selected {
		if !containsAddress(manifest.options.Addresses, address) {
			return TreasuryEnvelope{}, financial(sdk.AMBIGUOUS_BROADCAST)
		}
		allowed[hex.EncodeToString(address.ScriptPubKey())] = true
	}
	utxo, e := blockchain.NewUTXO(s.client)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	minimum := int64(1)
	page, e := utxo.WalletCandidates(ctx, blockchain.UTXOOptions{MinimumConfirmations: &minimum, MaximumOutputs: 1000, EligibleOnly: true, Addresses: selected})
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	candidates := []InputCandidate{}
	for _, output := range page.Outputs {
		script := hex.EncodeToString(output.Script.Raw())
		if allowed[script] {
			candidates = append(candidates, InputCandidate{TxID: output.Outpoint.Transaction.String(), Vout: output.Outpoint.Index, Amount: output.Amount, Script: script})
		}
	}
	chosen, e := coveringInputs(largestCandidates(candidates), required)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	inputs := make([]transactions.Input, 0, len(chosen))
	for _, candidate := range chosen {
		txid, e := transactions.ParseTransactionID(candidate.TxID)
		if e != nil {
			return TreasuryEnvelope{}, e
		}
		input, e := transactions.NewInput(transactions.Outpoint{Transaction: txid, Index: candidate.Vout}, math.MaxUint32, nil, nil)
		if e != nil {
			return TreasuryEnvelope{}, e
		}
		inputs = append(inputs, input)
	}
	recipient, e := transactions.NewRecipient(destination, amount)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	prefixHash, e := recordDigest([]any{request["scope"], request["instance"], request["node"], manifest.options.CustodyID, operation})
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	prefix := "offline-" + prefixHash
	funded, e := s.tx.PSBTFund(ctx, inputs, []transactions.Recipient{recipient}, 0, transactions.FundingOptions{FinancialOptions: transactions.FinancialOptions{Authorize: true, OperationID: prefix + "-fund", Limits: limits}, Change: manifest.options.OwnerAnchor, Rate: options.Rate, AddInputs: false})
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	// Funding has completed and its original journal result is durable. Later
	// cancellation cannot establish that the financial stage was never executed.
	defer func() {
		if err != nil {
			err = completedStageError(err)
		}
	}()
	signed, e := s.tx.PSBTProcess(ctx, funded.Encoded(), transactions.FinancialOptions{Authorize: true, OperationID: prefix + "-sign", Limits: limits})
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	final, e := s.tx.PSBTFinalize(ctx, signed.Encoded())
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if final.Complete == nil || !*final.Complete || final.Transaction == nil || funded.ChangePosition == nil {
		return TreasuryEnvelope{}, financial(sdk.TRANSACTION_POLICY_REJECTED)
	}
	transaction := *final.Transaction
	position := *funded.ChangePosition
	outputs := transaction.Outputs()
	if position < -1 || position >= int64(len(outputs)) {
		return TreasuryEnvelope{}, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	recipients := []transactions.Output{}
	for _, output := range outputs {
		if int64(output.Index()) != position {
			recipients = append(recipients, output)
		}
	}
	if len(recipients) != 1 || recipients[0].Amount() != amount || !bytes.Equal(recipients[0].Script(), destination.ScriptPubKey()) || position >= 0 && !bytes.Equal(outputs[position].Script(), manifest.options.OwnerAnchor.ScriptPubKey()) {
		return TreasuryEnvelope{}, financial(sdk.INVALID_TRANSACTION_BALANCE)
	}
	digest, e := recordDigest(request)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	return NewTreasuryEnvelope(map[string]any{"operation_id": operation, "manifest_digest": manifest.Digest(), "request_digest": digest, "psbt": signed.Encoded(), "change_position": position, "core_backed": true})
}
