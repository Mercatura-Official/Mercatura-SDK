// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

func TestNativeGroupAddressDistributionRetirementAndDurableMismatchHold(t *testing.T) {
	library := walletNative(t)
	owned := encryptedFixture(t, library, 0)
	ctx := context.Background()
	if e := owned.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	groups, e := NewGroupManager(owned.state.database, GroupManagerOptions{Wallet: owned})
	if e != nil {
		t.Fatal(e)
	}
	group, e := groups.Create(ctx, "prepared-group", GroupCreateOptions{Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	manager, e := NewGroupAddressManager(groups)
	if e != nil {
		t.Fatal(e)
	}
	first, e := manager.Allocate(ctx, "customer-0", group, true)
	if e != nil {
		t.Fatal(e)
	}
	if repeated, e := manager.Allocate(ctx, "customer-0", group, true); e != nil || repeated.Record().RecordID != first.Record().RecordID {
		t.Fatal("distribution identity changed", e)
	}
	for i := 1; i < 64; i++ {
		address, e := manager.Allocate(ctx, fmt.Sprint("customer-", i), group, true)
		if e != nil || address.Position() != uint32(i) {
			t.Fatal("ordered one-time distribution", i, e)
		}
	}
	if _, e = manager.Allocate(ctx, "exhausted", group, true); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("group width exceeded", e)
	}
	retired, e := groups.Retire(ctx, "retire", group, true)
	if e != nil {
		t.Fatal(e)
	}
	if address, e := manager.Allocate(ctx, "customer-0", retired, true); e != nil || address.Record().RecordID != first.Record().RecordID {
		t.Fatal("retirement removed original distribution", e)
	}
	page, e := manager.Page(ctx, retired, -1, 64)
	if e != nil || len(page) != 64 {
		t.Fatal("permanent ownership page", e)
	}
	for i, address := range page {
		operation, found := address.DistributionOperation()
		if !found || operation != fmt.Sprint("customer-", i) {
			t.Fatal("original distribution evidence", i)
		}
	}
	e = owned.state.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE wallet_group_members SET nonce=? WHERE address_sequence=?", bytes.Repeat([]byte{91}, 32), first.Record().Sequence)
		return e
	})
	if !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("permanent membership update was not rejected", e)
	}
	// The normal immutable trigger correctly rejects corruption. This owned
	// fault fixture temporarily removes and restores its exact original DDL in
	// one transaction, then tests the independent native consistency boundary.
	e = owned.state.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT sql FROM sqlite_master WHERE type='trigger' AND name='group_member_identity'")
		if e != nil {
			return e
		}
		if len(row) != 1 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		ddl, ok := row[0].(string)
		if !ok {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if _, e = tx.Exec("DROP TRIGGER group_member_identity"); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_group_members SET nonce=? WHERE address_sequence=?", bytes.Repeat([]byte{91}, 32), first.Record().Sequence); e != nil {
			return e
		}
		_, e = tx.Exec(ddl)
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = manager.Allocate(ctx, "customer-0", retired, true); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
		t.Fatal("inconsistent permanent ownership trusted", e)
	}
	e = owned.state.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		state, e := recoveryState(tx)
		if e != nil {
			return e
		}
		if state == nil || state["category"] != "MERCAWEAVE_RECORDS" || state["phase"] != "RECONCILIATION_REQUIRED" {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		row, e := dbOne(tx, "SELECT address_sequence FROM wallet_group_issuance WHERE operation='customer-0'")
		if e == nil && (len(row) != 1 || row[0] != first.Record().Sequence) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return e
	})
	if e != nil {
		t.Fatal("mismatch hold/original identity not durable", e)
	}
}

func groupImportFixture(t *testing.T) (*GroupManager, *GroupManager, mercaweave.Records, mercaweave.MonitoringCertificate, *native.Library) {
	t.Helper()
	library := walletNative(t)
	owned := encryptedFixture(t, library, 0)
	ctx := context.Background()
	if e := owned.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	private, e := NewGroupManager(owned.state.database, GroupManagerOptions{Wallet: owned})
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if _, e = private.Create(ctx, fmt.Sprint("source-group-", i), GroupCreateOptions{Authorize: true}); e != nil {
			t.Fatal(e)
		}
	}
	records, e := private.PublicRecords(ctx, true)
	if e != nil {
		t.Fatal(e)
	}
	certificate, _, e := private.MonitoringCertificate(ctx, records, true)
	if e != nil {
		t.Fatal(e)
	}
	watch, e := NewGroupManager(databaseFixture(t, WatchOnly), GroupManagerOptions{Native: library})
	if e != nil {
		t.Fatal(e)
	}
	return private, watch, records, certificate, library
}
func trustGroupFixture(t *testing.T, watch *GroupManager, certificate mercaweave.MonitoringCertificate, library *native.Library) {
	t.Helper()
	ctx := context.Background()
	public, e := library.ImportPublicKey(ctx, certificate.PublicKey())
	if e != nil {
		t.Fatal(e)
	}
	commitment, e := public.StandardCommitment(ctx)
	public.Close()
	if e != nil {
		t.Fatal(e)
	}
	if e = watch.TrustMonitoringSigner(ctx, "independent-trust", commitment, shaHex([]byte("owned operator independently compared this monitoring signer")), nil, true); e != nil {
		t.Fatal(e)
	}
}

func TestAuthenticatedWatchGroupImportRetainsOriginalProofAndIndependentRecoveryHold(t *testing.T) {
	_, watch, records, certificate, library := groupImportFixture(t)
	ctx := context.Background()
	data, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = watch.ImportRecords(ctx, "untrusted", data, GroupImportOptions{Certificate: &certificate, Authorize: true}); !errors.Is(e, sdk.RECOVERY_AUTHENTICATION_FAILED) {
		t.Fatal("embedded certificate self-authorized", e)
	}
	trustGroupFixture(t, watch, certificate, library)
	imported, e := watch.ImportRecords(ctx, "authenticated-import", data, GroupImportOptions{Certificate: &certificate, Authorize: true})
	if e != nil || len(imported) != 2 {
		t.Fatal(e)
	}
	capabilities, e := watch.Capabilities(ctx)
	if e != nil || capabilities["group_recovery_complete"] || watch.wallet != nil || capabilities["private_custody"] {
		t.Fatal("watch import retained a private owner")
	}
	for _, group := range imported {
		if group.Record().Origin != "WATCH_ONLY" {
			t.Fatal("watch import asserted private custody")
		}
	}
	again, e := watch.RestoreGroups(ctx, "authenticated-import", data, GroupImportOptions{Certificate: &certificate, Authorize: true})
	if e != nil || len(again) != 2 || again[0].RecordID() != imported[0].RecordID() {
		t.Fatal("idempotent original group import", e)
	}
	addresses, _ := NewGroupAddressManager(watch)
	if _, e = addresses.Allocate(ctx, "must-remain-held", imported[0], true); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("authentication established issuance readiness", e)
	}
	changed := bytes.Clone(data)
	changed[len(changed)-1] ^= 1
	if _, e = watch.ImportRecords(ctx, "authenticated-import", changed, GroupImportOptions{Certificate: &certificate, Authorize: true}); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("immutable import evidence replaced", e)
	}
	e = watch.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		proof, e := dbOne(tx, "SELECT records,certificate,authentication FROM wallet_group_proofs WHERE operation='authenticated-import'")
		if e != nil {
			return e
		}
		if len(proof) != 3 || !bytes.Equal(proof[0].([]byte), data) || proof[2] != "MONITORING_CERTIFICATE" {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		encoded, e := certificate.Encode()
		if e != nil {
			return e
		}
		if !bytes.Equal(proof[1].([]byte), encoded) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		state, e := recoveryState(tx)
		if e != nil {
			return e
		}
		if state["issuance_evidence"] != nil || state["financial_evidence"] != nil || state["freshness"] != "UNKNOWN" {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil
	})
	if e != nil {
		t.Fatal("proof/recovery state lost", e)
	}
}

func TestWatchGroupImportResumesActualSQLInterruptionWithoutDuplicateOwnership(t *testing.T) {
	_, watch, records, certificate, library := groupImportFixture(t)
	ctx := context.Background()
	trustGroupFixture(t, watch, certificate, library)
	data, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	e = watch.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("CREATE TRIGGER qualification_import_interruption BEFORE UPDATE OF state ON wallet_groups WHEN NEW.group_index=1 AND NEW.state='READY' BEGIN SELECT RAISE(ABORT,'owned qualification'); END")
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	partial, e := watch.ImportRecords(ctx, "resumable-import", data, GroupImportOptions{Certificate: &certificate, Authorize: true})
	if e == nil || len(partial) != 1 {
		t.Fatal("actual interruption not retained", len(partial), e)
	}
	page, e := watch.Page(ctx, GroupPageOptions{})
	if e != nil || len(page) != 2 || page[0].Record().State != "READY" || page[1].Record().State != "PREPARING" {
		t.Fatal("original group reservations lost", e)
	}
	first := page[0].RecordID()
	second := page[1].RecordID()
	e = watch.database.atomic(ctx, true, func(tx *sqlite.Tx) error { _, e := tx.Exec("DROP TRIGGER qualification_import_interruption"); return e })
	if e != nil {
		t.Fatal(e)
	}
	completed, e := watch.ImportRecords(ctx, "resumable-import", data, GroupImportOptions{Certificate: &certificate, Authorize: true})
	if e != nil || len(completed) != 2 || completed[0].RecordID() != first || completed[1].RecordID() != second {
		t.Fatal("resume changed reserved identities", e)
	}
	owners, e := watch.database.AddressPage(ctx, 0, 256)
	if e != nil || len(owners) != 128 {
		t.Fatal("resume duplicate/lost ownership", len(owners), e)
	}
	e = watch.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT count(*) FROM wallet_group_proofs WHERE operation='resumable-import'")
		if e == nil && (len(row) != 1 || row[0] != int64(1)) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
}
