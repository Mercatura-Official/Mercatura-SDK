// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

func TestGroupCanonicalExport4096RowsAndSentinelPreserveAllPermanentOwnership(t *testing.T) {
	library := walletNative(t)
	wallet := encryptedFixture(t, library, 0)
	ctx := context.Background()
	if e := wallet.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	manager, e := NewGroupManager(wallet.state.database, GroupManagerOptions{Wallet: wallet})
	if e != nil {
		t.Fatal(e)
	}
	// Storage-only synthetic commitments isolate the indexed export/sentinel
	// behavior. A MAC over stored bytes is not a claim of deterministic ownership;
	// native private/group recovery validates that separately in other tests.
	for group := byte(0); group < 65; group++ {
		public := bytes.Repeat([]byte{group + 1}, 1952)
		stored, e := manager.store.reserve(ctx, "capacity-"+decimalPosition(uint32(group)), 0, 0, uint32(group), public, groupReservationOptions{Generation: 1})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = manager.store.finish(ctx, stored.RecordID, storedGroupMembers(t, manager.store, group, 64), 1, false); e != nil {
			t.Fatal(e)
		}
		if group == 63 {
			records, e := manager.PublicRecords(ctx, true)
			if e != nil || len(records.Entries()) != 4096 {
				t.Fatal("exact canonical record bound", e)
			}
			encoded, e := records.Encode()
			if e != nil || len(encoded) != 8179815 {
				t.Fatal("exact portable byte bound", len(encoded), e)
			}
		}
	}
	if _, e = manager.PublicRecords(ctx, true); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("4097 sentinel silently omitted ownership", e)
	}
	groups, e := manager.Page(ctx, GroupPageOptions{Limit: 128})
	if e != nil || len(groups) != 65 {
		t.Fatal("export limit became lifetime record ceiling", len(groups), e)
	}
	for _, group := range groups {
		members, e := manager.store.members(ctx, group.RecordID(), -1, 64)
		if e != nil || len(members) != 64 {
			t.Fatal("bounded export deleted permanent records", e)
		}
	}
}
