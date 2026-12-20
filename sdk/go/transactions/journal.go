// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/jsonvalue"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"math/big"
	"regexp"
	"strings"
	"sync"
	"time"
)

// JournalPolicy specifies local provisioning limits separately from spending
// policy. There is no default lifetime operation ceiling or eviction policy.
type JournalPolicy struct {
	WarningUsedPercent, CriticalUsedPercent int
	MaximumOperations                       *int64
	MaximumDatabaseBytes                    int64
	MinimumFreeBytes                        uint64
	BusyMilliseconds, CacheKiB              int
	Timeout                                 time.Duration
}

// Journal owns a dedicated private local SQLite schema4 database. It retains
// permanent claims and original submission evidence. Close prevents new leases
// and waits for already accepted financial operations to persist their outcomes.
// Zero is closed. SQLite/ACL qualification currently requires Linux and cgo.
type Journal struct {
	done                 chan struct{}
	closeError           error
	maximumDatabaseBytes int64
	minimumFreeBytes     uint64
	warning, critical    int
	mu                   sync.Mutex
	closing              bool
	active               sync.WaitGroup
	db                   *sqlite.DB
	maximumOperations    *int64
}

func NewJournal(ctx context.Context, path string, policy JournalPolicy) (*Journal, error) {
	if policy.MaximumOperations != nil && *policy.MaximumOperations < 1 {
		return nil, failure.New(sdk.INVALID_CONFIGURATION)
	}
	options := sqlite.Options{BusyMilliseconds: policy.BusyMilliseconds, CacheKiB: policy.CacheKiB, MaximumDatabaseBytes: policy.MaximumDatabaseBytes, MinimumFreeBytes: policy.MinimumFreeBytes, Timeout: policy.Timeout}
	db, e := sqlite.Open(ctx, path, options)
	if e != nil {
		return nil, e
	}
	warning, critical := policy.WarningUsedPercent, policy.CriticalUsedPercent
	if warning == 0 {
		warning = 80
	}
	if critical == 0 {
		critical = 95
	}
	if warning < 1 || warning >= critical || critical > 100 {
		_ = db.Close()
		return nil, failure.New(sdk.INVALID_CONFIGURATION)
	}
	minimum := policy.MinimumFreeBytes
	if minimum == 0 {
		minimum = 64 << 20
	}
	j := &Journal{db: db, done: make(chan struct{}), maximumDatabaseBytes: policy.MaximumDatabaseBytes, minimumFreeBytes: minimum, warning: warning, critical: critical}
	if policy.MaximumOperations != nil {
		n := *policy.MaximumOperations
		j.maximumOperations = &n
	}
	if e = j.initialize(ctx); e != nil {
		_ = db.Close()
		return nil, e
	}
	return j, nil
}
func (j *Journal) retain() (func(), error) {
	if j == nil {
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closing || j.db == nil {
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	j.active.Add(1)
	return j.active.Done, nil
}
func (j *Journal) Close() error {
	if j == nil {
		return nil
	}
	j.mu.Lock()
	if j.done == nil {
		j.done = make(chan struct{})
	}
	done := j.done
	if j.closing {
		j.mu.Unlock()
		<-done
		j.mu.Lock()
		e := j.closeError
		j.mu.Unlock()
		return e
	}
	j.closing = true
	j.mu.Unlock()
	j.active.Wait()
	var e error
	if j.db != nil {
		e = j.db.Close()
	}
	j.mu.Lock()
	j.closeError = e
	close(done)
	j.mu.Unlock()
	return e
}

func (j *Journal) String() string   { return "SubmissionJournal([PRIVATE EVIDENCE REDACTED])" }
func (j *Journal) GoString() string { return j.String() }
func (j *Journal) initialize(ctx context.Context) error {
	_, e := j.db.Transaction(ctx, func(tx *sqlite.Tx) error {
		page, e := tx.Query("PRAGMA user_version", 1)
		if e != nil || len(page.Rows) != 1 {
			return failure.New(sdk.STORAGE_ERROR)
		}
		version, ok := page.Rows[0][0].(int64)
		if !ok || version < 0 || version > 4 {
			return failure.New(sdk.STORAGE_ERROR)
		}
		for index, sql := range journalSchema[:3] {
			parts := strings.Fields(sql)
			name := parts[2]
			page, e := tx.Query("SELECT sql FROM sqlite_master WHERE type='table' AND name=?", 1, name)
			if e != nil {
				return e
			}
			if len(page.Rows) == 0 {
				if index == 0 && version >= 1 || index == 1 && version >= 2 || index == 2 && version >= 3 {
					return failure.New(sdk.STORAGE_ERROR)
				}
				if _, e = tx.Exec(sql); e != nil {
					return e
				}
			} else if page.Rows[0][0] != sql {
				return failure.New(sdk.STORAGE_ERROR)
			}
		}
		if version < 3 {
			if _, e = tx.Exec("INSERT INTO journal_capacity VALUES (1,(SELECT count(*) FROM operations))"); e != nil {
				return e
			}
		}
		page, e = tx.Query("SELECT operations FROM journal_capacity WHERE id=1", 1)
		if e != nil || len(page.Rows) != 1 {
			return failure.New(sdk.STORAGE_ERROR)
		}
		for _, sql := range journalObjects[3:] {
			parts := strings.Fields(sql)
			kind, name := strings.ToLower(parts[1]), parts[2]
			page, e := tx.Query("SELECT sql FROM sqlite_master WHERE type=? AND name=?", 1, kind, name)
			if e != nil {
				return e
			}
			if len(page.Rows) == 0 {
				if kind == "table" && name == "operation_results" && version >= 4 {
					return failure.New(sdk.STORAGE_ERROR)
				}
				if _, e = tx.Exec(sql); e != nil {
					return e
				}
			} else if page.Rows[0][0] != sql {
				return failure.New(sdk.STORAGE_ERROR)
			}
		}
		objects, e := tx.Query("SELECT sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%'", len(journalObjects))
		if e != nil || objects.More || len(objects.Rows) != len(journalObjects) {
			return failure.New(sdk.STORAGE_ERROR)
		}
		expected := map[string]bool{}
		for _, sql := range journalObjects {
			expected[sql] = true
		}
		for _, row := range objects.Rows {
			text, ok := row[0].(string)
			if !ok || !expected[text] {
				return failure.New(sdk.STORAGE_ERROR)
			}
		}
		_, e = tx.Exec("PRAGMA user_version=4")
		return e
	})
	return e
}

var operationPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

func canonicalRecord(value any) (string, error) {
	raw, e := canonical.Encode(value, 17<<20)
	if e != nil {
		return "", e
	}
	return string(raw), nil
}
func (j *Journal) prepareHeld(ctx context.Context, operationID, kind string, evidence map[string]any) error {
	if !operationPattern.MatchString(operationID) || kind != "fund" && kind != "sign" && kind != "psbt_fund" && kind != "psbt_sign" && kind != "broadcast" && kind != "wallet_mutation" {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	payload, e := canonicalRecord(evidence)
	if e != nil {
		return e
	}
	digest := sha256.Sum256([]byte(payload))
	scope, e := canonicalRecord(evidence["scope"])
	if e != nil {
		return e
	}
	_, e = j.db.Transaction(ctx, func(tx *sqlite.Tx) error {
		if e := j.db.Space(); e != nil {
			return e
		}
		recovery, e := tx.Query("SELECT 1 FROM wallet_recovery LIMIT 1", 1)
		if e != nil {
			return e
		}
		if len(recovery.Rows) > 0 {
			method, _ := evidence["method"].(string)
			allowed := kind == "wallet_mutation" && (method == "walletpassphrase" || method == "walletlock" || method == "rescanblockchain")
			if allowed {
				page, e := tx.Query("SELECT 1 FROM wallet_recovery WHERE scope=?", 1, scope)
				if e != nil {
					return e
				}
				allowed = len(page.Rows) == 1
			}
			if !allowed {
				return failure.New(sdk.FINANCIAL_READINESS_FAILED)
			}
		}
		unresolved, e := tx.Query("SELECT 1 FROM operations WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR') LIMIT 1", 1)
		if e != nil {
			return e
		}
		if len(unresolved.Rows) > 0 {
			return failure.New(sdk.RECONCILIATION_REQUIRED)
		}
		old, e := tx.Query("SELECT 1 FROM operations WHERE id=?", 1, operationID)
		if e != nil {
			return e
		}
		if len(old.Rows) > 0 {
			return failure.New(sdk.DUPLICATE_OPERATION)
		}
		count, e := tx.Query("SELECT operations FROM journal_capacity WHERE id=1", 1)
		if e != nil || len(count.Rows) != 1 {
			return failure.New(sdk.STORAGE_ERROR)
		}
		number, ok := count.Rows[0][0].(int64)
		if !ok || number < 0 || number == 9223372036854775807 || j.maximumOperations != nil && number >= *j.maximumOperations {
			return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		if _, e = tx.Exec("INSERT INTO operations VALUES (?,?,?,?,?)", operationID, kind, payload, hex.EncodeToString(digest[:]), "PREPARED"); e != nil {
			return e
		}
		if kind == "wallet_mutation" && evidence["method"] == "restorewallet" {
			scopeValue, decodeError := (rpc.Codec{}).Decode([]byte(scope))
			if decodeError != nil {
				return decodeError
			}
			target, ok := scopeValue.(map[string]any)
			if !ok {
				return failure.New(sdk.INVALID_PARAMETER)
			}
			target["wallet"] = evidence["wallet"]
			record, e := canonicalRecord(target)
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO wallet_recovery VALUES (?)", record); e != nil {
				return e
			}
		}
		return nil
	})
	return e
}
func (j *Journal) recordHeld(ctx context.Context, operationID, state string) error {
	if state != "COMPLETED" && state != "AMBIGUOUS" && state != "RPC_ERROR" && state != "NOT_SUBMITTED" && state != "REJECTED" {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	result, e := j.db.Exec(ctx, "UPDATE operations SET state=? WHERE id=? AND state=?", state, operationID, "PREPARED")
	if e != nil {
		return e
	}
	if result.Changes != 1 {
		return failure.New(sdk.DUPLICATE_OPERATION)
	}
	return nil
}

// JournalRecord returns explicit original evidence only through Evidence().
// Ordinary formatting redacts all contents and operation identifiers.
type JournalRecord struct {
	ID, Kind, Digest, State string
	payload                 map[string]any
}

func (r JournalRecord) Evidence() map[string]any {
	if r.payload == nil {
		return nil
	}
	return jsonvalue.Copy(r.payload).(map[string]any)
}
func (r JournalRecord) String() string   { return "JournalRecord([EVIDENCE REDACTED])" }
func (r JournalRecord) GoString() string { return r.String() }
func (j *Journal) Evidence(ctx context.Context, operationID string) (*JournalRecord, error) {
	release, e := j.retain()
	if e != nil {
		return nil, e
	}
	defer release()
	return j.evidenceHeld(ctx, operationID)
}
func (j *Journal) evidenceHeld(ctx context.Context, operationID string) (*JournalRecord, error) {
	page, e := j.db.Query(ctx, "SELECT kind,evidence,digest,state FROM operations WHERE id=?", 1, operationID)
	if e != nil {
		return nil, e
	}
	if len(page.Rows) == 0 {
		return nil, nil
	}
	row := page.Rows[0]
	kind, ok := row[0].(string)
	payload, ok2 := row[1].(string)
	digest, ok3 := row[2].(string)
	state, ok4 := row[3].(string)
	if !ok || !ok2 || !ok3 || !ok4 {
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	sum := sha256.Sum256([]byte(payload))
	if hex.EncodeToString(sum[:]) != digest {
		return nil, failure.New(sdk.OPERATION_JOURNAL_FAILED)
	}
	value, e := (rpc.Codec{}).Decode([]byte(payload))
	if e != nil {
		return nil, e
	}
	o, e := rpc.Object(value)
	if e != nil {
		return nil, e
	}
	return &JournalRecord{operationID, kind, digest, state, o}, nil
}
func (j *Journal) HasUnresolved(ctx context.Context) (bool, error) {
	release, e := j.retain()
	if e != nil {
		return true, e
	}
	defer release()
	page, e := j.db.Query(ctx, "SELECT 1 FROM operations WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR') LIMIT 1", 1)
	return len(page.Rows) > 0, e
}
func (j *Journal) HasRecoveryScope(ctx context.Context, scope map[string]any) (bool, error) {
	release, e := j.retain()
	if e != nil {
		return true, e
	}
	defer release()
	payload, e := canonicalRecord(scope)
	if e != nil {
		return true, e
	}
	page, e := j.db.Query(ctx, "SELECT 1 FROM wallet_recovery WHERE scope=?", 1, payload)
	return len(page.Rows) > 0, e
}
func (j *Journal) reconcileBroadcastHeld(ctx context.Context, operationID string) error {
	result, e := j.db.Exec(ctx, "UPDATE operations SET state='RECONCILED' WHERE id=? AND kind='broadcast'", operationID)
	if e != nil {
		return e
	}
	if result.Changes != 1 {
		return failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	return nil
}
func (j *Journal) completeRecoveryHeld(ctx context.Context, scope map[string]any) error {
	payload, e := canonicalRecord(scope)
	if e != nil {
		return e
	}
	_, e = j.db.Exec(ctx, "DELETE FROM wallet_recovery WHERE scope=?", payload)
	return e
}
func (j *Journal) reconcileAddressHeld(ctx context.Context, operationID string, scope map[string]any, method string) error {
	if method != "getnewaddress" && method != "getnewmercaweaveaddress" {
		return failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	record, e := j.evidenceHeld(ctx, operationID)
	if e != nil {
		return e
	}
	if record == nil || record.Kind != "wallet_mutation" || record.payload["method"] != method {
		return failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	expected, e := canonicalRecord(scope)
	if e != nil {
		return e
	}
	actual, e := canonicalRecord(record.payload["scope"])
	if e != nil || actual != expected {
		return failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	if record.State == "COMPLETED" || record.State == "RECONCILED" {
		return nil
	}
	if record.State != "PREPARED" && record.State != "AMBIGUOUS" && record.State != "RPC_ERROR" {
		return failure.New(sdk.RECONCILIATION_REQUIRED)
	}
	_, e = j.db.Exec(ctx, "UPDATE operations SET state='RECONCILED' WHERE id=?", operationID)
	return e
}

type JournalStorageStatus struct {
	SchemaVersion             int
	Status                    string
	UsedPercent               int64
	Operations, DatabaseBytes int64
	MaximumOperations         *int64
	MaximumDatabaseBytes      *int64
	FilesystemFreeBytes       uint64
	Unresolved                bool
	Retention                 string
}

func percent(used, total uint64) int64 {
	if total == 0 {
		return 100
	}
	n := new(big.Int).Mul(new(big.Int).SetUint64(used), big.NewInt(100))
	n.Quo(n, new(big.Int).SetUint64(total))
	if !n.IsInt64() {
		return 100
	}
	return n.Int64()
}

func (j *Journal) StorageStatus(ctx context.Context) (JournalStorageStatus, error) {
	release, e := j.retain()
	if e != nil {
		return JournalStorageStatus{}, e
	}
	defer release()
	count, e := j.db.Query(ctx, "SELECT operations FROM journal_capacity WHERE id=1", 1)
	if e != nil || len(count.Rows) != 1 {
		return JournalStorageStatus{}, failure.New(sdk.STORAGE_ERROR)
	}
	size, e := j.db.Query(ctx, "PRAGMA page_size", 1)
	if e != nil || len(size.Rows) != 1 {
		return JournalStorageStatus{}, failure.New(sdk.STORAGE_ERROR)
	}
	pages, e := j.db.Query(ctx, "PRAGMA page_count", 1)
	if e != nil || len(pages.Rows) != 1 {
		return JournalStorageStatus{}, failure.New(sdk.STORAGE_ERROR)
	}
	unresolved, e := j.db.Query(ctx, "SELECT 1 FROM operations WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR') LIMIT 1", 1)
	if e != nil {
		return JournalStorageStatus{}, e
	}
	status := JournalStorageStatus{SchemaVersion: 4, Status: "OK", Operations: count.Rows[0][0].(int64), DatabaseBytes: size.Rows[0][0].(int64) * pages.Rows[0][0].(int64), Unresolved: len(unresolved.Rows) > 0, Retention: "RETAIN_ALL; immutable submission evidence; no archive eviction"}
	usage, e := j.db.DiskUsage()
	if e != nil {
		return JournalStorageStatus{}, e
	}
	status.FilesystemFreeBytes = usage.FreeBytes
	if j.maximumDatabaseBytes > 0 {
		n := j.maximumDatabaseBytes
		status.MaximumDatabaseBytes = &n
		status.UsedPercent = percent(uint64(status.DatabaseBytes), uint64(n))
	} else {
		status.UsedPercent = percent(usage.TotalBytes-usage.FreeBytes, usage.TotalBytes)
	}
	if j.maximumOperations != nil {
		n := *j.maximumOperations
		status.MaximumOperations = &n
		status.UsedPercent = max(status.UsedPercent, percent(uint64(status.Operations), uint64(n)))
	}
	if status.UsedPercent >= int64(j.critical) || usage.FreeBytes < j.minimumFreeBytes {
		status.Status = "CRITICAL"
	} else if status.UsedPercent >= int64(j.warning) {
		status.Status = "WARNING"
	}

	return status, nil
}
