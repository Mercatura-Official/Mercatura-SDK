// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

type ownedWalletProvider struct{ *syntheticChain }

func (p *ownedWalletProvider) PreviousOutput(ctx context.Context, point id.Outpoint, block *id.BlockHash) (PreviousOutputEvidence, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, b := range p.blocks {
		for i := 0; i < b.TransactionCount(); i++ {
			transaction, e := b.Transaction(i)
			if e != nil {
				return PreviousOutputEvidence{}, e
			}
			if transaction.ID() == point.Transaction {
				outputs := transaction.Outputs()
				if uint64(point.Index) >= uint64(len(outputs)) {
					return PreviousOutputEvidence{Availability: Absent, Transaction: transaction}, nil
				}
				return PreviousOutputEvidence{Present, outputs[point.Index], transaction, "OWNED_SYNTHETIC_PREVIOUS_TRANSACTION"}, nil
			}
		}
	}
	return PreviousOutputEvidence{Availability: Unknown}, nil
}
func (p *ownedWalletProvider) Unspent(ctx context.Context, point id.Outpoint) (blockchain.UTXOObservation, error) {
	status, e := p.Status(ctx)
	if e != nil {
		return blockchain.UTXOObservation{}, e
	}
	historical, e := p.PreviousOutput(ctx, point, nil)
	if e != nil {
		return blockchain.UTXOObservation{}, e
	}
	result := blockchain.UTXOObservation{Outpoint: point, State: blockchain.UnknownUTXO, BestBlockHash: status.BlockHash}
	if historical.Availability != Present {
		return result, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	var creation int64
	for _, block := range p.blocks {
		for i := 0; i < block.TransactionCount(); i++ {
			transaction, e := block.Transaction(i)
			if e != nil {
				return result, e
			}
			if transaction.ID() == point.Transaction {
				creation = block.header.Height
			}
			for _, input := range transaction.Inputs() {
				if input.Outpoint() == point {
					result.State = blockchain.Spent
					return result, nil
				}
			}
		}
	}
	for _, tx := range p.mempool {
		for _, input := range tx.Inputs() {
			if input.Outpoint() == point {
				return result, nil
			}
		}
	}
	amount := historical.Output.Amount()
	script, e := addresses.NewScriptPubKey(historical.Output.Script())
	if e != nil {
		return result, e
	}
	coinbase := historical.Transaction.Inputs()[0].Coinbase()
	confirmations := status.Height - creation + 1
	result.State = blockchain.Unspent
	result.Amount = &amount
	result.Script = &script
	result.Coinbase = &coinbase
	result.Confirmations = &confirmations
	return result, nil
}
func independentSigningFixture(t *testing.T) (*Encrypted, *ownedWalletProvider, *StandardSigner, FundingPreview, *native.Library) {
	t.Helper()
	library := walletNative(t)
	wallet := encryptedFixture(t, library, 0)
	ctx := context.Background()
	if e := wallet.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	manager, e := NewAddressManager(wallet.state.database, wallet)
	if e != nil {
		t.Fatal(e)
	}
	receive, e := manager.Allocate(ctx, "receive", DeriveOptions{})
	if e != nil {
		t.Fatal(e)
	}
	planner, e := NewFeePlanner(wallet)
	if e != nil {
		t.Fatal(e)
	}
	change, e := planner.IssueChange(ctx, "change", 0, true)
	if e != nil {
		t.Fatal(e)
	}
	profile := wallet.state.identity.Network()
	address, e := addresses.Parse(receive.Address, profile)
	if e != nil {
		t.Fatal(e)
	}
	chain := &syntheticChain{network: profile, sequence: 1}
	foreign, _ := id.ParseTransactionID(strings.Repeat("44", 32))
	funding := syntheticTransaction(t, profile, id.Outpoint{Transaction: foreign}, address, 123)
	chain.appendBlock(t, "owned independent signing fixture", funding)
	provider := &ownedWalletProvider{chain}
	syncToCompletion(t, wallet.state.database, provider, 2, 50)
	selector, e := NewCoinSelector(wallet.state.database, provider, SelectionPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	target, _ := amounts.New(100)
	maximum, _ := amounts.New(20)
	rate, _ := amounts.NewFeeRate(1, 1000)
	plan, e := selector.Plan(ctx, SelectionRequest{Target: target, FeeRate: rate, MaximumFee: maximum, BaseSize: 150})
	if e != nil {
		t.Fatal(e)
	}
	destination, _ := addresses.New(profile, 2, bytes.Repeat([]byte{2}, 32))
	fifty, _ := amounts.New(50)
	recipient, _ := wire.NewRecipient(destination, fifty)
	maxRate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, maxRate)
	preview, e := planner.Preview(ctx, plan, []wire.Recipient{recipient, recipient}, change, FundingOptions{Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	signer, e := NewStandardSigner(wallet, provider, amounts.FeeRate{})
	if e != nil {
		t.Fatal(e)
	}
	return wallet, provider, signer, preview, library
}
func TestIndependentNativeSigningExplicitApprovalOriginalEvidenceAndNoReplay(t *testing.T) {
	wallet, provider, signer, preview, library := independentSigningFixture(t)
	ctx := context.Background()
	if _, e := signer.Approve(ctx, "owned-payment", preview, false); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal(e)
	}
	reservation, e := signer.Approve(ctx, "owned-payment", preview, true)
	if e != nil || reservation.State != "CONSTRUCTED" || len(reservation.InputSequences) != 1 {
		t.Fatal(reservation, e)
	}
	if _, e = signer.Sign(ctx, reservation.Operation, reservation.Claim, false); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal(e)
	}
	payment, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
	if e != nil || payment.State() != "SIGNED" || payment.EncodedFee().Units() != 6 || len(payment.Raw()) == 0 {
		t.Fatal(payment.State(), len(payment.Raw()), e)
	}
	transaction, e := wire.Decode(payment.Raw(), wire.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	point := transaction.Inputs()[0].Outpoint()
	previous, e := provider.PreviousOutput(ctx, point, nil)
	if e != nil {
		t.Fatal(e)
	}
	spent, e := wire.NewSpentOutput(point, previous.Output.Amount(), previous.Output.Script(), nil)
	if e != nil {
		t.Fatal(e)
	}
	valid, e := crypto.VerifyStandardTransaction(ctx, library, provider.network, transaction, []wire.SpentOutput{spent})
	if e != nil || !valid {
		t.Fatal(valid, e)
	}
	if len(transaction.Outputs()) != 3 || transaction.Outputs()[0].Amount().Units() != 50 || transaction.Outputs()[1].Amount().Units() != 50 || !bytes.Equal(transaction.Outputs()[0].Script(), transaction.Outputs()[1].Script()) {
		t.Fatal("repeated outputs changed")
	}
	if _, e = signer.Sign(ctx, reservation.Operation, reservation.Claim, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("one-time signing replay", e)
	}
	if e = signer.selector.CancelUnsigned(ctx, reservation, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("signed reservation released", e)
	}
	artifacts, e := signer.signing.ArtifactPage(ctx, reservation.Operation, reservation.Claim, 0, 16)
	if e != nil || len(artifacts) != 1 {
		t.Fatal(artifacts, e)
	}
	container, e := psbt.ParseBytes(artifacts[0].Bytes())
	if e != nil {
		t.Fatal(e)
	}
	raw, e := container.FinalizeStandard(ctx, library, provider.network, psbt.FinalizeOptions{Limits: preview.limits})
	if e != nil || !bytes.Equal(raw, payment.Raw()) {
		t.Fatal("native Standard PSBT finalization changed original signed bytes", e)
	}
	if e = wallet.Lock(); e != nil {
		t.Fatal(e)
	}
	evidence, e := signer.Evidence(ctx, reservation.Operation, reservation.Claim)
	if e != nil || !bytes.Equal(evidence.Raw(), payment.Raw()) {
		t.Fatal("locked public original evidence", e)
	}
	copied := evidence.Raw()
	copied[0] ^= 1
	if bytes.Equal(copied, evidence.Raw()) {
		t.Fatal("mutable original evidence")
	}
}
