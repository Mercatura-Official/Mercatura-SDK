// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
	"strconv"
)

type ConsolidationPreview struct {
	merchant, wallet, target, comparison string
	plan                                 exchange.ConsolidationPreview
}

func (p ConsolidationPreview) MerchantID() string                  { return p.merchant }
func (p ConsolidationPreview) WalletID() string                    { return p.wallet }
func (p ConsolidationPreview) TargetWalletID() string              { return p.target }
func (p ConsolidationPreview) Plan() exchange.ConsolidationPreview { return p.plan }
func (p ConsolidationPreview) Comparison() (map[string]any, error) { return object(p.comparison) }
func (ConsolidationPreview) FinancialAuthorization() bool          { return false }
func (ConsolidationPreview) ReservationCreated() bool              { return false }
func (ConsolidationPreview) String() string {
	return "MerchantConsolidationPreview([CONTENTS REDACTED])"
}
func (p ConsolidationPreview) GoString() string { return p.String() }

// Consolidation delegates selection, signing, submission and independent target
// receipt verification to the actual qualified exchange consolidation engine.
// Merchant receiving addresses can never become an internal transfer target.
type Consolidation struct {
	finance *finance
	engine  *exchange.ConsolidationService
	target  string
}

func NewConsolidation(ctx context.Context, store *Store, merchant string, engine *exchange.ConsolidationService, configuration string, authorize bool) (*Consolidation, error) {
	if engine == nil {
		return nil, invalid()
	}
	if configuration == "" {
		configuration = "default"
	}
	f, e := newFinance(ctx, store, merchant, "consolidation", configuration, "CONSOLIDATION", engine)
	if e != nil {
		return nil, e
	}
	target, policy, e := engine.MerchantConfiguration(ctx, merchantaccess.Controller())
	if e != nil {
		return nil, e
	}
	c := &Consolidation{f, engine, target.WalletAlias}
	f.extraAuthority = c.targetAuthority
	if e = f.authority(ctx, false); e != nil {
		return nil, e
	}
	name, e := f.name("config", configuration)
	if e != nil {
		return nil, e
	}
	if e = f.remember(ctx, name, map[string]any{"source_wallet": f.wallet, "target_wallet": c.target, "policy": policy}, authorize); e != nil {
		return nil, e
	}
	return c, nil
}
func (c *Consolidation) valid() error {
	if c == nil || c.finance == nil || c.engine == nil || identifiers(c.target) != nil {
		return invalid()
	}
	return c.finance.valid()
}
func (c *Consolidation) targetAuthority(ctx context.Context, active bool) error {
	target, _, e := c.engine.MerchantConfiguration(ctx, merchantaccess.Controller())
	if e != nil {
		return e
	}
	f := c.finance
	if target.Store != f.store.owner || target.Identity.InstanceID() != f.store.instance || target.WalletAlias != c.target || !target.Identity.Network().Equal(f.store.identity.Network()) {
		return financial(sdk.NETWORK_MISMATCH)
	}
	source, e := object(target.SourceIdentity)
	if e != nil {
		return e
	}
	anchor, ok := source["anchor"].(string)
	if !ok {
		return invalid()
	}
	address, e := addresses.Parse(anchor, f.store.identity.Network())
	if e != nil {
		return e
	}
	return f.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		binding, e := f.store.binding(tx, f.merchant, c.target, false)
		if e != nil {
			return e
		}
		if binding.mode != RPCBacked || !contains(binding.capabilities, "monitor") || binding.source != target.SourceIdentity {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		occupied, e := one(tx, "SELECT 1 FROM m_addresses WHERE genesis=? AND script=?", f.store.identity.Network().GenesisHash(), hexScript(address.ScriptPubKey()))
		if e != nil {
			return e
		}
		if occupied != nil {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return nil
	})
}
func (c *Consolidation) Get(ctx context.Context, local string) (FinancialOperation, error) {
	if e := c.valid(); e != nil {
		return FinancialOperation{}, e
	}
	return c.finance.get(ctx, local)
}
func (c *Consolidation) Pipeline(ctx context.Context, local string) (*OperationController, error) {
	if e := c.valid(); e != nil {
		return nil, e
	}
	return c.finance.pipeline(ctx, local)
}
func (c *Consolidation) Preview(ctx context.Context, rate amounts.FeeRate, limits amounts.FeeLimits) (ConsolidationPreview, bool, error) {
	if e := c.valid(); e != nil {
		return ConsolidationPreview{}, false, e
	}
	if e := c.finance.authority(ctx, true); e != nil {
		return ConsolidationPreview{}, false, e
	}
	plan, found, e := c.engine.Preview(ctx, rate, limits)
	if e != nil || !found {
		return ConsolidationPreview{}, false, e
	}
	comparison, e := exchange.MerchantConsolidationComparison(merchantaccess.Controller(), plan, rate)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	encoded, e := canonical(comparison)
	if e != nil {
		return ConsolidationPreview{}, false, e
	}
	return ConsolidationPreview{c.finance.merchant, c.finance.wallet, c.target, encoded, plan}, true, nil
}

type ConsolidationAuthorization struct {
	LocalID          string
	Preview          ConsolidationPreview
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	Authorize        bool
}

func (c *Consolidation) Authorize(ctx context.Context, o ConsolidationAuthorization) (FinancialOperation, error) {
	if e := c.valid(); e != nil {
		return FinancialOperation{}, e
	}
	release, e := c.finance.authorize(ctx, o.Authorize)
	if e != nil {
		return FinancialOperation{}, e
	}
	defer release()
	if o.Preview.merchant != c.finance.merchant || o.Preview.wallet != c.finance.wallet || o.Preview.target != c.target || !o.FeeLimits.Valid() {
		return FinancialOperation{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	plan := o.Preview.plan
	digest, e := recordHash(o.ApprovalEvidence)
	if e != nil {
		return FinancialOperation{}, e
	}
	inputs := []any{}
	for _, v := range plan.Inputs() {
		inputs = append(inputs, map[string]any{"txid": v.TxID, "vout": int64(v.Vout), "units": v.Amount.Units(), "script": v.Script})
	}
	terms := map[string]any{"target_wallet": c.target, "destination": plan.Destination().String(), "inputs": inputs, "input_total_base_units": strconv.FormatInt(plan.InputTotal().Units(), 10), "observed_tip": plan.ObservedTip(), "maximum_fee_base_units": strconv.FormatInt(o.FeeLimits.MaximumFee().Units(), 10), "maximum_rate": []any{o.FeeLimits.MaximumRate().Numerator(), o.FeeLimits.MaximumRate().Denominator()}, "approval_digest": digest}
	operation, e := c.finance.intent(ctx, o.LocalID, "CONSOLIDATION", terms)
	if e != nil {
		return FinancialOperation{}, e
	}
	if _, found, e := c.finance.store.owner.Withdrawal(ctx, c.finance.store.instance, operation); e != nil {
		return FinancialOperation{}, e
	} else if !found {
		if _, e = c.engine.Authorize(ctx, exchange.ConsolidationAuthorization{OperationID: operation, Preview: plan, FeeLimits: o.FeeLimits, ApprovalEvidence: o.ApprovalEvidence, Authorize: true}); e != nil {
			return FinancialOperation{}, e
		}
	}
	return c.finance.after(ctx, o.LocalID)
}
func (Consolidation) String() string      { return "MerchantConsolidation([OWNER PROCESS ONLY])" }
func (c *Consolidation) GoString() string { return c.String() }

// IndependentConsolidation retains a reconstructed PUBLIC-ONLY planner graph.
// It offers no claim, reserve, sign or submission API. A private input planner's
// custody owner is dropped before this controller can be returned or retained.
type IndependentConsolidation struct {
	store            *Store
	merchant, wallet string
	planner          *wallet.GroupConsolidationPlanner
	database         *wallet.Database
	allowed          []addresses.Address
}

func NewIndependentConsolidation(ctx context.Context, store *Store, merchant string, planner *wallet.GroupConsolidationPlanner, allowed []addresses.Address, configuration string, authorize bool) (*IndependentConsolidation, error) {
	if e := store.valid(); e != nil {
		return nil, e
	}
	if configuration == "" {
		configuration = "default"
	}
	if identifiers(merchant, configuration) != nil || len(allowed) < 1 || len(allowed) > 1000 {
		return nil, invalid()
	}
	public, database, config, e := planner.MerchantPublicPlanner(merchantaccess.Controller())
	if e != nil {
		return nil, e
	}
	identity, e := database.Identity()
	if e != nil {
		return nil, e
	}
	binding, e := store.Wallet(ctx, merchant, identity.WalletID())
	if e != nil {
		return nil, e
	}
	if identity.Kind() != wallet.Private && identity.Kind() != wallet.WatchOnly && identity.Kind() != wallet.OfflineSigner || !identity.Network().Equal(store.identity.Network()) || binding.source != identity.WalletID() || !contains(binding.capabilities, "monitor") || binding.mode != WalletMode(identity.Kind()) {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	names := []string{}
	values := []addresses.Address{}
	for _, a := range allowed {
		if !a.Valid() || !a.Network().Equal(identity.Network()) || contains(names, a.String()) {
			return nil, invalid()
		}
		names = append(names, a.String())
		values = append(values, a)
	}
	digest, e := recordHash([]any{store.instance, merchant, identity.WalletID(), configuration})
	if e != nil {
		return nil, e
	}
	config["wallet"] = identity.WalletID()
	config["destinations"] = names
	name := "merchant-independent-consolidation-" + digest
	e = store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		revision, old, e := store.checkpoint(tx, merchant, name, map[string]any{})
		if e != nil {
			return e
		}
		if revision >= 0 {
			if !same(old, config) {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		if !authorize {
			return financial(sdk.AMBIGUOUS_BROADCAST)
		}
		if _, e = store.merchant(tx, merchant, true); e != nil {
			return e
		}
		return store.saveCheckpoint(tx, merchant, name, -1, config)
	})
	if e != nil {
		return nil, e
	}
	return &IndependentConsolidation{store, merchant, identity.WalletID(), public, database, values}, nil
}
func (c *IndependentConsolidation) Preview(ctx context.Context, destination addresses.Address, rate amounts.FeeRate, limits amounts.FeeLimits, inputs []id.Outpoint) (wallet.GroupConsolidationPreview, error) {
	if c == nil || c.store == nil || c.planner == nil || c.database == nil || !destination.Valid() {
		return wallet.GroupConsolidationPreview{}, invalid()
	}
	allowed := false
	for _, a := range c.allowed {
		if a.Network().Equal(destination.Network()) && a.String() == destination.String() {
			allowed = true
		}
	}
	if !allowed {
		return wallet.GroupConsolidationPreview{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	e := c.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		if _, e := c.store.merchant(tx, c.merchant, true); e != nil {
			return e
		}
		row, e := one(tx, "SELECT 1 FROM m_addresses WHERE genesis=? AND script=?", c.store.identity.Network().GenesisHash(), hexScript(destination.ScriptPubKey()))
		if e != nil {
			return e
		}
		if row != nil {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return nil
	})
	if e != nil {
		return wallet.GroupConsolidationPreview{}, e
	}
	return c.planner.Preview(ctx, destination, rate, limits, inputs)
}
func (IndependentConsolidation) String() string {
	return "MerchantIndependentConsolidation([PUBLIC CONTENTS REDACTED])"
}
func (c *IndependentConsolidation) GoString() string { return c.String() }
