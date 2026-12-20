// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

func TestNativeGroupLifecycleCanonicalRecordsAndIndependentMonitoringPin(t *testing.T) {
	library := walletNative(t)
	owned := encryptedFixture(t, library, 0)
	ctx := context.Background()
	manager, e := NewGroupManager(owned.state.database, GroupManagerOptions{Wallet: owned})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = manager.Create(ctx, "unauthorized", GroupCreateOptions{}); !errors.Is(e, sdk.AMBIGUOUS_BROADCAST) {
		t.Fatal("group authority", e)
	}
	if _, e = manager.Create(ctx, "locked", GroupCreateOptions{Authorize: true}); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("locked derivation", e)
	}
	if e = owned.Unlock(ctx, []byte("owned synthetic password")); e != nil {
		t.Fatal(e)
	}
	groups := make([]WalletGroup, 3)
	for purpose := range groups {
		groups[purpose], e = manager.Create(ctx, fmt.Sprint("purpose-", purpose), GroupCreateOptions{Purpose: uint32(purpose), Authorize: true})
		if e != nil {
			t.Fatal(e)
		}
		members, e := manager.store.members(ctx, groups[purpose].RecordID(), -1, 64)
		if e != nil || len(members) != 64 {
			t.Fatal("complete permanent ownership", e)
		}
	}
	again, e := manager.Create(ctx, "purpose-0", GroupCreateOptions{Authorize: true})
	if e != nil || again.RecordID() != groups[0].RecordID() {
		t.Fatal("group idempotence", e)
	}
	if _, e = manager.Create(ctx, "purpose-0", GroupCreateOptions{Purpose: 1, Authorize: true}); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("group retargeted", e)
	}
	renamed, e := manager.Label(ctx, "label", groups[0], "owned group", true)
	if e != nil {
		t.Fatal(e)
	}
	retired, e := manager.Retire(ctx, "retire", renamed, true)
	if e != nil || !retired.Record().Retired {
		t.Fatal(e)
	}
	if current, e := manager.Inspect(ctx, groups[0]); e != nil || !current.Record().Retired {
		t.Fatal("stale reference lost retirement", e)
	}
	forged := groups[0]
	forged.walletID = "40000000-0000-4000-8000-000000000001"
	if _, e = manager.Inspect(ctx, forged); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("wallet scope substitution", e)
	}
	records, e := manager.PublicRecords(ctx, true)
	if e != nil || len(records.Entries()) != 192 {
		t.Fatal("complete canonical public export", e)
	}
	certificate, locator, e := manager.MonitoringCertificate(ctx, records, true)
	if e != nil || locator.Account != 0 || locator.Branch != 1 {
		t.Fatal("native monitoring locator", locator, e)
	}
	key, found, e := owned.state.database.KeyRecord(ctx, "mw.monitoring-signer.v1")
	if e != nil || !found || key.Index != locator.Index {
		t.Fatal("monitoring locator not permanent", e)
	}
	trusted := unhexWallet(t, key.Commitment)
	if e = certificate.Verify(ctx, records, library, trusted); e != nil {
		t.Fatal("actual native records/certificate compatibility", e)
	}
	watchDB := databaseFixture(t, WatchOnly)
	watch, e := NewGroupManager(watchDB, GroupManagerOptions{Native: library})
	if e != nil {
		t.Fatal(e)
	}
	capabilities, e := watch.Capabilities(ctx)
	if e != nil || len(capabilities) != 7 || !capabilities["monitoring_import"] || !capabilities["public_inspection"] || watch.wallet != nil || capabilities["private_custody"] {
		t.Fatal("watch controller retained private owner")
	}
	if _, e = NewGroupManager(watchDB, GroupManagerOptions{Wallet: owned}); e == nil {
		t.Fatal("watch construction adopted private wallet")
	}
	if e = watch.TrustMonitoringSigner(ctx, "independent-pin", trusted, shaHex([]byte("owned independently verified pin")), nil, true); e != nil {
		t.Fatal(e)
	}
	if _, e = watch.Create(ctx, "watch-private-creation", GroupCreateOptions{Authorize: true}); !errors.Is(e, sdk.WALLET_CAPABILITY_UNAVAILABLE) {
		t.Fatal("watch private group derivation", e)
	}
	if e = owned.Lock(); e != nil {
		t.Fatal(e)
	}
	if _, e = manager.PublicRecords(ctx, true); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("locked master MAC authority", e)
	}
	if page, e := manager.Page(ctx, GroupPageOptions{}); e != nil || len(page) != 3 {
		t.Fatal("locking erased public records", e)
	}
}

func unhexWallet(t *testing.T, value string) []byte {
	t.Helper()
	v, e := hex.DecodeString(value)
	if e != nil {
		t.Fatal(e)
	}
	return v
}

func reserveNativeGroupForCompletion(t *testing.T, manager *GroupManager, operation string, index uint32) (StoredGroup, []preparedGroupMember, int64) {
	t.Helper()
	var result StoredGroup
	var members []preparedGroupMember
	var generation int64
	e := manager.wallet.withCustody(context.Background(), func(ctx context.Context, use custodyUse) error {
		generation = use.generation
		return use.session.withMaster(ctx, func(ctx context.Context, master *native.MasterSeed, session sessionUse) error {
			genesis, e := native.GenesisFromNetwork(manager.database.state.identity.Network())
			if e != nil {
				return e
			}
			secret, public, e := master.DeriveMercaWeave(ctx, genesis, 0, 0, index, native.SecretOptions{})
			if e != nil {
				return e
			}
			defer secret.Close()
			defer public.Close()
			exported, e := public.Export(ctx)
			if e != nil {
				return e
			}
			result, e = manager.store.reserve(ctx, operation, 0, 0, index, exported, groupReservationOptions{Generation: generation})
			if e != nil {
				return e
			}
			for position := uint32(0); position < 64; position++ {
				nonce, e := master.AddressNonce(ctx, genesis, 0, 0, index, position)
				if e != nil {
					return e
				}
				program, e := public.MercaWeaveCommitment(ctx, genesis, nonce)
				if e != nil {
					return e
				}
				address, e := addresses.New(manager.database.state.identity.Network(), 3, program)
				if e != nil {
					return e
				}
				members = append(members, preparedGroupMember{position, nonce, address})
			}
			return nil
		})
	})
	if e != nil {
		t.Fatal(e)
	}
	return result, members, generation
}

func TestCompetingNativeHandlesCanonicalExportAfterOutOfOrderCompletion(t *testing.T) {
	library := walletNative(t)
	first := encryptedFixture(t, library, 0)
	ctx := context.Background()
	password := []byte("owned synthetic password")
	if e := first.Unlock(ctx, password); e != nil {
		t.Fatal(e)
	}
	otherDB, e := OpenDatabase(ctx, first.state.database.state.db.Path(), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	second, e := OpenEncrypted(ctx, otherDB, library, EncryptedOptions{})
	if e != nil {
		otherDB.Close()
		t.Fatal(e)
	}
	defer second.Close()
	if e = second.Unlock(ctx, password); e != nil {
		t.Fatal(e)
	}
	one, e := NewGroupManager(first.state.database, GroupManagerOptions{Wallet: first})
	if e != nil {
		t.Fatal(e)
	}
	two, e := NewGroupManager(otherDB, GroupManagerOptions{Wallet: second})
	if e != nil {
		t.Fatal(e)
	}
	a, am, ag := reserveNativeGroupForCompletion(t, one, "reserved-first", 0)
	b, bm, bg := reserveNativeGroupForCompletion(t, two, "reserved-second", 1)
	if _, e = two.store.finish(ctx, b.RecordID, bm, bg, false); e != nil {
		t.Fatal(e)
	}
	if _, e = one.store.finish(ctx, a.RecordID, am, ag, false); e != nil {
		t.Fatal(e)
	}
	addresses, e := first.state.database.AddressPage(ctx, 0, 128)
	if e != nil || len(addresses) != 128 || !bytes.Equal(addresses[0].Script, bm[0].Address.ScriptPubKey()) || !bytes.Equal(addresses[64].Script, am[0].Address.ScriptPubKey()) {
		t.Fatal("qualification did not create actual out-of-order ownership", e)
	}
	records, e := one.PublicRecords(ctx, true)
	if e != nil {
		t.Fatal("canonical bounded export inherited Python order defect", e)
	}
	entries := records.Entries()
	if len(entries) != 128 {
		t.Fatal("ownership records omitted")
	}
	for i, entry := range entries {
		if entry.Group() != uint32(i/64) || entry.Position() != uint32(i%64) {
			t.Fatal("reservation/member order", i)
		}
	}
	e = first.state.session.withMaster(ctx, func(ctx context.Context, master *native.MasterSeed, use sessionUse) error {
		return records.VerifyPrivate(ctx, master, mercaweave.PrivateRecordOptions{})
	})
	if e != nil {
		t.Fatal(e)
	}
	var workers sync.WaitGroup
	failures := make(chan error, 4)
	for i := 0; i < 4; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			manager := one
			if i%2 != 0 {
				manager = two
			}
			_, e := manager.Create(ctx, fmt.Sprint("competing-", i), GroupCreateOptions{Authorize: true})
			failures <- e
		}(i)
	}
	workers.Wait()
	close(failures)
	for e := range failures {
		if e != nil {
			t.Fatal("competing group namespace", e)
		}
	}
	complete, e := one.PublicRecords(ctx, true)
	if e != nil || len(complete.Entries()) != 384 {
		t.Fatal("concurrent group export lost ownership", e)
	}
	for i, entry := range complete.Entries() {
		if entry.Group() != uint32(i/64) || entry.Position() != uint32(i%64) {
			t.Fatal("concurrent canonical order", i)
		}
	}
	owners, e := first.state.database.AddressPage(ctx, 0, 512)
	if e != nil || len(owners) != 384 {
		t.Fatal("permanent complete ownership", e)
	}
}
