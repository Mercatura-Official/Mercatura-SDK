// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"slices"
	"sort"
)

// AccountingEvent is permanent delivery evidence. Payload returns a fresh exact
// snapshot. Replay is at least once; delivery never authorizes financial action.
type AccountingEvent struct {
	ID       string
	Sequence int64
	Kind     string
	Replay   bool
	payload  string
}

func (e AccountingEvent) Payload() (any, error) { return decoded(e.payload) }
func (e AccountingEvent) String() string        { return "ExchangeEvent([CONTENTS REDACTED])" }
func (e AccountingEvent) GoString() string      { return e.String() }
func eventRows(rows [][]any, replay bool) ([]AccountingEvent, error) {
	out := make([]AccountingEvent, 0, len(rows))
	for _, r := range rows {
		if len(r) != 4 {
			return nil, invalid()
		}
		seq, ok := r[0].(int64)
		if !ok || seq < 1 {
			return nil, invalid()
		}
		id, ok := r[1].(string)
		if !ok {
			return nil, invalid()
		}
		kind, ok := r[2].(string)
		if !ok {
			return nil, invalid()
		}
		payload, ok := r[3].(string)
		if !ok {
			return nil, invalid()
		}
		if _, e := decoded(payload); e != nil {
			return nil, e
		}
		out = append(out, AccountingEvent{id, seq, kind, replay, payload})
	}
	return out, nil
}
func consumerCursor(tx *sqlite.Tx, instance, consumer string) (int64, error) {
	r, e := one(tx, "SELECT cursor,digest FROM ex_consumer_offsets WHERE instance=? AND consumer=?", instance, consumer)
	if e != nil {
		return 0, e
	}
	if len(r) != 2 {
		return 0, financial(sdk.UNQUALIFIED_COMPATIBILITY)
	}
	cursor, ok := r[0].(int64)
	if !ok || cursor < 0 {
		return 0, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	digest, e := recordDigest([]any{instance, consumer, cursor})
	if e != nil {
		return 0, e
	}
	if r[1] != digest {
		return 0, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return cursor, nil
}
func (s *Store) SubscribeAccounting(ctx context.Context, instance, consumer string) error {
	if identifiers(instance, consumer) != nil {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT 1 FROM ex_event_consumers WHERE instance=? AND id=?", instance, consumer)
		if e != nil || r != nil {
			return e
		}
		if max := s.state.policy.limits.consumers; max != 0 {
			n, e := integer(tx, "SELECT count(*) FROM ex_event_consumers WHERE instance=?", instance)
			if e != nil {
				return e
			}
			if n >= max {
				return financial(sdk.STORAGE_ERROR)
			}
		}
		if _, e = tx.Exec("INSERT INTO ex_event_consumers VALUES (?,?)", instance, consumer); e != nil {
			return e
		}
		digest, e := recordDigest([]any{instance, consumer, 0})
		if e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO ex_consumer_offsets VALUES (?,?,0,?)", instance, consumer, digest)
		return e
	})
}
func (s *Store) AccountingEvents(ctx context.Context, instance, consumer string, limit int) (out []AccountingEvent, err error) {
	if identifiers(instance, consumer) != nil || limit < 1 || limit > 1000 {
		return nil, invalid()
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		cursor, e := consumerCursor(tx, instance, consumer)
		if e != nil {
			return e
		}
		pending, e := tx.Query("SELECT p.sequence,e.id,e.kind,e.payload FROM ex_event_delivery d JOIN ex_deposit_events e ON d.event=e.id JOIN ex_event_positions p ON e.id=p.event WHERE d.instance=? AND d.consumer=? AND d.acknowledged=0 ORDER BY p.sequence LIMIT ?", limit, instance, consumer, limit)
		if e != nil {
			return e
		}
		if len(pending.Rows) > 0 {
			out, e = eventRows(pending.Rows, true)
			return e
		}
		p, e := tx.Query("SELECT p.sequence,e.id,e.kind,e.payload FROM ex_event_positions p JOIN ex_deposit_events e ON p.event=e.id WHERE p.instance=? AND p.sequence>? ORDER BY p.sequence LIMIT ?", limit, instance, cursor, limit)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			if _, e = tx.Exec("INSERT INTO ex_event_delivery(instance,consumer,event) VALUES (?,?,?)", instance, consumer, r[1]); e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO ex_replay_pending VALUES (?,?,?,1) ON CONFLICT(instance,event) DO UPDATE SET deliveries=deliveries+1", instance, r[1], r[0]); e != nil {
				return e
			}
		}
		if len(p.Rows) > 0 {
			last := p.Rows[len(p.Rows)-1][0]
			digest, e := recordDigest([]any{instance, consumer, last})
			if e != nil {
				return e
			}
			if _, e = tx.Exec("UPDATE ex_consumer_offsets SET cursor=?,digest=? WHERE instance=? AND consumer=?", last, digest, instance, consumer); e != nil {
				return e
			}
		}
		out, e = eventRows(p.Rows, false)
		return e
	})
	return
}
func acknowledgeEvent(tx *sqlite.Tx, instance, consumer, event string) error {
	r, e := one(tx, "SELECT acknowledged FROM ex_event_delivery WHERE instance=? AND consumer=? AND event=?", instance, consumer, event)
	if e != nil {
		return e
	}
	if r == nil {
		return financial(sdk.DUPLICATE_OPERATION)
	}
	if r[0] == int64(1) {
		return nil
	}
	if r[0] != int64(0) {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if _, e = tx.Exec("UPDATE ex_event_delivery SET acknowledged=1 WHERE instance=? AND consumer=? AND event=?", instance, consumer, event); e != nil {
		return e
	}
	count, e := one(tx, "SELECT deliveries FROM ex_replay_pending WHERE instance=? AND event=?", instance, event)
	if e != nil {
		return e
	}
	if len(count) != 1 {
		return financial(sdk.RECONCILIATION_REQUIRED)
	}
	n, ok := count[0].(int64)
	if !ok || n < 1 {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if n == 1 {
		_, e = tx.Exec("DELETE FROM ex_replay_pending WHERE instance=? AND event=?", instance, event)
	} else {
		_, e = tx.Exec("UPDATE ex_replay_pending SET deliveries=deliveries-1 WHERE instance=? AND event=?", instance, event)
	}
	if e != nil {
		return e
	}
	outstanding, e := one(tx, "SELECT 1 FROM ex_event_consumers c LEFT JOIN ex_event_delivery d ON c.instance=d.instance AND c.id=d.consumer AND d.event=? WHERE c.instance=? AND (d.acknowledged IS NULL OR d.acknowledged=0) LIMIT 1", event, instance)
	if e != nil {
		return e
	}
	if outstanding == nil {
		_, e = tx.Exec("UPDATE ex_deposit_events SET acknowledged=1 WHERE instance=? AND id=?", instance, event)
	}
	return e
}
func (s *Store) AcknowledgeAccounting(ctx context.Context, instance, consumer, event string) error {
	return s.AcknowledgeAccountingBatch(ctx, instance, consumer, []string{event})
}
func (s *Store) AcknowledgeAccountingBatch(ctx context.Context, instance, consumer string, events []string) error {
	if identifiers(instance, consumer) != nil || len(events) < 1 || len(events) > s.Policy().MaximumPageSize() {
		return invalid()
	}
	events = slices.Clone(events)
	seen := map[string]bool{}
	for _, id := range events {
		if identifiers(id) != nil || seen[id] {
			return invalid()
		}
		seen[id] = true
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := consumerCursor(tx, instance, consumer); e != nil {
			return e
		}
		for _, event := range events {
			if e := acknowledgeEvent(tx, instance, consumer, event); e != nil {
				return e
			}
		}
		return nil
	})
}

// DepositEvents returns a bounded union of unacknowledged and pending replay
// events. Permanent positions define ordering; duplicate deliveries share identity.
func (s *Store) DepositEvents(ctx context.Context, instance string, limit int) (out []AccountingEvent, err error) {
	if identifiers(instance) != nil || limit < 1 || limit > 1000 {
		return nil, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		byPosition := map[int64]AccountingEvent{}
		add := func(sql string, args ...any) error {
			p, e := tx.Query(sql, limit, args...)
			if e != nil {
				return e
			}
			events, e := eventRows(p.Rows, false)
			if e != nil {
				return e
			}
			for _, v := range events {
				byPosition[v.Sequence] = v
			}
			return nil
		}
		if e := add("SELECT p.sequence,e.id,e.kind,e.payload FROM ex_deposit_events e JOIN ex_event_positions p ON e.id=p.event WHERE e.instance=? AND e.acknowledged=0 ORDER BY p.sequence LIMIT ?", instance, limit); e != nil {
			return e
		}
		cursor, e := one(tx, "SELECT min(cursor) FROM ex_consumer_offsets WHERE instance=?", instance)
		if e != nil {
			return e
		}
		if len(cursor) != 1 {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		if cursor[0] != nil {
			if e = add("SELECT p.sequence,e.id,e.kind,e.payload FROM ex_event_positions p JOIN ex_deposit_events e ON p.event=e.id WHERE p.instance=? AND p.sequence>? ORDER BY p.sequence LIMIT ?", instance, cursor[0], limit); e != nil {
				return e
			}
		}
		if e = add("SELECT p.event_sequence,e.id,e.kind,e.payload FROM ex_replay_pending p JOIN ex_deposit_events e ON p.event=e.id WHERE p.instance=? ORDER BY p.event_sequence LIMIT ?", instance, limit); e != nil {
			return e
		}
		for _, v := range byPosition {
			out = append(out, v)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Sequence < out[j].Sequence })
		if len(out) > limit {
			out = out[:limit]
		}
		return nil
	})
	return
}
