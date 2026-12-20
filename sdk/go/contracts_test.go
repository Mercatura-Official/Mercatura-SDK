// SPDX-License-Identifier: MIT
package mercatura_test

import (
	"context"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"testing"
	"time"
)

func TestFailClosedZeroValues(t *testing.T) {
	var c m.CapabilityState
	var q m.QualificationState
	var e m.ExecutionOutcome
	var p m.Page[string, string]
	if c.String() != "UNKNOWN" || q.String() != "NOT_TESTED" || e.String() != "UNKNOWN" || p.Complete {
		t.Fatal("absent evidence became ready")
	}
	if (m.ResourceBudget{}).Validate() == nil {
		t.Fatal("unbounded zero budget")
	}
}
func TestContextOwnership(t *testing.T) {
	parent, stop := context.WithCancel(context.Background())
	budget := m.ResourceBudget{MaximumRows: 100, MaximumBytes: 4096, Timeout: time.Second}
	ctx, cancel, err := budget.Context(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	stop()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("parent cancellation lost")
	}
	if _, _, err = budget.Context(nil); err == nil {
		t.Fatal("nil context accepted")
	}
}
