// SPDX-License-Identifier: MIT
package exchange

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"time"
)

type StorageOptions struct {
	PageSize, MaximumPageSize, MaximumMaterialized, MaximumPendingEvents, MaximumBatchQueue int
	MaximumInstances, MaximumNodesPerInstance                                               int
	MaximumWalletsPerInstance, MaximumConsumersPerInstance                                  int64 // Zero is unlimited.
	MaximumDatabaseBytes                                                                    int64 // Zero is unlimited.
	MinimumFreeBytes                                                                        *int64
	BusyTimeout                                                                             *time.Duration
	MigrationTimeout, OperationTimeout                                                      time.Duration
	CacheKiB, WarningUsedPercent, CriticalUsedPercent                                       int
	RecordQuotas                                                                            map[string]int64 // Optional capacity policy; copied at construction.
}
type storeLimits struct {
	page, maximumPage, materialized, pending, batch, instances, nodes, cache, warning, critical int
	wallets, consumers, maximum, minimum                                                        int64
	busy, migration, operation                                                                  time.Duration
	quotas                                                                                      map[string]int64
}

// StoragePolicy is immutable and has no default lifetime record ceiling. Zero
// selects ordinary approved defaults; infrastructure limits never authorize money.
type StoragePolicy struct{ limits *storeLimits }

var quotaTables = map[string]bool{"ex_operations": true, "ex_allocations": true, "ex_allocation_requests": true, "ex_deposits": true, "ex_financial_ops": true}

func NewStoragePolicy(o StorageOptions) (StoragePolicy, error) {
	d := storeLimits{page: 256, maximumPage: 4096, materialized: 4096, pending: 4096, batch: 4096, instances: 1000, nodes: 100, cache: 8192, warning: 80, critical: 95, minimum: 64 << 20, busy: 5 * time.Second, migration: 120 * time.Second, operation: 60 * time.Second, quotas: map[string]int64{}}
	for input, target := range map[*int]*int{&o.PageSize: &d.page, &o.MaximumPageSize: &d.maximumPage, &o.MaximumMaterialized: &d.materialized, &o.MaximumPendingEvents: &d.pending, &o.MaximumBatchQueue: &d.batch, &o.MaximumInstances: &d.instances, &o.MaximumNodesPerInstance: &d.nodes, &o.CacheKiB: &d.cache, &o.WarningUsedPercent: &d.warning, &o.CriticalUsedPercent: &d.critical} {
		if *input != 0 {
			*target = *input
		}
	}
	d.wallets = o.MaximumWalletsPerInstance
	d.consumers = o.MaximumConsumersPerInstance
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
	for _, v := range []int{d.page, d.maximumPage, d.materialized, d.pending, d.batch, d.instances, d.nodes} {
		if v < 1 || v > 65536 {
			return StoragePolicy{}, invalid()
		}
	}
	if d.page > d.maximumPage || d.cache < 256 || d.cache > 1048576 || d.warning < 1 || d.warning >= d.critical || d.critical > 100 || d.minimum < 0 || d.maximum != 0 && d.maximum < 1048576 || d.wallets < 0 || d.consumers < 0 || d.busy < 0 || d.busy > time.Minute || d.migration < time.Second || d.migration > 24*time.Hour || d.operation <= 0 || d.operation > 24*time.Hour {
		return StoragePolicy{}, invalid()
	}
	for table, maximum := range o.RecordQuotas {
		if !quotaTables[table] || maximum < 1 {
			return StoragePolicy{}, invalid()
		}
		d.quotas[table] = maximum
	}
	return StoragePolicy{&d}, nil
}
func (p StoragePolicy) normalized() StoragePolicy {
	if p.limits == nil {
		p, _ = NewStoragePolicy(StorageOptions{})
	}
	return p
}
func (p StoragePolicy) PageSize() int            { return p.normalized().limits.page }
func (p StoragePolicy) MaximumPageSize() int     { return p.normalized().limits.maximumPage }
func (p StoragePolicy) MaximumMaterialized() int { return p.normalized().limits.materialized }
func (p StoragePolicy) RecordQuotas() map[string]int64 {
	out := map[string]int64{}
	for k, v := range p.normalized().limits.quotas {
		out[k] = v
	}
	return out
}
func (p StoragePolicy) sqlOptions() sqlite.Options {
	d := p.normalized().limits
	return sqlite.Options{CacheKiB: d.cache, BusyMilliseconds: int(d.busy / time.Millisecond), NoBusyWait: d.busy == 0, MinimumFreeBytes: uint64(d.minimum), AllowZeroMinimumFree: true, MaximumDatabaseBytes: d.maximum, Timeout: d.operation, MaximumValueBytes: 32 << 20, MaximumQueryBytes: 32 << 20}
}
