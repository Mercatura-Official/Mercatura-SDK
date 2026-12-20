// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
)

// This can publish maintainer-owned synthetic portable evidence when explicitly
// configured. Every output is no-overwrite and no Core/network access occurs.
func TestAuthenticatedGroupBackupPreservesPermanentOwnershipSignedEvidenceAndRecoveryHolds(t *testing.T) {
	g, provider, _, preview, _ := groupFundingFixture(t, OfflineSigner)
	ctx := context.Background()
	sourceGroups, e := g.Page(ctx, GroupPageOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = g.Retire(ctx, "permanent-original-retirement", sourceGroups[0], true); e != nil {
		t.Fatal(e)
	}
	records, e := g.PublicRecords(ctx, true)
	if e != nil {
		t.Fatal(e)
	}
	certificate, locator, e := g.MonitoringCertificate(ctx, records, true)
	if e != nil {
		t.Fatal(e)
	}
	key, found, e := g.database.KeyRecord(ctx, "mw.monitoring-signer.v1")
	if e != nil || !found {
		t.Fatal(e)
	}
	container := preparedGroupPSBT(t, g, provider, preview)
	controller, e := NewGroupPSBTController(g, preview.selection.height+1)
	if e != nil {
		t.Fatal(e)
	}
	ticket, e := controller.Approve(ctx, "group-backup-original-approval", container, preview.recipients, PSBTApproveOptions{Limits: preview.limits, ChangeIndexes: []int{1}}, true)
	if e != nil {
		t.Fatal(e)
	}
	signed, e := controller.Sign(ctx, ticket, true, false)
	if e != nil {
		t.Fatal(e)
	}
	transaction, e := signed.GroupedTransaction(8388608)
	if e != nil {
		t.Fatal(e)
	}
	directory := os.Getenv("SDK10_GROUP_INTEROP_DIRECTORY")
	persistent := directory != ""
	if !persistent {
		directory = t.TempDir()
	} else {
		if _, e = os.Lstat(directory); !os.IsNotExist(e) {
			t.Fatal("persistent group evidence already exists; use a fresh attempt directory")
		}
		if e = os.MkdirAll(directory, 0700); e != nil {
			t.Fatal(e)
		}
	}
	if e = os.Chmod(directory, 0700); e != nil {
		t.Fatal(e)
	}
	password := []byte("owned synthetic group portable backup password")
	archive := filepath.Join(directory, "go-group.backup")
	receipt, e := CreateBackup(ctx, g.wallet, archive, password, BackupOptions{}, true)
	if e != nil {
		t.Fatal(e)
	}
	identities, e := g.database.AddressPage(ctx, 0, 1024)
	if e != nil || len(identities) != 193 {
		t.Fatal("permanent ownership inventory", len(identities), e)
	}
	identity, e := g.database.state.identity.Encode()
	if e != nil {
		t.Fatal(e)
	}
	digests := make([]string, len(sourceGroups))
	typescriptDigests := make([]string, len(sourceGroups))
	for i, group := range sourceGroups {
		digests[i], e = GroupIssuanceDigest(ctx, g, group)
		if e != nil {
			t.Fatal(e)
		}
		typescriptDigests[i], e = GroupIssuanceDigestForFormat(ctx, g, group, GroupAttestationTypeScriptV1)
		if e != nil {
			t.Fatal(e)
		}
	}
	restoredPath, e := RestoreBackup(ctx, archive, filepath.Join(directory, "go-restored-check"), password, g.database.state.identity.Network(), g.library, RestoreBackupOptions{}, true)
	if e != nil {
		t.Fatal(e)
	}
	db, e := OpenDatabase(ctx, filepath.Join(restoredPath, "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	restored, e := OpenEncrypted(ctx, db, g.library, EncryptedOptions{})
	if e != nil {
		db.Close()
		t.Fatal(e)
	}
	defer restored.Close()
	groups, e := NewGroupManager(db, GroupManagerOptions{Wallet: restored})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = groups.Create(ctx, "locked-restored-group", GroupCreateOptions{Authorize: true}); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("restoration returned private authority", e)
	}
	if e = restored.Unlock(ctx, password); e != nil {
		t.Fatal(e)
	}
	if _, e = groups.Create(ctx, "held-restored-group", GroupCreateOptions{Authorize: true}); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("authentication bypassed group recovery", e)
	}
	portable, e := groups.PublicRecords(ctx, true)
	if e != nil {
		t.Fatal(e)
	}
	originalBytes, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	restoredBytes, e := portable.Encode()
	if e != nil || !bytes.Equal(restoredBytes, originalBytes) {
		t.Fatal("authenticated group ownership changed", e)
	}
	restoredOwners, e := db.AddressPage(ctx, 0, 1024)
	if e != nil || len(restoredOwners) != len(identities) {
		t.Fatal(e)
	}
	for i, row := range restoredOwners {
		old := identities[i]
		if row.Sequence != old.Sequence || row.RecordID != old.RecordID || row.OperationID != old.OperationID || row.Address != old.Address || row.KeySequence != old.KeySequence || row.Origin != old.Origin || !bytes.Equal(row.Script, old.Script) {
			t.Fatal("permanent owner identity lost", i)
		}
	}
	restoredGroups, e := groups.Page(ctx, GroupPageOptions{})
	if e != nil || len(restoredGroups) != 3 {
		t.Fatal(e)
	}
	for i, group := range restoredGroups {
		digest, e := GroupIssuanceDigest(ctx, groups, group)
		if e != nil || digest != digests[i] {
			t.Fatal("original issuance/retirement evidence changed", i, e)
		}
	}
	recovery, e := NewGroupRecovery(groups, GroupRecoveryOptions{})
	if e != nil {
		t.Fatal(e)
	}
	progress, e := recovery.Step(ctx)
	if e != nil || progress.Phase != "GROUP_RECONCILIATION_REQUIRED" || progress.Complete {
		t.Fatal("backup implied current group readiness", progress, e)
	}
	restoredController, e := NewGroupPSBTController(groups, preview.selection.height+1)
	if e != nil {
		t.Fatal(e)
	}
	retained, e := restoredController.Result(ctx, ticket)
	if e != nil {
		t.Fatal(e)
	}
	final, e := retained.FinalizeGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, psbt.FinalizeOptions{Limits: preview.limits})
	if e != nil || !bytes.Equal(final, transaction.Raw()) {
		t.Fatal("original signed backup evidence lost", e)
	}
	if freshness, e := BackupFreshness(ctx, db); e != nil || freshness != "UNKNOWN" {
		t.Fatal("restore inferred backup freshness", freshness, e)
	}
	if persistent {
		addresses := make([]any, len(identities))
		for i, row := range identities {
			addresses[i] = map[string]any{"sequence": row.Sequence, "record_id": row.RecordID, "operation": row.OperationID, "key_sequence": row.KeySequence, "address": row.Address, "script": hex.EncodeToString(row.Script), "origin": string(row.Origin)}
		}
		groupRows := make([]any, len(sourceGroups))
		for i, group := range sourceGroups {
			row := group.Record()
			groupRows[i] = map[string]any{"record_id": row.RecordID, "account": row.Account, "purpose": row.Purpose, "group_index": row.GroupIndex, "issuance_digest": digests[i], "typescript_issuance_digest": typescriptDigests[i]}
		}
		certificateBytes, e := certificate.Encode()
		if e != nil {
			t.Fatal(e)
		}
		signedBytes, e := signed.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		unsignedBytes, e := container.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		manifest := map[string]any{"schema_version": 1, "network": "regtest", "mercaweave_height": 0, "password": string(password), "backup_sha256": receipt.SHA256, "identity": identity, "addresses": addresses, "groups": groupRows, "group_records_sha256": shaHex(originalBytes), "trusted_monitoring_commitment": key.Commitment, "monitoring_locator": map[string]any{"account": locator.Account, "branch": locator.Branch, "index": locator.Index}, "candidate_height": preview.selection.height + 1, "psbt_operation": ticket.Operation, "psbt_claim": ticket.Claim, "unsigned_txid": ticket.UnsignedTransactionID.String(), "signed_raw": hex.EncodeToString(transaction.Raw()), "synthetic_owned_fixture_only": true}
		encoded, e := json.MarshalIndent(manifest, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		for name, data := range map[string][]byte{"manifest.json": append(encoded, '\n'), "go-group.records": originalBytes, "go-group.certificate": certificateBytes, "go-group-signed.psbt": signedBytes, "go-group-unsigned.psbt": unsignedBytes, "go-group-signed.raw": transaction.Raw()} {
			file, e := os.OpenFile(filepath.Join(directory, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if e != nil {
				t.Fatal(e)
			}
			_, writeError := file.Write(data)
			syncError := file.Sync()
			closeError := file.Close()
			if writeError != nil || syncError != nil || closeError != nil {
				t.Fatal("persistent group artifact write failed", name, writeError, syncError, closeError)
			}
		}
	}
}
