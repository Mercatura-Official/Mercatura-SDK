// SPDX-License-Identifier: MIT
package merchant

import (
	"bytes"
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
)

// Issuer is a sealed original-operation boundary. Only SDK implementations can
// satisfy it. Owner-side issuers must never be retained by read-only gateways.
type Issuer interface {
	Binding() WalletBinding
	Context() (map[string]any, error)
	Issue(context.Context, string, string, bool) (addresses.Address, map[string]any, error)
	Recover(context.Context, string, string, bool) (addresses.Address, map[string]any, error)
	check(context.Context) error
	ready(context.Context, string) error
	sharedStore() *exchange.Store
}

// IndependentIssuer borrows the explicitly supplied qualified manager. It owns
// no wallet lifetime and starts no worker. Group is required only for MercaWeave.
type IndependentIssuer struct {
	database *wallet.Database
	standard *wallet.AddressManager
	grouped  *wallet.GroupAddressManager
	group    wallet.WalletGroup
	binding  WalletBinding
	context  string
}

func NewIndependentIssuer(ctx context.Context, standard *wallet.AddressManager, grouped *wallet.GroupAddressManager, group wallet.WalletGroup) (*IndependentIssuer, error) {
	if (standard == nil) == (grouped == nil) {
		return nil, invalid()
	}
	p := merchantaccess.Controller()
	var db *wallet.Database
	var e error
	var groupID any
	if standard != nil {
		if group.RecordID() != "" {
			return nil, invalid()
		}
		db, e = standard.MerchantDatabase(p)
	} else {
		db, e = grouped.MerchantDatabase(p)
		if e == nil {
			group, e = grouped.MerchantGroup(ctx, p, group)
			groupID = group.RecordID()
		}
	}
	if e != nil {
		return nil, e
	}
	identity, e := db.Identity()
	if e != nil {
		return nil, e
	}
	caps := []string{"monitor", "issue"}
	if standard != nil && identity.Kind() == wallet.WatchOnly {
		caps = []string{"monitor"}
	}
	binding, e := NewWalletBinding(identity.WalletID(), identity.Network(), WalletMode(identity.Kind()), identity.WalletID(), caps)
	if e != nil {
		return nil, e
	}
	text, e := canonical(map[string]any{"source": binding.SourceKey(), "group": groupID})
	if e != nil {
		return nil, e
	}
	return &IndependentIssuer{db, standard, grouped, group, binding, text}, nil
}
func (i *IndependentIssuer) Binding() WalletBinding {
	if i == nil {
		return WalletBinding{}
	}
	return i.binding
}
func (i *IndependentIssuer) Context() (map[string]any, error) {
	if i == nil {
		return nil, invalid()
	}
	return object(i.context)
}
func (i *IndependentIssuer) sharedStore() *exchange.Store { return nil }
func (i *IndependentIssuer) check(ctx context.Context) error {
	if i == nil || i.database == nil || !i.binding.Valid() {
		return invalid()
	}
	if e := cancelled(ctx); e != nil {
		return e
	}
	identity, e := i.database.Identity()
	if e != nil {
		return e
	}
	if identity.WalletID() != i.binding.wallet || !identity.Network().Equal(i.binding.network) || WalletMode(identity.Kind()) != i.binding.mode {
		return financial(sdk.NETWORK_MISMATCH)
	}
	if i.grouped != nil {
		g, e := i.grouped.MerchantGroup(ctx, merchantaccess.Controller(), i.group)
		if e != nil {
			return e
		}
		if g.RecordID() != i.group.RecordID() {
			return financial(sdk.NETWORK_MISMATCH)
		}
	}
	return nil
}
func (i *IndependentIssuer) ready(ctx context.Context, scheme string) error {
	if e := i.check(ctx); e != nil {
		return e
	}
	if !contains(i.binding.capabilities, "issue") {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return i.database.MerchantIssuanceReady(ctx, merchantaccess.Controller())
}
func (i *IndependentIssuer) Issue(ctx context.Context, operation, scheme string, authorize bool) (addresses.Address, map[string]any, error) {
	if !authorize {
		return addresses.Address{}, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e := i.ready(ctx, scheme); e != nil {
		return addresses.Address{}, nil, e
	}
	var row wallet.AddressRecord
	var groupID string
	var e error
	if i.standard != nil {
		if scheme != "STANDARD_PQ" {
			return addresses.Address{}, nil, financial(sdk.CAPABILITY_UNAVAILABLE)
		}
		row, e = i.standard.Allocate(ctx, operation, wallet.DeriveOptions{})
	} else {
		if scheme != "MERCAWEAVE" {
			return addresses.Address{}, nil, financial(sdk.CAPABILITY_UNAVAILABLE)
		}
		var g wallet.GroupAddress
		g, e = i.grouped.Allocate(ctx, operation, i.group, true)
		row = g.Record()
		groupID = g.GroupID()
	}
	if e != nil {
		return addresses.Address{}, nil, e
	}
	address, e := addresses.Parse(row.Address, i.binding.network)
	if e != nil {
		return addresses.Address{}, nil, e
	}
	evidence := map[string]any{"record_id": row.RecordID, "sequence": row.Sequence, "wallet": i.binding.wallet}
	if groupID != "" {
		evidence["group"] = groupID
	}
	return address, evidence, nil
}
func (i *IndependentIssuer) Recover(ctx context.Context, operation, scheme string, authorize bool) (addresses.Address, map[string]any, error) {
	if !authorize {
		return addresses.Address{}, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e := i.check(ctx); e != nil {
		return addresses.Address{}, nil, e
	}
	backend, e := i.database.MerchantBackend(merchantaccess.Controller())
	if e != nil {
		return addresses.Address{}, nil, e
	}
	table := "wallet_addresses"
	if i.grouped != nil {
		table = "wallet_group_issuance"
	}
	e = backend.Atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT 1 FROM "+table+" WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if row == nil {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		return nil
	})
	if e != nil {
		return addresses.Address{}, nil, e
	}
	return i.Issue(ctx, operation, scheme, true)
}
func (IndependentIssuer) String() string {
	return "MerchantIndependentIssuer([CUSTODY OWNER REDACTED])"
}
func (i *IndependentIssuer) GoString() string { return i.String() }

// RPCIssuer borrows the qualified exchange address allocator, retaining original
// issuance/backup evidence. Recovery never invents a missing original operation.
type RPCIssuer struct {
	allocator                  *exchange.AddressAllocator
	store                      *exchange.Store
	binding                    WalletBinding
	context, alias, backupPath string
}

func NewRPCIssuer(ctx context.Context, allocator *exchange.AddressAllocator, alias, backupPath string) (*RPCIssuer, error) {
	if backupPath == "" {
		return nil, invalid()
	}
	store, identity, source, e := allocator.MerchantBinding(ctx, merchantaccess.Controller(), alias)
	if e != nil {
		return nil, e
	}
	binding, e := NewWalletBinding(alias, identity.Network(), RPCBacked, source, []string{"monitor", "issue"})
	if e != nil {
		return nil, e
	}
	text, e := canonical(map[string]any{"source": binding.SourceKey(), "group": nil})
	if e != nil {
		return nil, e
	}
	return &RPCIssuer{allocator, store, binding, text, alias, backupPath}, nil
}
func (i *RPCIssuer) Binding() WalletBinding {
	if i == nil {
		return WalletBinding{}
	}
	return i.binding
}
func (i *RPCIssuer) Context() (map[string]any, error) {
	if i == nil {
		return nil, invalid()
	}
	return object(i.context)
}
func (i *RPCIssuer) sharedStore() *exchange.Store {
	if i == nil {
		return nil
	}
	return i.store
}
func (i *RPCIssuer) check(ctx context.Context) error {
	if i == nil || i.allocator == nil {
		return invalid()
	}
	store, identity, source, e := i.allocator.MerchantBinding(ctx, merchantaccess.Controller(), i.alias)
	if e != nil {
		return e
	}
	if store != i.store || !identity.Network().Equal(i.binding.network) || source != i.binding.source {
		return financial(sdk.NETWORK_MISMATCH)
	}
	return nil
}
func (i *RPCIssuer) ready(ctx context.Context, scheme string) error {
	if e := i.check(ctx); e != nil {
		return e
	}
	return i.allocator.MerchantReady(ctx, merchantaccess.Controller(), i.alias, scheme == "MERCAWEAVE")
}
func (i *RPCIssuer) result(row exchange.Allocation) (addresses.Address, map[string]any, error) {
	text, e := row.Address()
	if e != nil {
		return addresses.Address{}, nil, e
	}
	a, e := addresses.Parse(text, i.binding.network)
	return a, map[string]any{"allocation_id": row.ID(), "wallet": i.binding.wallet}, e
}
func (i *RPCIssuer) Issue(ctx context.Context, operation, scheme string, authorize bool) (addresses.Address, map[string]any, error) {
	if !authorize {
		return addresses.Address{}, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e := i.check(ctx); e != nil {
		return addresses.Address{}, nil, e
	}
	digest, e := recordHash([]any{operation})
	if e != nil {
		return addresses.Address{}, nil, e
	}
	row, e := i.allocator.Allocate(ctx, exchange.AllocateOptions{Request: exchange.AllocationRequest{ID: operation, Alias: i.alias, Customer: "merchant-" + digest, Policy: exchange.AddressPolicy(scheme)}, BackupPath: i.backupPath, Authorize: true})
	if e != nil {
		return addresses.Address{}, nil, e
	}
	return i.result(row)
}
func (i *RPCIssuer) Recover(ctx context.Context, operation, scheme string, authorize bool) (addresses.Address, map[string]any, error) {
	if !authorize {
		return addresses.Address{}, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e := i.check(ctx); e != nil {
		return addresses.Address{}, nil, e
	}
	row, known, e := i.allocator.Reconcile(ctx, operation, i.backupPath, true)
	if e != nil {
		return addresses.Address{}, nil, e
	}
	if !known {
		return addresses.Address{}, nil, financial(sdk.RECONCILIATION_REQUIRED)
	}
	if string(row.Policy()) != scheme {
		return addresses.Address{}, nil, financial(sdk.CAPABILITY_UNAVAILABLE)
	}
	return i.result(row)
}
func (RPCIssuer) String() string      { return "MerchantRPCIssuer([CONTENTS REDACTED])" }
func (i *RPCIssuer) GoString() string { return i.String() }

// WatchOnlyIssuer is an OWNER-PROCESS coordinator. Give a gateway only its public
// database and InvoiceReader, never this value or its private owner issuer.
type WatchOnlyIssuer struct {
	owner   Issuer
	public  *IndependentIssuer
	binding WalletBinding
	context string
}

func NewWatchOnlyIssuer(ctx context.Context, owner Issuer, public *IndependentIssuer) (*WatchOnlyIssuer, error) {
	if owner == nil || public == nil || public.binding.mode != WatchOnlyWallet || owner.Binding().mode == WatchOnlyWallet || !contains(owner.Binding().capabilities, "issue") {
		return nil, invalid()
	}
	if _, ok := owner.(*WatchOnlyIssuer); ok {
		return nil, invalid()
	}
	binding, e := NewWalletBinding(public.binding.wallet, public.binding.network, WatchOnlyWallet, public.binding.wallet, []string{"monitor", "issue"})
	if e != nil {
		return nil, e
	}
	oc, e := owner.Context()
	if e != nil {
		return nil, e
	}
	pc, e := public.Context()
	if e != nil {
		return nil, e
	}
	text, e := canonical(map[string]any{"source": binding.sourceKey, "owner": oc, "group": pc["group"], "kind": "OWNER_PUBLIC_MIRROR_V1"})
	if e != nil {
		return nil, e
	}
	i := &WatchOnlyIssuer{owner, public, binding, text}
	if e = i.check(ctx); e != nil {
		return nil, e
	}
	return i, nil
}
func (i *WatchOnlyIssuer) Binding() WalletBinding {
	if i == nil {
		return WalletBinding{}
	}
	return i.binding
}
func (i *WatchOnlyIssuer) Context() (map[string]any, error) {
	if i == nil {
		return nil, invalid()
	}
	return object(i.context)
}
func (i *WatchOnlyIssuer) sharedStore() *exchange.Store {
	if i == nil || i.owner == nil {
		return nil
	}
	return i.owner.sharedStore()
}
func (i *WatchOnlyIssuer) check(ctx context.Context) error {
	if i == nil || i.owner == nil || i.public == nil {
		return invalid()
	}
	if e := i.owner.check(ctx); e != nil {
		return e
	}
	if e := i.public.check(ctx); e != nil {
		return e
	}
	if i.public.binding.mode != WatchOnlyWallet || !i.owner.Binding().network.Equal(i.binding.network) {
		return financial(sdk.NETWORK_MISMATCH)
	}
	backend, e := i.public.database.MerchantBackend(merchantaccess.Controller())
	if e != nil {
		return e
	}
	e = backend.Atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT 1 FROM encrypted_vault LIMIT 1")
		if e != nil {
			return e
		}
		if row != nil {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return nil
	})
	if e != nil {
		return e
	}
	if i.public.grouped != nil {
		owner, ok := i.owner.(*IndependentIssuer)
		if !ok || owner.grouped == nil {
			return financial(sdk.CAPABILITY_UNAVAILABLE)
		}
		a := owner.group.Record()
		b := i.public.group.Record()
		if a.Account != b.Account || a.Purpose != b.Purpose || a.GroupIndex != b.GroupIndex || !bytes.Equal(a.PublicKey, b.PublicKey) {
			return financial(sdk.NETWORK_MISMATCH)
		}
	}
	return nil
}
func (i *WatchOnlyIssuer) ready(ctx context.Context, scheme string) error {
	if e := i.check(ctx); e != nil {
		return e
	}
	if e := i.public.database.MerchantIssuanceReady(ctx, merchantaccess.Controller()); e != nil {
		return e
	}
	return i.owner.ready(ctx, scheme)
}
func (i *WatchOnlyIssuer) mirror(ctx context.Context, op, scheme string, a addresses.Address, evidence map[string]any) (addresses.Address, map[string]any, error) {
	var publicEvidence map[string]any
	if i.public.standard != nil {
		if scheme != "STANDARD_PQ" {
			return addresses.Address{}, nil, financial(sdk.CAPABILITY_UNAVAILABLE)
		}
		row, e := i.public.standard.Watch(ctx, op, a, true)
		if e != nil {
			return addresses.Address{}, nil, e
		}
		publicEvidence = map[string]any{"record_id": row.RecordID, "sequence": row.Sequence, "wallet": i.binding.wallet}
	} else {
		mirrored, record, e := i.public.Issue(ctx, op, scheme, true)
		if e != nil {
			return addresses.Address{}, nil, e
		}
		if mirrored.String() != a.String() {
			return addresses.Address{}, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		publicEvidence = record
	}
	publicEvidence["owner"] = evidence
	return a, publicEvidence, nil
}
func (i *WatchOnlyIssuer) Issue(ctx context.Context, op, scheme string, authorize bool) (addresses.Address, map[string]any, error) {
	if !authorize {
		return addresses.Address{}, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e := i.ready(ctx, scheme); e != nil {
		return addresses.Address{}, nil, e
	}
	a, record, e := i.owner.Issue(ctx, op, scheme, true)
	if e != nil {
		return addresses.Address{}, nil, e
	}
	return i.mirror(ctx, op, scheme, a, record)
}
func (i *WatchOnlyIssuer) Recover(ctx context.Context, op, scheme string, authorize bool) (addresses.Address, map[string]any, error) {
	if !authorize {
		return addresses.Address{}, nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e := i.ready(ctx, scheme); e != nil {
		return addresses.Address{}, nil, e
	}
	a, record, e := i.owner.Recover(ctx, op, scheme, true)
	if e != nil {
		return addresses.Address{}, nil, e
	}
	return i.mirror(ctx, op, scheme, a, record)
}
func (WatchOnlyIssuer) String() string      { return "MerchantWatchOnlyIssuer([OWNER PROCESS ONLY])" }
func (i *WatchOnlyIssuer) GoString() string { return i.String() }

// AddressAllocator borrows an issuer only in the authorized owner process.
// It commits original intent before issuance; uncertain operations require Recover.
type AddressAllocator struct {
	store    *Store
	merchant string
	issuer   Issuer
}

func NewAddressAllocator(ctx context.Context, store *Store, merchant string, issuer Issuer) (*AddressAllocator, error) {
	if store.valid() != nil || identifiers(merchant) != nil || issuer == nil {
		return nil, invalid()
	}
	a := &AddressAllocator{store, merchant, issuer}
	if e := a.check(ctx); e != nil {
		return nil, e
	}
	return a, nil
}
func (a *AddressAllocator) check(ctx context.Context) error {
	if a == nil || a.store == nil || a.issuer == nil {
		return invalid()
	}
	if e := a.issuer.check(ctx); e != nil {
		return e
	}
	if owner := a.issuer.sharedStore(); owner != nil && owner != a.store.owner {
		return financial(sdk.NETWORK_MISMATCH)
	}
	bindings := []WalletBinding{a.issuer.Binding()}
	if mirrored, ok := a.issuer.(*WatchOnlyIssuer); ok {
		bindings = append(bindings, mirrored.owner.Binding())
	}
	for _, b := range bindings {
		saved, e := a.store.Wallet(ctx, a.merchant, b.wallet)
		if e != nil {
			return e
		}
		if saved.record != b.record {
			return financial(sdk.NETWORK_MISMATCH)
		}
	}
	return nil
}
func (a *AddressAllocator) Allocate(ctx context.Context, request AllocationRequest) (Allocation, error) {
	if e := a.check(ctx); e != nil {
		return Allocation{}, e
	}
	if request.WalletID != "" && request.WalletID != a.issuer.Binding().wallet {
		return Allocation{}, financial(sdk.NETWORK_MISMATCH)
	}
	request.WalletID = a.issuer.Binding().wallet
	if request.Scheme == "" {
		request.Scheme = "STANDARD_PQ"
	}
	details := request.Details
	if details == nil {
		details = map[string]any{}
	}
	issuer, e := a.issuer.Context()
	if e != nil {
		return Allocation{}, e
	}
	request.Details = map[string]any{"application": details, "issuer": issuer}
	reservation, e := a.store.ReserveAllocation(ctx, a.merchant, request)
	if e != nil {
		return Allocation{}, e
	}
	row := reservation.Allocation()
	if row.State() == "READY" {
		return row, nil
	}
	if !reservation.Created() {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	address, evidence, e := a.issuer.Issue(ctx, row.OperationID(), request.Scheme, true)
	if e != nil {
		return Allocation{}, e
	}
	return a.store.CompleteAllocation(ctx, a.merchant, row.InvoiceID(), reservation.Token(), address, evidence)
}
func (a *AddressAllocator) Reconcile(ctx context.Context, invoice string, authorize bool) (Allocation, error) {
	if !authorize {
		return Allocation{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if e := a.check(ctx); e != nil {
		return Allocation{}, e
	}
	row, found, e := a.store.Allocation(ctx, a.merchant, invoice)
	if e != nil {
		return Allocation{}, e
	}
	if !found {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	request, e := row.Request()
	if e != nil {
		return Allocation{}, e
	}
	details, ok := request["details"].(map[string]any)
	if !ok {
		return Allocation{}, invalid()
	}
	expected, e := a.issuer.Context()
	if e != nil {
		return Allocation{}, e
	}
	left, e := canonical(details["issuer"])
	if e != nil {
		return Allocation{}, e
	}
	right, e := canonical(expected)
	if e != nil || left != right {
		return Allocation{}, financial(sdk.NETWORK_MISMATCH)
	}
	scheme, ok := request["scheme"].(string)
	if !ok {
		return Allocation{}, invalid()
	}
	address, evidence, e := a.issuer.Recover(ctx, row.OperationID(), scheme, true)
	if e != nil {
		return Allocation{}, e
	}
	var token string
	e = a.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		value, e := one(tx, "SELECT token FROM m_allocations WHERE instance=? AND merchant=? AND invoice=?", a.store.instance, a.merchant, invoice)
		if e != nil {
			return e
		}
		if len(value) != 1 {
			return invalid()
		}
		var ok bool
		token, ok = value[0].(string)
		if !ok {
			return invalid()
		}
		return nil
	})
	if e != nil {
		return Allocation{}, e
	}
	return a.store.CompleteAllocation(ctx, a.merchant, invoice, token, address, evidence)
}
func (AddressAllocator) String() string      { return "MerchantAddressAllocator([OWNER PROCESS ONLY])" }
func (a *AddressAllocator) GoString() string { return a.String() }
