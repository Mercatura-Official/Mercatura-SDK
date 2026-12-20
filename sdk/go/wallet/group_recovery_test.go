// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"errors"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func TestGroupRecoveryRestoresOriginalDistributionRetirementAndRequiresCompleteNamespaces(t *testing.T) {
	private, watch, records, certificate, library := groupImportFixture(t)
	ctx := context.Background()
	source, e := private.Page(ctx, GroupPageOptions{})
	if e != nil {
		t.Fatal(e)
	}
	addresses, e := NewGroupAddressManager(private)
	if e != nil {
		t.Fatal(e)
	}
	issued, e := addresses.Allocate(ctx, "original-customer-deposit", source[0], true)
	if e != nil || issued.Position() != 0 {
		t.Fatal(e)
	}
	if _, e = private.Retire(ctx, "original-retirement", source[0], true); e != nil {
		t.Fatal(e)
	}
	expected := make([]string, len(source))
	for i, group := range source {
		expected[i], e = GroupIssuanceDigest(ctx, private, group)
		if e != nil {
			t.Fatal(e)
		}
	}
	trustGroupFixture(t, watch, certificate, library)
	encoded, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	groups, e := watch.ImportRecords(ctx, "watch-recovery-source", encoded, GroupImportOptions{Certificate: &certificate, Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	recovery, e := NewGroupRecovery(watch, GroupRecoveryOptions{})
	if e != nil {
		t.Fatal(e)
	}
	progress, e := recovery.Step(ctx)
	if e != nil || progress.Phase != "GROUP_RECONCILIATION_REQUIRED" || progress.Complete {
		t.Fatal(progress, e)
	}
	if _, e = recovery.Recovery.Step(ctx); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("shared recovery bypassed group evidence", e)
	}
	proof := shaHex([]byte("independently current complete group distribution retirement and namespace ledger"))
	if e = recovery.RestoreDistribution(ctx, []GroupDistributionRecord{{groups[0], "original-customer-deposit", 0}}, proof, true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.RestoreRetirement(ctx, "original-retirement", groups[0], proof, true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.RestoreRetirement(ctx, "original-retirement", groups[0], proof, true); e != nil {
		t.Fatal("original retirement idempotence", e)
	}
	for i, group := range groups {
		digest, e := recovery.IssuanceDigest(ctx, group)
		if e != nil || digest != expected[i] {
			t.Fatal("portable original issuance digest differs", i, e)
		}
		if e = recovery.AttestGroup(ctx, group, expected[i], proof, true); e != nil {
			t.Fatal(e)
		}
	}
	if e = recovery.RestoreDistribution(ctx, []GroupDistributionRecord{{groups[0], "late-history-rewrite", 1}}, proof, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("attested history rewritten", e)
	}
	if e = recovery.AttestNamespaces(ctx, []GroupNamespaceRange{{Account: 0, Purpose: 0, NextGroup: 1}}, 1, proof, true); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("namespace highwater reduced", e)
	}
	if e = recovery.AttestNamespaces(ctx, []GroupNamespaceRange{{Account: 0, Purpose: 0, NextGroup: 2}}, 1, proof, true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestIssuance(ctx, nil, shaHex([]byte("independent no Standard PQ private issuance in watch gateway")), true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestFinancialReconciliation(ctx, shaHex([]byte("independent no missing original financial operations")), true, true); e != nil {
		t.Fatal(e)
	}
	reached := false
	for i := 0; i < 40; i++ {
		progress, e = recovery.Step(ctx)
		if e != nil {
			t.Fatalf("bounded group recovery %d: %v", i, e)
		}
		if progress.Complete {
			t.Fatal("offline watch recovery asserted current chain readiness")
		}
		if progress.Phase == "SCANNING_REQUIRED" {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("group and public ownership verification did not finish")
	}
	if _, e = recovery.AuthorizeOfflineCustody(ctx, shaHex([]byte("explicit independently reviewed watch-only offline custody")), true); e != nil {
		t.Fatal(e)
	}
	manager, e := NewGroupAddressManager(watch)
	if e != nil {
		t.Fatal(e)
	}
	if restored, e := manager.Allocate(ctx, "original-customer-deposit", groups[0], true); e != nil || restored.Position() != 0 {
		t.Fatal("original retired distribution was not retained", e)
	}
	if _, e = manager.Allocate(ctx, "new-retired-distribution", groups[0], true); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("retirement recovery permitted new issuance", e)
	}
	e = watch.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		state, e := recoveryState(tx)
		if e != nil {
			return e
		}
		if state["phase"] != "OFFLINE_CUSTODY_READY" {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}

func TestPrivateGroupImportRetainsOpaqueCustodyAndSharedRecoveryRemainsFailClosed(t *testing.T) {
	private, _, records, _, _ := groupImportFixture(t)
	ctx := context.Background()
	original, e := private.Page(ctx, GroupPageOptions{})
	if e != nil {
		t.Fatal(e)
	}
	encoded, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	groups, e := private.ImportRecords(ctx, "private-authenticated-restore", encoded, GroupImportOptions{Authorize: true})
	if e != nil || len(groups) != 2 || groups[0].RecordID() != original[0].RecordID() {
		t.Fatal("private restoration changed original identity", e)
	}
	if _, e = private.Create(ctx, "must-stay-held", GroupCreateOptions{Authorize: true}); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("native record MAC enabled new private issuance", e)
	}
	provider := &syntheticChain{network: private.database.state.identity.Network(), sequence: 1}
	shared, e := NewRecovery(private.database, RecoveryOptions{Wallet: private.wallet, Provider: provider})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = shared.Step(ctx); !errors.Is(e, sdk.CAPABILITY_UNAVAILABLE) {
		t.Fatal("Standard-only recovery bypassed groups", e)
	}
	recovery, e := NewGroupRecovery(private, GroupRecoveryOptions{Provider: provider})
	if e != nil {
		t.Fatal(e)
	}
	proof := shaHex([]byte("independently current private complete namespace and issuance ledger"))
	for _, group := range groups {
		digest, e := recovery.IssuanceDigest(ctx, group)
		if e != nil {
			t.Fatal(e)
		}
		if e = recovery.AttestGroup(ctx, group, digest, proof, true); e != nil {
			t.Fatal(e)
		}
	}
	if e = recovery.AttestNamespaces(ctx, []GroupNamespaceRange{{Account: 0, Purpose: 0, NextGroup: 2}}, 1, proof, true); e != nil {
		t.Fatal(e)
	}
	// The monitoring signer is a permanent Standard PQ branch1 key. Its separate
	// highwater evidence is required in addition to all MercaWeave namespace proof.
	if e = recovery.AttestIssuance(ctx, []IssuanceRange{{Account: 0, Receiving: 0, Change: 1}}, shaHex([]byte("independently current monitoring signer highwater")), true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestFinancialReconciliation(ctx, shaHex([]byte("independent no financial evidence missing from synthetic wallet")), true, true); e != nil {
		t.Fatal(e)
	}
	complete := false
	for i := 0; i < 80; i++ {
		progress, e := recovery.Step(ctx)
		if e != nil {
			t.Fatalf("private group recovery %d: %v", i, e)
		}
		if progress.Complete {
			complete = true
			break
		}
	}
	if !complete {
		t.Fatal("empty owned synthetic chain/group recovery did not finish")
	}
	if _, e = private.Create(ctx, "after-complete-evidence", GroupCreateOptions{Authorize: true}); e != nil {
		t.Fatal("fully verified recovery retained obsolete issuance hold", e)
	}
}
