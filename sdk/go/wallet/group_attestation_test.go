// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func TestGroupRecoveryExplicitReferenceAttestationFormatsRetainExactEvidence(t *testing.T) {
	private, watch, records, certificate, library := groupImportFixture(t)
	ctx := context.Background()
	source, e := private.Page(ctx, GroupPageOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = private.Retire(ctx, "original-retirement-format", source[0], true); e != nil {
		t.Fatal(e)
	}
	trustGroupFixture(t, watch, certificate, library)
	encoded, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	groups, e := watch.ImportRecords(ctx, "reference-format-watch", encoded, GroupImportOptions{Certificate: &certificate, Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	r, e := NewGroupRecovery(watch, GroupRecoveryOptions{})
	if e != nil {
		t.Fatal(e)
	}
	proof := shaHex([]byte("explicit independent current reference-format group ledger"))
	if e = r.RestoreRetirement(ctx, "original-retirement-format", groups[0], proof, true); e != nil {
		t.Fatal(e)
	}
	for i, group := range groups {
		python, e := GroupIssuanceDigest(ctx, private, source[i])
		if e != nil {
			t.Fatal(e)
		}
		typescript, e := GroupIssuanceDigestForFormat(ctx, private, source[i], GroupAttestationTypeScriptV1)
		if e != nil {
			t.Fatal(e)
		}
		if python == typescript {
			t.Fatal("retirement integer/boolean grammars conflated")
		}
		if e = r.AttestGroup(ctx, group, typescript, proof, true); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
			t.Fatal("format guessed implicitly", e)
		}
		if e = r.AttestGroupForFormat(ctx, group, typescript, GroupAttestationTypeScriptV1, proof, true); e != nil {
			t.Fatal(e)
		}
		if e = r.AttestGroup(ctx, group, python, proof, true); e != nil {
			t.Fatal("canonical current snapshot differs", e)
		}
		if e = r.AttestGroupForFormat(ctx, group, typescript, GroupAttestationFormat("unknown"), proof, true); !errors.Is(e, sdk.INVALID_PARAMETER) {
			t.Fatal("unknown grammar accepted", e)
		}
		e = watch.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			_, names, e := r.names(tx)
			if e != nil {
				return e
			}
			page, e := tx.Query("SELECT cursor FROM wallet_checkpoints WHERE name LIKE ? ORDER BY name LIMIT 3", 3, "__sdk7_gd:"+names.token+"%"+string(GroupAttestationTypeScriptV1))
			if e != nil {
				return e
			}
			if len(page.Rows) != i+1 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			return nil
		})
		if e != nil {
			t.Fatal("exact original source evidence not retained", e)
		}
	}
}

func TestOwnedGroupArchiveAttestationFormats(t *testing.T) {
	directory := os.Getenv("SDK10_GROUP_ATTESTATION_SOURCE")
	if directory == "" {
		t.Skip("maintainer-owned group archive not configured")
	}
	ctx := context.Background()
	library := walletNative(t)
	db, e := OpenDatabase(ctx, filepath.Join(directory, "go-restored-check", "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	groups, e := NewGroupManager(db, GroupManagerOptions{Native: library})
	if e != nil {
		t.Fatal(e)
	}
	page, e := groups.Page(ctx, GroupPageOptions{Limit: 128})
	if e != nil || len(page) != 3 {
		t.Fatal(e)
	}
	manifest, e := os.ReadFile(filepath.Join(directory, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	values := make([]any, len(page))
	for i, group := range page {
		python, e := GroupIssuanceDigestForFormat(ctx, groups, group, GroupAttestationPythonV1)
		if e != nil {
			t.Fatal(e)
		}
		typescript, e := GroupIssuanceDigestForFormat(ctx, groups, group, GroupAttestationTypeScriptV1)
		if e != nil {
			t.Fatal(e)
		}
		values[i] = map[string]any{"record_id": group.RecordID(), "python_v1": python, "typescript_v1": typescript}
	}
	encoded, e := json.MarshalIndent(map[string]any{"schema_version": 1, "source_manifest_sha256": shaHex(manifest), "groups": values, "format_selection_required": true}, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	file, e := os.OpenFile(filepath.Join(directory, "GO_ATTESTATION_FORMATS.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		t.Fatal(e)
	}
	_, writeError := file.Write(append(encoded, '\n'))
	syncError := file.Sync()
	closeError := file.Close()
	if writeError != nil || syncError != nil || closeError != nil {
		t.Fatal(writeError, syncError, closeError)
	}
}
