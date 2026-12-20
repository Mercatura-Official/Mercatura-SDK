// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"sync"
	"testing"
	"time"
)

type ownedApprovalPolicy struct {
	callback func(context.Context, map[string]any, any) ([]string, error)
}

func (*ownedApprovalPolicy) PolicyID() string      { return "owned-policy" }
func (*ownedApprovalPolicy) MinimumApprovers() int { return 1 }
func (p *ownedApprovalPolicy) Approvers(ctx context.Context, approved map[string]any, evidence any) ([]string, error) {
	return p.callback(ctx, approved, evidence)
}
func approvalFixture(callback func(context.Context, map[string]any, any) ([]string, error)) *WithdrawalService {
	return &WithdrawalService{approval: &ownedApprovalPolicy{callback}, approvalID: "owned-policy", minimumApprovers: 1, approvalGate: make(chan struct{}, 1)}
}
func TestApprovalCallbackCannotMutateOriginalIntentOrEvidenceDigest(t *testing.T) {
	s := approvalFixture(func(_ context.Context, intent map[string]any, evidence any) ([]string, error) {
		intent["units"] = 999
		evidence.(map[string]any)["proof"] = "changed"
		return []string{"reviewer"}, nil
	})
	intent := map[string]any{"units": 100}
	evidence := map[string]any{"proof": "original"}
	out, e := s.approve(context.Background(), intent, evidence)
	if e != nil {
		t.Fatal(e)
	}
	if intent["units"] != 100 || evidence["proof"] != "original" {
		t.Fatal("callback retained mutable caller data")
	}
	units, e := number(out["units"])
	if e != nil || units != 100 {
		t.Fatal("callback changed recorded obligation", e)
	}
	text, e := Canonical(evidence)
	if e != nil {
		t.Fatal(e)
	}
	digest := sha256.Sum256([]byte(text))
	if out["evidence_digest"] != hex.EncodeToString(digest[:]) {
		t.Fatal("evidence digest used callback-mutated data")
	}
}
func TestApprovalAdmissionIsBoundedAndWaitingCancellationDoesNotDispatch(t *testing.T) {
	entered := make(chan struct{})
	var once sync.Once
	s := approvalFixture(func(ctx context.Context, _ map[string]any, _ any) ([]string, error) {
		once.Do(func() { close(entered) })
		<-ctx.Done()
		return nil, ctx.Err()
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results := make(chan error, 257)
	for range 257 {
		go func() { _, e := s.approve(ctx, map[string]any{"units": 1}, nil); results <- e }()
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("approval callback not entered")
	}
	deadline := time.Now().Add(3 * time.Second)
	for s.approvalPending.Load() != 257 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if s.approvalPending.Load() != 257 {
		t.Fatal("owned pending work did not reach bound")
	}
	if _, e := s.approve(context.Background(), map[string]any{"units": 1}, nil); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("unbounded approval admission", e)
	}
	cancel()
	for range 257 {
		select {
		case e := <-results:
			if !errors.Is(e, context.Canceled) {
				t.Fatal("cancelled pending approval lost cancellation", e)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("approval waiter leaked")
		}
	}
	if s.approvalPending.Load() != 0 {
		t.Fatal("approval admission not released")
	}
}
