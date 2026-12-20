// SPDX-License-Identifier: MIT
package events

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

func eventFixture(t *testing.T, pending int) (*Store, string, Identity) {
	t.Helper()
	if !sqlite.Available() {
		t.Skip("durable event SQLite requires cgo")
	}
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		t.Fatal(e)
	}
	endpoint, e := rpc.NewEndpoint(profile, rpc.EndpointOptions{PrivateTunnel: true})
	if e != nil {
		t.Fatal(e)
	}
	identity, e := StreamIdentity(endpoint, "owned-source", "chain")
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "events.sqlite")
	store, e := OpenStore(context.Background(), path, identity, StoragePolicy{MaximumPending: pending})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { store.Close() })
	return store, path, identity
}
func TestEventPermanentIdentityReplayAcknowledgementAndRestart(t *testing.T) {
	s, path, identity := eventFixture(t, 4)
	ctx := context.Background()
	for _, consumer := range []string{"a", "b"} {
		if e := s.Subscribe(ctx, consumer); e != nil {
			t.Fatal(e)
		}
	}
	snapshot, e := s.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(ctx, snapshot, []PendingEvent{{"BLOCK_CONNECTED", map[string]any{"height": 1, "exact_units": json.Number("9007199254740993")}}, {"CHAIN_TIP_CHANGED", map[string]any{"height": 1}}}); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Read(ctx, "a", 2)
	if e != nil || len(rows) != 2 || rows[0].Replay || rows[0].Sequence != "1" {
		t.Fatal(rows, e)
	}
	if e = s.Acknowledge(ctx, "a", "2"); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("out-of-order acknowledgment accepted", e)
	}
	if e = s.Acknowledge(ctx, "a", "1"); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := OpenStore(ctx, path, identity, StoragePolicy{MaximumPending: 4})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	again, e := reopened.Read(ctx, "a", 2)
	if e != nil || len(again) != 1 || again[0].ID != rows[1].ID || !again[0].Replay || string(again[0].ExactBody()) != string(rows[1].ExactBody()) {
		t.Fatal("restart changed original event", e)
	}
	other, e := reopened.Read(ctx, "b", 2)
	if e != nil || len(other) != 2 || other[0].ID != rows[0].ID || other[0].Replay {
		t.Fatal("independent consumer identity", e)
	}
	payload, e := other[0].Payload()
	if e != nil || payload["exact_units"].(json.Number).String() != "9007199254740993" {
		t.Fatal("exact integer lost", e)
	}
	if e = reopened.Acknowledge(ctx, "a", "1"); e != nil {
		t.Fatal("idempotent ack", e)
	}
}
func TestEventCapacityAndStaleRevisionRollbackWithoutSequenceReuse(t *testing.T) {
	s, _, _ := eventFixture(t, 1)
	ctx := context.Background()
	if e := s.Subscribe(ctx, "consumer"); e != nil {
		t.Fatal(e)
	}
	snapshot, e := s.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	one := []PendingEvent{{"TIP", map[string]any{}}}
	if e = s.Commit(ctx, snapshot, one); e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(ctx, snapshot, one); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("stale producer committed", e)
	}
	next, e := s.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(ctx, next, one); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("outbox capacity not enforced", e)
	}
	rows, e := s.Read(ctx, "consumer", 1)
	if e != nil || len(rows) != 1 || rows[0].Sequence != "1" {
		t.Fatal(e)
	}
	if e = s.Acknowledge(ctx, "consumer", "1"); e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(ctx, next, one); e != nil {
		t.Fatal("rolled back revision or sequence was consumed", e)
	}
	rows, e = s.Read(ctx, "consumer", 1)
	if e != nil || len(rows) != 1 || rows[0].Sequence != "2" {
		t.Fatal(e)
	}
}
func TestEventSequenceUnsigned64BoundaryAndGapDetection(t *testing.T) {
	s, _, _ := eventFixture(t, 4)
	ctx := context.Background()
	if e := s.Subscribe(ctx, "consumer"); e != nil {
		t.Fatal(e)
	}
	start := uint64(math.MaxUint64 - 1)
	if e := s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		snapshot, e := snapshot(tx)
		if e != nil {
			return e
		}
		snapshot.State["sequence"] = start
		raw, e := encode(snapshot.State, 4<<20)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE event_state SET value=?", raw); e != nil {
			return e
		}
		_, e = tx.Exec("UPDATE subscriptions SET acknowledged=?,delivered=?", sequenceKey(start), sequenceKey(start))
		return e
	}); e != nil {
		t.Fatal(e)
	}
	state, e := s.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(ctx, state, []PendingEvent{{"MAXIMUM_SEQUENCE", map[string]any{}}}); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Read(ctx, "consumer", 1)
	if e != nil || len(rows) != 1 || rows[0].Sequence != strconv.FormatUint(math.MaxUint64, 10) {
		t.Fatal("uint64 event sequence truncated", e)
	}
	if e = s.Acknowledge(ctx, "consumer", rows[0].Sequence); e != nil {
		t.Fatal(e)
	}
	state, e = s.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(ctx, state, []PendingEvent{{"WRAPPED", map[string]any{}}}); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("sequence wrapped", e)
	}
}
func TestEventMissingSequenceAndChangedIdentityFailClosed(t *testing.T) {
	s, path, identity := eventFixture(t, 4)
	ctx := context.Background()
	if e := s.Subscribe(ctx, "consumer"); e != nil {
		t.Fatal(e)
	}
	state, e := s.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(ctx, state, []PendingEvent{{"FIRST", map[string]any{}}, {"SECOND", map[string]any{}}}); e != nil {
		t.Fatal(e)
	}
	if e = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("DELETE FROM event_log WHERE sequence=?", sequenceKey(1))
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Read(ctx, "consumer", 2); !errors.Is(e, sdk.STORAGE_ERROR) {
		t.Fatal("missing permanent event silently skipped", e)
	}
	s.Close()
	value, e := identity.Record()
	if e != nil {
		t.Fatal(e)
	}
	value["source_id"] = "another-source"
	text, e := encode(value, 4096)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = OpenStore(ctx, path, Identity{text}, StoragePolicy{}); !errors.Is(e, sdk.NETWORK_MISMATCH) {
		t.Fatal("foreign stream silently adopted", e)
	}
}

func TestEventDeliveryRejectsCorruptFullEnvelopeAndPreservesConsumer(t *testing.T) {
	for _, field := range []string{"schema_version", "genesis_hash", "source_id", "stream_id", "source_type", "observed_at", "payload", "event_id", "unexpected"} {
		t.Run(field, func(t *testing.T) {
			store, _, _ := eventFixture(t, 4)
			ctx := context.Background()
			if e := store.Subscribe(ctx, "consumer"); e != nil {
				t.Fatal(e)
			}
			state, e := store.Snapshot(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if e = store.Commit(ctx, state, []PendingEvent{{"ORIGINAL", map[string]any{"exact_units": "9007199254740993"}}}); e != nil {
				t.Fatal(e)
			}
			e = store.atomic(ctx, true, func(tx *sqlite.Tx) error {
				row, e := one(tx, "SELECT value FROM event_log WHERE sequence=?", sequenceKey(1))
				if e != nil {
					return e
				}
				value, e := object(row[0].(string), 263168)
				if e != nil {
					return e
				}
				switch field {
				case "schema_version":
					value[field] = int64(2)
				case "genesis_hash":
					value[field] = "another-genesis"
				case "source_id":
					value[field] = "foreign-source"
				case "stream_id":
					value[field] = "foreign-stream"
				case "source_type":
					value[field] = "UNIDENTIFIED"
				case "observed_at":
					value[field] = int64(-1)
				case "payload":
					value[field] = nil
				case "event_id":
					value[field] = "GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG"
				case "unexpected":
					value[field] = true
				}
				text, e := encode(value, 263168)
				if e != nil {
					return e
				}
				_, e = tx.Exec("UPDATE event_log SET value=? WHERE sequence=?", text, sequenceKey(1))
				return e
			})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = store.Read(ctx, "consumer", 1); !errors.Is(e, sdk.STORAGE_ERROR) {
				t.Fatal("corrupt envelope delivered", field, e)
			}
			e = store.atomic(ctx, false, func(tx *sqlite.Tx) error {
				row, e := one(tx, "SELECT delivered,attempts FROM subscriptions WHERE id='consumer'")
				if e != nil {
					return e
				}
				sequence, e := sequenceNumber(row[0])
				if e != nil {
					return e
				}
				if sequence != 0 || row[1] != int64(0) {
					return storageError()
				}
				return nil
			})
			if e != nil {
				t.Fatal("rejected envelope advanced consumer", e)
			}
		})
	}
}
