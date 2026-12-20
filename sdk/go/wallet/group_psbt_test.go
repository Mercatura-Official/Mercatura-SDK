// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func groupWatchSnapshot(t *testing.T, source *GroupManager) *GroupManager {
	t.Helper()
	ctx := context.Background()
	profile := source.database.state.identity.Network()
	id, e := uuid()
	if e != nil {
		t.Fatal(e)
	}
	identity, e := NewIdentity(id, WatchOnly, profile, "")
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	db, e := CreateDatabase(ctx, filepath.Join(dir, "watch.sqlite"), identity, StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	watch, e := NewGroupManager(db, GroupManagerOptions{Native: source.library})
	if e != nil {
		t.Fatal(e)
	}
	manager, e := NewAddressManager(db, nil)
	if e != nil {
		t.Fatal(e)
	}
	page, e := source.database.AddressPage(ctx, 0, 1024)
	if e != nil {
		t.Fatal(e)
	}
	for _, row := range page {
		if row.Script[0] != 0x52 {
			continue
		}
		a, e := addresses.Parse(row.Address, profile)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = manager.Watch(ctx, fmt.Sprintf("original-standard-%d", row.Sequence), a, true); e != nil {
			t.Fatal(e)
		}
	}
	records, e := source.PublicRecords(ctx, true)
	if e != nil {
		t.Fatal(e)
	}
	certificate, _, e := source.MonitoringCertificate(ctx, records, true)
	if e != nil {
		t.Fatal(e)
	}
	trustGroupFixture(t, watch, certificate, source.library)
	encoded, e := records.Encode()
	if e != nil {
		t.Fatal(e)
	}
	imported, e := watch.ImportRecords(ctx, "authenticated-watch-snapshot", encoded, GroupImportOptions{Certificate: &certificate, Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	recovery, e := NewGroupRecovery(watch, GroupRecoveryOptions{})
	if e != nil {
		t.Fatal(e)
	}
	proof := shaHex([]byte("owned independent current source distribution and namespace ledger"))
	sourceGroups, e := source.Page(ctx, GroupPageOptions{Limit: 128})
	if e != nil {
		t.Fatal(e)
	}
	for _, group := range sourceGroups {
		var target WalletGroup
		for _, candidate := range imported {
			if candidate.record.Account == group.record.Account && candidate.record.Purpose == group.record.Purpose && candidate.record.GroupIndex == group.record.GroupIndex {
				target = candidate
				break
			}
		}
		if target.RecordID() == "" {
			t.Fatal("missing source namespace")
		}
		addresses, _ := NewGroupAddressManager(source)
		members, e := addresses.Page(ctx, group, -1, 64)
		if e != nil {
			t.Fatal(e)
		}
		var distribution []GroupDistributionRecord
		for _, member := range members {
			if op, issued := member.DistributionOperation(); issued {
				distribution = append(distribution, GroupDistributionRecord{target, op, member.Position()})
			}
		}
		if len(distribution) > 0 {
			if e = recovery.RestoreDistribution(ctx, distribution, proof, true); e != nil {
				t.Fatal(e)
			}
		}
		if group.record.Retired {
			var original string
			e = source.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
				row, e := dbOne(tx, "SELECT operation FROM wallet_group_actions WHERE group_sequence=? AND kind='RETIRE' ORDER BY sequence LIMIT 1", group.record.Sequence)
				if e != nil {
					return e
				}
				if len(row) != 1 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				var ok bool
				original, ok = row[0].(string)
				if !ok {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if e = recovery.RestoreRetirement(ctx, original, target, proof, true); e != nil {
				t.Fatal(e)
			}
		}
	}
	for _, group := range sourceGroups {
		var target WalletGroup
		for _, candidate := range imported {
			if candidate.record.Account == group.record.Account && candidate.record.Purpose == group.record.Purpose && candidate.record.GroupIndex == group.record.GroupIndex {
				target = candidate
				break
			}
		}
		digest, e := GroupIssuanceDigest(ctx, source, group)
		if e != nil {
			t.Fatal(e)
		}
		if e = recovery.AttestGroup(ctx, target, digest, proof, true); e != nil {
			t.Fatal(e)
		}
	}
	var ranges []GroupNamespaceRange
	e = source.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT account,purpose,next_group FROM wallet_group_counters ORDER BY account,purpose LIMIT 129", 128)
		if e != nil {
			return e
		}
		if page.More {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		for _, row := range page.Rows {
			a, e := rowNumber(row, 0)
			if e != nil {
				return e
			}
			p, e := rowNumber(row, 1)
			if e != nil {
				return e
			}
			n, e := rowNumber(row, 2)
			if e != nil {
				return e
			}
			ranges = append(ranges, GroupNamespaceRange{uint32(a), uint32(p), uint64(n)})
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestNamespaces(ctx, ranges, int64(len(ranges)), proof, true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestIssuance(ctx, nil, proof, true); e != nil {
		t.Fatal(e)
	}
	if e = recovery.AttestFinancialReconciliation(ctx, proof, true, true); e != nil {
		t.Fatal(e)
	}
	reached := false
	for i := 0; i < 80; i++ {
		progress, e := recovery.Step(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if progress.Phase == "SCANNING_REQUIRED" {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("watch recovery did not finish public custody")
	}
	if _, e = recovery.AuthorizeOfflineCustody(ctx, proof, true); e != nil {
		t.Fatal(e)
	}
	return watch
}

func TestGroupedMultiOwnerOfflinePSBTRequiresSeparateAuthorityAndPreservesFinalWitness(t *testing.T) {
	g, provider, points := groupSelectionFixture(t, OfflineSigner)
	ctx := context.Background()
	profile := g.database.state.identity.Network()
	library := g.library
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	zero := time.Duration(0)
	second, e := CreateEncrypted(ctx, filepath.Join(dir, "second-owner.sqlite"), profile, []byte("second owned offline password"), library, OfflineSigner, EncryptedOptions{AutomaticLock: &zero})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { second.Close() })
	if e = second.Unlock(ctx, []byte("second owned offline password")); e != nil {
		t.Fatal(e)
	}
	addressesManager, e := NewAddressManager(second.state.database, second)
	if e != nil {
		t.Fatal(e)
	}
	receive, e := addressesManager.Allocate(ctx, "second-owner-receive", DeriveOptions{})
	if e != nil {
		t.Fatal(e)
	}
	address, e := addresses.Parse(receive.Address, profile)
	if e != nil {
		t.Fatal(e)
	}
	foreign, _ := id.ParseTransactionID(strings.Repeat("95", 32))
	standardPrevious := syntheticTransaction(t, profile, id.Outpoint{Transaction: foreign}, address, 5000)
	groupPrevious, evidenceError := provider.PreviousOutput(ctx, points[0], nil)
	if evidenceError != nil {
		t.Fatal(evidenceError)
	}
	inputs := make([]wire.Input, 2)
	inputs[0], e = wire.NewInput(points[0], 0xffffffff, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	inputs[1], e = wire.NewInput(id.Outpoint{Transaction: standardPrevious.ID()}, 0xffffffff, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	destination, _ := addresses.New(profile, 2, bytes.Repeat([]byte{0x92}, 32))
	value, _ := amounts.New(7994)
	recipient, _ := wire.NewRecipient(destination, value)
	unsigned, e := wire.Unsigned(profile, inputs, []wire.Recipient{recipient}, 0)
	if e != nil {
		t.Fatal(e)
	}
	groups, e := g.Page(ctx, GroupPageOptions{})
	if e != nil {
		t.Fatal(e)
	}
	groupAddressManager, _ := NewGroupAddressManager(g)
	members, e := groupAddressManager.Page(ctx, groups[0], -1, 1)
	if e != nil {
		t.Fatal(e)
	}
	member, e := mercaweave.NewMember(0, groups[0].Record().PublicKey, members[0].Nonce())
	if e != nil {
		t.Fatal(e)
	}
	var public []byte
	e = second.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return second.withOwnedStandardKey(ctx, use, receive.Sequence, receive.Script, func(ctx context.Context, _ *native.SecretKey, pub *native.PublicKey) error {
			var e error
			public, e = pub.Export(ctx)
			return e
		})
	})
	if e != nil {
		t.Fatal(e)
	}
	container, e := psbt.PrepareGrouped(unsigned, []wire.Transaction{groupPrevious.Transaction, standardPrevious}, []mercaweave.Member{member}, [][]byte{nil, public})
	if e != nil {
		t.Fatal(e)
	}
	maximum, _ := amounts.New(100)
	rate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, rate)
	options := PSBTApproveOptions{Limits: limits}
	first, e := NewGroupPSBTController(g, 5)
	if e != nil {
		t.Fatal(e)
	}
	ticket, e := first.Approve(ctx, "first-owner-group-authority", container, []wire.Recipient{recipient}, options, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = first.Sign(ctx, ticket, true, false); !errors.Is(e, sdk.WALLET_CAPABILITY_UNAVAILABLE) {
		t.Fatal("foreign input was treated as owned", e)
	}
	partial, e := first.Sign(ctx, ticket, true, true)
	if e != nil {
		t.Fatal(e)
	}
	inspection, e := partial.InspectGrouped(ctx, library, profile, 5, wire.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	if bits := inspection.Complete(); !bits[0] || bits[1] {
		t.Fatal("wrong partial authority", bits)
	}
	witness := inspection.Witnesses()[0]
	encoded := wire.Compact(uint64(len(witness)))
	for _, value := range witness {
		encoded = append(encoded, wire.Compact(uint64(len(value)))...)
		encoded = append(encoded, value...)
	}
	partial, e = partial.WithInputFields(0, []psbt.Entry{{Key: []byte{8}, Value: encoded}})
	if e != nil {
		t.Fatal(e)
	}
	secondGroups, e := NewGroupManager(second.state.database, GroupManagerOptions{Wallet: second})
	if e != nil {
		t.Fatal(e)
	}
	other, e := NewGroupPSBTController(secondGroups, 5)
	if e != nil {
		t.Fatal(e)
	}
	otherTicket, e := other.Approve(ctx, "second-owner-separate-approval", partial, []wire.Recipient{recipient}, options, true)
	if e != nil {
		t.Fatal(e)
	}
	signed, e := other.Sign(ctx, otherTicket, true, true)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := first.Accept(ctx, ticket, signed, true)
	if e != nil {
		t.Fatal(e)
	}
	transaction, e := signed.GroupedTransaction(8388608)
	if e != nil || !bytes.Equal(raw, transaction.Raw()) {
		t.Fatal("multi-owner original bytes changed", e)
	}
	if _, e = other.Sign(ctx, otherTicket, true, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("second owner replayed", e)
	}
}

func TestGroupedWatchOnlyOfflineHandoffExplicitSigningAndExactImport(t *testing.T) {
	g, provider, _, preview, _ := groupFundingFixture(t, OfflineSigner)
	ctx := context.Background()
	container := preparedGroupPSBT(t, g, provider, preview)
	container, e := container.WithInputFields(0, []psbt.Entry{{Key: []byte{252, 1, 'q', 1}, Value: []byte("offline application metadata")}})
	if e != nil {
		t.Fatal(e)
	}
	watchGroups := groupWatchSnapshot(t, g)
	watch, e := NewGroupPSBTController(watchGroups, preview.selection.height+1)
	if e != nil {
		t.Fatal(e)
	}
	offline, e := NewGroupPSBTController(g, preview.selection.height+1)
	if e != nil {
		t.Fatal(e)
	}
	if watch.groups.wallet != nil || watch.base.wallet != nil {
		t.Fatal("watch-only retained private wallet")
	}
	options := PSBTApproveOptions{Limits: preview.limits, ChangeIndexes: []int{1}}
	ticket, e := watch.Approve(ctx, "watch-original-handoff", container, preview.recipients, options, true)
	if e != nil {
		t.Fatal("watch approval", e)
	}
	exported, e := watch.Export(ctx, ticket, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = watch.CancelUnsigned(ctx, ticket, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("exposed operation canceled", e)
	}
	if _, e = watch.Sign(ctx, ticket, true, false); !errors.Is(e, sdk.WALLET_CAPABILITY_UNAVAILABLE) {
		t.Fatal("watch signing", e)
	}
	privateTicket, e := offline.Approve(ctx, "offline-separate-approval", exported, preview.recipients, options, true)
	if e != nil {
		t.Fatal(e)
	}
	signed, e := offline.Sign(ctx, privateTicket, true, false)
	if e != nil {
		t.Fatal("native offline mixed signing", e)
	}
	if _, e = offline.Sign(ctx, privateTicket, true, false); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("private authority replay", e)
	}
	wrongHeight, e := NewGroupPSBTController(watchGroups, preview.selection.height+2)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = wrongHeight.Result(ctx, ticket); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
		t.Fatal("candidate scope changed", e)
	}
	if e = g.wallet.Lock(); e != nil {
		t.Fatal(e)
	}
	raw, e := watch.Accept(ctx, ticket, signed, true)
	if e != nil {
		t.Fatal("watch exact import", e)
	}
	transaction, e := signed.GroupedTransaction(8388608)
	if e != nil || !bytes.Equal(raw, transaction.Raw()) {
		t.Fatal("original bytes changed", e)
	}
	stored, found, e := watch.base.store.SignedEvidence(ctx, ticket.Operation)
	if e != nil || !found || !bytes.Equal(stored.Raw(), raw) {
		t.Fatal("watch original evidence missing", e)
	}
	submitter := &Submitter{database: watchGroups.database, store: watch.base.store}
	if original, e := submitter.original(ctx, ticket.Operation, ticket.Claim); e != nil || !bytes.Equal(original.raw, raw) {
		t.Fatal("public grouped PSBT submission proof", e)
	}
	if encoded, e := signed.Bytes(); e != nil || !bytes.Contains(encoded, []byte("offline application metadata")) {
		t.Fatal("application metadata lost", e)
	}
	standard, _ := NewPSBTController(watchGroups.database, nil)
	if _, e = standard.Result(ctx, ticket); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
		t.Fatal("Standard controller accepted unqualified group scope", e)
	}
}

func TestGroupedOfflinePSBTGenerationRevocationRetainsCompletedPartial(t *testing.T) {
	g, provider, _, preview, _ := groupFundingFixture(t, OfflineSigner)
	ctx := context.Background()
	container := preparedGroupPSBT(t, g, provider, preview)
	controller, e := NewGroupPSBTController(g, preview.selection.height+1)
	if e != nil {
		t.Fatal(e)
	}
	ticket, e := controller.Approve(ctx, "offline-group-revocation", container, preview.recipients, PSBTApproveOptions{Limits: preview.limits, ChangeIndexes: []int{1}}, true)
	if e != nil {
		t.Fatal(e)
	}
	e = g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("CREATE TRIGGER qualification_offline_group_generation AFTER INSERT ON wallet_psbt_artifacts WHEN NEW.kind='PARTIAL' BEGIN UPDATE encrypted_vault SET generation=generation+1 WHERE singleton=1; END")
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	partial, e := controller.Sign(ctx, ticket, true, false)
	var typed *sdk.Error
	if !errors.As(e, &typed) || typed.Outcome() != m.Completed {
		t.Fatal("completed partial outcome", e)
	}
	inspection, e := partial.InspectGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, preview.resources)
	if e != nil {
		t.Fatal(e)
	}
	if complete := inspection.Complete(); !complete[0] || complete[1] || !complete[2] {
		t.Fatal("revoked later authority", complete)
	}
	retained, e := controller.Result(ctx, ticket)
	if e != nil {
		t.Fatal(e)
	}
	left, _ := partial.Bytes()
	right, _ := retained.Bytes()
	if !bytes.Equal(left, right) {
		t.Fatal("original partial lost")
	}
	if e = controller.CancelUnsigned(ctx, ticket, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("completed authority treated unsigned", e)
	}
}
