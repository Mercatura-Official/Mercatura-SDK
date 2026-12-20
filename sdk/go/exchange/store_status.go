// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
	"math/big"
)

type StorageStatus struct {
	SchemaVersion                                                                                 int
	Status                                                                                        string
	DatabaseBytes, FreeDatabaseBytes, ConfiguredMaximumBytes, SQLiteMaximumBytes                  int64
	FilesystemFreeBytes                                                                           uint64
	UsedPercent                                                                                   uint64
	RecordCounts                                                                                  map[string]int64
	RecordQuotaUsedPercent                                                                        map[string]uint64
	UnacknowledgedEvents                                                                          int64
	Transactions, FailedTransactions, LastTransactionMicroseconds, MaximumTransactionMicroseconds uint64
	PageSize, MaximumPageSize, MaximumMaterialized, CacheKiB                                      int
	Retention                                                                                     string
}

func percent(numerator, denominator uint64) (uint64, error) {
	if denominator == 0 {
		return 0, financial(sdk.STORAGE_ERROR)
	}
	v := new(big.Int).Mul(new(big.Int).SetUint64(numerator), big.NewInt(100))
	v.Quo(v, new(big.Int).SetUint64(denominator))
	if !v.IsUint64() {
		return math.MaxUint64, nil
	}
	return v.Uint64(), nil
}
func (s *Store) StorageStatus(ctx context.Context) (StorageStatus, error) {
	var result StorageStatus
	e := s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := integer(tx, "PRAGMA page_size")
		if e != nil {
			return e
		}
		pages, e := integer(tx, "PRAGMA page_count")
		if e != nil {
			return e
		}
		freePages, e := integer(tx, "PRAGMA freelist_count")
		if e != nil {
			return e
		}
		maximumPages, e := integer(tx, "PRAGMA max_page_count")
		if e != nil {
			return e
		}
		for _, n := range []int64{pages, freePages, maximumPages} {
			if n < 0 || n > 4294967294 {
				return financial(sdk.STORAGE_ERROR)
			}
		}
		if page < 1 || page > 65536 {
			return financial(sdk.STORAGE_ERROR)
		}
		disk, e := s.state.db.DiskUsage()
		if e != nil || disk.FreeBytes > disk.TotalBytes {
			if e != nil {
				return e
			}
			return financial(sdk.STORAGE_ERROR)
		}
		p := s.state.policy.limits
		result = StorageStatus{SchemaVersion: 22, Status: "OK", DatabaseBytes: page * pages, FreeDatabaseBytes: page * freePages, ConfiguredMaximumBytes: p.maximum, SQLiteMaximumBytes: page * maximumPages, FilesystemFreeBytes: disk.FreeBytes, RecordCounts: map[string]int64{}, RecordQuotaUsedPercent: map[string]uint64{}, PageSize: p.page, MaximumPageSize: p.maximumPage, MaximumMaterialized: p.materialized, CacheKiB: p.cache, Retention: "RETAIN_ALL; permanent ownership, claims and original signed/submission evidence; no automatic eviction"}
		if p.maximum != 0 {
			result.UsedPercent, e = percent(uint64(result.DatabaseBytes), uint64(p.maximum))
		} else {
			result.UsedPercent, e = percent(disk.TotalBytes-disk.FreeBytes, disk.TotalBytes)
		}
		if e != nil {
			return e
		}
		used := result.UsedPercent
		counts, e := tx.Query("SELECT name,records FROM ex_storage_counts ORDER BY name", 512)
		if e != nil {
			return e
		}
		if counts.More {
			return financial(sdk.STORAGE_ERROR)
		}
		for _, row := range counts.Rows {
			name, ok := row[0].(string)
			n, good := row[1].(int64)
			if !ok || !good || n < 0 {
				return financial(sdk.STORAGE_ERROR)
			}
			result.RecordCounts[name] = n
		}
		for name, maximum := range p.quotas {
			n, exists := result.RecordCounts[name]
			if !exists {
				return financial(sdk.STORAGE_ERROR)
			}
			value, e := percent(uint64(n), uint64(maximum))
			if e != nil {
				return e
			}
			result.RecordQuotaUsedPercent[name] = value
			if value > used {
				used = value
			}
		}
		result.UnacknowledgedEvents, e = integer(tx, "SELECT count(*) FROM ex_deposit_events WHERE acknowledged=0")
		if e != nil {
			return e
		}
		if used >= uint64(p.critical) || disk.FreeBytes < uint64(p.minimum) {
			result.Status = "CRITICAL"
		} else if used >= uint64(p.warning) {
			result.Status = "WARNING"
		}
		result.Transactions = s.state.transactions.Load()
		result.FailedTransactions = s.state.failures.Load()
		result.LastTransactionMicroseconds = s.state.lastMicros.Load()
		result.MaximumTransactionMicroseconds = s.state.maximumMicros.Load()
		return nil
	})
	return result, e
}
