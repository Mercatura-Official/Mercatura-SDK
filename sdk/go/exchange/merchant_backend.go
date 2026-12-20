// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// MerchantBackend is a sealed SDK-internal bridge, using the existing exact
// schema and transaction owner. Applications use the merchant public controllers.
// A zero permit is rejected. The borrowed backend cannot authorize an RPC.
func (s *Store) MerchantBackend(permit merchantaccess.Permit) (*merchantaccess.Backend, error) {
	if !permit.Valid() || s == nil || s.Closed() {
		return nil, invalid()
	}
	return &merchantaccess.Backend{Atomic: s.atomic, MaximumPending: s.state.policy.normalized().limits.pending, Acknowledge: acknowledgeEvent}, nil
}

// MerchantSource borrows only the existing monitor's public chain-read client
// and exact storage identity. Callers do not own or close the returned client.
func (m *DepositMonitor) MerchantSource(ctx context.Context, p merchantaccess.Permit) (*Store, Identity, string, string, *rpc.Client, error) {
	if !p.Valid() || m == nil || m.registry == nil {
		return nil, Identity{}, "", "", nil, invalid()
	}
	ctx, release, e := m.registry.lease(ctx)
	if e != nil {
		return nil, Identity{}, "", "", nil, e
	}
	defer release()
	source, e := m.registry.merchantWallet(ctx, m.alias, m.role)
	if e != nil {
		return nil, Identity{}, "", "", nil, e
	}
	return m.store, m.exchange.Identity(), m.alias, source, m.exchange.state.rpc, nil
}

// MerchantWatchOnly verifies custody from the bound Core wallet, rather than an
// application-supplied label. It returns no RPC or private wallet handle.
func (m *DepositMonitor) MerchantWatchOnly(ctx context.Context, p merchantaccess.Permit) error {
	if !p.Valid() || m == nil || m.registry == nil {
		return invalid()
	}
	ctx, release, e := m.registry.lease(ctx)
	if e != nil {
		return e
	}
	defer release()
	binding, w, _, close, e := m.registry.binding(ctx, m.alias)
	if e != nil {
		return e
	}
	defer close()
	info, e := w.Info(ctx)
	if e != nil {
		return e
	}
	if binding.Custody != "watch_only" || info.AdditionalFields()["private_keys_enabled"] != false {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return nil
}

// MerchantBinding supplies public immutable routing and original shared-store
// identity to the SDK merchant issuer. It exports no RPC or private authority.
func (a *AddressAllocator) MerchantBinding(ctx context.Context, p merchantaccess.Permit, alias string) (*Store, Identity, string, error) {
	if !p.Valid() || a == nil || a.registry == nil {
		return nil, Identity{}, "", invalid()
	}
	ctx, release, e := a.lease(ctx)
	if e != nil {
		return nil, Identity{}, "", e
	}
	defer release()
	b, e := a.registry.Select(ctx, "deposit", alias)
	if e != nil {
		return nil, Identity{}, "", e
	}
	ex := a.registry.exchange
	ep := ex.state.rpc.Endpoint()
	scope, e := NetworkScope(ep.Network())
	if e != nil {
		return nil, Identity{}, "", e
	}
	source, e := Canonical(map[string]any{"endpoint": map[string]any{"scope": scope, "host": ep.Host(), "port": int64(ep.Port()), "scheme": ep.Scheme(), "wallet": ep.Wallet()}, "wallet": b.Wallet, "anchor": b.Anchor})
	return ex.state.store, ex.Identity(), source, e
}
func (a *AddressAllocator) MerchantReady(ctx context.Context, p merchantaccess.Permit, alias string, grouped bool) error {
	if !p.Valid() || a == nil || a.registry == nil {
		return invalid()
	}
	ctx, release, e := a.lease(ctx)
	if e != nil {
		return e
	}
	defer release()
	_, w, _, close, e := a.registry.binding(ctx, alias)
	if e != nil {
		return e
	}
	defer close()
	ready, e := w.Readiness(ctx, grouped)
	if e != nil {
		return e
	}
	if !ready.Ready {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return nil
}
