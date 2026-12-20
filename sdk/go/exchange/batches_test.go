// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"errors"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

func batchFixture(t *testing.T, s *Store, id Identity, batch string) (WithdrawalRecord, map[string]any, map[string]string) {
	t.Helper()
	ctx := context.Background()
	members := []any{}
	digests := map[string]string{}
	var first map[string]any
	ids := []string{"member-a", "member-b", "member-c"}
	for _, operation := range ids {
		row := financialFixture(t, s, id, operation)
		approved, e := row.Approved()
		if e != nil {
			t.Fatal(e)
		}
		if first == nil {
			first = approved
		}
		digest, e := recordDigest(approved)
		if e != nil {
			t.Fatal(e)
		}
		digests[operation] = digest
		members = append(members, map[string]any{"operation_id": operation, "units": approved["units"], "destination": approved["destination"], "script": approved["script"], "maximum_network_fee": approved["maximum_network_fee"], "maximum_rate": approved["maximum_rate"], "approval_digest": digest})
	}
	details := map[string]any{"genesis": first["genesis"], "node": first["node"], "wallet_alias": "hot", "units": 300, "maximum_network_fee": 30, "members": ids}
	approved := map[string]any{}
	for key, value := range details {
		approved[key] = value
	}
	approved["scope"] = first["scope"]
	approved["change"] = first["change"]
	approved["members"] = members
	approved["maximum_rate"] = first["maximum_rate"]
	approved["policy"] = first["policy"]
	row, e := s.CreateBatch(ctx, id.InstanceID(), batch, "hot", details, approved, digests)
	if e != nil {
		t.Fatal(e)
	}
	return row, approved, digests
}
func TestBatchPermanentMembershipRepeatedDestinationFeeSharesAndPolicyFence(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	policy := BatchPolicy{}.normalized()
	if e := s.BindBatchPolicy(ctx, id.InstanceID(), policy.Record()); e != nil {
		t.Fatal(e)
	}
	row, approved, digests := batchFixture(t, s, id, "batch-original")
	members, e := s.VerifyBatchMembership(ctx, id.InstanceID(), row.operation, approved)
	if e != nil || len(members) != 3 {
		t.Fatal(e)
	}
	for _, member := range members {
		if member.State() != "BATCHED" {
			t.Fatal(member.State())
		}
		if _, e = s.ClaimWithdrawal(ctx, id.InstanceID(), member.OperationID()); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
			t.Fatal("member escaped original batch", e)
		}
	}
	wrong := map[string]any{}
	text, _ := Canonical(approved)
	wrong, _ = asMap(text)
	wrong["members"].([]any)[0].(map[string]any)["units"] = 101
	if _, e = s.VerifyBatchMembership(ctx, id.InstanceID(), row.operation, wrong); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("immutable obligation changed", e)
	}
	if _, e = s.CreateBatch(ctx, id.InstanceID(), "competing-batch", "hot", map[string]any{}, approved, digests); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("overlapping membership accepted", e)
	}
	claim, e := s.ClaimWithdrawal(ctx, id.InstanceID(), row.operation)
	if e != nil {
		t.Fatal(e)
	}
	input, _ := amounts.New(500)
	required, _ := amounts.New(330)
	limit, _ := amounts.New(1000)
	if _, e = s.ReserveWithdrawal(ctx, id.InstanceID(), claim, []InputCandidate{{TxID: strings.Repeat("1", 64), Amount: input, Script: "5220" + strings.Repeat("2", 64)}}, required, limit); e != nil {
		t.Fatal(e)
	}
	raw := "00"
	fee, _ := amounts.New(8)
	change := int64(3)
	txid, wtxid, submission := strings.Repeat("3", 64), strings.Repeat("4", 64), "batch-journal"
	mapping := []any{}
	for i, operation := range []string{"member-a", "member-b", "member-c"} {
		mapping = append(mapping, map[string]any{"operation_id": operation, "vout": i, "units": 100, "script": "5220" + strings.Repeat("1", 64)})
	}
	steps := []struct {
		from, to string
		update   WithdrawalUpdate
	}{{"RESERVED", "CONSTRUCTED", WithdrawalUpdate{Raw: &raw}}, {"CONSTRUCTED", "FUNDED", WithdrawalUpdate{Raw: &raw, Fee: &fee, ChangePosition: &change, Mapping: mapping}}, {"FUNDED", "SIGNED", WithdrawalUpdate{Raw: &raw, TxID: &txid, WitnessTxID: &wtxid}}, {"SIGNED", "VALIDATED", WithdrawalUpdate{}}, {"VALIDATED", "SUBMISSION_PREPARED", WithdrawalUpdate{Submission: &submission}}, {"SUBMISSION_PREPARED", "SUBMITTED", WithdrawalUpdate{}}}
	for _, step := range steps {
		if _, e = s.TransitionWithdrawal(ctx, id.InstanceID(), claim, []string{step.from}, step.to, step.update); e != nil {
			t.Fatal(step.to, e)
		}
	}
	rows, e := s.BatchMemberRows(ctx, id.InstanceID(), row.operation)
	if e != nil {
		t.Fatal(e)
	}
	total := int64(0)
	for i, member := range rows {
		if member.state != "SUBMITTED" || member.txid != txid || member.submission != submission || member.fee == nil {
			t.Fatal("member lost original publication identity")
		}
		expected := int64(3)
		if i == 2 {
			expected = 2
		}
		if *member.fee != expected {
			t.Fatal("fee remainder lost independent obligation", *member.fee)
		}
		total += *member.fee
		value, e := member.Mapping()
		if e != nil || len(value.([]any)) != 1 {
			t.Fatal(e)
		}
	}
	if total != 8 {
		t.Fatal("batch fee not conserved")
	}
	revised, e := NewBatchPolicy(BatchPolicyOptions{MaximumSize: 32})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.ReviseBatchPolicy(ctx, id.InstanceID(), "owned-node", "change-policy", policy.Record(), revised.Record()); !errors.Is(e, sdk.RECONCILIATION_REQUIRED) {
		t.Fatal("policy changed under active batch", e)
	}
	if _, e = s.TransitionWithdrawal(ctx, id.InstanceID(), claim, []string{"SUBMITTED"}, "CONFIRMED", WithdrawalUpdate{}); e != nil {
		t.Fatal(e)
	}
	if e = s.ReviseBatchPolicy(ctx, id.InstanceID(), "owned-node", "change-policy", policy.Record(), revised.Record()); e != nil {
		t.Fatal(e)
	}
}
func TestBatchPreSubmissionCancellationRetainsParentIdentityAndReleasesMembers(t *testing.T) {
	s, id := storeFixture(t)
	ctx := context.Background()
	row, approved, digests := batchFixture(t, s, id, "cancelled-parent")
	claim, e := s.ClaimWithdrawal(ctx, id.InstanceID(), row.operation)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CancelWithdrawal(ctx, id.InstanceID(), claim); e != nil {
		t.Fatal(e)
	}
	parent, found, e := s.Withdrawal(ctx, id.InstanceID(), row.operation)
	if e != nil || !found || parent.state != "CANCELLED" || parent.approved != row.approved {
		t.Fatal("parent identity discarded", e)
	}
	for _, operation := range []string{"member-a", "member-b", "member-c"} {
		member, _, e := s.Withdrawal(ctx, id.InstanceID(), operation)
		if e != nil || member.state != "AUTHORIZED" {
			t.Fatal(e)
		}
	}
	if _, e = s.CreateBatch(ctx, id.InstanceID(), row.operation, "hot", map[string]any{}, approved, digests); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("cancelled parent operation recreated", e)
	}
}
