// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/json"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"strings"
	"testing"
	"time"
)

func TestOperationalMetricsRedactionAndExplicitGenerationFence(t *testing.T) {
	f := exchangeControllers(t)
	_, accounting := accountingControllers(t, f)
	ctx := context.Background()
	control, e := NewExecutionController(f.exchange)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = control.Suspend(ctx, "suspend", "secret-operator", "SECURITY", false); e == nil {
		t.Fatal("implicit suspend")
	}
	first, e := control.Suspend(ctx, "suspend", "secret-operator", "SECURITY", true)
	if e != nil || !first.Suspended || first.Generation != 1 {
		t.Fatal("suspend", e)
	}
	monitor, e := NewOperationalMonitor(accounting, MonitoringPolicy{}, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer monitor.Close()
	snapshot, e := monitor.Collect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	value, e := snapshot.Record()
	if e != nil || value["financial_authorization"] != false || snapshot.FinanciallyReady() {
		t.Fatal("implicit snapshot authority", e)
	}
	metrics := value["metrics"].(map[string]any)
	if metrics["execution_suspended"] != true || metrics["execution_control_generation"] != json.Number("1") {
		t.Fatal("control metrics")
	}
	for _, secret := range []string{"secret-operator", "owned-exchange", "owned-wallet", f.anchor.String(), "password", "node_path"} {
		if strings.Contains(string(snapshot.JSON()), secret) {
			t.Fatal("diagnostic disclosure")
		}
	}
	metrics["execution_suspended"] = false
	again, e := snapshot.Record()
	if e != nil || again["metrics"].(map[string]any)["execution_suspended"] != true {
		t.Fatal("mutable snapshot", e)
	}
	second, e := control.Resume(ctx, "resume", "operator", first.Generation, true)
	if e != nil || second.Suspended || second.Generation != 2 {
		t.Fatal(e)
	}
	third, e := control.Suspend(ctx, "suspend-new", "operator", "RECONCILIATION", true)
	if e != nil || third.Generation != 3 {
		t.Fatal(e)
	}
	if replay, e := control.Resume(ctx, "resume", "operator", first.Generation, true); e != nil || !replay.Suspended || replay.Generation != third.Generation {
		t.Fatal("idempotent old resume changed new hold", e)
	}
	state, e := control.Status(ctx)
	if e != nil || !state.Suspended || state.Generation != 3 {
		t.Fatal(e)
	}
	if _, e = control.Resume(ctx, "stale-new", "operator", second.Generation, true); e == nil {
		t.Fatal("stale generation")
	}
}
func TestOperationalMonitorRejectsOverlapAndCloseDrains(t *testing.T) {
	f := exchangeControllers(t)
	_, accounting := accountingControllers(t, f)
	monitor, e := NewOperationalMonitor(accounting, MonitoringPolicy{}, nil)
	if e != nil {
		t.Fatal(e)
	}
	started, release := make(chan struct{}), make(chan struct{})
	blocked := false
	f.mu.Lock()
	f.handler = func(r rpctest.Request) (rpctest.Reply, bool) {
		if r.Method == "getblockchaininfo" && !blocked {
			blocked = true
			close(started)
			<-release
		}
		return rpctest.Reply{}, false
	}
	f.mu.Unlock()
	done := make(chan error, 1)
	go func() { _, e := monitor.Collect(context.Background()); done <- e }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("collect did not dispatch")
	}
	if _, e = monitor.Collect(context.Background()); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("unbounded observer admission", e)
	}
	closed := make(chan error, 1)
	go func() { closed <- monitor.Close() }()
	select {
	case <-closed:
		t.Fatal("close abandoned active collection")
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	if e = <-done; e != nil {
		t.Fatal(e)
	}
	if e = <-closed; e != nil {
		t.Fatal(e)
	}
	if _, e = monitor.Collect(context.Background()); e == nil {
		t.Fatal("closed observer accepted")
	}
	if f.store.Closed() {
		t.Fatal("closed borrowed store")
	}
}
func TestFeeComparisonsRejectForgedUnboundedMetrics(t *testing.T) {
	if _, e := CompareFeeMeasurements(FeeMeasurement{SerializedBytes: -1, VerificationCost: 1}, FeeMeasurement{SerializedBytes: 1, VerificationCost: 1}); e == nil {
		t.Fatal("negative metrics allowed overflow")
	}
	if _, e := CompareFeeMeasurements(FeeMeasurement{SerializedBytes: 1, VerificationCost: 1 << 62}, FeeMeasurement{SerializedBytes: 1, VerificationCost: 0}); e == nil {
		t.Fatal("unbounded cost accepted")
	}
	standard := FeeMeasurement{SerializedBytes: 10000, VerificationCost: 10}
	grouped := FeeMeasurement{SerializedBytes: 5000, VerificationCost: 8}
	comparison, e := CompareFeeMeasurements(standard, grouped)
	if e != nil || comparison.SerializedByteSavings != 5000 || comparison.VerificationCostSavings != 2 {
		t.Fatal(e)
	}
}
