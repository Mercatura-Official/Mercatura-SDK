// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"math"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// DefaultDustRate is the pinned ordinary Core policy, not a consensus rule.
func DefaultDustRate() amounts.FeeRate { r, _ := amounts.NewFeeRate(1, 1000); return r }
func DustThreshold(address addresses.Address, rate amounts.FeeRate) (amounts.Amount, error) {
	if !address.Valid() || !rate.Valid() {
		return amounts.Amount{}, walletError(sdk.INVALID_PARAMETER)
	}
	script := address.ScriptPubKey()
	size := int64(8 + len(wire.Compact(uint64(len(script)))) + len(script) + 148)
	fee, e := rate.Fee(size)
	if e != nil {
		return amounts.Amount{}, e
	}
	if fee.Units() < 2 {
		return amounts.New(2)
	}
	return fee, nil
}

// FundingOptions requires an explicit destination for potential change and exact
// fee limits. DustRate zero selects the pinned policy; fee remainder requires
// separate consent. Sequences nil selects final (0xffffffff) input sequences.
type FundingOptions struct {
	ChangeAddress     addresses.Address
	Limits            amounts.FeeLimits
	DustRate          amounts.FeeRate
	ChangePosition    *int
	Locktime          uint32
	AllowFeeRemainder bool
	Resources         transactions.TransactionResources
	Sequences         []uint32
}

// FundingPreview is immutable public evidence. It never authorizes signing.
type FundingPreview struct {
	selection               SelectionPlan
	prepared                transactions.PreparedStandard
	recipients              []wire.Recipient
	change                  *wire.Recipient
	encodedFee, requiredFee amounts.Amount
	limits                  amounts.FeeLimits
	resources               transactions.TransactionResources
	remainder               bool
	dust                    amounts.FeeRate
}

func (p FundingPreview) Selection() SelectionPlan                { return p.selection }
func (p FundingPreview) Prepared() transactions.PreparedStandard { return p.prepared }
func (p FundingPreview) Recipients() []wire.Recipient {
	return append([]wire.Recipient(nil), p.recipients...)
}
func (p FundingPreview) Change() *wire.Recipient {
	if p.change == nil {
		return nil
	}
	v := *p.change
	return &v
}
func (p FundingPreview) EncodedFee() amounts.Amount  { return p.encodedFee }
func (p FundingPreview) RequiredFee() amounts.Amount { return p.requiredFee }

// FundStandard preserves output ordering and independently computes the exact
// fee for constructions with and without change. Sub-dust remainder is never
// silently donated to fees. This function issues no address and reserves no input.
func FundStandard(profile network.Parameters, selection SelectionPlan, recipients []wire.Recipient, options FundingOptions) (FundingPreview, error) {
	value, e := fundTransaction(profile, selection, recipients, options, func(inputs []wire.Input, change *wire.Recipient) (transactions.PreparedStandard, error) {
		var position *int
		if change != nil {
			position = options.ChangePosition
		}
		return transactions.ConstructStandard(profile, inputs, recipients, transactions.ConstructStandardOptions{Change: change, ChangePosition: position, Locktime: options.Locktime, Resources: options.Resources})
	})
	if e != nil {
		return FundingPreview{}, e
	}
	return FundingPreview{value.selection, value.prepared, value.recipients, value.change, value.encodedFee, value.requiredFee, value.limits, value.resources, value.remainder, value.dust}, nil
}

type fundingConstruction interface{ EstimatedSignedMetrics() amounts.FeeSize }
type fundedTransaction[T fundingConstruction] struct {
	selection               SelectionPlan
	prepared                T
	recipients              []wire.Recipient
	change                  *wire.Recipient
	encodedFee, requiredFee amounts.Amount
	limits                  amounts.FeeLimits
	resources               transactions.TransactionResources
	remainder               bool
	dust                    amounts.FeeRate
}

// fundTransaction keeps identical exact change/dust/remainder policy for all
// approved authorization layouts. The supplied constructor grants no authority.
func fundTransaction[T fundingConstruction](profile network.Parameters, selection SelectionPlan, recipients []wire.Recipient, options FundingOptions, constructor func([]wire.Input, *wire.Recipient) (T, error)) (fundedTransaction[T], error) {
	var result fundedTransaction[T]
	if !profile.Valid() || selection.genesis != profile.GenesisHash() || len(selection.outputs) < 1 || !selection.rate.Valid() || !options.ChangeAddress.Valid() || !options.ChangeAddress.Network().Equal(profile) || !options.Limits.Valid() || len(recipients) < 1 {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	dust := options.DustRate
	if !dust.Valid() {
		if dust.Numerator() != 0 || dust.Denominator() != 0 {
			return result, walletError(sdk.INVALID_PARAMETER)
		}
		dust = DefaultDustRate()
	}
	o := options.Resources.Options()
	if int64(len(recipients)) > o.MaximumOutputs {
		return result, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if options.ChangePosition != nil && (*options.ChangePosition < 0 || *options.ChangePosition > len(recipients)) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if options.Sequences != nil && len(options.Sequences) != len(selection.outputs) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	var target amounts.Amount
	for _, recipient := range recipients {
		if !recipient.Address().Valid() || !recipient.Address().Network().Equal(profile) {
			return result, walletError(sdk.NETWORK_MISMATCH)
		}
		threshold, e := DustThreshold(recipient.Address(), dust)
		if e != nil {
			return result, e
		}
		if recipient.Amount().Units() < threshold.Units() {
			return result, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
		target, e = target.Add(recipient.Amount())
		if e != nil {
			return result, e
		}
	}
	if target != selection.target {
		return result, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	inputs := make([]wire.Input, len(selection.outputs))
	for i, row := range selection.outputs {
		sequence := uint32(math.MaxUint32)
		if options.Sequences != nil {
			sequence = options.Sequences[i]
		}
		input, e := wire.NewInput(row.Observation.point, sequence, nil, nil)
		if e != nil {
			return result, e
		}
		inputs[i] = input
	}
	construct := func(change *wire.Recipient) (T, error) { return constructor(inputs, change) }
	plain, e := construct(nil)
	if e != nil {
		return result, e
	}
	plainFee, e := selection.rate.Fee(plain.EstimatedSignedMetrics().Effective())
	if e != nil {
		return result, e
	}
	surplus, e := selection.total.Subtract(selection.target)
	if e != nil || surplus.Units() < plainFee.Units() {
		return result, walletError(sdk.INSUFFICIENT_FUNDS)
	}
	prepared := plain
	encoded := plainFee
	required := plainFee
	var change *wire.Recipient
	if surplus != plainFee {
		one, _ := amounts.New(1)
		placeholder, e := wire.NewRecipient(options.ChangeAddress, one)
		if e != nil {
			return result, e
		}
		withChange, e := construct(&placeholder)
		if e != nil {
			return result, e
		}
		changeFee, e := selection.rate.Fee(withChange.EstimatedSignedMetrics().Effective())
		if e != nil {
			return result, e
		}
		threshold, e := DustThreshold(options.ChangeAddress, dust)
		if e != nil {
			return result, e
		}
		remaining := surplus.Units() - changeFee.Units()
		if remaining >= threshold.Units() {
			amount, e := amounts.New(remaining)
			if e != nil {
				return result, e
			}
			recipient, e := wire.NewRecipient(options.ChangeAddress, amount)
			if e != nil {
				return result, e
			}
			change = &recipient
			prepared, e = construct(change)
			if e != nil {
				return result, e
			}
			encoded = changeFee
			required = changeFee
		} else {
			if surplus.Units() > plainFee.Units() && !options.AllowFeeRemainder {
				return result, walletError(sdk.FEE_LIMIT_EXCEEDED)
			}
			encoded = surplus
		}
	}
	if encoded.Units() > selection.maximumFee.Units() {
		return result, walletError(sdk.FEE_LIMIT_EXCEEDED)
	}
	if e = options.Limits.Validate(encoded, prepared.EstimatedSignedMetrics().Effective()); e != nil {
		return result, e
	}
	return fundedTransaction[T]{selection, prepared, append([]wire.Recipient(nil), recipients...), change, encoded, required, options.Limits, options.Resources, options.AllowFeeRemainder, dust}, nil
}

// VerifySignedFees verifies exact approved construction and resource accounting.
// Cryptographic signature validation and chain eligibility are separate checks.
func VerifySignedFees(preview FundingPreview, raw []byte) (amounts.Amount, error) {
	limits := preview.resources.Options()
	signed, e := wire.Decode(raw, wire.Limits{MaximumBytes: int(limits.MaximumBytes), MaximumInputs: int(limits.MaximumInputs), MaximumOutputs: int(limits.MaximumOutputs)})
	if e != nil {
		return amounts.Amount{}, e
	}
	original := preview.prepared.Transaction()
	if !original.Valid() || signed.ID() != original.ID() || signed.Version() != original.Version() || signed.Locktime() != original.Locktime() {
		return amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	inputs, originalInputs := signed.Inputs(), original.Inputs()
	if len(inputs) != len(originalInputs) {
		return amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	for i, input := range inputs {
		other := originalInputs[i]
		if input.Outpoint() != other.Outpoint() || input.Sequence() != other.Sequence() || !bytes.Equal(input.ScriptSig(), other.ScriptSig()) {
			return amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
		witness := input.Witness()
		if len(witness) != 2 || len(witness[0]) != 3309 || len(witness[1]) != 1952 {
			return amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
	}
	outs, originalOuts := signed.Outputs(), original.Outputs()
	if len(outs) != len(originalOuts) {
		return amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	var total amounts.Amount
	for i, out := range outs {
		if !out.Equal(originalOuts[i]) {
			return amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
		total, e = total.Add(out.Amount())
		if e != nil {
			return amounts.Amount{}, e
		}
	}
	fee, e := preview.selection.total.Subtract(total)
	if e != nil {
		return amounts.Amount{}, e
	}
	metrics, e := amounts.NewFeeSize(int64(len(raw)), signed.Metrics().Stripped(), preview.prepared.VerificationCost(), 20)
	if e != nil {
		return amounts.Amount{}, e
	}
	if e = preview.resources.Validate(metrics, preview.prepared.VerificationCost()); e != nil {
		return amounts.Amount{}, e
	}
	if metrics.Serialized() != preview.prepared.EstimatedSignedMetrics().Serialized() || fee != preview.encodedFee || fee.Units() > preview.selection.maximumFee.Units() {
		return amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = preview.limits.Validate(fee, metrics.Effective()); e != nil {
		return amounts.Amount{}, e
	}
	required, e := preview.selection.rate.Fee(metrics.Effective())
	if e != nil {
		return amounts.Amount{}, e
	}
	if fee.Units() < required.Units() {
		return amounts.Amount{}, walletError(sdk.FEE_LIMIT_EXCEEDED)
	}
	return fee, nil
}

// FeePlanner borrows an independent encrypted wallet. Its previews verify that
// change is a permanently owned derived branch-one address; no signing occurs.
type FeePlanner struct {
	wallet   *Encrypted
	database *Database
}

func NewFeePlanner(wallet *Encrypted) (*FeePlanner, error) {
	if wallet == nil || wallet.state == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if _, e := wallet.Identity(); e != nil {
		return nil, e
	}
	return &FeePlanner{wallet, wallet.state.database}, nil
}
func (p *FeePlanner) IssueChange(ctx context.Context, operation string, account uint32, authorize bool) (AddressRecord, error) {
	if !authorize {
		return AddressRecord{}, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if p == nil || p.wallet == nil {
		return AddressRecord{}, walletError(sdk.INVALID_CONFIGURATION)
	}
	manager, e := NewAddressManager(p.database, p.wallet)
	if e != nil {
		return AddressRecord{}, e
	}
	return manager.Allocate(ctx, operation, DeriveOptions{Account: account, Branch: 1})
}
func (p *FeePlanner) Preview(ctx context.Context, selection SelectionPlan, recipients []wire.Recipient, change AddressRecord, options FundingOptions) (FundingPreview, error) {
	if p == nil || p.database == nil {
		return FundingPreview{}, walletError(sdk.INVALID_CONFIGURATION)
	}
	identity, e := p.database.Identity()
	if e != nil {
		return FundingPreview{}, e
	}
	if selection.walletID != identity.WalletID() {
		return FundingPreview{}, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	e = p.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+addressColumns+" FROM wallet_addresses WHERE sequence=?", change.Sequence)
		if e != nil {
			return e
		}
		stored, e := p.database.addressRecord(row)
		if e != nil {
			return e
		}
		if stored.RecordID != change.RecordID || stored.OperationID != change.OperationID || stored.KeySequence != change.KeySequence || stored.Address != change.Address || stored.Origin != change.Origin || !bytes.Equal(stored.Script, change.Script) {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		key, e := dbOne(tx, "SELECT branch,origin,state FROM wallet_keys WHERE sequence=?", stored.KeySequence)
		if e != nil {
			return e
		}
		if len(key) != 3 || key[0] != int64(1) || key[1] != "DERIVED" || key[2] != "READY" {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return nil
	})
	if e != nil {
		return FundingPreview{}, e
	}
	address, e := addresses.Parse(change.Address, identity.Network())
	if e != nil {
		return FundingPreview{}, e
	}
	if options.ChangeAddress.Valid() && !bytes.Equal(options.ChangeAddress.ScriptPubKey(), address.ScriptPubKey()) {
		return FundingPreview{}, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	options.ChangeAddress = address
	return FundStandard(identity.Network(), selection, recipients, options)
}
