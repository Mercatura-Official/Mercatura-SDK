// SPDX-License-Identifier: MIT
package wallet

import (
	"context"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

func cursorHash(v map[string]any, key string) (id.BlockHash, error) {
	s, e := cursorString(v, key)
	if e != nil {
		return id.BlockHash{}, e
	}
	h, e := id.ParseBlockHash(s)
	if e != nil {
		return id.BlockHash{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return h, nil
}

// reorgStep rolls back public observations in bounded durable phases. Financial
// identities, original bytes, reservations and submission journals are retained.
func (s *Synchronizer) reorgStep(ctx context.Context, revision int64, status ProviderStatus, c map[string]any) (SyncProgress, error) {
	progress := SyncProgress{"REORGANIZATION_RECOVERY", status.Height, 0, false}
	phase, e := cursorString(c, "phase")
	if e != nil {
		return progress, e
	}
	if !map[string]bool{"FIND_ANCESTOR": true, "HISTORY": true, "OUTPUTS": true, "INPUTS": true, "ANCHORS": true, "MATURITY": true, "BIRTHS": true, "RESCAN": true}[phase] {
		return progress, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if done, ok := c["done"]; ok {
		if _, ok := done.(bool); !ok {
			return progress, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	for _, key := range []string{"old_height", "new_height", "candidate_height", "ancestor_height", "after"} {
		if _, ok := c[key]; ok {
			if _, e = cursorNumber(c, key); e != nil {
				return progress, e
			}
		}
	}
	for _, key := range []string{"old_hash", "new_hash", "candidate_hash", "ancestor_hash"} {
		if _, ok := c[key]; ok {
			if _, e = cursorHash(c, key); e != nil {
				return progress, e
			}
		}
	}
	oldHeight, e := cursorNumber(c, "old_height")
	if e != nil {
		return progress, e
	}
	var rows [][]any
	var updates []outputUpdate
	var history HistoryRecord
	var txid id.TransactionID
	switch phase {
	case "FIND_ANCESTOR":
		height := oldHeight
		hash, e := cursorHash(c, "old_hash")
		if e != nil {
			return progress, e
		}
		if _, ok := c["candidate_height"]; ok {
			height, e = cursorNumber(c, "candidate_height")
			if e != nil {
				return progress, e
			}
			hash, e = cursorHash(c, "candidate_hash")
			if e != nil {
				return progress, e
			}
		}
		for progress.Events < s.policy.EventsPerStep {
			var anchor []any
			e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
				var e error
				anchor, e = dbOne(tx, "SELECT height,previous_hash FROM wallet_chain_anchors WHERE block_hash=?", hash.String())
				return e
			})
			if e != nil {
				return progress, e
			}
			if len(anchor) != 2 || anchor[0] != height {
				return progress, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			progress.Events++
			if height <= status.Height {
				active, e := s.provider.BlockHash(ctx, height)
				if e != nil {
					return progress, e
				}
				if active == hash {
					c["phase"] = "HISTORY"
					c["ancestor_height"] = height
					c["ancestor_hash"] = hash.String()
					c["after"] = 0
					break
				}
			}
			if height == 0 || anchor[1] == nil {
				return progress, walletError(sdk.REORGANIZATION_DETECTED)
			}
			str, ok := anchor[1].(string)
			if !ok {
				return progress, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			previous, e := id.ParseBlockHash(str)
			if e != nil {
				return progress, e
			}
			height--
			hash = previous
		}
		c["candidate_height"] = height
		c["candidate_hash"] = hash.String()
	case "HISTORY":
		ancestor, e := cursorNumber(c, "ancestor_height")
		if e != nil {
			return progress, e
		}
		var row []any
		e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			var e error
			row, e = dbOne(tx, "SELECT txid FROM wallet_history WHERE height>? ORDER BY height DESC,sequence DESC LIMIT 1", ancestor)
			return e
		})
		if e != nil {
			return progress, e
		}
		if row == nil {
			c["phase"] = "ANCHORS"
			c["after"] = 0
		} else {
			c["phase"] = "OUTPUTS"
			c["txid"] = row[0]
			c["after"] = 0
		}
	case "OUTPUTS", "INPUTS":
		text, e := cursorString(c, "txid")
		if e != nil {
			return progress, e
		}
		txid, e = id.ParseTransactionID(text)
		if e != nil {
			return progress, e
		}
		after, e := cursorNumber(c, "after")
		if e != nil {
			return progress, e
		}
		outputs, u, h, e := s.outputUpdates(ctx, txid, after, phase == "OUTPUTS", status, true)
		if e != nil {
			return progress, e
		}
		updates = u
		history = h
		rows = make([][]any, len(outputs))
		for i, v := range outputs {
			rows[i] = []any{v.Sequence}
		}
		progress.Events = len(rows)
		if len(rows) > 0 {
			c["after"] = outputs[len(outputs)-1].Sequence
		} else if phase == "OUTPUTS" {
			c["phase"] = "INPUTS"
			c["after"] = 0
		} else {
			c["phase"] = "HISTORY"
			c["after"] = 0
		}
	case "ANCHORS":
		ancestor, e := cursorNumber(c, "ancestor_height")
		if e != nil {
			return progress, e
		}
		e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			page, e := tx.Query("SELECT sequence FROM wallet_chain_anchors WHERE active=1 AND height>? ORDER BY height DESC LIMIT ?", s.policy.EventsPerStep, ancestor, s.policy.EventsPerStep)
			rows = page.Rows
			return e
		})
		if e != nil {
			return progress, e
		}
		progress.Events = len(rows)
		if len(rows) == 0 {
			c["phase"] = "MATURITY"
			c["after"] = 0
		}
	case "MATURITY":
		ancestor, e := cursorNumber(c, "ancestor_height")
		if e != nil {
			return progress, e
		}
		after, e := cursorNumber(c, "after")
		if e != nil {
			return progress, e
		}
		maturity := int64(-1)
		if _, ok := c["maturity_height"]; ok {
			maturity, e = cursorNumber(c, "maturity_height")
			if e != nil {
				return progress, e
			}
		}
		low := ancestor - 100
		if low < -1 {
			low = -1
		}
		e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			page, e := tx.Query("SELECT sequence,height FROM wallet_outputs WHERE coinbase=1 AND height>? AND height<=? AND (height,sequence)>(?,?) ORDER BY height,sequence LIMIT ?", s.policy.EventsPerStep, low, oldHeight-100, maturity, after, s.policy.EventsPerStep)
			rows = page.Rows
			return e
		})
		if e != nil {
			return progress, e
		}
		progress.Events = len(rows)
		if len(rows) > 0 {
			last := rows[len(rows)-1]
			c["maturity_height"] = last[1]
			c["after"] = last[0]
		} else {
			c["phase"] = "BIRTHS"
		}
	case "BIRTHS":
		ancestor, e := cursorNumber(c, "ancestor_height")
		if e != nil {
			return progress, e
		}
		e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			page, e := tx.Query("SELECT address_sequence FROM wallet_address_scan WHERE scan_required=1 AND from_height>? ORDER BY from_height,address_sequence LIMIT ?", s.policy.EventsPerStep, ancestor, s.policy.EventsPerStep)
			rows = page.Rows
			return e
		})
		if e != nil {
			return progress, e
		}
		progress.Events = len(rows)
		if len(rows) == 0 {
			c["phase"] = "RESCAN"
		}
	case "RESCAN":
	}
	if e = s.anchored(ctx, status); e != nil {
		return progress, e
	}
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := syncRevision(tx, revision); e != nil {
			return e
		}
		switch phase {
		case "OUTPUTS", "INPUTS":
			row, e := dbOne(tx, "SELECT "+historyColumns+" FROM wallet_history WHERE txid=?", txid.String())
			if e != nil {
				return e
			}
			current, e := historyRecord(row)
			if e != nil {
				return e
			}
			if current.Version != history.Version {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			for _, u := range updates {
				if _, e = s.store.observeOutput(tx, u.observation, &u.old.Version); e != nil {
					return e
				}
			}
			if len(rows) == 0 && phase == "INPUTS" {
				coinbase, e := dbOne(tx, "SELECT 1 FROM wallet_outputs WHERE txid=? AND coinbase=1 LIMIT 1", txid.String())
				if e != nil {
					return e
				}
				state := OutputUnknown
				if coinbase != nil {
					state = OutputConflicted
				}
				if _, e = s.store.observeTransaction(tx, TransactionObservation{TransactionID: txid, State: state, Fee: history.Observation.Fee}, &history.Version); e != nil {
					return e
				}
				if e = s.holdTransactionOperations(tx, txid); e != nil {
					return e
				}
			}
		case "ANCHORS":
			for _, row := range rows {
				if _, e := tx.Exec("UPDATE wallet_chain_anchors SET active=0 WHERE sequence=?", row[0]); e != nil {
					return e
				}
			}
			if len(rows) == 0 {
				ancestor, e := cursorNumber(c, "ancestor_height")
				if e != nil {
					return e
				}
				hash, e := cursorHash(c, "ancestor_hash")
				if e != nil {
					return e
				}
				if _, e = tx.Exec("UPDATE wallet_sync SET height=?,block_hash=? WHERE singleton=1", ancestor, hash.String()); e != nil {
					return e
				}
			}
		case "MATURITY":
			for _, row := range rows {
				sequence, e := rowNumber(row, 0)
				if e != nil {
					return e
				}
				if e = refreshOutputBucket(tx, sequence); e != nil {
					return e
				}
			}
		case "BIRTHS":
			for _, row := range rows {
				if _, e := tx.Exec("UPDATE wallet_address_scan SET from_height=0,anchor_hash=NULL WHERE address_sequence=?", row[0]); e != nil {
					return e
				}
			}
		}
		if c["phase"] == "RESCAN" {
			maximum, e := dbOne(tx, "SELECT coalesce(max(sequence),0) FROM wallet_addresses")
			if e != nil {
				return e
			}
			high, e := rowNumber(maximum, 0)
			if e != nil {
				return e
			}
			earliest, e := dbOne(tx, "SELECT from_height FROM wallet_address_scan WHERE scan_required=1 ORDER BY from_height,address_sequence LIMIT 1")
			if e != nil {
				return e
			}
			ancestor, e := cursorNumber(c, "ancestor_height")
			if e != nil {
				return e
			}
			start := ancestor + 1
			if earliest != nil {
				n, e := rowNumber(earliest, 0)
				if e != nil {
					return e
				}
				if n < start {
					start = n
				}
				if start < 1 {
					start = 1
				}
			}
			previous, e := dbOne(tx, "SELECT block_hash FROM wallet_chain_anchors WHERE active=1 AND height=?", start-1)
			if e != nil {
				return e
			}
			if len(previous) != 1 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if start < status.AvailableFromHeight {
				return walletError(sdk.RECOVERY_HISTORY_UNAVAILABLE)
			}
			forward := chainCursor{height: start, phase: "inputs", addresses: high}
			if _, e = tx.Exec("UPDATE wallet_sync SET state='SCANNING',height=?,block_hash=? WHERE singleton=1", start-1, previous[0]); e != nil {
				return e
			}
			if e = saveInternalCheckpoint(tx, chainCheckpoint, forward.record(), false); e != nil {
				return e
			}
			c["done"] = true
		}
		if e := saveInternalCheckpoint(tx, "__sdk6_reorg", c, c["done"] == true); e != nil {
			return e
		}
		if _, e := tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		row, e := dbOne(tx, "SELECT height FROM wallet_sync")
		if e != nil {
			return e
		}
		progress.Height, e = rowNumber(row, 0)
		return e
	})
	return progress, e
}
