// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func shaHex(v []byte) string { h := sha256.Sum256(v); return hex.EncodeToString(h[:]) }

// ApprovalEnvelope binds public identity, original unsigned bytes and the exact
// canonical request. It is immutable intent, not a signing authority.
func ApprovalEnvelope(database *Database, raw []byte, request map[string]any) (map[string]any, error) {
	if database == nil || len(raw) < 1 || len(raw) > 8388608 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := database.Identity()
	if e != nil {
		return nil, e
	}
	encoded, e := identity.Encode()
	if e != nil {
		return nil, e
	}
	payload, e := walletJSON(request, 1048576)
	if e != nil {
		return nil, e
	}
	return map[string]any{"wallet_id": identity.WalletID(), "identity_sha256": shaHex([]byte(encoded)), "unsigned_sha256": shaHex(raw), "request_sha256": shaHex(payload)}, nil
}

// ApprovedConstruction is copied immutable durable intent. Accessors return
// independent bytes/maps; it cannot grant or renew a financial operation claim.
type ApprovedConstruction struct {
	operation, claim, state string
	version                 int64
	raw, request            []byte
}

func (c ApprovedConstruction) Operation() string       { return c.operation }
func (c ApprovedConstruction) State() string           { return c.state }
func (c ApprovedConstruction) OperationVersion() int64 { return c.version }
func (c ApprovedConstruction) Raw() []byte             { return bytes.Clone(c.raw) }
func (c ApprovedConstruction) Request() (map[string]any, error) {
	return decodeWalletJSON(c.request, 1048576)
}

// SigningStore borrows the wallet database. Construction exposes retained public
// approvals only; mutation and one-time execution are confined to controllers.
type SigningStore struct {
	database *Database
	store    *StateStore
}

func NewSigningStore(database *Database) (*SigningStore, error) {
	store, e := NewStateStore(database)
	if e != nil {
		return nil, e
	}
	return &SigningStore{database, store}, nil
}
func canonicalEqual(a, b map[string]any, maximum int) bool {
	x, e := walletJSON(a, maximum)
	if e != nil {
		return false
	}
	y, e := walletJSON(b, maximum)
	return e == nil && bytes.Equal(x, y)
}
func (s *SigningStore) retainRequest(ctx context.Context, operation string, raw []byte, request map[string]any, generation int64) error {
	envelope, e := ApprovalEnvelope(s.database, raw, request)
	if e != nil {
		return e
	}
	payload, e := walletJSON(request, 1048576)
	if e != nil {
		return e
	}
	if len(raw) > s.database.Policy().MaximumTransactionBytes() {
		return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireIssuance(tx); e != nil {
			return e
		}
		if e := requireGeneration(tx, generation); e != nil {
			return e
		}
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		op, e := s.store.storedOperation(row)
		if e != nil {
			return e
		}
		approval, e := op.Approval()
		if e != nil {
			return e
		}
		intent, ok := approval["intent"].(map[string]any)
		if !ok || !canonicalEqual(intent, envelope, 4096) {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		prior, e := dbOne(tx, "SELECT raw_hash,request_hash FROM wallet_constructions WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if prior != nil {
			if prior[0] != envelope["unsigned_sha256"] || prior[1] != envelope["request_sha256"] {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			return nil
		}
		if op.State != "APPROVED" || op.Claim != "" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if _, e = tx.Exec("INSERT INTO wallet_constructions VALUES(?,?,?,?,?)", op.Sequence, raw, payload, envelope["unsigned_sha256"], envelope["request_sha256"]); e != nil {
			return e
		}
		return walletAudit(tx, "SIGNING_REQUEST_RETAINED", map[string]any{"unsigned_sha256": envelope["unsigned_sha256"], "request_sha256": envelope["request_sha256"]}, op.Sequence)
	})
}
func (s *SigningStore) completeReservation(ctx context.Context, operation, claim string, generation int64) error {
	return s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireIssuance(tx); e != nil {
			return e
		}
		if e := requireGeneration(tx, generation); e != nil {
			return e
		}
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		op, e := s.store.storedOperation(row)
		if e != nil {
			return e
		}
		if op.Claim == "" || op.Claim != claim || op.State != "RESERVED" && op.State != "CONSTRUCTED" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		construction, e := dbOne(tx, "SELECT 1 FROM wallet_constructions WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if construction == nil {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if op.State == "RESERVED" {
			if _, e = tx.Exec("UPDATE wallet_operations SET state='CONSTRUCTED',version=version+1 WHERE sequence=?", op.Sequence); e != nil {
				return e
			}
			return walletAudit(tx, "CONSTRUCTION_RESERVATION_COMPLETE", map[string]any{}, op.Sequence)
		}
		return nil
	})
}
func (s *SigningStore) Construction(ctx context.Context, operation, claim string) (ApprovedConstruction, error) {
	var result ApprovedConstruction
	if s == nil || s.database == nil || !operationPattern.MatchString(operation) || claim != "" && !uuidPattern.MatchString(claim) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		op, e := s.store.storedOperation(row)
		if e != nil {
			return e
		}
		if op.Claim != claim || claim == "" && op.State != "APPROVED" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		row, e = dbOne(tx, "SELECT CASE WHEN typeof(unsigned_raw)='blob' AND length(unsigned_raw) BETWEEN 1 AND 8388608 THEN unsigned_raw ELSE NULL END,CASE WHEN typeof(request)='blob' AND length(request) BETWEEN 2 AND 1048576 THEN request ELSE NULL END,raw_hash,request_hash FROM wallet_constructions WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 4 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		raw, ok := row[0].([]byte)
		payload, pok := row[1].([]byte)
		if !ok || !pok || shaHex(raw) != row[2] || shaHex(payload) != row[3] {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		request, e := decodeWalletJSON(payload, 1048576)
		if e != nil {
			return e
		}
		envelope, e := ApprovalEnvelope(s.database, raw, request)
		if e != nil {
			return e
		}
		approval, e := op.Approval()
		if e != nil {
			return e
		}
		intent, ok := approval["intent"].(map[string]any)
		if !ok || !canonicalEqual(intent, envelope, 4096) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		result = ApprovedConstruction{operation, claim, op.State, op.Version, bytes.Clone(raw), bytes.Clone(payload)}
		return nil
	})
	return result, e
}
func (s *SigningStore) beginSigning(ctx context.Context, c ApprovedConstruction, generation int64) (string, error) {
	request, e := c.Request()
	if e != nil {
		return "", e
	}
	envelope, e := ApprovalEnvelope(s.database, c.raw, request)
	if e != nil {
		return "", e
	}
	owner, e := uuid()
	if e != nil {
		return "", e
	}
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireIssuance(tx); e != nil {
			return e
		}
		if e := requireGeneration(tx, generation); e != nil {
			return e
		}
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", c.operation)
		if e != nil {
			return e
		}
		op, e := s.store.storedOperation(row)
		if e != nil {
			return e
		}
		if op.Claim == "" || op.Claim != c.claim || op.Version != c.version || op.State != "CONSTRUCTED" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		approval, e := op.Approval()
		if e != nil {
			return e
		}
		intent, ok := approval["intent"].(map[string]any)
		if !ok || !canonicalEqual(intent, envelope, 4096) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		hashes, e := dbOne(tx, "SELECT raw_hash,request_hash FROM wallet_constructions WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(hashes) != 2 || hashes[0] != envelope["unsigned_sha256"] || hashes[1] != envelope["request_sha256"] {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		holds, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')")
		if e != nil {
			return e
		}
		if holds != nil {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if _, e = tx.Exec("INSERT INTO wallet_signing_claims VALUES(?,?,'STARTED')", op.Sequence, owner); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state='EXTERNAL_SIGNING',version=version+1 WHERE sequence=?", op.Sequence); e != nil {
			return e
		}
		return walletAudit(tx, "LOCAL_SIGNING_STARTED", map[string]any{}, op.Sequence)
	})
	return owner, e
}
func (s *SigningStore) retainPartial(ctx context.Context, operation, claim, owner string, payload []byte) error {
	if len(payload) < 5 || len(payload) > 8388608 {
		return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	digest := shaHex(payload)
	return s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT o.sequence,o.claim,s.owner,s.phase FROM wallet_operations o JOIN wallet_signing_claims s ON s.operation_sequence=o.sequence WHERE o.operation=?", operation)
		if e != nil {
			return e
		}
		if len(row) != 4 || row[1] != claim || row[2] != owner || row[3] != "STARTED" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if _, e = tx.Exec("INSERT INTO wallet_psbt_artifacts(operation_sequence,kind,payload,sha256) VALUES(?,'PARTIAL',?,?)", row[0], payload, digest); e != nil {
			return e
		}
		return walletAudit(tx, "LOCAL_SIGNING_EVIDENCE_RETAINED", map[string]any{"sha256": digest}, row[0])
	})
}

// SigningArtifact exposes copied permanent public PSBT evidence. It contains
// signatures and public transaction data, never private custody or new authority.
type SigningArtifact struct {
	Sequence     int64
	Kind, SHA256 string
	payload      []byte
}

func (a SigningArtifact) Bytes() []byte { return bytes.Clone(a.payload) }
func (s *SigningStore) ArtifactPage(ctx context.Context, operation, claim string, after int64, limit int) ([]SigningArtifact, error) {
	if s == nil || s.database == nil {
		return nil, walletError(sdk.INVALID_CONFIGURATION)
	}
	if _, e := s.Construction(ctx, operation, claim); e != nil {
		return nil, e
	}
	limit, e := s.database.page(after, limit)
	if e != nil {
		return nil, e
	}
	var result []SigningArtifact
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT a.sequence,a.kind,CASE WHEN typeof(a.payload)='blob' AND length(a.payload) BETWEEN 5 AND 8388608 THEN a.payload ELSE NULL END,a.sha256 FROM wallet_psbt_artifacts a JOIN wallet_operations o ON o.sequence=a.operation_sequence WHERE o.operation=? AND a.sequence>? ORDER BY a.sequence LIMIT ?", limit, operation, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			seq, ok := row[0].(int64)
			kind, kok := row[1].(string)
			payload, pok := row[2].([]byte)
			digest, dok := row[3].(string)
			if !ok || seq < 1 || !kok || !pok || !dok || kind != "PARTIAL" && kind != "EXPORTED" && kind != "SIGNED" || shaHex(payload) != digest {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if _, e := psbt.ParseBytes(payload); e != nil {
				return e
			}
			result = append(result, SigningArtifact{seq, kind, digest, bytes.Clone(payload)})
		}
		return nil
	})
	return result, e
}
