// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// Storage-only fixtures exercise atomic permanent ownership. Their supplied
// public commitments are not asserted cryptographically owned or spendable.
func storedGroupMembers(t *testing.T, store *groupStore, index byte, count int) []preparedGroupMember {
	t.Helper()
	profile := store.database.state.identity.Network()
	result := make([]preparedGroupMember, count)
	for i := range result {
		program := make([]byte, 32)
		program[0] = index + 1
		program[1] = byte(i)
		address, e := addresses.New(profile, 3, program)
		if e != nil {
			t.Fatal(e)
		}
		nonce := bytes.Repeat([]byte{index + 1}, 32)
		nonce[0] = byte(i)
		result[i] = preparedGroupMember{uint32(i), nonce, address}
	}
	return result
}

func TestGroupStorePermanentReservationsOutOfOrderCompletionAndDistribution(t *testing.T) {
	database := databaseFixture(t, WatchOnly)
	store := &groupStore{database}
	ctx := context.Background()
	first, e := store.reserve(ctx, "reserved-first", 0, 0, 0, bytes.Repeat([]byte{1}, 1952), groupReservationOptions{Origin: "WATCH_ONLY"})
	if e != nil {
		t.Fatal(e)
	}
	second, e := store.reserve(ctx, "reserved-second", 0, 0, 1, bytes.Repeat([]byte{2}, 1952), groupReservationOptions{Origin: "WATCH_ONLY"})
	if e != nil {
		t.Fatal(e)
	}
	next, e := store.next(ctx, 0, 0)
	if e != nil || next != 2 {
		t.Fatal(next, e)
	}
	if _, e = store.reserve(ctx, "cannot-reuse-namespace", 0, 0, 1, bytes.Repeat([]byte{3}, 1952), groupReservationOptions{Origin: "WATCH_ONLY"}); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("namespace reuse", e)
	}
	second, e = store.finish(ctx, second.RecordID, storedGroupMembers(t, store, 1, 64), 0, false)
	if e != nil {
		t.Fatal(e)
	}
	first, e = store.finish(ctx, first.RecordID, storedGroupMembers(t, store, 0, 64), 0, false)
	if e != nil {
		t.Fatal(e)
	}
	if first.State != "READY" || second.State != "READY" || first.Sequence >= second.Sequence {
		t.Fatal("original reservation identities changed")
	}
	addresses, e := database.AddressPage(ctx, 0, 128)
	if e != nil || len(addresses) != 128 || !bytes.Equal(addresses[0].Script, storedGroupMembers(t, store, 1, 1)[0].Address.ScriptPubKey()) {
		t.Fatal("completion order did not retain permanent ownership", e)
	}
	issued, e := store.issue(ctx, "customer-permanent-identity", first.RecordID)
	if e != nil {
		t.Fatal(e)
	}
	again, e := store.issue(ctx, "customer-permanent-identity", first.RecordID)
	if e != nil || again.RecordID != issued.RecordID || again.Sequence != issued.Sequence {
		t.Fatal("idempotent distribution", e)
	}
	if _, e = store.issue(ctx, "customer-permanent-identity", second.RecordID); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("distribution retargeted", e)
	}
	first, e = store.metadata(ctx, "retirement-evidence", first.RecordID, nil, true)
	if e != nil || !first.Retired {
		t.Fatal(e)
	}
	if _, e = store.issue(ctx, "new-after-retirement", first.RecordID); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("retired group issued new address", e)
	}
	if old, e := store.issue(ctx, "customer-permanent-identity", first.RecordID); e != nil || old.RecordID != issued.RecordID {
		t.Fatal("retirement erased original distribution", e)
	}
	members, e := store.members(ctx, first.RecordID, -1, 64)
	if e != nil || len(members) != 64 {
		t.Fatal("retirement erased ownership", e)
	}
	groups, e := store.page(ctx, GroupPageOptions{ActiveOnly: true})
	if e != nil || len(groups) != 1 || groups[0].RecordID != second.RecordID {
		t.Fatal("active group view", e)
	}
	path := database.state.db.Path()
	if e = database.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := OpenDatabase(ctx, path, StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	store = &groupStore{reopened}
	if result, e := store.issue(ctx, "customer-permanent-identity", first.RecordID); e != nil || result.RecordID != issued.RecordID {
		t.Fatal("restart lost permanent issuance", e)
	}
	next, e = store.next(ctx, 0, 0)
	if e != nil || next != 2 {
		t.Fatal("restart recycled namespace", next, e)
	}
}

func TestGroupStoreAtomicFinishConflictAndHistoricalOwnershipPreservation(t *testing.T) {
	database := databaseFixture(t, WatchOnly)
	store := &groupStore{database}
	ctx := context.Background()
	group, e := store.reserve(ctx, "owned-group", 0, 2, 0, bytes.Repeat([]byte{5}, 1952), groupReservationOptions{Origin: "WATCH_ONLY"})
	if e != nil {
		t.Fatal(e)
	}
	members := storedGroupMembers(t, store, 3, 64)
	// Real SQLite statement failure halfway through a group must roll back every
	// address/member/scan row while retaining the original reserved namespace.
	e = database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("CREATE TRIGGER qualification_group_interruption BEFORE INSERT ON wallet_group_members WHEN NEW.address_index=32 BEGIN SELECT RAISE(ABORT,'owned qualification'); END")
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = store.finish(ctx, group.RecordID, members, 0, false); e == nil {
		t.Fatal("injected SQL failure was suppressed")
	}
	rows, e := database.AddressPage(ctx, 0, 128)
	if e != nil || len(rows) != 0 {
		t.Fatal("partial group published", len(rows), e)
	}
	reserved, found, e := store.lookup(ctx, group.RecordID)
	if e != nil || !found || reserved.State != "PREPARING" {
		t.Fatal("reserved group identity lost", e)
	}
	e = database.atomic(ctx, true, func(tx *sqlite.Tx) error { _, e := tx.Exec("DROP TRIGGER qualification_group_interruption"); return e })
	if e != nil {
		t.Fatal(e)
	}
	ready, e := store.finish(ctx, group.RecordID, members, 0, false)
	if e != nil {
		t.Fatal(e)
	}
	again, e := store.finish(ctx, group.RecordID, members, 0, false)
	if e != nil || again.Version != ready.Version {
		t.Fatal("identical completion mutated permanent evidence", e)
	}
	conflict := append([]preparedGroupMember(nil), members...)
	conflict[0].Nonce = bytes.Repeat([]byte{99}, 32)
	if _, e = store.finish(ctx, group.RecordID, conflict, 0, false); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("ownership evidence replaced", e)
	}
	label := "owned group label"
	if _, e = store.metadata(ctx, "label", group.RecordID, &label, false); e != nil {
		t.Fatal(e)
	}
	label = "replacement"
	if _, e = store.metadata(ctx, "label", group.RecordID, &label, false); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("immutable action replaced", e)
	}
	rows, e = database.AddressPage(ctx, 0, 128)
	if e != nil || len(rows) != 64 {
		t.Fatal("complete ownership count", e)
	}
}
