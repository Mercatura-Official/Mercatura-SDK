// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
)

type Origin string

const (
	Derived          Origin = "DERIVED"
	Imported         Origin = "IMPORTED"
	WatchOnlyOrigin  Origin = "WATCH_ONLY"
	MercaWeaveOrigin Origin = "MERCAWEAVE"
)

// KeyRecord contains public ownership evidence, with uint32 coordinates only for
// Origin Derived. PublicKey is a caller-owned copy; no private key is included.
type KeyRecord struct {
	Sequence               int64
	RecordID, OperationID  string
	Origin                 Origin
	Account, Branch, Index uint32
	State                  string
	PublicKey              []byte
	Commitment             string
}

const keyColumns = "sequence,record_id,operation,origin,account,branch,child_index,state,CASE WHEN typeof(public_key)='blob' AND length(public_key)=1952 THEN public_key ELSE NULL END,commitment"

func keyRecord(row []any) (KeyRecord, error) {
	bad := func() (KeyRecord, error) { return KeyRecord{}, walletError(sdk.INVALID_RECOVERY_RECORD) }
	if len(row) != 10 {
		return bad()
	}
	sequence, ok := row[0].(int64)
	if !ok || sequence < 1 {
		return bad()
	}
	id, ok := row[1].(string)
	if !ok || !uuidPattern.MatchString(id) {
		return bad()
	}
	operation, ok := row[2].(string)
	if !ok || !operationPattern.MatchString(operation) {
		return bad()
	}
	origin, ok := row[3].(string)
	if !ok || (origin != "DERIVED" && origin != "IMPORTED") {
		return bad()
	}
	state, ok := row[7].(string)
	if !ok || (state != "READY" && state != "PENDING") {
		return bad()
	}
	record := KeyRecord{Sequence: sequence, RecordID: id, OperationID: operation, Origin: Origin(origin), State: state}
	if origin == "DERIVED" {
		for i, target := range []*uint32{&record.Account, &record.Branch, &record.Index} {
			v, ok := row[4+i].(int64)
			if !ok || v < 0 || v > math.MaxUint32 || i == 1 && v > 1 {
				return bad()
			}
			*target = uint32(v)
		}
	} else if row[4] != nil || row[5] != nil || row[6] != nil {
		return bad()
	}
	if state == "READY" {
		public, ok := row[8].([]byte)
		if !ok || len(public) != 1952 {
			return bad()
		}
		commitment, ok := row[9].(string)
		if !ok || !commitmentPattern.MatchString(commitment) {
			return bad()
		}
		record.PublicKey = bytes.Clone(public)
		record.Commitment = commitment
	} else if row[8] != nil || row[9] != nil {
		return bad()
	}
	return record, nil
}
func audit(tx *sqlite.Tx, kind string, data map[string]any) error {
	raw, e := canonical.Encode(data, 32768)
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO wallet_audit(operation_sequence,kind,data) VALUES(NULL,?,?)", kind, raw)
	return e
}
func (d *Database) KeyRecord(ctx context.Context, operation string) (KeyRecord, bool, error) {
	var record KeyRecord
	found := false
	if !operationPattern.MatchString(operation) {
		return record, false, walletError(sdk.INVALID_PARAMETER)
	}
	e := d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT "+keyColumns+" FROM wallet_keys WHERE operation=?", operation)
		if e != nil || r == nil {
			return e
		}
		record, e = keyRecord(r)
		found = e == nil
		return e
	})
	return record, found, e
}

// ReserveKey permanently reserves the next coordinate under an idempotent
// operation identity. Reservation alone grants neither a usable key nor custody.
func (d *Database) ReserveKey(ctx context.Context, operation string, account, branch uint32) error {
	if !operationPattern.MatchString(operation) || branch > 1 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		old, e := dbOne(tx, "SELECT origin,account,branch FROM wallet_keys WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if old != nil {
			if old[0] != "DERIVED" || old[1] != int64(account) || old[2] != int64(branch) {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			return nil
		}
		if _, e = tx.Exec("INSERT OR IGNORE INTO key_counters VALUES(?,?,0)", account, branch); e != nil {
			return e
		}
		r, e := dbOne(tx, "SELECT next_index FROM key_counters WHERE account=? AND branch=?", account, branch)
		if e != nil {
			return e
		}
		if len(r) != 1 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		index, ok := r[0].(int64)
		if !ok || index < 0 || index > 4294967296 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if index == 4294967296 {
			return walletError(sdk.RECOVERY_RANGE_EXCEEDED)
		}
		id, e := uuid()
		if e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO wallet_keys(record_id,operation,origin,account,branch,child_index,state) VALUES(?,?,'DERIVED',?,?,?,'PENDING')", id, operation, account, branch, index); e != nil {
			return e
		}
		_, e = tx.Exec("UPDATE key_counters SET next_index=? WHERE account=? AND branch=?", index+1, account, branch)
		return e
	})
}
func (d *Database) FinishKey(ctx context.Context, operation string, public []byte, commitment string, imported bool) error {
	if !operationPattern.MatchString(operation) || len(public) != 1952 || !commitmentPattern.MatchString(commitment) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT state,public_key,commitment,origin FROM wallet_keys WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if r == nil {
			if !imported {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			id, e := uuid()
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO wallet_keys(record_id,operation,origin,state,public_key,commitment) VALUES(?,?,'IMPORTED','READY',?,?)", id, operation, public, commitment); e != nil {
				return e
			}
		} else {
			if (r[3] == "IMPORTED") != imported {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			if r[0] == "READY" {
				stored, ok := r[1].([]byte)
				if !ok || !bytes.Equal(stored, public) || r[2] != commitment {
					return walletError(sdk.RECOVERY_RECORD_CONFLICT)
				}
				return nil
			}
			if r[0] != "PENDING" {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if _, e = tx.Exec("UPDATE wallet_keys SET state='READY',public_key=?,commitment=? WHERE operation=?", public, commitment, operation); e != nil {
				return e
			}
		}
		return audit(tx, "KEY_PUBLIC_READY", map[string]any{"operation": operation})
	})
}
func (d *Database) page(after int64, limit int) (int, error) {
	if after < 0 {
		return 0, walletError(sdk.INVALID_PARAMETER)
	}
	p := d.Policy().normalized()
	if limit == 0 {
		limit = p.limits.page
	}
	if limit < 1 || limit > p.limits.maximumPage {
		return 0, walletError(sdk.INVALID_PARAMETER)
	}
	return limit, nil
}
func (d *Database) KeyPage(ctx context.Context, after int64, limit int) ([]KeyRecord, error) {
	limit, e := d.page(after, limit)
	if e != nil {
		return nil, e
	}
	var records []KeyRecord
	e = d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		p, e := tx.Query("SELECT "+keyColumns+" FROM wallet_keys WHERE sequence>? ORDER BY sequence LIMIT ?", limit, after, limit)
		if e != nil {
			return e
		}
		if p.More {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		records = make([]KeyRecord, 0, len(p.Rows))
		for _, r := range p.Rows {
			key, e := keyRecord(r)
			if e != nil {
				return e
			}
			records = append(records, key)
		}
		return nil
	})
	return records, e
}
