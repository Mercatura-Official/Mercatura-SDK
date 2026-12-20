// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
	"math"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// These private storage transitions never contact a node or perform signing.
// Typed wallet controllers must verify content, authority and evidence first.
func (s *StateStore) claimOnce(ctx context.Context, operation string, expected int64) (string, error) {
	if !operationPattern.MatchString(operation) || expected < 0 || expected == math.MaxInt64 {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	claim, e := uuid()
	if e != nil {
		return "", e
	}
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT sequence FROM wallet_operations WHERE operation=? AND version=? AND claim IS NULL AND state IN ('APPROVED','RESERVED')", operation, expected)
		if e != nil {
			return e
		}
		if row == nil {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET claim=?,version=version+1 WHERE operation=? AND version=? AND claim IS NULL", claim, operation, expected); e != nil {
			return e
		}
		return walletAudit(tx, "OPERATION_CLAIMED", map[string]any{}, row[0])
	})
	return claim, e
}
func (s *StateStore) reserveInputs(ctx context.Context, operation string, outputs []StoredOutput, generation int64, claim string, revision *int64) error {
	if !operationPattern.MatchString(operation) || len(outputs) < 1 || len(outputs) > s.database.Policy().MutationBatch() {
		return walletError(sdk.INVALID_PARAMETER)
	}
	seen := map[int64]bool{}
	for _, output := range outputs {
		if output.Sequence < 1 || seen[output.Sequence] {
			return walletError(sdk.DUPLICATE_INPUT)
		}
		seen[output.Sequence] = true
	}
	return s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireGeneration(tx, generation); e != nil {
			return e
		}
		if e := requireIssuance(tx); e != nil {
			return e
		}
		sync, e := dbOne(tx, "SELECT state,height FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		if len(sync) != 2 || sync[0] != "READY" {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		height, e := rowNumber(sync, 1)
		if e != nil {
			return e
		}
		holds, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')")
		if e != nil {
			return e
		}
		if holds != nil {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if revision != nil {
			if e = syncRevision(tx, *revision); e != nil {
				return e
			}
		}
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		op, e := s.storedOperation(row)
		if e != nil {
			return e
		}
		if op.State != "APPROVED" || op.Claim != "" && op.Claim != claim {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		for _, expected := range outputs {
			row, e := dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE sequence=?", expected.Sequence)
			if e != nil {
				return e
			}
			current, e := storedOutput(row)
			if e != nil {
				return e
			}
			v := current.Observation
			if current.Version != expected.Version || !v.equal(expected.Observation) || v.state != OutputConfirmed || v.height == nil || *v.height > height || v.coinbase && height-*v.height+1 < 101 {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			psbt, e := dbOne(tx, "SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1", v.point.Transaction.String(), v.point.Index)
			if e != nil {
				return e
			}
			if psbt != nil {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			if _, e = tx.Exec("INSERT INTO wallet_reservations(output_sequence,operation_sequence,active) VALUES(?,?,1)", current.Sequence, op.Sequence); e != nil {
				return e
			}
			if e = refreshOutputBucket(tx, current.Sequence); e != nil {
				return e
			}
		}
		if _, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state='RESERVED',version=version+1 WHERE sequence=?", op.Sequence); e != nil {
			return e
		}
		return walletAudit(tx, "INPUTS_RESERVED", map[string]any{"count": len(outputs)}, op.Sequence)
	})
}
func (s *StateStore) cancelUnsigned(ctx context.Context, operation, claim string) error {
	if !operationPattern.MatchString(operation) || !uuidPattern.MatchString(claim) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		op, e := s.storedOperation(row)
		if e != nil {
			return e
		}
		if op.Claim != claim || op.State != "APPROVED" && op.State != "RESERVED" && op.State != "CONSTRUCTED" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		signed, e := dbOne(tx, "SELECT 1 FROM wallet_signed_evidence WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if signed != nil {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		page, e := tx.Query("SELECT output_sequence FROM wallet_reservations WHERE operation_sequence=? AND active=1 LIMIT 16385", 16384, op.Sequence)
		if e != nil {
			return e
		}
		if page.More {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state='CANCELLED',version=version+1 WHERE sequence=?", op.Sequence); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_reservations SET active=0 WHERE operation_sequence=? AND active=1", op.Sequence); e != nil {
			return e
		}
		for _, row := range page.Rows {
			sequence, e := rowNumber(row, 0)
			if e != nil {
				return e
			}
			if e = refreshOutputBucket(tx, sequence); e != nil {
				return e
			}
		}
		if _, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		return walletAudit(tx, "UNSIGNED_OPERATION_CANCELLED", map[string]any{}, op.Sequence)
	})
}

// persistSigned retains complete original bytes even when authority/readiness was
// revoked after native completion. Quarantine preserves reservations and blocks
// subsequent financial work. A completed native signature is never a rollback.
func (s *StateStore) persistSigned(ctx context.Context, operation, claim, owner string, raw []byte, generation int64, expected []StoredOutput, forceHold bool) (bool, error) {
	if len(raw) < 1 || len(raw) > s.database.Policy().MaximumTransactionBytes() || len(expected) > s.database.Policy().MutationBatch() {
		return false, walletError(sdk.INVALID_PARAMETER)
	}
	transaction, e := wire.Decode(raw, wire.Limits{MaximumBytes: s.database.Policy().MaximumTransactionBytes()})
	if e != nil {
		return false, e
	}
	txid, digest := transaction.ID().String(), shaHex(raw)
	held := forceHold
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		op, e := s.storedOperation(row)
		if e != nil {
			return e
		}
		if op.Claim != claim || claim == "" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		prior, e := dbOne(tx, "SELECT txid,sha256 FROM wallet_signed_evidence WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if prior != nil {
			if prior[0] != txid || prior[1] != digest {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			held = op.State == "RECONCILIATION"
			return nil
		}
		signing, e := dbOne(tx, "SELECT owner,phase FROM wallet_signing_claims WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if op.State != "EXTERNAL_SIGNING" || len(signing) != 2 || signing[0] != owner || signing[1] != "STARTED" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		vault, e := dbOne(tx, "SELECT generation FROM encrypted_vault WHERE singleton=1")
		if e != nil {
			return e
		}
		held = held || len(vault) != 1 || vault[0] != generation
		sync, e := dbOne(tx, "SELECT state FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		held = held || len(sync) != 1 || sync[0] != "READY"
		other, e := dbOne(tx, "SELECT 1 FROM wallet_operations WHERE sequence!=? AND state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED') LIMIT 1", op.Sequence)
		if e != nil {
			return e
		}
		held = held || other != nil
		for _, output := range expected {
			r, e := dbOne(tx, "SELECT o.version,o.state FROM wallet_outputs o JOIN wallet_reservations r ON r.output_sequence=o.sequence WHERE o.sequence=? AND r.operation_sequence=? AND r.active=1", output.Sequence, op.Sequence)
			if e != nil {
				return e
			}
			held = held || len(r) != 2 || r[0] != output.Version || r[1] != "CONFIRMED"
		}
		if _, e = tx.Exec("INSERT INTO wallet_signed_evidence VALUES(?,?,?,?)", op.Sequence, txid, raw, digest); e != nil {
			return e
		}
		state := "SIGNED"
		if held {
			state = "RECONCILIATION"
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state=?,version=version+1 WHERE sequence=?", state, op.Sequence); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_signing_claims SET phase='SIGNED' WHERE operation_sequence=?", op.Sequence); e != nil {
			return e
		}
		return walletAudit(tx, "SIGNED_EVIDENCE_PERSISTED", map[string]any{"txid": txid, "sha256": digest, "quarantined": held}, op.Sequence)
	})
	return held, e
}
