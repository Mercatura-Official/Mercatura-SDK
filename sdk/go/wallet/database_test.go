// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func databaseFixture(t *testing.T, kind Kind) *Database {
	t.Helper()
	if !sqlite.Available() {
		t.Skip("independent durable storage requires cgo")
	}
	id, e := uuid()
	if e != nil {
		t.Fatal(e)
	}
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		t.Fatal(e)
	}
	root := ""
	if kind == Private || kind == OfflineSigner {
		root = strings.Repeat("01", 32)
	}
	identity, e := NewIdentity(id, kind, profile, root)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	db, e := CreateDatabase(context.Background(), filepath.Join(dir, "wallet.sqlite"), identity, StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func TestImmutablePublicWalletIdentityAcrossNetworksAndCustody(t *testing.T) {
	for _, name := range []network.Name{network.Mainnet, network.Testnet, network.Regtest, network.Signet} {
		for _, kind := range []Kind{Private, WatchOnly, OfflineSigner, RPCBacked} {
			t.Run(string(name)+"/"+string(kind), func(t *testing.T) {
				profile, e := network.New(name, network.Options{})
				if e != nil {
					t.Fatal(e)
				}
				root := ""
				if kind == Private || kind == OfflineSigner {
					root = strings.Repeat("ab", 32)
				}
				id, e := NewIdentity("40000000-0000-4000-8000-000000000008", kind, profile, root)
				if e != nil {
					t.Fatal(e)
				}
				encoded, e := id.Encode()
				if e != nil {
					t.Fatal(e)
				}
				decoded, e := DecodeIdentity(encoded)
				if e != nil || !decoded.Equal(id) {
					t.Fatal("canonical identity roundtrip", e)
				}
				copy, e := id.Record()
				if e != nil {
					t.Fatal(e)
				}
				copy["kind"] = "MUTATED"
				again, _ := id.Encode()
				if again != encoded {
					t.Fatal("identity mutated through record")
				}
				if _, e = DecodeIdentity(" " + encoded); !errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
					t.Fatal("noncanonical identity accepted", e)
				}
			})
		}
	}
}
func TestWalletDatabaseCreateOpenAndAliasClose(t *testing.T) {
	d := databaseFixture(t, WatchOnly)
	identity, e := d.Identity()
	if e != nil {
		t.Fatal(e)
	}
	path := d.state.db.Path()
	if duplicate, e := CreateDatabase(context.Background(), path, identity, StoragePolicy{}); e == nil {
		duplicate.Close()
		t.Fatal("duplicate creation replaced identity")
	}
	alias := *d
	if e = alias.Close(); e != nil {
		t.Fatal(e)
	}
	if !d.Closed() {
		t.Fatal("close did not revoke alias")
	}
	if _, e = d.Identity(); !errors.Is(e, sdk.WALLET_NOT_LOADED) {
		t.Fatal("closed identity returned", e)
	}
	reopened, e := OpenDatabase(context.Background(), path, StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	actual, e := reopened.Identity()
	if e != nil || !actual.Equal(identity) {
		t.Fatal("reopen reassigned identity", e)
	}
	status, e := reopened.StorageStatus(context.Background())
	if e != nil || status.SchemaVersion != 16 || status.Status != "OK" || status.UsedPercentKnown {
		t.Fatal("storage readiness/capacity misclassified", e)
	}
}
func TestConcurrentWalletCoordinatesAndPermanentIdempotency(t *testing.T) {
	d := databaseFixture(t, Private)
	other, e := OpenDatabase(context.Background(), d.state.db.Path(), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	var workers sync.WaitGroup
	failures := make(chan error, 64)
	for i := range 64 {
		workers.Go(func() {
			handle := d
			if i%2 != 0 {
				handle = other
			}
			if e := handle.ReserveKey(context.Background(), fmt.Sprintf("permanent-%03d", i), 0, 0); e != nil {
				failures <- e
			}
		})
	}
	workers.Wait()
	close(failures)
	for e := range failures {
		t.Error(e)
	}
	var after int64
	coordinates := map[uint32]bool{}
	for {
		page, e := d.KeyPage(context.Background(), after, 7)
		if e != nil {
			t.Fatal(e)
		}
		for _, record := range page {
			if coordinates[record.Index] || record.State != "PENDING" {
				t.Fatal("duplicate or fabricated coordinate")
			}
			coordinates[record.Index] = true
			after = record.Sequence
		}
		if len(page) < 7 {
			break
		}
	}
	if len(coordinates) != 64 {
		t.Fatal("reservation lost", len(coordinates))
	}
	if e = d.ReserveKey(context.Background(), "permanent-000", 0, 0); e != nil {
		t.Fatal(e)
	}
	if e = d.ReserveKey(context.Background(), "permanent-000", 1, 0); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("idempotency identity changed", e)
	}
	if e = d.ReserveKey(context.Background(), "last", 0, 0); e != nil {
		t.Fatal(e)
	}
	last, found, e := d.KeyRecord(context.Background(), "last")
	if e != nil || !found || last.Index != 64 {
		t.Fatal("repeated reservation consumed a coordinate", e)
	}
}
func TestEncryptedVaultGenerationFencesCompetingWalletHandles(t *testing.T) {
	d := databaseFixture(t, Private)
	ctx := context.Background()
	recordID, e := uuid()
	if e != nil {
		t.Fatal(e)
	}
	old := bytes.Repeat([]byte{1}, 124)
	master := bytes.Repeat([]byte{2}, 88)
	if e = d.InitializeVault(ctx, recordID, old, master); e != nil {
		t.Fatal(e)
	}
	other, e := OpenDatabase(ctx, d.state.db.Path(), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	if e = d.ReserveImport(ctx, "import", 1); e != nil {
		t.Fatal(e)
	}
	public := bytes.Repeat([]byte{3}, 1952)
	commitment := strings.Repeat("04", 32)
	cipher := bytes.Repeat([]byte{5}, 88)
	if e = d.FinishEncryptedImport(ctx, "import", public, commitment, cipher, 1); e != nil {
		t.Fatal(e)
	}
	key, found, e := d.KeyRecord(ctx, "import")
	if e != nil || !found {
		t.Fatal(e)
	}
	copied, e := d.EncryptedImport(ctx, key.Sequence)
	if e != nil || !bytes.Equal(copied, cipher) {
		t.Fatal("encrypted import lost", e)
	}
	copied[0] ^= 1
	again, e := d.EncryptedImport(ctx, key.Sequence)
	if e != nil || !bytes.Equal(again, cipher) {
		t.Fatal("cipher storage mutable from caller", e)
	}
	newWrapped := bytes.Repeat([]byte{6}, 124)
	if e = other.RewrapVault(ctx, 1, old, newWrapped); e != nil {
		t.Fatal(e)
	}
	if e = d.RequireGeneration(ctx, 1); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("stale custody generation authorized", e)
	}
	if e = d.ReserveImport(ctx, "stale-import", 1); !errors.Is(e, sdk.WALLET_LOCKED) {
		t.Fatal("stale import authorized", e)
	}
	if e = d.RewrapVault(ctx, 1, old, bytes.Repeat([]byte{7}, 124)); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("stale password replacement authorized", e)
	}
	vault, found, e := d.Vault(ctx)
	if e != nil || !found || vault.Generation != 2 || !bytes.Equal(vault.WrappedKey, newWrapped) || !bytes.Equal(vault.MasterCipher, master) {
		t.Fatal("custody bytes/generation changed", e)
	}
	if e = d.RequireGeneration(ctx, 2); e != nil {
		t.Fatal(e)
	}
}
func TestPermanentReceivingOwnershipAndBoundedIndexedPages(t *testing.T) {
	d := databaseFixture(t, WatchOnly)
	ctx := context.Background()
	id, _ := d.Identity()
	var first AddressRecord
	for i := range 129 {
		program := make([]byte, 32)
		binary.LittleEndian.PutUint32(program, uint32(i))
		address, e := addresses.New(id.Network(), 2, program)
		if e != nil {
			t.Fatal(e)
		}
		record, e := d.RegisterAddress(ctx, fmt.Sprintf("receiving-%03d", i), address, AddressRegistration{})
		if e != nil {
			t.Fatal(e)
		}
		if i == 0 {
			first = record
			repeat, e := d.RegisterAddress(ctx, "receiving-000", address, AddressRegistration{})
			if e != nil || repeat.RecordID != record.RecordID || repeat.Sequence != record.Sequence {
				t.Fatal("idempotent issuance changed permanent identity", e)
			}
			if _, e = d.RegisterAddress(ctx, "different-operation", address, AddressRegistration{}); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
				t.Fatal("duplicate script ownership", e)
			}
		}
	}
	page, e := d.AddressPage(ctx, 0, 128)
	if e != nil || len(page) != 128 {
		t.Fatal("bounded address page", e)
	}
	next, e := d.AddressPage(ctx, page[127].Sequence, 128)
	if e != nil || len(next) != 1 {
		t.Fatal("keyset continuation", e)
	}
	page[0].Script[0] ^= 1
	stored, found, e := d.AddressLookup(ctx, first.Script)
	if e != nil || !found || stored.RecordID != first.RecordID {
		t.Fatal("caller mutated permanent record", e)
	}
	e = d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		p, e := tx.Query("EXPLAIN QUERY PLAN SELECT "+addressColumns+" FROM wallet_addresses WHERE sequence>? ORDER BY sequence LIMIT ?", 8, int64(0), 128)
		if e != nil {
			return e
		}
		indexed := false
		for _, r := range p.Rows {
			if text, ok := r[3].(string); ok && strings.Contains(text, "INTEGER PRIMARY KEY") {
				indexed = true
			}
		}
		if !indexed {
			t.Fatal("routine page lacks keyset index")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}
func TestWatchOnlyStorageCannotIssuePrivateOwnedAddress(t *testing.T) {
	d := databaseFixture(t, WatchOnly)
	id, _ := d.Identity()
	address, e := addresses.New(id.Network(), 2, make([]byte, 32))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.RegisterAddress(context.Background(), "private-preview", address, AddressRegistration{Origin: Derived, KeySequence: 1, Generation: 1}); !errors.Is(e, sdk.WALLET_CAPABILITY_UNAVAILABLE) {
		t.Fatal("watch-only private issuance", e)
	}
}
func TestDatabaseCloseDrainsAndRevokesSubsequentOperations(t *testing.T) {
	d := databaseFixture(t, WatchOnly)
	started, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- d.atomic(context.Background(), false, func(tx *sqlite.Tx) error { close(started); <-release; _, e := tx.Query("SELECT 1", 1); return e })
	}()
	<-started
	closed := make(chan error, 1)
	go func() { closed <- d.Close() }()
	select {
	case <-closed:
		t.Fatal("Close abandoned accepted work")
	case <-time.After(10 * time.Millisecond):
	}
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if e := <-closed; e != nil {
		t.Fatal(e)
	}
	if _, e := d.StorageStatus(context.Background()); !errors.Is(e, sdk.WALLET_NOT_LOADED) {
		t.Fatal("closed database still authorizes operations", e)
	}
}
