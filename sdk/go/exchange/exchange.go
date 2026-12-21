// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/reference"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"sync"
)

// Policy controls integration behavior but grants no financial authority. Zero
// selects 24 confirmations, with batching and scheduled sweeping disabled.
// Automatic replenishment/cold transfers are unsupported and rejected.
type Policy struct {
	DepositConfirmations                                                              int64
	EnableBatching, AutomaticSweeping, AutomaticReplenishment, AutomaticColdTransfers bool
}

func (p Policy) normalized() (Policy, error) {
	if p.DepositConfirmations == 0 {
		p.DepositConfirmations = 24
	}
	if p.DepositConfirmations < 1 || p.DepositConfirmations > 1000000 || p.AutomaticReplenishment || p.AutomaticColdTransfers {
		return p, invalid()
	}
	return p, nil
}

// Exchange borrows the selected root RPC client and Store. Zero is closed. It
// installs no workers and performs no financial action at construction/import.
// Close drains accepted operations; only OpenExchange owns and closes its Store.
// The RPC owner remains the application's responsibility.
type Exchange struct{ state *exchangeState }
type exchangeState struct {
	mu                sync.RWMutex
	closed, ownsStore bool
	identity          Identity
	node              string
	policy            Policy
	store             *Store
	rpc               *rpc.Client
	typed             *rpc.TypedClient
	binding           NodeBinding
}
type exchangeLeaseKey struct{}

func NewExchange(ctx context.Context, identity Identity, store *Store, client *rpc.Client, nodeID string, policy Policy) (*Exchange, error) {
	if ctx == nil || !identity.Valid() || identifiers(nodeID) != nil || store == nil || store.Closed() || client == nil || client.State() == rpc.Closed {
		return nil, invalid()
	}
	endpoint := client.Endpoint()
	if endpoint.Wallet() != "" || !endpoint.Network().Equal(identity.Network()) {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	policy, e := policy.normalized()
	if e != nil {
		return nil, e
	}
	typed, e := rpc.NewTyped(client)
	if e != nil {
		return nil, e
	}
	binding := NodeBinding{NodeID: nodeID, Host: endpoint.Host(), Scheme: endpoint.Scheme(), Port: endpoint.Port(), Network: identity.Network()}
	if e = store.BindInstance(ctx, identity); e != nil {
		return nil, e
	}
	if e = store.BindNode(ctx, identity.InstanceID(), binding); e != nil {
		return nil, e
	}
	return &Exchange{&exchangeState{identity: identity, node: nodeID, policy: policy, store: store, rpc: client, typed: typed, binding: binding}}, nil
}
func OpenExchange(ctx context.Context, identity Identity, path string, client *rpc.Client, nodeID string, policy Policy, storage StoragePolicy) (*Exchange, error) {
	store, e := OpenStore(ctx, path, storage)
	if e != nil {
		return nil, e
	}
	exchange, e := NewExchange(ctx, identity, store, client, nodeID, policy)
	if e != nil {
		store.Close()
		return nil, e
	}
	exchange.state.ownsStore = true
	return exchange, nil
}
func (e *Exchange) lease(ctx context.Context) (context.Context, func(), error) {
	if ctx == nil {
		return nil, nil, invalid()
	}
	if e == nil || e.state == nil {
		return nil, nil, financial(sdk.CLIENT_CLOSED)
	}
	state := e.state
	if ctx.Value(exchangeLeaseKey{}) == state {
		return ctx, func() {}, nil
	}
	state.mu.RLock()
	if state.closed {
		state.mu.RUnlock()
		return nil, nil, financial(sdk.CLIENT_CLOSED)
	}
	return context.WithValue(ctx, exchangeLeaseKey{}, state), state.mu.RUnlock, nil
}
func (e *Exchange) Identity() Identity {
	if e == nil || e.state == nil {
		return Identity{}
	}
	return e.state.identity
}
func (e *Exchange) NodeID() string {
	if e == nil || e.state == nil {
		return ""
	}
	return e.state.node
}
func (e *Exchange) Policy() Policy {
	if e == nil || e.state == nil {
		return Policy{}
	}
	return e.state.policy
}

type NodeObservation struct {
	NodeID                  string
	Connected, Synchronized bool
	Tip                     string
	Height                  int64
}

func (e *Exchange) Observe(ctx context.Context) (out NodeObservation, err error) {
	ctx, release, err := e.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	state := e.state
	endpoint := state.rpc.Endpoint()
	b := state.binding
	if endpoint.Wallet() != "" || !endpoint.Network().Equal(b.Network) || endpoint.Host() != b.Host || endpoint.Port() != b.Port || endpoint.Scheme() != b.Scheme {
		return out, financial(sdk.NETWORK_MISMATCH)
	}
	chain, err := state.typed.ChainInfo(ctx)
	if err != nil {
		return out, err
	}
	node, err := state.typed.NetworkInfo(ctx)
	if err != nil {
		return out, err
	}
	if !reference.SupportsCoreVersion(node.Version) {
		return out, financial(sdk.UNQUALIFIED_COMPATIBILITY)
	}
	return NodeObservation{state.node, true, state.rpc.Synchronized(), chain.BestBlockHash.String(), chain.Blocks}, nil
}
func (e *Exchange) RecordLocalOperation(ctx context.Context, operation, kind string, details any) (Operation, error) {
	ctx, release, err := e.lease(ctx)
	if err != nil {
		return Operation{}, err
	}
	defer release()
	return e.state.store.RecordOperation(ctx, e.state.identity.InstanceID(), e.state.node, operation, kind, details)
}
func (e *Exchange) Close() error {
	if e == nil || e.state == nil {
		return nil
	}
	state := e.state
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.closed {
		return nil
	}
	state.closed = true
	if state.ownsStore {
		return state.store.Close()
	}
	return nil
}
func (e *Exchange) String() string   { return "Exchange([CONTENTS REDACTED])" }
func (e *Exchange) GoString() string { return e.String() }
