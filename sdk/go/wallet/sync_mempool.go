// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func cursorNumber(v map[string]any, key string) (int64, error) {
	n, ok := jsonInt(v[key])
	if !ok {
		switch value := v[key].(type) {
		case int64:
			n = value
			ok = true
		case int:
			n = int64(value)
			ok = true
		}
	}
	if !ok || n < 0 {
		return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return n, nil
}
func cursorString(v map[string]any, key string) (string, error) {
	s, ok := v[key].(string)
	if !ok {
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return s, nil
}
func rowNumber(row []any, index int) (int64, error) {
	if index >= len(row) {
		return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	n, ok := row[index].(int64)
	if !ok {
		return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return n, nil
}
func (s *Synchronizer) anchored(ctx context.Context, status ProviderStatus) error {
	current, e := s.status(ctx)
	if e != nil {
		return e
	}
	if current.BlockHash != status.BlockHash {
		return walletError(sdk.REORGANIZATION_DETECTED)
	}
	return nil
}
func (s *Synchronizer) mempoolStep(ctx context.Context, revision int64, status ProviderStatus, chain chainCursor) (SyncProgress, error) {
	result := SyncProgress{Height: status.Height}
	pruned := false
	var batch []any
	var stale map[string]any
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := syncRevision(tx, revision); e != nil {
			return e
		}
		latest, e := dbOne(tx, "SELECT coalesce(max(sequence),0) FROM wallet_mempool_batches")
		if e != nil {
			return e
		}
		page, e := tx.Query("SELECT sequence FROM wallet_mempool_items WHERE batch_sequence<? AND processed=1 ORDER BY batch_sequence,processed,sequence LIMIT ?", s.policy.EventsPerStep, latest[0], s.policy.EventsPerStep)
		if e != nil {
			return e
		}
		if len(page.Rows) > 0 {
			for _, row := range page.Rows {
				if _, e = tx.Exec("DELETE FROM wallet_mempool_items WHERE sequence=?", row[0]); e != nil {
					return e
				}
			}
			_, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
			pruned = true
			result.State = "PRUNING_PUBLIC_SCAN_WORK"
			result.Events = len(page.Rows)
			return e
		}
		batch, e = dbOne(tx, "SELECT sequence,node_sequence,fingerprint,tip_hash FROM wallet_mempool_batches WHERE state='OPEN' ORDER BY sequence LIMIT 1")
		if e != nil {
			return e
		}
		stale, e = internalCheckpoint(tx, "__sdk6_mempool_stale")
		return e
	})
	if e != nil || pruned {
		return result, e
	}
	if stale != nil && stale["done"] != true {
		return s.staleMempoolStep(ctx, revision, status, stale)
	}
	if batch == nil {
		snapshot, e := s.provider.MempoolSnapshot(ctx, s.policy.MaximumMempoolTransactions)
		if e != nil {
			return result, e
		}
		if snapshot.TipHash != status.BlockHash {
			return result, walletError(sdk.REORGANIZATION_DETECTED)
		}
		if len(snapshot.TransactionIDs) > s.policy.MaximumMempoolTransactions {
			return result, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		seen := make(map[id.TransactionID]bool, len(snapshot.TransactionIDs))
		var hashes strings.Builder
		for _, txid := range snapshot.TransactionIDs {
			if seen[txid] {
				return result, walletError(sdk.INVALID_RESPONSE_FIELD)
			}
			seen[txid] = true
			hashes.WriteString(txid.String())
		}
		hash := sha256.Sum256([]byte(hashes.String()))
		if snapshot.Fingerprint != hex.EncodeToString(hash[:]) {
			return result, walletError(sdk.INVALID_RESPONSE_FIELD)
		}
		e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := syncRevision(tx, revision); e != nil {
				return e
			}
			latest, e := dbOne(tx, "SELECT sequence,node_sequence,fingerprint,tip_hash,state FROM wallet_mempool_batches ORDER BY sequence DESC LIMIT 1")
			if e != nil {
				return e
			}
			sequence := strconv.FormatUint(snapshot.NodeSequence, 10)
			if latest != nil && latest[1] == sequence && latest[2] == snapshot.Fingerprint && latest[3] == snapshot.TipHash.String() && latest[4] == "COMPLETE" {
				var e error
				id, e := rowNumber(latest, 0)
				if e != nil {
					return e
				}
				result, e = s.finalizeSnapshot(tx, chain, status, id)
				return e
			}
			if _, e = tx.Exec("INSERT INTO wallet_mempool_batches(node_sequence,fingerprint,tip_hash,state) VALUES(?,?,?,'OPEN')", sequence, snapshot.Fingerprint, snapshot.TipHash.String()); e != nil {
				return e
			}
			row, e := dbOne(tx, "SELECT last_insert_rowid()")
			if e != nil {
				return e
			}
			for _, txid := range snapshot.TransactionIDs {
				if _, e = tx.Exec("INSERT INTO wallet_mempool_items(batch_sequence,txid,processed) VALUES(?,?,0)", row[0], txid.String()); e != nil {
					return e
				}
			}
			_, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
			result.State = "MEMPOOL_CAPTURED"
			return e
		})
		return result, e
	}
	batchID, e := rowNumber(batch, 0)
	if e != nil {
		return result, e
	}
	var item []any
	var cursor map[string]any
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		item, e = dbOne(tx, "SELECT sequence,txid FROM wallet_mempool_items WHERE batch_sequence=? AND processed=0 ORDER BY sequence LIMIT 1", batchID)
		if e != nil {
			return e
		}
		cursor, e = internalCheckpoint(tx, "__sdk6_mempool_transaction")
		return e
	})
	if e != nil {
		return result, e
	}
	if item == nil {
		e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := syncRevision(tx, revision); e != nil {
				return e
			}
			if _, e := tx.Exec("UPDATE wallet_mempool_batches SET state='COMPLETE' WHERE sequence=?", batchID); e != nil {
				return e
			}
			_, e := tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
			return e
		})
		result.State = "MEMPOOL_PROCESSED"
		return result, e
	}
	sequence, e := rowNumber(item, 0)
	if e != nil {
		return result, e
	}
	txidText, ok := item[1].(string)
	if !ok {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	txid, e := id.ParseTransactionID(txidText)
	if e != nil {
		return result, e
	}
	if cursor != nil {
		n, e := cursorNumber(cursor, "queue_sequence")
		if e != nil {
			return result, e
		}
		if n != sequence {
			cursor = nil
		}
	}
	phase := "inputs"
	index := int64(0)
	owned := false
	if cursor != nil {
		if len(cursor) != 5 || cursor["txid"] != txidText {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		phase, e = cursorString(cursor, "phase")
		if e != nil {
			return result, e
		}
		index, e = cursorNumber(cursor, "item")
		if e != nil {
			return result, e
		}
		owned, ok = cursor["owned"].(bool)
		if !ok {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	evidence, e := s.provider.Transaction(ctx, txid, nil)
	if e != nil {
		return result, e
	}
	// Missing or newly mined data cannot prove that this captured transaction
	// contains no wallet spend. Keep the pending item and fail closed; the next
	// chain/snapshot pass must establish complete evidence before readiness.
	if evidence.Availability != Present {
		return result, walletError(sdk.RECOVERY_HISTORY_UNAVAILABLE)
	}
	if !evidence.Transaction.Valid() || evidence.Transaction.ID() != txid {
		return result, walletError(sdk.INVALID_TRANSACTION)
	}
	if mined := evidence.Transaction.AdditionalFields()["blockhash"]; mined != nil {
		text, ok := mined.(string)
		if !ok {
			return result, walletError(sdk.INVALID_RESPONSE_FIELD)
		}
		hash, e := id.ParseBlockHash(text)
		if e != nil {
			return result, e
		}
		header, e := s.provider.Header(ctx, hash)
		if e != nil {
			return result, e
		}
		if header.Hash != hash || header.Height < 1 || header.Height > status.Height || header.Confirmations < 1 {
			return result, walletError(sdk.REORGANIZATION_DETECTED)
		}
		active, e := s.provider.BlockHash(ctx, header.Height)
		if e != nil {
			return result, e
		}
		if active != hash {
			return result, walletError(sdk.REORGANIZATION_DETECTED)
		}
		if e = s.anchored(ctx, status); e != nil {
			return result, e
		}
		e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := syncRevision(tx, revision); e != nil {
				return e
			}
			local, e := dbOne(tx, "SELECT height,block_hash FROM wallet_sync WHERE singleton=1")
			if e != nil {
				return e
			}
			if len(local) != 2 || local[0] != status.Height || local[1] != status.BlockHash.String() || chain.height != status.Height+1 {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			if _, e = tx.Exec("UPDATE wallet_mempool_items SET processed=1 WHERE sequence=?", sequence); e != nil {
				return e
			}
			_, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
			return e
		})
		return SyncProgress{"MEMPOOL_CONFIRMED_CHAIN_EVIDENCE", status.Height, 1, false}, e
	}

	transaction := evidence.Transaction
	if !transaction.Valid() || transaction.ID() != txid {
		return result, walletError(sdk.INVALID_TRANSACTION)
	}
	inputs, outputs := transaction.Inputs(), transaction.Outputs()
	if len(inputs) == 0 || inputs[0].Coinbase() {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	events := make([]syncEvent, 0, s.policy.EventsPerStep)
	for len(events) < s.policy.EventsPerStep && phase != "done" {
		event := syncEvent{height: -1, txid: txid}
		switch phase {
		case "inputs":
			if index > int64(len(inputs)) {
				return result, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if index == int64(len(inputs)) {
				phase = "outputs"
				index = 0
				continue
			}
			event.kind = "spend"
			event.point = inputs[index].Outpoint()
			index++
		case "outputs":
			if index > int64(len(outputs)) {
				return result, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if index == int64(len(outputs)) {
				phase = "done"
				index = 0
				continue
			}
			output := outputs[index]
			script := output.Script()
			event.kind = "noop"
			if len(script) == 34 && (script[0] == 0x52 || script[0] == 0x53) && script[1] == 32 {
				event.kind = "receive"
				event.output = output
			}
			index++
		default:
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		events = append(events, event)
	}
	if e = s.anchored(ctx, status); e != nil {
		return result, e
	}
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := syncRevision(tx, revision); e != nil {
			return e
		}
		for _, event := range events {
			found, e := s.applyEvent(tx, event)
			if e != nil {
				return e
			}
			owned = owned || found
		}
		if phase == "done" {
			if owned {
				if e := s.recordHistory(tx, txid, OutputUnconfirmed, nil, nil); e != nil {
					return e
				}
				if _, e := tx.Exec("INSERT INTO wallet_mempool_membership VALUES(?,?) ON CONFLICT(txid) DO UPDATE SET last_batch=excluded.last_batch", txidText, batchID); e != nil {
					return e
				}
			}
			if _, e := tx.Exec("UPDATE wallet_mempool_items SET processed=1 WHERE sequence=?", sequence); e != nil {
				return e
			}
		}
		end := map[string]any{"queue_sequence": sequence, "txid": txidText, "phase": phase, "item": index, "owned": owned}
		if e := saveInternalCheckpoint(tx, "__sdk6_mempool_transaction", end, phase == "done"); e != nil {
			return e
		}
		_, e := tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
		return e
	})
	result.State = "MEMPOOL_SCANNING"
	result.Events = len(events)
	return result, e
}
func (s *Synchronizer) finalizeSnapshot(tx *sqlite.Tx, c chainCursor, status ProviderStatus, batch int64) (SyncProgress, error) {
	progress := SyncProgress{Height: status.Height}
	reorg, e := internalCheckpoint(tx, "__sdk6_reorg")
	if e != nil {
		return progress, e
	}
	if reorg != nil && reorg["done"] != true {
		progress.State = "RECONCILIATION_REQUIRED"
		return progress, nil
	}
	stale, e := dbOne(tx, "SELECT h.txid FROM wallet_history h LEFT JOIN wallet_mempool_membership m ON m.txid=h.txid WHERE h.state='UNCONFIRMED' AND (m.last_batch IS NULL OR m.last_batch<?) ORDER BY h.sequence LIMIT 1", batch)
	if e != nil {
		return progress, e
	}
	if stale != nil {
		if e = saveInternalCheckpoint(tx, "__sdk6_mempool_stale", map[string]any{"batch": batch, "txid": stale[0], "phase": "created", "after": 0, "done": false}, false); e != nil {
			return progress, e
		}
		_, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
		progress.State = "RECONCILING_STALE_MEMPOOL"
		return progress, e
	}
	dirty, e := tx.Query("SELECT address_sequence FROM wallet_address_scan WHERE scan_required=1 AND address_sequence<=? ORDER BY address_sequence LIMIT ?", s.policy.EventsPerStep, c.addresses, s.policy.EventsPerStep)
	if e != nil {
		return progress, e
	}
	if len(dirty.Rows) > 0 {
		for _, row := range dirty.Rows {
			if _, e = tx.Exec("UPDATE wallet_address_scan SET scan_required=0 WHERE address_sequence=?", row[0]); e != nil {
				return progress, e
			}
		}
		_, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
		progress.State = "FINALIZING_ADDRESSES"
		progress.Events = len(dirty.Rows)
		return progress, e
	}
	newer, e := dbOne(tx, "SELECT sequence FROM wallet_addresses WHERE sequence>? ORDER BY sequence LIMIT 1", c.addresses)
	if e != nil {
		return progress, e
	}
	if newer != nil {
		maximum, e := dbOne(tx, "SELECT max(sequence) FROM wallet_addresses")
		if e != nil {
			return progress, e
		}
		earliest, e := dbOne(tx, "SELECT from_height,anchor_hash FROM wallet_address_scan WHERE scan_required=1 ORDER BY from_height,address_sequence LIMIT 1")
		if e != nil {
			return progress, e
		}
		if len(earliest) != 2 {
			return progress, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		start, e := rowNumber(earliest, 0)
		if e != nil {
			return progress, e
		}
		if start < 1 {
			start = 1
		}
		if earliest[0].(int64) > 0 {
			anchor, e := dbOne(tx, "SELECT 1 FROM wallet_chain_anchors WHERE block_hash=? AND height=? AND active=1", earliest[1], earliest[0])
			if e != nil {
				return progress, e
			}
			if anchor == nil {
				start = 1
			}
		}
		previous := s.database.state.identity.Network().GenesisHash()
		if start > 1 {
			row, e := dbOne(tx, "SELECT block_hash FROM wallet_chain_anchors WHERE active=1 AND height=?", start-1)
			if e != nil {
				return progress, e
			}
			if row == nil {
				start = 1
			} else {
				var ok bool
				previous, ok = row[0].(string)
				if !ok {
					return progress, walletError(sdk.INVALID_RECOVERY_RECORD)
				}
			}
		}
		if start < status.AvailableFromHeight {
			return progress, walletError(sdk.RECOVERY_HISTORY_UNAVAILABLE)
		}
		high, e := rowNumber(maximum, 0)
		if e != nil {
			return progress, e
		}
		next := chainCursor{height: start, phase: "inputs", addresses: high}
		if e = saveInternalCheckpoint(tx, chainCheckpoint, next.record(), false); e != nil {
			return progress, e
		}
		_, e = tx.Exec("UPDATE wallet_sync SET state='SCANNING',height=?,block_hash=?,revision=revision+1 WHERE singleton=1", start-1, previous)
		return SyncProgress{"NEW_ADDRESS_RESCAN", start - 1, 0, false}, e
	}
	unknown, e := dbOne(tx, "SELECT 1 FROM wallet_outputs WHERE state='UNKNOWN' LIMIT 1")
	if e != nil {
		return progress, e
	}
	if unknown != nil {
		_, e = tx.Exec("UPDATE wallet_sync SET state='RECONCILIATION' WHERE singleton=1")
		progress.State = "RECONCILIATION_REQUIRED"
		return progress, e
	}
	local, e := dbOne(tx, "SELECT height,block_hash FROM wallet_sync WHERE singleton=1")
	if e != nil {
		return progress, e
	}
	if len(local) != 2 || local[0] != status.Height || local[1] != status.BlockHash.String() {
		return progress, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	if c.height != status.Height+1 || c.phase != "inputs" || c.item != 0 || c.transaction != 0 || c.hash != nil || c.owned {
		return progress, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if _, e = tx.Exec("UPDATE wallet_sync SET state='READY',revision=revision+1 WHERE singleton=1"); e != nil {
		return progress, e
	}
	if e = saveInternalCheckpoint(tx, chainCheckpoint, c.record(), true); e != nil {
		return progress, e
	}
	old, e := tx.Query("SELECT sequence FROM wallet_mempool_items WHERE batch_sequence<? AND processed=1 ORDER BY batch_sequence,processed,sequence LIMIT ?", s.policy.EventsPerStep, batch, s.policy.EventsPerStep)
	if e != nil {
		return progress, e
	}
	for _, row := range old.Rows {
		if _, e = tx.Exec("DELETE FROM wallet_mempool_items WHERE sequence=?", row[0]); e != nil {
			return progress, e
		}
	}
	return SyncProgress{"READY", status.Height, len(old.Rows), true}, nil
}
func (s *Synchronizer) restoredInput(ctx context.Context, old OutputObservation, script []byte, status ProviderStatus) (OutputObservation, error) {
	observed, e := s.provider.Unspent(ctx, old.point)
	if e != nil {
		return OutputObservation{}, e
	}
	if observed.BestBlockHash != status.BlockHash {
		return OutputObservation{}, walletError(sdk.REORGANIZATION_DETECTED)
	}
	if observed.State == blockchain.Unspent {
		if observed.Amount == nil || *observed.Amount != old.amount || observed.Script == nil || !bytes.Equal(observed.Script.Raw(), script) || observed.Coinbase == nil || *observed.Coinbase != old.coinbase || observed.Confirmations == nil || *observed.Confirmations < 0 || *observed.Confirmations > status.Height+1 {
			return OutputObservation{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if *observed.Confirmations > 0 {
			height := status.Height - *observed.Confirmations + 1
			hash, e := s.provider.BlockHash(ctx, height)
			if e != nil {
				return OutputObservation{}, e
			}
			return NewOutputObservation(old.point, old.amount, old.address, OutputConfirmed, &height, &hash, old.coinbase, nil)
		}
		return NewOutputObservation(old.point, old.amount, old.address, OutputUnconfirmed, nil, nil, old.coinbase, nil)
	}
	return NewOutputObservation(old.point, old.amount, old.address, OutputUnknown, old.height, old.block, old.coinbase, old.spending)
}
func (s *Synchronizer) holdTransactionOperations(tx *sqlite.Tx, txid id.TransactionID) error {
	rows, e := tx.Query("SELECT o.sequence FROM wallet_operations o JOIN wallet_signed_evidence e ON e.operation_sequence=o.sequence WHERE e.txid=? AND o.state NOT IN ('CANCELLED','RECONCILIATION') LIMIT ?", s.policy.EventsPerStep, txid.String(), s.policy.EventsPerStep+1)
	if e != nil {
		return e
	}
	if rows.More {
		return walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	for _, row := range rows.Rows {
		if _, e = tx.Exec("UPDATE wallet_operations SET state='RECONCILIATION',version=version+1 WHERE sequence=?", row[0]); e != nil {
			return e
		}
		if e = walletAudit(tx, "SUBMISSION_RECONCILIATION_REQUIRED", map[string]any{"txid": txid.String()}, row[0]); e != nil {
			return e
		}
	}
	return nil
}

type outputUpdate struct {
	old         StoredOutput
	observation OutputObservation
}

func (s *Synchronizer) outputUpdates(ctx context.Context, txid id.TransactionID, after int64, created bool, status ProviderStatus, reorg bool) ([]StoredOutput, []outputUpdate, HistoryRecord, error) {
	var rows []StoredOutput
	var scripts [][]byte
	var history HistoryRecord
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+historyColumns+" FROM wallet_history WHERE txid=?", txid.String())
		if e != nil {
			return e
		}
		history, e = historyRecord(row)
		if e != nil {
			return e
		}
		column := "spending_txid"
		if created {
			column = "txid"
		}
		page, e := tx.Query("SELECT "+outputColumns+" FROM wallet_outputs WHERE "+column+"=? AND sequence>? ORDER BY sequence LIMIT ?", s.policy.EventsPerStep, txid.String(), after, s.policy.EventsPerStep)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			v, e := storedOutput(row)
			if e != nil {
				return e
			}
			address, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE sequence=?", v.Observation.address)
			if e != nil {
				return e
			}
			if len(address) != 1 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			script, ok := address[0].([]byte)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			rows = append(rows, v)
			scripts = append(scripts, script)
		}
		return nil
	})
	if e != nil {
		return nil, nil, history, e
	}
	var updates []outputUpdate
	if !reorg && history.Observation.State != OutputUnconfirmed {
		return rows, updates, history, nil
	}
	for i, row := range rows {
		old := row.Observation
		var value OutputObservation
		var e error
		if created {
			if !reorg && old.state != OutputUnconfirmed && old.state != OutputUnknown && old.state != OutputSpent {
				continue
			}
			state := OutputUnknown
			if reorg && old.coinbase {
				state = OutputConflicted
			}
			value, e = NewOutputObservation(old.point, old.amount, old.address, state, old.height, old.block, old.coinbase, old.spending)
		} else {
			value, e = s.restoredInput(ctx, old, scripts[i], status)
		}
		if e != nil {
			return nil, nil, history, e
		}
		updates = append(updates, outputUpdate{row, value})
	}
	return rows, updates, history, nil
}
func (s *Synchronizer) staleMempoolStep(ctx context.Context, revision int64, status ProviderStatus, c map[string]any) (SyncProgress, error) {
	progress := SyncProgress{"RECONCILING_STALE_MEMPOOL", status.Height, 0, false}
	phase, e := cursorString(c, "phase")
	if e != nil {
		return progress, e
	}
	if phase != "created" && phase != "inputs" {
		return progress, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	text, e := cursorString(c, "txid")
	if e != nil {
		return progress, e
	}
	txid, e := id.ParseTransactionID(text)
	if e != nil {
		return progress, e
	}
	after, e := cursorNumber(c, "after")
	if e != nil {
		return progress, e
	}
	rows, updates, history, e := s.outputUpdates(ctx, txid, after, phase == "created", status, false)
	if e != nil {
		return progress, e
	}
	if e = s.anchored(ctx, status); e != nil {
		return progress, e
	}
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := syncRevision(tx, revision); e != nil {
			return e
		}
		current, e := dbOne(tx, "SELECT "+historyColumns+" FROM wallet_history WHERE txid=?", text)
		if e != nil {
			return e
		}
		h, e := historyRecord(current)
		if e != nil {
			return e
		}
		if h.Version != history.Version {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if history.Observation.State != OutputUnconfirmed {
			c["done"] = true
		} else {
			for _, u := range updates {
				if _, e = s.store.observeOutput(tx, u.observation, &u.old.Version); e != nil {
					return e
				}
			}
			if len(rows) > 0 {
				c["after"] = rows[len(rows)-1].Sequence
			} else if phase == "created" {
				c["phase"] = "inputs"
				c["after"] = 0
			} else {
				if _, e = s.store.observeTransaction(tx, TransactionObservation{TransactionID: txid, State: OutputUnknown, Fee: history.Observation.Fee}, &history.Version); e != nil {
					return e
				}
				c["done"] = true
				if e = s.holdTransactionOperations(tx, txid); e != nil {
					return e
				}
			}
		}
		if e = saveInternalCheckpoint(tx, "__sdk6_mempool_stale", c, c["done"] == true); e != nil {
			return e
		}
		_, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1")
		return e
	})
	progress.Events = len(rows)
	return progress, e
}
