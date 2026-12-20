// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"errors"
	"math"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func TestExactSelectionAndRepeatedRecipientFundingWithOwnedChange(t *testing.T) {
	d, _, p, address, _ := syncFixture(t)
	syncToCompletion(t, d, p, 2, 40)
	selector, e := NewCoinSelector(d, p, SelectionPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	target, _ := amounts.New(100)
	rate, _ := amounts.NewFeeRate(1, 1000)
	maximum, _ := amounts.New(20)
	plan, e := selector.Plan(context.Background(), SelectionRequest{Target: target, FeeRate: rate, MaximumFee: maximum, BaseSize: 150})
	if e != nil || len(plan.Outputs()) != 1 || plan.Total().Units() != 123 {
		t.Fatal(plan, e)
	}
	maxRate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, maxRate)
	fifty, _ := amounts.New(50)
	recipient, _ := wire.NewRecipient(address, fifty)
	position := 1
	preview, e := FundStandard(p.network, plan, []wire.Recipient{recipient, recipient}, FundingOptions{ChangeAddress: address, Limits: limits, ChangePosition: &position})
	if e != nil {
		t.Fatal(e)
	}
	indexes := preview.Prepared().RecipientIndexes()
	if len(indexes) != 2 || indexes[0] != 0 || indexes[1] != 2 || *preview.Prepared().ChangeIndex() != 1 || preview.Change() == nil || preview.Change().Amount().Units() != 17 || preview.EncodedFee().Units() != 6 {
		t.Fatal(indexes, preview.Change(), preview.EncodedFee())
	}
	outputs := preview.Prepared().Transaction().Outputs()
	if len(outputs) != 3 || outputs[0].Amount().Units() != 50 || outputs[1].Amount().Units() != 17 || outputs[2].Amount().Units() != 50 {
		t.Fatal(outputs)
	}
	witnesses := [][][]byte{{make([]byte, 3309), make([]byte, 1952)}}
	raw, e := wire.Serialize(preview.Prepared().Transaction(), witnesses, 400000)
	if e != nil {
		t.Fatal(e)
	}
	fee, e := VerifySignedFees(preview, raw)
	if e != nil || fee.Units() != 6 {
		t.Fatal(fee, e)
	}
	// This is a format/fee test only. The synthetic zero witness is not asserted
	// to be a valid signature; cryptographic interoperability is tested separately.
	witness, _ := wire.NewInput(preview.Prepared().Transaction().Inputs()[0].Outpoint(), math.MaxUint32, nil, witnesses[0])
	if _, e = transactions.ConstructStandard(p.network, []wire.Input{witness}, []wire.Recipient{recipient}, transactions.ConstructStandardOptions{}); !errors.Is(e, sdk.INVALID_TRANSACTION) {
		t.Fatal("signed input treated as unsigned", e)
	}
	altered, _ := wire.NewRecipient(address, target)
	other, e := transactions.ConstructStandard(p.network, preview.Prepared().Transaction().Inputs(), []wire.Recipient{altered}, transactions.ConstructStandardOptions{})
	if e != nil {
		t.Fatal(e)
	}
	changed, e := wire.Serialize(other.Transaction(), witnesses, 400000)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = VerifySignedFees(preview, changed); !errors.Is(e, sdk.INVALID_TRANSACTION_BALANCE) {
		t.Fatal("changed recipient mapping", e)
	}
}
func TestSelectionPreservesExactMarginalEconomicsAndResourceBounds(t *testing.T) {
	d, _, p, _, tx := syncFixture(t)
	syncToCompletion(t, d, p, 1, 50)
	selector, _ := NewCoinSelector(d, p, SelectionPolicy{MaximumCandidates: 1, MaximumInputs: 1, PageSize: 1})
	target, _ := amounts.New(1)
	maximum, _ := amounts.New(120)
	expensive, _ := amounts.NewFeeRate(1, 10)
	if _, e := selector.Plan(context.Background(), SelectionRequest{Target: target, FeeRate: expensive, MaximumFee: maximum, BaseSize: 50, ExplicitInputs: []id.Outpoint{{Transaction: tx.ID()}}}); !errors.Is(e, sdk.INSUFFICIENT_FUNDS) {
		t.Fatal("uneconomic explicit input", e)
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	tooMuch, _ := amounts.New(123)
	if _, e := selector.Plan(context.Background(), SelectionRequest{Target: tooMuch, FeeRate: rate, MaximumFee: maximum, BaseSize: 50}); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("bounded exhausted search", e)
	}
	point := id.Outpoint{Transaction: tx.ID()}
	selector, _ = NewCoinSelector(d, p, SelectionPolicy{})
	if _, e := selector.Plan(context.Background(), SelectionRequest{Target: target, FeeRate: rate, MaximumFee: maximum, BaseSize: 50, ExplicitInputs: []id.Outpoint{point, point}}); !errors.Is(e, sdk.DUPLICATE_INPUT) {
		t.Fatal(e)
	}
	if _, e := selector.Plan(context.Background(), SelectionRequest{Target: target, FeeRate: rate, MaximumFee: maximum, BaseSize: 50, ExplicitInputs: []id.Outpoint{}}); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("empty explicit inputs", e)
	}
}
func TestFeeRemainderNeedsSeparateConsentAndDustPolicyIsExplicit(t *testing.T) {
	d, _, p, address, _ := syncFixture(t)
	syncToCompletion(t, d, p, 2, 40)
	selector, _ := NewCoinSelector(d, p, SelectionPolicy{})
	target, _ := amounts.New(116)
	rate, _ := amounts.NewFeeRate(1, 1000)
	maximum, _ := amounts.New(20)
	plan, e := selector.Plan(context.Background(), SelectionRequest{Target: target, FeeRate: rate, MaximumFee: maximum, BaseSize: 50})
	if e != nil {
		t.Fatal(e)
	}
	recipient, _ := wire.NewRecipient(address, target)
	maxRate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, maxRate)
	options := FundingOptions{ChangeAddress: address, Limits: limits}
	if _, e = FundStandard(p.network, plan, []wire.Recipient{recipient}, options); !errors.Is(e, sdk.FEE_LIMIT_EXCEEDED) {
		t.Fatal("unapproved remainder", e)
	}
	options.AllowFeeRemainder = true
	preview, e := FundStandard(p.network, plan, []wire.Recipient{recipient}, options)
	if e != nil || preview.Change() != nil || preview.EncodedFee().Units() != 7 || preview.RequiredFee().Units() != 6 {
		t.Fatal(preview, e)
	}
	threshold, e := DustThreshold(address, DefaultDustRate())
	if e != nil || threshold.Units() != 2 {
		t.Fatal(threshold, e)
	}
	group, _ := addresses.New(p.network, 3, make([]byte, 32))
	groupThreshold, e := DustThreshold(group, DefaultDustRate())
	if e != nil || groupThreshold.Units() != 2 {
		t.Fatal(groupThreshold, e)
	}
	zeroRate, _ := amounts.NewFeeRate(0, 1)
	threshold, e = DustThreshold(address, zeroRate)
	if e != nil || threshold.Units() != 2 {
		t.Fatal(threshold, e)
	}
}
