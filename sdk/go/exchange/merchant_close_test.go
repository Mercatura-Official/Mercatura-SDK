// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"runtime"
	"testing"
	"time"
)

func TestMerchantBorrowedWithdrawalReadDrainsConcurrentCloseWithoutReentrantLock(t *testing.T) {
	s, identity := storeFixture(t)
	ctx := context.Background()
	closed := make(chan error, 1)
	e := s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		go func() { closed <- s.Close() }()
		deadline := time.Now().Add(3 * time.Second)
		for {
			succeeded := s.state.mu.TryRLock()
			if !succeeded {
				break
			}
			s.state.mu.RUnlock()
			if time.Now().After(deadline) {
				t.Fatal("Close did not acquire pending writer ownership")
			}
			runtime.Gosched()
		}
		_, found, e := s.MerchantWithdrawal(merchantaccess.Controller(), tx, identity.InstanceID(), "absent-original")
		if e != nil {
			return e
		}
		if found {
			t.Fatal("invented original")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	select {
	case e := <-closed:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("borrowed transaction failed to drain Close")
	}
	if !s.Closed() {
		t.Fatal("parent remained open")
	}
}
