// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
)

// RefundAPI revalidates grant, merchant scope, wallet role and approval policy
// at every execution boundary. Explicit original financial authorization remains
// mandatory. A watch-only or noncustodial gateway cannot retain this controller.
type RefundAPI struct {
	client  *Client
	service *RefundService
}

func NewRefundAPI(ctx context.Context, client *Client, service *RefundService) (*RefundAPI, error) {
	if e := client.valid(); e != nil {
		return nil, e
	}
	if e := service.validRefund(); e != nil {
		return nil, e
	}
	scope := client.scope
	if scope.policy.Mode == WatchOnlyGateway || scope.policy.Mode == NoncustodialProcessor {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if service.store.owner != scope.store.owner || service.store.instance != scope.store.instance || service.merchant != scope.merchant {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	return &RefundAPI{client, service}, nil
}
func (a *RefundAPI) check(ctx context.Context, permission Permission, active bool) error {
	if a == nil || a.client == nil || a.service == nil {
		return invalid()
	}
	scope := a.client.scope
	if scope.policy.Mode == WatchOnlyGateway || scope.policy.Mode == NoncustodialProcessor {
		return financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if a.service.store.owner != scope.store.owner || a.service.store.instance != scope.store.instance || a.service.merchant != scope.merchant {
		return financial(sdk.NETWORK_MISMATCH)
	}
	if e := a.client.Require(ctx, permission, active); e != nil {
		return e
	}
	role := "spend"
	if permission == Read {
		role = "monitor"
	}
	if e := scope.RequireWalletRole(ctx, a.service.financeWallet, role, active); e != nil {
		return e
	}
	if permission != Read {
		binding, e := a.service.engine.MerchantFinance(ctx, merchantaccess.Controller())
		if e != nil {
			return e
		}
		if binding.ApprovalPolicyID != scope.policy.SpendingPolicyID {
			return financial(sdk.AMBIGUOUS_BROADCAST)
		}
	}
	return nil
}
func (a *RefundAPI) Get(ctx context.Context, id string) (Refund, error) {
	if e := a.check(ctx, Read, false); e != nil {
		return Refund{}, e
	}
	return a.service.Get(ctx, id)
}
func (a *RefundAPI) Balance(ctx context.Context, invoice string) (RefundBalance, error) {
	if e := a.check(ctx, Read, false); e != nil {
		return RefundBalance{}, e
	}
	return a.service.Balance(ctx, invoice)
}
func (a *RefundAPI) Preview(ctx context.Context, invoice string, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits, rate amounts.FeeRate) (RefundPreview, error) {
	if e := a.check(ctx, Read, false); e != nil {
		return RefundPreview{}, e
	}
	return a.service.Preview(ctx, invoice, destination, value, limits, rate)
}
func (a *RefundAPI) Authorize(ctx context.Context, o RefundAuthorization) (Refund, error) {
	if e := a.check(ctx, AuthorizeRefund, true); e != nil {
		return Refund{}, e
	}
	return a.service.Authorize(ctx, o)
}
func (a *RefundAPI) Claim(ctx context.Context, id string) (exchange.OperationClaim, error) {
	if e := a.check(ctx, Prepare, true); e != nil {
		return exchange.OperationClaim{}, e
	}
	return a.service.Claim(ctx, id)
}
func (a *RefundAPI) Reserve(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error) {
	if e := a.check(ctx, Prepare, true); e != nil {
		return Refund{}, e
	}
	return a.service.Reserve(ctx, id, claim)
}
func (a *RefundAPI) Construct(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error) {
	if e := a.check(ctx, Prepare, true); e != nil {
		return Refund{}, e
	}
	return a.service.Construct(ctx, id, claim)
}
func (a *RefundAPI) Fund(ctx context.Context, id string, claim exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (Refund, error) {
	if e := a.check(ctx, Fund, true); e != nil {
		return Refund{}, e
	}
	return a.service.Fund(ctx, id, claim, rate, authorize)
}
func (a *RefundAPI) Sign(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error) {
	if e := a.check(ctx, Sign, true); e != nil {
		return Refund{}, e
	}
	return a.service.Sign(ctx, id, claim, authorize)
}
func (a *RefundAPI) Validate(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error) {
	if e := a.check(ctx, Submit, true); e != nil {
		return Refund{}, e
	}
	return a.service.Validate(ctx, id, claim)
}
func (a *RefundAPI) Broadcast(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error) {
	if e := a.check(ctx, Submit, true); e != nil {
		return Refund{}, e
	}
	return a.service.Broadcast(ctx, id, claim, authorize)
}
func (a *RefundAPI) Reconcile(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error) {
	if e := a.check(ctx, Reconcile, false); e != nil {
		return Refund{}, e
	}
	return a.service.Reconcile(ctx, id, claim)
}
func (a *RefundAPI) Cancel(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error) {
	if e := a.check(ctx, Reconcile, false); e != nil {
		return Refund{}, e
	}
	return a.service.Cancel(ctx, id, claim, authorize)
}
func (a *RefundAPI) RecoverSubmission(ctx context.Context, id string, authorize bool) (exchange.OperationClaim, error) {
	if e := a.check(ctx, Reconcile, false); e != nil {
		return exchange.OperationClaim{}, e
	}
	return a.service.RecoverSubmission(ctx, id, authorize)
}
func (RefundAPI) String() string      { return "MerchantRefundAPI([OWNER PROCESS ONLY])" }
func (a *RefundAPI) GoString() string { return a.String() }
