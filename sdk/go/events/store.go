// SPDX-License-Identifier: MIT
package events

import (
	"context"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"slices"
	"strconv"
	"sync"
	"time"
)

const eventApplicationID = 0x4d434145

var eventSchema = []string{
	"CREATE TABLE event_state (id INTEGER PRIMARY KEY CHECK(id=1), identity TEXT NOT NULL, revision INTEGER NOT NULL, value TEXT NOT NULL)",
	"CREATE TABLE event_log (sequence BLOB PRIMARY KEY, value TEXT NOT NULL, timestamp INTEGER NOT NULL)",
	"CREATE TABLE subscriptions (id TEXT PRIMARY KEY, acknowledged BLOB NOT NULL, delivered BLOB NOT NULL, attempts INTEGER NOT NULL, active INTEGER NOT NULL)",
	"CREATE TABLE event_delivery (subscription TEXT NOT NULL, sequence BLOB NOT NULL, attempts INTEGER NOT NULL, outcome TEXT NOT NULL, PRIMARY KEY(subscription,sequence))",
	"CREATE INDEX subscriptions_active ON subscriptions(active,id)",
	"CREATE INDEX subscriptions_acknowledged ON subscriptions(acknowledged)",
}

type StoragePolicy struct {
	MaximumPending       int
	MaximumDatabaseBytes int64
	MinimumFreeBytes     *uint64
	BusyTimeout          *time.Duration
	OperationTimeout     time.Duration
	CacheKiB             int
}

// Store owns a dedicated trusted private local SQLite event database. Zero is
// closed; aliases share ownership. Close drains operations. The Go-specific
// application identity/schema does not claim direct live Python/TypeScript DB
// interchange; exact portable event and checkpoint representations are shared.
type Store struct{ state *storeState }
type storeState struct {
	mu             sync.RWMutex
	closed         bool
	db             *sqlite.DB
	identity       Identity
	maximumPending int
	timeout        time.Duration
}

func one(tx *sqlite.Tx, query string, args ...any) ([]any, error) {
	p, e := tx.Query(query, 1, args...)
	if e != nil {
		return nil, e
	}
	if p.More {
		return nil, storageError()
	}
	if len(p.Rows) == 0 {
		return nil, nil
	}
	return p.Rows[0], nil
}
func OpenStore(ctx context.Context, path string, identity Identity, policy StoragePolicy) (*Store, error) {
	if e := checkContext(ctx); e != nil {
		return nil, e
	}
	if !identity.Valid() {
		return nil, invalid()
	}
	if policy.MaximumPending == 0 {
		policy.MaximumPending = 4096
	}
	if policy.MaximumPending < 1 || policy.MaximumPending > 4096 || policy.MaximumDatabaseBytes != 0 && policy.MaximumDatabaseBytes < 1<<20 {
		return nil, invalid()
	}
	options := sqlite.DefaultOptions()
	options.MaximumDatabaseBytes = policy.MaximumDatabaseBytes
	options.MaximumValueBytes = 4 << 20
	options.MaximumQueryBytes = 16 << 20
	if policy.MinimumFreeBytes != nil {
		options.MinimumFreeBytes = *policy.MinimumFreeBytes
		options.AllowZeroMinimumFree = true
	}
	if policy.BusyTimeout != nil {
		if *policy.BusyTimeout < 0 || *policy.BusyTimeout > time.Minute {
			return nil, invalid()
		}
		options.BusyMilliseconds = int(*policy.BusyTimeout / time.Millisecond)
		options.NoBusyWait = *policy.BusyTimeout == 0
	}
	if policy.OperationTimeout != 0 {
		options.Timeout = policy.OperationTimeout
	}
	if options.Timeout <= 0 || options.Timeout > 24*time.Hour {
		return nil, invalid()
	}
	if policy.CacheKiB != 0 {
		options.CacheKiB = policy.CacheKiB
	}
	db, e := sqlite.Open(ctx, path, options)
	if e != nil {
		return nil, e
	}
	store := &Store{&storeState{db: db, identity: identity, maximumPending: policy.MaximumPending, timeout: options.Timeout}}
	e = store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		version, e := one(tx, "PRAGMA user_version")
		if e != nil {
			return e
		}
		application, e := one(tx, "PRAGMA application_id")
		if e != nil {
			return e
		}
		if len(version) != 1 || len(application) != 1 {
			return storageError()
		}
		if version[0] == int64(0) && application[0] == int64(0) {
			objects, e := tx.Query("SELECT name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' LIMIT 1", 1)
			if e != nil {
				return e
			}
			if len(objects.Rows) != 0 {
				return storageError()
			}
			for _, statement := range eventSchema {
				if _, e = tx.Exec(statement); e != nil {
					return e
				}
			}
			value, e := encode(map[string]any{"format_version": 1, "checkpoint": nil, "history": map[string]any{}, "transactions": map[string]any{}, "sequence": 0}, 4<<20)
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO event_state VALUES (1,?,0,?)", identity.record, value); e != nil {
				return e
			}
			if _, e = tx.Exec("PRAGMA application_id=1296253253"); e != nil {
				return e
			}
			if _, e = tx.Exec("PRAGMA user_version=1"); e != nil {
				return e
			}
		} else if version[0] != int64(1) || application[0] != int64(eventApplicationID) {
			return storageError()
		}
		objects, e := tx.Query("SELECT sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%'", len(eventSchema))
		if e != nil {
			return e
		}
		if objects.More || len(objects.Rows) != len(eventSchema) {
			return storageError()
		}
		for _, row := range objects.Rows {
			statement, ok := row[0].(string)
			if !ok || !slices.Contains(eventSchema, statement) {
				return storageError()
			}
		}
		record, e := one(tx, "SELECT identity FROM event_state WHERE id=1")
		if e != nil {
			return e
		}
		if len(record) != 1 || record[0] != identity.record {
			return failure.New(sdk.NETWORK_MISMATCH)
		}
		_, e = snapshot(tx)
		return e
	})
	if e != nil {
		store.Close()
		return nil, e
	}
	return store, nil
}
func (s *Store) atomic(ctx context.Context, write bool, body func(*sqlite.Tx) error) error {
	if e := checkContext(ctx); e != nil {
		return e
	}
	if s == nil || s.state == nil {
		return storageError()
	}
	state := s.state
	state.mu.RLock()
	defer state.mu.RUnlock()
	if state.closed {
		return storageError()
	}
	if write {
		if e := state.db.Space(); e != nil {
			return e
		}
	}
	ctx, cancel := context.WithTimeout(ctx, state.timeout)
	defer cancel()
	if write {
		_, e := state.db.Transaction(ctx, body)
		return e
	}
	_, e := state.db.ReadTransaction(ctx, body)
	return e
}
func snapshot(tx *sqlite.Tx) (out Snapshot, err error) {
	r, e := one(tx, "SELECT revision,value FROM event_state WHERE id=1")
	if e != nil {
		return out, e
	}
	if len(r) != 2 {
		return out, storageError()
	}
	var ok bool
	out.Revision, ok = r[0].(int64)
	if !ok || out.Revision < 0 {
		return out, storageError()
	}
	text, ok := r[1].(string)
	if !ok {
		return out, storageError()
	}
	m, e := object(text, 4<<20)
	if e != nil {
		return out, e
	}
	out.State, e = validateSnapshot(m)
	return out, e
}
func (s *Store) Identity() Identity {
	if s == nil || s.state == nil {
		return Identity{}
	}
	return s.state.identity
}
func (s *Store) Snapshot(ctx context.Context) (out Snapshot, err error) {
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, e = snapshot(tx); return e })
	return
}
func checkpoint(state map[string]any) (Checkpoint, bool, error) {
	value := state["checkpoint"]
	if value == nil {
		return Checkpoint{}, false, nil
	}
	text, e := encode(value, 4<<20)
	return Checkpoint{text}, e == nil, e
}
func (s *Store) Checkpoint(ctx context.Context) (Checkpoint, bool, error) {
	state, e := s.Snapshot(ctx)
	if e != nil {
		return Checkpoint{}, false, e
	}
	return checkpoint(state.State)
}
func (s *Store) Commit(ctx context.Context, previous Snapshot, events []PendingEvent) error {
	if previous.Revision < 0 || previous.Revision == math.MaxInt64 || len(events) > 4096 {
		return invalid()
	}
	state, e := validateSnapshot(previous.State)
	if e != nil {
		return e
	}
	sequence, e := unsigned(state["sequence"])
	if e != nil {
		return e
	}
	if uint64(len(events)) > math.MaxUint64-sequence {
		return storageError()
	}
	identity, e := s.Identity().Record()
	if e != nil {
		return e
	}
	type row struct {
		sequence uint64
		value    string
	}
	rows := make([]row, 0, len(events))
	now := time.Now().Unix()
	for _, pending := range events {
		if !identifierPattern.MatchString(pending.Type) {
			return invalid()
		}
		payload, e := encode(pending.Payload, 262144)
		if e != nil {
			return e
		}
		body, e := object(payload, 262144)
		if e != nil {
			return e
		}
		eventID, e := newEventID()
		if e != nil {
			return e
		}
		sequence++
		event, e := encode(map[string]any{"schema_version": 1, "event_id": eventID, "event_type": pending.Type, "genesis_hash": identity["genesis_hash"], "source_id": identity["source_id"], "source_type": "RPC_POLLING", "stream_id": identity["stream_id"], "sequence": strconv.FormatUint(sequence, 10), "observed_at": now, "payload": body}, 263168)
		if e != nil {
			return e
		}
		rows = append(rows, row{sequence, event})
	}
	state["sequence"] = sequence
	if value := state["checkpoint"]; value != nil {
		c, ok := value.(map[string]any)
		if !ok {
			return storageError()
		}
		c["last_event_sequence"] = strconv.FormatUint(sequence, 10)
	}
	value, e := encode(state, 4<<20)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		current, e := snapshot(tx)
		if e != nil {
			return e
		}
		old, e := unsigned(current.State["sequence"])
		if e != nil {
			return e
		}
		if current.Revision != previous.Revision || old != sequence-uint64(len(rows)) {
			return storageError()
		}
		ack, e := one(tx, "SELECT min(acknowledged) FROM subscriptions")
		if e != nil {
			return e
		}
		minimum := uint64(0)
		if len(ack) != 1 {
			return storageError()
		}
		if ack[0] != nil {
			minimum, e = sequenceNumber(ack[0])
			if e != nil {
				return e
			}
		}
		p, e := tx.Query("SELECT sequence FROM event_log WHERE sequence>? ORDER BY sequence LIMIT ?", s.state.maximumPending+1, sequenceKey(minimum), s.state.maximumPending+1)
		if e != nil {
			return e
		}
		if p.More || len(p.Rows)+len(rows) > s.state.maximumPending {
			return storageError()
		}
		for _, r := range rows {
			if _, e = tx.Exec("INSERT INTO event_log VALUES (?,?,?)", sequenceKey(r.sequence), r.value, now); e != nil {
				return e
			}
		}
		_, e = tx.Exec("UPDATE event_state SET revision=revision+1,value=? WHERE id=1", value)
		return e
	})
}
func (s *Store) MarkRequired(ctx context.Context) error {
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, e := snapshot(tx)
		if e != nil {
			return e
		}
		if state.Revision == math.MaxInt64 {
			return storageError()
		}
		if v := state.State["checkpoint"]; v != nil {
			checkpoint, ok := v.(map[string]any)
			if !ok {
				return storageError()
			}
			checkpoint["recovery_state"] = "RECONCILIATION_REQUIRED"
			checkpoint["reconciliation_required"] = true
			checkpoint["accounting_complete"] = false
			text, e := encode(state.State, 4<<20)
			if e != nil {
				return e
			}
			_, e = tx.Exec("UPDATE event_state SET revision=revision+1,value=? WHERE id=1", text)
			return e
		}
		return nil
	})
}
func (s *Store) Subscribe(ctx context.Context, subscription string) error {
	if !identifierPattern.MatchString(subscription) {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		old, e := one(tx, "SELECT active FROM subscriptions WHERE id=?", subscription)
		if e != nil {
			return e
		}
		if old == nil || old[0] != int64(1) {
			p, e := tx.Query("SELECT id FROM subscriptions WHERE active=1 ORDER BY id LIMIT 1000", 1000)
			if e != nil {
				return e
			}
			if len(p.Rows) >= 1000 {
				return storageError()
			}
		}
		_, e = tx.Exec("INSERT INTO subscriptions VALUES (?,?,?,0,1) ON CONFLICT(id) DO UPDATE SET active=1", subscription, sequenceKey(0), sequenceKey(0))
		return e
	})
}
func (s *Store) Read(ctx context.Context, subscription string, limit int) (out []Event, err error) {
	if !identifierPattern.MatchString(subscription) || limit < 1 || limit > 1000 {
		return nil, invalid()
	}
	identity, e := s.Identity().Record()
	if e != nil {
		return nil, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT acknowledged,delivered,active FROM subscriptions WHERE id=?", subscription)
		if e != nil {
			return e
		}
		if len(r) != 3 || r[2] != int64(1) {
			return storageError()
		}
		ack, e := sequenceNumber(r[0])
		if e != nil {
			return e
		}
		delivered, e := sequenceNumber(r[1])
		if e != nil {
			return e
		}
		if delivered < ack {
			return storageError()
		}
		p, e := tx.Query("SELECT sequence,value FROM event_log WHERE sequence>? ORDER BY sequence LIMIT ?", limit, sequenceKey(ack), limit)
		if e != nil {
			return e
		}
		if len(p.Rows) == 0 {
			state, e := snapshot(tx)
			if e != nil {
				return e
			}
			n, e := unsigned(state.State["sequence"])
			if e != nil {
				return e
			}
			if n != ack {
				return storageError()
			}
			return nil
		}
		last := ack
		for _, row := range p.Rows {
			sequence, e := sequenceNumber(row[0])
			if e != nil {
				return e
			}
			if last == math.MaxUint64 || sequence != last+1 {
				return storageError()
			}
			last = sequence
			text, ok := row[1].(string)
			if !ok {
				return storageError()
			}
			value, e := object(text, 263168)
			if e != nil {
				return e
			}
			version, e := signed(value["schema_version"])
			if e != nil || version != 1 || len(value) != 10 || value["genesis_hash"] != identity["genesis_hash"] || value["source_id"] != identity["source_id"] || value["stream_id"] != identity["stream_id"] || value["source_type"] != "RPC_POLLING" {
				return storageError()
			}
			observed, e := signed(value["observed_at"])
			if e != nil || observed < 0 {
				return storageError()
			}
			if _, ok := value["payload"].(map[string]any); !ok {
				return storageError()
			}
			seq, ok := value["sequence"].(string)
			if !ok || seq != strconv.FormatUint(sequence, 10) {
				return storageError()
			}
			eventID, ok := value["event_id"].(string)
			if !ok || len(eventID) != 32 {
				return storageError()
			}
			identifier, e := hex.DecodeString(eventID)
			if e != nil || hex.EncodeToString(identifier) != eventID {
				return storageError()
			}
			kind, ok := value["event_type"].(string)
			if !ok || !identifierPattern.MatchString(kind) {
				return storageError()
			}
			out = append(out, Event{eventID, kind, seq, sequence <= delivered, text})
			if _, e = tx.Exec("INSERT INTO event_delivery VALUES (?,?,1,'DELIVERED') ON CONFLICT(subscription,sequence) DO UPDATE SET attempts=attempts+1,outcome='DELIVERED'", subscription, sequenceKey(sequence)); e != nil {
				return e
			}
		}
		_, e = tx.Exec("UPDATE subscriptions SET delivered=?,attempts=attempts+1 WHERE id=?", sequenceKey(max(delivered, last)), subscription)
		return e
	})
	return
}
func parseSequence(sequence string) (uint64, error) {
	n, e := strconv.ParseUint(sequence, 10, 64)
	if e != nil || strconv.FormatUint(n, 10) != sequence {
		return 0, invalid()
	}
	return n, nil
}
func (s *Store) Acknowledge(ctx context.Context, subscription, sequence string) error {
	if !identifierPattern.MatchString(subscription) {
		return invalid()
	}
	n, e := parseSequence(sequence)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT acknowledged,delivered FROM subscriptions WHERE id=?", subscription)
		if e != nil {
			return e
		}
		if len(r) != 2 {
			return storageError()
		}
		ack, e := sequenceNumber(r[0])
		if e != nil {
			return e
		}
		delivered, e := sequenceNumber(r[1])
		if e != nil {
			return e
		}
		if n <= ack {
			return nil
		}
		if ack == math.MaxUint64 || n != ack+1 || n > delivered {
			return storageError()
		}
		if _, e = tx.Exec("UPDATE subscriptions SET acknowledged=? WHERE id=?", sequenceKey(n), subscription); e != nil {
			return e
		}
		_, e = tx.Exec("UPDATE event_delivery SET outcome='ACKNOWLEDGED' WHERE subscription=? AND sequence=?", subscription, sequenceKey(n))
		return e
	})
}
func (s *Store) DeliveryFailed(ctx context.Context, subscription, sequence string) error {
	if !identifierPattern.MatchString(subscription) {
		return invalid()
	}
	n, e := parseSequence(sequence)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE event_delivery SET outcome='FAILED' WHERE subscription=? AND sequence=?", subscription, sequenceKey(n))
		return e
	})
}
func (s *Store) CloseSubscription(ctx context.Context, subscription string) error {
	if !identifierPattern.MatchString(subscription) {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("UPDATE subscriptions SET active=0 WHERE id=?", subscription)
		return e
	})
}

// PruneAcknowledged removes at most limit entries older than thirty days and
// acknowledged by every retained subscriber. Sequence identities never restart.
// A new consumer requesting pruned history fails closed on the resulting gap.
func (s *Store) PruneAcknowledged(ctx context.Context, limit int) (out int, err error) {
	if limit < 1 || limit > 4096 {
		return 0, invalid()
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		ack, e := one(tx, "SELECT min(acknowledged) FROM subscriptions")
		if e != nil {
			return e
		}
		if len(ack) != 1 {
			return storageError()
		}
		if ack[0] == nil {
			return nil
		}
		if _, e = sequenceNumber(ack[0]); e != nil {
			return e
		}
		p, e := tx.Query("SELECT sequence FROM event_log WHERE sequence<=? AND timestamp<? ORDER BY sequence LIMIT ?", limit, ack[0], time.Now().Unix()-30*86400, limit)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			if _, e = tx.Exec("DELETE FROM event_delivery WHERE sequence=?", r[0]); e != nil {
				return e
			}
			if _, e = tx.Exec("DELETE FROM event_log WHERE sequence=?", r[0]); e != nil {
				return e
			}
			out++
		}
		return nil
	})
	return
}
func (s *Store) Close() error {
	if s == nil || s.state == nil {
		return nil
	}
	state := s.state
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.closed {
		return nil
	}
	state.closed = true
	return state.db.Close()
}
func (s *Store) String() string   { return "EventStore([CONTENTS REDACTED])" }
func (s *Store) GoString() string { return s.String() }
