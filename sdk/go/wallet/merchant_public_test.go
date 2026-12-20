// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"testing"
)

func TestMerchantPublicConsolidationDropsAllPrivatePlannerOwners(t *testing.T) {
	groups, provider, _ := groupSelectionFixture(t)
	ctx := context.Background()
	planner, e := NewGroupConsolidationPlanner(groups, provider, GroupConsolidationPolicy{}, GroupSelectionPolicy{}, transactions.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	public, database, config, e := planner.MerchantPublicPlanner(merchantaccess.Controller())
	if e != nil {
		t.Fatal(e)
	}
	if public == planner || public.groups == groups || public.selector == planner.selector || public.groups.wallet != nil || public.groups.core != nil || public.selector.groups != public.groups || public.selector.groups.wallet != nil || database != groups.database {
		t.Fatal("public planner retained private owner graph")
	}
	if len(config) != 3 || public.provider != provider || public.selector.source.database != database {
		t.Fatal("public boundary identity changed")
	}
	if _, _, _, e = planner.MerchantPublicPlanner(merchantaccess.Permit{}); e == nil {
		t.Fatal("unsealed access")
	}
	if e = groups.wallet.Lock(); e != nil {
		t.Fatal(e)
	}
	records, e := database.AddressPage(ctx, 0, 256)
	if e != nil {
		t.Fatal(e)
	}
	var destination addresses.Address
	for _, row := range records {
		a, e := addresses.Parse(row.Address, database.state.identity.Network())
		if e != nil {
			t.Fatal(e)
		}
		if a.Kind() == addresses.StandardPQ {
			destination = a
			break
		}
	}
	if !destination.Valid() {
		t.Fatal("missing owned public destination")
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	maximum, _ := amounts.New(100)
	maximumRate, _ := amounts.NewFeeRate(1, 1)
	limits, _ := amounts.NewFeeLimits(maximum, maximumRate)
	before := groups.library.Resources().LiveHandles
	preview, e := public.Preview(ctx, destination, rate, limits, nil)
	if e != nil {
		t.Fatal("public preview required unlocked custody", e)
	}
	if preview.FinancialAuthorization() || preview.ReservationCreated() || groups.library.Resources().LiveHandles != before {
		t.Fatal("preview acquired private authority or retained native work")
	}
	if _, e = public.selector.Reserve(ctx, "public-must-not-reserve", preview.Funding.selection, map[string]any{"scope": "public"}, true); !errors.Is(e, sdk.WALLET_CAPABILITY_UNAVAILABLE) {
		t.Fatal("public planner reservation authority", e)
	}
}
