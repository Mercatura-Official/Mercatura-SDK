// SPDX-License-Identifier: MIT
package native

import (
	"bytes"
	"context"
	"errors"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func stringSize(n int) string { return strconv.Itoa(n) }

type observingEngine struct {
	engine
	after  func(invocation, nativeResult)
	before func(invocation)
	calls  atomic.Int32
}

func (e *observingEngine) execute(call invocation) (nativeResult, error) {
	e.calls.Add(1)
	if e.before != nil {
		e.before(call)
	}
	result, err := e.engine.execute(call)
	if e.after != nil {
		e.after(call, result)
	}
	return result, err
}
func boundedWait(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("owned native concurrency boundary not reached")
		}
		time.Sleep(time.Millisecond)
	}
}
func TestDispatchedSignatureSurvivesCancellationAndLibraryClose(t *testing.T) {
	for _, cancelCaller := range []bool{false, true} {
		label := "close"
		if cancelCaller {
			label = "cancel_and_close"
		}
		t.Run(label, func(t *testing.T) {
			l := testLibrary(t)
			ctx := context.Background()
			secret, public, e := l.KeypairFromSeed(ctx, publicSeed(), SecretOptions{})
			if e != nil {
				t.Fatal(e)
			}
			publicBytes, e := public.Export(ctx)
			if e != nil {
				t.Fatal(e)
			}
			completed, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			t.Cleanup(func() { once.Do(func() { close(release) }) })
			observed := &observingEngine{engine: l.state.backend, after: func(call invocation, result nativeResult) {
				if call.op == op_mca_mldsa65_sign && result.code == 0 {
					close(completed)
					<-release
				}
			}}
			l.state.backend = observed
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			type outcome struct {
				signature []byte
				err       error
			}
			done := make(chan outcome, 1)
			go func() {
				signature, e := secret.Sign(ctx, []byte("already completed owned signature"), []byte("Mercatura/PQAuth/v1"))
				done <- outcome{signature, e}
			}()
			select {
			case <-completed:
			case <-time.After(3 * time.Second):
				t.Fatal("real native signature did not complete")
			}
			if cancelCaller {
				cancel()
			}
			closed := make(chan error, 1)
			go func() { closed <- l.Close() }()
			boundedWait(t, l.Closed)
			select {
			case <-closed:
				t.Fatal("native library unloaded while dispatched result still active")
			case <-time.After(10 * time.Millisecond):
			}
			if value, e := secret.Sign(context.Background(), []byte("must not sign"), nil); e == nil || len(value) != 0 {
				t.Fatal("closing library retained subsequent signing authority", e)
			}
			once.Do(func() { close(release) })
			result := <-done
			if len(result.signature) != SignatureBytes || result.err == nil {
				t.Fatal("completed signature discarded", result.err)
			}
			var structured *sdk.Error
			if !errors.As(result.err, &structured) || structured.Outcome() != m.Completed {
				t.Fatal("native completion mislabeled", result.err)
			}
			if e := <-closed; e != nil {
				t.Fatal(e)
			}
			if state := l.Resources(); state.LiveHandles != 0 || state.ReservedHandles != 0 {
				t.Fatal("native resources survived owner Close", state)
			}
			verifier := testLibrary(t)
			key, e := verifier.ImportPublicKey(context.Background(), publicBytes)
			if e != nil {
				t.Fatal(e)
			}
			defer key.Close()
			valid, e := key.Verify(context.Background(), []byte("already completed owned signature"), result.signature, []byte("Mercatura/PQAuth/v1"))
			if e != nil || !valid {
				t.Fatal("retained completed signature no longer verifies", e)
			}
		})
	}
}
func TestKeyCloseRevokesQueuedAuthorityAfterExistingSignature(t *testing.T) {
	l := testLibrary(t)
	secret, public, e := l.KeypairFromSeed(context.Background(), publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer public.Close()
	completed, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	observed := &observingEngine{engine: l.state.backend, after: func(call invocation, result nativeResult) {
		if call.op == op_mca_mldsa65_sign && result.code == 0 {
			close(completed)
			<-release
		}
	}}
	l.state.backend = observed
	first := make(chan []byte, 1)
	firstError := make(chan error, 1)
	go func() {
		signature, e := secret.Sign(context.Background(), []byte("original"), nil)
		first <- signature
		firstError <- e
	}()
	select {
	case <-completed:
	case <-time.After(3 * time.Second):
		t.Fatal("original native work not completed")
	}
	closed := make(chan error, 1)
	go func() { closed <- secret.Close() }()
	boundedWait(t, func() bool {
		if secret.resource().mu.TryRLock() {
			secret.resource().mu.RUnlock()
			return false
		}
		return true
	})
	next := make(chan error, 1)
	go func() { _, e := secret.Sign(context.Background(), []byte("subsequent"), nil); next <- e }()
	select {
	case <-closed:
		t.Fatal("key destroyed while native work retained its lease")
	case <-time.After(10 * time.Millisecond):
	}
	once.Do(func() { close(release) })
	signature := <-first
	if e := <-firstError; e != nil || len(signature) != SignatureBytes {
		t.Fatal("existing completed signing evidence lost", e)
	}
	if e := <-closed; e != nil {
		t.Fatal(e)
	}
	if e := <-next; e == nil {
		t.Fatal("closed key authorized queued private work")
	}
	if observed.calls.Load() != 1 {
		t.Fatal("revoked private operation reached C")
	}
	if valid, e := public.Verify(context.Background(), []byte("original"), signature, nil); e != nil || !valid {
		t.Fatal("original native evidence", e)
	}
}
func TestNativeBoundedAdmissionAndContextBeforeDispatch(t *testing.T) {
	l := testLibrary(t, Config{Concurrency: 1, Queued: 1, MaximumInputBytes: 64})
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	observed := &observingEngine{engine: l.state.backend, before: func(invocation) { close(started); <-release }}
	l.state.backend = observed
	first := make(chan error, 1)
	go func() { _, e := l.SHA256(context.Background(), []byte("first")); first <- e }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("bounded worker not dispatched")
	}
	ctx, cancel := context.WithCancel(context.Background())
	second := make(chan error, 1)
	go func() { _, e := l.SHA256(ctx, []byte("queued")); second <- e }()
	boundedWait(t, func() bool { return l.Resources().ActiveOrQueued == 2 })
	if _, e := l.SHA256(context.Background(), []byte("excess")); !errors.Is(e, sdk.QUEUE_LIMIT_EXCEEDED) {
		t.Fatal("queue bound", e)
	}
	cancel()
	e := <-second
	var typed *sdk.Error
	if !errors.As(e, &typed) || typed.Outcome() != m.NotSubmitted {
		t.Fatal("queued cancellation became dispatched", e)
	}
	if _, e := l.SHA256(context.Background(), bytes.Repeat([]byte{1}, 65)); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("native input bound", e)
	}
	once.Do(func() { close(release) })
	if e := <-first; e != nil {
		t.Fatal(e)
	}
	if observed.calls.Load() != 1 {
		t.Fatal("unadmitted cryptographic work reached C")
	}
}
func TestConcurrentIndependentNativeOperations(t *testing.T) {
	l := testLibrary(t)
	ctx := context.Background()
	secret, public, e := l.KeypairFromSeed(ctx, publicSeed(), SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer secret.Close()
	defer public.Close()
	var group sync.WaitGroup
	results := make(chan error, 32)
	for i := 0; i < 32; i++ {
		group.Go(func() {
			signature, e := secret.Sign(ctx, []byte("shared immutable native key"), nil)
			if e == nil {
				valid, verifyError := public.Verify(ctx, []byte("shared immutable native key"), signature, nil)
				if verifyError != nil {
					e = verifyError
				} else if !valid {
					e = sdk.INVALID_SIGNATURE
				}
			}
			results <- e
		})
	}
	group.Wait()
	close(results)
	for e := range results {
		if e != nil {
			t.Fatal("concurrent native operation", e)
		}
	}
}
