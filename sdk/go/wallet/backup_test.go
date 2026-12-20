// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func TestAuthenticatedBackupRestoresOpaqueCustodyLockedWithIndependentRecoveryHolds(t *testing.T) {
	library := walletNative(t)
	source := encryptedFixture(t, library, 0)
	ctx := context.Background()
	if e := source.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	manager, e := NewAddressManager(source.state.database, source)
	if e != nil {
		t.Fatal(e)
	}
	original, e := manager.Allocate(ctx, "original-issuance", DeriveOptions{})
	if e != nil {
		t.Fatal(e)
	}
	imported, e := source.ImportChildSeed(ctx, "imported-before-backup", bytes.Repeat([]byte{77}, 32), true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = manager.AllocateImported(ctx, "imported-address", imported); e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	destination := filepath.Join(dir, "authenticated.mca-backup")
	password := []byte("independent backup password")
	receipt, e := CreateBackup(ctx, source, destination, password, BackupOptions{}, true)
	if e != nil || receipt.Path != destination || receipt.Category != "FULL_ENCRYPTED_WALLET" || receipt.SnapshotBytes < 4096 {
		t.Fatal(receipt, e)
	}
	fresh, e := BackupFreshness(ctx, source.state.database)
	if e != nil || fresh != "CURRENT" {
		t.Fatal(fresh, e)
	}
	if _, e = CreateBackup(ctx, source, destination, password, BackupOptions{}, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("backup overwrite", e)
	}
	failed := filepath.Join(dir, "wrong-password")
	if _, e = RestoreBackup(ctx, destination, failed, []byte("wrong"), source.state.identity.Network(), library, RestoreBackupOptions{}, true); !errors.Is(e, sdk.RECOVERY_AUTHENTICATION_FAILED) {
		t.Fatal("wrong backup password", e)
	}
	if _, e = os.Lstat(failed); !os.IsNotExist(e) {
		t.Fatal("unauthenticated restore published directory", e)
	}
	restoredPath, e := RestoreBackup(ctx, destination, filepath.Join(dir, "restored"), password, source.state.identity.Network(), library, RestoreBackupOptions{}, true)
	if e != nil {
		t.Fatal(e)
	}
	restoredDB, e := OpenDatabase(ctx, filepath.Join(restoredPath, "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	restored, e := OpenEncrypted(ctx, restoredDB, library, EncryptedOptions{})
	if e != nil {
		restoredDB.Close()
		t.Fatal(e)
	}
	defer restored.Close()
	if !restored.state.identity.Equal(source.state.identity) {
		t.Fatal("restored identity changed")
	}
	if _, e = restored.Derive(ctx, "locked-restore", DeriveOptions{}); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("restore returned unlocked", e)
	}
	if e = restored.Unlock(ctx, password); e != nil {
		t.Fatal(e)
	}
	if _, e = restored.Derive(ctx, "unattested-restore", DeriveOptions{}); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("authentication established issuance readiness", e)
	}
	owners, e := restoredDB.AddressPage(ctx, 0, 10)
	if e != nil || len(owners) != 2 || owners[0].RecordID != original.RecordID {
		t.Fatal(owners, e)
	}
	fresh, e = BackupFreshness(ctx, restoredDB)
	if e != nil || fresh != "UNKNOWN" {
		t.Fatal("restored backup freshness inferred", fresh, e)
	}
	if e = restoredDB.atomic(ctx, false, func(tx *sqlite.Tx) error {
		state, e := recoveryState(tx)
		if e != nil {
			return e
		}
		if state["phase"] != "RECONCILIATION_REQUIRED" || state["freshness"] != "UNKNOWN" || state["issuance_evidence"] != nil || state["financial_evidence"] != nil {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if _, e = manager.Allocate(ctx, "issued-after-backup", DeriveOptions{}); e != nil {
		t.Fatal(e)
	}
	fresh, e = BackupFreshness(ctx, source.state.database)
	if e != nil || fresh != "STALE" {
		t.Fatal(fresh, e)
	}
}
func TestWatchOnlyBackupAuthenticationMutationAndNoPrivateOwnerRetention(t *testing.T) {
	library := walletNative(t)
	database, _, _ := stateFixture(t)
	identity, _ := database.Identity()
	ctx := context.Background()
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	source := filepath.Join(dir, "watch.backup")
	password := []byte("watch-only dedicated backup password")
	receipt, e := CreateWatchOnlyBackup(ctx, database, library, source, password, BackupOptions{}, true)
	if e != nil || receipt.Category != "WATCH_ONLY" {
		t.Fatal(receipt, e)
	}
	if library.Resources().LiveHandles != 0 {
		t.Fatal("watch backup retained ephemeral native key")
	}
	path, e := RestoreBackup(ctx, source, filepath.Join(dir, "watch-restored"), password, identity.Network(), library, RestoreBackupOptions{}, true)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := OpenDatabase(ctx, filepath.Join(path, "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close()
	if _, exists, e := restored.Vault(ctx); e != nil || exists {
		t.Fatal("watch backup acquired private custody", exists, e)
	}
	encoded, e := os.ReadFile(source)
	if e != nil {
		t.Fatal(e)
	}
	encoded[len(encoded)-1] ^= 1
	tampered := filepath.Join(dir, "tampered.backup")
	if e = os.WriteFile(tampered, encoded, 0600); e != nil {
		t.Fatal(e)
	}
	target := filepath.Join(dir, "rejected")
	if _, e = RestoreBackup(ctx, tampered, target, password, identity.Network(), library, RestoreBackupOptions{}, true); e == nil {
		t.Fatal("modified authenticated chunk accepted")
	}
	if _, e = os.Lstat(target); !os.IsNotExist(e) {
		t.Fatal("modified backup published", e)
	}
	link := filepath.Join(dir, "linked.backup")
	if e = os.Link(source, link); e != nil {
		t.Fatal(e)
	}
	if _, e = RestoreBackup(ctx, source, filepath.Join(dir, "hard-link-restore"), password, identity.Network(), library, RestoreBackupOptions{}, true); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal("hard-linked source", e)
	}
}
