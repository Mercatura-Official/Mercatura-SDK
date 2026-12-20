// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"time"
)

// ExecutionControl is a durable operational fence. Resuming requires an exact
// generation; replaying an old resume cannot override a later suspension.
type ExecutionControl struct {
	Suspended     bool
	Generation    int64
	Reason, Actor string
	ChangedAt     int64
}

func executionControl(tx *sqlite.Tx, instance string) (out ExecutionControl, err error) {
	r, e := one(tx, "SELECT 1 FROM ex_instances WHERE id=?", instance)
	if e != nil {
		return out, e
	}
	if r == nil {
		return out, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	r, e = one(tx, "SELECT suspended,generation,reason,actor,changed_at FROM ex_execution_controls WHERE instance=?", instance)
	if e != nil {
		return out, e
	}
	if r == nil {
		proof, e := one(tx, "SELECT 1 FROM ex_execution_actions WHERE instance=? LIMIT 1", instance)
		if e != nil {
			return out, e
		}
		if proof != nil {
			return out, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return out, nil
	}
	bad := financial(sdk.FINANCIAL_READINESS_FAILED)
	if len(r) != 5 {
		return out, bad
	}
	suspended, ok := r[0].(int64)
	if !ok || suspended < 0 || suspended > 1 {
		return out, bad
	}
	out.Suspended = suspended == 1
	out.Generation, ok = r[1].(int64)
	if !ok || out.Generation < 1 {
		return out, bad
	}
	out.Reason, ok = r[2].(string)
	if !ok {
		return out, bad
	}
	out.Actor, ok = r[3].(string)
	if !ok {
		return out, bad
	}
	out.ChangedAt, ok = r[4].(int64)
	if !ok || out.ChangedAt < 0 {
		return out, bad
	}
	proof, e := one(tx, "SELECT details FROM ex_execution_actions WHERE instance=? AND generation=?", instance, out.Generation)
	if e != nil {
		return out, e
	}
	if len(proof) != 1 {
		return out, bad
	}
	m, e := asMap(proof[0])
	if e != nil || m["suspended"] != out.Suspended || m["reason"] != out.Reason || m["actor"] != out.Actor {
		return out, bad
	}
	return out, nil
}
func requireExecution(tx *sqlite.Tx, instance string) error {
	control, e := executionControl(tx, instance)
	if e != nil {
		return e
	}
	if control.Suspended {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return nil
}
func (s *Store) ExecutionControl(ctx context.Context, instance string) (out ExecutionControl, err error) {
	if identifiers(instance) != nil {
		return out, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, e = executionControl(tx, instance); return e })
	return
}
func (s *Store) RequireExecutionEnabled(ctx context.Context, instance string) error {
	if identifiers(instance) != nil {
		return invalid()
	}
	return s.atomic(ctx, false, func(tx *sqlite.Tx) error { return requireExecution(tx, instance) })
}

type ExecutionChange struct {
	OperationID, Actor, Reason string
	Suspended                  bool
	ExpectedGeneration         *int64
}

func (s *Store) SetExecutionSuspension(ctx context.Context, instance string, change ExecutionChange) (out ExecutionControl, err error) {
	if identifiers(instance, change.OperationID, change.Actor) != nil || !change.Suspended && change.ExpectedGeneration == nil || change.ExpectedGeneration != nil && (*change.ExpectedGeneration < 0 || *change.ExpectedGeneration == math.MaxInt64) {
		return out, invalid()
	}
	switch change.Reason {
	case "OPERATOR_REQUEST", "SECURITY", "STORAGE", "RECONCILIATION", "SHUTDOWN":
	default:
		return out, invalid()
	}
	var expected any
	if change.ExpectedGeneration != nil {
		expected = *change.ExpectedGeneration
	}
	details, e := Canonical(map[string]any{"suspended": change.Suspended, "actor": change.Actor, "reason": change.Reason, "expected_generation": expected})
	if e != nil {
		return out, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		current, e := executionControl(tx, instance)
		if e != nil {
			return e
		}
		prior, e := one(tx, "SELECT details FROM ex_execution_actions WHERE instance=? AND operation=?", instance, change.OperationID)
		if e != nil {
			return e
		}
		if prior != nil {
			if prior[0] != details {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			out = current
			return nil
		}
		if change.ExpectedGeneration != nil && current.Generation != *change.ExpectedGeneration {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if current.Generation == math.MaxInt64 {
			return financial(sdk.STORAGE_ERROR)
		}
		generation := current.Generation + 1
		flag := 0
		if change.Suspended {
			flag = 1
		}
		if _, e = tx.Exec("INSERT INTO ex_execution_actions VALUES (?,?,?,?)", instance, change.OperationID, details, generation); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_execution_controls VALUES (?,?,?,?,?,?) ON CONFLICT(instance) DO UPDATE SET suspended=excluded.suspended,generation=excluded.generation,reason=excluded.reason,actor=excluded.actor,changed_at=excluded.changed_at", instance, flag, generation, change.Reason, change.Actor, time.Now().Unix()); e != nil {
			return e
		}
		out, e = executionControl(tx, instance)
		return e
	})
	return
}

type BacklogSample struct {
	SampledRecords int
	Truncated      bool
	ByKind         map[string]int
}

func (s *Store) OperationalBacklog(ctx context.Context, instance, alias string, limit int) (out map[string]BacklogSample, err error) {
	if identifiers(instance, alias) != nil || limit < 1 || limit > s.Policy().MaximumPageSize() {
		return nil, invalid()
	}
	out = map[string]BacklogSample{}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for _, state := range []string{"PENDING", "RECONCILIATION_REQUIRED"} {
			p, e := tx.Query("SELECT kind FROM ex_financial_ops INDEXED BY ex_financial_state WHERE instance=? AND alias=? AND state=? ORDER BY id LIMIT ?", limit+1, instance, alias, state, limit+1)
			if e != nil {
				return e
			}
			sample := BacklogSample{ByKind: map[string]int{}, Truncated: len(p.Rows) > limit}
			for _, r := range p.Rows[:min(len(p.Rows), limit)] {
				kind, ok := r[0].(string)
				if !ok {
					return invalid()
				}
				sample.ByKind[kind]++
				sample.SampledRecords++
			}
			out[state] = sample
		}
		return nil
	})
	return
}
