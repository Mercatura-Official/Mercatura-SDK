// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"math/big"
	"regexp"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// OutputState is an observation, never independent spending authority.
type OutputState string

const (
	OutputUnconfirmed OutputState = "UNCONFIRMED"
	OutputConfirmed   OutputState = "CONFIRMED"
	OutputSpent       OutputState = "SPENT"
	OutputConflicted  OutputState = "CONFLICTED"
	OutputUnknown     OutputState = "UNKNOWN"
)

func validOutputState(s OutputState) bool {
	return s == OutputUnconfirmed || s == OutputConfirmed || s == OutputSpent || s == OutputConflicted || s == OutputUnknown
}

// OutputObservation is immutable. Optional height, block and spending identifiers
// are copied. A zero observation is invalid.
type OutputObservation struct {
	point    id.Outpoint
	amount   amounts.Amount
	address  int64
	state    OutputState
	height   *int64
	block    *id.BlockHash
	coinbase bool
	spending *id.TransactionID
}

func NewOutputObservation(point id.Outpoint, amount amounts.Amount, address int64, state OutputState, height *int64, block *id.BlockHash, coinbase bool, spending *id.TransactionID) (OutputObservation, error) {
	if address < 1 || !validOutputState(state) || height == nil && (block != nil || state == OutputConfirmed || coinbase) || height != nil && (*height < 0 || block == nil) || state == OutputSpent && spending == nil {
		return OutputObservation{}, walletError(sdk.INVALID_PARAMETER)
	}
	v := OutputObservation{point, amount, address, state, nil, nil, coinbase, nil}
	if height != nil {
		x := *height
		v.height = &x
	}
	if block != nil {
		x := *block
		v.block = &x
	}
	if spending != nil {
		x := *spending
		v.spending = &x
	}
	return v, nil
}
func (v OutputObservation) Outpoint() id.Outpoint  { return v.point }
func (v OutputObservation) Amount() amounts.Amount { return v.amount }
func (v OutputObservation) AddressSequence() int64 { return v.address }
func (v OutputObservation) State() OutputState     { return v.state }
func (v OutputObservation) Height() *int64 {
	if v.height == nil {
		return nil
	}
	x := *v.height
	return &x
}
func (v OutputObservation) BlockHash() *id.BlockHash {
	if v.block == nil {
		return nil
	}
	x := *v.block
	return &x
}
func (v OutputObservation) Coinbase() bool { return v.coinbase }
func (v OutputObservation) SpendingTransaction() *id.TransactionID {
	if v.spending == nil {
		return nil
	}
	x := *v.spending
	return &x
}
func equalOptional[T comparable](a, b *T) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}
func (v OutputObservation) equal(other OutputObservation) bool {
	return v.point == other.point && v.amount == other.amount && v.address == other.address && v.state == other.state && equalOptional(v.height, other.height) && equalOptional(v.block, other.block) && v.coinbase == other.coinbase && equalOptional(v.spending, other.spending)
}

type StoredOutput struct {
	Sequence    int64
	Observation OutputObservation
	Version     int64
}

const outputColumns = "sequence,txid,vout,amount,address_sequence,state,height,block_hash,coinbase,spending_txid,version"

func storedOutput(row []any) (StoredOutput, error) {
	bad := func() (StoredOutput, error) { return StoredOutput{}, walletError(sdk.INVALID_RECOVERY_RECORD) }
	if len(row) != 11 {
		return bad()
	}
	sequence, a := row[0].(int64)
	txid, b := row[1].(string)
	vout, c := row[2].(int64)
	units, d := row[3].(int64)
	address, e := row[4].(int64)
	state, f := row[5].(string)
	coinbase, g := row[8].(int64)
	version, h := row[10].(int64)
	if !a || !b || !c || !d || !e || !f || !g || !h || sequence < 1 || vout < 0 || vout > math.MaxUint32 || version < 0 || coinbase < 0 || coinbase > 1 {
		return bad()
	}
	tx, err := id.ParseTransactionID(txid)
	if err != nil {
		return bad()
	}
	amount, err := amounts.New(units)
	if err != nil {
		return bad()
	}
	var height *int64
	var block *id.BlockHash
	var spending *id.TransactionID
	if row[6] != nil {
		x, ok := row[6].(int64)
		if !ok {
			return bad()
		}
		height = &x
	}
	if row[7] != nil {
		s, ok := row[7].(string)
		if !ok {
			return bad()
		}
		x, e := id.ParseBlockHash(s)
		if e != nil {
			return bad()
		}
		block = &x
	}
	if row[9] != nil {
		s, ok := row[9].(string)
		if !ok {
			return bad()
		}
		x, e := id.ParseTransactionID(s)
		if e != nil {
			return bad()
		}
		spending = &x
	}
	observation, err := NewOutputObservation(id.Outpoint{Transaction: tx, Index: uint32(vout)}, amount, address, OutputState(state), height, block, coinbase == 1, spending)
	if err != nil {
		return bad()
	}
	return StoredOutput{sequence, observation, version}, nil
}

// StateStore borrows a Database. Its public mutation methods retain observations
// and immutable intent; none grants signing or submission authority.
type StateStore struct{ database *Database }

func NewStateStore(database *Database) (*StateStore, error) {
	if database == nil || database.Closed() {
		return nil, walletError(sdk.WALLET_NOT_LOADED)
	}
	return &StateStore{database}, nil
}
func (s *StateStore) check() error {
	if s == nil || s.database == nil {
		return walletError(sdk.INVALID_CONFIGURATION)
	}
	return nil
}
func walletAudit(tx *sqlite.Tx, kind string, data map[string]any, operation any) error {
	raw, e := walletJSON(data, 4096)
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO wallet_audit(operation_sequence,kind,data) VALUES(?,?,?)", operation, kind, raw)
	return e
}
func nullableHeight(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}
func nullableBlock(v *id.BlockHash) any {
	if v == nil {
		return nil
	}
	return v.String()
}
func nullableTransaction(v *id.TransactionID) any {
	if v == nil {
		return nil
	}
	return v.String()
}
func (s *StateStore) ObserveOutput(ctx context.Context, value OutputObservation, expectedVersion *int64) (StoredOutput, error) {
	var result StoredOutput
	if e := s.check(); e != nil {
		return result, e
	}
	if value.address < 1 || !validOutputState(value.state) || expectedVersion != nil && (*expectedVersion < 0 || *expectedVersion == math.MaxInt64) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		var e error
		result, e = s.observeOutput(tx, value, expectedVersion)
		return e
	})
	return result, e
}
func (s *StateStore) observeOutput(tx *sqlite.Tx, v OutputObservation, expected *int64) (StoredOutput, error) {
	row, e := dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE txid=? AND vout=?", v.point.Transaction.String(), v.point.Index)
	if e != nil {
		return StoredOutput{}, e
	}
	if row == nil {
		if expected != nil {
			return StoredOutput{}, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		_, e = tx.Exec("INSERT INTO wallet_outputs(txid,vout,amount,address_sequence,state,height,block_hash,coinbase,spending_txid,version) VALUES(?,?,?,?,?,?,?,?,?,0)", v.point.Transaction.String(), v.point.Index, v.amount.Units(), v.address, string(v.state), nullableHeight(v.height), nullableBlock(v.block), v.coinbase, nullableTransaction(v.spending))
	} else {
		old, err := storedOutput(row)
		if err != nil {
			return StoredOutput{}, err
		}
		o := old.Observation
		if o.point != v.point || o.amount != v.amount || o.address != v.address || o.coinbase != v.coinbase {
			return StoredOutput{}, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if o.equal(v) {
			return old, nil
		}
		if expected == nil || old.Version != *expected {
			return StoredOutput{}, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		_, e = tx.Exec("UPDATE wallet_outputs SET state=?,height=?,block_hash=?,spending_txid=?,version=version+1 WHERE sequence=? AND version=?", string(v.state), nullableHeight(v.height), nullableBlock(v.block), nullableTransaction(v.spending), old.Sequence, *expected)
	}
	if e != nil {
		return StoredOutput{}, e
	}
	row, e = dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE txid=? AND vout=?", v.point.Transaction.String(), v.point.Index)
	if e != nil {
		return StoredOutput{}, e
	}
	result, e := storedOutput(row)
	if e != nil {
		return result, e
	}
	if _, e = tx.Exec("UPDATE wallet_sync SET state=CASE WHEN state='READY' THEN 'SCANNING' ELSE state END,revision=revision+1 WHERE singleton=1"); e != nil {
		return result, e
	}
	if e = refreshOutputBucket(tx, result.Sequence); e != nil {
		return result, e
	}
	e = walletAudit(tx, "OUTPUT_OBSERVED", map[string]any{"txid": v.point.Transaction.String(), "vout": v.point.Index, "version": result.Version, "state": string(v.state), "height": nullableHeight(v.height), "block_hash": nullableBlock(v.block), "spending_txid": nullableTransaction(v.spending)}, nil)
	return result, e
}
func (s *StateStore) Output(ctx context.Context, point id.Outpoint) (StoredOutput, bool, error) {
	var result StoredOutput
	found := false
	if e := s.check(); e != nil {
		return result, false, e
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE txid=? AND vout=?", point.Transaction.String(), point.Index)
		if e != nil || row == nil {
			return e
		}
		result, e = storedOutput(row)
		found = e == nil
		return e
	})
	return result, found, e
}
func (s *StateStore) OutputPage(ctx context.Context, after int64, limit int, state OutputState) ([]StoredOutput, error) {
	if e := s.check(); e != nil {
		return nil, e
	}
	limit, e := s.database.page(after, limit)
	if e != nil {
		return nil, e
	}
	if state != "" && !validOutputState(state) {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	var result []StoredOutput
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		query := "SELECT " + outputColumns + " FROM wallet_outputs WHERE "
		args := []any{}
		if state != "" {
			query += "state=? AND "
			args = append(args, string(state))
		}
		query += "sequence>? ORDER BY sequence LIMIT ?"
		args = append(args, after, limit)
		page, e := tx.Query(query, limit, args...)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			v, e := storedOutput(row)
			if e != nil {
				return e
			}
			result = append(result, v)
		}
		return nil
	})
	return result, e
}

var balanceColumns = []string{"confirmed", "unconfirmed", "immature", "unknown", "conflicted", "reserved", "reserved_confirmed"}
var balanceDecimal = regexp.MustCompile(`^(0|[1-9][0-9]{0,63})$`)

func balanceTotals(tx *sqlite.Tx) ([]*big.Int, int64, error) {
	row, e := dbOne(tx, "SELECT confirmed,unconfirmed,immature,unknown,conflicted,reserved,reserved_confirmed,revision FROM wallet_balance_totals WHERE singleton=1")
	if e != nil {
		return nil, 0, e
	}
	if len(row) != 8 {
		return nil, 0, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	values := make([]*big.Int, 7)
	for i := range values {
		s, ok := row[i].(string)
		if !ok || !balanceDecimal.MatchString(s) {
			return nil, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		values[i], _ = new(big.Int).SetString(s, 10)
	}
	revision, ok := row[7].(int64)
	if !ok || revision < 0 || values[6].Cmp(values[0]) > 0 || values[6].Cmp(values[5]) > 0 {
		return nil, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return values, revision, nil
}
func contributions(bucket string, reserved bool, units int64) ([7]int64, error) {
	var v [7]int64
	if units < 0 {
		return v, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if bucket == "SPENT" {
		return v, nil
	}
	index := map[string]int{"CONFIRMED": 0, "UNCONFIRMED": 1, "IMMATURE": 2, "UNKNOWN": 3, "CONFLICTED": 4}
	i, ok := index[bucket]
	if !ok {
		return v, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	v[i] = units
	if reserved {
		v[5] = units
		if bucket == "CONFIRMED" {
			v[6] = units
		}
	}
	return v, nil
}
func refreshOutputBucket(tx *sqlite.Tx, sequence int64) error {
	row, e := dbOne(tx, "SELECT "+outputColumns+" FROM wallet_outputs WHERE sequence=?", sequence)
	if e != nil {
		return e
	}
	output, e := storedOutput(row)
	if e != nil {
		return e
	}
	v := output.Observation
	sync, e := dbOne(tx, "SELECT height FROM wallet_sync WHERE singleton=1")
	if e != nil {
		return e
	}
	if len(sync) != 1 {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	tip, ok := sync[0].(int64)
	if !ok {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	bucket := string(v.state)
	if v.state == OutputConfirmed {
		if v.height == nil || *v.height > tip {
			bucket = "UNKNOWN"
		} else if v.coinbase && tip-*v.height+1 < 101 {
			bucket = "IMMATURE"
		}
	}
	reservation, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_reservations WHERE output_sequence=? AND active=1) OR EXISTS(SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1)", sequence, v.point.Transaction.String(), v.point.Index)
	if e != nil {
		return e
	}
	reserved := reservation != nil
	old, e := dbOne(tx, "SELECT bucket,reserved,units FROM wallet_output_buckets WHERE output_sequence=?", sequence)
	if e != nil {
		return e
	}
	var previous [7]int64
	if old != nil {
		if len(old) != 3 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		b, ok := old[0].(string)
		r, rok := old[1].(int64)
		u, uok := old[2].(int64)
		if !ok || !rok || !uok || r < 0 || r > 1 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if b == bucket && (r == 1) == reserved && u == v.amount.Units() {
			return nil
		}
		previous, e = contributions(b, r == 1, u)
		if e != nil {
			return e
		}
	}
	current, e := contributions(bucket, reserved, v.amount.Units())
	if e != nil {
		return e
	}
	totals, _, e := balanceTotals(tx)
	if e != nil {
		return e
	}
	args := make([]any, 7)
	for i, n := range totals {
		n.Add(n, big.NewInt(current[i]))
		n.Sub(n, big.NewInt(previous[i]))
		if n.Sign() < 0 || len(n.String()) > 64 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		args[i] = n.String()
	}
	if _, e = tx.Exec("UPDATE wallet_balance_totals SET confirmed=?,unconfirmed=?,immature=?,unknown=?,conflicted=?,reserved=?,reserved_confirmed=?,revision=revision+1 WHERE singleton=1", args...); e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO wallet_output_buckets VALUES(?,?,?,?) ON CONFLICT(output_sequence) DO UPDATE SET bucket=excluded.bucket,reserved=excluded.reserved,units=excluded.units", sequence, bucket, reserved, v.amount.Units())
	return e
}

// StoredOperation holds immutable intent with a defensively decoded approval.
// Recording it does not authorize a financial action.
type StoredOperation struct {
	Sequence                                   int64
	Operation, Kind, Fingerprint, State, Claim string
	Version                                    int64
	approval                                   []byte
}

func (o StoredOperation) Approval() (map[string]any, error) {
	return decodeWalletJSON(o.approval, 32768)
}

const operationColumns = "sequence,operation,kind,CASE WHEN typeof(approval)='blob' AND length(approval)<=32768 THEN approval ELSE NULL END,fingerprint,state,claim,version"

func (s *StateStore) storedOperation(row []any) (StoredOperation, error) {
	bad := func() (StoredOperation, error) { return StoredOperation{}, walletError(sdk.INVALID_RECOVERY_RECORD) }
	if len(row) != 8 {
		return bad()
	}
	seq, a := row[0].(int64)
	operation, b := row[1].(string)
	kind, c := row[2].(string)
	raw, d := row[3].([]byte)
	fingerprint, e := row[4].(string)
	state, f := row[5].(string)
	version, g := row[7].(int64)
	if !a || !b || !c || !d || !e || !f || !g || seq < 1 || version < 0 || !operationPattern.MatchString(operation) || kind != "PAYMENT" && kind != "PSBT" {
		return bad()
	}
	states := map[string]bool{"APPROVED": true, "RESERVED": true, "CONSTRUCTED": true, "SIGNED": true, "EXTERNAL_SIGNING": true, "SUBMITTING": true, "AMBIGUOUS": true, "SUBMITTED": true, "CONFIRMED": true, "CONFLICTED": true, "CANCELLED": true, "RECONCILIATION": true}
	if !states[state] {
		return bad()
	}
	claim := ""
	if row[6] != nil {
		var ok bool
		claim, ok = row[6].(string)
		if !ok || !uuidPattern.MatchString(claim) {
			return bad()
		}
	}
	if _, e := decodeWalletJSON(raw, 32768); e != nil {
		return bad()
	}
	identity := s.database.state.identity
	prefix := append([]byte(identity.WalletID()), identity.Network().GenesisBytes()...)
	prefix = append(prefix, kind...)
	digest := sha256.Sum256(append(prefix, raw...))
	if hex.EncodeToString(digest[:]) != fingerprint {
		return bad()
	}
	return StoredOperation{seq, operation, kind, fingerprint, state, claim, version, bytes.Clone(raw)}, nil
}
func (s *StateStore) RecordOperation(ctx context.Context, operation, kind string, approval map[string]any) (StoredOperation, error) {
	var result StoredOperation
	if e := s.check(); e != nil {
		return result, e
	}
	if !operationPattern.MatchString(operation) || kind != "PAYMENT" && kind != "PSBT" {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	raw, e := walletJSON(approval, 32768)
	if e != nil {
		return result, e
	}
	identity, e := s.database.Identity()
	if e != nil {
		return result, e
	}
	prefix := append([]byte(identity.WalletID()), identity.Network().GenesisBytes()...)
	prefix = append(prefix, kind...)
	digest := sha256.Sum256(append(prefix, raw...))
	fingerprint := hex.EncodeToString(digest[:])
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if row != nil {
			result, e = s.storedOperation(row)
			if e != nil {
				return e
			}
			if result.Fingerprint != fingerprint || result.Kind != kind {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			return nil
		}
		if _, e = tx.Exec("INSERT INTO wallet_operations(operation,kind,approval,fingerprint,state,version) VALUES(?,?,?,?,'APPROVED',0)", operation, kind, raw, fingerprint); e != nil {
			return e
		}
		row, e = dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		result, e = s.storedOperation(row)
		if e != nil {
			return e
		}
		return walletAudit(tx, "OPERATION_RECORDED", map[string]any{"fingerprint": fingerprint}, result.Sequence)
	})
	return result, e
}
func (s *StateStore) Operation(ctx context.Context, operation string) (StoredOperation, bool, error) {
	var result StoredOperation
	found := false
	if e := s.check(); e != nil {
		return result, false, e
	}
	if !operationPattern.MatchString(operation) {
		return result, false, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil || row == nil {
			return e
		}
		result, e = s.storedOperation(row)
		found = e == nil
		return e
	})
	return result, found, e
}
func (s *StateStore) OperationPage(ctx context.Context, after int64, limit int) ([]StoredOperation, error) {
	if e := s.check(); e != nil {
		return nil, e
	}
	limit, e := s.database.page(after, limit)
	if e != nil {
		return nil, e
	}
	var result []StoredOperation
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT "+operationColumns+" FROM wallet_operations WHERE sequence>? ORDER BY sequence LIMIT ?", limit, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			v, e := s.storedOperation(row)
			if e != nil {
				return e
			}
			result = append(result, v)
		}
		return nil
	})
	return result, e
}

// Checkpoint is copied application progress. It provides no internal recovery or
// financial readiness evidence; reserved SDK checkpoint names cannot be written.
type Checkpoint struct {
	Cursor   map[string]any
	Complete bool
	Revision int64
}

func (s *StateStore) SaveCheckpoint(ctx context.Context, name string, cursor map[string]any, expected *int64, complete bool) (int64, error) {
	if e := s.check(); e != nil {
		return 0, e
	}
	if !operationPattern.MatchString(name) || len(name) >= 7 && name[:7] == "__sdk6_" || expected != nil && (*expected < 0 || *expected == math.MaxInt64) {
		return 0, walletError(sdk.INVALID_PARAMETER)
	}
	raw, e := walletJSON(cursor, 16384)
	if e != nil {
		return 0, e
	}
	revision := int64(0)
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT revision FROM wallet_checkpoints WHERE name=?", name)
		if e != nil {
			return e
		}
		if row == nil {
			if expected != nil {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			_, e = tx.Exec("INSERT INTO wallet_checkpoints VALUES(?,?,?,0)", name, raw, complete)
			return e
		}
		if expected == nil || row[0] != *expected {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		revision = *expected + 1
		_, e = tx.Exec("UPDATE wallet_checkpoints SET cursor=?,complete=?,revision=? WHERE name=?", raw, complete, revision, name)
		return e
	})
	return revision, e
}
func (s *StateStore) Checkpoint(ctx context.Context, name string) (Checkpoint, bool, error) {
	var result Checkpoint
	found := false
	if e := s.check(); e != nil {
		return result, false, e
	}
	if !operationPattern.MatchString(name) {
		return result, false, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT CASE WHEN typeof(cursor)='blob' AND length(cursor)<=16384 THEN cursor ELSE NULL END,complete,revision FROM wallet_checkpoints WHERE name=?", name)
		if e != nil || row == nil {
			return e
		}
		raw, ok := row[0].([]byte)
		complete, cok := row[1].(int64)
		revision, rok := row[2].(int64)
		if !ok || !cok || !rok || complete < 0 || complete > 1 || revision < 0 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		value, e := decodeWalletJSON(raw, 16384)
		if e != nil {
			return e
		}
		result = Checkpoint{value, complete == 1, revision}
		found = true
		return nil
	})
	return result, found, e
}

// AuditRecord is permanent application-readable evidence, never an authority.
type AuditRecord struct {
	Sequence          int64
	OperationSequence *int64
	Kind              string
	Data              map[string]any
}

func (s *StateStore) AuditPage(ctx context.Context, after int64, limit int) ([]AuditRecord, error) {
	if e := s.check(); e != nil {
		return nil, e
	}
	limit, e := s.database.page(after, limit)
	if e != nil {
		return nil, e
	}
	var result []AuditRecord
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT sequence,operation_sequence,kind,CASE WHEN typeof(data)='blob' AND length(data)<=4096 THEN data ELSE NULL END FROM wallet_audit WHERE sequence>? ORDER BY sequence LIMIT ?", limit, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			seq, ok := row[0].(int64)
			kind, kok := row[2].(string)
			raw, rok := row[3].([]byte)
			if !ok || seq < 1 || !kok || !rok || len(kind) < 1 || len(kind) > 64 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			var operation *int64
			if row[1] != nil {
				n, ok := row[1].(int64)
				if !ok || n < 1 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				operation = &n
			}
			data, e := decodeWalletJSON(raw, 4096)
			if e != nil {
				return e
			}
			result = append(result, AuditRecord{seq, operation, kind, data})
		}
		return nil
	})
	return result, e
}
