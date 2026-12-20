// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// AddressRecord is copied permanent ownership evidence. KeySequence is zero when
// absent; sequence identities are positive and never recycled. Script is copied.
type AddressRecord struct {
	Sequence              int64
	RecordID, OperationID string
	KeySequence           int64
	Address               string
	Script                []byte
	Origin                Origin
}
type AddressRegistration struct {
	KeySequence     int64
	Origin          Origin
	Generation      int64
	FreshDerivation bool
}

const addressColumns = "sequence,record_id,operation,key_sequence,address,script,origin"

func (d *Database) addressRecord(r []any) (AddressRecord, error) {
	bad := func() (AddressRecord, error) { return AddressRecord{}, walletError(sdk.INVALID_RECOVERY_RECORD) }
	if len(r) != 7 {
		return bad()
	}
	sequence, ok := r[0].(int64)
	if !ok || sequence < 1 {
		return bad()
	}
	id, ok := r[1].(string)
	if !ok || !uuidPattern.MatchString(id) {
		return bad()
	}
	operation, ok := r[2].(string)
	if !ok || !operationPattern.MatchString(operation) {
		return bad()
	}
	key := int64(0)
	if r[3] != nil {
		var ok bool
		key, ok = r[3].(int64)
		if !ok || key < 1 {
			return bad()
		}
	}
	text, ok := r[4].(string)
	if !ok {
		return bad()
	}
	script, ok := r[5].([]byte)
	if !ok || len(script) != 34 {
		return bad()
	}
	origin, ok := r[6].(string)
	if !ok || (origin != "DERIVED" && origin != "IMPORTED" && origin != "WATCH_ONLY" && origin != "MERCAWEAVE") {
		return bad()
	}
	a, e := addresses.Parse(text, d.state.identity.Network())
	if e != nil || !bytes.Equal(a.ScriptPubKey(), script) {
		return bad()
	}
	return AddressRecord{sequence, id, operation, key, text, bytes.Clone(script), Origin(origin)}, nil
}

// RegisterAddress retains Standard PQ ownership and idempotent issuance identity.
// It never signs, scans or establishes readiness. Group ownership uses the group
// controller's atomic distribution records rather than this Standard PQ path.
func (d *Database) RegisterAddress(ctx context.Context, operation string, address addresses.Address, options AddressRegistration) (AddressRecord, error) {
	var record AddressRecord
	identity, e := d.Identity()
	if e != nil {
		return record, e
	}
	if !operationPattern.MatchString(operation) || !address.Valid() || !address.Network().Equal(identity.Network()) || address.Kind() != addresses.StandardPQ {
		return record, walletError(sdk.INVALID_PARAMETER)
	}
	origin := options.Origin
	if origin == "" {
		origin = WatchOnlyOrigin
	}
	if origin != WatchOnlyOrigin && origin != Derived && origin != Imported || options.KeySequence < 0 {
		return record, walletError(sdk.INVALID_PARAMETER)
	}
	e = d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		var key any
		if origin == WatchOnlyOrigin {
			if options.KeySequence != 0 || identity.Kind() != WatchOnly {
				return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
			}
		} else {
			if identity.Kind() != Private && identity.Kind() != OfflineSigner {
				return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
			}
			if e := requireGeneration(tx, options.Generation); e != nil {
				return e
			}
			r, e := dbOne(tx, "SELECT origin,state,commitment FROM wallet_keys WHERE sequence=?", options.KeySequence)
			if e != nil {
				return e
			}
			if len(r) != 3 || r[0] != string(origin) || r[1] != "READY" || r[2] != hex.EncodeToString(address.Program()) {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			if origin == Imported {
				r, e := dbOne(tx, "SELECT 1 FROM encrypted_imports WHERE key_sequence=?", options.KeySequence)
				if e != nil {
					return e
				}
				if r == nil {
					return walletError(sdk.RECOVERY_INCOMPLETE)
				}
			}
			key = options.KeySequence
		}
		old, e := dbOne(tx, "SELECT key_sequence,address,script,origin FROM wallet_addresses WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if old != nil {
			stored, ok := old[2].([]byte)
			if old[0] != key || old[1] != address.String() || !ok || !bytes.Equal(stored, address.ScriptPubKey()) || old[3] != string(origin) {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
		} else {
			id, e := uuid()
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO wallet_addresses(record_id,operation,key_sequence,address,script,origin) VALUES(?,?,?,?,?,?)", id, operation, key, address.String(), address.ScriptPubKey(), string(origin)); e != nil {
				return e
			}
		}
		r, e := dbOne(tx, "SELECT "+addressColumns+" FROM wallet_addresses WHERE operation=?", operation)
		if e != nil {
			return e
		}
		record, e = d.addressRecord(r)
		if e != nil {
			return e
		}
		if old == nil {
			sync, e := dbOne(tx, "SELECT state,height,block_hash FROM wallet_sync WHERE singleton=1")
			if e != nil {
				return e
			}
			height := int64(0)
			var anchor any
			if options.FreshDerivation && origin == Derived && len(sync) == 3 && sync[0] != "RECONCILIATION" && sync[2] != nil {
				v, ok := sync[1].(int64)
				if !ok {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				if v >= 0 {
					height = v
					if height > 0 {
						anchor = sync[2]
					}
				}
			}
			if _, e = tx.Exec("INSERT INTO wallet_address_scan VALUES(?,?,?,1)", record.Sequence, height, anchor); e != nil {
				return e
			}
			if _, e = tx.Exec("UPDATE wallet_sync SET state=CASE WHEN state='RECONCILIATION' THEN state ELSE 'UNSYNCED' END,revision=revision+1 WHERE singleton=1"); e != nil {
				return e
			}
		}
		return nil
	})
	return record, e
}
func (d *Database) AddressPage(ctx context.Context, after int64, limit int) ([]AddressRecord, error) {
	limit, e := d.page(after, limit)
	if e != nil {
		return nil, e
	}
	var records []AddressRecord
	e = d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		p, e := tx.Query("SELECT "+addressColumns+" FROM wallet_addresses WHERE sequence>? ORDER BY sequence LIMIT ?", limit, after, limit)
		if e != nil {
			return e
		}
		if p.More {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		records = make([]AddressRecord, 0, len(p.Rows))
		for _, row := range p.Rows {
			record, e := d.addressRecord(row)
			if e != nil {
				return e
			}
			records = append(records, record)
		}
		return nil
	})
	return records, e
}
func (d *Database) AddressLookup(ctx context.Context, script []byte) (AddressRecord, bool, error) {
	var record AddressRecord
	found := false
	if len(script) != 34 {
		return record, false, walletError(sdk.INVALID_PARAMETER)
	}
	e := d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT "+addressColumns+" FROM wallet_addresses WHERE script=?", script)
		if e != nil || r == nil {
			return e
		}
		record, e = d.addressRecord(r)
		found = e == nil
		return e
	})
	return record, found, e
}
func (d *Database) String() string               { return "WalletDatabase([CONTENTS REDACTED])" }
func (d *Database) GoString() string             { return d.String() }
func (d *Database) MarshalJSON() ([]byte, error) { return nil, walletError(sdk.INVALID_PARAMETER) }
