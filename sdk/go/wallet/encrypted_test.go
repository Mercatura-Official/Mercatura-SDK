// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func walletNative(t *testing.T) *native.Library {
	t.Helper()
	if !native.Available() {
		t.Skip("real native wallet qualification requires cgo")
	}
	path := os.Getenv("SDK10_WALLET_NATIVE_LIBRARY")
	if path == "" {
		path = filepath.Join("..", "..", "..", "build", "sdk7-native-install", "lib", "libmercatura.so")
	}
	absolute, e := filepath.Abs(path)
	if e != nil {
		t.Fatal(e)
	}
	library, e := native.Open(context.Background(), native.Config{Path: absolute})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		library.Close()
		if library.Resources().LiveHandles != 0 {
			t.Error("native wallet resources retained")
		}
	})
	return library
}
func encryptedFixture(t *testing.T, library *native.Library, timeout time.Duration) *Encrypted {
	t.Helper()
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		t.Fatal(e)
	}
	wallet, e := CreateEncrypted(context.Background(), filepath.Join(dir, "wallet.sqlite"), profile, []byte("owned synthetic password"), library, Private, EncryptedOptions{AutomaticLock: &timeout})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { wallet.Close() })
	return wallet
}
func TestIndependentEncryptedCustodyIssuanceAndLockedReopen(t *testing.T) {
	library := walletNative(t)
	wallet := encryptedFixture(t, library, 0)
	ctx := context.Background()
	if library.Resources().LiveHandles != 0 {
		t.Fatal("created wallet returned unlocked private material")
	}
	if _, e := wallet.Derive(ctx, "locked", DeriveOptions{}); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("locked derivation", e)
	}
	if e := wallet.Unlock(ctx, []byte("wrong owned password")); !errors.Is(e, sdk.RECOVERY_AUTHENTICATION_FAILED) {
		t.Fatal("incorrect password accepted", e)
	}
	if e := wallet.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	database, _ := wallet.Database()
	manager, e := NewAddressManager(database, wallet)
	if e != nil {
		t.Fatal(e)
	}
	first, e := manager.Allocate(ctx, "receiving-one", DeriveOptions{})
	if e != nil {
		t.Fatal(e)
	}
	again, e := manager.Allocate(ctx, "receiving-one", DeriveOptions{})
	if e != nil || first.Sequence != again.Sequence || first.RecordID != again.RecordID {
		t.Fatal("permanent issuance identity changed", e)
	}
	record, found, e := database.KeyRecord(ctx, "receiving-one")
	if e != nil || !found || record.Index != 0 {
		t.Fatal("first deterministic coordinate", e)
	}
	key, e := wallet.ImportChildSeed(ctx, "import-owned-public-fixture", bytes.Repeat([]byte{0x42}, 32), true)
	if e != nil {
		t.Fatal(e)
	}
	imported, e := manager.AllocateImported(ctx, "import-address", key)
	if e != nil || imported.Origin != Imported {
		t.Fatal("encrypted imported key address", e)
	}
	session, _ := wallet.Session()
	readiness, e := session.Readiness(ctx)
	if e != nil || !readiness.CanDerive || readiness.CanSignTransaction || readiness.FinancialReady || readiness.CanBroadcast {
		t.Fatal("custody inferred financial readiness", e)
	}
	identity, _ := wallet.Identity()
	path := database.state.db.Path()
	if e = wallet.Close(); e != nil {
		t.Fatal(e)
	}
	opened, e := OpenDatabase(ctx, path, StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	reopened, e := OpenEncrypted(ctx, opened, library, EncryptedOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	if _, e = reopened.Derive(ctx, "reopen-locked", DeriveOptions{}); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("reopened custody unlocked", e)
	}
	actual, _ := reopened.Identity()
	if !actual.Equal(identity) {
		t.Fatal("reopen identity changed")
	}
	if e = reopened.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	restored, found, e := opened.KeyRecord(ctx, key.OperationID)
	if e != nil || !found || !sameKey(key, restored) {
		t.Fatal("imported custody lost on reopen", e)
	}
}
func TestPasswordGenerationRevokesOtherIndependentWalletHandle(t *testing.T) {
	library := walletNative(t)
	wallet := encryptedFixture(t, library, 0)
	ctx := context.Background()
	db, _ := wallet.Database()
	otherDB, e := OpenDatabase(ctx, db.state.db.Path(), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	other, e := OpenEncrypted(ctx, otherDB, library, EncryptedOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	for _, w := range []*Encrypted{wallet, other} {
		if e = w.Unlock(ctx, []byte("owned synthetic password")); e != nil {
			t.Fatal(e)
		}
	}
	if e = wallet.ChangePassword(ctx, []byte("owned synthetic password"), []byte("owned changed password"), false); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("password change lacked explicit authorization", e)
	}
	if e = wallet.ChangePassword(ctx, []byte("owned synthetic password"), []byte("owned changed password"), true); e != nil {
		t.Fatal(e)
	}
	if _, e = other.Derive(ctx, "stale-handle", DeriveOptions{}); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("stale durable custody generation authorized", e)
	}
	if e = wallet.Unlock(ctx, []byte("owned synthetic password")); !errors.Is(e, sdk.RECOVERY_AUTHENTICATION_FAILED) {
		t.Fatal("old live password retained", e)
	}
	if e = wallet.Unlock(ctx, []byte("owned changed password")); e != nil {
		t.Fatal(e)
	}
	if _, e = wallet.Derive(ctx, "current-generation", DeriveOptions{}); e != nil {
		t.Fatal(e)
	}
}
func TestAutomaticLockRevokesAndReleasesActualNativeCustody(t *testing.T) {
	library := walletNative(t)
	wallet := encryptedFixture(t, library, 20*time.Millisecond)
	if e := wallet.Unlock(context.Background(), []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(time.Second)
	for library.Resources().LiveHandles != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if _, e := wallet.Derive(context.Background(), "after-expiry", DeriveOptions{}); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("automatic lock did not revoke", e)
	}
	if e := wallet.Close(); e != nil {
		t.Fatal(e)
	}
	if library.Resources().LiveHandles != 0 {
		t.Fatal("automatic-lock callback retained native resources")
	}
}
func TestConcurrentLockCannotPublishAnInFlightNativeUnlock(t *testing.T) {
	library := walletNative(t)
	wallet := encryptedFixture(t, library, 0)
	done := make(chan error, 1)
	go func() { done <- wallet.Unlock(context.Background(), []byte("owned synthetic password")) }()
	deadline := time.Now().Add(3 * time.Second)
	for library.Resources().ActiveOrQueued == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if library.Resources().ActiveOrQueued == 0 {
		t.Fatal("owned native password work never started")
	}
	if e := wallet.Lock(); e != nil {
		t.Fatal(e)
	}
	if e := <-done; e == nil {
		t.Fatal("revoked native unlock published private authority")
	}
	if _, e := wallet.Derive(context.Background(), "after-lock", DeriveOptions{}); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("concurrent lock lost revocation", e)
	}
	if library.Resources().LiveHandles != 0 {
		t.Fatal("revoked unlock leaked opaque material")
	}
}
func TestWatchOnlySessionRejectsPrivateNativeOwnerRetention(t *testing.T) {
	library := walletNative(t)
	profile, _ := network.New(network.Regtest, network.Options{})
	identity, _ := NewIdentity("40000000-0000-4000-8000-000000000008", WatchOnly, profile, "")
	if session, e := OpenSession(context.Background(), identity, SessionOptions{Library: library}); e == nil {
		session.Close()
		t.Fatal("watch-only session retained native private owner")
	}
	session, e := OpenSession(context.Background(), identity, SessionOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer session.Close()
	if session.state.library != nil || session.state.master != nil {
		t.Fatal("watch-only session retained private handles")
	}
}
func TestDatabaseClosePreservesAcceptedCompletedEvidenceLease(t *testing.T) {
	d := databaseFixture(t, WatchOnly)
	ctx, cancel := context.WithCancel(context.Background())
	leased, release, e := d.leaseContext(ctx)
	if e != nil {
		t.Fatal(e)
	}
	closed := make(chan error, 1)
	go func() { closed <- d.Close() }()
	deadline := time.Now().Add(time.Second)
	for !d.Closed() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !d.Closed() {
		t.Fatal("database close did not revoke new leases")
	}
	if _, e = d.KeyPage(context.Background(), 0, 1); !errors.Is(e, sdk.WALLET_NOT_LOADED) {
		t.Fatal("closing database accepted new work", e)
	}
	cancel()
	cleanup, stop := context.WithTimeout(context.WithoutCancel(leased), time.Second)
	defer stop()
	e = d.atomic(cleanup, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("INSERT INTO wallet_audit(operation_sequence,kind,data) VALUES(NULL,'COMPLETED_NATIVE_EVIDENCE',?)", []byte("owned completed signing evidence"))
		return e
	})
	if e != nil {
		t.Fatal("close/cancellation discarded completed evidence", e)
	}
	path := d.state.db.Path()
	release()
	if e = <-closed; e != nil {
		t.Fatal(e)
	}
	reopened, e := OpenDatabase(context.Background(), path, StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	e = reopened.atomic(context.Background(), false, func(tx *sqlite.Tx) error {
		p, e := tx.Query("SELECT data FROM wallet_audit WHERE kind='COMPLETED_NATIVE_EVIDENCE'", 1)
		if e != nil {
			return e
		}
		if len(p.Rows) != 1 || !bytes.Equal(p.Rows[0][0].([]byte), []byte("owned completed signing evidence")) {
			t.Fatal("completed evidence missing after restart")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}
