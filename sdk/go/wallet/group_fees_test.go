// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypt "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func groupSpent(t *testing.T, g *GroupManager, plan GroupSelectionPlan) []wire.SpentOutput {
	t.Helper()
	result := make([]wire.SpentOutput, len(plan.outputs))
	for i, row := range plan.outputs {
		e := g.database.atomic(context.Background(), false, func(tx *sqlite.Tx) error {
			r, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE sequence=?", row.Observation.address)
			if e != nil {
				return e
			}
			script, ok := r[0].([]byte)
			if !ok {
				t.Fatal("fixture script")
			}
			result[i], e = wire.NewSpentOutput(row.Observation.point, row.Observation.amount, script, &plan.hash)
			return e
		})
		if e != nil {
			t.Fatal(e)
		}
	}
	return result
}
func groupFundingFixture(t *testing.T, kinds ...Kind) (*GroupManager, *ownedWalletProvider, *GroupCoinSelector, GroupFundingPreview, GroupAddress) {
	t.Helper()
	g, provider, points := groupSelectionFixture(t, kinds...)
	ctx := context.Background()
	changeGroup, e := g.Create(ctx, "change-group", GroupCreateOptions{Purpose: 1, Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	planner, e := NewGroupFeePlanner(g)
	if e != nil {
		t.Fatal(e)
	}
	change, e := planner.IssueChange(ctx, "change-issue", changeGroup, true)
	if e != nil {
		t.Fatal(e)
	}
	syncToCompletion(t, g.database, provider, 16, 200)
	s, e := NewGroupCoinSelector(g, provider, GroupSelectionPolicy{Strategy: "manual"}, transactions.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	r := groupRequest(t, 1, 1000, 100)
	r.ExplicitInputs = []id.Outpoint{points[0], points[3], points[1]}
	plan, e := s.Plan(ctx, r)
	if e != nil {
		t.Fatal(e)
	}
	profile := g.database.state.identity.Network()
	destination, _ := addresses.New(profile, 2, bytes.Repeat([]byte{2}, 32))
	fifty, _ := amounts.New(50)
	recipient, _ := wire.NewRecipient(destination, fifty)
	maximum, _ := amounts.New(30)
	maxRate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, maxRate)
	position := 1
	preview, e := planner.Preview(ctx, plan, []wire.Recipient{recipient, recipient}, groupSpent(t, g, plan), change, FundingOptions{Limits: limits, ChangePosition: &position})
	if e != nil {
		t.Fatal(e)
	}
	return g, provider, s, preview, change
}
func TestGroupedExactFundingRepeatedOutputsAndMeasurementIsNotAuthorization(t *testing.T) {
	g, _, _, preview, change := groupFundingFixture(t)
	ctx := context.Background()
	prepared, grouped := preview.prepared.Grouped()
	if !grouped || len(prepared.Groups()) != 1 || len(prepared.Groups()[0].Members()) != 2 {
		t.Fatal("mixed group layout")
	}
	if preview.encodedFee.Units() != 11 || preview.change == nil || preview.prepared.ChangeIndex() == nil || *preview.prepared.ChangeIndex() != 1 {
		t.Fatal("exact change and fee", preview.encodedFee)
	}
	outputs := prepared.Transaction().Outputs()
	if len(outputs) != 3 || outputs[0].Amount() != outputs[2].Amount() || !bytes.Equal(outputs[0].Script(), outputs[2].Script()) || !bytes.Equal(outputs[1].Script(), change.Script()) {
		t.Fatal("repeated destinations merged or remapped")
	}
	// Intentionally invalid signatures measure the public container only; they
	// must never be accepted as financial authorization by native verification.
	standard := make([][][]byte, 3)
	standard[1] = [][]byte{make([]byte, 3309), make([]byte, 1952)}
	raw, e := mercaweave.AttachSignatures(prepared, [][]byte{make([]byte, 3309)}, standard)
	if e != nil {
		t.Fatal(e)
	}
	fee, e := VerifyGroupedFees(preview, raw)
	if e != nil || fee != preview.encodedFee {
		t.Fatal("measured fee", fee, e)
	}
	if valid, _ := crypt.VerifyGrouped(ctx, g.library, prepared, raw); valid {
		t.Fatal("measurement accepted invalid signature")
	}
	comparison, e := CompareGroupCosts(preview.prepared, preview.selection.rate, raw, preview.resources)
	if e != nil {
		t.Fatal(e)
	}
	if comparison.Grouped.Evidence != "MEASURED_CONTAINER_NOT_AUTHORIZATION" || comparison.SavedBytes() != 5196 || comparison.Grouped.GroupCount != 1 || comparison.Grouped.SignatureCount != 2 {
		t.Fatal("comparison evidence", comparison)
	}
	percent, e := comparison.ByteSavingsPercent()
	if e != nil || percent.Cmp(new(big.Rat).SetFrac(big.NewInt(519600), big.NewInt(comparison.Standard.Metrics.Serialized()))) != 0 {
		t.Fatal("inexact savings percentage", percent, e)
	}
	percent.SetInt64(0)
	fresh, e := comparison.ByteSavingsPercent()
	if e != nil || fresh.Sign() <= 0 {
		t.Fatal("caller changed internal rational state", e)
	}
	zero := GroupCostComparison{}
	if _, ok := zero.FeeSavingsPercent(); ok {
		t.Fatal("zero-fee percentage invented")
	}
	bad := bytes.Clone(raw)
	bad[len(bad)-5] ^= 1
	if _, e = VerifyGroupedFees(preview, bad); e == nil {
		t.Fatal("changed group nonce/reference accepted")
	}
	planner, _ := NewGroupFeePlanner(g)
	forged := change
	forged.nonce = bytes.Repeat([]byte{8}, 32)
	if _, e = planner.Preview(ctx, preview.selection, preview.recipients, preview.spent, forged, FundingOptions{Limits: preview.limits}); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("forged change metadata", e)
	}
	wrong := append([]wire.SpentOutput(nil), preview.spent...)
	wrong[0] = wrong[1]
	if _, e = FundGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection, preview.recipients, wrong, FundingOptions{ChangeAddress: preview.change.Address(), Limits: preview.limits}); !errors.Is(e, sdk.MISSING_PREVOUT) {
		t.Fatal("previous output mapping", e)
	}
}
func TestGroupedSingleAnchorMayCostMoreAndStandardAlternativeRemainsAvailable(t *testing.T) {
	g, provider, points := groupSelectionFixture(t)
	ctx := context.Background()
	profile := g.database.state.identity.Network()
	destination, _ := addresses.New(profile, 2, bytes.Repeat([]byte{9}, 32))
	target, _ := amounts.New(50)
	recipient, _ := wire.NewRecipient(destination, target)
	max, _ := amounts.New(30)
	maxRate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(max, maxRate)
	for _, point := range []id.Outpoint{points[0], points[3]} {
		s, e := NewGroupCoinSelector(g, provider, GroupSelectionPolicy{Strategy: "manual"}, transactions.TransactionResources{})
		if e != nil {
			t.Fatal(e)
		}
		request := groupRequest(t, 1, 1000, 50)
		request.ExplicitInputs = []id.Outpoint{point}
		plan, e := s.Plan(ctx, request)
		if e != nil {
			t.Fatal(e)
		}
		p, e := FundGrouped(ctx, g.library, profile, plan, []wire.Recipient{recipient}, groupSpent(t, g, plan), FundingOptions{ChangeAddress: destination, Limits: limits})
		if e != nil {
			t.Fatal(e)
		}
		c, e := CompareGroupCosts(p.prepared, plan.rate, nil, p.resources)
		if e != nil {
			t.Fatal(e)
		}
		if point == points[0] {
			if c.SavedBytes() != -33 || c.Grouped.GroupCount != 1 {
				t.Fatal("universal savings claimed", c)
			}
		} else {
			if c.SavedBytes() != 0 || c.Grouped.GroupCount != 0 {
				t.Fatal("standard alternative changed", c)
			}
			if _, ok := p.prepared.Standard(); !ok {
				t.Fatal("missing Standard PQ construction")
			}
		}
	}
}
