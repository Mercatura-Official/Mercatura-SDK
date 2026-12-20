// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/binary"
	"math/big"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// GroupPrepared retains either a grouped/mixed construction or the Standard PQ
// alternative selected by the same planner. Zero is invalid; no authority is
// granted. Accessors return immutable values or independent copies.
type GroupPrepared struct {
	grouped  mercaweave.Prepared
	standard transactions.PreparedStandard
}

func (p GroupPrepared) Valid() bool                          { return p.grouped.Valid() || p.standard.Transaction().Valid() }
func (p GroupPrepared) Grouped() (mercaweave.Prepared, bool) { return p.grouped, p.grouped.Valid() }
func (p GroupPrepared) Standard() (transactions.PreparedStandard, bool) {
	return p.standard, p.standard.Transaction().Valid()
}
func (p GroupPrepared) Network() network.Parameters {
	if p.grouped.Valid() {
		return p.grouped.Network()
	}
	return p.standard.Network()
}
func (p GroupPrepared) Transaction() wire.Transaction {
	if p.grouped.Valid() {
		return p.grouped.Transaction()
	}
	return p.standard.Transaction()
}
func (p GroupPrepared) EstimatedSignedMetrics() amounts.FeeSize {
	if p.grouped.Valid() {
		return p.grouped.EstimatedSignedMetrics()
	}
	return p.standard.EstimatedSignedMetrics()
}
func (p GroupPrepared) VerificationCost() int64 {
	if p.grouped.Valid() {
		return p.grouped.VerificationCost()
	}
	return p.standard.VerificationCost()
}
func (p GroupPrepared) ChangeIndex() *int {
	if p.grouped.Valid() {
		return p.grouped.ChangeIndex()
	}
	return p.standard.ChangeIndex()
}
func (p GroupPrepared) RecipientIndexes() []int {
	if p.grouped.Valid() {
		return p.grouped.RecipientIndexes()
	}
	return p.standard.RecipientIndexes()
}

// GroupFundingPreview is exact immutable construction evidence, not permission
// to sign or submit. The selected resources and original input order are bound.
type GroupFundingPreview struct {
	selection               GroupSelectionPlan
	prepared                GroupPrepared
	recipients              []wire.Recipient
	change                  *wire.Recipient
	encodedFee, requiredFee amounts.Amount
	limits                  amounts.FeeLimits
	resources               transactions.TransactionResources
	remainder               bool
	dust                    amounts.FeeRate
	spent                   []wire.SpentOutput
}

func (p GroupFundingPreview) Selection() GroupSelectionPlan { return p.selection }
func (p GroupFundingPreview) Prepared() GroupPrepared       { return p.prepared }
func (p GroupFundingPreview) Recipients() []wire.Recipient {
	return append([]wire.Recipient(nil), p.recipients...)
}
func (p GroupFundingPreview) Change() *wire.Recipient {
	if p.change == nil {
		return nil
	}
	v := *p.change
	return &v
}
func (p GroupFundingPreview) EncodedFee() amounts.Amount  { return p.encodedFee }
func (p GroupFundingPreview) RequiredFee() amounts.Amount { return p.requiredFee }
func (p GroupFundingPreview) PreviousOutputs() []wire.SpentOutput {
	return append([]wire.SpentOutput(nil), p.spent...)
}

// FundGrouped shares exact dust, change and explicit remainder policy with the
// Standard PQ planner. Native work here validates public commitments only.
func FundGrouped(ctx context.Context, library *native.Library, profile network.Parameters, selection GroupSelectionPlan, recipients []wire.Recipient, spent []wire.SpentOutput, options FundingOptions) (GroupFundingPreview, error) {
	var zero GroupFundingPreview
	if ctx == nil || len(spent) != len(selection.outputs) || len(spent) < 1 {
		return zero, walletError(sdk.MISSING_PREVOUT)
	}
	if options.Resources == (transactions.TransactionResources{}) {
		options.Resources = selection.resources
	}
	if options.Resources.Options() != selection.resources.Options() {
		return zero, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	entries := map[int64]GroupInput{}
	for _, v := range selection.groups {
		if _, duplicate := entries[v.sequence]; duplicate {
			return zero, walletError(sdk.DUPLICATE_INPUT)
		}
		entries[v.sequence] = v
	}
	members := make([]mercaweave.Member, 0, len(entries))
	for i, row := range selection.outputs {
		v := spent[i]
		script := v.Script()
		entry, grouped := entries[row.Sequence]
		prefix := byte(0x52)
		if grouped {
			prefix = 0x53
		}
		if v.Outpoint() != row.Observation.point || v.Amount() != row.Observation.amount || len(script) != 34 || script[0] != prefix || script[1] != 32 {
			return zero, walletError(sdk.MISSING_PREVOUT)
		}
		if grouped {
			member, e := mercaweave.NewMember(uint32(i), entry.public, entry.nonce)
			if e != nil {
				return zero, e
			}
			members = append(members, member)
		}
	}
	if len(members) != len(entries) {
		return zero, walletError(sdk.MISSING_PREVOUT)
	}
	value, e := fundTransaction(profile, selection.SelectionPlan, recipients, options, func(inputs []wire.Input, change *wire.Recipient) (GroupPrepared, error) {
		var position *int
		if change != nil {
			position = options.ChangePosition
		}
		if len(members) == 0 {
			p, e := transactions.ConstructStandard(profile, inputs, recipients, transactions.ConstructStandardOptions{Change: change, ChangePosition: position, Locktime: options.Locktime, Resources: options.Resources})
			return GroupPrepared{standard: p}, e
		}
		p, e := mercaweave.Construct(ctx, library, profile, inputs, recipients, spent, members, mercaweave.ConstructOptions{Change: change, ChangePosition: position, Locktime: options.Locktime, Resources: options.Resources, CandidateHeight: selection.height + 1})
		return GroupPrepared{grouped: p}, e
	})
	if e != nil {
		return zero, e
	}
	return GroupFundingPreview{selection, value.prepared, value.recipients, value.change, value.encodedFee, value.requiredFee, value.limits, value.resources, value.remainder, value.dust, append([]wire.SpentOutput(nil), spent...)}, nil
}

func measureGrouped(prepared GroupPrepared, raw []byte, resources transactions.TransactionResources) (wire.Transaction, amounts.FeeSize, error) {
	var zero wire.Transaction
	var none amounts.FeeSize
	if !prepared.Valid() {
		return zero, none, walletError(sdk.INVALID_PARAMETER)
	}
	o := resources.Options()
	signed, e := wire.Decode(raw, wire.Limits{MaximumBytes: int(o.MaximumBytes), MaximumInputs: int(o.MaximumInputs), MaximumOutputs: int(o.MaximumOutputs)})
	if e != nil {
		return zero, none, e
	}
	original := prepared.Transaction()
	if signed.ID() != original.ID() || signed.Version() != original.Version() || signed.Locktime() != original.Locktime() {
		return zero, none, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	ins, originalIns := signed.Inputs(), original.Inputs()
	if len(ins) != len(originalIns) {
		return zero, none, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	type membership struct {
		group  mercaweave.AuthorizationGroup
		member mercaweave.Member
	}
	members := map[uint32]membership{}
	for _, group := range prepared.grouped.Groups() {
		for _, member := range group.Members() {
			members[member.InputIndex()] = membership{group, member}
		}
	}
	for i, input := range ins {
		old := originalIns[i]
		if input.Outpoint() != old.Outpoint() || input.Sequence() != old.Sequence() || !bytes.Equal(input.ScriptSig(), old.ScriptSig()) {
			return zero, none, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
		w := input.Witness()
		m, grouped := members[uint32(i)]
		valid := false
		if !grouped {
			valid = len(w) == 2 && len(w[0]) == 3309 && len(w[1]) == 1952
		} else if uint32(i) == m.group.Anchor() {
			valid = len(w) == 3 && len(w[0]) == 3309 && bytes.Equal(w[1], m.group.PublicKey()) && bytes.Equal(w[2], m.member.Nonce())
		} else {
			valid = len(w) == 2 && bytes.Equal(w[0], m.member.Nonce()) && bytes.Equal(w[1], binary.LittleEndian.AppendUint32(nil, m.group.Anchor()))
		}
		if !valid {
			return zero, none, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
	}
	outs, originalOuts := signed.Outputs(), original.Outputs()
	if len(outs) != len(originalOuts) {
		return zero, none, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	for i, out := range outs {
		if !out.Equal(originalOuts[i]) {
			return zero, none, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
	}
	metrics, e := amounts.NewFeeSize(int64(len(raw)), signed.Metrics().Stripped(), prepared.VerificationCost(), 20)
	if e != nil {
		return zero, none, e
	}
	if metrics != prepared.EstimatedSignedMetrics() {
		return zero, none, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = resources.Validate(metrics, metrics.SigopCost()); e != nil {
		return zero, none, e
	}
	return signed, metrics, nil
}

// VerifyGroupedFees verifies exact approved financial/layout equality. Signature
// verification and authoritative chain eligibility remain separate checks.
func VerifyGroupedFees(preview GroupFundingPreview, raw []byte) (amounts.Amount, error) {
	signed, metrics, e := measureGrouped(preview.prepared, raw, preview.resources)
	if e != nil {
		return amounts.Amount{}, e
	}
	var out amounts.Amount
	for _, v := range signed.Outputs() {
		out, e = out.Add(v.Amount())
		if e != nil {
			return amounts.Amount{}, e
		}
	}
	fee, e := preview.selection.total.Subtract(out)
	if e != nil {
		return amounts.Amount{}, e
	}
	if fee != preview.encodedFee || fee.Units() > preview.selection.maximumFee.Units() {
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

// FeeStrategyQuote explicitly labels estimated/measured container evidence.
// Neither measurement nor a quote establishes signature validity or acceptance.
type FeeStrategyQuote struct {
	Metrics                    amounts.FeeSize
	AuthorizationBytes         int64
	GroupCount, SignatureCount int
	RequiredFee                amounts.Amount
	Evidence                   string
}
type GroupCostComparison struct{ Standard, Grouped FeeStrategyQuote }

func (c GroupCostComparison) SavedBytes() int64 {
	return c.Standard.Metrics.Serialized() - c.Grouped.Metrics.Serialized()
}
func (c GroupCostComparison) SavedFeeUnits() int64 {
	return c.Standard.RequiredFee.Units() - c.Grouped.RequiredFee.Units()
}

// ByteSavingsPercent returns a new caller-owned exact rational percentage.
// Negative results are valid; a zero counterfactual size is invalid.
func (c GroupCostComparison) ByteSavingsPercent() (*big.Rat, error) {
	if c.Standard.Metrics.Serialized() < 1 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return new(big.Rat).SetFrac(new(big.Int).Mul(big.NewInt(c.SavedBytes()), big.NewInt(100)), big.NewInt(c.Standard.Metrics.Serialized())), nil
}

// FeeSavingsPercent returns an independent exact rational; false means the
// counterfactual required fee is zero and no percentage denominator exists.
func (c GroupCostComparison) FeeSavingsPercent() (*big.Rat, bool) {
	if c.Standard.RequiredFee.Units() == 0 {
		return nil, false
	}
	return new(big.Rat).SetFrac(new(big.Int).Mul(big.NewInt(c.SavedFeeUnits()), big.NewInt(100)), big.NewInt(c.Standard.RequiredFee.Units())), true
}

// CompareGroupCosts compares the same qualified container with a counterfactual
// Standard PQ layout. Savings can be negative; observedRaw nil selects estimates.
func CompareGroupCosts(prepared GroupPrepared, rate amounts.FeeRate, observedRaw []byte, resources transactions.TransactionResources) (GroupCostComparison, error) {
	var zero GroupCostComparison
	if !prepared.Valid() || !rate.Valid() {
		return zero, walletError(sdk.INVALID_PARAMETER)
	}
	metrics := prepared.EstimatedSignedMetrics()
	evidence := "ESTIMATE"
	if observedRaw != nil {
		_, m, e := measureGrouped(prepared, observedRaw, resources)
		if e != nil {
			return zero, e
		}
		metrics = m
		evidence = "MEASURED_CONTAINER_NOT_AUTHORIZATION"
	} else if e := resources.Validate(metrics, prepared.VerificationCost()); e != nil {
		return zero, e
	}
	count := len(prepared.Transaction().Inputs())
	groupCount := len(prepared.grouped.Groups())
	members := 0
	for _, g := range prepared.grouped.Groups() {
		members += len(g.Members())
	}
	standardAuth, e := amounts.AuthorizationWitnessSize(int64(count), 0, 0)
	if e != nil {
		return zero, e
	}
	standardCost, _ := amounts.AuthorizationCost(int64(count), 0, 0)
	stripped := prepared.Transaction().Metrics().Stripped()
	standard, e := amounts.NewFeeSize(stripped+2+standardAuth, stripped, standardCost, 20)
	if e != nil {
		return zero, e
	}
	groupAuth, e := amounts.AuthorizationWitnessSize(int64(count-members), int64(groupCount), int64(members))
	if e != nil {
		return zero, e
	}
	standardFee, e := rate.Fee(standard.Effective())
	if e != nil {
		return zero, e
	}
	groupFee, e := rate.Fee(metrics.Effective())
	if e != nil {
		return zero, e
	}
	return GroupCostComparison{FeeStrategyQuote{standard, standardAuth, 0, count, standardFee, "COUNTERFACTUAL_STANDARD_PQ"}, FeeStrategyQuote{metrics, groupAuth, groupCount, count - members + groupCount, groupFee, evidence}}, nil
}

// GroupFeePlanner borrows an explicitly configured group controller, including
// its public-only watch configuration. Previews retain no new private owner.
type GroupFeePlanner struct{ groups *GroupManager }

func NewGroupFeePlanner(groups *GroupManager) (*GroupFeePlanner, error) {
	if groups == nil || groups.database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if groups.library == nil {
		return nil, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	return &GroupFeePlanner{groups}, nil
}
func (p *GroupFeePlanner) IssueChange(ctx context.Context, operation string, group WalletGroup, authorize bool) (GroupAddress, error) {
	if p == nil || p.groups == nil {
		return GroupAddress{}, walletError(sdk.INVALID_PARAMETER)
	}
	g, e := p.groups.current(ctx, group)
	if e != nil {
		return GroupAddress{}, e
	}
	if g.Purpose != 1 {
		return GroupAddress{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	a, e := NewGroupAddressManager(p.groups)
	if e != nil {
		return GroupAddress{}, e
	}
	return a.Allocate(ctx, operation, group, authorize)
}
func (p *GroupFeePlanner) Preview(ctx context.Context, selection GroupSelectionPlan, recipients []wire.Recipient, spent []wire.SpentOutput, change GroupAddress, options FundingOptions) (GroupFundingPreview, error) {
	var zero GroupFundingPreview
	if p == nil || p.groups == nil {
		return zero, walletError(sdk.INVALID_CONFIGURATION)
	}
	g := p.groups
	identity, e := g.database.Identity()
	if e != nil {
		return zero, e
	}
	if change.walletID != identity.WalletID() || change.genesis != identity.Network().GenesisHash() || selection.walletID != identity.WalletID() || len(spent) != len(selection.outputs) {
		return zero, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	group, found, e := g.store.lookup(ctx, change.groupID)
	if e != nil {
		return zero, e
	}
	if !found || group.Purpose != 1 || group.State != "READY" {
		return zero, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	var record AddressRecord
	var operation string
	e = g.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+addressColumns+" FROM wallet_addresses WHERE sequence=?", change.record.Sequence)
		if e != nil {
			return e
		}
		record, e = g.database.addressRecord(row)
		if e != nil {
			return e
		}
		row, e = dbOne(tx, "SELECT operation FROM wallet_group_issuance WHERE address_sequence=? AND group_sequence=?", record.Sequence, group.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 1 {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		operation, _ = row[0].(string)
		if operation != change.distribution {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		for i, row := range selection.outputs {
			actual, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE sequence=?", row.Observation.address)
			if e != nil {
				return e
			}
			if len(actual) != 1 {
				return walletError(sdk.MISSING_PREVOUT)
			}
			script, ok := actual[0].([]byte)
			if !ok || !bytes.Equal(script, spent[i].Script()) {
				return walletError(sdk.MISSING_PREVOUT)
			}
		}
		return nil
	})
	if e != nil {
		return zero, e
	}
	manager, _ := NewGroupAddressManager(g)
	actual, e := manager.record(ctx, group, record, operation)
	if e != nil {
		return zero, e
	}
	if actual.position != change.position || actual.record.RecordID != change.record.RecordID || actual.Address() != change.Address() || !bytes.Equal(actual.Script(), change.Script()) || !bytes.Equal(actual.nonce, change.nonce) {
		return zero, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	public, e := g.library.ImportPublicKey(ctx, group.PublicKey)
	if e != nil {
		return zero, e
	}
	defer public.Close()
	genesis, e := native.GenesisFromNetwork(identity.Network())
	if e != nil {
		return zero, e
	}
	commitment, e := public.MercaWeaveCommitment(ctx, genesis, change.nonce)
	if e != nil {
		return zero, e
	}
	if !bytes.Equal(commitment, change.Script()[2:]) {
		return zero, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	address, e := addresses.Parse(change.Address(), identity.Network())
	if e != nil {
		return zero, e
	}
	if options.ChangeAddress.Valid() && !bytes.Equal(options.ChangeAddress.ScriptPubKey(), address.ScriptPubKey()) {
		return zero, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	options.ChangeAddress = address
	return FundGrouped(ctx, g.library, identity.Network(), selection, recipients, spent, options)
}
