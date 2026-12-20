// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// TransactionObservation preserves orphaned or unavailable history. Fee nil means
// unavailable, not zero. Height and block must either both be supplied or absent.
type TransactionObservation struct {
	TransactionID id.TransactionID
	State         OutputState
	Height        *int64
	BlockHash     *id.BlockHash
	Fee           *amounts.Amount
}

func (v TransactionObservation) validate() error {
	if !validOutputState(v.State) || v.State == OutputSpent || v.Height == nil && (v.BlockHash != nil || v.State == OutputConfirmed) || v.Height != nil && (*v.Height < 0 || v.BlockHash == nil) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return nil
}

type HistoryRecord struct {
	Sequence    int64
	Observation TransactionObservation
	Version     int64
}

const historyColumns = "sequence,txid,state,height,block_hash,fee,version"

func historyRecord(row []any) (HistoryRecord, error) {
	bad := func() (HistoryRecord, error) { return HistoryRecord{}, walletError(sdk.INVALID_RECOVERY_RECORD) }
	if len(row) != 7 {
		return bad()
	}
	seq, a := row[0].(int64)
	txid, b := row[1].(string)
	state, c := row[2].(string)
	version, d := row[6].(int64)
	if !a || !b || !c || !d || seq < 1 || version < 0 {
		return bad()
	}
	tx, e := id.ParseTransactionID(txid)
	if e != nil {
		return bad()
	}
	v := TransactionObservation{TransactionID: tx, State: OutputState(state)}
	if row[3] != nil {
		n, ok := row[3].(int64)
		if !ok {
			return bad()
		}
		v.Height = &n
	}
	if row[4] != nil {
		s, ok := row[4].(string)
		if !ok {
			return bad()
		}
		h, e := id.ParseBlockHash(s)
		if e != nil {
			return bad()
		}
		v.BlockHash = &h
	}
	if row[5] != nil {
		n, ok := row[5].(int64)
		if !ok {
			return bad()
		}
		a, e := amounts.New(n)
		if e != nil {
			return bad()
		}
		v.Fee = &a
	}
	if e := v.validate(); e != nil {
		return bad()
	}
	return HistoryRecord{seq, v, version}, nil
}
func (s *StateStore) ObserveTransaction(ctx context.Context, v TransactionObservation, expected *int64) (HistoryRecord, error) {
	if e := s.check(); e != nil {
		return HistoryRecord{}, e
	}
	if e := v.validate(); e != nil {
		return HistoryRecord{}, e
	}
	if expected != nil && (*expected < 0 || *expected == math.MaxInt64) {
		return HistoryRecord{}, walletError(sdk.INVALID_PARAMETER)
	}
	var result HistoryRecord
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error { var e error; result, e = s.observeTransaction(tx, v, expected); return e })
	return result, e
}
func (s *StateStore) observeTransaction(tx *sqlite.Tx, v TransactionObservation, expected *int64) (HistoryRecord, error) {
	row, e := dbOne(tx, "SELECT "+historyColumns+" FROM wallet_history WHERE txid=?", v.TransactionID.String())
	if e != nil {
		return HistoryRecord{}, e
	}
	var fee any
	if v.Fee != nil {
		fee = v.Fee.Units()
	}
	if row != nil {
		old, e := historyRecord(row)
		if e != nil {
			return old, e
		}
		o := old.Observation
		if o.State == v.State && equalOptional(o.Height, v.Height) && equalOptional(o.BlockHash, v.BlockHash) && equalOptional(o.Fee, v.Fee) {
			return old, nil
		}
		if expected == nil || old.Version != *expected {
			return HistoryRecord{}, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		_, e = tx.Exec("UPDATE wallet_history SET state=?,height=?,block_hash=?,fee=?,version=version+1 WHERE sequence=?", string(v.State), nullableHeight(v.Height), nullableBlock(v.BlockHash), fee, old.Sequence)
		if e != nil {
			return HistoryRecord{}, e
		}
	} else {
		if expected != nil {
			return HistoryRecord{}, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if _, e = tx.Exec("INSERT INTO wallet_history(txid,state,height,block_hash,fee,version) VALUES(?,?,?,?,?,0)", v.TransactionID.String(), string(v.State), nullableHeight(v.Height), nullableBlock(v.BlockHash), fee); e != nil {
			return HistoryRecord{}, e
		}
	}
	if _, e = tx.Exec("UPDATE wallet_sync SET state=CASE WHEN state='READY' THEN 'SCANNING' ELSE state END,revision=revision+1 WHERE singleton=1"); e != nil {
		return HistoryRecord{}, e
	}
	row, e = dbOne(tx, "SELECT "+historyColumns+" FROM wallet_history WHERE txid=?", v.TransactionID.String())
	if e != nil {
		return HistoryRecord{}, e
	}
	result, e := historyRecord(row)
	if e != nil {
		return result, e
	}
	e = walletAudit(tx, "TRANSACTION_OBSERVED", map[string]any{"txid": v.TransactionID.String(), "state": string(v.State), "height": nullableHeight(v.Height), "block_hash": nullableBlock(v.BlockHash), "fee": fee, "version": result.Version}, nil)
	return result, e
}
func (s *StateStore) HistoryPage(ctx context.Context, after int64, limit int) ([]HistoryRecord, error) {
	if e := s.check(); e != nil {
		return nil, e
	}
	limit, e := s.database.page(after, limit)
	if e != nil {
		return nil, e
	}
	var result []HistoryRecord
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT "+historyColumns+" FROM wallet_history WHERE sequence>? ORDER BY sequence LIMIT ?", limit, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			v, e := historyRecord(row)
			if e != nil {
				return e
			}
			result = append(result, v)
		}
		return nil
	})
	return result, e
}

// SignedEvidence is immutable original transaction evidence. Raw returns a copy.
// Reading evidence does not authorize a broadcast or replacement transaction.
type SignedEvidence struct {
	txid   id.TransactionID
	raw    []byte
	digest string
}

func (s SignedEvidence) TransactionID() id.TransactionID { return s.txid }
func (s SignedEvidence) Raw() []byte                     { return append([]byte(nil), s.raw...) }
func (s SignedEvidence) SHA256() string                  { return s.digest }
func (s *StateStore) SignedEvidence(ctx context.Context, operation string) (SignedEvidence, bool, error) {
	var result SignedEvidence
	found := false
	if e := s.check(); e != nil {
		return result, false, e
	}
	if !operationPattern.MatchString(operation) {
		return result, false, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT e.txid,CASE WHEN typeof(e.raw)='blob' AND length(e.raw) BETWEEN 1 AND 8388608 THEN e.raw ELSE NULL END,e.sha256 FROM wallet_signed_evidence e JOIN wallet_operations o ON o.sequence=e.operation_sequence WHERE o.operation=?", operation)
		if e != nil || row == nil {
			return e
		}
		txid, a := row[0].(string)
		raw, b := row[1].([]byte)
		digest, c := row[2].(string)
		if !a || !b || !c {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		sha := sha256.Sum256(raw)
		if hex.EncodeToString(sha[:]) != digest {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		transaction, e := wire.Decode(raw, wire.Limits{})
		if e != nil || transaction.ID().String() != txid {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		result = SignedEvidence{transaction.ID(), append([]byte(nil), raw...), digest}
		found = true
		return nil
	})
	return result, found, e
}
