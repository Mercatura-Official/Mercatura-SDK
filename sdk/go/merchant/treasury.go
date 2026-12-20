// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"strconv"
)

// CustodyIdentity is a public deterministic provisioning name, never authority.
func CustodyIdentity(instance, merchant, local string) (string, error) {
	if identifiers(instance, merchant, local) != nil {
		return "", invalid()
	}
	digest, e := recordHash([]any{instance, merchant, local})
	return "merchant-cold-custody-" + digest, e
}

// ColdTreasury namespaces immutable public custody pins and operations around
// the qualified treasury engine. It owns no cold RPC, private wallet or signer.
// Only public manifests, requests and signed PSBT envelopes cross this boundary.
type ColdTreasury struct {
	finance *finance
	engine  *exchange.TreasuryService
}

func NewColdTreasury(ctx context.Context, store *Store, merchant string, engine *exchange.TreasuryService) (*ColdTreasury, error) {
	if engine == nil {
		return nil, invalid()
	}
	f, e := newFinance(ctx, store, merchant, "cold", "qualified-sdk4-cold-v1", "TREASURY_OUT", engine)
	if e != nil {
		return nil, e
	}
	policy, e := engine.MerchantLiquidityPolicy(merchantaccess.Controller())
	if e != nil {
		return nil, e
	}
	c := &ColdTreasury{f, engine}
	f.before = func(ctx context.Context, original FinancialOperation) error {
		if original.kind == "HOT_TO_COLD" {
			return engine.MerchantCheckLiquidity(ctx, merchantaccess.Controller(), original.operation, policy)
		}
		return nil
	}
	return c, nil
}
func (c *ColdTreasury) valid() error {
	if c == nil || c.finance == nil || c.engine == nil {
		return invalid()
	}
	return c.finance.valid()
}
func (c *ColdTreasury) CustodyIdentity(local string) (string, error) {
	if e := c.valid(); e != nil {
		return "", e
	}
	return CustodyIdentity(c.finance.store.instance, c.finance.merchant, local)
}
func (c *ColdTreasury) RegisterCustody(ctx context.Context, local string, manifest exchange.OfflineCustodyManifest, authorize bool) error {
	if e := c.valid(); e != nil {
		return e
	}
	release, e := c.finance.authorize(ctx, authorize)
	if e != nil {
		return e
	}
	defer release()
	custody, e := c.CustodyIdentity(local)
	if e != nil {
		return e
	}
	record, e := manifest.Record()
	if e != nil {
		return e
	}
	if record["custody_id"] != custody {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e = c.engine.RegisterCustody(ctx, manifest, true); e != nil {
		return e
	}
	name, e := c.finance.name("profile", local)
	if e != nil {
		return e
	}
	return c.finance.rememberAfter(ctx, name, map[string]any{"manifest_digest": manifest.Digest(), "custody_id": custody})
}
func (c *ColdTreasury) profile(ctx context.Context, local string) (map[string]any, error) {
	name, e := c.finance.name("profile", local)
	if e != nil {
		return nil, e
	}
	var value map[string]any
	e = c.finance.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		revision, v, e := c.finance.store.checkpoint(tx, c.finance.merchant, name, map[string]any{})
		if e != nil {
			return e
		}
		if revision < 0 {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		value = v
		return nil
	})
	if e != nil {
		return nil, e
	}
	custody, e := c.CustodyIdentity(local)
	if e != nil {
		return nil, e
	}
	digest, ok := value["manifest_digest"].(string)
	if !ok || value["custody_id"] != custody {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if _, e = c.engine.MerchantProfile(ctx, merchantaccess.Controller(), custody, digest); e != nil {
		return nil, e
	}
	return value, nil
}
func (c *ColdTreasury) terms(ctx context.Context, custody string, value amounts.Amount, limits amounts.FeeLimits, evidence any) (map[string]any, error) {
	if value.Units() == 0 || !limits.Valid() {
		return nil, invalid()
	}
	profile, e := c.profile(ctx, custody)
	if e != nil {
		return nil, e
	}
	digest, e := recordHash(evidence)
	if e != nil {
		return nil, e
	}
	return map[string]any{"custody_id": profile["custody_id"], "manifest_digest": profile["manifest_digest"], "amount_base_units": strconv.FormatInt(value.Units(), 10), "maximum_fee_base_units": strconv.FormatInt(limits.MaximumFee().Units(), 10), "maximum_rate": []any{limits.MaximumRate().Numerator(), limits.MaximumRate().Denominator()}, "approval_digest": digest}, nil
}
func (c *ColdTreasury) Get(ctx context.Context, local string) (FinancialOperation, error) {
	if e := c.valid(); e != nil {
		return FinancialOperation{}, e
	}
	return c.finance.get(ctx, local)
}
func (c *ColdTreasury) Pipeline(ctx context.Context, local string) (*OperationController, error) {
	if e := c.valid(); e != nil {
		return nil, e
	}
	return c.finance.pipeline(ctx, local)
}

type TreasuryAuthorization struct {
	LocalID, CustodyLocalID string
	Destination             addresses.Address
	Amount                  amounts.Amount
	FeeLimits               amounts.FeeLimits
	ApprovalEvidence        any
	Authorize               bool
}

func (c *ColdTreasury) AuthorizeTransfer(ctx context.Context, o TreasuryAuthorization) (FinancialOperation, error) {
	if e := c.valid(); e != nil {
		return FinancialOperation{}, e
	}
	release, e := c.finance.authorize(ctx, o.Authorize)
	if e != nil {
		return FinancialOperation{}, e
	}
	defer release()
	if !o.Destination.Valid() || !o.Destination.Network().Equal(c.finance.store.identity.Network()) {
		return FinancialOperation{}, invalid()
	}
	terms, e := c.terms(ctx, o.CustodyLocalID, o.Amount, o.FeeLimits, o.ApprovalEvidence)
	if e != nil {
		return FinancialOperation{}, e
	}
	terms["destination"] = o.Destination.String()
	operation, e := c.finance.intent(ctx, o.LocalID, "HOT_TO_COLD", terms)
	if e != nil {
		return FinancialOperation{}, e
	}
	if _, found, e := c.finance.store.owner.Withdrawal(ctx, c.finance.store.instance, operation); e != nil {
		return FinancialOperation{}, e
	} else if !found {
		custody, ok := terms["custody_id"].(string)
		if !ok {
			return FinancialOperation{}, invalid()
		}
		if _, e = c.engine.Authorize(ctx, exchange.TreasuryAuthorization{OperationID: operation, CustodyID: custody, Destination: o.Destination, Amount: o.Amount, FeeLimits: o.FeeLimits, ApprovalEvidence: o.ApprovalEvidence, Authorize: true}); e != nil {
			return FinancialOperation{}, e
		}
	}
	return c.finance.after(ctx, o.LocalID)
}

type ReplenishmentRequest struct {
	LocalID, CustodyLocalID string
	Amount                  amounts.Amount
	FeeLimits               amounts.FeeLimits
	ApprovalEvidence        any
	Authorize               bool
}

func (c *ColdTreasury) RequestReplenishment(ctx context.Context, o ReplenishmentRequest) (exchange.TreasuryEnvelope, error) {
	if e := c.valid(); e != nil {
		return exchange.TreasuryEnvelope{}, e
	}
	release, e := c.finance.authorize(ctx, o.Authorize)
	if e != nil {
		return exchange.TreasuryEnvelope{}, e
	}
	defer release()
	terms, e := c.terms(ctx, o.CustodyLocalID, o.Amount, o.FeeLimits, o.ApprovalEvidence)
	if e != nil {
		return exchange.TreasuryEnvelope{}, e
	}
	operation, e := c.finance.intent(ctx, o.LocalID, "COLD_TO_HOT", terms)
	if e != nil {
		return exchange.TreasuryEnvelope{}, e
	}
	custody, ok := terms["custody_id"].(string)
	if !ok {
		return exchange.TreasuryEnvelope{}, invalid()
	}
	return c.engine.RequestReplenishment(ctx, exchange.ReplenishmentRequest{OperationID: operation, CustodyID: custody, Amount: o.Amount, FeeLimits: o.FeeLimits, ApprovalEvidence: o.ApprovalEvidence, Authorize: true})
}
func (c *ColdTreasury) ClaimReplenishment(ctx context.Context, local string) (exchange.OperationClaim, error) {
	original, e := c.Get(ctx, local)
	if e != nil {
		return exchange.OperationClaim{}, e
	}
	if original.kind != "COLD_TO_HOT" {
		return exchange.OperationClaim{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e = c.finance.authority(ctx, true); e != nil {
		return exchange.OperationClaim{}, e
	}
	return c.engine.ClaimReplenishment(ctx, original.operation)
}
func (c *ColdTreasury) ImportReplenishment(ctx context.Context, local string, claim exchange.OperationClaim, envelope exchange.TreasuryEnvelope, authorize bool) (FinancialOperation, error) {
	pipeline, e := c.Pipeline(ctx, local)
	if e != nil {
		return FinancialOperation{}, e
	}
	return pipeline.perform(ctx, claim, false, func(ctx context.Context, claim exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return c.engine.ImportReplenishment(ctx, claim, envelope, authorize)
	})
}
func (c *ColdTreasury) BroadcastReplenishment(ctx context.Context, local string, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error) {
	pipeline, e := c.Pipeline(ctx, local)
	if e != nil {
		return FinancialOperation{}, e
	}
	return pipeline.perform(ctx, claim, false, func(ctx context.Context, claim exchange.OperationClaim) (exchange.WithdrawalObservation, error) {
		return c.engine.BroadcastReplenishment(ctx, claim, authorize)
	})
}
func (c *ColdTreasury) RecoverReplenishment(ctx context.Context, local string, authorize bool) (exchange.OperationClaim, error) {
	original, e := c.Get(ctx, local)
	if e != nil {
		return exchange.OperationClaim{}, e
	}
	if original.kind != "COLD_TO_HOT" {
		return exchange.OperationClaim{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e = c.finance.authority(ctx, false); e != nil {
		return exchange.OperationClaim{}, e
	}
	return c.engine.RecoverReplenishment(ctx, original.operation, authorize)
}
func (ColdTreasury) String() string      { return "MerchantColdTreasury([PUBLIC CUSTODY HANDOFF])" }
func (c *ColdTreasury) GoString() string { return c.String() }
