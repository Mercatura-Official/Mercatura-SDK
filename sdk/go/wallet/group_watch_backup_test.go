// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func TestWatchOnlyGroupBackupRetainsOriginalProofAndNeverAcquiresPrivateCustody(t *testing.T) {
	_, watch, records, certificate, library := groupImportFixture(t)
	ctx := context.Background()
	trustGroupFixture(t, watch, certificate, library)
	original, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	groups, e := watch.ImportRecords(ctx, "watch-group-backup-source", original, GroupImportOptions{Certificate: &certificate, Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	if len(groups) != 2 {
		t.Fatal("incomplete watch import")
	}
	directory := t.TempDir()
	if e = os.Chmod(directory, 0700); e != nil {
		t.Fatal(e)
	}
	before := library.Resources().LiveHandles
	password := []byte("owned watch-group archive password")
	receipt, e := CreateWatchOnlyBackup(ctx, watch.database, library, filepath.Join(directory, "watch-group.backup"), password, BackupOptions{}, true)
	if e != nil || receipt.Category != "WATCH_ONLY" {
		t.Fatal(receipt, e)
	}
	if library.Resources().LiveHandles != before {
		t.Fatal("watch backup retained native private owner")
	}
	path, e := RestoreBackup(ctx, receipt.Path, filepath.Join(directory, "restored"), password, watch.database.state.identity.Network(), library, RestoreBackupOptions{}, true)
	if e != nil {
		t.Fatal(e)
	}
	database, e := OpenDatabase(ctx, filepath.Join(path, "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer database.Close()
	manager, e := NewGroupManager(database, GroupManagerOptions{Native: library})
	if e != nil {
		t.Fatal(e)
	}
	if manager.wallet != nil {
		t.Fatal("watch restoration acquired private owner")
	}
	page, e := manager.Page(ctx, GroupPageOptions{})
	if e != nil || len(page) != 2 {
		t.Fatal("watch group ownership lost", e)
	}
	e = database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT (SELECT count(*) FROM encrypted_vault),(SELECT count(*) FROM encrypted_imports)")
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != int64(0) || row[1] != int64(0) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		row, e = dbOne(tx, "SELECT records,certificate,authentication FROM wallet_group_proofs WHERE operation='watch-group-backup-source'")
		if e != nil {
			return e
		}
		if len(row) != 3 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		proof, ok := row[0].([]byte)
		if !ok || !bytes.Equal(proof, original) || row[2] != "MONITORING_CERTIFICATE" {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		cert, ok := row[1].([]byte)
		encoded, e := certificate.Encode()
		if e != nil {
			return e
		}
		if !ok || !bytes.Equal(cert, encoded) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	recovery, e := NewGroupRecovery(manager, GroupRecoveryOptions{})
	if e != nil {
		t.Fatal(e)
	}
	progress, e := recovery.Step(ctx)
	if e != nil || progress.Complete || progress.Phase != "GROUP_RECONCILIATION_REQUIRED" {
		t.Fatal("watch archive granted readiness", progress, e)
	}
	if library.Resources().LiveHandles != before {
		t.Fatal("watch restoration retained native private owner")
	}
}
