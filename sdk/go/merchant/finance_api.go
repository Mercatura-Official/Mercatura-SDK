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
)

// FinancialController is sealed to the scoped SDK payout, consolidation and cold
// handoff facades. Applications cannot supply arbitrary execution implementations.
type FinancialController interface{ financialController() *finance }

func (p *Payouts) financialController() *finance {
	if p == nil {
		return nil
	}
	return p.finance
}
func (c *Consolidation) financialController() *finance {
	if c == nil {
		return nil
	}
	return c.finance
}
func (c *ColdTreasury) financialController() *finance {
	if c == nil {
		return nil
	}
	return c.finance
}

// FinanceAPI retains an owner-side controller only for a configured financial
// deployment. Each operation reloads its grant and wallet/approval-policy scope.
// Watch-only and noncustodial gateways cannot construct or retain this value.
type FinanceAPI struct {
	client     *Client
	controller FinancialController
}

func NewFinanceAPI(ctx context.Context, client *Client, controller FinancialController) (*FinanceAPI, error) {
	if e := client.valid(); e != nil {
		return nil, e
	}
	if controller == nil || controller.financialController() == nil {
		return nil, invalid()
	}
	scope := client.scope
	if scope.policy.Mode == WatchOnlyGateway || scope.policy.Mode == NoncustodialProcessor {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	f := controller.financialController()
	if f.store.owner != scope.store.owner || f.store.instance != scope.store.instance || f.merchant != scope.merchant {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	if e := f.valid(); e != nil {
		return nil, e
	}
	return &FinanceAPI{client, controller}, nil
}
func (a *FinanceAPI) check(ctx context.Context, permission Permission, active bool) error {
	if a == nil || a.client == nil || a.controller == nil || a.controller.financialController() == nil {
		return invalid()
	}
	scope := a.client.scope
	f := a.controller.financialController()
	if scope.policy.Mode == WatchOnlyGateway || scope.policy.Mode == NoncustodialProcessor {
		return financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if f.store.owner != scope.store.owner || f.store.instance != scope.store.instance || f.merchant != scope.merchant {
		return financial(sdk.NETWORK_MISMATCH)
	}
	if e := a.client.Require(ctx, permission, active); e != nil {
		return e
	}
	role := "spend"
	if permission == Read {
		role = "monitor"
	}
	if e := scope.RequireWalletRole(ctx, f.wallet, role, active); e != nil {
		return e
	}
	if permission != Read {
		binding, e := f.engine.MerchantFinance(ctx, merchantaccess.Controller())
		if e != nil {
			return e
		}
		if binding.ApprovalPolicyID != scope.policy.SpendingPolicyID {
			return financial(sdk.AMBIGUOUS_BROADCAST)
		}
	}
	return nil
}
func (a *FinanceAPI) Get(ctx context.Context, local string) (FinancialOperation, error) {
	if e := a.check(ctx, Read, false); e != nil {
		return FinancialOperation{}, e
	}
	return a.controller.financialController().get(ctx, local)
}
func (a *FinanceAPI) PayoutBalance(ctx context.Context) (exchange.LiquidityObservation, error) {
	if e := a.check(ctx, Read, false); e != nil {
		return exchange.LiquidityObservation{}, e
	}
	p, ok := a.controller.(*Payouts)
	if !ok {
		return exchange.LiquidityObservation{}, invalid()
	}
	return p.Balance(ctx)
}
func (a *FinanceAPI) PayoutPreview(ctx context.Context, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits) (PayoutPreview, error) {
	if e := a.check(ctx, Read, false); e != nil {
		return PayoutPreview{}, e
	}
	p, ok := a.controller.(*Payouts)
	if !ok {
		return PayoutPreview{}, invalid()
	}
	return p.Preview(ctx, destination, value, limits)
}
func (a *FinanceAPI) AuthorizePayout(ctx context.Context, o PayoutAuthorization) (FinancialOperation, error) {
	if e := a.check(ctx, AuthorizeTreasury, true); e != nil {
		return FinancialOperation{}, e
	}
	p, ok := a.controller.(*Payouts)
	if !ok {
		return FinancialOperation{}, invalid()
	}
	return p.Authorize(ctx, o)
}
func (a *FinanceAPI) AuthorizeBatch(ctx context.Context, o PayoutBatchAuthorization) (FinancialOperation, error) {
	if e := a.check(ctx, AuthorizeTreasury, true); e != nil {
		return FinancialOperation{}, e
	}
	p, ok := a.controller.(*Payouts)
	if !ok {
		return FinancialOperation{}, invalid()
	}
	return p.AuthorizeBatch(ctx, o)
}
func (a *FinanceAPI) Enqueue(ctx context.Context, local string, urgent, authorize bool) error {
	if e := a.check(ctx, Prepare, true); e != nil {
		return e
	}
	p, ok := a.controller.(*Payouts)
	if !ok {
		return invalid()
	}
	return p.Enqueue(ctx, local, urgent, authorize)
}
func (a *FinanceAPI) PreviewSchedule(ctx context.Context, now *int64, maximumSize int) ([][]string, error) {
	if e := a.check(ctx, Read, false); e != nil {
		return nil, e
	}
	p, ok := a.controller.(*Payouts)
	if !ok {
		return nil, invalid()
	}
	return p.PreviewSchedule(ctx, now, maximumSize)
}
func (a *FinanceAPI) ConsolidationPreview(ctx context.Context, rate amounts.FeeRate, limits amounts.FeeLimits) (ConsolidationPreview, bool, error) {
	if e := a.check(ctx, Read, false); e != nil {
		return ConsolidationPreview{}, false, e
	}
	c, ok := a.controller.(*Consolidation)
	if !ok {
		return ConsolidationPreview{}, false, invalid()
	}
	return c.Preview(ctx, rate, limits)
}
func (a *FinanceAPI) AuthorizeConsolidation(ctx context.Context, o ConsolidationAuthorization) (FinancialOperation, error) {
	if e := a.check(ctx, AuthorizeConsolidation, true); e != nil {
		return FinancialOperation{}, e
	}
	c, ok := a.controller.(*Consolidation)
	if !ok {
		return FinancialOperation{}, invalid()
	}
	return c.Authorize(ctx, o)
}
func (a *FinanceAPI) RegisterCustody(ctx context.Context, local string, manifest exchange.OfflineCustodyManifest, authorize bool) error {
	if e := a.check(ctx, AuthorizeTreasury, true); e != nil {
		return e
	}
	c, ok := a.controller.(*ColdTreasury)
	if !ok {
		return invalid()
	}
	return c.RegisterCustody(ctx, local, manifest, authorize)
}
func (a *FinanceAPI) AuthorizeTransfer(ctx context.Context, o TreasuryAuthorization) (FinancialOperation, error) {
	if e := a.check(ctx, AuthorizeTreasury, true); e != nil {
		return FinancialOperation{}, e
	}
	c, ok := a.controller.(*ColdTreasury)
	if !ok {
		return FinancialOperation{}, invalid()
	}
	return c.AuthorizeTransfer(ctx, o)
}
func (a *FinanceAPI) RequestReplenishment(ctx context.Context, o ReplenishmentRequest) (exchange.TreasuryEnvelope, error) {
	if e := a.check(ctx, AuthorizeTreasury, true); e != nil {
		return exchange.TreasuryEnvelope{}, e
	}
	c, ok := a.controller.(*ColdTreasury)
	if !ok {
		return exchange.TreasuryEnvelope{}, invalid()
	}
	return c.RequestReplenishment(ctx, o)
}
func (a *FinanceAPI) ClaimReplenishment(ctx context.Context, local string) (exchange.OperationClaim, error) {
	if e := a.check(ctx, Prepare, true); e != nil {
		return exchange.OperationClaim{}, e
	}
	c, ok := a.controller.(*ColdTreasury)
	if !ok {
		return exchange.OperationClaim{}, invalid()
	}
	return c.ClaimReplenishment(ctx, local)
}
func (a *FinanceAPI) ImportReplenishment(ctx context.Context, local string, claim exchange.OperationClaim, envelope exchange.TreasuryEnvelope, authorize bool) (FinancialOperation, error) {
	if e := a.check(ctx, Sign, true); e != nil {
		return FinancialOperation{}, e
	}
	c, ok := a.controller.(*ColdTreasury)
	if !ok {
		return FinancialOperation{}, invalid()
	}
	return c.ImportReplenishment(ctx, local, claim, envelope, authorize)
}
func (a *FinanceAPI) BroadcastReplenishment(ctx context.Context, local string, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error) {
	if e := a.check(ctx, Submit, true); e != nil {
		return FinancialOperation{}, e
	}
	c, ok := a.controller.(*ColdTreasury)
	if !ok {
		return FinancialOperation{}, invalid()
	}
	return c.BroadcastReplenishment(ctx, local, claim, authorize)
}
func (a *FinanceAPI) RecoverReplenishment(ctx context.Context, local string, authorize bool) (exchange.OperationClaim, error) {
	if e := a.check(ctx, Reconcile, false); e != nil {
		return exchange.OperationClaim{}, e
	}
	c, ok := a.controller.(*ColdTreasury)
	if !ok {
		return exchange.OperationClaim{}, invalid()
	}
	return c.RecoverReplenishment(ctx, local, authorize)
}

// ScopedOperationAPI is a composed application workflow. It does not expose its
// underlying owner-side pipeline. Revocation is checked before every stage.
type ScopedOperationAPI struct {
	api      *FinanceAPI
	pipeline *OperationController
}

func (a *FinanceAPI) Pipeline(ctx context.Context, local string) (*ScopedOperationAPI, error) {
	if a == nil || a.client == nil || a.controller == nil || a.controller.financialController() == nil {
		return nil, invalid()
	}
	if e := a.client.valid(); e != nil {
		return nil, e
	}
	p, e := a.controller.financialController().pipeline(ctx, local)
	if e != nil {
		return nil, e
	}
	return &ScopedOperationAPI{a, p}, nil
}
func (p *ScopedOperationAPI) check(ctx context.Context, permission Permission, active bool) error {
	if p == nil || p.api == nil || p.pipeline == nil {
		return invalid()
	}
	return p.api.check(ctx, permission, active)
}
func (p *ScopedOperationAPI) Get(ctx context.Context) (FinancialOperation, error) {
	if e := p.check(ctx, Read, false); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Get(ctx)
}
func (p *ScopedOperationAPI) Claim(ctx context.Context) (exchange.OperationClaim, error) {
	if e := p.check(ctx, Prepare, true); e != nil {
		return exchange.OperationClaim{}, e
	}
	return p.pipeline.Claim(ctx)
}
func (p *ScopedOperationAPI) Reserve(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error) {
	if e := p.check(ctx, Prepare, true); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Reserve(ctx, claim)
}
func (p *ScopedOperationAPI) Construct(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error) {
	if e := p.check(ctx, Prepare, true); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Construct(ctx, claim)
}
func (p *ScopedOperationAPI) Fund(ctx context.Context, claim exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (FinancialOperation, error) {
	if e := p.check(ctx, Fund, true); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Fund(ctx, claim, rate, authorize)
}
func (p *ScopedOperationAPI) Sign(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error) {
	if e := p.check(ctx, Sign, true); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Sign(ctx, claim, authorize)
}
func (p *ScopedOperationAPI) Validate(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error) {
	if e := p.check(ctx, Submit, true); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Validate(ctx, claim)
}
func (p *ScopedOperationAPI) Broadcast(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error) {
	if e := p.check(ctx, Submit, true); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Broadcast(ctx, claim, authorize)
}
func (p *ScopedOperationAPI) Reconcile(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error) {
	if e := p.check(ctx, Reconcile, false); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Reconcile(ctx, claim)
}
func (p *ScopedOperationAPI) Cancel(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error) {
	if e := p.check(ctx, Reconcile, false); e != nil {
		return FinancialOperation{}, e
	}
	return p.pipeline.Cancel(ctx, claim, authorize)
}
func (p *ScopedOperationAPI) RecoverSubmission(ctx context.Context, authorize bool) (exchange.OperationClaim, error) {
	if e := p.check(ctx, Reconcile, false); e != nil {
		return exchange.OperationClaim{}, e
	}
	return p.pipeline.RecoverSubmission(ctx, authorize)
}
func (FinanceAPI) String() string              { return "MerchantFinanceAPI([OWNER PROCESS ONLY])" }
func (a *FinanceAPI) GoString() string         { return a.String() }
func (ScopedOperationAPI) String() string      { return "MerchantScopedOperationAPI([OWNER PROCESS ONLY])" }
func (p *ScopedOperationAPI) GoString() string { return p.String() }

// IndependentConsolidationAPI is a read-only application facade over a planner
// whose entire retained object graph has already dropped private custody owners.
type IndependentConsolidationAPI struct {
	client     *Client
	controller *IndependentConsolidation
}

func NewIndependentConsolidationAPI(ctx context.Context, client *Client, controller *IndependentConsolidation) (*IndependentConsolidationAPI, error) {
	if e := client.valid(); e != nil {
		return nil, e
	}
	if controller == nil || controller.store == nil || controller.database == nil || controller.planner == nil {
		return nil, invalid()
	}
	a := &IndependentConsolidationAPI{client, controller}
	if e := a.scope(ctx); e != nil {
		return nil, e
	}
	return a, nil
}
func (a *IndependentConsolidationAPI) scope(ctx context.Context) error {
	if a == nil || a.client == nil || a.controller == nil {
		return invalid()
	}
	if e := a.client.valid(); e != nil {
		return e
	}
	c := a.controller
	s := a.client.scope
	if c.store.owner != s.store.owner || c.store.instance != s.store.instance || c.merchant != s.merchant {
		return financial(sdk.NETWORK_MISMATCH)
	}
	identity, e := c.database.Identity()
	if e != nil {
		return e
	}
	if identity.WalletID() != c.wallet || !identity.Network().Equal(s.store.identity.Network()) {
		return financial(sdk.NETWORK_MISMATCH)
	}
	if s.policy.Mode == NoncustodialProcessor || s.policy.Mode == WatchOnlyGateway {
		if identity.Kind() != wallet.WatchOnly {
			return financial(sdk.AMBIGUOUS_BROADCAST)
		}
		backend, e := c.database.MerchantBackend(merchantaccess.Controller())
		if e != nil {
			return e
		}
		return backend.Atomic(ctx, false, func(tx *sqlite.Tx) error {
			row, e := one(tx, "SELECT 1 FROM encrypted_vault LIMIT 1")
			if e != nil {
				return e
			}
			if row != nil {
				return financial(sdk.AMBIGUOUS_BROADCAST)
			}
			return nil
		})
	}
	return nil
}
func (a *IndependentConsolidationAPI) Preview(ctx context.Context, destination addresses.Address, rate amounts.FeeRate, limits amounts.FeeLimits, inputs []id.Outpoint) (wallet.GroupConsolidationPreview, error) {
	if e := a.scope(ctx); e != nil {
		return wallet.GroupConsolidationPreview{}, e
	}
	if e := a.client.Require(ctx, Read, false); e != nil {
		return wallet.GroupConsolidationPreview{}, e
	}
	if e := a.client.scope.RequireWalletRole(ctx, a.controller.wallet, "monitor", false); e != nil {
		return wallet.GroupConsolidationPreview{}, e
	}
	return a.controller.Preview(ctx, destination, rate, limits, inputs)
}
func (IndependentConsolidationAPI) String() string {
	return "MerchantIndependentConsolidationAPI([PUBLIC CONTENTS REDACTED])"
}
func (a *IndependentConsolidationAPI) GoString() string { return a.String() }
