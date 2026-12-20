// SPDX-License-Identifier: MIT
package native

import (
	"context"
	"errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/custodyguard"
	"sync"
	"testing"
	"time"
)

func TestChainedCustodyGuardRejectsRevokedQueuedNativeSigning(t *testing.T) {
	l := testLibrary(t, Config{Concurrency: 1, Queued: 4})
	secret, public, e := l.KeypairFromSeed(context.Background(), publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer secret.Close()
	defer public.Close()
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	observed := &observingEngine{engine: l.state.backend, before: func(call invocation) {
		if call.op == op_mca_random_bytes {
			close(started)
			<-release
		}
	}}
	l.state.backend = observed
	first := make(chan error, 1)
	go func() { _, e := l.RandomBytes(context.Background(), 1); first <- e }()
	<-started
	outer, inner := custodyguard.New(time.Time{}), custodyguard.New(time.Time{})
	ctx := custodyguard.WithContext(custodyguard.WithContext(context.Background(), outer), inner)
	type outcome struct {
		signature []byte
		err       error
	}
	second := make(chan outcome, 1)
	go func() {
		signature, e := secret.Sign(ctx, []byte("queued owned signature"), nil)
		second <- outcome{signature, e}
	}()
	boundedWait(t, func() bool { return l.Resources().ActiveOrQueued == 2 })
	outer.Revoke()
	once.Do(func() { close(release) })
	if e = <-first; e != nil {
		t.Fatal(e)
	}
	result := <-second
	var typed *sdk.Error
	if len(result.signature) != 0 || !errors.Is(result.err, sdk.WALLET_LOCKED) || !errors.As(result.err, &typed) || typed.Outcome() != m.NotSubmitted || observed.calls.Load() != 1 {
		t.Fatal("revoked parent authority dispatched queued signing", result.err)
	}
}
func TestCompletedNativeSignatureRetainedAfterLocalCustodyRevocation(t *testing.T) {
	l := testLibrary(t)
	secret, public, e := l.KeypairFromSeed(context.Background(), publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer secret.Close()
	defer public.Close()
	completed, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	l.state.backend = &observingEngine{engine: l.state.backend, after: func(call invocation, result nativeResult) {
		if call.op == op_mca_mldsa65_sign && result.code == 0 {
			close(completed)
			<-release
		}
	}}
	guard := custodyguard.New(time.Time{})
	ctx := custodyguard.WithContext(context.Background(), guard)
	type outcome struct {
		signature []byte
		err       error
	}
	done := make(chan outcome, 1)
	message := []byte("actual completed owned native signature")
	go func() { signature, e := secret.Sign(ctx, message, nil); done <- outcome{signature, e} }()
	<-completed
	guard.Revoke()
	once.Do(func() { close(release) })
	result := <-done
	var typed *sdk.Error
	if len(result.signature) != SignatureBytes || !errors.Is(result.err, sdk.WALLET_LOCKED) || !errors.As(result.err, &typed) || typed.Outcome() != m.Completed {
		t.Fatal("completed signature lost after local lock", result.err)
	}
	valid, e := public.Verify(context.Background(), message, result.signature, nil)
	if e != nil || !valid {
		t.Fatal("retained completed signature failed public verification", e)
	}
	guard.Drain()
}
func TestOpaqueMasterOwnerObservationRejectsAliasesFromOtherLibraries(t *testing.T) {
	l := testLibrary(t)
	other := testLibrary(t)
	seed, e := l.ImportMasterSeed(context.Background(), publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if !l.OwnsMasterSeed(seed) || other.OwnsMasterSeed(seed) {
		t.Fatal("opaque seed ownership crossed library boundary")
	}
	seed.Close()
	if l.OwnsMasterSeed(seed) {
		t.Fatal("closed seed retained authority")
	}
	var zero Library
	if zero.OwnsMasterSeed(seed) || l.OwnsMasterSeed(nil) {
		t.Fatal("zero owner fabricated authority")
	}
}
