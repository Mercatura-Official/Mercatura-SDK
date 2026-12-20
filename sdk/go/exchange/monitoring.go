// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"math/big"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

type MonitoringPolicy struct {
	MaximumBacklogSample, PendingWarningRecords     int
	StaleMonitorSeconds, LatencyWarningMicroseconds int64
}

func (p MonitoringPolicy) normalized(maximum int) (MonitoringPolicy, error) {
	if p.MaximumBacklogSample == 0 {
		p.MaximumBacklogSample = 100
	}
	if p.PendingWarningRecords == 0 {
		p.PendingWarningRecords = 100
	}
	if p.StaleMonitorSeconds == 0 {
		p.StaleMonitorSeconds = 600
	}
	if p.LatencyWarningMicroseconds == 0 {
		p.LatencyWarningMicroseconds = 5000000
	}
	if p.MaximumBacklogSample < 1 || p.MaximumBacklogSample > min(4096, maximum) || p.PendingWarningRecords < 1 || p.PendingWarningRecords > p.MaximumBacklogSample || p.StaleMonitorSeconds < 1 || p.LatencyWarningMicroseconds < 1 {
		return p, invalid()
	}
	return p, nil
}

// OperationalSnapshot is immutable, numeric/boolean metrics with fixed alerts.
// Remote strings, wallet identities and exception text never enter its JSON.
type OperationalSnapshot struct{ record string }

func (s OperationalSnapshot) Record() (map[string]any, error) { return asMap(s.record) }
func (s OperationalSnapshot) JSON() []byte                    { return []byte(s.record) }
func (OperationalSnapshot) FinanciallyReady() bool            { return false }
func (OperationalSnapshot) String() string                    { return "ExchangeOperationalSnapshot([CONTENTS REDACTED])" }
func (s OperationalSnapshot) GoString() string                { return s.String() }

// OperationalMonitor borrows accounting and optional same-wallet liquidity. It
// starts no worker. Collect rejects overlap, honors cancellation and performs
// no financial mutation. Close revokes future calls and drains active collection.
// Zero is closed; referenced resources remain caller-owned.
type OperationalMonitor struct {
	accounting *AccountingService
	policy     MonitoringPolicy
	liquidity  *LiquidityMonitor
	mu         sync.Mutex
	closed     atomic.Bool
}

func NewOperationalMonitor(accounting *AccountingService, policy MonitoringPolicy, liquidity *LiquidityMonitor) (*OperationalMonitor, error) {
	if e := accounting.valid(); e != nil {
		return nil, e
	}
	p, e := policy.normalized(accounting.store.Policy().MaximumPageSize())
	if e != nil {
		return nil, e
	}
	if liquidity != nil && (liquidity.registry != accounting.registry || liquidity.alias != accounting.alias) {
		return nil, invalid()
	}
	return &OperationalMonitor{accounting: accounting, policy: p, liquidity: liquidity}, nil
}
func (o *OperationalMonitor) Close() error {
	if o == nil {
		return nil
	}
	o.closed.Store(true)
	o.mu.Lock()
	o.mu.Unlock()
	return nil
}
func (o *OperationalMonitor) Collect(ctx context.Context) (OperationalSnapshot, error) {
	if o == nil || o.accounting == nil || ctx == nil {
		return OperationalSnapshot{}, invalid()
	}
	if o.closed.Load() || !o.mu.TryLock() {
		return OperationalSnapshot{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer o.mu.Unlock()
	if o.closed.Load() {
		return OperationalSnapshot{}, financial(sdk.CLIENT_CLOSED)
	}
	a := o.accounting
	ctx, release, e := a.registry.lease(ctx)
	if e != nil {
		return OperationalSnapshot{}, e
	}
	defer release()
	started := time.Now()
	metrics := map[string]any{}
	alerts := []string{}
	codes := []int{}
	observe := func(name string, e error) bool {
		if e == nil {
			return true
		}
		alerts = append(alerts, name+"_UNAVAILABLE")
		var typed *sdk.Error
		code := 0
		if errors.As(e, &typed) {
			code = int(typed.Code())
		}
		codes = append(codes, code)
		return false
	}
	node, e := a.registry.exchange.Observe(ctx)
	ok := observe("CORE", e)
	metrics["core_connected"] = ok && node.Connected
	metrics["core_synchronized"] = ok && node.Synchronized
	if ok {
		metrics["core_height"] = node.Height
	}
	health, e := a.registry.Health(ctx, a.alias, HealthOptions{})
	ok = observe("WALLET", e)
	metrics["wallet_monitoring_ready"] = ok && health.MonitoringReady
	metrics["wallet_withdrawal_ready"] = ok && health.WithdrawalReady
	if ok {
		metrics["native_recovery_ready"] = health.CoreSignerReady
		metrics["backup_verified"] = health.BackupStatus == "HASH_VERIFIED"
		pq, _ := health.Capabilities["pq_capabilities"].(map[string]any)
		recovery, _ := health.Capabilities["mercaweave_recovery"].(map[string]any)
		available := pq["mercaweave_available"] == true
		ready := health.CoreSignerReady && recovery["status"] == "complete" && recovery["error"] == ""
		for _, key := range []string{"authentication_pending", "authentication_failed", "catchup_pending", "catchup_in_progress"} {
			ready = ready && recovery[key] == false
		}
		metrics["mercaweave_available"] = available
		metrics["mercaweave_recovery_ready"] = ready
		if available && !ready {
			alerts = append(alerts, "MERCAWEAVE_RECOVERY_REQUIRED")
		}
	}
	monitor, e := a.store.Monitor(ctx, a.instance, a.alias)
	metrics["deposit_monitor_ready"] = observe("DEPOSIT_MONITOR", e) && monitor.Status == "READY"
	cp, exists, e := a.monitor.events.Checkpoint(ctx)
	if observe("EVENT_CHECKPOINT", e) && exists {
		value, e := cp.Record()
		if observe("EVENT_CHECKPOINT", e) {
			stamp, e := number(value["updated_at"])
			now := time.Now().Unix()
			if e == nil && stamp >= 0 && stamp <= now {
				metrics["monitor_observation_age_seconds"] = now - stamp
				if now-stamp > o.policy.StaleMonitorSeconds {
					alerts = append(alerts, "MONITOR_STALE")
				}
			} else {
				alerts = append(alerts, "MONITOR_TIME_UNKNOWN")
			}
		}
	} else {
		alerts = append(alerts, "MONITOR_CHECKPOINT_MISSING")
	}
	backlog, e := a.store.OperationalBacklog(ctx, a.instance, a.alias, o.policy.MaximumBacklogSample)
	if observe("BACKLOG", e) {
		for _, pair := range [][2]string{{"PENDING", "pending"}, {"RECONCILIATION_REQUIRED", "held"}} {
			v := backlog[pair[0]]
			metrics[pair[1]+"_sample_records"] = v.SampledRecords
			metrics[pair[1]+"_sample_truncated"] = v.Truncated
			n := 0
			for _, kind := range []string{"WITHDRAWAL", "WITHDRAWAL_BATCH", "TREASURY_OUT", "TREASURY_IN", "INTERNAL_TRANSFER"} {
				n += v.ByKind[kind]
			}
			metrics[pair[1]+"_withdrawal_sample_records"] = n
		}
		if backlog["PENDING"].SampledRecords >= o.policy.PendingWarningRecords {
			alerts = append(alerts, "PENDING_BACKLOG")
		}
	}
	hold, e := a.store.FinancialHoldExists(ctx, a.instance, a.alias)
	metrics["financial_hold"] = !observe("FINANCIAL_HOLD", e) || hold
	journal, e := a.registry.journal.HasUnresolved(ctx)
	metrics["journal_hold"] = !observe("JOURNAL_HOLD", e) || journal
	control, e := a.store.ExecutionControl(ctx, a.instance)
	ok = observe("EXECUTION_CONTROL", e)
	metrics["execution_suspended"] = !ok || control.Suspended
	if ok {
		metrics["execution_control_generation"] = control.Generation
	}
	storage, e := a.store.StorageStatus(ctx)
	if observe("STORAGE", e) {
		metrics["storage_database_bytes"] = storage.DatabaseBytes
		metrics["storage_free_bytes"] = storage.FilesystemFreeBytes
		metrics["storage_used_percent"] = storage.UsedPercent
		metrics["storage_failures"] = storage.FailedTransactions
		metrics["unacknowledged_events"] = storage.UnacknowledgedEvents
		metrics["storage_last_transaction_microseconds"] = storage.LastTransactionMicroseconds
		n := new(big.Int)
		for _, count := range storage.RecordCounts {
			n.Add(n, big.NewInt(count))
		}
		metrics["storage_record_count"] = aggregateWire(n)
		if storage.Status != "OK" {
			alerts = append(alerts, "STORAGE_"+storage.Status)
		}
	}
	if o.liquidity != nil {
		v, e := o.liquidity.Observe(ctx)
		if observe("LIQUIDITY", e) {
			if v.Available != nil {
				metrics["hot_available_base_units"] = v.Available.Units()
			}
			metrics["hot_available_is_lower_bound"] = !v.Complete
			if v.Status != "WITHIN_TARGET_RANGE" {
				status := v.Status
				switch status {
				case "REPLENISHMENT_REQUIRED", "EXCESS_BALANCE", "READINESS_REQUIRED", "CANDIDATE_LOWER_BOUND":
				default:
					status = "STATUS_UNKNOWN"
				}
				alerts = append(alerts, "LIQUIDITY_"+status)
			}
		}
	}
	for _, key := range []string{"core_connected", "core_synchronized", "wallet_monitoring_ready", "wallet_withdrawal_ready", "deposit_monitor_ready"} {
		if metrics[key] != true {
			alerts = append(alerts, "READINESS_REQUIRED")
			break
		}
	}
	if metrics["financial_hold"] == true || metrics["journal_hold"] == true {
		alerts = append(alerts, "RECONCILIATION_REQUIRED")
	}
	if metrics["execution_suspended"] == true {
		alerts = append(alerts, "EXECUTION_SUSPENDED")
	}
	elapsed := time.Since(started).Microseconds()
	metrics["collection_microseconds"] = elapsed
	if elapsed > o.policy.LatencyWarningMicroseconds {
		alerts = append(alerts, "COLLECTION_SLOW")
	}
	slices.Sort(alerts)
	alerts = slices.Compact(alerts)
	status := "OK"
	if len(alerts) > 0 {
		status = "WARNING"
	}
	if len(codes) > 0 || slices.Contains(alerts, "READINESS_REQUIRED") || slices.Contains(alerts, "RECONCILIATION_REQUIRED") || slices.Contains(alerts, "EXECUTION_SUSPENDED") || slices.Contains(alerts, "STORAGE_CRITICAL") {
		status = "CRITICAL"
	}
	if ctx.Err() != nil {
		return OperationalSnapshot{}, contextError(ctx)
	}
	record, e := Canonical(map[string]any{"schema_version": 1, "status": status, "observed_at": time.Now().Unix(), "metrics": metrics, "alerts": alerts, "error_codes": codes, "sampling": "Bounded backlog observations; truncated samples are lower bounds, not exact queue sizes", "financial_authorization": false})
	return OperationalSnapshot{record}, e
}

// ExecutionController is an explicit durable fence. Resume requires the exact
// current generation. Neither action overrides independent readiness gates.
type ExecutionController struct{ exchange *Exchange }

func NewExecutionController(exchange *Exchange) (*ExecutionController, error) {
	if exchange == nil || !exchange.Identity().Valid() {
		return nil, invalid()
	}
	return &ExecutionController{exchange}, nil
}
func (c *ExecutionController) Status(ctx context.Context) (ExecutionControl, error) {
	if c == nil {
		return ExecutionControl{}, invalid()
	}
	ctx, release, e := c.exchange.lease(ctx)
	if e != nil {
		return ExecutionControl{}, e
	}
	defer release()
	return c.exchange.state.store.ExecutionControl(ctx, c.exchange.Identity().InstanceID())
}
func (c *ExecutionController) change(ctx context.Context, change ExecutionChange, authorize bool) (ExecutionControl, error) {
	if c == nil {
		return ExecutionControl{}, invalid()
	}
	if !authorize {
		return ExecutionControl{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	ctx, release, e := c.exchange.lease(ctx)
	if e != nil {
		return ExecutionControl{}, e
	}
	defer release()
	return c.exchange.state.store.SetExecutionSuspension(ctx, c.exchange.Identity().InstanceID(), change)
}
func (c *ExecutionController) Suspend(ctx context.Context, operation, actor, reason string, authorize bool) (ExecutionControl, error) {
	if reason == "" {
		reason = "OPERATOR_REQUEST"
	}
	return c.change(ctx, ExecutionChange{OperationID: operation, Actor: actor, Reason: reason, Suspended: true}, authorize)
}
func (c *ExecutionController) Resume(ctx context.Context, operation, actor string, expectedGeneration int64, authorize bool) (ExecutionControl, error) {
	return c.change(ctx, ExecutionChange{OperationID: operation, Actor: actor, Reason: "OPERATOR_REQUEST", ExpectedGeneration: &expectedGeneration}, authorize)
}
