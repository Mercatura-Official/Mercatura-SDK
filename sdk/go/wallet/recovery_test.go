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
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

func openRestoredOffline(t *testing.T, path string, library *native.Library, password []byte) *Encrypted {
	t.Helper()
	database, e := OpenDatabase(context.Background(), filepath.Join(path, "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	wallet, e := OpenEncrypted(context.Background(), database, library, EncryptedOptions{})
	if e != nil {
		database.Close()
		t.Fatal(e)
	}
	t.Cleanup(func() { wallet.Close() })
	if e = wallet.Unlock(context.Background(), password); e != nil {
		t.Fatal(e)
	}
	return wallet
}
func TestPortableSeedRecoveryRequiresIndependentEvidenceAndExplicitOfflineReadiness(t *testing.T) {
	library := walletNative(t)
	source, original, _ := offlineFixture(t, library)
	ctx := context.Background()
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	record := filepath.Join(dir, "owned.pqseed")
	if _, e := ExportSeedRecord(ctx, source, record, 0, false); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal(e)
	}
	if _, e := ExportSeedRecord(ctx, source, record, 0, true); e != nil {
		t.Fatal(e)
	}
	stat, e := os.Stat(record)
	if e != nil || stat.Size() != 144 {
		t.Fatal(stat, e)
	}
	password := []byte("restored opaque offline seed password")
	restoredPath, e := RestorePortable(ctx, record, filepath.Join(dir, "restored"), password, source.state.identity.Network(), library, RestorePortableOptions{Format: native.PortableSeed, Kind: OfflineSigner}, true)
	if e != nil {
		t.Fatal(e)
	}
	restored := openRestoredOffline(t, restoredPath, library, password)
	recovery, e := NewRecovery(restored.state.database, RecoveryOptions{Wallet: restored})
	if e != nil {
		t.Fatal(e)
	}
	progress, e := recovery.Step(ctx)
	if e != nil || progress.Phase != "RECONCILIATION_REQUIRED" || progress.Complete {
		t.Fatal(progress, e)
	}
	if _, e = restored.Derive(ctx, "blocked-unattested", DeriveOptions{}); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal(e)
	}
	proof := shaHex([]byte("independently retained complete original account0 receiving1/change0 highwaters"))
	financial := shaHex([]byte("independently verified no missing financial operation evidence"))
	if e = recovery.AttestIssuance(ctx, []IssuanceRange{{Account: 0, Receiving: 0, Change: 0}}, proof, true); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
		t.Fatal("counter decrease", e)
	}
	if e = recovery.AttestIssuance(ctx, []IssuanceRange{{Account: 0, Receiving: 1, Change: 0}}, proof, true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestFinancialReconciliation(ctx, financial, false, true); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal(e)
	}
	if e = recovery.AttestFinancialReconciliation(ctx, financial, true, true); e != nil {
		t.Fatal(e)
	}
	reached := false
	for i := 0; i < 25; i++ {
		progress, e = recovery.Step(ctx)
		if e != nil {
			t.Fatalf("recovery step%d: %v", i, e)
		}
		if progress.Complete {
			t.Fatal("offline recovery claimed chain completeness")
		}
		if progress.Phase == "SCANNING_REQUIRED" {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("offline custody verification did not reach separate scan boundary")
	}
	owners, e := restored.state.database.AddressPage(ctx, 0, 10)
	if e != nil || len(owners) != 1 || owners[0].Address != original.Address {
		t.Fatal("deterministic original ownership recovery", owners, e)
	}
	progress, e = recovery.AuthorizeOfflineCustody(ctx, shaHex([]byte("separate explicit local-only custody reconciliation")), true)
	if e != nil || progress.Complete || progress.Phase != "OFFLINE_CUSTODY_READY" {
		t.Fatal(progress, e)
	}
	next, e := restored.Derive(ctx, "post-attestation-next-key", DeriveOptions{})
	if e != nil || next.Index != 1 {
		t.Fatal(next, e)
	}
	e = restored.state.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		held, e := recoveryHeld(tx)
		if e != nil {
			return e
		}
		if !held {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil
	})
	if e != nil {
		t.Fatal("local custody readiness cleared chain recovery hold", e)
	}
}
func TestPortablePrivateChildRoundTripAndCounterExhaustionNeverTruncates(t *testing.T) {
	library := walletNative(t)
	source := encryptedFixture(t, library, 0)
	ctx := context.Background()
	if e := source.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	key, e := source.ImportChildSeed(ctx, "imported-portable-child", bytes.Repeat([]byte{0x38}, 32), true)
	if e != nil {
		t.Fatal(e)
	}
	manager, _ := NewAddressManager(source.state.database, source)
	address, e := manager.AllocateImported(ctx, "child-owned-address", key)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	record := filepath.Join(dir, "owned.pqkey")
	if _, e = ExportPrivateRecord(ctx, source, key, record, true); e != nil {
		t.Fatal(e)
	}
	stat, e := os.Stat(record)
	if e != nil || stat.Size() != 160 {
		t.Fatal(stat, e)
	}
	password := []byte("restored imported child password")
	path, e := RestorePortable(ctx, record, filepath.Join(dir, "imported-restored"), password, source.state.identity.Network(), library, RestorePortableOptions{Format: native.PortableKey, Kind: OfflineSigner}, true)
	if e != nil {
		t.Fatal(e)
	}
	restored := openRestoredOffline(t, path, library, password)
	keys, e := restored.state.database.KeyPage(ctx, 0, 10)
	if e != nil || len(keys) != 1 || keys[0].Origin != Imported || !bytes.Equal(keys[0].PublicKey, key.PublicKey) {
		t.Fatal(keys, e)
	}
	owners, e := restored.state.database.AddressPage(ctx, 0, 10)
	if e != nil || len(owners) != 1 || owners[0].Address != address.Address {
		t.Fatal(owners, e)
	}
	if e = source.state.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("INSERT INTO key_counters VALUES(0,0,4294967296)")
		return e
	}); e != nil {
		t.Fatal(e)
	}
	target := filepath.Join(dir, "cannot-truncate.pqseed")
	if _, e = ExportSeedRecord(ctx, source, target, 0, true); !errors.Is(e, sdk.RECOVERY_RANGE_EXCEEDED) {
		t.Fatal("exhausted highwater truncated", e)
	}
	if _, e = os.Lstat(target); !os.IsNotExist(e) {
		t.Fatal("exhausted counter record was published", e)
	}
}
func TestHistoricalRecoveryCompletenessIsIndependentFromAuthenticationAndBalances(t *testing.T) {
	database, _, provider, _, _ := syncFixture(t)
	ctx := context.Background()
	syncToCompletion(t, database, provider, 2, 50)
	if e := initializeRecovery(ctx, database, "WATCH_ONLY", map[string]any{"source": "owned authenticated recovery fixture"}); e != nil {
		t.Fatal(e)
	}
	recovery, e := NewRecovery(database, RecoveryOptions{Provider: provider, SyncPolicy: SyncPolicy{EventsPerStep: 1}})
	if e != nil {
		t.Fatal(e)
	}
	balance, e := recovery.monitor.Balances(ctx)
	if e != nil || balance.CompleteAtAnchor || balance.Available != nil {
		t.Fatal(balance, e)
	}
	proof := shaHex([]byte("independent complete receiving identity history"))
	if e = recovery.AttestIssuance(ctx, nil, proof, true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestFinancialReconciliation(ctx, shaHex([]byte("independent complete operation inventory")), true, true); e != nil {
		t.Fatal(e)
	}
	complete := false
	for i := 0; i < 100; i++ {
		progress, e := recovery.Step(ctx)
		if e != nil {
			t.Fatalf("historical recovery step%d: %v", i, e)
		}
		if progress.Complete {
			complete = true
			break
		}
	}
	if !complete {
		t.Fatal("historical recovery did not complete")
	}
	balance, e = recovery.monitor.Balances(ctx)
	if e != nil || !balance.CompleteAtAnchor || balance.Available == nil || balance.Available.String() != "123" {
		t.Fatal(balance, e)
	}
}
func TestExternalRecoveryAttestationCannotOverrideKnownMissingSigningEvidence(t *testing.T) {
	database, store, provider, _, _ := syncFixture(t)
	ctx := context.Background()
	syncToCompletion(t, database, provider, 2, 50)
	op, e := store.RecordOperation(ctx, "known-missing-signature", "PAYMENT", map[string]any{"explicit": "owned incomplete signing evidence"})
	if e != nil {
		t.Fatal(e)
	}
	if e = database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE wallet_operations SET state='EXTERNAL_SIGNING',version=version+1 WHERE sequence=?", op.Sequence)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if e = initializeRecovery(ctx, database, "WATCH_ONLY", map[string]any{}); e != nil {
		t.Fatal(e)
	}
	recovery, e := NewRecovery(database, RecoveryOptions{Provider: provider})
	if e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestIssuance(ctx, nil, shaHex([]byte("complete issuance")), true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestFinancialReconciliation(ctx, shaHex([]byte("caller assertion cannot erase known missing evidence")), true, true); e != nil {
		t.Fatal(e)
	}
	blocked := false
	for i := 0; i < 100; i++ {
		progress, e := recovery.Step(ctx)
		if e != nil {
			if !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
				t.Fatal(e)
			}
			blocked = true
			break
		}
		if progress.Complete {
			t.Fatal("external assertion overrode durable uncertainty")
		}
	}
	if !blocked {
		t.Fatal("known missing financial evidence not reported")
	}
	balance, e := recovery.monitor.Balances(ctx)
	if e != nil || balance.Available != nil || balance.CompleteAtAnchor {
		t.Fatal(balance, e)
	}
}

func TestSessionReadinessRejectsUnlockedRecoveryHeldDerivationAuthority(t *testing.T) {
	library := walletNative(t)
	wallet := encryptedFixture(t, library, 0)
	ctx := context.Background()
	if e := wallet.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	if e := initializeRecovery(ctx, wallet.state.database, "FULL_ENCRYPTED_WALLET", map[string]any{}); e != nil {
		t.Fatal(e)
	}
	session, e := wallet.Session()
	if e != nil {
		t.Fatal(e)
	}
	readiness, e := session.Readiness(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if !readiness.PrivateKeyLoaded || readiness.CanDerive || readiness.CanSignTransaction || readiness.CanBroadcast || readiness.FinancialReady {
		t.Fatal("unlocked custody incorrectly implied recovery authority", readiness)
	}
}
