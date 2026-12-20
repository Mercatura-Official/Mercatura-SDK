# Package merchant

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/merchant`.

[Capability guide](../MERCHANT.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="issuer"></a>

## Issuer

Issuer is a sealed original-operation boundary. Only SDK implementations can
satisfy it. Owner-side issuers must never be retained by read-only gateways.

```go
type Issuer interface {
	Binding() WalletBinding
	Context() (map[string]any, error)
	Issue(context.Context, string, string, bool) (addresses.Address, map[string]any, error)
	Recover(context.Context, string, string, bool) (addresses.Address, map[string]any, error)
	check(context.Context) error
	ready(context.Context, string) error
	sharedStore() *exchange.Store
}
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="independentissuer"></a>

## IndependentIssuer

IndependentIssuer borrows the explicitly supplied qualified manager. It owns
no wallet lifetime and starts no worker. Group is required only for MercaWeave.

```go
type IndependentIssuer struct {
	database *wallet.Database
	standard *wallet.AddressManager
	grouped  *wallet.GroupAddressManager
	group    wallet.WalletGroup
	binding  WalletBinding
	context  string
}
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="newindependentissuer"></a>

## NewIndependentIssuer

```go
func NewIndependentIssuer(ctx context.Context, standard *wallet.AddressManager, grouped *wallet.GroupAddressManager, group wallet.WalletGroup) (*IndependentIssuer, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="independentissuer-binding"></a>

## *IndependentIssuer.Binding

```go
func (i *IndependentIssuer) Binding() WalletBinding
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="independentissuer-context"></a>

## *IndependentIssuer.Context

```go
func (i *IndependentIssuer) Context() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="independentissuer-issue"></a>

## *IndependentIssuer.Issue

```go
func (i *IndependentIssuer) Issue(ctx context.Context, operation, scheme string, authorize bool) (addresses.Address, map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="independentissuer-recover"></a>

## *IndependentIssuer.Recover

```go
func (i *IndependentIssuer) Recover(ctx context.Context, operation, scheme string, authorize bool) (addresses.Address, map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="independentissuer-string"></a>

## IndependentIssuer.String

```go
func (IndependentIssuer) String() string
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="independentissuer-gostring"></a>

## *IndependentIssuer.GoString

```go
func (i *IndependentIssuer) GoString() string
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="rpcissuer"></a>

## RPCIssuer

RPCIssuer borrows the qualified exchange address allocator, retaining original
issuance/backup evidence. Recovery never invents a missing original operation.

```go
type RPCIssuer struct {
	allocator                  *exchange.AddressAllocator
	store                      *exchange.Store
	binding                    WalletBinding
	context, alias, backupPath string
}
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="newrpcissuer"></a>

## NewRPCIssuer

```go
func NewRPCIssuer(ctx context.Context, allocator *exchange.AddressAllocator, alias, backupPath string) (*RPCIssuer, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="rpcissuer-binding"></a>

## *RPCIssuer.Binding

```go
func (i *RPCIssuer) Binding() WalletBinding
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="rpcissuer-context"></a>

## *RPCIssuer.Context

```go
func (i *RPCIssuer) Context() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="rpcissuer-issue"></a>

## *RPCIssuer.Issue

```go
func (i *RPCIssuer) Issue(ctx context.Context, operation, scheme string, authorize bool) (addresses.Address, map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="rpcissuer-recover"></a>

## *RPCIssuer.Recover

```go
func (i *RPCIssuer) Recover(ctx context.Context, operation, scheme string, authorize bool) (addresses.Address, map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="rpcissuer-string"></a>

## RPCIssuer.String

```go
func (RPCIssuer) String() string
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="rpcissuer-gostring"></a>

## *RPCIssuer.GoString

```go
func (i *RPCIssuer) GoString() string
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="watchonlyissuer"></a>

## WatchOnlyIssuer

WatchOnlyIssuer is an OWNER-PROCESS coordinator. Give a gateway only its public
database and InvoiceReader, never this value or its private owner issuer.

```go
type WatchOnlyIssuer struct {
	owner   Issuer
	public  *IndependentIssuer
	binding WalletBinding
	context string
}
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="newwatchonlyissuer"></a>

## NewWatchOnlyIssuer

```go
func NewWatchOnlyIssuer(ctx context.Context, owner Issuer, public *IndependentIssuer) (*WatchOnlyIssuer, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="watchonlyissuer-binding"></a>

## *WatchOnlyIssuer.Binding

```go
func (i *WatchOnlyIssuer) Binding() WalletBinding
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="watchonlyissuer-context"></a>

## *WatchOnlyIssuer.Context

```go
func (i *WatchOnlyIssuer) Context() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="watchonlyissuer-issue"></a>

## *WatchOnlyIssuer.Issue

```go
func (i *WatchOnlyIssuer) Issue(ctx context.Context, op, scheme string, authorize bool) (addresses.Address, map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="watchonlyissuer-recover"></a>

## *WatchOnlyIssuer.Recover

```go
func (i *WatchOnlyIssuer) Recover(ctx context.Context, op, scheme string, authorize bool) (addresses.Address, map[string]any, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="watchonlyissuer-string"></a>

## WatchOnlyIssuer.String

```go
func (WatchOnlyIssuer) String() string
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="watchonlyissuer-gostring"></a>

## *WatchOnlyIssuer.GoString

```go
func (i *WatchOnlyIssuer) GoString() string
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="addressallocator"></a>

## AddressAllocator

AddressAllocator borrows an issuer only in the authorized owner process.
It commits original intent before issuance; uncertain operations require Recover.

```go
type AddressAllocator struct {
	store    *Store
	merchant string
	issuer   Issuer
}
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="newaddressallocator"></a>

## NewAddressAllocator

```go
func NewAddressAllocator(ctx context.Context, store *Store, merchant string, issuer Issuer) (*AddressAllocator, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="addressallocator-allocate"></a>

## *AddressAllocator.Allocate

```go
func (a *AddressAllocator) Allocate(ctx context.Context, request AllocationRequest) (Allocation, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="addressallocator-reconcile"></a>

## *AddressAllocator.Reconcile

```go
func (a *AddressAllocator) Reconcile(ctx context.Context, invoice string, authorize bool) (Allocation, error)
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="addressallocator-string"></a>

## AddressAllocator.String

```go
func (AddressAllocator) String() string
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="addressallocator-gostring"></a>

## *AddressAllocator.GoString

```go
func (a *AddressAllocator) GoString() string
```

[Source](../../../sdk/go/merchant/addresses.go)

<a id="permission"></a>

## Permission

Permission is an application integration grant, not an authentication secret
or a substitute for explicit original financial operation authorization.

```go
type Permission string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="read"></a>

## Read

```go
const Read Permission = "READ"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="issue"></a>

## Issue

```go
const Issue Permission = "ISSUE"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="mutateinvoice"></a>

## MutateInvoice

```go
const MutateInvoice Permission = "MUTATE_INVOICE"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="monitor"></a>

## Monitor

```go
const Monitor Permission = "MONITOR"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="events"></a>

## Events

```go
const Events Permission = "EVENTS"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="notify"></a>

## Notify

```go
const Notify Permission = "NOTIFY"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="authorizerefund"></a>

## AuthorizeRefund

```go
const AuthorizeRefund Permission = "AUTHORIZE_REFUND"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="authorizetreasury"></a>

## AuthorizeTreasury

```go
const AuthorizeTreasury Permission = "AUTHORIZE_TREASURY"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="authorizeconsolidation"></a>

## AuthorizeConsolidation

```go
const AuthorizeConsolidation Permission = "AUTHORIZE_CONSOLIDATION"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="prepare"></a>

## Prepare

```go
const Prepare Permission = "PREPARE"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="fund"></a>

## Fund

```go
const Fund Permission = "FUND"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="sign"></a>

## Sign

```go
const Sign Permission = "SIGN"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="submit"></a>

## Submit

```go
const Submit Permission = "SUBMIT"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="reconcile"></a>

## Reconcile

```go
const Reconcile Permission = "RECONCILE"
```

[Source](../../../sdk/go/merchant/api.go)

<a id="accessadmin"></a>

## AccessAdmin

AccessAdmin borrows public deployment storage for explicit trusted
administration. Identifiers are not credentials; authenticate in the owning
application. These facades are not a sandbox against trusted in-process code.

```go
type AccessAdmin struct{ processor *Processor }
```

[Source](../../../sdk/go/merchant/api.go)

<a id="newaccessadmin"></a>

## NewAccessAdmin

```go
func NewAccessAdmin(processor *Processor) (*AccessAdmin, error)
```

[Source](../../../sdk/go/merchant/api.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="accessadmin-grant"></a>

## *AccessAdmin.Grant

```go
func (a *AccessAdmin) Grant(ctx context.Context, merchant, actor, grant string, permissions []Permission, authorize bool) (*Client, error)
```

[Source](../../../sdk/go/merchant/api.go)

<a id="accessadmin-revoke"></a>

## *AccessAdmin.Revoke

```go
func (a *AccessAdmin) Revoke(ctx context.Context, merchant, actor, grant string, authorize bool) error
```

[Source](../../../sdk/go/merchant/api.go)

<a id="accessadmin-string"></a>

## AccessAdmin.String

```go
func (AccessAdmin) String() string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="accessadmin-gostring"></a>

## *AccessAdmin.GoString

```go
func (a *AccessAdmin) GoString() string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="client"></a>

## Client

Client carries only public scope/actor/grant identities. Every execution
reloads the durable grant, so retaining a client never retains revoked access.

```go
type Client struct {
	scope        *Scope
	actor, grant string
}
```

[Source](../../../sdk/go/merchant/api.go)

<a id="newclient"></a>

## NewClient

```go
func NewClient(scope *Scope, actor, grant string) (*Client, error)
```

[Source](../../../sdk/go/merchant/api.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="client-require"></a>

## *Client.Require

```go
func (c *Client) Require(ctx context.Context, permission Permission, active bool) error
```

[Source](../../../sdk/go/merchant/api.go)

<a id="client-invoice"></a>

## *Client.Invoice

```go
func (c *Client) Invoice(ctx context.Context, invoice string) (Invoice, bool, error)
```

[Source](../../../sdk/go/merchant/api.go)

<a id="client-invoices"></a>

## *Client.Invoices

```go
func (c *Client) Invoices(ctx context.Context, after string, limit int) ([]Invoice, error)
```

[Source](../../../sdk/go/merchant/api.go)

<a id="client-paymenttotals"></a>

## *Client.PaymentTotals

```go
func (c *Client) PaymentTotals(ctx context.Context, invoice string) (PaymentTotals, error)
```

[Source](../../../sdk/go/merchant/api.go)

<a id="client-lifecycle"></a>

## *Client.Lifecycle

```go
func (c *Client) Lifecycle(ctx context.Context, invoice string, cancel bool, now *int64, authorize bool) (Invoice, error)
```

[Source](../../../sdk/go/merchant/api.go)

<a id="client-string"></a>

## Client.String

```go
func (Client) String() string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="client-gostring"></a>

## *Client.GoString

```go
func (c *Client) GoString() string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="invoiceapi"></a>

## InvoiceAPI

InvoiceAPI is an explicitly authorized owner-side controller. Watch-only
gateway/noncustodial construction rejects an owner-bearing watch mirror.

```go
type InvoiceAPI struct {
	client  *Client
	service *InvoiceService
}
```

[Source](../../../sdk/go/merchant/api.go)

<a id="newinvoiceapi"></a>

## NewInvoiceAPI

```go
func NewInvoiceAPI(ctx context.Context, client *Client, service *InvoiceService) (*InvoiceAPI, error)
```

[Source](../../../sdk/go/merchant/api.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="invoiceapi-create"></a>

## *InvoiceAPI.Create

```go
func (a *InvoiceAPI) Create(ctx context.Context, options CreateInvoiceOptions) (Invoice, error)
```

[Source](../../../sdk/go/merchant/api.go)

<a id="invoiceapi-string"></a>

## InvoiceAPI.String

```go
func (InvoiceAPI) String() string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="invoiceapi-gostring"></a>

## *InvoiceAPI.GoString

```go
func (a *InvoiceAPI) GoString() string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="monitorapi"></a>

## MonitorAPI

MonitorAPI retains only a public monitoring engine and revocable grant.

```go
type MonitorAPI struct {
	client *Client
	engine *SettlementEngine
}
```

[Source](../../../sdk/go/merchant/api.go)

<a id="newmonitorapi"></a>

## NewMonitorAPI

```go
func NewMonitorAPI(ctx context.Context, client *Client, engine *SettlementEngine) (*MonitorAPI, error)
```

[Source](../../../sdk/go/merchant/api.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="monitorapi-step"></a>

## *MonitorAPI.Step

```go
func (a *MonitorAPI) Step(ctx context.Context, maximum int) (Progress, error)
```

[Source](../../../sdk/go/merchant/api.go)

<a id="monitorapi-settlement"></a>

## *MonitorAPI.Settlement

```go
func (a *MonitorAPI) Settlement(ctx context.Context, invoice string) (Settlement, error)
```

[Source](../../../sdk/go/merchant/api.go)

<a id="monitorapi-string"></a>

## MonitorAPI.String

```go
func (MonitorAPI) String() string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="monitorapi-gostring"></a>

## *MonitorAPI.GoString

```go
func (a *MonitorAPI) GoString() string
```

[Source](../../../sdk/go/merchant/api.go)

<a id="consolidationpreview"></a>

## ConsolidationPreview

```go
type ConsolidationPreview struct {
	merchant, wallet, target, comparison string
	plan                                 exchange.ConsolidationPreview
}
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-merchantid"></a>

## ConsolidationPreview.MerchantID

```go
func (p ConsolidationPreview) MerchantID() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-walletid"></a>

## ConsolidationPreview.WalletID

```go
func (p ConsolidationPreview) WalletID() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-targetwalletid"></a>

## ConsolidationPreview.TargetWalletID

```go
func (p ConsolidationPreview) TargetWalletID() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-plan"></a>

## ConsolidationPreview.Plan

```go
func (p ConsolidationPreview) Plan() exchange.ConsolidationPreview
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-comparison"></a>

## ConsolidationPreview.Comparison

```go
func (p ConsolidationPreview) Comparison() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-financialauthorization"></a>

## ConsolidationPreview.FinancialAuthorization

```go
func (ConsolidationPreview) FinancialAuthorization() bool
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-reservationcreated"></a>

## ConsolidationPreview.ReservationCreated

```go
func (ConsolidationPreview) ReservationCreated() bool
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-string"></a>

## ConsolidationPreview.String

```go
func (ConsolidationPreview) String() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationpreview-gostring"></a>

## ConsolidationPreview.GoString

```go
func (p ConsolidationPreview) GoString() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidation"></a>

## Consolidation

Consolidation delegates selection, signing, submission and independent target
receipt verification to the actual qualified exchange consolidation engine.
Merchant receiving addresses can never become an internal transfer target.

```go
type Consolidation struct {
	finance *finance
	engine  *exchange.ConsolidationService
	target  string
}
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="newconsolidation"></a>

## NewConsolidation

```go
func NewConsolidation(ctx context.Context, store *Store, merchant string, engine *exchange.ConsolidationService, configuration string, authorize bool) (*Consolidation, error)
```

[Source](../../../sdk/go/merchant/consolidation.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="consolidation-get"></a>

## *Consolidation.Get

```go
func (c *Consolidation) Get(ctx context.Context, local string) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidation-pipeline"></a>

## *Consolidation.Pipeline

```go
func (c *Consolidation) Pipeline(ctx context.Context, local string) (*OperationController, error)
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidation-preview"></a>

## *Consolidation.Preview

```go
func (c *Consolidation) Preview(ctx context.Context, rate amounts.FeeRate, limits amounts.FeeLimits) (ConsolidationPreview, bool, error)
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidationauthorization"></a>

## ConsolidationAuthorization

```go
type ConsolidationAuthorization struct {
	LocalID          string
	Preview          ConsolidationPreview
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	Authorize        bool
}
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidation-authorize"></a>

## *Consolidation.Authorize

```go
func (c *Consolidation) Authorize(ctx context.Context, o ConsolidationAuthorization) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidation-string"></a>

## Consolidation.String

```go
func (Consolidation) String() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="consolidation-gostring"></a>

## *Consolidation.GoString

```go
func (c *Consolidation) GoString() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="independentconsolidation"></a>

## IndependentConsolidation

IndependentConsolidation retains a reconstructed PUBLIC-ONLY planner graph.
It offers no claim, reserve, sign or submission API. A private input planner's
custody owner is dropped before this controller can be returned or retained.

```go
type IndependentConsolidation struct {
	store            *Store
	merchant, wallet string
	planner          *wallet.GroupConsolidationPlanner
	database         *wallet.Database
	allowed          []addresses.Address
}
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="newindependentconsolidation"></a>

## NewIndependentConsolidation

```go
func NewIndependentConsolidation(ctx context.Context, store *Store, merchant string, planner *wallet.GroupConsolidationPlanner, allowed []addresses.Address, configuration string, authorize bool) (*IndependentConsolidation, error)
```

[Source](../../../sdk/go/merchant/consolidation.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="independentconsolidation-preview"></a>

## *IndependentConsolidation.Preview

```go
func (c *IndependentConsolidation) Preview(ctx context.Context, destination addresses.Address, rate amounts.FeeRate, limits amounts.FeeLimits, inputs []id.Outpoint) (wallet.GroupConsolidationPreview, error)
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="independentconsolidation-string"></a>

## IndependentConsolidation.String

```go
func (IndependentConsolidation) String() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="independentconsolidation-gostring"></a>

## *IndependentConsolidation.GoString

```go
func (c *IndependentConsolidation) GoString() string
```

[Source](../../../sdk/go/merchant/consolidation.go)

<a id="event"></a>

## Event

Event retains the exact original canonical merchant body and stable ID.
Delivery sequence belongs to the separate durable consumer stream. Replays
are at least once and never authorize signing, spending, refunds or fulfillment.

```go
type Event struct {
	id, kind, sequence, body string
	replay                   bool
}
```

[Source](../../../sdk/go/merchant/events.go)

<a id="event-id"></a>

## Event.ID

```go
func (e Event) ID() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="event-type"></a>

## Event.Type

```go
func (e Event) Type() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="event-sequence"></a>

## Event.Sequence

```go
func (e Event) Sequence() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="event-exactbody"></a>

## Event.ExactBody

```go
func (e Event) ExactBody() []byte
```

[Source](../../../sdk/go/merchant/events.go)

<a id="event-replay"></a>

## Event.Replay

```go
func (e Event) Replay() bool
```

[Source](../../../sdk/go/merchant/events.go)

<a id="event-string"></a>

## Event.String

```go
func (Event) String() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="event-gostring"></a>

## Event.GoString

```go
func (e Event) GoString() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventidentity"></a>

## EventIdentity

```go
func EventIdentity(store *Store, merchant string) (events.Identity, error)
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream"></a>

## EventStream

EventStream borrows a scoped public merchant reader and a dedicated qualified
event store. Commit saves the original source cursor/proof with outer events;
interruption after that commit only repeats bounded outbox release.

```go
type EventStream struct {
	*InvoiceReader
	events *events.Store
}
```

[Source](../../../sdk/go/merchant/events.go)

<a id="neweventstream"></a>

## NewEventStream

```go
func NewEventStream(ctx context.Context, store *Store, merchant string, eventStore *events.Store) (*EventStream, error)
```

[Source](../../../sdk/go/merchant/events.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="publishprogress"></a>

## PublishProgress

```go
type PublishProgress struct {
	Published, Released int
	SourceAfter         int64
	Complete            bool
}
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream-publish"></a>

## *EventStream.Publish

```go
func (s *EventStream) Publish(ctx context.Context, maximum int) (out PublishProgress, err error)
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream-subscribe"></a>

## *EventStream.Subscribe

```go
func (s *EventStream) Subscribe(ctx context.Context, consumer string) error
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream-closesubscription"></a>

## *EventStream.CloseSubscription

```go
func (s *EventStream) CloseSubscription(ctx context.Context, consumer string) error
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream-read"></a>

## *EventStream.Read

```go
func (s *EventStream) Read(ctx context.Context, consumer string, limit int) (out []Event, err error)
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream-acknowledge"></a>

## *EventStream.Acknowledge

```go
func (s *EventStream) Acknowledge(ctx context.Context, consumer, sequence string) error
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream-dispatchcallbacks"></a>

## *EventStream.DispatchCallbacks

DispatchCallbacks is synchronous and caller-driven. The trusted callback must
honor ctx. A failed callback records retry evidence and is never acknowledged.

```go
// DispatchCallbacks is synchronous and caller-driven. The trusted callback must
// honor ctx. A failed callback records retry evidence and is never acknowledged.
func (s *EventStream) DispatchCallbacks(ctx context.Context, consumer string, maximum int, callback func(context.Context, Event) error) (int, error)
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream-string"></a>

## EventStream.String

```go
func (EventStream) String() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventstream-gostring"></a>

## *EventStream.GoString

```go
func (s *EventStream) GoString() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventsapi"></a>

## EventsAPI

```go
type EventsAPI struct {
	client *Client
	stream *EventStream
}
```

[Source](../../../sdk/go/merchant/events.go)

<a id="neweventsapi"></a>

## NewEventsAPI

```go
func NewEventsAPI(client *Client, stream *EventStream) (*EventsAPI, error)
```

[Source](../../../sdk/go/merchant/events.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="eventsapi-publish"></a>

## *EventsAPI.Publish

```go
func (a *EventsAPI) Publish(ctx context.Context, maximum int) (PublishProgress, error)
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventsapi-subscribe"></a>

## *EventsAPI.Subscribe

```go
func (a *EventsAPI) Subscribe(ctx context.Context, consumer string) error
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventsapi-read"></a>

## *EventsAPI.Read

```go
func (a *EventsAPI) Read(ctx context.Context, consumer string, limit int) ([]Event, error)
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventsapi-acknowledge"></a>

## *EventsAPI.Acknowledge

```go
func (a *EventsAPI) Acknowledge(ctx context.Context, consumer, sequence string) error
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventsapi-closesubscription"></a>

## *EventsAPI.CloseSubscription

CloseSubscription remains allowed after grant revocation; it grants no access.

```go
// CloseSubscription remains allowed after grant revocation; it grants no access.
func (a *EventsAPI) CloseSubscription(ctx context.Context, consumer string) error
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventsapi-string"></a>

## EventsAPI.String

```go
func (EventsAPI) String() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="eventsapi-gostring"></a>

## *EventsAPI.GoString

```go
func (a *EventsAPI) GoString() string
```

[Source](../../../sdk/go/merchant/events.go)

<a id="financialoperation"></a>

## FinancialOperation

FinancialOperation is a copied merchant-local projection of original engine
evidence. It carries neither claim tokens nor a replacement transaction.

```go
type FinancialOperation struct {
	merchant, local, operation, kind, state, terms, txid string
	fee                                                  *amounts.Amount
}
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-merchantid"></a>

## FinancialOperation.MerchantID

```go
func (o FinancialOperation) MerchantID() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-localid"></a>

## FinancialOperation.LocalID

```go
func (o FinancialOperation) LocalID() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-operationid"></a>

## FinancialOperation.OperationID

```go
func (o FinancialOperation) OperationID() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-kind"></a>

## FinancialOperation.Kind

```go
func (o FinancialOperation) Kind() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-state"></a>

## FinancialOperation.State

```go
func (o FinancialOperation) State() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-transactionid"></a>

## FinancialOperation.TransactionID

```go
func (o FinancialOperation) TransactionID() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-terms"></a>

## FinancialOperation.Terms

```go
func (o FinancialOperation) Terms() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-fee"></a>

## FinancialOperation.Fee

```go
func (o FinancialOperation) Fee() (amounts.Amount, bool)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-string"></a>

## FinancialOperation.String

```go
func (FinancialOperation) String() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialoperation-gostring"></a>

## FinancialOperation.GoString

```go
func (o FinancialOperation) GoString() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller"></a>

## OperationController

OperationController is an explicitly obtained owner-side handle for one
immutable merchant intent. Every stage rechecks ownership and its actual
specialized financial controller. It owns no resources or background worker.

```go
type OperationController struct {
	owner *finance
	local string
}
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-get"></a>

## *OperationController.Get

```go
func (p *OperationController) Get(ctx context.Context) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-claim"></a>

## *OperationController.Claim

```go
func (p *OperationController) Claim(ctx context.Context) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-reserve"></a>

## *OperationController.Reserve

```go
func (p *OperationController) Reserve(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-construct"></a>

## *OperationController.Construct

```go
func (p *OperationController) Construct(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-fund"></a>

## *OperationController.Fund

```go
func (p *OperationController) Fund(ctx context.Context, claim exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-sign"></a>

## *OperationController.Sign

```go
func (p *OperationController) Sign(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-validate"></a>

## *OperationController.Validate

```go
func (p *OperationController) Validate(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-broadcast"></a>

## *OperationController.Broadcast

```go
func (p *OperationController) Broadcast(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-reconcile"></a>

## *OperationController.Reconcile

```go
func (p *OperationController) Reconcile(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-cancel"></a>

## *OperationController.Cancel

```go
func (p *OperationController) Cancel(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-recoversubmission"></a>

## *OperationController.RecoverSubmission

```go
func (p *OperationController) RecoverSubmission(ctx context.Context, authorize bool) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-string"></a>

## OperationController.String

```go
func (OperationController) String() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="operationcontroller-gostring"></a>

## *OperationController.GoString

```go
func (p *OperationController) GoString() string
```

[Source](../../../sdk/go/merchant/finance.go)

<a id="financialcontroller"></a>

## FinancialController

FinancialController is sealed to the scoped SDK payout, consolidation and cold
handoff facades. Applications cannot supply arbitrary execution implementations.

```go
type FinancialController interface{ financialController() *finance }
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi"></a>

## FinanceAPI

FinanceAPI retains an owner-side controller only for a configured financial
deployment. Each operation reloads its grant and wallet/approval-policy scope.
Watch-only and noncustodial gateways cannot construct or retain this value.

```go
type FinanceAPI struct {
	client     *Client
	controller FinancialController
}
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="newfinanceapi"></a>

## NewFinanceAPI

```go
func NewFinanceAPI(ctx context.Context, client *Client, controller FinancialController) (*FinanceAPI, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="financeapi-get"></a>

## *FinanceAPI.Get

```go
func (a *FinanceAPI) Get(ctx context.Context, local string) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-payoutbalance"></a>

## *FinanceAPI.PayoutBalance

```go
func (a *FinanceAPI) PayoutBalance(ctx context.Context) (exchange.LiquidityObservation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-payoutpreview"></a>

## *FinanceAPI.PayoutPreview

```go
func (a *FinanceAPI) PayoutPreview(ctx context.Context, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits) (PayoutPreview, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-authorizepayout"></a>

## *FinanceAPI.AuthorizePayout

```go
func (a *FinanceAPI) AuthorizePayout(ctx context.Context, o PayoutAuthorization) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-authorizebatch"></a>

## *FinanceAPI.AuthorizeBatch

```go
func (a *FinanceAPI) AuthorizeBatch(ctx context.Context, o PayoutBatchAuthorization) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-enqueue"></a>

## *FinanceAPI.Enqueue

```go
func (a *FinanceAPI) Enqueue(ctx context.Context, local string, urgent, authorize bool) error
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-previewschedule"></a>

## *FinanceAPI.PreviewSchedule

```go
func (a *FinanceAPI) PreviewSchedule(ctx context.Context, now *int64, maximumSize int) ([][]string, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-consolidationpreview"></a>

## *FinanceAPI.ConsolidationPreview

```go
func (a *FinanceAPI) ConsolidationPreview(ctx context.Context, rate amounts.FeeRate, limits amounts.FeeLimits) (ConsolidationPreview, bool, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-authorizeconsolidation"></a>

## *FinanceAPI.AuthorizeConsolidation

```go
func (a *FinanceAPI) AuthorizeConsolidation(ctx context.Context, o ConsolidationAuthorization) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-registercustody"></a>

## *FinanceAPI.RegisterCustody

```go
func (a *FinanceAPI) RegisterCustody(ctx context.Context, local string, manifest exchange.OfflineCustodyManifest, authorize bool) error
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-authorizetransfer"></a>

## *FinanceAPI.AuthorizeTransfer

```go
func (a *FinanceAPI) AuthorizeTransfer(ctx context.Context, o TreasuryAuthorization) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-requestreplenishment"></a>

## *FinanceAPI.RequestReplenishment

```go
func (a *FinanceAPI) RequestReplenishment(ctx context.Context, o ReplenishmentRequest) (exchange.TreasuryEnvelope, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-claimreplenishment"></a>

## *FinanceAPI.ClaimReplenishment

```go
func (a *FinanceAPI) ClaimReplenishment(ctx context.Context, local string) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-importreplenishment"></a>

## *FinanceAPI.ImportReplenishment

```go
func (a *FinanceAPI) ImportReplenishment(ctx context.Context, local string, claim exchange.OperationClaim, envelope exchange.TreasuryEnvelope, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-broadcastreplenishment"></a>

## *FinanceAPI.BroadcastReplenishment

```go
func (a *FinanceAPI) BroadcastReplenishment(ctx context.Context, local string, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-recoverreplenishment"></a>

## *FinanceAPI.RecoverReplenishment

```go
func (a *FinanceAPI) RecoverReplenishment(ctx context.Context, local string, authorize bool) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi"></a>

## ScopedOperationAPI

ScopedOperationAPI is a composed application workflow. It does not expose its
underlying owner-side pipeline. Revocation is checked before every stage.

```go
type ScopedOperationAPI struct {
	api      *FinanceAPI
	pipeline *OperationController
}
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-pipeline"></a>

## *FinanceAPI.Pipeline

```go
func (a *FinanceAPI) Pipeline(ctx context.Context, local string) (*ScopedOperationAPI, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-get"></a>

## *ScopedOperationAPI.Get

```go
func (p *ScopedOperationAPI) Get(ctx context.Context) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-claim"></a>

## *ScopedOperationAPI.Claim

```go
func (p *ScopedOperationAPI) Claim(ctx context.Context) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-reserve"></a>

## *ScopedOperationAPI.Reserve

```go
func (p *ScopedOperationAPI) Reserve(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-construct"></a>

## *ScopedOperationAPI.Construct

```go
func (p *ScopedOperationAPI) Construct(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-fund"></a>

## *ScopedOperationAPI.Fund

```go
func (p *ScopedOperationAPI) Fund(ctx context.Context, claim exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-sign"></a>

## *ScopedOperationAPI.Sign

```go
func (p *ScopedOperationAPI) Sign(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-validate"></a>

## *ScopedOperationAPI.Validate

```go
func (p *ScopedOperationAPI) Validate(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-broadcast"></a>

## *ScopedOperationAPI.Broadcast

```go
func (p *ScopedOperationAPI) Broadcast(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-reconcile"></a>

## *ScopedOperationAPI.Reconcile

```go
func (p *ScopedOperationAPI) Reconcile(ctx context.Context, claim exchange.OperationClaim) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-cancel"></a>

## *ScopedOperationAPI.Cancel

```go
func (p *ScopedOperationAPI) Cancel(ctx context.Context, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-recoversubmission"></a>

## *ScopedOperationAPI.RecoverSubmission

```go
func (p *ScopedOperationAPI) RecoverSubmission(ctx context.Context, authorize bool) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-string"></a>

## FinanceAPI.String

```go
func (FinanceAPI) String() string
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="financeapi-gostring"></a>

## *FinanceAPI.GoString

```go
func (a *FinanceAPI) GoString() string
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-string"></a>

## ScopedOperationAPI.String

```go
func (ScopedOperationAPI) String() string
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="scopedoperationapi-gostring"></a>

## *ScopedOperationAPI.GoString

```go
func (p *ScopedOperationAPI) GoString() string
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="independentconsolidationapi"></a>

## IndependentConsolidationAPI

IndependentConsolidationAPI is a read-only application facade over a planner
whose entire retained object graph has already dropped private custody owners.

```go
type IndependentConsolidationAPI struct {
	client     *Client
	controller *IndependentConsolidation
}
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="newindependentconsolidationapi"></a>

## NewIndependentConsolidationAPI

```go
func NewIndependentConsolidationAPI(ctx context.Context, client *Client, controller *IndependentConsolidation) (*IndependentConsolidationAPI, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="independentconsolidationapi-preview"></a>

## *IndependentConsolidationAPI.Preview

```go
func (a *IndependentConsolidationAPI) Preview(ctx context.Context, destination addresses.Address, rate amounts.FeeRate, limits amounts.FeeLimits, inputs []id.Outpoint) (wallet.GroupConsolidationPreview, error)
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="independentconsolidationapi-string"></a>

## IndependentConsolidationAPI.String

```go
func (IndependentConsolidationAPI) String() string
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="independentconsolidationapi-gostring"></a>

## *IndependentConsolidationAPI.GoString

```go
func (a *IndependentConsolidationAPI) GoString() string
```

[Source](../../../sdk/go/merchant/finance_api.go)

<a id="invoicefunding"></a>

## InvoiceFunding

InvoiceFunding is a public disposition observation. ACCEPT policy never
authorizes fulfillment, spending, signing, a refund or an inferred destination.

```go
type InvoiceFunding struct {
	Requested                                  amounts.Amount
	EverObserved, KnownActive, EverLate        string
	CurrentActive, CurrentLate, CurrentSettled *string
	Funding, Timing                            string
	Expired, SourceCurrent                     bool
	ReviewReasons                              []string
}
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="invoicefunding-remainingrequested"></a>

## InvoiceFunding.RemainingRequested

```go
func (f InvoiceFunding) RemainingRequested() (*string, error)
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="invoicefunding-excess"></a>

## InvoiceFunding.Excess

```go
func (f InvoiceFunding) Excess() (*string, error)
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="invoicefunding-record"></a>

## InvoiceFunding.Record

```go
func (f InvoiceFunding) Record() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="invoicefunding-string"></a>

## InvoiceFunding.String

```go
func (InvoiceFunding) String() string
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="invoicefunding-gostring"></a>

## InvoiceFunding.GoString

```go
func (f InvoiceFunding) GoString() string
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="paymenthandling"></a>

## PaymentHandling

PaymentHandling borrows public monitor/settlement state and never retains an
issuer, private wallet or signer. All processing is explicit and bounded.

```go
type PaymentHandling struct {
	engine *SettlementEngine
	name   string
	gate   *sync.Mutex
}
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="newpaymenthandling"></a>

## NewPaymentHandling

```go
func NewPaymentHandling(engine *SettlementEngine) (*PaymentHandling, error)
```

[Source](../../../sdk/go/merchant/handling.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="paymenthandling-policy"></a>

## *PaymentHandling.Policy

```go
func (h *PaymentHandling) Policy(ctx context.Context, invoice string) (out HandlingPolicy, err error)
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="paymenthandling-step"></a>

## *PaymentHandling.Step

```go
func (h *PaymentHandling) Step(ctx context.Context, maximum int) (out Progress, err error)
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="paymenthandling-snapshot"></a>

## *PaymentHandling.Snapshot

```go
func (h *PaymentHandling) Snapshot(ctx context.Context, invoice string, now *int64) (out InvoiceFunding, err error)
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="paymenthandling-string"></a>

## PaymentHandling.String

```go
func (PaymentHandling) String() string
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="paymenthandling-gostring"></a>

## *PaymentHandling.GoString

```go
func (h *PaymentHandling) GoString() string
```

[Source](../../../sdk/go/merchant/handling.go)

<a id="invoicereader"></a>

## InvoiceReader

InvoiceReader borrows only scoped public storage. It retains no issuer,
blockchain provider, wallet, signer, private key or owner-process coordinator.
Zero is invalid. Reads never establish payment, custody or financial readiness.

```go
type InvoiceReader struct {
	store    *Store
	merchant string
}
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="newinvoicereader"></a>

## NewInvoiceReader

```go
func NewInvoiceReader(ctx context.Context, store *Store, merchant string) (*InvoiceReader, error)
```

[Source](../../../sdk/go/merchant/invoices.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="invoicereader-get"></a>

## *InvoiceReader.Get

```go
func (r *InvoiceReader) Get(ctx context.Context, id string) (out Invoice, found bool, err error)
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="invoicereader-page"></a>

## *InvoiceReader.Page

```go
func (r *InvoiceReader) Page(ctx context.Context, after string, limit int) (out []Invoice, err error)
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="invoicereader-string"></a>

## InvoiceReader.String

```go
func (InvoiceReader) String() string
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="invoicereader-gostring"></a>

## *InvoiceReader.GoString

```go
func (r *InvoiceReader) GoString() string
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="invoicelifecycle"></a>

## InvoiceLifecycle

InvoiceLifecycle provides explicit local expiry/cancellation, never proof of
settlement or fulfillment. It borrows only the public reader and shared store.

```go
type InvoiceLifecycle struct{ *InvoiceReader }
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="newinvoicelifecycle"></a>

## NewInvoiceLifecycle

```go
func NewInvoiceLifecycle(ctx context.Context, store *Store, merchant string) (*InvoiceLifecycle, error)
```

[Source](../../../sdk/go/merchant/invoices.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="invoicelifecycle-expire"></a>

## *InvoiceLifecycle.Expire

```go
func (l *InvoiceLifecycle) Expire(ctx context.Context, id string, now *int64, authorize bool) (Invoice, error)
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="invoicelifecycle-cancel"></a>

## *InvoiceLifecycle.Cancel

```go
func (l *InvoiceLifecycle) Cancel(ctx context.Context, id string, authorize bool) (Invoice, error)
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="invoiceservice"></a>

## InvoiceService

InvoiceService is an owner-side issuance controller. Read-only services use
a separately constructed InvoiceReader, which cannot retain this controller.

```go
type InvoiceService struct {
	*InvoiceLifecycle
	allocator *AddressAllocator
	provider  wallet.BlockchainProvider
	policy    InvoicePolicy
}
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="newinvoiceservice"></a>

## NewInvoiceService

```go
func NewInvoiceService(ctx context.Context, allocator *AddressAllocator, provider wallet.BlockchainProvider, policy InvoicePolicy) (*InvoiceService, error)
```

[Source](../../../sdk/go/merchant/invoices.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="createinvoiceoptions"></a>

## CreateInvoiceOptions

```go
type CreateInvoiceOptions struct {
	InvoiceID, OrderReference, Scheme                 string
	Amount                                            amounts.Amount
	CreatedAt, LifetimeSeconds, RequiredConfirmations *int64
	Handling                                          *HandlingPolicy
	Authorize                                         bool
}
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="invoiceservice-create"></a>

## *InvoiceService.Create

```go
func (s *InvoiceService) Create(ctx context.Context, o CreateInvoiceOptions) (out Invoice, err error)
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="invoice-canonicalrecord"></a>

## Invoice.CanonicalRecord

CanonicalRecord returns an exact public representation for portable reporting.
Original amounts are decimal strings; revisions/timestamps are exact integers.

```go
// CanonicalRecord returns an exact public representation for portable reporting.
// Original amounts are decimal strings; revisions/timestamps are exact integers.
func (i Invoice) CanonicalRecord() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/invoices.go)

<a id="walletmode"></a>

## WalletMode

```go
type WalletMode string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="rpcbacked"></a>

## RPCBacked

```go
const RPCBacked WalletMode = "RPC_BACKED"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="privatewallet"></a>

## PrivateWallet

```go
const PrivateWallet WalletMode = "PRIVATE"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="watchonlywallet"></a>

## WatchOnlyWallet

```go
const WatchOnlyWallet WalletMode = "WATCH_ONLY"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="offlinesigner"></a>

## OfflineSigner

```go
const OfflineSigner WalletMode = "OFFLINE_SIGNER"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding"></a>

## WalletBinding

WalletBinding is immutable public identity/capabilities. It carries no wallet
handle or private authority. Zero is invalid; accessors return independent data.

```go
type WalletBinding struct {
	wallet, source, sourceKey, record string
	network                           network.Parameters
	mode                              WalletMode
	capabilities                      []string
}
```

[Source](../../../sdk/go/merchant/models.go)

<a id="newwalletbinding"></a>

## NewWalletBinding

```go
func NewWalletBinding(wallet string, profile network.Parameters, mode WalletMode, source string, capabilities []string) (WalletBinding, error)
```

[Source](../../../sdk/go/merchant/models.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="walletbinding-walletid"></a>

## WalletBinding.WalletID

```go
func (b WalletBinding) WalletID() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-network"></a>

## WalletBinding.Network

```go
func (b WalletBinding) Network() network.Parameters
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-mode"></a>

## WalletBinding.Mode

```go
func (b WalletBinding) Mode() WalletMode
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-sourceidentity"></a>

## WalletBinding.SourceIdentity

```go
func (b WalletBinding) SourceIdentity() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-sourcekey"></a>

## WalletBinding.SourceKey

```go
func (b WalletBinding) SourceKey() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-capabilities"></a>

## WalletBinding.Capabilities

```go
func (b WalletBinding) Capabilities() []string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-record"></a>

## WalletBinding.Record

```go
func (b WalletBinding) Record() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-valid"></a>

## WalletBinding.Valid

```go
func (b WalletBinding) Valid() bool
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-string"></a>

## WalletBinding.String

```go
func (WalletBinding) String() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="walletbinding-gostring"></a>

## WalletBinding.GoString

```go
func (b WalletBinding) GoString() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoicestate"></a>

## InvoiceState

```go
type InvoiceState string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="created"></a>

## Created

```go
const Created InvoiceState = "CREATED"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="awaitingpayment"></a>

## AwaitingPayment

```go
const AwaitingPayment InvoiceState = "AWAITING_PAYMENT"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="paymentdetected"></a>

## PaymentDetected

```go
const PaymentDetected InvoiceState = "PAYMENT_DETECTED"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="partiallypaid"></a>

## PartiallyPaid

```go
const PartiallyPaid InvoiceState = "PARTIALLY_PAID"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="confirming"></a>

## Confirming

```go
const Confirming InvoiceState = "CONFIRMING"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="paid"></a>

## Paid

```go
const Paid InvoiceState = "PAID"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="completed"></a>

## Completed

```go
const Completed InvoiceState = "COMPLETED"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="expired"></a>

## Expired

```go
const Expired InvoiceState = "EXPIRED"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="cancelled"></a>

## Cancelled

```go
const Cancelled InvoiceState = "CANCELLED"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="reorganized"></a>

## Reorganized

```go
const Reorganized InvoiceState = "REORGANIZED"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="reconciliationrequired"></a>

## ReconciliationRequired

```go
const ReconciliationRequired InvoiceState = "RECONCILIATION_REQUIRED"
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoicepolicy"></a>

## InvoicePolicy

```go
type InvoicePolicy struct{ LifetimeSeconds, RequiredConfirmations int64 }
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoicepolicy-settlementpolicy"></a>

## InvoicePolicy.SettlementPolicy

```go
func (p InvoicePolicy) SettlementPolicy() (exchange.ConfirmationPolicy, error)
```

[Source](../../../sdk/go/merchant/models.go)

<a id="handlingpolicy"></a>

## HandlingPolicy

```go
type HandlingPolicy struct {
	LatePayments, ExcessPayments string
	Version                      int64
}
```

[Source](../../../sdk/go/merchant/models.go)

<a id="handlingpolicy-record"></a>

## HandlingPolicy.Record

```go
func (p HandlingPolicy) Record() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice"></a>

## Invoice

Invoice is an immutable original obligation and current local observation.
It never grants signing, refund, fulfillment or financial readiness authority.

```go
type Invoice struct {
	id, merchant, wallet, order               string
	address                                   addresses.Address
	amount                                    amounts.Amount
	created, expires, confirmations, revision int64
	state                                     InvoiceState
}
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-id"></a>

## Invoice.ID

```go
func (i Invoice) ID() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-merchantid"></a>

## Invoice.MerchantID

```go
func (i Invoice) MerchantID() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-walletid"></a>

## Invoice.WalletID

```go
func (i Invoice) WalletID() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-orderreference"></a>

## Invoice.OrderReference

```go
func (i Invoice) OrderReference() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-address"></a>

## Invoice.Address

```go
func (i Invoice) Address() addresses.Address
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-amount"></a>

## Invoice.Amount

```go
func (i Invoice) Amount() amounts.Amount
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-createdat"></a>

## Invoice.CreatedAt

```go
func (i Invoice) CreatedAt() int64
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-expiresat"></a>

## Invoice.ExpiresAt

```go
func (i Invoice) ExpiresAt() int64
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-requiredconfirmations"></a>

## Invoice.RequiredConfirmations

```go
func (i Invoice) RequiredConfirmations() int64
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-revision"></a>

## Invoice.Revision

```go
func (i Invoice) Revision() int64
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-state"></a>

## Invoice.State

```go
func (i Invoice) State() InvoiceState
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-genesishash"></a>

## Invoice.GenesisHash

```go
func (i Invoice) GenesisHash() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-addressscheme"></a>

## Invoice.AddressScheme

```go
func (i Invoice) AddressScheme() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-expiredat"></a>

## Invoice.ExpiredAt

```go
func (i Invoice) ExpiredAt(timestamp int64) (bool, error)
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-paymentrequest"></a>

## Invoice.PaymentRequest

```go
func (i Invoice) PaymentRequest(label, message string) (PaymentURI, error)
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-string"></a>

## Invoice.String

```go
func (Invoice) String() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="invoice-gostring"></a>

## Invoice.GoString

```go
func (i Invoice) GoString() string
```

[Source](../../../sdk/go/merchant/models.go)

<a id="receiptobservation"></a>

## ReceiptObservation

ReceiptObservation is copied chain evidence, never spending or refund authority.
Nil optional fields mean unavailable evidence. Sources validate each snapshot.

```go
type ReceiptObservation struct {
	Outpoint               id.Outpoint
	Amount                 amounts.Amount
	Script                 []byte
	Coinbase               bool
	Status                 string
	Height                 *int64
	BlockHash              string
	Confirmations          *int64
	ActiveChain            *bool
	Tip, IssuanceOperation string
}
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="receiptobservation-observation"></a>

## ReceiptObservation.Observation

```go
func (o ReceiptObservation) Observation() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="receiptobservation-string"></a>

## ReceiptObservation.String

```go
func (ReceiptObservation) String() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="receiptobservation-gostring"></a>

## ReceiptObservation.GoString

```go
func (o ReceiptObservation) GoString() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="receiptsourcesnapshot"></a>

## ReceiptSourceSnapshot

```go
type ReceiptSourceSnapshot struct {
	Ready               bool
	Height              int64
	Tip                 string
	Revision, HighWater int64
}
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="receiptsourcesnapshot-stamp"></a>

## ReceiptSourceSnapshot.Stamp

```go
func (s ReceiptSourceSnapshot) Stamp() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="receiptsource"></a>

## ReceiptSource

ReceiptSource is sealed to qualified read-only native audit or Core monitor
adapters. It cannot sign or select a refund destination.

```go
type ReceiptSource interface {
	Network() network.Parameters
	WalletID() string
	SourceIdentity() string
	Key() string
	Advance(context.Context) error
	Snapshot(context.Context) (ReceiptSourceSnapshot, error)
	Outpoint(context.Context, id.Outpoint, ReceiptSourceSnapshot) (*ReceiptObservation, error)
	events(context.Context, int64, string, int) ([]receiptEvent, error)
	eventObservation(context.Context, receiptEvent, ReceiptSourceSnapshot) (*ReceiptObservation, error)
	acknowledge(*sqlite.Tx, receiptEvent) error
	invoicePage(context.Context, map[string]any, any, int, ReceiptSourceSnapshot, []byte) ([]receiptPageRow, error)
}
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource"></a>

## NativeReceiptSource

NativeReceiptSource borrows a public synchronizer and audit storage. The
synchronizer and this adapter retain no private wallet or signing handle.

```go
type NativeReceiptSource struct {
	synchronizer *wallet.Synchronizer
	database     *wallet.Database
	provider     wallet.BlockchainProvider
	state        *wallet.StateStore
	backend      *merchantaccess.Backend
	identity     wallet.Identity
	key          string
}
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="newnativereceiptsource"></a>

## NewNativeReceiptSource

```go
func NewNativeReceiptSource(synchronizer *wallet.Synchronizer) (*NativeReceiptSource, error)
```

[Source](../../../sdk/go/merchant/payment_sources.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="nativereceiptsource-network"></a>

## *NativeReceiptSource.Network

```go
func (s *NativeReceiptSource) Network() network.Parameters
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource-walletid"></a>

## *NativeReceiptSource.WalletID

```go
func (s *NativeReceiptSource) WalletID() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource-sourceidentity"></a>

## *NativeReceiptSource.SourceIdentity

```go
func (s *NativeReceiptSource) SourceIdentity() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource-key"></a>

## *NativeReceiptSource.Key

```go
func (s *NativeReceiptSource) Key() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource-advance"></a>

## *NativeReceiptSource.Advance

```go
func (s *NativeReceiptSource) Advance(ctx context.Context) error
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource-snapshot"></a>

## *NativeReceiptSource.Snapshot

```go
func (s *NativeReceiptSource) Snapshot(ctx context.Context) (out ReceiptSourceSnapshot, err error)
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource-outpoint"></a>

## *NativeReceiptSource.Outpoint

```go
func (s *NativeReceiptSource) Outpoint(ctx context.Context, point id.Outpoint, snapshot ReceiptSourceSnapshot) (out *ReceiptObservation, err error)
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource-string"></a>

## NativeReceiptSource.String

```go
func (NativeReceiptSource) String() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="nativereceiptsource-gostring"></a>

## *NativeReceiptSource.GoString

```go
func (s *NativeReceiptSource) GoString() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource"></a>

## CoreReceiptSource

CoreReceiptSource composes the qualified full-history deposit monitor with an
independent durable accounting consumer. It owns no client or monitor lifetime.

```go
type CoreReceiptSource struct {
	monitor                                 *exchange.DepositMonitor
	store                                   *Store
	merchant, wallet, source, key, consumer string
	provider                                wallet.BlockchainProvider
}
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="newcorereceiptsource"></a>

## NewCoreReceiptSource

```go
func NewCoreReceiptSource(ctx context.Context, monitor *exchange.DepositMonitor, store *Store, merchant string) (*CoreReceiptSource, error)
```

[Source](../../../sdk/go/merchant/payment_sources.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="corereceiptsource-network"></a>

## *CoreReceiptSource.Network

```go
func (s *CoreReceiptSource) Network() network.Parameters
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource-walletid"></a>

## *CoreReceiptSource.WalletID

```go
func (s *CoreReceiptSource) WalletID() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource-sourceidentity"></a>

## *CoreReceiptSource.SourceIdentity

```go
func (s *CoreReceiptSource) SourceIdentity() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource-key"></a>

## *CoreReceiptSource.Key

```go
func (s *CoreReceiptSource) Key() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource-advance"></a>

## *CoreReceiptSource.Advance

```go
func (s *CoreReceiptSource) Advance(ctx context.Context) error
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource-snapshot"></a>

## *CoreReceiptSource.Snapshot

```go
func (s *CoreReceiptSource) Snapshot(ctx context.Context) (out ReceiptSourceSnapshot, err error)
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource-outpoint"></a>

## *CoreReceiptSource.Outpoint

```go
func (s *CoreReceiptSource) Outpoint(ctx context.Context, point id.Outpoint, snapshot ReceiptSourceSnapshot) (out *ReceiptObservation, err error)
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource-string"></a>

## CoreReceiptSource.String

```go
func (CoreReceiptSource) String() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="corereceiptsource-gostring"></a>

## *CoreReceiptSource.GoString

```go
func (s *CoreReceiptSource) GoString() string
```

[Source](../../../sdk/go/merchant/payment_sources.go)

<a id="paymenttotals"></a>

## PaymentTotals

PaymentTotals distinguishes historical observations from current authoritative
projections. Nil optional values mean unavailable, never zero or permission.

```go
type PaymentTotals struct {
	Requested                                   amounts.Amount
	KnownObserved, SDKAccounted, KnownConfirmed string
	CurrentConfirmed, Settled, Refunded         *string
	UnknownReceipts                             int64
	SourceCurrent                               bool
	RecordedTip                                 string
}
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymenttotals-record"></a>

## PaymentTotals.Record

```go
func (t PaymentTotals) Record() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymenttotals-string"></a>

## PaymentTotals.String

```go
func (PaymentTotals) String() string
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymenttotals-gostring"></a>

## PaymentTotals.GoString

```go
func (t PaymentTotals) GoString() string
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymentreader"></a>

## PaymentReader

PaymentReader retains only scoped public storage, never a provider or issuer.

```go
type PaymentReader struct{ *InvoiceReader }
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="newpaymentreader"></a>

## NewPaymentReader

```go
func NewPaymentReader(ctx context.Context, store *Store, merchant string) (*PaymentReader, error)
```

[Source](../../../sdk/go/merchant/payments.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="paymentreader-payments"></a>

## *PaymentReader.Payments

```go
func (r *PaymentReader) Payments(ctx context.Context, invoice string, after int64, limit int) (out []map[string]any, err error)
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymentreader-totals"></a>

## *PaymentReader.Totals

```go
func (r *PaymentReader) Totals(ctx context.Context, invoice string) (out PaymentTotals, err error)
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="progress"></a>

## Progress

Progress describes bounded local work and carries no financial authority.

```go
type Progress struct {
	Complete  bool
	Processed int
	Reason    string
}
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymentmonitor"></a>

## PaymentMonitor

PaymentMonitor composes a sealed public receipt source and scoped public
ledger. Step is explicit and bounded. Copies share admission; it owns no worker.

```go
type PaymentMonitor struct {
	*PaymentReader
	source ReceiptSource
	name   string
	gate   *sync.Mutex
}
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="newpaymentmonitor"></a>

## NewPaymentMonitor

```go
func NewPaymentMonitor(ctx context.Context, store *Store, merchant string, source ReceiptSource) (*PaymentMonitor, error)
```

[Source](../../../sdk/go/merchant/payments.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="paymentmonitor-step"></a>

## *PaymentMonitor.Step

```go
func (m *PaymentMonitor) Step(ctx context.Context, maximum int) (out Progress, err error)
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymentmonitor-totals"></a>

## *PaymentMonitor.Totals

```go
func (m *PaymentMonitor) Totals(ctx context.Context, invoice string) (out PaymentTotals, err error)
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymentmonitor-string"></a>

## PaymentMonitor.String

```go
func (PaymentMonitor) String() string
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="paymentmonitor-gostring"></a>

## *PaymentMonitor.GoString

```go
func (m *PaymentMonitor) GoString() string
```

[Source](../../../sdk/go/merchant/payments.go)

<a id="payoutpreview"></a>

## PayoutPreview

```go
type PayoutPreview struct {
	Destination                                    addresses.Address
	Amount, MaximumFee, Available, MinimumRetained amounts.Amount
}
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payoutpreview-financialauthorization"></a>

## PayoutPreview.FinancialAuthorization

```go
func (PayoutPreview) FinancialAuthorization() bool
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payoutpreview-string"></a>

## PayoutPreview.String

```go
func (PayoutPreview) String() string
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payoutpreview-gostring"></a>

## PayoutPreview.GoString

```go
func (p PayoutPreview) GoString() string
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts"></a>

## Payouts

Payouts scopes the existing qualified batch engine. Allowed destinations,
liquidity and immutable configuration never independently authorize spending.
Pipeline returns the composed original-operation workflow, preserving the
actual batch controller's reservation and immutable-membership safeguards.

```go
type Payouts struct {
	finance   *finance
	engine    payoutEngine
	allowed   []addresses.Address
	liquidity exchange.LiquidityPolicy
}
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="newpayouts"></a>

## NewPayouts

```go
func NewPayouts(ctx context.Context, store *Store, merchant string, engine *exchange.BatchWithdrawalService, allowed []addresses.Address, liquidity exchange.LiquidityPolicy, configuration string, authorize bool) (*Payouts, error)
```

[Source](../../../sdk/go/merchant/payouts.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="payouts-get"></a>

## *Payouts.Get

```go
func (p *Payouts) Get(ctx context.Context, local string) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-pipeline"></a>

## *Payouts.Pipeline

```go
func (p *Payouts) Pipeline(ctx context.Context, local string) (*OperationController, error)
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-balance"></a>

## *Payouts.Balance

```go
func (p *Payouts) Balance(ctx context.Context) (exchange.LiquidityObservation, error)
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-preview"></a>

## *Payouts.Preview

```go
func (p *Payouts) Preview(ctx context.Context, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits) (PayoutPreview, error)
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payoutauthorization"></a>

## PayoutAuthorization

```go
type PayoutAuthorization struct {
	LocalID          string
	Destination      addresses.Address
	Amount           amounts.Amount
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	Authorize        bool
}
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-authorize"></a>

## *Payouts.Authorize

```go
func (p *Payouts) Authorize(ctx context.Context, o PayoutAuthorization) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-enqueue"></a>

## *Payouts.Enqueue

```go
func (p *Payouts) Enqueue(ctx context.Context, local string, urgent, authorize bool) error
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-previewschedule"></a>

## *Payouts.PreviewSchedule

```go
func (p *Payouts) PreviewSchedule(ctx context.Context, now *int64, maximumSize int) (out [][]string, err error)
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payoutbatchauthorization"></a>

## PayoutBatchAuthorization

```go
type PayoutBatchAuthorization struct {
	LocalID          string
	PayoutIDs        []string
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	Authorize        bool
}
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-authorizebatch"></a>

## *Payouts.AuthorizeBatch

```go
func (p *Payouts) AuthorizeBatch(ctx context.Context, o PayoutBatchAuthorization) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-string"></a>

## Payouts.String

```go
func (Payouts) String() string
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="payouts-gostring"></a>

## *Payouts.GoString

```go
func (p *Payouts) GoString() string
```

[Source](../../../sdk/go/merchant/payouts.go)

<a id="processormode"></a>

## ProcessorMode

```go
type ProcessorMode string
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="singlemerchant"></a>

## SingleMerchant

```go
const SingleMerchant ProcessorMode = "SINGLE_MERCHANT"
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="noncustodialprocessor"></a>

## NoncustodialProcessor

```go
const NoncustodialProcessor ProcessorMode = "NONCUSTODIAL_PROCESSOR"
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="authorizedcustodialprocessor"></a>

## AuthorizedCustodialProcessor

```go
const AuthorizedCustodialProcessor ProcessorMode = "AUTHORIZED_CUSTODIAL_PROCESSOR"
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="watchonlygateway"></a>

## WatchOnlyGateway

```go
const WatchOnlyGateway ProcessorMode = "WATCH_ONLY_GATEWAY"
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="processorpolicy"></a>

## ProcessorPolicy

ProcessorPolicy is explicit deployment intent. Zero is invalid; a configured
financial role still grants no operation, signature or submission authority.

```go
type ProcessorPolicy struct {
	Mode                                     ProcessorMode
	SpendingPolicyID, CustodyAuthorizationID string
}
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="processorpolicy-financialroleavailable"></a>

## ProcessorPolicy.FinancialRoleAvailable

```go
func (p ProcessorPolicy) FinancialRoleAvailable() bool
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="processorpolicy-record"></a>

## ProcessorPolicy.Record

```go
func (p ProcessorPolicy) Record() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="processor"></a>

## Processor

Processor borrows only public scoped storage. It starts no server or worker,
retains no wallet and does not create financial authority during construction.

```go
type Processor struct {
	store      *Store
	deployment string
}
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="newprocessor"></a>

## NewProcessor

```go
func NewProcessor(store *Store, deployment string) (*Processor, error)
```

[Source](../../../sdk/go/merchant/processor.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="processor-configure"></a>

## *Processor.Configure

```go
func (p *Processor) Configure(ctx context.Context, merchant string, policy ProcessorPolicy, authorize bool) (*Scope, error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="processor-scope"></a>

## *Processor.Scope

```go
func (p *Processor) Scope(ctx context.Context, merchant string) (*Scope, error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="processor-assignwallet"></a>

## *Processor.AssignWallet

```go
func (p *Processor) AssignWallet(ctx context.Context, merchant, wallet string, roles []string, authorize bool) ([]string, error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="processor-string"></a>

## Processor.String

```go
func (Processor) String() string
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="processor-gostring"></a>

## *Processor.GoString

```go
func (p *Processor) GoString() string
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope"></a>

## Scope

Scope is recovered from an actual durable profile. Its fields are private;
callers cannot supply a replacement policy or cross-merchant storage identity.

```go
type Scope struct {
	store                *Store
	deployment, merchant string
	policy               ProcessorPolicy
}
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-merchantid"></a>

## *Scope.MerchantID

```go
func (s *Scope) MerchantID() string
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-deploymentid"></a>

## *Scope.DeploymentID

```go
func (s *Scope) DeploymentID() string
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-policy"></a>

## *Scope.Policy

```go
func (s *Scope) Policy() ProcessorPolicy
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-walletroles"></a>

## *Scope.WalletRoles

```go
func (s *Scope) WalletRoles(ctx context.Context, wallet string) (out []string, err error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-requirewalletrole"></a>

## *Scope.RequireWalletRole

```go
func (s *Scope) RequireWalletRole(ctx context.Context, wallet, role string, active bool) error
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-invoices"></a>

## *Scope.Invoices

```go
func (s *Scope) Invoices(ctx context.Context) (*InvoiceReader, error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-payments"></a>

## *Scope.Payments

```go
func (s *Scope) Payments(ctx context.Context) (*PaymentReader, error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-monitor"></a>

## *Scope.Monitor

```go
func (s *Scope) Monitor(ctx context.Context, source ReceiptSource) (*PaymentMonitor, error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-settlement"></a>

## *Scope.Settlement

```go
func (s *Scope) Settlement(ctx context.Context, source ReceiptSource) (*SettlementEngine, error)
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-string"></a>

## Scope.String

```go
func (Scope) String() string
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="scope-gostring"></a>

## *Scope.GoString

```go
func (s *Scope) GoString() string
```

[Source](../../../sdk/go/merchant/processor.go)

<a id="refundapi"></a>

## RefundAPI

RefundAPI revalidates grant, merchant scope, wallet role and approval policy
at every execution boundary. Explicit original financial authorization remains
mandatory. A watch-only or noncustodial gateway cannot retain this controller.

```go
type RefundAPI struct {
	client  *Client
	service *RefundService
}
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="newrefundapi"></a>

## NewRefundAPI

```go
func NewRefundAPI(ctx context.Context, client *Client, service *RefundService) (*RefundAPI, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="refundapi-get"></a>

## *RefundAPI.Get

```go
func (a *RefundAPI) Get(ctx context.Context, id string) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-balance"></a>

## *RefundAPI.Balance

```go
func (a *RefundAPI) Balance(ctx context.Context, invoice string) (RefundBalance, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-preview"></a>

## *RefundAPI.Preview

```go
func (a *RefundAPI) Preview(ctx context.Context, invoice string, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits, rate amounts.FeeRate) (RefundPreview, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-authorize"></a>

## *RefundAPI.Authorize

```go
func (a *RefundAPI) Authorize(ctx context.Context, o RefundAuthorization) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-claim"></a>

## *RefundAPI.Claim

```go
func (a *RefundAPI) Claim(ctx context.Context, id string) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-reserve"></a>

## *RefundAPI.Reserve

```go
func (a *RefundAPI) Reserve(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-construct"></a>

## *RefundAPI.Construct

```go
func (a *RefundAPI) Construct(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-fund"></a>

## *RefundAPI.Fund

```go
func (a *RefundAPI) Fund(ctx context.Context, id string, claim exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-sign"></a>

## *RefundAPI.Sign

```go
func (a *RefundAPI) Sign(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-validate"></a>

## *RefundAPI.Validate

```go
func (a *RefundAPI) Validate(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-broadcast"></a>

## *RefundAPI.Broadcast

```go
func (a *RefundAPI) Broadcast(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-reconcile"></a>

## *RefundAPI.Reconcile

```go
func (a *RefundAPI) Reconcile(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-cancel"></a>

## *RefundAPI.Cancel

```go
func (a *RefundAPI) Cancel(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-recoversubmission"></a>

## *RefundAPI.RecoverSubmission

```go
func (a *RefundAPI) RecoverSubmission(ctx context.Context, id string, authorize bool) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-string"></a>

## RefundAPI.String

```go
func (RefundAPI) String() string
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refundapi-gostring"></a>

## *RefundAPI.GoString

```go
func (a *RefundAPI) GoString() string
```

[Source](../../../sdk/go/merchant/refund_api.go)

<a id="refund"></a>

## Refund

Refund preserves an invoice-linked immutable destination authorization and
the original qualified financial engine operation. Zero is invalid.

```go
type Refund struct {
	id, invoice, operation, state, terms, txid string
	submitted                                  bool
}
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-id"></a>

## Refund.ID

```go
func (r Refund) ID() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-invoiceid"></a>

## Refund.InvoiceID

```go
func (r Refund) InvoiceID() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-operationid"></a>

## Refund.OperationID

```go
func (r Refund) OperationID() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-state"></a>

## Refund.State

```go
func (r Refund) State() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-terms"></a>

## Refund.Terms

```go
func (r Refund) Terms() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-transactionid"></a>

## Refund.TransactionID

```go
func (r Refund) TransactionID() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-submitted"></a>

## Refund.Submitted

```go
func (r Refund) Submitted() bool
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-string"></a>

## Refund.String

```go
func (Refund) String() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refund-gostring"></a>

## Refund.GoString

```go
func (r Refund) GoString() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundbalance"></a>

## RefundBalance

RefundBalance reports aggregate invoice budget, never an inferred destination
or instruction to refund a discrepancy. Optional values mean unavailable.

```go
type RefundBalance struct {
	Eligible, Available    *string
	Reserved, Submitted    string
	ReconciliationRequired bool
}
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundbalance-string"></a>

## RefundBalance.String

```go
func (RefundBalance) String() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundbalance-gostring"></a>

## RefundBalance.GoString

```go
func (b RefundBalance) GoString() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundpreview"></a>

## RefundPreview

```go
type RefundPreview struct {
	InvoiceID   string
	Destination addresses.Address
	Amount      amounts.Amount
	Balance     RefundBalance
	Fee         amounts.FeeQuote
	ObservedTip string
}
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundpreview-financialauthorization"></a>

## RefundPreview.FinancialAuthorization

```go
func (RefundPreview) FinancialAuthorization() bool
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundpreview-reservationcreated"></a>

## RefundPreview.ReservationCreated

```go
func (RefundPreview) ReservationCreated() bool
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundpreview-string"></a>

## RefundPreview.String

```go
func (RefundPreview) String() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundpreview-gostring"></a>

## RefundPreview.GoString

```go
func (p RefundPreview) GoString() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice"></a>

## RefundService

RefundService is an owner-side invoice budget facade over the existing
qualified WithdrawalService. It never infers a destination from inputs and
never automatically refunds a partial, late or excess payment. It borrows all
resources. Read-only gateways must not retain this financial controller.

```go
type RefundService struct {
	*InvoiceReader
	settlement    *SettlementEngine
	engine        refundEngine
	financeWallet string
	gate          *sync.Mutex
}
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="newrefundservice"></a>

## NewRefundService

```go
func NewRefundService(ctx context.Context, settlement *SettlementEngine, engine *exchange.WithdrawalService, financeWallet string) (*RefundService, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="refundservice-get"></a>

## *RefundService.Get

```go
func (s *RefundService) Get(ctx context.Context, id string) (out Refund, err error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-refunds"></a>

## *RefundService.Refunds

```go
func (s *RefundService) Refunds(ctx context.Context, invoice, after string, limit int) (out []Refund, err error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-balance"></a>

## *RefundService.Balance

```go
func (s *RefundService) Balance(ctx context.Context, invoice string) (out RefundBalance, err error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-preview"></a>

## *RefundService.Preview

```go
func (s *RefundService) Preview(ctx context.Context, invoice string, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits, rate amounts.FeeRate) (RefundPreview, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundauthorization"></a>

## RefundAuthorization

```go
type RefundAuthorization struct {
	RefundID, InvoiceID string
	Destination         addresses.Address
	Amount              amounts.Amount
	FeeLimits           amounts.FeeLimits
	ApprovalEvidence    any
	Authorize           bool
}
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-authorize"></a>

## *RefundService.Authorize

```go
func (s *RefundService) Authorize(ctx context.Context, o RefundAuthorization) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-claim"></a>

## *RefundService.Claim

```go
func (s *RefundService) Claim(ctx context.Context, id string) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-reserve"></a>

## *RefundService.Reserve

```go
func (s *RefundService) Reserve(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-construct"></a>

## *RefundService.Construct

```go
func (s *RefundService) Construct(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-fund"></a>

## *RefundService.Fund

```go
func (s *RefundService) Fund(ctx context.Context, id string, claim exchange.OperationClaim, rate amounts.FeeRate, authorize bool) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-sign"></a>

## *RefundService.Sign

```go
func (s *RefundService) Sign(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-validate"></a>

## *RefundService.Validate

```go
func (s *RefundService) Validate(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-broadcast"></a>

## *RefundService.Broadcast

```go
func (s *RefundService) Broadcast(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-reconcile"></a>

## *RefundService.Reconcile

```go
func (s *RefundService) Reconcile(ctx context.Context, id string, claim exchange.OperationClaim) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-cancel"></a>

## *RefundService.Cancel

```go
func (s *RefundService) Cancel(ctx context.Context, id string, claim exchange.OperationClaim, authorize bool) (Refund, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-recoversubmission"></a>

## *RefundService.RecoverSubmission

```go
func (s *RefundService) RecoverSubmission(ctx context.Context, id string, authorize bool) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-totals"></a>

## *RefundService.Totals

```go
func (s *RefundService) Totals(ctx context.Context, invoice string) (PaymentTotals, error)
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-string"></a>

## RefundService.String

```go
func (RefundService) String() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="refundservice-gostring"></a>

## *RefundService.GoString

```go
func (s *RefundService) GoString() string
```

[Source](../../../sdk/go/merchant/refunds.go)

<a id="settlement"></a>

## Settlement

Settlement distinguishes historical eligible value from a currently complete
chain/accounting projection. It makes no finality or spending guarantee.

```go
type Settlement struct {
	KnownEligible         string
	CurrentEligible       *string
	RequiredConfirmations int64
	Current               bool
	RecordedTip           string
}
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="settlement-record"></a>

## Settlement.Record

```go
func (s Settlement) Record() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="settlement-string"></a>

## Settlement.String

```go
func (Settlement) String() string
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="settlement-gostring"></a>

## Settlement.GoString

```go
func (s Settlement) GoString() string
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="settlementengine"></a>

## SettlementEngine

SettlementEngine borrows a payment monitor. Step performs bounded seed and
due-height work; no worker, credit, transaction or financial submission starts.

```go
type SettlementEngine struct {
	monitor *PaymentMonitor
	name    string
	gate    *sync.Mutex
}
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="newsettlementengine"></a>

## NewSettlementEngine

```go
func NewSettlementEngine(monitor *PaymentMonitor) (*SettlementEngine, error)
```

[Source](../../../sdk/go/merchant/settlement.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="settlementengine-step"></a>

## *SettlementEngine.Step

```go
func (s *SettlementEngine) Step(ctx context.Context, maximum int) (out Progress, err error)
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="settlementengine-settlement"></a>

## *SettlementEngine.Settlement

```go
func (s *SettlementEngine) Settlement(ctx context.Context, invoice string) (out Settlement, err error)
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="settlementengine-totals"></a>

## *SettlementEngine.Totals

```go
func (s *SettlementEngine) Totals(ctx context.Context, invoice string) (PaymentTotals, error)
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="settlementengine-string"></a>

## SettlementEngine.String

```go
func (SettlementEngine) String() string
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="settlementengine-gostring"></a>

## *SettlementEngine.GoString

```go
func (s *SettlementEngine) GoString() string
```

[Source](../../../sdk/go/merchant/settlement.go)

<a id="store"></a>

## Store

Store is a merchant-scoped metadata facade over the exact accepted shared
SQLite exchange schema. It borrows its owner; it never closes shared resources
or retains a private wallet. Zero is invalid. Every operation names its scope.

```go
type Store struct {
	owner    *exchange.Store
	backend  *merchantaccess.Backend
	identity exchange.Identity
	instance string
}
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="newstore"></a>

## NewStore

```go
func NewStore(ctx context.Context, owner *exchange.Store, identity exchange.Identity) (*Store, error)
```

[Source](../../../sdk/go/merchant/storage.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="store-identity"></a>

## *Store.Identity

```go
func (s *Store) Identity() exchange.Identity
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-instanceid"></a>

## *Store.InstanceID

```go
func (s *Store) InstanceID() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-string"></a>

## Store.String

```go
func (Store) String() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-gostring"></a>

## *Store.GoString

```go
func (s *Store) GoString() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-register"></a>

## *Store.Register

```go
func (s *Store) Register(ctx context.Context, merchant string, details map[string]any, authorize bool) error
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-retire"></a>

## *Store.Retire

```go
func (s *Store) Retire(ctx context.Context, merchant string, authorize bool) error
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-bindwallet"></a>

## *Store.BindWallet

```go
func (s *Store) BindWallet(ctx context.Context, merchant string, binding WalletBinding, authorize bool) error
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-wallet"></a>

## *Store.Wallet

```go
func (s *Store) Wallet(ctx context.Context, merchant, wallet string) (out WalletBinding, err error)
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation"></a>

## Allocation

```go
type Allocation struct {
	merchant, invoice, order, wallet, operation, state, request string
	reserved                                                    int64
	address                                                     addresses.Address
	hasAddress                                                  bool
}
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-merchantid"></a>

## Allocation.MerchantID

```go
func (a Allocation) MerchantID() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-invoiceid"></a>

## Allocation.InvoiceID

```go
func (a Allocation) InvoiceID() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-orderreference"></a>

## Allocation.OrderReference

```go
func (a Allocation) OrderReference() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-walletid"></a>

## Allocation.WalletID

```go
func (a Allocation) WalletID() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-operationid"></a>

## Allocation.OperationID

```go
func (a Allocation) OperationID() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-state"></a>

## Allocation.State

```go
func (a Allocation) State() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-reservedat"></a>

## Allocation.ReservedAt

```go
func (a Allocation) ReservedAt() int64
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-address"></a>

## Allocation.Address

```go
func (a Allocation) Address() (addresses.Address, bool)
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-request"></a>

## Allocation.Request

```go
func (a Allocation) Request() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-string"></a>

## Allocation.String

```go
func (Allocation) String() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocation-gostring"></a>

## Allocation.GoString

```go
func (a Allocation) GoString() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-allocation"></a>

## *Store.Allocation

```go
func (s *Store) Allocation(ctx context.Context, merchant, invoice string) (out Allocation, found bool, err error)
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocationreservation"></a>

## AllocationReservation

```go
type AllocationReservation struct {
	allocation Allocation
	token      string
	created    bool
}
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocationreservation-allocation"></a>

## AllocationReservation.Allocation

```go
func (r AllocationReservation) Allocation() Allocation
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocationreservation-token"></a>

## AllocationReservation.Token

```go
func (r AllocationReservation) Token() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocationreservation-created"></a>

## AllocationReservation.Created

```go
func (r AllocationReservation) Created() bool
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocationreservation-string"></a>

## AllocationReservation.String

```go
func (AllocationReservation) String() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocationreservation-gostring"></a>

## AllocationReservation.GoString

```go
func (r AllocationReservation) GoString() string
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="allocationrequest"></a>

## AllocationRequest

```go
type AllocationRequest struct {
	InvoiceID, OrderReference, WalletID, Scheme string
	Details                                     map[string]any
	Authorize                                   bool
}
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-reserveallocation"></a>

## *Store.ReserveAllocation

```go
func (s *Store) ReserveAllocation(ctx context.Context, merchant string, request AllocationRequest) (out AllocationReservation, err error)
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-completeallocation"></a>

## *Store.CompleteAllocation

```go
func (s *Store) CompleteAllocation(ctx context.Context, merchant, invoice, token string, address addresses.Address, evidence map[string]any) (out Allocation, err error)
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="store-allocations"></a>

## *Store.Allocations

```go
func (s *Store) Allocations(ctx context.Context, merchant, after string, limit int) (out []Allocation, err error)
```

[Source](../../../sdk/go/merchant/storage.go)

<a id="custodyidentity"></a>

## CustodyIdentity

CustodyIdentity is a public deterministic provisioning name, never authority.

```go
// CustodyIdentity is a public deterministic provisioning name, never authority.
func CustodyIdentity(instance, merchant, local string) (string, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury"></a>

## ColdTreasury

ColdTreasury namespaces immutable public custody pins and operations around
the qualified treasury engine. It owns no cold RPC, private wallet or signer.
Only public manifests, requests and signed PSBT envelopes cross this boundary.

```go
type ColdTreasury struct {
	finance *finance
	engine  *exchange.TreasuryService
}
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="newcoldtreasury"></a>

## NewColdTreasury

```go
func NewColdTreasury(ctx context.Context, store *Store, merchant string, engine *exchange.TreasuryService) (*ColdTreasury, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="coldtreasury-custodyidentity"></a>

## *ColdTreasury.CustodyIdentity

```go
func (c *ColdTreasury) CustodyIdentity(local string) (string, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-registercustody"></a>

## *ColdTreasury.RegisterCustody

```go
func (c *ColdTreasury) RegisterCustody(ctx context.Context, local string, manifest exchange.OfflineCustodyManifest, authorize bool) error
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-get"></a>

## *ColdTreasury.Get

```go
func (c *ColdTreasury) Get(ctx context.Context, local string) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-pipeline"></a>

## *ColdTreasury.Pipeline

```go
func (c *ColdTreasury) Pipeline(ctx context.Context, local string) (*OperationController, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="treasuryauthorization"></a>

## TreasuryAuthorization

```go
type TreasuryAuthorization struct {
	LocalID, CustodyLocalID string
	Destination             addresses.Address
	Amount                  amounts.Amount
	FeeLimits               amounts.FeeLimits
	ApprovalEvidence        any
	Authorize               bool
}
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-authorizetransfer"></a>

## *ColdTreasury.AuthorizeTransfer

```go
func (c *ColdTreasury) AuthorizeTransfer(ctx context.Context, o TreasuryAuthorization) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="replenishmentrequest"></a>

## ReplenishmentRequest

```go
type ReplenishmentRequest struct {
	LocalID, CustodyLocalID string
	Amount                  amounts.Amount
	FeeLimits               amounts.FeeLimits
	ApprovalEvidence        any
	Authorize               bool
}
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-requestreplenishment"></a>

## *ColdTreasury.RequestReplenishment

```go
func (c *ColdTreasury) RequestReplenishment(ctx context.Context, o ReplenishmentRequest) (exchange.TreasuryEnvelope, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-claimreplenishment"></a>

## *ColdTreasury.ClaimReplenishment

```go
func (c *ColdTreasury) ClaimReplenishment(ctx context.Context, local string) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-importreplenishment"></a>

## *ColdTreasury.ImportReplenishment

```go
func (c *ColdTreasury) ImportReplenishment(ctx context.Context, local string, claim exchange.OperationClaim, envelope exchange.TreasuryEnvelope, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-broadcastreplenishment"></a>

## *ColdTreasury.BroadcastReplenishment

```go
func (c *ColdTreasury) BroadcastReplenishment(ctx context.Context, local string, claim exchange.OperationClaim, authorize bool) (FinancialOperation, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-recoverreplenishment"></a>

## *ColdTreasury.RecoverReplenishment

```go
func (c *ColdTreasury) RecoverReplenishment(ctx context.Context, local string, authorize bool) (exchange.OperationClaim, error)
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-string"></a>

## ColdTreasury.String

```go
func (ColdTreasury) String() string
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="coldtreasury-gostring"></a>

## *ColdTreasury.GoString

```go
func (c *ColdTreasury) GoString() string
```

[Source](../../../sdk/go/merchant/treasury.go)

<a id="maximumuribytes"></a>

## MaximumURIBytes

```go
const MaximumURIBytes = 8192
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="maximumuritextbytes"></a>

## MaximumURITextBytes

```go
const MaximumURITextBytes = 2048
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="maximumurifields"></a>

## MaximumURIFields

```go
const MaximumURIFields = 32
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="maximumqrbytes"></a>

## MaximumQRBytes

```go
const MaximumQRBytes = 255
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi"></a>

## PaymentURI

PaymentURI is immutable public payment metadata. Amount absence differs from
an explicit zero. It is not ownership, custody, settlement or refund authority.

```go
type PaymentURI struct {
	destination    addresses.Address
	amount         amounts.Amount
	hasAmount      bool
	label, message string
	required       []string
	encoded        string
}
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="newpaymenturi"></a>

## NewPaymentURI

```go
func NewPaymentURI(destination addresses.Address, amount *amounts.Amount, label, message string, required []string) (PaymentURI, error)
```

[Source](../../../sdk/go/merchant/uri.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="paymenturi-destination"></a>

## PaymentURI.Destination

```go
func (u PaymentURI) Destination() addresses.Address
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-amount"></a>

## PaymentURI.Amount

```go
func (u PaymentURI) Amount() (amounts.Amount, bool)
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-label"></a>

## PaymentURI.Label

```go
func (u PaymentURI) Label() string
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-message"></a>

## PaymentURI.Message

```go
func (u PaymentURI) Message() string
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-required"></a>

## PaymentURI.Required

```go
func (u PaymentURI) Required() []string
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-text"></a>

## PaymentURI.Text

```go
func (u PaymentURI) Text() string
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-valid"></a>

## PaymentURI.Valid

```go
func (u PaymentURI) Valid() bool
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-string"></a>

## PaymentURI.String

```go
func (PaymentURI) String() string
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-gostring"></a>

## PaymentURI.GoString

```go
func (u PaymentURI) GoString() string
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="paymenturi-qrpayload"></a>

## PaymentURI.QRPayload

```go
func (u PaymentURI) QRPayload() (QRPayload, error)
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="parsepaymenturi"></a>

## ParsePaymentURI

```go
func ParsePaymentURI(value string, profile network.Parameters) (PaymentURI, error)
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="qrrenderoptions"></a>

## QRRenderOptions

```go
type QRRenderOptions struct{ ErrorCorrection, Mode string }
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="qrrenderer"></a>

## QRRenderer

QRRenderer is a trusted application adapter. It must honor ctx. Actual image
rendering/scanning requires qualification of that adapter; no backend is added.

```go
type QRRenderer interface {
	Render(context.Context, []byte, QRRenderOptions) (any, error)
}
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="qrpayload"></a>

## QRPayload

```go
type QRPayload struct{ data string }
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="newqrpayload"></a>

## NewQRPayload

```go
func NewQRPayload(data []byte) (QRPayload, error)
```

[Source](../../../sdk/go/merchant/uri.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="qrpayload-data"></a>

## QRPayload.Data

```go
func (p QRPayload) Data() []byte
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="qrpayload-render"></a>

## QRPayload.Render

```go
func (p QRPayload) Render(ctx context.Context, renderer QRRenderer) (any, error)
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="qrpayload-string"></a>

## QRPayload.String

```go
func (QRPayload) String() string
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="qrpayload-gostring"></a>

## QRPayload.GoString

```go
func (p QRPayload) GoString() string
```

[Source](../../../sdk/go/merchant/uri.go)

<a id="webhooktimestamptolerance"></a>

## WebhookTimestampTolerance

```go
const WebhookTimestampTolerance uint64 = 300
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="maximumwebhookbodybytes"></a>

## MaximumWebhookBodyBytes

```go
const MaximumWebhookBodyBytes = 262144
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhooksecret"></a>

## WebhookSecret

WebhookSecret is immutable dedicated notification material, never a wallet
handle or financial authority. Zero is invalid. Construction copies key bytes;
no accessor or serialization exposes them. Provision separately from custody.

```go
type WebhookSecret struct{ key string }
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="newwebhooksecret"></a>

## NewWebhookSecret

NewWebhookSecret copies32..4096 dedicated notification-secret bytes. It owns
no native resource, starts no worker and never consults wallet/RPC credentials.

```go
// NewWebhookSecret copies32..4096 dedicated notification-secret bytes. It owns
// no native resource, starts no worker and never consults wallet/RPC credentials.
func NewWebhookSecret(key []byte) (*WebhookSecret, error)
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="webhooksecret-string"></a>

## WebhookSecret.String

```go
func (WebhookSecret) String() string
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhooksecret-gostring"></a>

## WebhookSecret.GoString

```go
func (s WebhookSecret) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="verifiedwebhook"></a>

## VerifiedWebhook

VerifiedWebhook is an immutable authenticated observation. It grants no
spending, fulfillment, recipient-selection or financial-reconciliation power.

```go
type VerifiedWebhook struct {
	event     string
	timestamp uint64
	body      string
}
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="verifiedwebhook-eventid"></a>

## VerifiedWebhook.EventID

```go
func (v VerifiedWebhook) EventID() string
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="verifiedwebhook-timestamp"></a>

## VerifiedWebhook.Timestamp

```go
func (v VerifiedWebhook) Timestamp() uint64
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="verifiedwebhook-exactbody"></a>

## VerifiedWebhook.ExactBody

```go
func (v VerifiedWebhook) ExactBody() []byte
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="verifiedwebhook-string"></a>

## VerifiedWebhook.String

```go
func (VerifiedWebhook) String() string
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="verifiedwebhook-gostring"></a>

## VerifiedWebhook.GoString

```go
func (v VerifiedWebhook) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookframe"></a>

## WebhookFrame

WebhookFrame implements the approved v1 length-framed wire primitive. It
preserves arbitrary valid UTF8 IDs and binary bodies without normalization.
The HTTP profile separately restricts event IDs to the established SDK grammar.

```go
// WebhookFrame implements the approved v1 length-framed wire primitive. It
// preserves arbitrary valid UTF8 IDs and binary bodies without normalization.
// The HTTP profile separately restricts event IDs to the established SDK grammar.
func WebhookFrame(timestamp uint64, eventID string, body []byte) ([]byte, error)
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookmac"></a>

## WebhookMAC

WebhookMAC returns the canonical96 lowercase hex HMAC-SHA3-384 code.

```go
// WebhookMAC returns the canonical96 lowercase hex HMAC-SHA3-384 code.
func WebhookMAC(secret *WebhookSecret, timestamp uint64, eventID string, body []byte) (string, error)
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookheaders"></a>

## WebhookHeaders

WebhookHeaders authenticates a fresh delivery timestamp and the exact original
stable event ID/body. Retries must preserve the ID/body and call this again.

```go
// WebhookHeaders authenticates a fresh delivery timestamp and the exact original
// stable event ID/body. Retries must preserve the ID/body and call this again.
func WebhookHeaders(secret *WebhookSecret, timestamp uint64, eventID string, body []byte) (http.Header, error)
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="verifywebhook"></a>

## VerifyWebhook

VerifyWebhook authenticates the exact body before interpretation. Canonical
fixed-length codes use constant-time comparison. Skew300seconds is inclusive;
uint64 subtraction is ordered to avoid overflow, including above signed64.

```go
// VerifyWebhook authenticates the exact body before interpretation. Canonical
// fixed-length codes use constant-time comparison. Skew300seconds is inclusive;
// uint64 subtraction is ordered to avoid overflow, including above signed64.
func VerifyWebhook(secret *WebhookSecret, headers http.Header, body []byte, now uint64) (VerifiedWebhook, error)
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookretryoptions"></a>

## WebhookRetryOptions

```go
type WebhookRetryOptions struct {
	MaximumAttempts                        int
	DelaysSeconds                          []int64
	TimeoutSeconds                         int64
	MaximumBodyBytes, MaximumResponseBytes int
}
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookretrypolicy"></a>

## WebhookRetryPolicy

WebhookRetryPolicy is immutable. Zero selects the approved six attempts,
15/60/300/900/3600-second retry delays,10-second deadline,256KiB body and64KiB
entire HTTP response budget. Configuration can only narrow qualified bounds.

```go
type WebhookRetryPolicy struct {
	attempts       int
	delays         []int64
	timeout        int64
	body, response int
}
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="newwebhookretrypolicy"></a>

## NewWebhookRetryPolicy

```go
func NewWebhookRetryPolicy(o WebhookRetryOptions) (WebhookRetryPolicy, error)
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="webhookretrypolicy-record"></a>

## WebhookRetryPolicy.Record

```go
func (p WebhookRetryPolicy) Record() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookretrypolicy-maximumattempts"></a>

## WebhookRetryPolicy.MaximumAttempts

```go
func (p WebhookRetryPolicy) MaximumAttempts() int
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookretrypolicy-delaysseconds"></a>

## WebhookRetryPolicy.DelaysSeconds

```go
func (p WebhookRetryPolicy) DelaysSeconds() []int64
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookretrypolicy-timeoutseconds"></a>

## WebhookRetryPolicy.TimeoutSeconds

```go
func (p WebhookRetryPolicy) TimeoutSeconds() int64
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookretrypolicy-string"></a>

## WebhookRetryPolicy.String

```go
func (WebhookRetryPolicy) String() string
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="webhookretrypolicy-gostring"></a>

## WebhookRetryPolicy.GoString

```go
func (p WebhookRetryPolicy) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_auth.go)

<a id="registerwebhook"></a>

## RegisterWebhook

RegisterWebhook explicitly records immutable endpoint, secret-reference and
bounded retry policy, then subscribes its durable consumer. It sends nothing.

```go
// RegisterWebhook explicitly records immutable endpoint, secret-reference and
// bounded retry policy, then subscribes its durable consumer. It sends nothing.
func RegisterWebhook(ctx context.Context, stream *EventStream, subscription string, endpoint WebhookEndpoint, secretReference string, policy WebhookRetryPolicy, authorize bool) error
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdispatcheroptions"></a>

## WebhookDispatcherOptions

```go
type WebhookDispatcherOptions struct {
	// Transport is borrowed. Nil creates an owned default verified transport.
	Transport *PinnedWebhookHTTPS
	// Clock is a trusted context-aware UTC-second source; nil uses time.Now.
	Clock func(context.Context) (int64, error)
}
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdeliveryoutcome"></a>

## WebhookDeliveryOutcome

```go
type WebhookDeliveryOutcome struct {
	EventID, State string
	Attempts       int
	NextAt         *int64
	HTTPStatus     *int
}
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdeliveryoutcome-string"></a>

## WebhookDeliveryOutcome.String

```go
func (WebhookDeliveryOutcome) String() string
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdeliveryoutcome-gostring"></a>

## WebhookDeliveryOutcome.GoString

```go
func (o WebhookDeliveryOutcome) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdispatcher"></a>

## WebhookDispatcher

WebhookDispatcher owns no wallet and starts no worker. Each explicit Step is
bounded; durable leases fence competing handles and retain uncertain attempts.
Close cancels/drains its calls and closes only an automatically owned transport.
Exact stable event/body bytes survive retries; delivery is at least once.

```go
type WebhookDispatcher struct{ state *webhookDispatcherState }
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="newwebhookdispatcher"></a>

## NewWebhookDispatcher

```go
func NewWebhookDispatcher(ctx context.Context, stream *EventStream, subscription string, secrets *NotificationSecrets, options WebhookDispatcherOptions) (*WebhookDispatcher, error)
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="webhookdispatcher-close"></a>

## *WebhookDispatcher.Close

```go
func (d *WebhookDispatcher) Close() error
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdispatcher-step"></a>

## *WebhookDispatcher.Step

Step attempts at most16 notifications synchronously, preserving head-of-line
ordering. A failed/uncertain POST consumes an attempt and waits durably. A
recovered SENDING lease never implies non-delivery; receiver dedup is required.

```go
// Step attempts at most16 notifications synchronously, preserving head-of-line
// ordering. A failed/uncertain POST consumes an attempt and waits durably. A
// recovered SENDING lease never implies non-delivery; receiver dedup is required.
func (d *WebhookDispatcher) Step(ctx context.Context, maximumEvents int) (out []WebhookDeliveryOutcome, err error)
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdispatcher-acknowledgefailure"></a>

## *WebhookDispatcher.AcknowledgeFailure

AcknowledgeFailure explicitly releases an exhausted notification. It performs
no financial action and never turns an exhausted event into delivered success.

```go
// AcknowledgeFailure explicitly releases an exhausted notification. It performs
// no financial action and never turns an exhausted event into delivered success.
func (d *WebhookDispatcher) AcknowledgeFailure(ctx context.Context, authorize bool) error
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdispatcher-string"></a>

## WebhookDispatcher.String

```go
func (WebhookDispatcher) String() string
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookdispatcher-gostring"></a>

## *WebhookDispatcher.GoString

```go
func (d *WebhookDispatcher) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookapi"></a>

## WebhookAPI

WebhookAPI is the deployed application boundary; every call rechecks NOTIFY,
merchant identity and the durable grant. The owner-side dispatcher remains
separate from trusted application administration and carries no custody key.

```go
type WebhookAPI struct {
	client     *Client
	dispatcher *WebhookDispatcher
}
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="newwebhookapi"></a>

## NewWebhookAPI

```go
func NewWebhookAPI(ctx context.Context, client *Client, dispatcher *WebhookDispatcher) (*WebhookAPI, error)
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="webhookapi-step"></a>

## *WebhookAPI.Step

```go
func (a *WebhookAPI) Step(ctx context.Context, maximum int) ([]WebhookDeliveryOutcome, error)
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookapi-acknowledgefailure"></a>

## *WebhookAPI.AcknowledgeFailure

```go
func (a *WebhookAPI) AcknowledgeFailure(ctx context.Context, authorize bool) error
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookapi-string"></a>

## WebhookAPI.String

```go
func (WebhookAPI) String() string
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="webhookapi-gostring"></a>

## *WebhookAPI.GoString

```go
func (a *WebhookAPI) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_dispatcher.go)

<a id="notificationsecrets"></a>

## NotificationSecrets

NotificationSecrets is an immutable bounded collection of dedicated secret
references. Fetch vault material before construction; no application service,
wallet, RPC credential or provider callback is retained. Zero is invalid.

```go
type NotificationSecrets struct{ values map[string]*WebhookSecret }
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="newnotificationsecrets"></a>

## NewNotificationSecrets

```go
func NewNotificationSecrets(values map[string]*WebhookSecret) (*NotificationSecrets, error)
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="notificationsecrets-get"></a>

## *NotificationSecrets.Get

```go
func (s *NotificationSecrets) Get(reference string) (*WebhookSecret, error)
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="notificationsecrets-string"></a>

## NotificationSecrets.String

```go
func (NotificationSecrets) String() string
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="notificationsecrets-gostring"></a>

## *NotificationSecrets.GoString

```go
func (s *NotificationSecrets) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="inboxnotification"></a>

## InboxNotification

InboxNotification retains exact authenticated bytes and a permanent local
identity. Duplicate pending effects can be replayed; acknowledgement requires
the application's independently authorized, idempotent notification effect.

```go
type InboxNotification struct {
	sequence                int64
	event, body             string
	duplicate, acknowledged bool
}
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="inboxnotification-sequence"></a>

## InboxNotification.Sequence

```go
func (n InboxNotification) Sequence() int64
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="inboxnotification-eventid"></a>

## InboxNotification.EventID

```go
func (n InboxNotification) EventID() string
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="inboxnotification-exactbody"></a>

## InboxNotification.ExactBody

```go
func (n InboxNotification) ExactBody() []byte
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="inboxnotification-duplicate"></a>

## InboxNotification.Duplicate

```go
func (n InboxNotification) Duplicate() bool
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="inboxnotification-acknowledged"></a>

## InboxNotification.Acknowledged

```go
func (n InboxNotification) Acknowledged() bool
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="inboxnotification-string"></a>

## InboxNotification.String

```go
func (InboxNotification) String() string
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="inboxnotification-gostring"></a>

## InboxNotification.GoString

```go
func (n InboxNotification) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="webhookinbox"></a>

## WebhookInbox

WebhookInbox borrows only public merchant storage and dedicated notification
secrets. It never mutates invoices, settlement, wallet state or financial
authority. Permanent deduplication survives ACK, reopen and restart.

```go
type WebhookInbox struct {
	*InvoiceReader
	sender, reference, configuration string
	secrets                          *NotificationSecrets
}
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="newwebhookinbox"></a>

## NewWebhookInbox

```go
func NewWebhookInbox(ctx context.Context, store *Store, merchant, sender, secretReference string, secrets *NotificationSecrets, authorize bool) (*WebhookInbox, error)
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="webhookinbox-accept"></a>

## *WebhookInbox.Accept

Accept authenticates the original bytes before JSON parsing and atomically
records PENDING state. A cancellation racing commit never establishes rollback;
retry the exact stable event and body to recover its existing durable identity.

```go
// Accept authenticates the original bytes before JSON parsing and atomically
// records PENDING state. A cancellation racing commit never establishes rollback;
// retry the exact stable event and body to recover its existing durable identity.
func (s *WebhookInbox) Accept(ctx context.Context, headers http.Header, body []byte, now *int64) (out InboxNotification, err error)
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="webhookinbox-pending"></a>

## *WebhookInbox.Pending

```go
func (s *WebhookInbox) Pending(ctx context.Context, after int64, limit int) (out []InboxNotification, err error)
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="webhookinbox-acknowledge"></a>

## *WebhookInbox.Acknowledge

```go
func (s *WebhookInbox) Acknowledge(ctx context.Context, sequence int64) error
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="webhookinbox-string"></a>

## WebhookInbox.String

```go
func (WebhookInbox) String() string
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="webhookinbox-gostring"></a>

## *WebhookInbox.GoString

```go
func (s *WebhookInbox) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_inbox.go)

<a id="webhookendpointoptions"></a>

## WebhookEndpointOptions

```go
type WebhookEndpointOptions struct{ PinnedIPs, PermittedPrivateIPs []string }
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="webhookendpoint"></a>

## WebhookEndpoint

WebhookEndpoint is immutable administrator-approved routing. Hostnames require
explicit IP pins; no runtime DNS, proxy or redirect is used. Private addresses
require exact allowlisting; link-local/metadata, multicast and unspecified
addresses are prohibited even if allowlisted. Zero is invalid.

```go
type WebhookEndpoint struct {
	url, host, path, record string
	port                    uint16
	pins                    []netip.Addr
}
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="newwebhookendpoint"></a>

## NewWebhookEndpoint

```go
func NewWebhookEndpoint(url string, options WebhookEndpointOptions) (WebhookEndpoint, error)
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="webhookendpoint-valid"></a>

## WebhookEndpoint.Valid

```go
func (e WebhookEndpoint) Valid() bool
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="webhookendpoint-record"></a>

## WebhookEndpoint.Record

```go
func (e WebhookEndpoint) Record() (map[string]any, error)
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="webhookendpoint-equal"></a>

## WebhookEndpoint.Equal

```go
func (e WebhookEndpoint) Equal(other WebhookEndpoint) bool
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="webhookendpoint-string"></a>

## WebhookEndpoint.String

```go
func (WebhookEndpoint) String() string
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="webhookendpoint-gostring"></a>

## WebhookEndpoint.GoString

```go
func (e WebhookEndpoint) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="webhookhttpresult"></a>

## WebhookHTTPResult

```go
type WebhookHTTPResult struct {
	Status, ResponseBytes int
	TLSVersion            string
}
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="webhookhttpresult-string"></a>

## WebhookHTTPResult.String

```go
func (WebhookHTTPResult) String() string
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="webhookhttpresult-gostring"></a>

## WebhookHTTPResult.GoString

```go
func (r WebhookHTTPResult) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="pinnedwebhookoptions"></a>

## PinnedWebhookOptions

```go
type PinnedWebhookOptions struct{ TrustedCA []byte }
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="pinnedwebhookhttps"></a>

## PinnedWebhookHTTPS

PinnedWebhookHTTPS owns bounded outbound notification sockets: one active,
at most16 waiting, no background worker, no keep-alive or automatic replay.
Close cancels/drains accepted calls and is shared by aliases. Caller inputs
must remain unmodified during a call. Zero is closed/invalid.

```go
type PinnedWebhookHTTPS struct{ state *webhookHTTPSState }
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="newpinnedwebhookhttps"></a>

## NewPinnedWebhookHTTPS

```go
func NewPinnedWebhookHTTPS(endpoint WebhookEndpoint, options PinnedWebhookOptions) (*PinnedWebhookHTTPS, error)
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

Construction: follow the [capability guide](../MERCHANT.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="pinnedwebhookhttps-endpoint"></a>

## *PinnedWebhookHTTPS.Endpoint

```go
func (p *PinnedWebhookHTTPS) Endpoint() WebhookEndpoint
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="pinnedwebhookhttps-close"></a>

## *PinnedWebhookHTTPS.Close

```go
func (p *PinnedWebhookHTTPS) Close() error
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="pinnedwebhookhttps-post"></a>

## *PinnedWebhookHTTPS.Post

Post uses one absolute context deadline for queueing, TCP, TLS, writing and
complete bounded response parsing. Another pin is attempted only after a TCP
connection failure before any TLS/request dispatch; uncertainty never causes
an automatic replay. HTTP redirects are returned without following them.

```go
// Post uses one absolute context deadline for queueing, TCP, TLS, writing and
// complete bounded response parsing. Another pin is attempted only after a TCP
// connection failure before any TLS/request dispatch; uncertainty never causes
// an automatic replay. HTTP redirects are returned without following them.
func (p *PinnedWebhookHTTPS) Post(ctx context.Context, headers http.Header, body []byte, policy WebhookRetryPolicy) (WebhookHTTPResult, error)
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="pinnedwebhookhttps-string"></a>

## PinnedWebhookHTTPS.String

```go
func (PinnedWebhookHTTPS) String() string
```

[Source](../../../sdk/go/merchant/webhook_transport.go)

<a id="pinnedwebhookhttps-gostring"></a>

## *PinnedWebhookHTTPS.GoString

```go
func (p *PinnedWebhookHTTPS) GoString() string
```

[Source](../../../sdk/go/merchant/webhook_transport.go)
