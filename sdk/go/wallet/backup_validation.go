// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"path/filepath"
	"strings"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func validPassword(password []byte) bool { return len(password) >= 1 && len(password) <= 1024 }
func uuidBytes(value string) ([]byte, error) {
	if !uuidPattern.MatchString(value) {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	raw, e := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	if e != nil || len(raw) != 16 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return raw, nil
}
func validateSubmissionSnapshots(ctx context.Context, walletPath, journalPath string, policy backupPolicy) error {
	database, e := OpenDatabase(ctx, walletPath, StoragePolicy{})
	if e != nil {
		return e
	}
	defer database.Close()
	needed := false
	e = database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT 1 FROM wallet_submissions LIMIT 1")
		needed = row != nil
		return e
	})
	if e != nil {
		return e
	}
	if needed && journalPath == "" {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if journalPath == "" {
		return nil
	}
	if _, e = privateFile(journalPath); e != nil {
		return e
	}
	journal, e := transactions.NewJournal(ctx, journalPath, transactions.JournalPolicy{})
	if e != nil {
		return e
	}
	defer journal.Close()
	identity, e := database.Identity()
	if e != nil {
		return e
	}
	encoded, e := identity.Encode()
	if e != nil {
		return e
	}
	scope := map[string]any{"wallet_id": identity.WalletID(), "identity_sha256": shaHex([]byte(encoded))}
	after := int64(0)
	for {
		var rows [][]any
		e = database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			page, e := tx.Query("SELECT s.operation_sequence,s.journal_id,s.raw_hash,o.operation,o.state FROM wallet_submissions s JOIN wallet_operations o ON o.sequence=s.operation_sequence WHERE s.operation_sequence>? ORDER BY s.operation_sequence LIMIT 128", 128, after)
			rows = page.Rows
			return e
		})
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		for _, row := range rows {
			if e = backupBudget(ctx, filepath.Dir(walletPath), policy); e != nil {
				return e
			}
			sequence, e := rowNumber(row, 0)
			if e != nil || sequence <= after {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			journalID, ok := row[1].(string)
			rawHash, hok := row[2].(string)
			operation, ook := row[3].(string)
			state, sok := row[4].(string)
			if !ok || !hok || !ook || !sok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			record, e := journal.Evidence(ctx, journalID)
			if e != nil {
				return e
			}
			if record == nil {
				if state != "SUBMITTING" && state != "AMBIGUOUS" && state != "RECONCILIATION" {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
			} else {
				evidence := record.Evidence()
				saved, ok := evidence["scope"].(map[string]any)
				raw, rok := evidence["raw"].(string)
				if !ok || !rok || record.Kind != "broadcast" || !canonicalEqual(saved, scope, 4096) || evidence["operation"] != operation {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				decoded, e := hex.DecodeString(raw)
				if e != nil || shaHex(decoded) != rawHash {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
			}
			after = sequence
		}
	}
}

// BackupFreshness compares local retained evidence only. CURRENT is not an
// independently trusted anti-rollback guarantee and does not authorize spending.
func BackupFreshness(ctx context.Context, database *Database) (string, error) {
	if database == nil {
		return "UNKNOWN", walletError(sdk.INVALID_PARAMETER)
	}
	status := "UNKNOWN"
	e := database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		saved, e := internalCheckpoint(tx, "__sdk6_backup")
		if e != nil {
			return e
		}
		if saved == nil {
			return nil
		}
		held, e := recoveryHeld(tx)
		if e != nil {
			return e
		}
		holds, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')")
		if e != nil {
			return e
		}
		if held || holds != nil {
			return nil
		}
		fingerprint, e := backupFingerprint(tx)
		if e != nil {
			return e
		}
		raw, e := walletJSON(map[string]any{"fingerprint": fingerprint}, 1024)
		if e != nil {
			return e
		}
		old, e := walletJSON(map[string]any{"fingerprint": saved["fingerprint"]}, 1024)
		if e != nil {
			return e
		}
		status = "STALE"
		if bytes.Equal(raw, old) {
			status = "CURRENT"
		}
		return nil
	})
	return status, e
}
