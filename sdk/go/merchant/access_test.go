// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"sync"
	"sync/atomic"
	"testing"
)

func TestMerchantSingleDeploymentConcurrentConfigurationAndImmutableRoles(t *testing.T) {
	s, _ := fixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	if e := s.Register(ctx, "merchant-b", nil, true); e != nil {
		t.Fatal(e)
	}
	processor, e := NewProcessor(s, "single-deployment")
	if e != nil {
		t.Fatal(e)
	}
	var accepted atomic.Int64
	var wg sync.WaitGroup
	for _, merchant := range []string{"merchant-a", "merchant-b"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := processor.Configure(ctx, merchant, ProcessorPolicy{Mode: SingleMerchant}, true); e == nil {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 1 {
		t.Fatal("single merchant violated", accepted.Load())
	}
	if _, e = processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: AuthorizedCustodialProcessor, SpendingPolicyID: "spend", CustodyAuthorizationID: "custody"}, true); e == nil {
		t.Fatal("deployment mode replaced")
	}
	multi, e := NewProcessor(s, "multi-deployment")
	if e != nil {
		t.Fatal(e)
	}
	scope, e := multi.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: NoncustodialProcessor}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = multi.Configure(ctx, "merchant-b", ProcessorPolicy{Mode: NoncustodialProcessor}, true); e != nil {
		t.Fatal(e)
	}
	binding, e := NewWalletBinding("wallet", s.identity.Network(), PrivateWallet, "public-owned-wallet", []string{"monitor", "issue", "spend"})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindWallet(ctx, "merchant-a", binding, true); e != nil {
		t.Fatal(e)
	}
	if _, e = multi.AssignWallet(ctx, "merchant-a", "wallet", []string{"spend"}, true); e == nil {
		t.Fatal("noncustodial spend role")
	}
	roles, e := multi.AssignWallet(ctx, "merchant-a", "wallet", []string{"issue", "monitor"}, true)
	if e != nil || len(roles) != 2 || roles[0] != "monitor" {
		t.Fatal("canonical roles", e)
	}
	if e = scope.RequireWalletRole(ctx, "wallet", "issue", true); e != nil {
		t.Fatal(e)
	}
	if _, e = multi.AssignWallet(ctx, "merchant-a", "wallet", []string{"monitor"}, true); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("immutable role change", e)
	}
	if e = scope.RequireWalletRole(ctx, "wallet", "spend", true); e == nil {
		t.Fatal("unassigned financial role")
	}
}

func TestMerchantGrantsRevocationAndExecutionBoundaryChecks(t *testing.T) {
	s, service, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	processor, _ := NewProcessor(s, "application")
	scope, e := processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: SingleMerchant, SpendingPolicyID: "qualified-policy"}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = processor.AssignWallet(ctx, "merchant-a", "receiving", []string{"monitor", "issue"}, true); e != nil {
		t.Fatal(e)
	}
	admin, _ := NewAccessAdmin(processor)
	permissions := []Permission{Read, Issue, MutateInvoice, Monitor}
	client, e := admin.Grant(ctx, "merchant-a", "authenticated-actor", "grant-one", permissions, true)
	if e != nil {
		t.Fatal(e)
	}
	api, e := NewInvoiceAPI(ctx, client, service)
	if e != nil {
		t.Fatal(e)
	}
	invoice, e := api.Create(ctx, CreateInvoiceOptions{InvoiceID: "application-invoice", OrderReference: "application-order", Amount: testAmount(t, 10), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	if got, found, e := client.Invoice(ctx, invoice.id); e != nil || !found || got.amount.Units() != 10 {
		t.Fatal(e)
	}
	if _, e = admin.Grant(ctx, "merchant-a", "authenticated-actor", "grant-one", []Permission{Read}, true); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("grant replacement", e)
	}
	unknown, _ := NewClient(scope, "authenticated-actor", "unknown-grant")
	if e = unknown.Require(ctx, Read, false); e == nil {
		t.Fatal("identifier invented grant")
	}
	if e = admin.Revoke(ctx, "merchant-a", "authenticated-actor", "grant-one", true); e != nil {
		t.Fatal(e)
	}
	if _, _, e = client.Invoice(ctx, invoice.id); e == nil {
		t.Fatal("stale client read")
	}
	if _, e = api.Create(ctx, CreateInvoiceOptions{InvoiceID: "revoked", OrderReference: "revoked", Amount: testAmount(t, 1), Authorize: true}); e == nil {
		t.Fatal("retained API bypassed revocation")
	}
	if _, e = admin.Grant(ctx, "merchant-a", "authenticated-actor", "grant-one", permissions, true); e == nil {
		t.Fatal("reactivated revoked grant")
	}
	if e = admin.Revoke(ctx, "merchant-a", "authenticated-actor", "grant-one", true); e != nil {
		t.Fatal("idempotent revocation", e)
	}
	if _, found, e := service.Get(ctx, "revoked"); e != nil || found {
		t.Fatal("revoked action issued invoice", e)
	}
}

func TestMerchantWatchOnlyProcessorRejectsPrivateSourceAndOwnerControllers(t *testing.T) {
	s, service, source, _, engine, _ := paymentsFixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	processor, _ := NewProcessor(s, "gateway")
	scope, e := processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: WatchOnlyGateway}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = processor.AssignWallet(ctx, "merchant-a", "receiving", []string{"monitor", "issue"}, true); e == nil {
		t.Fatal("gateway issue role")
	}
	if _, e = processor.AssignWallet(ctx, "merchant-a", "receiving", []string{"monitor"}, true); e != nil {
		t.Fatal(e)
	}
	if _, e = scope.Monitor(ctx, source); e == nil {
		t.Fatal("gateway acquired unverified private source")
	}
	admin, _ := NewAccessAdmin(processor)
	for _, permission := range []Permission{Issue, MutateInvoice, AuthorizeRefund, Sign, Submit} {
		if _, e = admin.Grant(ctx, "merchant-a", "gateway", string(permission), []Permission{permission}, true); e == nil {
			t.Fatal("gateway privileged grant", permission)
		}
	}
	client, e := admin.Grant(ctx, "merchant-a", "gateway", "public", []Permission{Read, Monitor}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = NewMonitorAPI(ctx, client, engine); e == nil {
		t.Fatal("watch facade retained private monitor")
	}
	if _, e = NewInvoiceAPI(ctx, client, service); e == nil {
		t.Fatal("watch facade retained issuer")
	}
	if _, e = scope.Invoices(ctx); e != nil {
		t.Fatal("public reader blocked", e)
	}
	if _, e = scope.Payments(ctx); e != nil {
		t.Fatal("public payment reader blocked", e)
	}
}

func TestMerchantScopeAndGrantCorruptionFailsClosed(t *testing.T) {
	s, _ := fixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	processor, _ := NewProcessor(s, "corruption")
	scope, e := processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: AuthorizedCustodialProcessor, SpendingPolicyID: "spend", CustodyAuthorizationID: "custody"}, true)
	if e != nil {
		t.Fatal(e)
	}
	admin, _ := NewAccessAdmin(processor)
	client, e := admin.Grant(ctx, "merchant-a", "actor", "grant", []Permission{Read, AuthorizeRefund}, true)
	if e != nil {
		t.Fatal(e)
	}
	name, _ := accessName(scope.deployment, "actor", "grant")
	e = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		rev, v, e := s.checkpoint(tx, "merchant-a", name, map[string]any{})
		if e != nil {
			return e
		}
		v["merchant"] = "merchant-b"
		return s.saveCheckpoint(tx, "merchant-a", name, rev, v)
	})
	if e != nil {
		t.Fatal(e)
	}
	if e = client.Require(ctx, Read, false); e == nil {
		t.Fatal("cross merchant grant accepted")
	}
	if _, e = processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: AuthorizedCustodialProcessor, SpendingPolicyID: "replacement", CustodyAuthorizationID: "custody"}, true); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("financial policy replaced", e)
	}
}
