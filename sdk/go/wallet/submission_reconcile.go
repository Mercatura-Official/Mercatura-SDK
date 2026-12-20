// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"sort"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/journalaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func (s *Submitter) activeTransaction(ctx context.Context, transaction wire.Transaction, status ProviderStatus) (bool, *int64, error) {
	if block := transaction.AdditionalFields()["blockhash"]; block != nil {
		text, ok := block.(string)
		if !ok {
			return false, nil, walletError(sdk.INVALID_RESPONSE_FIELD)
		}
		hash, e := id.ParseBlockHash(text)
		if e != nil {
			return false, nil, e
		}
		header, e := s.provider.Header(ctx, hash)
		if e != nil {
			return false, nil, e
		}
		if header.Confirmations > 0 {
			if header.Height < 1 || header.Height > status.Height {
				return false, nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			active, e := s.provider.BlockHash(ctx, header.Height)
			if e != nil {
				return false, nil, e
			}
			if active == hash {
				confirmations := status.Height - header.Height + 1
				return true, &confirmations, nil
			}
		}
		return false, nil, nil
	}
	pool, e := s.provider.MempoolSnapshot(ctx, 0)
	if e != nil {
		return false, nil, e
	}
	if pool.TipHash != status.BlockHash {
		return false, nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	for _, txid := range pool.TransactionIDs {
		if txid == transaction.ID() {
			zero := int64(0)
			return true, &zero, nil
		}
	}
	return false, nil, nil
}

// Reconcile observes only the original transaction and positively verified
// competing spenders. It never constructs, signs, broadcasts or replays anything.
// Missing, pruned, removed or orphaned evidence leaves a durable global hold.
func (s *Submitter) Reconcile(ctx context.Context, operation, claim string) (SubmissionStatus, error) {
	var result SubmissionStatus
	if s == nil || s.database == nil {
		return result, walletError(sdk.INVALID_CONFIGURATION)
	}
	ctx, release, e := s.database.leaseContext(ctx)
	if e != nil {
		return result, e
	}
	defer release()
	journal, e := s.journal.LeaseOwned(journalaccess.Controller())
	if e != nil {
		return result, e
	}
	defer journal.Close()
	original, e := s.original(ctx, operation, claim)
	if e != nil {
		return result, e
	}
	op := original.operation
	if !map[string]bool{"SUBMITTING": true, "AMBIGUOUS": true, "SUBMITTED": true, "CONFIRMED": true, "CONFLICTED": true, "RECONCILIATION": true}[op.State] {
		return result, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	if e = s.transition(ctx, op, "RECONCILIATION", "RECONCILIATION_STARTED", map[string]any{"txid": original.transaction.ID().String()}); e != nil {
		return result, e
	}
	op, found, e := s.store.Operation(ctx, operation)
	if e != nil {
		return result, e
	}
	if !found {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	status, e := s.provider.Status(ctx)
	if e != nil {
		return result, e
	}
	journalID, e := s.journalID(operation)
	if e != nil {
		return result, e
	}
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT journal_id,raw_hash FROM wallet_submissions WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != journalID || row[1] != original.digest {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil
	})
	if e != nil {
		return result, e
	}
	saved, e := journal.Evidence(ctx, journalID)
	if e != nil {
		return result, e
	}
	expected, e := s.evidence(original)
	if e != nil {
		return result, e
	}
	if saved != nil && (saved.Kind != "broadcast" || !canonicalEqual(saved.Evidence(), expected, 16777216)) {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	state := "UNKNOWN"
	var confirmations *int64
	observed, e := s.provider.Transaction(ctx, original.transaction.ID(), nil)
	if e != nil {
		return result, e
	}
	if observed.Availability == Present {
		if !observed.Transaction.Valid() {
			return result, walletError(sdk.INVALID_TRANSACTION)
		}
		decoded, e := wire.Decode(observed.Transaction.Raw(), wire.Limits{MaximumBytes: s.database.Policy().MaximumTransactionBytes()})
		if e != nil {
			return result, e
		}
		if decoded.ID() != original.transaction.ID() || decoded.WitnessID() != original.transaction.WitnessID() || !bytes.Equal(decoded.Raw(), original.raw) {
			return result, walletError(sdk.RECONCILIATION_REQUIRED)
		}
		active, count, e := s.activeTransaction(ctx, observed.Transaction, status)
		if e != nil {
			return result, e
		}
		if active {
			confirmations = count
			state = "SUBMITTED"
			if count != nil && *count > 0 {
				state = "CONFIRMED"
			}
		}
	}
	if state == "UNKNOWN" {
		spenders := map[id.TransactionID]bool{}
		points := map[id.Outpoint]bool{}
		for _, input := range original.transaction.Inputs() {
			points[input.Outpoint()] = true
			row, found, e := s.store.Output(ctx, input.Outpoint())
			if e != nil {
				return result, e
			}
			if found && row.Observation.state == OutputSpent && row.Observation.spending != nil && *row.Observation.spending != original.transaction.ID() {
				spenders[*row.Observation.spending] = true
			}
		}
		ordered := make([]string, 0, len(spenders))
		for txid := range spenders {
			ordered = append(ordered, txid.String())
		}
		sort.Strings(ordered)
		for _, text := range ordered {
			txid, _ := id.ParseTransactionID(text)
			other, e := s.provider.Transaction(ctx, txid, nil)
			if e != nil {
				return result, e
			}
			if other.Availability != Present {
				continue
			}
			if !other.Transaction.Valid() {
				return result, walletError(sdk.INVALID_TRANSACTION)
			}
			decoded, e := wire.Decode(other.Transaction.Raw(), wire.Limits{})
			if e != nil {
				return result, e
			}
			if decoded.ID() != txid {
				return result, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			overlap := false
			for _, input := range decoded.Inputs() {
				if points[input.Outpoint()] {
					overlap = true
					break
				}
			}
			if !overlap {
				return result, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			active, _, e := s.activeTransaction(ctx, other.Transaction, status)
			if e != nil {
				return result, e
			}
			if active {
				state = "CONFLICTED"
				break
			}
		}
	}
	after, e := s.provider.Status(ctx)
	if e != nil {
		return result, e
	}
	if !sameProviderStatus(status, after) {
		return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	target := state
	if state == "UNKNOWN" {
		target = "RECONCILIATION"
	}
	if state == "SUBMITTED" || state == "CONFIRMED" {
		if saved == nil {
			// An interruption may have occurred after wallet intent but before journal
			// preparation. Positive exact public evidence can establish the missing
			// journal identity without dispatching the financial operation.
			if e = journal.Prepare(ctx, journalID, "broadcast", expected); e != nil {
				return result, e
			}
		}
		if e = journal.ReconcileBroadcast(ctx, journalID); e != nil {
			return result, e
		}
	}
	if e = s.transition(ctx, op, target, "ORIGINAL_RECONCILED", map[string]any{"txid": original.transaction.ID().String(), "result": state, "confirmations": nullableHeight(confirmations), "tip": status.BlockHash.String()}); e != nil {
		return result, e
	}
	return SubmissionStatus{operation, original.transaction.ID(), state, confirmations, status.BlockHash}, nil
}
