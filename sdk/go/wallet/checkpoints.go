// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"math/big"
	"reflect"
	"unicode/utf8"
)

func walletJSON(value map[string]any, maximum int) ([]byte, error) {
	if value == nil || maximum < 1 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	budget := maximum
	var check func(any, int) error
	check = func(item any, depth int) error {
		budget--
		if budget < 0 || depth > 16 {
			return walletError(sdk.INVALID_PARAMETER)
		}
		switch v := item.(type) {
		case nil, bool:
			return nil
		case string:
			budget -= utf8.RuneCountInString(v) + 2
			if !utf8.ValidString(v) || budget < 0 {
				return walletError(sdk.INVALID_PARAMETER)
			}
			return nil
		case json.Number:
			n, ok := new(big.Int).SetString(v.String(), 10)
			if !ok || n.String() != v.String() || n.BitLen() > 256 {
				return walletError(sdk.INVALID_PARAMETER)
			}
			return nil
		case []byte:
			return walletError(sdk.INVALID_PARAMETER)
		}
		v := reflect.ValueOf(item)
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return nil
		case reflect.Slice, reflect.Array:
			if v.Len() > 4096 {
				return walletError(sdk.INVALID_PARAMETER)
			}
			for i := 0; i < v.Len(); i++ {
				if e := check(v.Index(i).Interface(), depth+1); e != nil {
					return e
				}
			}
			return nil
		case reflect.Map:
			if v.Type().Key().Kind() != reflect.String || v.Len() > 4096 {
				return walletError(sdk.INVALID_PARAMETER)
			}
			for _, key := range v.MapKeys() {
				n := utf8.RuneCountInString(key.String())
				budget -= n + 2
				if n > 128 || !utf8.ValidString(key.String()) || budget < 0 {
					return walletError(sdk.INVALID_PARAMETER)
				}
				if e := check(v.MapIndex(key).Interface(), depth+1); e != nil {
					return e
				}
			}
			return nil
		}
		return walletError(sdk.INVALID_PARAMETER)
	}
	if e := check(value, 0); e != nil {
		return nil, e
	}
	raw, e := canonical.Encode(value, maximum)
	if e != nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return raw, nil
}
func decodeWalletJSON(raw []byte, maximum int) (map[string]any, error) {
	if len(raw) > maximum {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	v, e := (rpc.Codec{ResponseLimit: int64(maximum), DepthLimit: 17, NumericLimit: 80}).Decode(raw)
	if e != nil {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	value, ok := v.(map[string]any)
	if !ok {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	encoded, e := walletJSON(value, maximum)
	if e != nil || !bytes.Equal(encoded, raw) {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return value, nil
}
func checkpointDigest(identity, name string, payload []byte, revision int64) (string, error) {
	if len(identity) > 4096 || len(name) > 128 || len(payload) > 16384 || revision < 0 {
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	for _, text := range []string{identity, name} {
		for _, r := range text {
			if r > 127 {
				return "", walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		}
	}
	var rev [8]byte
	binary.LittleEndian.PutUint64(rev[:], uint64(revision))
	h := sha256.New()
	h.Write([]byte("Mercatura/SDK6/SyncCursor/v1\x00"))
	h.Write([]byte(identity))
	h.Write([]byte("\x00" + name + "\x00"))
	h.Write(rev[:])
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil)), nil
}
func recordCursorIntegrity(tx *sqlite.Tx, name string) error {
	r, e := dbOne(tx, "SELECT CASE WHEN typeof(cursor)='blob' AND length(cursor)<=16384 THEN cursor ELSE NULL END,revision FROM wallet_checkpoints WHERE name=?", name)
	if e != nil {
		return e
	}
	if len(r) != 2 {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	payload, ok := r[0].([]byte)
	revision, good := r[1].(int64)
	if !ok || !good {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	id, e := dbOne(tx, "SELECT payload FROM wallet_identity WHERE singleton=1")
	if e != nil {
		return e
	}
	if len(id) != 1 {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	identity, ok := id[0].(string)
	if !ok {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	proof, e := checkpointDigest(identity, name, payload, revision)
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO wallet_cursor_integrity VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET digest=excluded.digest,revision=excluded.revision", name, proof, revision)
	return e
}
func internalCheckpoint(tx *sqlite.Tx, name string) (map[string]any, error) {
	if !operationPattern.MatchString(name) {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	r, e := dbOne(tx, "SELECT CASE WHEN typeof(cursor)='blob' AND length(cursor)<=16384 THEN cursor ELSE NULL END,revision FROM wallet_checkpoints WHERE name=?", name)
	if e != nil {
		return nil, e
	}
	proof, e := dbOne(tx, "SELECT digest,revision FROM wallet_cursor_integrity WHERE name=?", name)
	if e != nil {
		return nil, e
	}
	if r == nil {
		if proof != nil {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil, nil
	}
	if len(r) != 2 || len(proof) != 2 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	payload, ok := r[0].([]byte)
	revision, good := r[1].(int64)
	if !ok || !good || revision < 0 || proof[1] != revision {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	id, e := dbOne(tx, "SELECT payload FROM wallet_identity WHERE singleton=1")
	if e != nil {
		return nil, e
	}
	if len(id) != 1 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	identity, ok := id[0].(string)
	if !ok {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	digest, e := checkpointDigest(identity, name, payload, revision)
	if e != nil {
		return nil, e
	}
	if proof[0] != digest {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return decodeWalletJSON(payload, 16384)
}
func saveInternalCheckpoint(tx *sqlite.Tx, name string, value map[string]any, complete bool) error {
	if !operationPattern.MatchString(name) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	raw, e := walletJSON(value, 16384)
	if e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO wallet_checkpoints VALUES(?,?,?,0) ON CONFLICT(name) DO UPDATE SET cursor=excluded.cursor,complete=excluded.complete,revision=wallet_checkpoints.revision+1", name, raw, complete); e != nil {
		return e
	}
	return recordCursorIntegrity(tx, name)
}
func jsonInt(v any) (int64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	value, e := n.Int64()
	return value, e == nil
}
func recoveryState(tx *sqlite.Tx) (map[string]any, error) {
	v, e := internalCheckpoint(tx, "__sdk6_recovery")
	if e != nil || v == nil {
		return v, e
	}
	bad := func() (map[string]any, error) { return nil, walletError(sdk.INVALID_RECOVERY_RECORD) }
	if len(v) != 8 {
		return bad()
	}
	for _, name := range []string{"category", "phase", "freshness", "provenance", "address_after", "address_target", "issuance_evidence", "financial_evidence"} {
		if _, ok := v[name]; !ok {
			return bad()
		}
	}
	phase, ok := v["phase"].(string)
	if !ok || !map[string]bool{"RECONCILIATION_REQUIRED": true, "PREPARING_SCAN": true, "SCANNING": true, "OFFLINE_CUSTODY_READY": true, "COMPLETE": true}[phase] {
		return bad()
	}
	category, ok := v["category"].(string)
	if !ok || !map[string]bool{"FULL_ENCRYPTED_WALLET": true, "WATCH_ONLY": true, "MASTER_SEED": true, "PRIVATE_CHILD_KEY": true, "MERCAWEAVE_RECORDS": true}[category] {
		return bad()
	}
	fresh, ok := v["freshness"].(string)
	if !ok || (fresh != "UNKNOWN" && fresh != "VERIFIED_EXTERNAL") {
		return bad()
	}
	if _, ok := v["provenance"].(map[string]any); !ok {
		return bad()
	}
	after, ok := jsonInt(v["address_after"])
	target, good := jsonInt(v["address_target"])
	if !ok || !good || after < 0 || target < after {
		return bad()
	}
	for _, name := range []string{"issuance_evidence", "financial_evidence"} {
		if value := v[name]; value != nil {
			proof, ok := value.(string)
			if !ok || !commitmentPattern.MatchString(proof) {
				return bad()
			}
		}
	}
	if phase == "COMPLETE" || phase == "OFFLINE_CUSTODY_READY" {
		if fresh != "VERIFIED_EXTERNAL" || v["issuance_evidence"] == nil || v["financial_evidence"] == nil {
			return bad()
		}
	}
	return v, nil
}
func requireIssuance(tx *sqlite.Tx) error {
	v, e := recoveryState(tx)
	if e != nil {
		return e
	}
	if v != nil && v["phase"] != "COMPLETE" && v["phase"] != "OFFLINE_CUSTODY_READY" {
		return walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	return nil
}
func recoveryHeld(tx *sqlite.Tx) (bool, error) {
	v, e := recoveryState(tx)
	return v != nil && v["phase"] != "COMPLETE", e
}
