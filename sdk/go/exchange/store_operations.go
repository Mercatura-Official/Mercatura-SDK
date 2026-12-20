// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"time"
)

func (s *Store) RecordOperation(ctx context.Context, instance, node, operation, kind string, details any) (Operation, error) {
	var result Operation
	if e := identifiers(instance, node, operation); e != nil {
		return result, e
	}
	if kind != "configuration" && kind != "observation" {
		return result, financial(sdk.UNQUALIFIED_COMPATIBILITY)
	}
	e := s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		payload, e := Canonical(details)
		if e != nil {
			return e
		}
		r, e := one(tx, "SELECT id,node,kind,state,details FROM ex_operations WHERE instance=? AND id=?", instance, operation)
		if e != nil {
			return e
		}
		if r != nil {
			if r[1] != node || r[2] != kind || r[4] != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			result, e = operationRow(r)
			return e
		}
		if e = s.capacity(tx, "ex_operations"); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_operations VALUES (?,?,?,?,?,'REQUESTED',NULL)", instance, operation, node, kind, payload); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES(?,?,NULL,'REQUESTED',?)", instance, operation, time.Now().Unix()); e != nil {
			return e
		}
		result = Operation{operation, node, kind, "REQUESTED", payload}
		return nil
	})
	return result, e
}
func (s *Store) Operation(ctx context.Context, instance, operation string) (Operation, bool, error) {
	var result Operation
	found := false
	if e := identifiers(instance, operation); e != nil {
		return result, false, e
	}
	e := s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT id,node,kind,state,details FROM ex_operations WHERE instance=? AND id=?", instance, operation)
		if e != nil || r == nil {
			return e
		}
		result, e = operationRow(r)
		found = e == nil
		return e
	})
	return result, found, e
}
func claimOwner(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// Claim permanently acquires one local configuration/observation operation.
// Local claims do not authorize arbitrary financial RPC execution or spending.
func (s *Store) Claim(ctx context.Context, instance, operation string) (OperationClaim, error) {
	if e := identifiers(instance, operation); e != nil {
		return OperationClaim{}, e
	}
	token, e := newToken()
	if e != nil {
		return OperationClaim{}, e
	}
	e = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := tx.Exec("UPDATE ex_operations SET state='CLAIMED',owner=? WHERE instance=? AND id=? AND state='REQUESTED'", claimOwner(token), instance, operation)
		if e != nil {
			return e
		}
		if r.Changes != 1 {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		_, e = tx.Exec("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES(?,?,'REQUESTED','CLAIMED',?)", instance, operation, time.Now().Unix())
		return e
	})
	if e != nil {
		return OperationClaim{}, e
	}
	return OperationClaim{operation, token}, nil
}
func (s *Store) finishLocal(ctx context.Context, instance string, claim OperationClaim, state string) error {
	if e := identifiers(instance, claim.operation); e != nil {
		return e
	}
	if !tokenPattern.MatchString(claim.token) {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := tx.Exec("UPDATE ex_operations SET state=? WHERE instance=? AND id=? AND state='CLAIMED' AND owner=?", state, instance, claim.operation, claimOwner(claim.token))
		if e != nil {
			return e
		}
		if r.Changes != 1 {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		_, e = tx.Exec("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES(?,?,'CLAIMED',?,?)", instance, claim.operation, state, time.Now().Unix())
		return e
	})
}
func (s *Store) Suspend(ctx context.Context, instance string, claim OperationClaim) error {
	return s.finishLocal(ctx, instance, claim, "RECONCILIATION_REQUIRED")
}
func (s *Store) CompleteLocal(ctx context.Context, instance string, claim OperationClaim) error {
	return s.finishLocal(ctx, instance, claim, "COMPLETED")
}

type HistoryRecord struct {
	Previous, Current string
	PreviousPresent   bool
	Timestamp         int64
}

func (s *Store) History(ctx context.Context, instance, operation string) ([]HistoryRecord, error) {
	if e := identifiers(instance, operation); e != nil {
		return nil, e
	}
	var records []HistoryRecord
	e := s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		maximum := s.state.policy.limits.materialized
		p, e := tx.Query("SELECT previous,current,timestamp FROM ex_history WHERE instance=? AND operation=? ORDER BY sequence LIMIT ?", maximum, instance, operation, maximum+1)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.STORAGE_ERROR)
		}
		records = make([]HistoryRecord, 0, len(p.Rows))
		for _, r := range p.Rows {
			entry := HistoryRecord{}
			if r[0] != nil {
				var ok bool
				entry.Previous, ok = r[0].(string)
				if !ok {
					return invalid()
				}
				entry.PreviousPresent = true
			}
			var ok bool
			entry.Current, ok = r[1].(string)
			if !ok {
				return invalid()
			}
			entry.Timestamp, ok = r[2].(int64)
			if !ok || entry.Timestamp < 0 {
				return invalid()
			}
			records = append(records, entry)
		}
		return nil
	})
	return records, e
}
