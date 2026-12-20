// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/custodyguard"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"sync"
	"time"
)

type SessionOptions struct {
	Library              *native.Library
	Master               *native.MasterSeed
	RequireLock          bool
	MaximumLoadedImports int
}

// Session owns opaque master/import handles after successful OpenSession. It
// borrows its Library and bound Database. Copies alias ownership; zero is closed.
// A private key being loaded never establishes transaction or broadcast readiness.
type Session struct{ state *sessionState }
type sessionState struct {
	mu            sync.Mutex
	identity      Identity
	library       *native.Library
	master        *native.MasterSeed
	imports       map[string]*native.MasterSeed
	importLimit   int
	requireLock   bool
	database      *Database
	generation    int64
	deadline      time.Time
	guard         *custodyguard.Guard
	epoch         uint64
	closed        bool
	done          chan struct{}
	life          context.Context
	cancel        context.CancelFunc
	active        sync.WaitGroup
	pending, gate chan struct{}
}
type SessionReadiness struct {
	Closed, PrivateKeyLoaded, CanDerive, CanSignTransaction, CanBroadcast, FinancialReady bool
	Reason                                                                                string
}

func rootCommitment(ctx context.Context, master *native.MasterSeed, profile network.Parameters, requireLock bool) (string, error) {
	genesis, e := native.GenesisFromNetwork(profile)
	if e != nil {
		return "", e
	}
	secret, public, e := master.DeriveStandard(ctx, genesis, 0, 0, 0, native.SecretOptions{RequireLock: requireLock})
	if e != nil {
		return "", e
	}
	defer secret.Close()
	defer public.Close()
	commitment, e := public.StandardCommitment(ctx)
	return hex.EncodeToString(commitment), e
}

// OpenSession verifies exact public identity/root before taking ownership of the
// supplied Master. On failure, ownership stays with the caller. No database or
// network connection is created. Watch-only/RPC sessions accept no private master.
func OpenSession(ctx context.Context, identity Identity, options SessionOptions) (*Session, error) {
	if ctx == nil || !identity.Valid() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	limit := options.MaximumLoadedImports
	if limit == 0 {
		limit = 64
	}
	if limit < 1 || limit > 4096 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	private := identity.Kind() == Private || identity.Kind() == OfflineSigner
	if !private && (options.RequireLock || options.Master != nil || options.Library != nil) {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if options.Master != nil {
		if options.Library == nil || !options.Library.OwnsMasterSeed(options.Master) {
			return nil, walletError(sdk.INVALID_PARAMETER)
		}
		if options.RequireLock {
			locked, e := options.Master.MemoryLocked(ctx)
			if e != nil {
				return nil, e
			}
			if !locked {
				return nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
		}
		root, e := rootCommitment(ctx, options.Master, identity.Network(), options.RequireLock)
		if e != nil {
			return nil, e
		}
		if root != identity.RootCommitment() {
			return nil, walletError(sdk.INVALID_PARAMETER)
		}
	}
	if ctx.Err() != nil {
		return nil, walletContextError(ctx)
	}
	life, cancel := context.WithCancel(context.Background())
	return &Session{&sessionState{identity: identity, library: options.Library, master: options.Master, imports: map[string]*native.MasterSeed{}, importLimit: limit, requireLock: options.RequireLock, guard: custodyguard.New(time.Time{}), done: make(chan struct{}), life: life, cancel: cancel, pending: make(chan struct{}, 256), gate: make(chan struct{}, 1)}}, nil
}

// CreateSession creates scoped opaque RAM custody. Persistent encrypted custody
// uses CreateEncrypted. A newly created session has no financial readiness.
func CreateSession(ctx context.Context, kind Kind, profile network.Parameters, options SessionOptions) (*Session, error) {
	if ctx == nil || !profile.Valid() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if options.Master != nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if kind != Private && kind != OfflineSigner {
		if options.Library != nil || options.RequireLock {
			return nil, walletError(sdk.INVALID_PARAMETER)
		}
		id, e := uuid()
		if e != nil {
			return nil, e
		}
		identity, e := NewIdentity(id, kind, profile, "")
		if e != nil {
			return nil, e
		}
		return OpenSession(ctx, identity, options)
	}
	if options.Library == nil || options.Library.Closed() {
		return nil, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	master, e := options.Library.GenerateMasterSeed(ctx, native.SecretOptions{RequireLock: options.RequireLock})
	if e != nil {
		return nil, e
	}
	success := false
	defer func() {
		if !success {
			master.Close()
		}
	}()
	root, e := rootCommitment(ctx, master, profile, options.RequireLock)
	if e != nil {
		return nil, e
	}
	id, e := uuid()
	if e != nil {
		return nil, e
	}
	identity, e := NewIdentity(id, kind, profile, root)
	if e != nil {
		return nil, e
	}
	options.Master = master
	session, e := OpenSession(ctx, identity, options)
	if e != nil {
		return nil, e
	}
	success = true
	return session, nil
}
func walletContextError(ctx context.Context) error {
	code := sdk.REQUEST_CANCELLED
	if ctx.Err() == context.DeadlineExceeded {
		code = sdk.REQUEST_DEADLINE_EXCEEDED
	}
	e, _ := sdk.New(code, sdk.Options{Cause: ctx.Err()})
	return e
}
func (s *Session) Identity() Identity {
	if s == nil || s.state == nil {
		return Identity{}
	}
	return s.state.identity
}
func (s *Session) RequireContext(identity Identity, profile network.Parameters) error {
	if s == nil || s.state == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if s.state.closed || !s.state.identity.Equal(identity) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	if !profile.Equal(s.state.identity.Network()) {
		return walletError(sdk.NETWORK_MISMATCH)
	}
	return nil
}
func (s *Session) bindStore(database *Database) error {
	identity, e := database.Identity()
	if e != nil {
		return e
	}
	if e = s.RequireContext(identity, identity.Network()); e != nil {
		return e
	}
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if s.state.closed {
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	s.state.database = database
	return nil
}
func (s *Session) bindCustody(ctx context.Context, generation int64, deadline time.Time) error {
	if s == nil || s.state == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	s.state.mu.Lock()
	db := s.state.database
	s.state.mu.Unlock()
	if db == nil {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if e := db.RequireGeneration(ctx, generation); e != nil {
		return e
	}
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if s.state.closed {
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	s.state.generation = generation
	s.state.deadline = deadline
	s.state.guard = custodyguard.New(deadline)
	return nil
}

type sessionUse struct {
	state      *sessionState
	master     *native.MasterSeed
	database   *Database
	generation int64
	epoch      uint64
	guard      *custodyguard.Guard
}

func (u sessionUse) current(ctx context.Context) error {
	u.state.mu.Lock()
	valid := !u.state.closed && u.state.epoch == u.epoch && u.state.database == u.database && !u.guard.Revoked() && !custodyguard.FromContext(ctx).Revoked()
	u.state.mu.Unlock()
	if !valid {
		return walletError(sdk.WALLET_LOCKED)
	}
	if u.database != nil {
		identity, e := u.database.Identity()
		if e != nil {
			return e
		}
		if !identity.Equal(u.state.identity) {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		_, exists, e := u.database.Vault(ctx)
		if e != nil {
			return e
		}
		if exists {
			return u.database.RequireGeneration(ctx, u.generation)
		}
	}
	return nil
}
func (s *Session) withMaster(ctx context.Context, work func(context.Context, *native.MasterSeed, sessionUse) error) error {
	if ctx == nil || work == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	if s == nil || s.state == nil {
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	state := s.state
	select {
	case state.pending <- struct{}{}:
	default:
		return walletError(sdk.QUEUE_LIMIT_EXCEEDED)
	}
	defer func() { <-state.pending }()
	select {
	case state.gate <- struct{}{}:
	case <-ctx.Done():
		return walletContextError(ctx)
	case <-state.life.Done():
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	defer func() { <-state.gate }()
	state.mu.Lock()
	if state.closed {
		state.mu.Unlock()
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	if state.identity.Kind() != Private && state.identity.Kind() != OfflineSigner {
		state.mu.Unlock()
		return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	if state.master == nil || state.guard.Revoked() {
		state.mu.Unlock()
		return walletError(sdk.WALLET_LOCKED)
	}
	state.active.Add(1)
	use := sessionUse{state, state.master, state.database, state.generation, state.epoch, state.guard}
	state.mu.Unlock()
	defer state.active.Done()
	if use.database != nil {
		var release func()
		var e error
		ctx, release, e = use.database.leaseContext(ctx)
		if e != nil {
			return e
		}
		defer release()
	}
	privateCtx := custodyguard.WithContext(ctx, use.guard)
	if e := use.current(privateCtx); e != nil {
		return e
	}
	return work(privateCtx, use.master, use)
}
func (s *Session) Readiness(ctx context.Context) (SessionReadiness, error) {
	result := SessionReadiness{Closed: true, Reason: "CLOSED"}
	if ctx == nil {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if ctx.Err() != nil {
		return result, walletContextError(ctx)
	}
	if s == nil || s.state == nil {
		return result, nil
	}
	state := s.state
	state.mu.Lock()
	closed := state.closed
	loaded := !closed && state.master != nil && !state.guard.Revoked()
	db, generation := state.database, state.generation
	master, library, epoch := state.master, state.library, state.epoch
	state.mu.Unlock()
	loaded = loaded && library != nil && library.OwnsMasterSeed(master)
	durable := false
	if db != nil {
		identity, e := db.Identity()
		if e == nil && identity.Equal(state.identity) {
			_, exists, e := db.Vault(ctx)
			durable = e == nil
			if durable && exists {
				durable = db.RequireGeneration(ctx, generation) == nil
			}
		}
	}
	issuance := false
	if durable && db != nil {
		issuance = db.atomic(ctx, false, requireIssuance) == nil
	}
	state.mu.Lock()
	unchanged := !state.closed && state.epoch == epoch && !state.guard.Revoked()
	state.mu.Unlock()
	loaded = loaded && unchanged
	result.Closed = closed
	result.PrivateKeyLoaded = loaded
	result.CanDerive = loaded && durable && issuance
	if !closed {
		result.Reason = "DURABLE_STORAGE_AND_CHAIN_READINESS_NOT_ESTABLISHED"
	}
	if loaded && durable && !issuance {
		result.Reason = "ISSUANCE_RECOVERY_REQUIRED"
	}
	if ctx.Err() != nil {
		result.CanDerive = false
		return result, walletContextError(ctx)
	}
	return result, nil
}
func (s *Session) Close() error {
	if s == nil || s.state == nil {
		return nil
	}
	state := s.state
	state.mu.Lock()
	if state.closed {
		done := state.done
		state.mu.Unlock()
		<-done
		return nil
	}
	state.closed = true
	state.epoch++
	state.guard.Revoke()
	state.cancel()
	master := state.master
	state.master = nil
	imports := state.imports
	state.imports = map[string]*native.MasterSeed{}
	state.mu.Unlock()
	if master != nil {
		master.Close()
	}
	for _, seed := range imports {
		seed.Close()
	}
	state.active.Wait()
	state.guard.Drain()
	close(state.done)
	return nil
}
func (s *Session) String() string               { return "WalletSession(public identity, opaque private state)" }
func (s *Session) GoString() string             { return s.String() }
func (s *Session) MarshalJSON() ([]byte, error) { return nil, walletError(sdk.INVALID_PARAMETER) }
func (d *Database) OpenSession(ctx context.Context, expected Identity, profile network.Parameters, options SessionOptions) (*Session, error) {
	identity, e := d.Identity()
	if e != nil {
		return nil, e
	}
	if !identity.Equal(expected) {
		return nil, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	if !identity.Network().Equal(profile) {
		return nil, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	return OpenSession(ctx, identity, options)
}
