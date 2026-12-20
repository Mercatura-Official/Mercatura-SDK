// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func storeFixture(t *testing.T, options ...StoragePolicy) (*Store, Identity) {
	t.Helper()
	if !sqlite.Available() {
		t.Skip("SQLite store requires cgo")
	}
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	policy := StoragePolicy{}
	if len(options) > 0 {
		policy = options[0]
	}
	store, e := OpenStore(context.Background(), filepath.Join(dir, "exchange.sqlite"), policy)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { store.Close() })
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		t.Fatal(e)
	}
	identity, e := NewIdentity("owned-exchange", profile)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.BindInstance(context.Background(), identity); e != nil {
		t.Fatal(e)
	}
	if e = store.BindNode(context.Background(), identity.InstanceID(), NodeBinding{NodeID: "owned-node", Host: "127.0.0.1", Port: 58875, Scheme: "http", Network: profile}); e != nil {
		t.Fatal(e)
	}
	return store, identity
}
func TestExactCanonicalExchangeRecordBoundaries(t *testing.T) {
	value := map[string]any{"é": "日本語😀", "maximum": int64(math.MaxInt64), "minimum": int64(math.MinInt64), "array": []any{true, nil, json.Number("9007199254740993")}}
	text, e := Canonical(value)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(text, `9007199254740993`) || !strings.Contains(text, `\u65e5\u672c\u8a9e\ud83d\ude00`) {
		t.Fatal("exact integer/ASCII canonical behavior")
	}
	copy, e := decoded(text)
	if e != nil {
		t.Fatal(e)
	}
	again, e := Canonical(copy)
	if e != nil || again != text {
		t.Fatal("canonical decode/encode", e)
	}
	for _, invalidValue := range []any{float64(1), float32(1), uint64(math.MaxUint64), json.Number("1.5"), []byte{1, 2}, "secret\x00value", strings.Repeat("a", 4097), map[string]any{strings.Repeat("é", 129): 1}} {
		if _, e := Canonical(invalidValue); !errors.Is(e, sdk.INVALID_RESPONSE_FIELD) {
			t.Fatal("invalid exchange record accepted", e)
		}
	}
	cyclic := map[string]any{}
	cyclic["self"] = cyclic
	if _, e = Canonical(cyclic); e == nil {
		t.Fatal("unbounded recursive record accepted")
	}
}
func TestPermanentExchangeBindingsAndScopeIsolation(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	binding := WalletRegistration{Alias: "watch", NodeID: "owned-node", Wallet: "synthetic-watch", Roles: []string{"monitoring", "deposit", "monitoring"}, Custody: "watch_only"}
	if e := s.BindWallet(ctx, id.InstanceID(), binding); e != nil {
		t.Fatal(e)
	}
	if e := s.BindWallet(ctx, id.InstanceID(), binding); e != nil {
		t.Fatal(e)
	}
	bindings, e := s.Wallets(ctx, id.InstanceID(), "")
	if e != nil || len(bindings) != 1 || len(bindings[0].Roles) != 2 {
		t.Fatal("wallet role registration", e)
	}
	bindings[0].Roles[0] = "modified"
	again, e := s.Wallets(ctx, id.InstanceID(), "watch")
	if e != nil || again[0].Roles[0] != "deposit" {
		t.Fatal("caller mutated binding", e)
	}
	changed := binding
	changed.Wallet = "other-wallet"
	if e = s.BindWallet(ctx, id.InstanceID(), changed); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("wallet binding reassigned", e)
	}
	mainnet, _ := network.New(network.Mainnet, network.Options{})
	wrong, _ := NewIdentity(id.InstanceID(), mainnet)
	if e = s.BindInstance(ctx, wrong); !errors.Is(e, sdk.NETWORK_MISMATCH) {
		t.Fatal("network reassigned", e)
	}
	if e = s.BindNode(ctx, id.InstanceID(), NodeBinding{NodeID: "wrong", Host: "127.0.0.1", Port: 58875, Scheme: "http", Network: mainnet}); !errors.Is(e, sdk.NETWORK_MISMATCH) {
		t.Fatal("node scope bypass", e)
	}
	if e = s.RecordBackup(ctx, id.InstanceID(), "watch", map[string]any{"scope": "owned synthetic verification"}); e != nil {
		t.Fatal(e)
	}
	if _, e = s.RecordOperation(ctx, id.InstanceID(), "owned-node", "spend", "sendrawtransaction", nil); !errors.Is(e, sdk.UNQUALIFIED_COMPATIBILITY) {
		t.Fatal("local store authorized arbitrary financial operation", e)
	}
}
func TestCompetingExchangeWorkersClaimExactlyOneOwner(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	other, e := OpenStore(ctx, s.state.db.Path(), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	details := map[string]any{"units": int64(9007199254740993)}
	if _, e = s.RecordOperation(ctx, id.InstanceID(), "owned-node", "permanent", "observation", details); e != nil {
		t.Fatal(e)
	}
	var workers sync.WaitGroup
	claims := make(chan OperationClaim, 32)
	failures := make(chan error, 32)
	for i := range 32 {
		workers.Go(func() {
			store := s
			if i%2 != 0 {
				store = other
			}
			claim, e := store.Claim(ctx, id.InstanceID(), "permanent")
			if e == nil {
				claims <- claim
			} else if !errors.Is(e, sdk.DUPLICATE_OPERATION) {
				failures <- e
			}
		})
	}
	workers.Wait()
	close(claims)
	close(failures)
	for e := range failures {
		t.Error(e)
	}
	if len(claims) != 1 {
		t.Fatal("overlapping operation claim ownership", len(claims))
	}
	claim := <-claims
	wrong, _ := NewOperationClaim(claim.OperationID(), strings.Repeat("0", 32))
	if e = other.CompleteLocal(ctx, id.InstanceID(), wrong); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("stale worker completed another claim", e)
	}
	if e = s.Suspend(ctx, id.InstanceID(), claim); e != nil {
		t.Fatal(e)
	}
	if e = other.CompleteLocal(ctx, id.InstanceID(), claim); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("suspended operation replayed", e)
	}
	op, found, e := s.Operation(ctx, id.InstanceID(), "permanent")
	if e != nil || !found || op.State() != "RECONCILIATION_REQUIRED" {
		t.Fatal("durable claim state", e)
	}
	history, e := s.History(ctx, id.InstanceID(), "permanent")
	if e != nil || len(history) != 3 || history[2].Current != "RECONCILIATION_REQUIRED" {
		t.Fatal("permanent operation history lost", e)
	}
	if raw, e := json.Marshal(claim); e == nil {
		t.Fatal("claim serialized", string(raw))
	}
	if strings.Contains(fmt.Sprintf("%+v %#v", claim, claim), claim.Token()) {
		t.Fatal("claim disclosed in diagnostics")
	}
	if _, e = other.RecordOperation(ctx, id.InstanceID(), "owned-node", "permanent", "observation", details); e != nil {
		t.Fatal("idempotent permanent operation lost", e)
	}
	if _, e = other.RecordOperation(ctx, id.InstanceID(), "owned-node", "permanent", "observation", map[string]any{"units": int64(1)}); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("permanent operation overwritten", e)
	}
}
func TestExchangeBoundedKeysetPagesAndCapacityQuotas(t *testing.T) {
	policy, e := NewStoragePolicy(StorageOptions{PageSize: 3, MaximumPageSize: 7, MaximumMaterialized: 4, RecordQuotas: map[string]int64{"ex_operations": 17}})
	if e != nil {
		t.Fatal(e)
	}
	s, id := storeFixture(t, policy)
	ctx := context.Background()
	for i := range 17 {
		if _, e = s.RecordOperation(ctx, id.InstanceID(), "owned-node", fmt.Sprintf("record-%02d", i), "observation", map[string]any{"index": i}); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = s.RecordOperation(ctx, id.InstanceID(), "owned-node", "over-quota", "observation", nil); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("operator record quota ignored", e)
	}
	var after PageCursor
	count := 0
	for {
		page, e := s.Page(ctx, Operations, id.InstanceID(), "", PageOptions{After: after})
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range page {
			after = r.Cursor
			count++
		}
		if len(page) < 3 {
			break
		}
	}
	if count != 17 {
		t.Fatal("keyset page lost permanent records", count)
	}
	status, e := s.StorageStatus(ctx)
	if e != nil || status.RecordCounts["ex_operations"] != 17 || status.RecordQuotaUsedPercent["ex_operations"] != 100 || status.Status != "CRITICAL" {
		t.Fatal("exact capacity accounting", e)
	}
	if _, e = s.Page(ctx, Operations, id.InstanceID(), "wallet", PageOptions{}); e == nil {
		t.Fatal("wrong page scope accepted")
	}
}
func TestExchangeEventIntegrityFailurePersistsHoldAndBlocksWork(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	if _, e := s.state.db.Exec(ctx, "UPDATE ex_event_sequence_guard SET high_water=1 WHERE id=1"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.RecordOperation(ctx, id.InstanceID(), "owned-node", "blocked", "observation", nil); !errors.Is(e, sdk.FINANCIAL_READINESS_FAILED) {
		t.Fatal("corrupted event barrier allowed work", e)
	}
	p, e := s.state.db.Query(ctx, "SELECT status FROM ex_event_sequence_guard WHERE id=1", 1)
	if e != nil || len(p.Rows) != 1 || p.Rows[0][0] != "RECONCILIATION_REQUIRED" {
		t.Fatal("wallet-wide event hold not durable", e)
	}
	path := s.state.db.Path()
	s.Close()
	if reopened, e := OpenStore(ctx, path, StoragePolicy{}); e == nil {
		reopened.Close()
		t.Fatal("restart cleared event integrity hold")
	}
}
func TestExistingExchangeEvidenceReadableUnderStoragePressure(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	if _, e := s.RecordOperation(ctx, id.InstanceID(), "owned-node", "retained", "observation", map[string]any{"evidence": "original"}); e != nil {
		t.Fatal(e)
	}
	path := s.state.db.Path()
	s.Close()
	minimum := int64(math.MaxInt64)
	policy, e := NewStoragePolicy(StorageOptions{MinimumFreeBytes: &minimum})
	if e != nil {
		t.Fatal(e)
	}
	reopened, e := OpenStore(ctx, path, policy)
	if e != nil {
		t.Fatal("pressure hid retained financial evidence", e)
	}
	defer reopened.Close()
	if _, found, e := reopened.Operation(ctx, id.InstanceID(), "retained"); e != nil || !found {
		t.Fatal("retained operation unreadable", e)
	}
	if _, e = reopened.RecordOperation(ctx, id.InstanceID(), "owned-node", "blocked-write", "observation", nil); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("storage pressure allowed mutation", e)
	}
}
