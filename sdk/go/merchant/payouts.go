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
	"math/big"
	"strconv"
	"strings"
)

type PayoutPreview struct {
	Destination                                    addresses.Address
	Amount, MaximumFee, Available, MinimumRetained amounts.Amount
}

func (PayoutPreview) FinancialAuthorization() bool { return false }
func (PayoutPreview) String() string               { return "MerchantPayoutPreview([CONTENTS REDACTED])" }
func (p PayoutPreview) GoString() string           { return p.String() }

// Payouts scopes the existing qualified batch engine. Allowed destinations,
// liquidity and immutable configuration never independently authorize spending.
// Pipeline returns the composed original-operation workflow, preserving the
// actual batch controller's reservation and immutable-membership safeguards.
type Payouts struct {
	finance   *finance
	engine    payoutEngine
	allowed   []addresses.Address
	liquidity exchange.LiquidityPolicy
}
type payoutEngine interface {
	financialEngine
	MerchantCheckLiquidity(context.Context, merchantaccess.Permit, string, exchange.LiquidityPolicy) error
	MerchantLiquidity(context.Context, merchantaccess.Permit, exchange.LiquidityPolicy) (exchange.LiquidityObservation, error)
	Policy() exchange.BatchPolicy
	Authorize(context.Context, exchange.WithdrawalAuthorization) (exchange.WithdrawalObservation, error)
	AuthorizeBatch(context.Context, exchange.BatchAuthorization) (exchange.WithdrawalObservation, error)
	Enqueue(context.Context, string, bool, bool) error
	Preview(context.Context, *int64, int) ([][]string, error)
}

func NewPayouts(ctx context.Context, store *Store, merchant string, engine *exchange.BatchWithdrawalService, allowed []addresses.Address, liquidity exchange.LiquidityPolicy, configuration string, authorize bool) (*Payouts, error) {
	if engine == nil {
		return nil, invalid()
	}
	if configuration == "" {
		configuration = "default"
	}
	f, e := newFinance(ctx, store, merchant, "payout", configuration, "", engine)
	if e != nil {
		return nil, e
	}
	if len(allowed) < 1 || len(allowed) > 1000 || liquidity.Minimum.Compare(liquidity.Target) > 0 || liquidity.Target.Compare(liquidity.Maximum) > 0 {
		return nil, invalid()
	}
	values := []addresses.Address{}
	names := []string{}
	for _, a := range allowed {
		if !a.Valid() || !a.Network().Equal(store.identity.Network()) || contains(names, a.String()) {
			return nil, invalid()
		}
		names = append(names, a.String())
		values = append(values, a)
	}
	p := &Payouts{f, engine, values, liquidity}
	name, e := f.name("config", configuration)
	if e != nil {
		return nil, e
	}
	if e = f.remember(ctx, name, map[string]any{"wallet": f.wallet, "destinations": names, "liquidity": []any{liquidity.Minimum.Units(), liquidity.Target.Units(), liquidity.Maximum.Units()}}, authorize); e != nil {
		return nil, e
	}
	f.before = func(ctx context.Context, original FinancialOperation) error {
		return engine.MerchantCheckLiquidity(ctx, merchantaccess.Controller(), original.operation, liquidity)
	}
	return p, nil
}
func (p *Payouts) valid() error {
	if p == nil || p.finance == nil || p.engine == nil || len(p.allowed) < 1 {
		return invalid()
	}
	return p.finance.valid()
}
func (p *Payouts) Get(ctx context.Context, local string) (FinancialOperation, error) {
	if e := p.valid(); e != nil {
		return FinancialOperation{}, e
	}
	return p.finance.get(ctx, local)
}
func (p *Payouts) Pipeline(ctx context.Context, local string) (*OperationController, error) {
	if e := p.valid(); e != nil {
		return nil, e
	}
	return p.finance.pipeline(ctx, local)
}
func (p *Payouts) Balance(ctx context.Context) (exchange.LiquidityObservation, error) {
	if e := p.valid(); e != nil {
		return exchange.LiquidityObservation{}, e
	}
	if e := p.finance.authority(ctx, false); e != nil {
		return exchange.LiquidityObservation{}, e
	}
	return p.engine.MerchantLiquidity(ctx, merchantaccess.Controller(), p.liquidity)
}
func (p *Payouts) allowedDestination(destination addresses.Address) bool {
	if !destination.Valid() {
		return false
	}
	for _, a := range p.allowed {
		if a.Network().Equal(destination.Network()) && a.String() == destination.String() {
			return true
		}
	}
	return false
}
func (p *Payouts) Preview(ctx context.Context, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits) (PayoutPreview, error) {
	if e := p.valid(); e != nil {
		return PayoutPreview{}, e
	}
	if !p.allowedDestination(destination) || value.Units() == 0 || !limits.Valid() {
		return PayoutPreview{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	available, e := p.Balance(ctx)
	if e != nil {
		return PayoutPreview{}, e
	}
	if !available.Complete || available.Available == nil {
		return PayoutPreview{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	remaining := big.NewInt(available.Available.Units())
	remaining.Sub(remaining, big.NewInt(value.Units()))
	remaining.Sub(remaining, big.NewInt(limits.MaximumFee().Units()))
	if remaining.Cmp(big.NewInt(p.liquidity.Minimum.Units())) < 0 {
		return PayoutPreview{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	return PayoutPreview{destination, value, limits.MaximumFee(), *available.Available, p.liquidity.Minimum}, nil
}

type PayoutAuthorization struct {
	LocalID          string
	Destination      addresses.Address
	Amount           amounts.Amount
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	Authorize        bool
}

func (p *Payouts) Authorize(ctx context.Context, o PayoutAuthorization) (FinancialOperation, error) {
	if e := p.valid(); e != nil {
		return FinancialOperation{}, e
	}
	release, e := p.finance.authorize(ctx, o.Authorize)
	if e != nil {
		return FinancialOperation{}, e
	}
	defer release()
	if !p.allowedDestination(o.Destination) || o.Amount.Units() == 0 || !o.FeeLimits.Valid() {
		return FinancialOperation{}, invalid()
	}
	digest, e := recordHash(o.ApprovalEvidence)
	if e != nil {
		return FinancialOperation{}, e
	}
	terms := map[string]any{"destination": o.Destination.String(), "amount_base_units": strconv.FormatInt(o.Amount.Units(), 10), "maximum_fee_base_units": strconv.FormatInt(o.FeeLimits.MaximumFee().Units(), 10), "maximum_rate": []any{o.FeeLimits.MaximumRate().Numerator(), o.FeeLimits.MaximumRate().Denominator()}, "approval_digest": digest}
	operation, e := p.finance.intent(ctx, o.LocalID, "PAYOUT", terms)
	if e != nil {
		return FinancialOperation{}, e
	}
	if _, found, e := p.finance.store.owner.Withdrawal(ctx, p.finance.store.instance, operation); e != nil {
		return FinancialOperation{}, e
	} else if !found {
		if _, e = p.Preview(ctx, o.Destination, o.Amount, o.FeeLimits); e != nil {
			return FinancialOperation{}, e
		}
		if _, e = p.engine.Authorize(ctx, exchange.WithdrawalAuthorization{OperationID: operation, WalletAlias: p.finance.wallet, Destination: o.Destination, Amount: o.Amount, FeeLimits: o.FeeLimits, ApprovalEvidence: o.ApprovalEvidence, Authorize: true}); e != nil {
			return FinancialOperation{}, e
		}
	}
	return p.finance.after(ctx, o.LocalID)
}
func (p *Payouts) Enqueue(ctx context.Context, local string, urgent, authorize bool) error {
	if e := p.valid(); e != nil {
		return e
	}
	release, e := p.finance.authorize(ctx, authorize)
	if e != nil {
		return e
	}
	defer release()
	original, e := p.Get(ctx, local)
	if e != nil {
		return e
	}
	if original.kind != "PAYOUT" {
		return financial(sdk.DUPLICATE_OPERATION)
	}
	return p.engine.Enqueue(ctx, original.operation, urgent, true)
}
func (p *Payouts) PreviewSchedule(ctx context.Context, now *int64, maximumSize int) (out [][]string, err error) {
	if e := p.valid(); e != nil {
		return nil, e
	}
	if e := p.finance.authority(ctx, false); e != nil {
		return nil, e
	}
	groups, e := p.engine.Preview(ctx, now, maximumSize)
	if e != nil {
		return nil, e
	}
	for _, group := range groups {
		ids := []string{}
		for _, operation := range group {
			name := strings.Replace(operation, "-op-", "-intent-", 1)
			var local string
			e := p.finance.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
				rev, v, e := p.finance.store.checkpoint(tx, p.finance.merchant, name, map[string]any{})
				if e != nil {
					return e
				}
				if rev < 0 {
					return financial(sdk.FINANCIAL_READINESS_FAILED)
				}
				var ok bool
				local, ok = v["local_id"].(string)
				if !ok {
					return invalid()
				}
				return nil
			})
			if e != nil {
				return nil, e
			}
			owned, e := p.Get(ctx, local)
			if e != nil {
				return nil, e
			}
			if owned.kind != "PAYOUT" || owned.operation != operation {
				return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			ids = append(ids, local)
		}
		out = append(out, ids)
	}
	return out, nil
}

type PayoutBatchAuthorization struct {
	LocalID          string
	PayoutIDs        []string
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	Authorize        bool
}

func (p *Payouts) AuthorizeBatch(ctx context.Context, o PayoutBatchAuthorization) (FinancialOperation, error) {
	if e := p.valid(); e != nil {
		return FinancialOperation{}, e
	}
	release, e := p.finance.authorize(ctx, o.Authorize)
	if e != nil {
		return FinancialOperation{}, e
	}
	defer release()
	if len(o.PayoutIDs) < 1 || len(o.PayoutIDs) > p.engine.Policy().MaximumSize() || !o.FeeLimits.Valid() {
		return FinancialOperation{}, invalid()
	}
	seen := map[string]bool{}
	members := []string{}
	sum := new(big.Int)
	for _, local := range o.PayoutIDs {
		if seen[local] || local == o.LocalID {
			return FinancialOperation{}, invalid()
		}
		seen[local] = true
		owned, e := p.Get(ctx, local)
		if e != nil {
			return FinancialOperation{}, e
		}
		if owned.kind != "PAYOUT" {
			return FinancialOperation{}, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		terms, e := owned.Terms()
		if e != nil {
			return FinancialOperation{}, e
		}
		text, ok := terms["amount_base_units"].(string)
		if !ok {
			return FinancialOperation{}, invalid()
		}
		n, e := total(text)
		if e != nil {
			return FinancialOperation{}, e
		}
		sum.Add(sum, n)
		members = append(members, owned.operation)
	}
	digest, e := recordHash(o.ApprovalEvidence)
	if e != nil {
		return FinancialOperation{}, e
	}
	terms := map[string]any{"payout_ids": append([]string{}, o.PayoutIDs...), "maximum_fee_base_units": strconv.FormatInt(o.FeeLimits.MaximumFee().Units(), 10), "maximum_rate": []any{o.FeeLimits.MaximumRate().Numerator(), o.FeeLimits.MaximumRate().Denominator()}, "approval_digest": digest}
	operation, e := p.finance.intent(ctx, o.LocalID, "PAYOUT_BATCH", terms)
	if e != nil {
		return FinancialOperation{}, e
	}
	if _, found, e := p.finance.store.owner.Withdrawal(ctx, p.finance.store.instance, operation); e != nil {
		return FinancialOperation{}, e
	} else if !found {
		available, e := p.Balance(ctx)
		if e != nil {
			return FinancialOperation{}, e
		}
		if !available.Complete || available.Available == nil {
			return FinancialOperation{}, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		remaining := big.NewInt(available.Available.Units())
		remaining.Sub(remaining, sum)
		remaining.Sub(remaining, big.NewInt(o.FeeLimits.MaximumFee().Units()))
		if remaining.Cmp(big.NewInt(p.liquidity.Minimum.Units())) < 0 {
			return FinancialOperation{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
		}
		if _, e = p.engine.AuthorizeBatch(ctx, exchange.BatchAuthorization{OperationID: operation, Members: members, FeeLimits: o.FeeLimits, ApprovalEvidence: o.ApprovalEvidence, Authorize: true}); e != nil {
			return FinancialOperation{}, e
		}
	}
	return p.finance.after(ctx, o.LocalID)
}
func (Payouts) String() string      { return "MerchantPayouts([OWNER PROCESS ONLY])" }
func (p *Payouts) GoString() string { return p.String() }
