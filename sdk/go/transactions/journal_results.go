// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// Go journal schema4 retains the exact accepted schema3 objects and adds immutable
// completed signing artifacts. Historical records and identities never change.
var journalObjects = append(append([]string{}, journalSchema...),
	"CREATE TABLE operation_results (id TEXT PRIMARY KEY REFERENCES operations(id), evidence TEXT NOT NULL, digest TEXT NOT NULL)",
	"CREATE TRIGGER journal_keep_results BEFORE DELETE ON operation_results BEGIN SELECT RAISE(ABORT,'retained signing evidence'); END",
	"CREATE TRIGGER journal_immutable_results BEFORE UPDATE ON operation_results BEGIN SELECT RAISE(ABORT,'immutable signing evidence'); END",
)

func (j *Journal) saveResultHeld(ctx context.Context, id, method string, value any) error {
	evidence := map[string]any{"method": method}
	o, ok := value.(map[string]any)
	if !ok {
		if text, valid := value.(string); valid && (method == "getnewaddress" || method == "getnewmercaweaveaddress") {
			o = map[string]any{"address": text}
		} else {
			return nil
		}
	}
	for _, key := range []string{"hex", "psbt", "address"} {
		if text, ok := o[key].(string); ok {
			if len(text) > 16<<20 {
				return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			evidence[key] = text
		}
	}
	if len(evidence) == 1 {
		return nil
	}
	if complete, ok := o["complete"].(bool); ok {
		evidence["complete"] = complete
	}
	payload, e := canonicalRecord(evidence)
	if e != nil {
		return e
	}
	digest := sha256.Sum256([]byte(payload))
	_, e = j.db.Transaction(ctx, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT state FROM operations WHERE id=?", 1, id)
		if e != nil {
			return e
		}
		if len(page.Rows) != 1 || page.Rows[0][0] != "PREPARED" {
			return failure.New(sdk.DUPLICATE_OPERATION)
		}
		_, e = tx.Exec("INSERT INTO operation_results VALUES (?,?,?)", id, payload, hex.EncodeToString(digest[:]))
		return e
	})
	return e
}

// ResultEvidence explicitly exports a copy of original completed signing or PSBT
// bytes. It remains available after cancellation, Close/reopen or reconciliation.
// Presence establishes recorded evidence, never transaction acceptance or finality.
func (j *Journal) ResultEvidence(ctx context.Context, id string) (map[string]any, error) {
	release, e := j.retain()
	if e != nil {
		return nil, e
	}
	defer release()
	page, e := j.db.Query(ctx, "SELECT evidence,digest FROM operation_results WHERE id=?", 1, id)
	if e != nil {
		return nil, e
	}
	if len(page.Rows) == 0 {
		return nil, nil
	}
	text, ok := page.Rows[0][0].(string)
	if !ok {
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	digest := sha256.Sum256([]byte(text))
	if page.Rows[0][1] != hex.EncodeToString(digest[:]) {
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	value, e := (rpc.Codec{}).Decode([]byte(text))
	if e != nil {
		return nil, e
	}
	return rpc.Object(value)
}
