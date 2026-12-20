// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"fmt"
	"math"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func (r *Recovery) Step(ctx context.Context) (RecoveryProgress, error) {
	var result RecoveryProgress
	if r == nil || r.database == nil || ctx == nil || r.gate == nil {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	select {
	case r.pending <- struct{}{}:
		defer func() { <-r.pending }()
	default:
		return result, walletError(sdk.QUEUE_LIMIT_EXCEEDED)
	}
	select {
	case r.gate <- struct{}{}:
		defer func() { <-r.gate }()
	case <-ctx.Done():
		return result, walletContextError(ctx)
	}
	ctx, release, e := r.database.leaseContext(ctx)
	if e != nil {
		return result, e
	}
	defer release()
	return r.step(ctx)
}
func (r *Recovery) rangeStep(ctx context.Context, name string) (RecoveryProgress, error) {
	budget := r.database.Policy().MutationBatch()
	processed := 0
	for processed < budget {
		var value map[string]any
		e := r.database.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; value, e = internalCheckpoint(tx, name); return e })
		if e != nil {
			return RecoveryProgress{}, e
		}
		if len(value) != 4 {
			return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		account, e := cursorNumber(value, "account")
		if e != nil || account > math.MaxUint32 {
			return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		branch, e := cursorNumber(value, "branch")
		if e != nil || branch > 2 {
			return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		index, e := cursorNumber(value, "index")
		if e != nil || index > 1<<32 {
			return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		targets, e := requestArray(value, "targets")
		if e != nil || len(targets) != 2 {
			return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		var limits [2]int64
		for i, v := range targets {
			n, ok := jsonInt(v)
			if !ok || n < 0 || n > 1<<32 {
				return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			limits[i] = n
		}
		if branch == 2 {
			break
		}
		next := make(map[string]any, len(value))
		for k, v := range value {
			next[k] = v
		}
		if index < limits[branch] {
			if e = r.recoverKey(ctx, uint32(account), uint32(branch), uint32(index)); e != nil {
				return RecoveryProgress{}, e
			}
			next["index"] = index + 1
		} else {
			next["branch"] = branch + 1
			next["index"] = 0
		}
		processed++
		e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := sameCheckpoint(tx, name, value); e != nil {
				return e
			}
			state, e := recoveryState(tx)
			if e != nil {
				return e
			}
			if state == nil || state["phase"] == "COMPLETE" {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			return saveInternalCheckpoint(tx, name, next, next["branch"] == int64(2))
		})
		if e != nil {
			return RecoveryProgress{}, e
		}
		if next["branch"] == int64(2) {
			break
		}
	}
	return RecoveryProgress{"RECOVERING_KEYS", processed, false}, nil
}
func (r *Recovery) step(ctx context.Context) (RecoveryProgress, error) {
	var state, work map[string]any
	pending := ""
	e := r.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		state, e = recoveryState(tx)
		if e != nil {
			return e
		}
		if state == nil {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if e = standardRecoveryScope(tx, state); e != nil {
			return e
		}
		if state["phase"] == "COMPLETE" || state["issuance_evidence"] == nil || state["financial_evidence"] == nil {
			return nil
		}
		row, e := dbOne(tx, "SELECT name FROM wallet_checkpoints WHERE name>=? AND name<? AND complete=0 ORDER BY name LIMIT 1", recoveryRanges, recoveryRanges+"~")
		if e != nil {
			return e
		}
		if row != nil {
			var ok bool
			pending, ok = row[0].(string)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		}
		work, e = internalCheckpoint(tx, recoveryVerify)
		return e
	})
	if e != nil {
		return RecoveryProgress{}, e
	}
	if state["phase"] == "COMPLETE" {
		return RecoveryProgress{"COMPLETE", 0, true}, nil
	}
	if state["issuance_evidence"] == nil || state["financial_evidence"] == nil {
		return RecoveryProgress{"RECONCILIATION_REQUIRED", 0, false}, nil
	}
	if pending != "" {
		return r.rangeStep(ctx, pending)
	}
	if len(work) != 3 {
		return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	stage, e := cursorString(work, "stage")
	if e != nil {
		return RecoveryProgress{}, e
	}
	account, ok := jsonInt(work["account_after"])
	if !ok || account < -1 || account > math.MaxUint32 {
		return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	operationAfter, e := cursorNumber(work, "operation_after")
	if e != nil {
		return RecoveryProgress{}, e
	}
	budget := r.database.Policy().MutationBatch()
	next := make(map[string]any, len(work))
	for k, v := range work {
		next[k] = v
	}
	switch stage {
	case "accounts":
		count := 0
		e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := sameCheckpoint(tx, recoveryVerify, work); e != nil {
				return e
			}
			page, e := tx.Query("SELECT DISTINCT account FROM key_counters WHERE account>? ORDER BY account LIMIT ?", budget, account, budget)
			if e != nil {
				return e
			}
			for _, row := range page.Rows {
				n, e := rowNumber(row, 0)
				if e != nil {
					return e
				}
				rangeValue, e := internalCheckpoint(tx, recoveryRanges+fmt.Sprintf("%08x", n))
				if e != nil {
					return e
				}
				if rangeValue == nil {
					return walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
				branch, e := cursorNumber(rangeValue, "branch")
				if e != nil {
					return e
				}
				if branch != 2 {
					return walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
				next["account_after"] = n
				count++
			}
			if count == 0 {
				next["stage"] = "addresses"
			}
			return saveInternalCheckpoint(tx, recoveryVerify, next, false)
		})
		return RecoveryProgress{"VERIFYING_ISSUANCE", count, false}, e
	case "addresses":
		count := 0
		e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := sameCheckpoint(tx, recoveryVerify, work); e != nil {
				return e
			}
			current, e := recoveryState(tx)
			if e != nil {
				return e
			}
			if current == nil || current["phase"] == "COMPLETE" {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			maximum, e := dbOne(tx, "SELECT coalesce(max(sequence),0) FROM wallet_addresses")
			if e != nil {
				return e
			}
			current["address_target"] = maximum[0]
			after, e := cursorNumber(current, "address_after")
			if e != nil {
				return e
			}
			page, e := tx.Query("SELECT sequence FROM wallet_addresses WHERE sequence>? ORDER BY sequence LIMIT ?", budget, after, budget)
			if e != nil {
				return e
			}
			for _, row := range page.Rows {
				if _, e = tx.Exec("UPDATE wallet_address_scan SET from_height=0,anchor_hash=NULL,scan_required=1 WHERE address_sequence=?", row[0]); e != nil {
					return e
				}
				current["address_after"] = row[0]
				count++
			}
			if count == 0 {
				current["phase"] = "SCANNING"
				next["stage"] = "begin_replay"
			}
			if e = saveInternalCheckpoint(tx, "__sdk6_recovery", current, false); e != nil {
				return e
			}
			return saveInternalCheckpoint(tx, recoveryVerify, next, false)
		})
		return RecoveryProgress{"PREPARING_SCAN", count, false}, e
	case "begin_replay":
		if r.monitor == nil {
			return RecoveryProgress{"SCANNING_REQUIRED", 0, false}, nil
		}
		status, e := r.monitor.status(ctx)
		if e != nil {
			return RecoveryProgress{}, e
		}
		if !status.Synchronized || status.AvailableFromHeight > 1 {
			return RecoveryProgress{}, walletError(sdk.RECOVERY_HISTORY_UNAVAILABLE)
		}
		e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := sameCheckpoint(tx, recoveryVerify, work); e != nil {
				return e
			}
			old, e := dbOne(tx, "SELECT height,block_hash FROM wallet_sync")
			if e != nil {
				return e
			}
			height, e := rowNumber(old, 0)
			if e != nil {
				return e
			}
			if height < 0 {
				height = 0
			}
			genesis := r.database.state.identity.Network().GenesisHash()
			hash := old[1]
			if hash == nil {
				hash = genesis
			}
			if _, e = tx.Exec("INSERT OR IGNORE INTO wallet_chain_anchors(height,block_hash,previous_hash,active) VALUES(0,?,NULL,1)", genesis); e != nil {
				return e
			}
			rollback := map[string]any{"phase": "HISTORY", "done": false, "old_height": height, "old_hash": hash, "new_height": status.Height, "ancestor_height": 0, "ancestor_hash": genesis, "after": 0}
			if e = saveInternalCheckpoint(tx, "__sdk6_reorg", rollback, false); e != nil {
				return e
			}
			if _, e = tx.Exec("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1"); e != nil {
				return e
			}
			next["stage"] = "scan"
			return saveInternalCheckpoint(tx, recoveryVerify, next, false)
		})
		return RecoveryProgress{"PREPARING_HISTORICAL_REPLAY", 0, false}, e
	case "scan":
		if r.monitor == nil {
			return RecoveryProgress{"SCANNING_REQUIRED", 0, false}, nil
		}
		progress, e := r.monitor.Step(ctx)
		if e != nil {
			return RecoveryProgress{}, e
		}
		if !progress.Complete {
			return RecoveryProgress{"SCANNING", progress.Events, false}, nil
		}
		e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := sameCheckpoint(tx, recoveryVerify, work); e != nil {
				return e
			}
			next["stage"] = "operations"
			next["operation_after"] = 0
			return saveInternalCheckpoint(tx, recoveryVerify, next, false)
		})
		return RecoveryProgress{"VERIFYING_FINANCIAL_RECORDS", 0, false}, e
	case "operations":
		return r.verifyOperations(ctx, work, next, operationAfter, budget)
	case "finish":
		if r.monitor == nil {
			return RecoveryProgress{"SCANNING_REQUIRED", 0, false}, nil
		}
		status, e := r.monitor.status(ctx)
		if e != nil {
			return RecoveryProgress{}, e
		}
		if r.journal != nil {
			unresolved, e := r.journal.HasUnresolved(ctx)
			if e != nil {
				return RecoveryProgress{}, e
			}
			if unresolved {
				return RecoveryProgress{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
		}
		e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := sameCheckpoint(tx, recoveryVerify, work); e != nil {
				return e
			}
			current, e := recoveryState(tx)
			if e != nil {
				return e
			}
			if current == nil {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			pending, e := dbOne(tx, "SELECT 1 FROM wallet_checkpoints WHERE name>=? AND name<? AND complete=0 LIMIT 1", recoveryRanges, recoveryRanges+"~")
			if e != nil {
				return e
			}
			sync, e := dbOne(tx, "SELECT state,height,block_hash FROM wallet_sync")
			if e != nil {
				return e
			}
			holds, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SIGNED','EXTERNAL_SIGNING','SUBMITTING','AMBIGUOUS','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')")
			if e != nil {
				return e
			}
			if pending != nil || len(sync) != 3 || sync[0] != "READY" || sync[1] != status.Height || sync[2] != status.BlockHash.String() || !status.Synchronized || holds != nil {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			current["phase"] = "COMPLETE"
			if e = saveInternalCheckpoint(tx, "__sdk6_recovery", current, true); e != nil {
				return e
			}
			return walletAudit(tx, "RECOVERY_COMPLETE", map[string]any{"tip": status.BlockHash.String()}, nil)
		})
		return RecoveryProgress{"COMPLETE", 0, e == nil}, e
	default:
		return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
}
func (r *Recovery) verifyOperations(ctx context.Context, work, next map[string]any, after int64, budget int) (RecoveryProgress, error) {
	if max := r.database.Policy().MaximumPageSize(); budget > max {
		budget = max
	}
	operations, e := r.store.OperationPage(ctx, after, budget)
	if e != nil {
		return RecoveryProgress{}, e
	}
	for _, operation := range operations {
		signed, found, e := r.store.SignedEvidence(ctx, operation.Operation)
		if e != nil {
			return RecoveryProgress{}, e
		}
		if !found && map[string]bool{"SIGNED": true, "EXTERNAL_SIGNING": true, "SUBMITTING": true, "AMBIGUOUS": true, "CONFLICTED": true, "RECONCILIATION": true}[operation.State] {
			return RecoveryProgress{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if found {
			if r.provider == nil {
				return RecoveryProgress{"WAITING_FOR_PUBLIC_EVIDENCE", 0, false}, nil
			}
			if map[string]bool{"APPROVED": true, "RESERVED": true, "CONSTRUCTED": true, "CANCELLED": true}[operation.State] {
				return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			evidence, e := r.provider.Transaction(ctx, signed.TransactionID(), nil)
			if e != nil {
				return RecoveryProgress{}, e
			}
			if evidence.Availability != Present || !evidence.Transaction.Valid() || !bytes.Equal(evidence.Transaction.Raw(), signed.Raw()) {
				return RecoveryProgress{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			transaction, e := wire.Decode(signed.Raw(), wire.Limits{})
			if e != nil {
				return RecoveryProgress{}, e
			}
			state := "SUBMITTED"
			if value := evidence.Transaction.AdditionalFields()["blockhash"]; value != nil {
				text, ok := value.(string)
				if !ok {
					return RecoveryProgress{}, walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				hash, e := id.ParseBlockHash(text)
				if e != nil {
					return RecoveryProgress{}, e
				}
				header, e := r.provider.Header(ctx, hash)
				if e != nil {
					return RecoveryProgress{}, e
				}
				active, e := r.provider.BlockHash(ctx, header.Height)
				if e != nil {
					return RecoveryProgress{}, e
				}
				if header.Confirmations <= 0 || active != hash {
					return RecoveryProgress{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
				state = "CONFIRMED"
			} else {
				pool, e := r.provider.MempoolSnapshot(ctx, 0)
				if e != nil {
					return RecoveryProgress{}, e
				}
				present := false
				for _, txid := range pool.TransactionIDs {
					if txid == transaction.ID() {
						present = true
						break
					}
				}
				if !present {
					return RecoveryProgress{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
			}
			intent := false
			e = r.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
				row, e := dbOne(tx, "SELECT 1 FROM wallet_submissions WHERE operation_sequence=?", operation.Sequence)
				intent = row != nil
				return e
			})
			if e != nil {
				return RecoveryProgress{}, e
			}
			if intent {
				provider, ok := r.provider.(*CoreBlockchainProvider)
				if !ok || r.journal == nil {
					return RecoveryProgress{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
				submitter, e := NewSubmitter(r.database, provider, r.journal)
				if e != nil {
					return RecoveryProgress{}, e
				}
				if _, e = submitter.Reconcile(ctx, operation.Operation, operation.Claim); e != nil {
					return RecoveryProgress{}, e
				}
			} else {
				e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
					row, e := dbOne(tx, "SELECT state,version FROM wallet_operations WHERE sequence=?", operation.Sequence)
					if e != nil {
						return e
					}
					if len(row) != 2 || row[0] != operation.State || row[1] != operation.Version {
						return walletError(sdk.RECOVERY_RECORD_CONFLICT)
					}
					if _, e = tx.Exec("UPDATE wallet_operations SET state=?,version=version+1 WHERE sequence=?", state, operation.Sequence); e != nil {
						return e
					}
					return walletAudit(tx, "RECOVERED_ORIGINAL_PRESENT", map[string]any{"txid": transaction.ID().String()}, operation.Sequence)
				})
				if e != nil {
					return RecoveryProgress{}, e
				}
			}
		}
		next["operation_after"] = operation.Sequence
	}
	if len(operations) == 0 {
		next["stage"] = "finish"
	}
	e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := sameCheckpoint(tx, recoveryVerify, work); e != nil {
			return e
		}
		return saveInternalCheckpoint(tx, recoveryVerify, next, false)
	})
	return RecoveryProgress{"VERIFYING_FINANCIAL_RECORDS", len(operations), false}, e
}
