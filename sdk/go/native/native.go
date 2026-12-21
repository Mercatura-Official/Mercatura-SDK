// SPDX-License-Identifier: MIT
// Package native binds the existing libmercatura C ABI. Import performs no
// loading, key generation, networking or financial action. Native secrets remain
// opaque; explicit Close owns cleanup. RPC-only packages never import this binding.
package native

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/custodyguard"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const ABIVersion uint32 = 65536
const QualifiedLibrarySHA256 = "b861ac0fd6187204a7948e8b156807ea9b806aa9877e926f1dd627310250eb15"
const PublicKeyBytes = 1952
const SecretKeyBytes = 4032
const SignatureBytes = 3309
const SeedBytes = 32
const MaximumContextBytes = 255
const MaximumHKDFBytes = 12240
const WalletContextBytes = 112
const WrappedWalletKeyBytes = 124
const EncryptedSeedBytes = 88
const MaximumChunkBytes = 1048576

type Capability uint64

const (
	SecureMemory Capability = 1 << iota
	OSRandom
	MLDSA65
	HashKDF
	Domains
	OpaqueSeedKeypair
	WalletEncryption
	PortableRecovery
	BackupChunks
	MercaWeaveRecordMAC
)

// Info describes the loaded artifact and ABI, independently of wallet readiness
// or release qualification. Its zero value describes no loaded implementation.
type Info struct {
	ABIVersion        uint32
	Version           string
	Capabilities      Capability
	SHA256            string
	ReferenceArtifact bool
}

func (i Info) Has(bits Capability) bool { return bits != 0 && i.Capabilities&bits == bits }

// Config selects a trusted absolute library, never a loader search or download.
// An empty ExpectedSHA256 selects the exact currently qualified artifact. An
// explicit different digest is a caller trust decision, not SDK qualification.
// Zero resource fields select two concurrent calls,64queued,4096live handles,
// 64MiBinput and60seconds per operation. Limits are not lifetime record ceilings.
type Config struct {
	Path, ExpectedSHA256                                   string
	MinimumCapabilities                                    Capability
	Concurrency, Queued, MaximumHandles, MaximumInputBytes int
	Timeout                                                time.Duration
}

func (c Config) normalized() (Config, error) {
	if c.Concurrency == 0 {
		c.Concurrency = 2
	}
	if c.Queued == 0 {
		c.Queued = 64
	}
	if c.MaximumHandles == 0 {
		c.MaximumHandles = 4096
	}
	if c.MaximumInputBytes == 0 {
		c.MaximumInputBytes = 64 << 20
	}
	if c.Timeout == 0 {
		c.Timeout = 60 * time.Second
	}
	if c.MinimumCapabilities == 0 {
		c.MinimumCapabilities = SecureMemory | OSRandom | MLDSA65 | HashKDF | Domains
	}
	if c.ExpectedSHA256 == "" {
		c.ExpectedSHA256 = QualifiedLibrarySHA256
	}
	decoded, e := hex.DecodeString(c.ExpectedSHA256)
	if e != nil || len(decoded) != 32 || c.ExpectedSHA256 != strings.ToLower(c.ExpectedSHA256) || !filepath.IsAbs(c.Path) || len(c.Path) > 4096 || strings.ContainsRune(c.Path, 0) || c.Concurrency < 1 || c.Concurrency > 64 || c.Queued < 1 || c.Queued > 4096 || c.MaximumHandles < 2 || c.MaximumHandles > 65536 || c.MaximumInputBytes < 32 || c.MaximumInputBytes > 1<<30 || c.Timeout <= 0 || c.Timeout > 24*time.Hour {
		return c, failure.New(sdk.INVALID_PARAMETER)
	}
	return c, nil
}

// Genesis is canonical raw Core serialization, never displayed hexadecimal order.
type Genesis [32]byte

func GenesisFromNetwork(profile network.Parameters) (Genesis, error) {
	var g Genesis
	if !profile.Valid() {
		return g, failure.New(sdk.INVALID_CONFIGURATION)
	}
	raw := profile.GenesisBytes()
	if len(raw) != 32 {
		return g, failure.New(sdk.INVALID_CONFIGURATION)
	}
	copy(g[:], raw)
	return g, nil
}

type kind uint8

const (
	seedKind kind = iota + 1
	secretKind
	publicKind
	walletKind
)

type invocation struct {
	op      operation
	handles [2]uintptr
	inputs  [][]byte
	numbers []uint32
	output  int
	creates []kind
}
type nativeResult struct {
	code     uint32
	data     []byte
	created  [2]uintptr
	numbers  [3]uint32
	metadata [12]byte
	written  int
}
type engine interface {
	execute(invocation) (nativeResult, error)
	destroy(kind, uintptr)
	close() error
}

// Library is an alias-safe owner. Closing any copied Library revokes its shared
// state, drains dispatched C calls, destroys live child handles, then unloads it.
// Zero is closed. No finalizer is required for sensitive resource cleanup.
type Library struct{ state *libraryState }
type libraryState struct {
	mu             sync.Mutex
	closing        bool
	done           chan struct{}
	closeError     error
	active         sync.WaitGroup
	backend        engine
	info           Info
	config         Config
	life           context.Context
	cancel         context.CancelFunc
	slots, pending chan struct{}
	handles        map[*handle]struct{}
	reserved       int
}
type handle struct {
	mu    sync.RWMutex
	owner *libraryState
	id    uintptr
	kind  kind
}

// MasterSeed, SecretKey, PublicKey and WalletKey share opaque state on copying.
// Close through any alias revokes all aliases. WalletKey has no secret export.
type MasterSeed struct{ seedState *handle }
type SecretKey struct{ secretState *handle }
type PublicKey struct{ publicState *handle }
type WalletKey struct{ walletState *handle }

func nativeError(code uint32) error {
	if code == 0 {
		return nil
	}
	c := sdk.Code(code)
	if _, ok := sdk.Lookup(c); !ok {
		c = sdk.INTERNAL_ERROR
	}
	return failure.New(c)
}
func contextFailure(ctx context.Context, outcome m.ExecutionOutcome) error {
	code := sdk.REQUEST_CANCELLED
	if ctx.Err() == context.DeadlineExceeded {
		code = sdk.REQUEST_DEADLINE_EXCEEDED
	}
	e, _ := sdk.New(code, sdk.Options{Outcome: outcome, Cause: ctx.Err()})
	return e
}

// Open verifies the selected artifact before loading and checks the actual ABI,
// version and capabilities. No key or wallet is created. Caller owns Close.
func Open(ctx context.Context, config Config) (*Library, error) {
	if ctx == nil {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	if ctx.Err() != nil {
		return nil, contextFailure(ctx, m.NotSubmitted)
	}
	if !Available() {
		return nil, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
	}
	config, e := config.normalized()
	if e != nil {
		return nil, e
	}
	path, e := filepath.EvalSymlinks(config.Path)
	if e != nil {
		return nil, failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
	}
	file, e := os.Open(path)
	if e != nil {
		return nil, failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
	}
	defer file.Close()
	stat, e := file.Stat()
	if e != nil || !stat.Mode().IsRegular() || stat.Mode().Perm()&0022 != 0 || stat.Size() < 1 || stat.Size() > 128<<20 {
		return nil, failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
	}
	// Hash exactly the bytes copied into a private immutable image. Neither a
	// pathname replacement nor in-place source mutation can change loaded code
	// after verification, or alias an older loader inode with a new digest.
	image, e := createImageFile()
	if e != nil {
		return nil, e
	}
	retained := false
	defer func() {
		if !retained {
			image.Close()
		}
	}()
	hasher := sha256.New()
	buffer := make([]byte, 65536)
	total := 0
	for {
		if ctx.Err() != nil {
			return nil, contextFailure(ctx, m.NotSubmitted)
		}
		n, e := file.Read(buffer)
		if n > 0 {
			total += n
			if total > 128<<20 {
				return nil, failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
			}
			if written, err := image.Write(buffer[:n]); err != nil || written != n {
				return nil, failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
			}
			hasher.Write(buffer[:n])
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
		}
	}
	actual := hex.EncodeToString(hasher.Sum(nil))
	if actual != config.ExpectedSHA256 {
		return nil, failure.New(sdk.NATIVE_ABI_MISMATCH)
	}
	if e = sealImageFile(image); e != nil {
		return nil, e
	}
	backend, info, retained, e := acquireImage(actual, image)
	if e != nil {
		return nil, e
	}
	if info.ABIVersion != ABIVersion || !info.Has(config.MinimumCapabilities) {
		backend.close()
		return nil, failure.New(sdk.NATIVE_ABI_MISMATCH)
	}
	if len(info.Version) == 0 || len(info.Version) > 128 {
		backend.close()
		return nil, failure.New(sdk.NATIVE_ABI_MISMATCH)
	}
	for _, c := range info.Version {
		if c < 33 || c > 126 {
			backend.close()
			return nil, failure.New(sdk.NATIVE_ABI_MISMATCH)
		}
	}
	if ctx.Err() != nil {
		backend.close()
		return nil, contextFailure(ctx, m.NotSubmitted)
	}
	info.SHA256 = actual
	info.ReferenceArtifact = actual == QualifiedLibrarySHA256
	life, cancel := context.WithCancel(context.Background())
	state := &libraryState{done: make(chan struct{}), backend: backend, info: info, config: config, life: life, cancel: cancel, slots: make(chan struct{}, config.Concurrency), pending: make(chan struct{}, config.Concurrency+config.Queued), handles: map[*handle]struct{}{}}
	return &Library{state}, nil
}
func (l *Library) Info() Info {
	if l == nil || l.state == nil {
		return Info{}
	}
	return l.state.info
}
func (l *Library) Closed() bool {
	if l == nil || l.state == nil {
		return true
	}
	l.state.mu.Lock()
	defer l.state.mu.Unlock()
	return l.state.closing
}
func (l *Library) Close() error {
	if l == nil || l.state == nil {
		return nil
	}
	s := l.state
	s.mu.Lock()
	if s.closing {
		done := s.done
		s.mu.Unlock()
		<-done
		s.mu.Lock()
		e := s.closeError
		s.mu.Unlock()
		return e
	}
	s.closing = true
	s.cancel()
	s.mu.Unlock()
	s.active.Wait()
	s.mu.Lock()
	resources := make([]*handle, 0, len(s.handles))
	for h := range s.handles {
		resources = append(resources, h)
	}
	s.mu.Unlock()
	for _, h := range resources {
		h.close()
	}
	e := s.backend.close()
	s.mu.Lock()
	s.closeError = e
	close(s.done)
	s.mu.Unlock()
	return e
}
func (h *handle) close() error {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.id == 0 {
		return nil
	}
	h.owner.backend.destroy(h.kind, h.id)
	h.id = 0
	h.owner.mu.Lock()
	delete(h.owner.handles, h)
	h.owner.mu.Unlock()
	return nil
}
func (h *handle) library() *Library {
	if h == nil {
		return nil
	}
	return &Library{h.owner}
}
func (k *MasterSeed) resource() *handle {
	if k == nil {
		return nil
	}
	return k.seedState
}
func (k *SecretKey) resource() *handle {
	if k == nil {
		return nil
	}
	return k.secretState
}
func (k *PublicKey) resource() *handle {
	if k == nil {
		return nil
	}
	return k.publicState
}
func (k *WalletKey) resource() *handle {
	if k == nil {
		return nil
	}
	return k.walletState
}
func (k *MasterSeed) Close() error                { return k.resource().close() }
func (k *SecretKey) Close() error                 { return k.resource().close() }
func (k *PublicKey) Close() error                 { return k.resource().close() }
func (k *WalletKey) Close() error                 { return k.resource().close() }
func (l Library) String() string                  { return "NativeLibrary(opaque)" }
func (l Library) GoString() string                { return l.String() }
func (k MasterSeed) String() string               { return "MasterSeed(opaque)" }
func (k MasterSeed) GoString() string             { return k.String() }
func (k SecretKey) String() string                { return "SecretKey(opaque)" }
func (k SecretKey) GoString() string              { return k.String() }
func (k PublicKey) String() string                { return "PublicKey(opaque)" }
func (k PublicKey) GoString() string              { return k.String() }
func (k WalletKey) String() string                { return "WalletKey(opaque)" }
func (k WalletKey) GoString() string              { return k.String() }
func (l Library) MarshalJSON() ([]byte, error)    { return nil, failure.New(sdk.INVALID_PARAMETER) }
func (k MasterSeed) MarshalJSON() ([]byte, error) { return nil, failure.New(sdk.INVALID_PARAMETER) }
func (k SecretKey) MarshalJSON() ([]byte, error)  { return nil, failure.New(sdk.INVALID_PARAMETER) }
func (k PublicKey) MarshalJSON() ([]byte, error)  { return nil, failure.New(sdk.INVALID_PARAMETER) }
func (k WalletKey) MarshalJSON() ([]byte, error)  { return nil, failure.New(sdk.INVALID_PARAMETER) }

// ResourceStatus is a bounded current resource observation, not custody readiness.
type ResourceStatus struct {
	Closed                                       bool
	LiveHandles, ReservedHandles, ActiveOrQueued int
}

func (l *Library) Resources() ResourceStatus {
	if l == nil || l.state == nil {
		return ResourceStatus{Closed: true}
	}
	s := l.state
	s.mu.Lock()
	defer s.mu.Unlock()
	return ResourceStatus{s.closing, len(s.handles), s.reserved, len(s.pending)}
}

// perform admits work before copying inputs to C. Native work already dispatched
// is not preempted. The native result survives cancellation; a completed operation
// reports Outcome=COMPLETED with the context error. Creation callers destroy any
// new handles on error; signing callers retain complete signature bytes.
func (l *Library) perform(parent context.Context, capability Capability, call invocation, resources ...*handle) (nativeResult, []*handle, error) {
	if l == nil || l.state == nil {
		return nativeResult{}, nil, failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
	}
	s := l.state
	if parent == nil {
		return nativeResult{}, nil, failure.New(sdk.INVALID_PARAMETER)
	}
	if parent.Err() != nil {
		return nativeResult{}, nil, contextFailure(parent, m.NotSubmitted)
	}
	if !s.info.Has(capability) {
		return nativeResult{}, nil, failure.New(sdk.CAPABILITY_UNAVAILABLE)
	}
	if len(call.inputs) > 4 || len(call.numbers) > 5 || len(resources) > 2 || len(call.creates) > 2 || call.output < 0 || call.output > MaximumChunkBytes+56 {
		return nativeResult{}, nil, failure.New(sdk.INVALID_PARAMETER)
	}
	used := 0
	for _, input := range call.inputs {
		if len(input) > s.config.MaximumInputBytes-used {
			return nativeResult{}, nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		used += len(input)
	}
	outputKinds := operationOutputKinds[call.op]
	if len(outputKinds) != len(call.creates) {
		return nativeResult{}, nil, failure.New(sdk.INVALID_PARAMETER)
	}
	for i, k := range call.creates {
		if k != outputKinds[i] {
			return nativeResult{}, nil, failure.New(sdk.INVALID_PARAMETER)
		}
	}
	expectedKinds := operationInputKinds[call.op]
	if len(expectedKinds) != len(resources) {
		return nativeResult{}, nil, failure.New(sdk.INVALID_PARAMETER)
	}
	for i, h := range resources {
		if h == nil || h.owner != s || h.kind != expectedKinds[i] {
			return nativeResult{}, nil, failure.New(sdk.INVALID_PARAMETER)
		}
	}
	select {
	case s.pending <- struct{}{}:
	default:
		return nativeResult{}, nil, failure.New(sdk.QUEUE_LIMIT_EXCEEDED)
	}
	defer func() { <-s.pending }()
	ctx, cancel := context.WithTimeout(parent, s.config.Timeout)
	defer cancel()
	select {
	case s.slots <- struct{}{}:
	case <-ctx.Done():
		return nativeResult{}, nil, contextFailure(ctx, m.NotSubmitted)
	case <-s.life.Done():
		return nativeResult{}, nil, failure.New(sdk.CLIENT_CLOSED)
	}
	defer func() { <-s.slots }()
	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		return nativeResult{}, nil, failure.New(sdk.CLIENT_CLOSED)
	}
	if len(s.handles)+s.reserved+len(call.creates) > s.config.MaximumHandles {
		s.mu.Unlock()
		return nativeResult{}, nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	s.reserved += len(call.creates)
	s.active.Add(1)
	s.mu.Unlock()
	defer s.active.Done()
	reservationPending := true
	defer func() {
		if reservationPending {
			s.mu.Lock()
			s.reserved -= len(call.creates)
			s.mu.Unlock()
		}
	}()
	locked := make([]*handle, 0, len(resources))
	defer func() {
		for i := len(locked) - 1; i >= 0; i-- {
			locked[i].mu.RUnlock()
		}
	}()
	for i, h := range resources {
		duplicate := false
		for _, before := range locked {
			duplicate = duplicate || before == h
		}
		if !duplicate {
			h.mu.RLock()
			locked = append(locked, h)
		}
		if h.id == 0 {
			return nativeResult{}, nil, failure.New(sdk.INVALID_PARAMETER)
		}
		call.handles[i] = h.id
	}
	if ctx.Err() != nil {
		return nativeResult{}, nil, contextFailure(ctx, m.NotSubmitted)
	}
	select {
	case <-s.life.Done():
		return nativeResult{}, nil, failure.New(sdk.CLIENT_CLOSED)
	default:
	}
	guard := custodyguard.FromContext(ctx)
	releaseAuthority, permitted := guard.Enter()
	if !permitted {
		typed, _ := sdk.New(sdk.WALLET_LOCKED, sdk.Options{Outcome: m.NotSubmitted})
		return nativeResult{}, nil, typed
	}
	defer releaseAuthority()
	result, e := s.backend.execute(call)
	created := make([]*handle, 0, len(call.creates))
	for i, k := range call.creates {
		if result.created[i] != 0 {
			created = append(created, &handle{owner: s, id: result.created[i], kind: k})
		}
	}
	if e == nil && result.code != 0 {
		e = nativeError(result.code)
	}
	if e == nil && len(created) != len(call.creates) {
		e = failure.New(sdk.INTERNAL_ERROR)
	}
	if e == nil {
		s.mu.Lock()
		s.reserved -= len(call.creates)
		reservationPending = false
		for _, h := range created {
			s.handles[h] = struct{}{}
		}
		closing := s.closing
		s.mu.Unlock()
		if ctx.Err() != nil {
			e = contextFailure(ctx, m.Completed)
		} else if guard.Revoked() {
			typed, _ := sdk.New(sdk.WALLET_LOCKED, sdk.Options{Outcome: m.Completed})
			e = typed
		} else if closing {
			typed, _ := sdk.New(sdk.CLIENT_CLOSED, sdk.Options{Outcome: m.Completed})
			e = typed
		}
	}
	if e != nil {
		for _, h := range created {
			h.close()
		}
		created = nil
	}
	return result, created, e
}

// OwnsMasterSeed checks opaque resource ownership without exposing a pointer or
// transferring authority. It is a current observation; subsequent Close can revoke it.
func (l *Library) OwnsMasterSeed(seed *MasterSeed) bool {
	if l == nil || l.state == nil || seed == nil || seed.seedState == nil {
		return false
	}
	h := seed.seedState
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.id != 0 && h.owner == l.state && !l.Closed()
}
