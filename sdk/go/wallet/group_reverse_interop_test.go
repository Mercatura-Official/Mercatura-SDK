// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
)

func TestAcceptedReferenceGroupArchivesRestoreOriginalCustodyOwnershipAndSignatures(t *testing.T) {
	directory := os.Getenv("SDK10_GROUP_REVERSE_ARCHIVES")
	if directory == "" {
		t.Skip("maintainer-owned reverse authenticated archives not configured")
	}
	var manifest struct {
		Password, Identity string
		Addresses          []struct {
			Sequence                           int64
			RecordID                           string `json:"record_id"`
			Operation, Address, Script, Origin string
			Key                                int64 `json:"key_sequence"`
		}
		Groups []struct {
			ID     string `json:"record_id"`
			Digest string `json:"issuance_digest"`
		}
		Candidate int64  `json:"candidate_height"`
		Operation string `json:"psbt_operation"`
		Claim     string `json:"psbt_claim"`
		Unsigned  string `json:"unsigned_txid"`
		Raw       string `json:"signed_raw"`
	}
	data, e := os.ReadFile(filepath.Join(directory, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(data, &manifest); e != nil {
		t.Fatal(e)
	}
	originalRaw, e := hex.DecodeString(manifest.Raw)
	if e != nil {
		t.Fatal(e)
	}
	records, e := os.ReadFile(filepath.Join(directory, "go-group.records"))
	if e != nil {
		t.Fatal(e)
	}
	profile, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"python", "typescript"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			library := walletNative(t)
			receipt := "PYTHON_RESULT.json"
			if name == "typescript" {
				receipt = "TYPESCRIPT_RESULT-attempt2.json"
			}
			data, e := os.ReadFile(filepath.Join(directory, receipt))
			if e != nil {
				t.Fatal(e)
			}
			var result struct {
				Status string
				Hash   string `json:"reverse_backup_sha256"`
			}
			if e = json.Unmarshal(data, &result); e != nil || result.Status != "PASS" {
				t.Fatal("reverse producer not qualified", e)
			}
			archive := filepath.Join(directory, name+"-group.backup")
			encoded, e := os.ReadFile(archive)
			if e != nil || shaHex(encoded) != result.Hash {
				t.Fatal("reverse authenticated archive input changed", e)
			}
			restored, e := RestoreBackup(ctx, archive, filepath.Join(directory, "go-from-"+name), []byte(manifest.Password), profile, library, RestoreBackupOptions{}, true)
			if e != nil {
				t.Fatal(e)
			}
			db, e := OpenDatabase(ctx, filepath.Join(restored, "wallet.sqlite"), StoragePolicy{})
			if e != nil {
				t.Fatal(e)
			}
			wallet, e := OpenEncrypted(ctx, db, library, EncryptedOptions{})
			if e != nil {
				db.Close()
				t.Fatal(e)
			}
			defer wallet.Close()
			identity, e := wallet.state.identity.Encode()
			if e != nil || identity != manifest.Identity {
				t.Fatal("reverse identity changed", e)
			}
			if e = wallet.Unlock(ctx, []byte(manifest.Password)); e != nil {
				t.Fatal("reverse opaque custody", e)
			}
			groups, e := NewGroupManager(db, GroupManagerOptions{Wallet: wallet})
			if e != nil {
				t.Fatal(e)
			}
			portable, e := groups.PublicRecords(ctx, true)
			if e != nil {
				t.Fatal(e)
			}
			actual, e := portable.Encode()
			if e != nil || !bytes.Equal(actual, records) {
				t.Fatal("reverse master/group derivation changed", e)
			}
			page, e := db.AddressPage(ctx, 0, 1024)
			if e != nil || len(page) != 193 || len(page) != len(manifest.Addresses) {
				t.Fatal("reverse permanent ownership incomplete", e)
			}
			for i, row := range page {
				want := manifest.Addresses[i]
				if row.Sequence != want.Sequence || row.RecordID != want.RecordID || row.OperationID != want.Operation || row.KeySequence != want.Key || row.Address != want.Address || hex.EncodeToString(row.Script) != want.Script || string(row.Origin) != want.Origin {
					t.Fatal("reverse owner changed", i)
				}
			}
			groupPage, e := groups.Page(ctx, GroupPageOptions{})
			if e != nil || len(groupPage) != 3 {
				t.Fatal(e)
			}
			for i, group := range groupPage {
				digest, e := GroupIssuanceDigest(ctx, groups, group)
				if e != nil || digest != manifest.Groups[i].Digest || group.RecordID() != manifest.Groups[i].ID {
					t.Fatal("reverse distribution/retirement changed", i, e)
				}
			}
			unsigned, e := psbt.ParseBytes(mustReadGroupFile(t, filepath.Join(directory, "go-group-unsigned.psbt")))
			if e != nil {
				t.Fatal(e)
			}
			ticket := PSBTApproval{manifest.Operation, manifest.Claim, unsigned.Unsigned().ID()}
			controller, e := NewGroupPSBTController(groups, manifest.Candidate)
			if e != nil {
				t.Fatal(e)
			}
			signed, e := controller.Result(ctx, ticket)
			if e != nil {
				t.Fatal(e)
			}
			maximum, _ := amounts.New(30)
			rate, _ := amounts.NewFeeRate(1, 100)
			limits, _ := amounts.NewFeeLimits(maximum, rate)
			raw, e := signed.FinalizeGrouped(ctx, library, profile, manifest.Candidate, psbt.FinalizeOptions{Limits: limits})
			if e != nil || !bytes.Equal(raw, originalRaw) {
				t.Fatal("reverse original mixed signatures lost", e)
			}
			recovery, e := NewGroupRecovery(groups, GroupRecoveryOptions{})
			if e != nil {
				t.Fatal(e)
			}
			progress, e := recovery.Step(ctx)
			if e != nil || progress.Complete || progress.Phase != "GROUP_RECONCILIATION_REQUIRED" {
				t.Fatal("reverse archive granted current readiness", progress, e)
			}
		})
	}
}
func mustReadGroupFile(t *testing.T, path string) []byte {
	t.Helper()
	data, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return data
}
