// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"slices"
)

// Permission is an application integration grant, not an authentication secret
// or a substitute for explicit original financial operation authorization.
type Permission string

const (
	Read                   Permission = "READ"
	Issue                  Permission = "ISSUE"
	MutateInvoice          Permission = "MUTATE_INVOICE"
	Monitor                Permission = "MONITOR"
	Events                 Permission = "EVENTS"
	Notify                 Permission = "NOTIFY"
	AuthorizeRefund        Permission = "AUTHORIZE_REFUND"
	AuthorizeTreasury      Permission = "AUTHORIZE_TREASURY"
	AuthorizeConsolidation Permission = "AUTHORIZE_CONSOLIDATION"
	Prepare                Permission = "PREPARE"
	Fund                   Permission = "FUND"
	Sign                   Permission = "SIGN"
	Submit                 Permission = "SUBMIT"
	Reconcile              Permission = "RECONCILE"
)

func (p Permission) valid() bool {
	return slices.Contains([]Permission{Read, Issue, MutateInvoice, Monitor, Events, Notify, AuthorizeRefund, AuthorizeTreasury, AuthorizeConsolidation, Prepare, Fund, Sign, Submit, Reconcile}, p)
}
func (p Permission) financial() bool {
	return slices.Contains([]Permission{AuthorizeRefund, AuthorizeTreasury, AuthorizeConsolidation, Prepare, Fund, Sign, Submit, Reconcile}, p)
}
func accessName(deployment, actor, grant string) (string, error) {
	if identifiers(deployment, actor, grant) != nil {
		return "", invalid()
	}
	digest, e := recordHash([]any{deployment, actor, grant})
	return "merchant-access-" + digest, e
}

// AccessAdmin borrows public deployment storage for explicit trusted
// administration. Identifiers are not credentials; authenticate in the owning
// application. These facades are not a sandbox against trusted in-process code.
type AccessAdmin struct{ processor *Processor }

func NewAccessAdmin(processor *Processor) (*AccessAdmin, error) {
	if e := processor.valid(); e != nil {
		return nil, e
	}
	return &AccessAdmin{processor}, nil
}
func (a *AccessAdmin) valid() error {
	if a == nil || a.processor == nil {
		return invalid()
	}
	return a.processor.valid()
}
func (a *AccessAdmin) Grant(ctx context.Context, merchant, actor, grant string, permissions []Permission, authorize bool) (*Client, error) {
	if e := a.valid(); e != nil {
		return nil, e
	}
	if !authorize {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(actor, grant) != nil || len(permissions) < 1 || len(permissions) > 14 {
		return nil, invalid()
	}
	scope, e := a.processor.Scope(ctx, merchant)
	if e != nil {
		return nil, e
	}
	names := []string{}
	for _, p := range permissions {
		if !p.valid() || contains(names, string(p)) {
			return nil, invalid()
		}
		if p.financial() && !scope.policy.FinancialRoleAvailable() || scope.policy.Mode == WatchOnlyGateway && (p == Issue || p == MutateInvoice) {
			return nil, financial(sdk.AMBIGUOUS_BROADCAST)
		}
		names = append(names, string(p))
	}
	slices.Sort(names)
	pr, e := scope.policy.Record()
	if e != nil {
		return nil, e
	}
	value := map[string]any{"schema_version": int64(1), "deployment": scope.deployment, "merchant": merchant, "actor": actor, "grant": grant, "policy": pr, "permissions": names, "state": "ACTIVE"}
	name, e := accessName(scope.deployment, actor, grant)
	if e != nil {
		return nil, e
	}
	e = scope.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := scope.store.merchant(tx, merchant, true); e != nil {
			return e
		}
		current, e := scope.profile(tx)
		if e != nil {
			return e
		}
		if current != scope.policy {
			return financial(sdk.NETWORK_MISMATCH)
		}
		rev, old, e := scope.store.checkpoint(tx, merchant, name, map[string]any{})
		if e != nil {
			return e
		}
		if rev >= 0 {
			if !same(old, value) {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		return scope.store.saveCheckpoint(tx, merchant, name, -1, value)
	})
	if e != nil {
		return nil, e
	}
	return NewClient(scope, actor, grant)
}
func (a *AccessAdmin) Revoke(ctx context.Context, merchant, actor, grant string, authorize bool) error {
	if e := a.valid(); e != nil {
		return e
	}
	if !authorize {
		return financial(sdk.AMBIGUOUS_BROADCAST)
	}
	scope, e := a.processor.Scope(ctx, merchant)
	if e != nil {
		return e
	}
	name, e := accessName(scope.deployment, actor, grant)
	if e != nil {
		return e
	}
	return scope.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		rev, v, e := scope.store.checkpoint(tx, merchant, name, map[string]any{})
		if e != nil {
			return e
		}
		if rev < 0 {
			return financial(sdk.AMBIGUOUS_BROADCAST)
		}
		if v["state"] == "REVOKED" {
			return nil
		}
		client := &Client{scope, actor, grant}
		if _, e = client.granted(tx, false); e != nil {
			return e
		}
		v["state"] = "REVOKED"
		return scope.store.saveCheckpoint(tx, merchant, name, rev, v)
	})
}
func (AccessAdmin) String() string      { return "MerchantAccessAdmin([CONTENTS REDACTED])" }
func (a *AccessAdmin) GoString() string { return a.String() }

// Client carries only public scope/actor/grant identities. Every execution
// reloads the durable grant, so retaining a client never retains revoked access.
type Client struct {
	scope        *Scope
	actor, grant string
}

func NewClient(scope *Scope, actor, grant string) (*Client, error) {
	if e := scope.valid(); e != nil {
		return nil, e
	}
	if identifiers(actor, grant) != nil {
		return nil, invalid()
	}
	return &Client{scope, actor, grant}, nil
}
func (c *Client) valid() error {
	if c == nil || c.scope == nil || identifiers(c.actor, c.grant) != nil {
		return invalid()
	}
	return c.scope.valid()
}
func (c *Client) granted(tx *sqlite.Tx, active bool) ([]Permission, error) {
	scope := c.scope
	if _, e := scope.store.merchant(tx, scope.merchant, active); e != nil {
		return nil, e
	}
	current, e := scope.profile(tx)
	if e != nil {
		return nil, e
	}
	if current != scope.policy {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	name, e := accessName(scope.deployment, c.actor, c.grant)
	if e != nil {
		return nil, e
	}
	revision, v, e := scope.store.checkpoint(tx, scope.merchant, name, map[string]any{})
	if e != nil {
		return nil, e
	}
	pr, e := scope.policy.Record()
	if e != nil {
		return nil, e
	}
	if revision < 0 || !same(v["schema_version"], int64(1)) || v["deployment"] != scope.deployment || v["merchant"] != scope.merchant || v["actor"] != c.actor || v["grant"] != c.grant || !same(v["policy"], pr) || v["state"] != "ACTIVE" {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	values, ok := v["permissions"].([]any)
	if !ok || len(values) < 1 || len(values) > 14 {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	permissions := []Permission{}
	for _, v := range values {
		text, ok := v.(string)
		p := Permission(text)
		if !ok || !p.valid() || slices.Contains(permissions, p) {
			return nil, financial(sdk.AMBIGUOUS_BROADCAST)
		}
		if p.financial() && !scope.policy.FinancialRoleAvailable() || scope.policy.Mode == WatchOnlyGateway && (p == Issue || p == MutateInvoice) {
			return nil, financial(sdk.AMBIGUOUS_BROADCAST)
		}
		permissions = append(permissions, p)
	}
	return permissions, nil
}
func (c *Client) Require(ctx context.Context, permission Permission, active bool) error {
	if e := c.valid(); e != nil {
		return e
	}
	if !permission.valid() {
		return invalid()
	}
	return c.scope.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		permissions, e := c.granted(tx, active)
		if e != nil {
			return e
		}
		if !slices.Contains(permissions, permission) {
			return financial(sdk.AMBIGUOUS_BROADCAST)
		}
		return nil
	})
}
func (c *Client) Invoice(ctx context.Context, invoice string) (Invoice, bool, error) {
	if e := c.Require(ctx, Read, false); e != nil {
		return Invoice{}, false, e
	}
	reader, e := c.scope.Invoices(ctx)
	if e != nil {
		return Invoice{}, false, e
	}
	return reader.Get(ctx, invoice)
}
func (c *Client) Invoices(ctx context.Context, after string, limit int) ([]Invoice, error) {
	if e := c.Require(ctx, Read, false); e != nil {
		return nil, e
	}
	reader, e := c.scope.Invoices(ctx)
	if e != nil {
		return nil, e
	}
	return reader.Page(ctx, after, limit)
}
func (c *Client) PaymentTotals(ctx context.Context, invoice string) (PaymentTotals, error) {
	if e := c.Require(ctx, Read, false); e != nil {
		return PaymentTotals{}, e
	}
	reader, e := c.scope.Payments(ctx)
	if e != nil {
		return PaymentTotals{}, e
	}
	return reader.Totals(ctx, invoice)
}
func (c *Client) Lifecycle(ctx context.Context, invoice string, cancel bool, now *int64, authorize bool) (Invoice, error) {
	if e := c.Require(ctx, MutateInvoice, true); e != nil {
		return Invoice{}, e
	}
	engine, e := NewInvoiceLifecycle(ctx, c.scope.store, c.scope.merchant)
	if e != nil {
		return Invoice{}, e
	}
	if cancel {
		return engine.Cancel(ctx, invoice, authorize)
	}
	return engine.Expire(ctx, invoice, now, authorize)
}
func (Client) String() string      { return "MerchantClient([PUBLIC GRANT IDENTITIES REDACTED])" }
func (c *Client) GoString() string { return c.String() }

// InvoiceAPI is an explicitly authorized owner-side controller. Watch-only
// gateway/noncustodial construction rejects an owner-bearing watch mirror.
type InvoiceAPI struct {
	client  *Client
	service *InvoiceService
}

func NewInvoiceAPI(ctx context.Context, client *Client, service *InvoiceService) (*InvoiceAPI, error) {
	if e := client.valid(); e != nil {
		return nil, e
	}
	if service == nil || service.InvoiceLifecycle == nil || service.InvoiceReader == nil || service.allocator == nil || service.store.owner != client.scope.store.owner || service.store.instance != client.scope.store.instance || service.merchant != client.scope.merchant {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	for _, p := range []Permission{Issue, MutateInvoice} {
		if e := client.Require(ctx, p, false); e != nil {
			return nil, e
		}
	}
	if _, mirror := service.allocator.issuer.(*WatchOnlyIssuer); mirror && (client.scope.policy.Mode == NoncustodialProcessor || client.scope.policy.Mode == WatchOnlyGateway) {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	return &InvoiceAPI{client, service}, nil
}
func (a *InvoiceAPI) Create(ctx context.Context, options CreateInvoiceOptions) (Invoice, error) {
	if a == nil || a.client == nil || a.service == nil || a.service.allocator == nil {
		return Invoice{}, invalid()
	}
	for _, p := range []Permission{Issue, MutateInvoice} {
		if e := a.client.Require(ctx, p, true); e != nil {
			return Invoice{}, e
		}
	}
	if e := a.client.scope.RequireWalletRole(ctx, a.service.allocator.issuer.Binding().wallet, "issue", true); e != nil {
		return Invoice{}, e
	}
	return a.service.Create(ctx, options)
}
func (InvoiceAPI) String() string      { return "MerchantInvoiceAPI([OWNER PROCESS ONLY])" }
func (a *InvoiceAPI) GoString() string { return a.String() }

// MonitorAPI retains only a public monitoring engine and revocable grant.
type MonitorAPI struct {
	client *Client
	engine *SettlementEngine
}

func NewMonitorAPI(ctx context.Context, client *Client, engine *SettlementEngine) (*MonitorAPI, error) {
	if e := client.valid(); e != nil {
		return nil, e
	}
	if e := engine.valid(); e != nil {
		return nil, e
	}
	m := engine.monitor
	if m.store.owner != client.scope.store.owner || m.store.instance != client.scope.store.instance || m.merchant != client.scope.merchant {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	if e := client.scope.source(ctx, m.source); e != nil {
		return nil, e
	}
	return &MonitorAPI{client, engine}, nil
}
func (a *MonitorAPI) Step(ctx context.Context, maximum int) (Progress, error) {
	if a == nil || a.client == nil || a.engine == nil {
		return Progress{}, invalid()
	}
	if e := a.client.Require(ctx, Monitor, false); e != nil {
		return Progress{}, e
	}
	if e := a.client.scope.source(ctx, a.engine.monitor.source); e != nil {
		return Progress{}, e
	}
	return a.engine.Step(ctx, maximum)
}
func (a *MonitorAPI) Settlement(ctx context.Context, invoice string) (Settlement, error) {
	if a == nil || a.client == nil || a.engine == nil {
		return Settlement{}, invalid()
	}
	if e := a.client.Require(ctx, Read, false); e != nil {
		return Settlement{}, e
	}
	return a.engine.Settlement(ctx, invoice)
}
func (MonitorAPI) String() string      { return "MerchantMonitorAPI([PUBLIC CONTENTS REDACTED])" }
func (a *MonitorAPI) GoString() string { return a.String() }
