// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math/big"
)

// MerchantFinanceBinding is copied public identity, with borrowed storage only.
// It carries no RPC client, native key, private wallet or operation authority.
type MerchantFinanceBinding struct {
	Store                                         *Store
	Identity                                      Identity
	WalletAlias, SourceIdentity, ApprovalPolicyID string
	Purpose                                       string
}

func (r *WalletRegistry) merchantWallet(ctx context.Context, alias, role string) (string, error) {
	b, e := r.Select(ctx, role, alias)
	if e != nil {
		return "", e
	}
	ep := r.exchange.state.rpc.Endpoint()
	scope, e := NetworkScope(ep.Network())
	if e != nil {
		return "", e
	}
	return Canonical(map[string]any{"endpoint": map[string]any{"scope": scope, "host": ep.Host(), "port": int64(ep.Port()), "scheme": ep.Scheme(), "wallet": ep.Wallet()}, "wallet": b.Wallet, "anchor": b.Anchor})
}
func (s *WithdrawalService) MerchantFinance(ctx context.Context, p merchantaccess.Permit) (MerchantFinanceBinding, error) {
	if !p.Valid() || s.valid() != nil {
		return MerchantFinanceBinding{}, invalid()
	}
	ctx, release, e := s.lease(ctx)
	if e != nil {
		return MerchantFinanceBinding{}, e
	}
	defer release()
	source, e := s.registry.merchantWallet(ctx, s.accounting.alias, s.role)
	if e != nil {
		return MerchantFinanceBinding{}, e
	}
	return MerchantFinanceBinding{s.store, s.registry.exchange.Identity(), s.accounting.alias, source, s.approvalID, s.purpose}, nil
}
func (s *WithdrawalService) MerchantRequireReady(ctx context.Context, p merchantaccess.Permit) error {
	if !p.Valid() || s.valid() != nil {
		return invalid()
	}
	_, e := s.accounting.RequireReady(ctx)
	return e
}

// MerchantFeePreview composes the existing bounded, authenticated economical
// input planner. A quote creates no reservation and grants no execution authority.
func (s *WithdrawalService) MerchantFeePreview(ctx context.Context, p merchantaccess.Permit, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits, rate amounts.FeeRate) (amounts.FeeQuote, string, error) {
	if !p.Valid() || s.valid() != nil || !destination.Valid() || !destination.Network().Equal(s.registry.exchange.Identity().Network()) || value.Units() == 0 || !limits.Valid() || !rate.Valid() {
		return amounts.FeeQuote{}, "", invalid()
	}
	comparison, e := rate.Compare(limits.MaximumRate())
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	if comparison > 0 {
		return amounts.FeeQuote{}, "", financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if e = s.MerchantRequireReady(ctx, p); e != nil {
		return amounts.FeeQuote{}, "", e
	}
	optimizer, e := NewMercaWeaveOptimizer(s.registry, s.accounting.alias)
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	plan, e := optimizer.PlanInputs(ctx, value, limits.MaximumFee(), 1000)
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	metrics, e := plan.Estimates()
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	inputBytes, e := number(metrics["estimated_input_bytes"])
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	cost, e := number(metrics["estimated_verification_cost"])
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	count := int64(len(plan.inputs))
	compact := int64(1)
	if count >= 253 {
		compact = 3
	}
	size, e := amounts.NewFeeSize(97+compact+inputBytes, 95+compact+41*count, cost, 20)
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	quote, e := amounts.NewFeeQuote(rate, size, true)
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	fee, e := quote.Fee()
	if e != nil {
		return amounts.FeeQuote{}, "", e
	}
	if e = limits.Validate(fee, size.Effective()); e != nil {
		return amounts.FeeQuote{}, "", e
	}
	return quote, plan.ObservedTip, nil
}
func (s *WithdrawalService) MerchantLiquidity(ctx context.Context, p merchantaccess.Permit, policy LiquidityPolicy) (LiquidityObservation, error) {
	if !p.Valid() || s.valid() != nil {
		return LiquidityObservation{}, invalid()
	}
	if e := s.MerchantRequireReady(ctx, p); e != nil {
		return LiquidityObservation{}, e
	}
	monitor, e := NewLiquidityMonitor(ctx, s.registry, s.accounting.alias, policy)
	if e != nil {
		return LiquidityObservation{}, e
	}
	return monitor.Observe(ctx)
}

// MerchantCheckLiquidity adds back only this original operation's reservations;
// other workers' inputs remain unavailable. Exact wide arithmetic avoids wrap.
func (s *WithdrawalService) MerchantCheckLiquidity(ctx context.Context, p merchantaccess.Permit, operation string, policy LiquidityPolicy) error {
	if !p.Valid() || s.valid() != nil {
		return invalid()
	}
	available, e := s.MerchantLiquidity(ctx, p, policy)
	if e != nil {
		return e
	}
	if !available.Complete || available.Available == nil {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	row, found, e := s.store.Withdrawal(ctx, s.instance, operation)
	if e != nil {
		return e
	}
	if !found {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	approved, e := row.Approved()
	if e != nil {
		return e
	}
	if approved["wallet_alias"] != s.accounting.alias {
		return financial(sdk.NETWORK_MISMATCH)
	}
	units, e := number(approved["units"])
	if e != nil {
		return e
	}
	maximum, e := number(approved["maximum_network_fee"])
	if e != nil {
		return e
	}
	inputs, e := withdrawalInputs(row)
	if e != nil {
		return e
	}
	remaining := big.NewInt(available.Available.Units())
	for _, v := range inputs {
		remaining.Add(remaining, big.NewInt(v.Amount.Units()))
	}
	remaining.Sub(remaining, big.NewInt(units))
	remaining.Sub(remaining, big.NewInt(maximum))
	if remaining.Cmp(big.NewInt(policy.Minimum.Units())) < 0 {
		return financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	return nil
}
func (s *ConsolidationService) MerchantConfiguration(ctx context.Context, p merchantaccess.Permit) (MerchantFinanceBinding, map[string]any, error) {
	if !p.Valid() || s == nil || s.target == nil || s.WithdrawalService == nil {
		return MerchantFinanceBinding{}, nil, invalid()
	}
	source, e := s.registry.merchantWallet(ctx, s.target.alias, "hot")
	if e != nil {
		return MerchantFinanceBinding{}, nil, e
	}
	return MerchantFinanceBinding{s.store, s.registry.exchange.Identity(), s.target.alias, source, s.approvalID, s.purpose}, s.policy.Record(), nil
}

// MerchantWithdrawal reads original qualified engine evidence inside the same
// borrowed merchant transaction, avoiding nested transactions or stale copies.
func (s *Store) MerchantWithdrawal(p merchantaccess.Permit, tx *sqlite.Tx, instance, operation string) (WithdrawalRecord, bool, error) {
	if !p.Valid() || s == nil || s.state == nil || tx == nil || identifiers(instance, operation) != nil {
		return WithdrawalRecord{}, false, invalid()
	}
	return withdrawalRow(tx, instance, operation)
}

func (s *TreasuryService) MerchantProfile(ctx context.Context, p merchantaccess.Permit, custody, digest string) (OfflineCustodyManifest, error) {
	if !p.Valid() || s == nil || s.WithdrawalService == nil {
		return OfflineCustodyManifest{}, invalid()
	}
	return s.profile(ctx, custody, digest)
}
func (s *TreasuryService) MerchantLiquidityPolicy(p merchantaccess.Permit) (LiquidityPolicy, error) {
	if !p.Valid() || s == nil || s.liquidity == nil {
		return LiquidityPolicy{}, invalid()
	}
	return s.liquidity.policy, nil
}

func (MerchantFinanceBinding) String() string     { return "MerchantFinanceBinding([CONTENTS REDACTED])" }
func (b MerchantFinanceBinding) GoString() string { return b.String() }

// MerchantConsolidationComparison reuses qualified same-count constructions;
// it compares this structure only and makes no universal savings promise.
func MerchantConsolidationComparison(p merchantaccess.Permit, preview ConsolidationPreview, rate amounts.FeeRate) (map[string]any, error) {
	if !p.Valid() || len(preview.inputs) < 1 || !preview.destination.Valid() || !rate.Valid() {
		return nil, invalid()
	}
	baseline, e := consolidationMetrics(preview.inputs, map[string]string{}, preview.destination)
	if e != nil {
		return nil, e
	}
	size, ok := baseline["estimated_fee_size"].(int64)
	if !ok {
		return nil, invalid()
	}
	standard, e := rate.Fee(size)
	if e != nil {
		return nil, e
	}
	grouped, e := preview.Estimates()
	if e != nil {
		return nil, e
	}
	groupBytes, e := number(grouped["estimated_serialized_bytes"])
	if e != nil {
		return nil, e
	}
	standardBytes, ok := baseline["estimated_serialized_bytes"].(int64)
	if !ok {
		return nil, invalid()
	}
	return map[string]any{"grouped": grouped, "same_count_standard": baseline, "standard_fee_base_units": big.NewInt(standard.Units()).String(), "grouped_fee_base_units": big.NewInt(preview.fee.Units()).String(), "saved_fee_base_units": big.NewInt(standard.Units() - preview.fee.Units()).String(), "saved_serialized_bytes": standardBytes - groupBytes, "hypothetical_standard_baseline": true, "universal_savings_guaranteed": false}, nil
}
