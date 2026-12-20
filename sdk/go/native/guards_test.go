//go:build linux

// SPDX-License-Identifier: MIT
package native

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestNativeLoadIntegrityAndNoImplicitSearch(t *testing.T) {
	if !Available() {
		if _, e := Open(context.Background(), Config{}); !errors.Is(e, sdk.DEPENDENCY_UNAVAILABLE) {
			t.Fatal("RPC-only native failure", e)
		}
		return
	}
	if _, e := Open(context.Background(), Config{Path: "libmercatura.so"}); e == nil {
		t.Fatal("implicit native loader search")
	}
	l := testLibrary(t)
	path := l.state.config.Path
	// A second owner must keep the original image pathname reserved even after
	// the owner that first loaded it closes. Descriptor reuse then cannot make
	// the unrelated negative artifact below resolve to that cached image.
	second, e := Open(context.Background(), Config{Path: path})
	if e != nil {
		t.Fatal(e)
	}
	defer second.Close()
	if e = l.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e := Open(context.Background(), Config{Path: path, ExpectedSHA256: strings.Repeat("00", 32)}); !errors.Is(e, sdk.NATIVE_ABI_MISMATCH) {
		t.Fatal("native integrity mismatch", e)
	}
	if _, e := Open(context.Background(), Config{Path: path, MinimumCapabilities: 1 << 63}); !errors.Is(e, sdk.NATIVE_ABI_MISMATCH) {
		t.Fatal("missing required native capability", e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := Open(ctx, Config{Path: path}); !errors.Is(e, sdk.REQUEST_CANCELLED) {
		t.Fatal("cancelled native constructor", e)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "not-a-native-library.so")
	data := []byte("owned invalid shared object fixture")
	if e := os.WriteFile(file, data, 0600); e != nil {
		t.Fatal(e)
	}
	digest := sha256.Sum256(data)
	if _, e := Open(context.Background(), Config{Path: file, ExpectedSHA256: hex.EncodeToString(digest[:])}); !errors.Is(e, sdk.NATIVE_LIBRARY_UNAVAILABLE) {
		t.Fatal("non-ELF artifact loaded", e)
	}
	if _, e := second.RandomBytes(context.Background(), 32); e != nil {
		t.Fatal("closing another owner unloaded a live image", e)
	}
	if e := os.Chmod(file, 0666); e != nil {
		t.Fatal(e)
	}
	if _, e := Open(context.Background(), Config{Path: file, ExpectedSHA256: hex.EncodeToString(digest[:])}); !errors.Is(e, sdk.NATIVE_LIBRARY_UNAVAILABLE) {
		t.Fatal("writable executable trust boundary", e)
	}
}
func TestRequiredNativeLockChild(t *testing.T) {
	if os.Getenv("SDK10_NATIVE_MEMLOCK_CHILD") != "1" {
		t.Skip("owned process helper; required-lock behavior qualified by parent")
	}
	if e := syscall.Setrlimit(8 /* RLIMIT_MEMLOCK in the qualified Linux UAPI */, &syscall.Rlimit{Cur: 0, Max: 0}); e != nil {
		t.Fatal(e)
	}
	l := testLibrary(t)
	ctx := context.Background()
	best, e := l.ImportMasterSeed(ctx, publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal("best-effort policy rejected available secure storage", e)
	}
	locked, e := best.MemoryLocked(ctx)
	best.Close()
	if e != nil || locked {
		t.Fatal("actual memory-lock status fabricated", e)
	}
	required, e := l.ImportMasterSeed(ctx, publicSeed(), SecretOptions{RequireLock: true})
	if e == nil {
		required.Close()
		t.Fatal("required memory locking silently weakened")
	}
	if l.Resources().LiveHandles != 0 || l.Resources().ReservedHandles != 0 {
		t.Fatal("failed required-lock creation leaked resources")
	}
}
func TestRequiredNativeLockFailureInOwnedProcess(t *testing.T) {
	if !Available() {
		t.Skip("native lock qualification requires cgo")
	}
	helper := os.Args[0]
	if separate := os.Getenv("SDK10_NATIVE_LOCK_QUALIFIER"); separate != "" {
		// ASan deliberately makes mlock a successful no-op. Maintainer sanitizer
		// runs therefore use a separately hashed, normal build of this same test
		// as the owned kernel-policy child. No test assertion is weakened.
		if !filepath.IsAbs(separate) {
			t.Fatal("owned lock qualifier must be absolute")
		}
		helper = separate
	}
	command := exec.Command(helper, "-test.run=^TestRequiredNativeLockChild$", "-test.timeout=15s")
	command.Env = append(os.Environ(), "SDK10_NATIVE_MEMLOCK_CHILD=1")
	output, e := command.CombinedOutput()
	if e != nil {
		t.Fatalf("owned required-lock fixture failed: %v\n%s", e, output)
	}
}

type statusEngine struct {
	engine
	code   uint32
	called bool
}

func (e *statusEngine) execute(invocation) (nativeResult, error) {
	e.called = true
	return nativeResult{code: e.code}, nil
}
func TestNativeStatusTranslationAndMissingCapabilities(t *testing.T) {
	l := testLibrary(t)
	actual := l.state.backend
	defer func() { l.state.backend = actual }()
	for _, code := range []uint32{4001, 5004, 6009, 7002, 7003, 7004, 7005, 7006, 7008, 7009, 9007, 9008, 999999} {
		fixture := &statusEngine{engine: actual, code: code}
		l.state.backend = fixture
		_, e := l.RandomBytes(context.Background(), 32)
		expected := sdk.Code(code)
		if _, known := sdk.Lookup(expected); !known {
			expected = sdk.INTERNAL_ERROR
		}
		if !fixture.called || !errors.Is(e, expected) {
			t.Fatal("native failure lost registry information", code, e)
		}
	}
	fixture := &statusEngine{engine: actual}
	l.state.backend = fixture
	l.state.info.Capabilities &= ^OSRandom
	if _, e := l.RandomBytes(context.Background(), 32); !errors.Is(e, sdk.CAPABILITY_UNAVAILABLE) || fixture.called {
		t.Fatal("unadvertised capability entered C", e)
	}
}
func TestCancellationRetainsResourcesDuringActualNativePasswordWork(t *testing.T) {
	l := testLibrary(t)
	key, e := l.GenerateWalletKey(context.Background(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer key.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	var once sync.Once
	observed := &observingEngine{engine: l.state.backend, before: func(call invocation) {
		if call.op == op_mca_wallet_key_wrap {
			once.Do(func() { close(started) })
		}
	}}
	l.state.backend = observed
	done := make(chan error, 1)
	go func() { _, e := key.Wrap(ctx, []byte("owned cancelled password work"), custodyBinding(0)); done <- e }()
	select {
	case <-started:
		cancel()
	case <-time.After(3 * time.Second):
		t.Fatal("native password work never dispatched")
	}
	closed := make(chan error, 1)
	go func() { closed <- key.Close() }()
	e = <-done
	var typed *sdk.Error
	if !errors.As(e, &typed) || typed.Outcome() != m.Completed || !errors.Is(e, context.Canceled) {
		t.Fatal("cancelled dispatched native work overstated rollback", e)
	}
	if e = <-closed; e != nil {
		t.Fatal(e)
	}
	if observed.calls.Load() != 1 || l.Resources().LiveHandles != 0 {
		t.Fatal("native work or handle ownership escaped its lease")
	}
}
