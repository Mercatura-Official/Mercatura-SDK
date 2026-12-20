// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
)

// Vault contains copied encrypted custody records, never a private native handle.
// Its zero value is absent. Ordinary formatting hides wallet ciphertext contents.
type Vault struct {
	RecordID                 string
	Generation               int64
	WrappedKey, MasterCipher []byte
}

func (v Vault) String() string   { return "WalletVault([CONTENTS REDACTED])" }
func (v Vault) GoString() string { return v.String() }
func (d *Database) Vault(ctx context.Context) (Vault, bool, error) {
	var vault Vault
	found := false
	e := d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT record_id,generation,CASE WHEN typeof(wrapped_key)='blob' AND length(wrapped_key)=124 THEN wrapped_key ELSE NULL END,CASE WHEN typeof(master_cipher)='blob' AND length(master_cipher)=88 THEN master_cipher ELSE NULL END FROM encrypted_vault WHERE singleton=1")
		if e != nil || r == nil {
			return e
		}
		if len(r) != 4 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		id, ok := r[0].(string)
		if !ok || !uuidPattern.MatchString(id) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		generation, ok := r[1].(int64)
		if !ok || generation < 1 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		wrapped, ok := r[2].([]byte)
		if !ok || len(wrapped) != 124 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		master, ok := r[3].([]byte)
		if !ok || len(master) != 88 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		vault = Vault{id, generation, bytes.Clone(wrapped), bytes.Clone(master)}
		found = true
		return nil
	})
	return vault, found, e
}
func (d *Database) InitializeVault(ctx context.Context, recordID string, wrappedKey, masterCipher []byte) error {
	if !uuidPattern.MatchString(recordID) || len(wrappedKey) != 124 || len(masterCipher) != 88 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT 1 FROM wallet_keys WHERE origin='IMPORTED' LIMIT 1")
		if e != nil {
			return e
		}
		if r != nil {
			return walletError(sdk.RECOVERY_INCOMPLETE)
		}
		_, e = tx.Exec("INSERT INTO encrypted_vault VALUES(1,?,1,?,?)", recordID, wrappedKey, masterCipher)
		return e
	})
}
func requireGeneration(tx *sqlite.Tx, generation int64) error {
	if generation < 1 {
		return walletError(sdk.WALLET_LOCKED)
	}
	r, e := dbOne(tx, "SELECT generation FROM encrypted_vault WHERE singleton=1")
	if e != nil {
		return e
	}
	if len(r) != 1 || r[0] != generation {
		return walletError(sdk.WALLET_LOCKED)
	}
	return nil
}
func (d *Database) RequireGeneration(ctx context.Context, generation int64) error {
	return d.atomic(ctx, false, func(tx *sqlite.Tx) error { return requireGeneration(tx, generation) })
}
func (d *Database) RewrapVault(ctx context.Context, generation int64, oldWrapped, newWrapped []byte) error {
	if generation < 1 || generation >= math.MaxInt64 {
		return walletError(sdk.RECOVERY_RANGE_EXCEEDED)
	}
	if len(oldWrapped) != 124 || len(newWrapped) != 124 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := tx.Exec("UPDATE encrypted_vault SET wrapped_key=?,generation=generation+1 WHERE singleton=1 AND generation=? AND wrapped_key=?", newWrapped, generation, oldWrapped)
		if e != nil {
			return e
		}
		if r.Changes != 1 {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		return nil
	})
}
func (d *Database) ReserveImport(ctx context.Context, operation string, generation int64) error {
	if !operationPattern.MatchString(operation) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireGeneration(tx, generation); e != nil {
			return e
		}
		r, e := dbOne(tx, "SELECT origin FROM wallet_keys WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if r != nil {
			if r[0] != "IMPORTED" {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			return nil
		}
		id, e := uuid()
		if e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO wallet_keys(record_id,operation,origin,state) VALUES(?,?,'IMPORTED','PENDING')", id, operation)
		return e
	})
}
func (d *Database) FinishEncryptedImport(ctx context.Context, operation string, public []byte, commitment string, cipher []byte, generation int64) error {
	if !operationPattern.MatchString(operation) || len(public) != 1952 || !commitmentPattern.MatchString(commitment) || len(cipher) != 88 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return d.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireGeneration(tx, generation); e != nil {
			return e
		}
		r, e := dbOne(tx, "SELECT sequence,origin,state,public_key,commitment FROM wallet_keys WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if len(r) != 5 || r[1] != "IMPORTED" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if r[2] == "READY" {
			stored, ok := r[3].([]byte)
			if !ok || !bytes.Equal(stored, public) || r[4] != commitment {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			cipherRow, e := dbOne(tx, "SELECT 1 FROM encrypted_imports WHERE key_sequence=?", r[0])
			if e != nil {
				return e
			}
			if cipherRow == nil {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			return nil
		}
		if r[2] != "PENDING" {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if _, e = tx.Exec("UPDATE wallet_keys SET state='READY',public_key=?,commitment=? WHERE sequence=?", public, commitment, r[0]); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO encrypted_imports VALUES(?,?)", r[0], cipher); e != nil {
			return e
		}
		return audit(tx, "IMPORTED_KEY_READY", map[string]any{"operation": operation})
	})
}
func (d *Database) EncryptedImport(ctx context.Context, keySequence int64) ([]byte, error) {
	if keySequence < 1 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	var cipher []byte
	e := d.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT CASE WHEN typeof(cipher)='blob' AND length(cipher)=88 THEN cipher ELSE NULL END FROM encrypted_imports WHERE key_sequence=?", keySequence)
		if e != nil {
			return e
		}
		if r == nil {
			return walletError(sdk.RECOVERY_INCOMPLETE)
		}
		raw, ok := r[0].([]byte)
		if !ok || len(raw) != 88 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		cipher = bytes.Clone(raw)
		return nil
	})
	return cipher, e
}
