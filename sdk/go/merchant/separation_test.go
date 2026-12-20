// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"strings"
	"testing"
	"time"
)

func allocationForSeparation(t *testing.T, s *Store) (AllocationReservation, error) {
	t.Helper()
	binding, e := NewWalletBinding("receive", s.identity.Network(), PrivateWallet, "owned-public-receive", []string{"monitor", "issue"})
	if e != nil {
		return AllocationReservation{}, e
	}
	if e = s.BindWallet(context.Background(), "merchant-a", binding, true); e != nil {
		return AllocationReservation{}, e
	}
	return s.ReserveAllocation(context.Background(), "merchant-a", AllocationRequest{InvoiceID: "permanent", OrderReference: "permanent", WalletID: "receive", Authorize: true})
}
func TestMerchantInternalDestinationExclusionInBothAssignmentOrders(t *testing.T) {
	for _, merchantFirst := range []bool{false, true} {
		name := "internal-first"
		if merchantFirst {
			name = "merchant-first"
		}
		t.Run(name, func(t *testing.T) {
			s, _ := fixture(t, exchange.StoragePolicy{})
			_ = newFinancialFixture(t, s)
			ctx := context.Background()
			reservation, e := allocationForSeparation(t, s)
			if e != nil {
				t.Fatal(e)
			}
			anchor := testAddress(t, s.identity.Network(), 231)
			if merchantFirst {
				if _, e = s.CompleteAllocation(ctx, "merchant-a", "permanent", reservation.Token(), anchor, map[string]any{"original": "owned"}); e != nil {
					t.Fatal(e)
				}
				if e = s.owner.ProtectInternalDestination(ctx, s.instance, "finance", anchor); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
					t.Fatal("merchant invoice became internal destination", e)
				}
			} else {
				if e = s.owner.ProtectInternalDestination(ctx, s.instance, "finance", anchor); e != nil {
					t.Fatal(e)
				}
				if _, e = s.CompleteAllocation(ctx, "merchant-a", "permanent", reservation.Token(), anchor, map[string]any{"original": "owned"}); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
					t.Fatal("internal target became customer invoice", e)
				}
				saved, found, e := s.Allocation(ctx, "merchant-a", "permanent")
				if e != nil || !found || saved.state != "CLAIMED" {
					t.Fatal("lost uncertain permanent intent", e)
				}
			}
		})
	}
}
func TestMerchantCustodyDestinationExclusionInBothAssignmentOrders(t *testing.T) {
	for _, merchantFirst := range []bool{false, true} {
		name := "custody-first"
		if merchantFirst {
			name = "merchant-first"
		}
		t.Run(name, func(t *testing.T) {
			s, _ := fixture(t, exchange.StoragePolicy{})
			ctx := context.Background()
			reservation, e := allocationForSeparation(t, s)
			if e != nil {
				t.Fatal(e)
			}
			anchor := testAddress(t, s.identity.Network(), 232)
			manifest, e := exchange.NewOfflineCustodyManifest(exchange.OfflineManifestOptions{CustodyID: "synthetic-public-pin", OwnerAnchor: anchor, Addresses: []addresses.Address{anchor}, BackupSHA256: strings.Repeat("1", 64), RecoveryTestID: "synthetic-unit-evidence", SnapshotTip: strings.Repeat("2", 64), SnapshotHeight: 1})
			if e != nil {
				t.Fatal(e)
			}
			verifier, e := exchange.NewConfiguredOfflineVerifier(manifest.Digest(), "synthetic-unit-operator", "synthetic-unit-evidence", true)
			if e != nil {
				t.Fatal(e)
			}
			if merchantFirst {
				if _, e = s.CompleteAllocation(ctx, "merchant-a", "permanent", reservation.Token(), anchor, map[string]any{"original": "owned"}); e != nil {
					t.Fatal(e)
				}
				if e = s.owner.BindCustodyProfile(ctx, s.instance, manifest, verifier); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
					t.Fatal("receiving identity became cold custody", e)
				}
			} else {
				if e = s.owner.BindCustodyProfile(ctx, s.instance, manifest, verifier); e != nil {
					t.Fatal(e)
				}
				if _, e = s.CompleteAllocation(ctx, "merchant-a", "permanent", reservation.Token(), anchor, map[string]any{"original": "owned"}); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
					t.Fatal("cold custody became customer invoice", e)
				}
			}
		})
	}
}
func TestMerchantCoreAcknowledgementDoesNotReenterStoreLifecycleDuringClose(t *testing.T) {
	s, owner := fixture(t, exchange.StoragePolicy{})
	ctx := context.Background()
	if e := owner.SubscribeAccounting(ctx, s.instance, "owned-consumer"); e != nil {
		t.Fatal(e)
	}
	source := &CoreReceiptSource{store: s, consumer: "owned-consumer"}
	closed := make(chan error, 1)
	done := make(chan error, 1)
	go func() {
		done <- s.atomic(ctx, true, func(tx *sqlite.Tx) error {
			started := make(chan struct{})
			go func() { close(started); closed <- owner.Close() }()
			<-started
			time.Sleep(10 * time.Millisecond)
			if e := source.acknowledge(tx, receiptEvent{sequence: 1, proof: "absent-original"}); e == nil {
				return invalid()
			}
			return nil
		})
	}()
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("acknowledgement deadlocked behind pending Close")
	}
	select {
	case e := <-closed:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Close did not drain")
	}
}
