// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/custodyguard"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"sync"
	"time"
)

type EncryptedOptions struct {
	AutomaticLock        *time.Duration
	RequireLock          bool
	MaximumLoadedImports int
	StoragePolicy        StoragePolicy
}
type custodyTimer struct {
	timer   *time.Timer
	done    chan struct{}
	once    sync.Once
	release func()
}

func (t *custodyTimer) finish() {
	t.once.Do(func() {
		if t.release != nil {
			t.release()
		}
		close(t.done)
	})
}

type encryptedState struct {
	mu            sync.Mutex
	database      *Database
	identity      Identity
	library       *native.Library
	requireLock   bool
	timeout       time.Duration
	importLimit   int
	session       *Session
	key           *native.WalletKey
	generation    int64
	epoch         uint64
	guard         *custodyguard.Guard
	deadline      time.Time
	timer         *custodyTimer
	borrowed      map[*native.MasterSeed]struct{}
	closed        bool
	done          chan struct{}
	life          context.Context
	cancel        context.CancelFunc
	active        sync.WaitGroup
	timers        sync.WaitGroup
	gate, pending chan struct{}
	closeError    error
}

// Encrypted owns its Database after successful OpenEncrypted/CreateEncrypted and
// borrows the explicit native Library. It always starts locked. Copies alias
// ownership; Close revokes private authority and drains before closing storage.
type Encrypted struct{ state *encryptedState }

func encryptedOptions(o EncryptedOptions) (time.Duration, int, error) {
	timeout := 300 * time.Second
	if o.AutomaticLock != nil {
		timeout = *o.AutomaticLock
	}
	limit := o.MaximumLoadedImports
	if limit == 0 {
		limit = 64
	}
	if timeout < 0 || timeout > 24*time.Hour || limit < 1 || limit > 4096 {
		return 0, 0, walletError(sdk.INVALID_PARAMETER)
	}
	return timeout, limit, nil
}

// CustodyContext returns the exact112-byte shared authenticated binding. It
// contains public identity metadata only and never establishes private authority.
func CustodyContext(identity Identity, recordID string, kind uint32) ([]byte, error) {
	if !identity.Valid() || !uuidPattern.MatchString(recordID) || kind > 2 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	encoded, e := identity.Encode()
	if e != nil {
		return nil, e
	}
	id, e := hex.DecodeString(bytesToUUIDHex(identity.WalletID()))
	if e != nil {
		return nil, e
	}
	record, e := hex.DecodeString(bytesToUUIDHex(recordID))
	if e != nil {
		return nil, e
	}
	digest := sha256.Sum256([]byte(encoded))
	out := make([]byte, 112)
	copy(out, []byte("SDK6CTX1"))
	copy(out[8:24], id)
	copy(out[24:56], identity.Network().GenesisBytes())
	copy(out[56:88], digest[:])
	copy(out[88:104], record)
	binary.LittleEndian.PutUint32(out[104:108], kind)
	binary.LittleEndian.PutUint32(out[108:112], 1)
	return out, nil
}
func bytesToUUIDHex(s string) string {
	out := make([]byte, 0, 32)
	for i := range len(s) {
		if s[i] != '-' {
			out = append(out, s[i])
		}
	}
	return string(out)
}
func OpenEncrypted(ctx context.Context, database *Database, library *native.Library, options EncryptedOptions) (*Encrypted, error) {
	if ctx == nil || database == nil || library == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	timeout, limit, e := encryptedOptions(options)
	if e != nil {
		return nil, e
	}
	identity, e := database.Identity()
	if e != nil {
		return nil, e
	}
	if identity.Kind() != Private && identity.Kind() != OfflineSigner {
		return nil, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	if library.Closed() || !library.Info().Has(native.OpaqueSeedKeypair|native.WalletEncryption) {
		return nil, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	session, e := OpenSession(ctx, identity, SessionOptions{Library: library, RequireLock: options.RequireLock, MaximumLoadedImports: limit})
	if e != nil {
		return nil, e
	}
	if e = session.bindStore(database); e != nil {
		session.Close()
		return nil, e
	}
	life, cancel := context.WithCancel(context.Background())
	return &Encrypted{&encryptedState{database: database, identity: identity, library: library, requireLock: options.RequireLock, timeout: timeout, importLimit: limit, session: session, guard: custodyguard.New(time.Time{}), borrowed: map[*native.MasterSeed]struct{}{}, done: make(chan struct{}), life: life, cancel: cancel, gate: make(chan struct{}, 1), pending: make(chan struct{}, 256)}}, nil
}

// CreateEncrypted creates independent authenticated custody and returns locked.
// Kind must be Private or OfflineSigner. Password is caller-owned during the
// call; no plaintext seed/expanded key is copied into Go or persisted.
func CreateEncrypted(ctx context.Context, path string, profile network.Parameters, password []byte, library *native.Library, kind Kind, options EncryptedOptions) (*Encrypted, error) {
	if ctx == nil || len(password) < 1 || len(password) > 1024 || kind != Private && kind != OfflineSigner {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if _, _, e := encryptedOptions(options); e != nil {
		return nil, e
	}
	session, e := CreateSession(ctx, kind, profile, SessionOptions{Library: library, RequireLock: options.RequireLock, MaximumLoadedImports: options.MaximumLoadedImports})
	if e != nil {
		return nil, e
	}
	defer session.Close()
	database, e := CreateDatabase(ctx, path, session.Identity(), options.StoragePolicy)
	if e != nil {
		return nil, e
	}
	wallet, e := OpenEncrypted(ctx, database, library, options)
	if e != nil {
		database.Close()
		return nil, e
	}
	success := false
	defer func() {
		if !success {
			wallet.Close()
		}
	}()
	record, e := uuid()
	if e != nil {
		return nil, e
	}
	key, e := library.GenerateWalletKey(ctx, native.SecretOptions{RequireLock: options.RequireLock})
	if e != nil {
		return nil, e
	}
	defer key.Close()
	binding, e := CustodyContext(session.Identity(), record, 0)
	if e != nil {
		return nil, e
	}
	wrapped, e := key.Wrap(ctx, password, binding)
	if e != nil {
		return nil, e
	}
	binding, e = CustodyContext(session.Identity(), record, 1)
	if e != nil {
		return nil, e
	}
	var cipher []byte
	e = session.withMaster(ctx, func(privateCtx context.Context, master *native.MasterSeed, _ sessionUse) error {
		var e error
		cipher, e = key.SealSeed(privateCtx, master, binding)
		return e
	})
	if e != nil {
		return nil, e
	}
	if e = database.InitializeVault(ctx, record, wrapped, cipher); e != nil {
		return nil, e
	}
	success = true
	return wallet, nil
}
func (w *Encrypted) Identity() (Identity, error) {
	if w == nil || w.state == nil {
		return Identity{}, walletError(sdk.WALLET_NOT_LOADED)
	}
	w.state.mu.Lock()
	defer w.state.mu.Unlock()
	if w.state.closed {
		return Identity{}, walletError(sdk.WALLET_NOT_LOADED)
	}
	return w.state.identity, nil
}
func (w *Encrypted) Database() (*Database, error) {
	if w == nil || w.state == nil {
		return nil, walletError(sdk.WALLET_NOT_LOADED)
	}
	w.state.mu.Lock()
	defer w.state.mu.Unlock()
	if w.state.closed {
		return nil, walletError(sdk.WALLET_NOT_LOADED)
	}
	return w.state.database, nil
}
func (w *Encrypted) Session() (*Session, error) {
	if w == nil || w.state == nil {
		return nil, walletError(sdk.WALLET_NOT_LOADED)
	}
	w.state.mu.Lock()
	defer w.state.mu.Unlock()
	if w.state.closed {
		return nil, walletError(sdk.WALLET_NOT_LOADED)
	}
	return w.state.session, nil
}
func (w *Encrypted) run(ctx context.Context, work func(context.Context) error) error {
	if ctx == nil || work == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	if w == nil || w.state == nil {
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	s := w.state
	select {
	case s.pending <- struct{}{}:
	default:
		return walletError(sdk.QUEUE_LIMIT_EXCEEDED)
	}
	defer func() { <-s.pending }()
	select {
	case s.gate <- struct{}{}:
	case <-ctx.Done():
		return walletContextError(ctx)
	case <-s.life.Done():
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	defer func() { <-s.gate }()
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	s.active.Add(1)
	s.mu.Unlock()
	defer s.active.Done()
	leased, release, e := s.database.leaseContext(ctx)
	if e != nil {
		return e
	}
	defer release()
	return work(leased)
}

type retiredCustody struct {
	session *Session
	key     *native.WalletKey
	seeds   []*native.MasterSeed
	timer   *custodyTimer
	guard   *custodyguard.Guard
}

func (s *encryptedState) revokeLocked() retiredCustody {
	s.epoch++
	s.guard.Revoke()
	old := retiredCustody{session: s.session, key: s.key, timer: s.timer, guard: s.guard}
	for seed := range s.borrowed {
		old.seeds = append(old.seeds, seed)
	}
	s.borrowed = map[*native.MasterSeed]struct{}{}
	s.key = nil
	s.generation = 0
	s.deadline = time.Time{}
	s.timer = nil
	s.guard = custodyguard.New(time.Time{})
	// Constructing a locked replacement performs no native operation or I/O.
	locked, _ := OpenSession(context.Background(), s.identity, SessionOptions{Library: s.library, RequireLock: s.requireLock, MaximumLoadedImports: s.importLimit})
	s.session = locked
	return old
}
func (r retiredCustody) close(waitTimer bool) {
	if r.timer != nil {
		if r.timer.timer.Stop() {
			r.timer.finish()
		} else if waitTimer {
			<-r.timer.done
		}
	}
	if r.session != nil {
		r.session.Close()
	}
	for _, seed := range r.seeds {
		seed.Close()
	}
	if r.key != nil {
		r.key.Close()
	}
	r.guard.Drain()
}

// Lock revokes future private dispatch immediately, then drains and destroys
// already borrowed native resources. It does not discard completed signatures.
func (w *Encrypted) Lock() error {
	if w == nil || w.state == nil {
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	s := w.state
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return walletError(sdk.WALLET_NOT_LOADED)
	}
	old := s.revokeLocked()
	s.mu.Unlock()
	old.close(true)
	return nil
}
func (w *Encrypted) expire(expected uint64, timer *custodyTimer) {
	defer timer.finish()
	s := w.state
	s.mu.Lock()
	if s.closed || s.epoch != expected || s.timer != timer {
		s.mu.Unlock()
		return
	}
	old := s.revokeLocked()
	old.timer = nil
	s.mu.Unlock()
	old.close(false)
}
func (w *Encrypted) current(ctx context.Context, epoch uint64, generation int64) error {
	s := w.state
	s.mu.Lock()
	valid := !s.closed && s.epoch == epoch && s.key != nil && s.generation == generation && !s.guard.Revoked()
	s.mu.Unlock()
	if !valid {
		return walletError(sdk.WALLET_LOCKED)
	}
	return s.database.RequireGeneration(ctx, generation)
}
func (w *Encrypted) Unlock(ctx context.Context, password []byte) error {
	if len(password) < 1 || len(password) > 1024 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return w.run(ctx, func(ctx context.Context) error {
		if e := w.Lock(); e != nil {
			return e
		}
		s := w.state
		s.mu.Lock()
		epoch := s.epoch
		guard := s.guard
		s.mu.Unlock()
		privateCtx := custodyguard.WithContext(ctx, guard)
		snapshot, found, e := s.database.Vault(privateCtx)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.RECOVERY_INCOMPLETE)
		}
		check := func() error {
			s.mu.Lock()
			valid := !s.closed && s.epoch == epoch && !guard.Revoked()
			s.mu.Unlock()
			if !valid {
				return walletError(sdk.WALLET_LOCKED)
			}
			return s.database.RequireGeneration(privateCtx, snapshot.Generation)
		}
		binding, e := CustodyContext(s.identity, snapshot.RecordID, 0)
		if e != nil {
			return e
		}
		key, e := s.library.UnwrapWalletKey(privateCtx, password, binding, snapshot.WrappedKey, native.SecretOptions{RequireLock: s.requireLock})
		if e != nil {
			return e
		}
		defer func() {
			if key != nil {
				key.Close()
			}
		}()
		if e = check(); e != nil {
			return e
		}
		binding, e = CustodyContext(s.identity, snapshot.RecordID, 1)
		if e != nil {
			return e
		}
		master, e := key.OpenSeed(privateCtx, binding, snapshot.MasterCipher, native.SecretOptions{RequireLock: s.requireLock})
		if e != nil {
			return e
		}
		defer func() {
			if master != nil {
				master.Close()
			}
		}()
		if e = check(); e != nil {
			return e
		}
		session, e := OpenSession(privateCtx, s.identity, SessionOptions{Library: s.library, Master: master, RequireLock: s.requireLock, MaximumLoadedImports: s.importLimit})
		if e != nil {
			return e
		}
		master = nil
		defer func() {
			if session != nil {
				session.Close()
			}
		}()
		if e = session.bindStore(s.database); e != nil {
			return e
		}
		deadline := time.Time{}
		if s.timeout > 0 {
			deadline = time.Now().Add(s.timeout)
		}
		if e = session.bindCustody(privateCtx, snapshot.Generation, deadline); e != nil {
			return e
		}
		if e = check(); e != nil {
			return e
		}
		s.mu.Lock()
		if s.closed || s.epoch != epoch || guard.Revoked() {
			s.mu.Unlock()
			return walletError(sdk.WALLET_LOCKED)
		}
		previous := s.session
		s.session = session
		session = nil
		s.key = key
		key = nil
		s.generation = snapshot.Generation
		s.deadline = deadline
		// Replace the local dispatch token only when no accepted work can still
		// refer to the pre-unlock token (run serializes this transition).
		s.guard = custodyguard.New(deadline)
		if s.timeout > 0 {
			s.timers.Add(1)
			timer := &custodyTimer{done: make(chan struct{}), release: s.timers.Done}
			timer.timer = time.AfterFunc(s.timeout, func() { w.expire(epoch, timer) })
			s.timer = timer
		}
		s.mu.Unlock()
		previous.Close()
		return nil
	})
}

type custodyUse struct {
	wallet     *Encrypted
	key        *native.WalletKey
	session    *Session
	generation int64
	epoch      uint64
	guard      *custodyguard.Guard
}

func (u custodyUse) current(ctx context.Context) error {
	return u.wallet.current(ctx, u.epoch, u.generation)
}
func (w *Encrypted) withCustody(ctx context.Context, work func(context.Context, custodyUse) error) error {
	return w.run(ctx, func(ctx context.Context) error {
		s := w.state
		s.mu.Lock()
		if s.key == nil || s.guard.Revoked() {
			s.mu.Unlock()
			return walletError(sdk.WALLET_LOCKED)
		}
		use := custodyUse{w, s.key, s.session, s.generation, s.epoch, s.guard}
		s.mu.Unlock()
		privateCtx := custodyguard.WithContext(ctx, use.guard)
		if e := use.current(privateCtx); e != nil {
			return e
		}
		return work(privateCtx, use)
	})
}
func (w *Encrypted) Derive(ctx context.Context, operation string, options DeriveOptions) (KeyRecord, error) {
	var result KeyRecord
	e := w.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		manager, e := NewKeyManager(use.session, w.state.database)
		if e != nil {
			return e
		}
		result, e = manager.Derive(ctx, operation, options)
		if e != nil {
			return e
		}
		return use.current(ctx)
	})
	return result, e
}
func (w *Encrypted) Close() error {
	if w == nil || w.state == nil {
		return nil
	}
	s := w.state
	s.mu.Lock()
	if s.closed {
		done := s.done
		s.mu.Unlock()
		<-done
		return s.closeError
	}
	s.closed = true
	s.cancel()
	old := s.revokeLocked()
	replacement := s.session
	s.session = nil
	s.mu.Unlock()
	old.close(true)
	if replacement != nil {
		replacement.Close()
	}
	s.active.Wait()
	s.timers.Wait()
	s.closeError = s.database.Close()
	close(s.done)
	return s.closeError
}
func (w *Encrypted) String() string               { return "EncryptedWallet(opaque custody)" }
func (w *Encrypted) GoString() string             { return w.String() }
func (w *Encrypted) MarshalJSON() ([]byte, error) { return nil, walletError(sdk.INVALID_PARAMETER) }
