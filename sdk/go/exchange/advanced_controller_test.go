// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
)

func TestBatchControllerOrderedRepeatedRecipientsAndExactFees(t *testing.T) {
	w := withdrawalControllers(t, Policy{EnableBatching: true})
	ctx := context.Background()
	zero := int64(0)
	policy, e := NewBatchPolicy(BatchPolicyOptions{MaximumSize: 3, IntervalSeconds: &zero})
	if e != nil {
		t.Fatal(e)
	}
	batch, e := NewBatchWithdrawalService(ctx, w.f.registry, w.service.accounting, policy, WithdrawalOptions{})
	if e != nil {
		t.Fatal(e)
	}
	ids := []string{"same-a", "same-b", "same-c"}
	for _, operation := range ids {
		request := w.request
		request.OperationID = operation
		if _, e = batch.Authorize(ctx, request); e != nil {
			t.Fatal("member", e)
		}
		if e = batch.Enqueue(ctx, operation, false, true); e != nil {
			t.Fatal("queue", e)
		}
	}
	preview, e := batch.Preview(ctx, nil, 3)
	if e != nil || len(preview) != 1 || len(preview[0]) != 3 {
		t.Fatal("preview", e)
	}
	if _, e = batch.AuthorizeBatch(ctx, BatchAuthorization{OperationID: "ordered-batch", Members: ids, FeeLimits: w.request.FeeLimits, Authorize: true}); e != nil {
		t.Fatal("batch approval", e)
	}
	if _, e = batch.Claim(ctx, ids[0]); e == nil {
		t.Fatal("member independently claimed")
	}
	claim, e := batch.Claim(ctx, "ordered-batch")
	if e != nil {
		t.Fatal("claim batch", e)
	}
	if _, e = batch.Reserve(ctx, claim); e != nil {
		t.Fatal("reserve", e)
	}
	if _, e = batch.Construct(ctx, claim); e != nil {
		t.Fatal("ordered construct", e)
	}
	rate, _ := amounts.NewFeeRate(1, 1)
	if _, e = batch.Fund(ctx, claim, rate, true); e != nil {
		t.Fatal("fund", e)
	}
	if _, e = batch.Sign(ctx, claim, true); e != nil {
		t.Fatal("sign", e)
	}
	if _, e = batch.Validate(ctx, claim); e != nil {
		t.Fatal("validate", e)
	}
	if _, e = batch.Broadcast(ctx, claim, true); e != nil {
		t.Fatal("broadcast", e)
	}
	members, e := batch.Members(ctx, claim.OperationID())
	if e != nil || len(members) != 3 {
		t.Fatal(e)
	}
	sum := int64(0)
	for i, member := range members {
		mapping, e := member.OutputMapping()
		if e != nil {
			t.Fatal(e)
		}
		rows := mapping.([]any)
		if len(rows) != 1 {
			t.Fatal("recipient mapping merged")
		}
		if member.OperationID != ids[i] || member.State != "SUBMITTED" || member.Fee == nil || member.TxID != w.submitted.ID().String() {
			t.Fatal("member receipt")
		}
		sum += member.Fee.Units()
	}
	if sum != 5 {
		t.Fatal("fee conservation", sum)
	}
	outputs := w.submitted.Outputs()
	if len(outputs) != 4 {
		t.Fatal("output count")
	}
	for _, output := range outputs[:3] {
		if output.Amount() != w.request.Amount || string(output.Script()) != string(w.request.Destination.ScriptPubKey()) {
			t.Fatal("repeated destination altered")
		}
	}
	if e = batch.Reconfigure(ctx, policy, "policy-inflight", true); e == nil {
		t.Fatal("active batch policy altered")
	}
}

func TestTreasuryPublishedOriginalWithoutReceiptRemainsHeld(t *testing.T) {
	w := withdrawalControllers(t)
	ctx := context.Background()
	cold, _ := addresses.New(w.f.anchor.Network(), 2, append([]byte{88}, make([]byte, 31)...))
	manifest, e := NewOfflineCustodyManifest(OfflineManifestOptions{CustodyID: "isolated-custody", OwnerAnchor: cold, Addresses: []addresses.Address{cold}, BackupSHA256: strings.Repeat("b", 64), RecoveryTestID: "independent-recovery", SnapshotTip: w.f.blockHash(178), SnapshotHeight: 178})
	if e != nil {
		t.Fatal(e)
	}
	verifier, e := NewConfiguredOfflineVerifier(manifest.Digest(), "operator", "independent-recovery", true)
	if e != nil {
		t.Fatal(e)
	}
	treasury, e := NewTreasuryService(ctx, w.f.registry, w.service.accounting, TreasuryOptions{CustodyVerifier: verifier, AllowedDestinations: []addresses.Address{cold}})
	if e != nil {
		t.Fatal(e)
	}
	w.f.mu.Lock()
	prior := w.f.handler
	w.f.handler = func(r rpctest.Request) (rpctest.Reply, bool) {
		if r.Method == "getaddressinfo" && len(r.Parameters) > 0 && r.Parameters[0] == cold.String() {
			return rpctest.Reply{Result: map[string]any{"ismine": false}}, true
		}
		return prior(r)
	}
	w.f.mu.Unlock()
	if e = treasury.RegisterCustody(ctx, manifest, true); e != nil {
		t.Fatal("public custody pin", e)
	}
	if _, e = treasury.Authorize(ctx, TreasuryAuthorization{OperationID: "cold-out", CustodyID: "isolated-custody", Destination: cold, Amount: w.request.Amount, FeeLimits: w.request.FeeLimits, Authorize: true}); e != nil {
		t.Fatal("authorize", e)
	}
	claim, e := treasury.Claim(ctx, "cold-out")
	if e != nil {
		t.Fatal("claim", e)
	}
	if _, e = treasury.Reserve(ctx, claim); e != nil {
		t.Fatal(e)
	}
	if _, e = treasury.Construct(ctx, claim); e != nil {
		t.Fatal(e)
	}
	rate, _ := amounts.NewFeeRate(1, 1)
	if _, e = treasury.Fund(ctx, claim, rate, true); e != nil {
		t.Fatal(e)
	}
	if _, e = treasury.Sign(ctx, claim, true); e != nil {
		t.Fatal(e)
	}
	if _, e = treasury.Validate(ctx, claim); e != nil {
		t.Fatal(e)
	}
	result, e := treasury.Broadcast(ctx, claim, true)
	if !errors.Is(e, sdk.RECONCILIATION_REQUIRED) || result.State != "RECONCILIATION_REQUIRED" {
		t.Fatal("missing cold receipt was accepted", e)
	}
	row, _, e := w.f.store.Withdrawal(ctx, treasury.instance, claim.OperationID())
	if e != nil || row.raw != w.submitted.Hex() || row.submission == "" || row.reserved == 0 {
		t.Fatal("published evidence or reservation lost", e)
	}
	if _, e = treasury.Broadcast(ctx, claim, true); e == nil {
		t.Fatal("replayed held transfer")
	}
	if w.sent != 1 {
		t.Fatal("duplicate transfer")
	}
}

func TestSignedEvidenceFieldsCannotBeReplacedThroughStorage(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	claim, row := preparedSubmission(t, s, id, "immutable-fields")
	hash := strings.Repeat("5", 64)
	fee, _ := amounts.New(4)
	change := int64(0)
	submission := "replacement-journal"
	updates := []WithdrawalUpdate{{TxID: &hash}, {WitnessTxID: &hash}, {Fee: &fee}, {ChangePosition: &change}, {Mapping: []any{map[string]any{"vout": 0}}}, {Submission: &submission}}
	for i, update := range updates {
		if _, e := s.TransitionWithdrawal(ctx, id.InstanceID(), claim, []string{"SUBMISSION_PREPARED"}, "SUBMITTED", update); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
			t.Fatal("original evidence replacement", i, e)
		}
	}
	current, _, e := s.Withdrawal(ctx, id.InstanceID(), claim.operation)
	if e != nil || current.state != row.state || current.txid != row.txid || current.submission != row.submission {
		t.Fatal("failed updates changed evidence", e)
	}
}
