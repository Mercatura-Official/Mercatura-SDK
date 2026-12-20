// SPDX-License-Identifier: MIT
package wallet

import (
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"time"
)

// StorageOptions sets per-operation infrastructure budgets, never lifetime row
// ceilings. Zero fields select documented defaults. Pointer fields distinguish
// an explicit zero from a default and are copied during construction.
type StorageOptions struct {
	CacheKiB, PageSize, MaximumPageSize, MutationBatch, MaximumTransactionBytes int
	MaximumDatabaseBytes                                                        int64          // Zero means no operator size quota.
	MinimumFreeBytes                                                            *int64         // Nil selects 64 MiB; explicit zero is supported.
	BusyTimeout                                                                 *time.Duration // Nil selects five seconds.
	MigrationTimeout, OperationTimeout                                          time.Duration  // Defaults 120 and 60 seconds.
	WarningUsedPercent, CriticalUsedPercent                                     int            // Defaults 80 and 95.
}
type storageLimits struct {
	cache, page, maximumPage, batch, transaction int
	maximum, minimum                             int64
	busy, migration, operation                   time.Duration
	warning, critical                            int
}

// StoragePolicy is immutable; zero selects the approved ordinary defaults.
type StoragePolicy struct{ limits storageLimits }

func NewStoragePolicy(o StorageOptions) (StoragePolicy, error) {
	d := storageLimits{8192, 128, 4096, 128, 400000, 0, 64 << 20, 5 * time.Second, 120 * time.Second, 60 * time.Second, 80, 95}
	for input, target := range map[*int]*int{&o.CacheKiB: &d.cache, &o.PageSize: &d.page, &o.MaximumPageSize: &d.maximumPage, &o.MutationBatch: &d.batch, &o.MaximumTransactionBytes: &d.transaction, &o.WarningUsedPercent: &d.warning, &o.CriticalUsedPercent: &d.critical} {
		if *input != 0 {
			*target = *input
		}
	}
	d.maximum = o.MaximumDatabaseBytes
	if o.MinimumFreeBytes != nil {
		d.minimum = *o.MinimumFreeBytes
	}
	if o.BusyTimeout != nil {
		d.busy = *o.BusyTimeout
	}
	if o.MigrationTimeout != 0 {
		d.migration = o.MigrationTimeout
	}
	if o.OperationTimeout != 0 {
		d.operation = o.OperationTimeout
	}
	if d.cache < 256 || d.cache > 1048576 || d.maximumPage < 1 || d.maximumPage > 16384 || d.page < 1 || d.page > d.maximumPage || d.batch < 1 || d.batch > 16384 || d.transaction < 1 || d.transaction > 8388608 || d.maximum != 0 && d.maximum < 1048576 || d.minimum < 0 || d.busy < 0 || d.busy > time.Minute || d.migration < time.Second || d.migration > 24*time.Hour || d.operation <= 0 || d.operation > 24*time.Hour || d.warning < 1 || d.warning >= d.critical || d.critical > 100 {
		return StoragePolicy{}, failure.New(sdk.INVALID_PARAMETER)
	}
	return StoragePolicy{d}, nil
}
func (p StoragePolicy) normalized() StoragePolicy {
	if p.limits.page == 0 {
		p, _ = NewStoragePolicy(StorageOptions{})
	}
	return p
}
func (p StoragePolicy) PageSize() int                { return p.normalized().limits.page }
func (p StoragePolicy) MaximumPageSize() int         { return p.normalized().limits.maximumPage }
func (p StoragePolicy) MutationBatch() int           { return p.normalized().limits.batch }
func (p StoragePolicy) MaximumTransactionBytes() int { return p.normalized().limits.transaction }
func (p StoragePolicy) sqlOptions() sqlite.Options {
	d := p.normalized().limits
	return sqlite.Options{CacheKiB: d.cache, BusyMilliseconds: int(d.busy / time.Millisecond), NoBusyWait: d.busy == 0, MinimumFreeBytes: uint64(d.minimum), AllowZeroMinimumFree: true, MaximumDatabaseBytes: d.maximum, Timeout: d.operation, MaximumValueBytes: 32 << 20, MaximumQueryBytes: 32 << 20}
}

// StorageStatus observes capacity without granting signing or readiness.
// UsedPercentKnown is false when no operator database-size quota is configured.
type StorageStatus struct {
	SchemaVersion                       int
	Status                              string
	DatabaseBytes, MaximumDatabaseBytes int64
	FilesystemFreeBytes                 uint64
	UsedPercent                         int64
	UsedPercentKnown                    bool
	CacheKiB, PageSize, MaximumPageSize int
	Retention                           string
}
