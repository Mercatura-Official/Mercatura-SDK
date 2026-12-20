// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"slices"
	"sort"
	"time"
)

func normalizedBatchPolicy(value any) (map[string]any, error) {
	text, e := Canonical(value)
	if e != nil {
		return nil, e
	}
	m, e := asMap(text)
	if e != nil {
		return nil, e
	}
	if _, ok := m["maximum_weight"]; !ok {
		m["maximum_weight"] = int64(400000)
	}
	return m, nil
}
func sameCanonical(a, b any) bool {
	left, e := Canonical(a)
	if e != nil {
		return false
	}
	right, e := Canonical(b)
	return e == nil && left == right
}
func (s *Store) BindBatchPolicy(ctx context.Context, instance string, policy any) error {
	if identifiers(instance) != nil {
		return invalid()
	}
	payload, e := Canonical(policy)
	if e != nil {
		return e
	}
	normalized, e := normalizedBatchPolicy(policy)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT policy FROM ex_batch_policy WHERE instance=?", instance)
		if e != nil {
			return e
		}
		if r != nil {
			m, e := asMap(r[0])
			if e != nil {
				return e
			}
			m, e = normalizedBatchPolicy(m)
			if e != nil {
				return e
			}
			if !sameCanonical(m, normalized) {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		_, e = tx.Exec("INSERT INTO ex_batch_policy VALUES (?,?)", instance, payload)
		return e
	})
}
func (s *Store) ReviseBatchPolicy(ctx context.Context, instance, node, operation string, expected, policy any) error {
	if identifiers(instance, node, operation) != nil {
		return invalid()
	}
	normalized, e := normalizedBatchPolicy(policy)
	if e != nil {
		return e
	}
	expectedNormalized, e := normalizedBatchPolicy(expected)
	if e != nil {
		return e
	}
	details, e := Canonical(map[string]any{"kind": "batch_policy_revision", "previous": expected, "current": policy})
	if e != nil {
		return e
	}
	payload, e := Canonical(policy)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		prior, e := one(tx, "SELECT node,kind,details,state FROM ex_operations WHERE instance=? AND id=?", instance, operation)
		if e != nil {
			return e
		}
		old, e := one(tx, "SELECT policy FROM ex_batch_policy WHERE instance=?", instance)
		if e != nil {
			return e
		}
		if old == nil {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		m, e := asMap(old[0])
		if e != nil {
			return e
		}
		oldNormalized, e := normalizedBatchPolicy(m)
		if e != nil {
			return e
		}
		if prior != nil {
			recorded, e := asMap(prior[2])
			if e != nil {
				return e
			}
			current, e := normalizedBatchPolicy(recorded["current"])
			if e != nil {
				return e
			}
			previous, e := normalizedBatchPolicy(recorded["previous"])
			if e != nil {
				return e
			}
			if prior[0] != node || prior[1] != "configuration" || prior[3] != "COMPLETED" || recorded["kind"] != "batch_policy_revision" || !sameCanonical(current, normalized) || !sameCanonical(expectedNormalized, previous) && !sameCanonical(expectedNormalized, current) || !sameCanonical(oldNormalized, normalized) {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		if !sameCanonical(oldNormalized, expectedNormalized) {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		pending, e := one(tx, "SELECT 1 FROM ex_withdrawals w JOIN ex_financial_ops f ON w.instance=f.instance AND w.operation=f.id WHERE w.instance=? AND f.kind='WITHDRAWAL_BATCH' AND w.state NOT IN ('CONFIRMED','CANCELLED') LIMIT 1", instance)
		if e != nil {
			return e
		}
		if pending != nil {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		if e = s.capacity(tx, "ex_operations"); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_batch_policy SET policy=? WHERE instance=?", payload, instance); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_operations(instance,id,node,kind,details,state) VALUES (?,?,?,'configuration',?,'COMPLETED')", instance, operation, node, details); e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES (?,?,NULL,'COMPLETED',?)", instance, operation, time.Now().Unix())
		return e
	})
}
func (s *Store) EnqueueBatch(ctx context.Context, instance, operation string, urgent bool) error {
	if identifiers(instance, operation) != nil {
		return invalid()
	}
	priority := int64(0)
	if urgent {
		priority = 1
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, found, e := withdrawalRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if !found || row.state != "AUTHORIZED" {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		approved, e := row.Approved()
		if e != nil {
			return e
		}
		if _, exists := approved["members"]; exists {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		old, e := one(tx, "SELECT priority FROM ex_batch_queue WHERE instance=? AND operation=?", instance, operation)
		if e != nil {
			return e
		}
		if old != nil {
			if old[0] != priority {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		n, e := integer(tx, "SELECT count(*) FROM ex_batch_queue WHERE instance=?", instance)
		if e != nil {
			return e
		}
		if n >= int64(s.state.policy.limits.batch) {
			return financial(sdk.STORAGE_ERROR)
		}
		_, e = tx.Exec("INSERT INTO ex_batch_queue VALUES (?,?,?,?)", instance, operation, priority, time.Now().Unix())
		return e
	})
}

type QueuedWithdrawal struct {
	OperationID string
	Urgent      bool
	CreatedAt   int64
}

func (s *Store) QueuedBatches(ctx context.Context, instance, alias string) (out []QueuedWithdrawal, err error) {
	if identifiers(instance, alias) != nil {
		return nil, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		p, e := tx.Query("SELECT q.operation,q.priority,q.created FROM ex_batch_queue q JOIN ex_withdrawals w ON q.instance=w.instance AND q.operation=w.operation JOIN ex_financial_ops f ON w.instance=f.instance AND w.operation=f.id WHERE q.instance=? AND f.alias=? AND w.state='AUTHORIZED' AND f.state='PENDING' ORDER BY q.priority DESC,q.created,q.operation LIMIT 4096", 4096, instance, alias)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			out = append(out, QueuedWithdrawal{r[0].(string), r[1] == int64(1), r[2].(int64)})
		}
		return nil
	})
	return
}
func approvedMembers(approved map[string]any) ([]map[string]any, error) {
	list, ok := approved["members"].([]any)
	if !ok || len(list) < 1 || len(list) > 500 {
		return nil, invalid()
	}
	out := make([]map[string]any, 0, len(list))
	seen := map[string]bool{}
	for _, v := range list {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, invalid()
		}
		operation, ok := m["operation_id"].(string)
		if !ok || identifiers(operation) != nil || seen[operation] {
			return nil, invalid()
		}
		seen[operation] = true
		out = append(out, m)
	}
	return out, nil
}
func verifyBatchMembership(tx *sqlite.Tx, instance, batch string, approved map[string]any) ([]WithdrawalRecord, error) {
	members, e := approvedMembers(approved)
	if e != nil {
		return nil, e
	}
	p, e := tx.Query("SELECT operation FROM ex_batch_members WHERE instance=? AND batch=?", 500, instance, batch)
	if e != nil {
		return nil, e
	}
	if p.More || len(p.Rows) != len(members) {
		return nil, financial(sdk.DUPLICATE_OPERATION)
	}
	ids := map[string]bool{}
	for _, r := range p.Rows {
		ids[r[0].(string)] = true
	}
	out := make([]WithdrawalRecord, 0, len(members))
	for _, descriptor := range members {
		operation := descriptor["operation_id"].(string)
		if !ids[operation] {
			return nil, financial(sdk.DUPLICATE_OPERATION)
		}
		row, found, e := withdrawalRow(tx, instance, operation)
		if e != nil {
			return nil, e
		}
		if !found {
			return nil, financial(sdk.DUPLICATE_OPERATION)
		}
		original, e := row.Approved()
		if e != nil {
			return nil, e
		}
		digest, e := recordDigest(original)
		if e != nil {
			return nil, e
		}
		if descriptor["approval_digest"] != digest {
			return nil, financial(sdk.DUPLICATE_OPERATION)
		}
		if policy, exists := descriptor["fee_policy"]; exists {
			p, e := approvedFeePolicy(original)
			if e != nil {
				return nil, e
			}
			record, e := p.Record()
			if e != nil {
				return nil, e
			}
			if !sameCanonical(policy, record) {
				return nil, financial(sdk.DUPLICATE_OPERATION)
			}
		}
		for _, key := range []string{"units", "destination", "script", "maximum_network_fee", "maximum_rate"} {
			left, ok := descriptor[key]
			if !ok || !sameCanonical(left, original[key]) {
				return nil, financial(sdk.DUPLICATE_OPERATION)
			}
		}
		for _, key := range []string{"genesis", "node", "wallet_alias", "scope", "change"} {
			value, ok := original[key]
			if !ok || !sameCanonical(value, approved[key]) {
				return nil, financial(sdk.DUPLICATE_OPERATION)
			}
		}
		out = append(out, row)
	}
	return out, nil
}
func (s *Store) VerifyBatchMembership(ctx context.Context, instance, batch string, approved any) (out []WithdrawalRecord, err error) {
	if identifiers(instance, batch) != nil {
		return nil, invalid()
	}
	text, e := Canonical(approved)
	if e != nil {
		return nil, e
	}
	m, e := asMap(text)
	if e != nil {
		return nil, e
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		out, e = verifyBatchMembership(tx, instance, batch, m)
		return e
	})
	return
}
func (s *Store) CreateBatch(ctx context.Context, instance, batch, alias string, details, approved any, memberDigests map[string]string) (out WithdrawalRecord, err error) {
	if identifiers(instance, batch, alias) != nil || len(memberDigests) < 1 || len(memberDigests) > 500 {
		return out, invalid()
	}
	digests := map[string]string{}
	for key, value := range memberDigests {
		if identifiers(key) != nil || key == batch {
			return out, invalid()
		}
		digests[key] = value
	}
	payload, e := Canonical(approved)
	if e != nil {
		return out, e
	}
	detailPayload, e := Canonical(details)
	if e != nil {
		return out, e
	}
	m, e := asMap(payload)
	if e != nil {
		return out, e
	}
	members, e := approvedMembers(m)
	if e != nil {
		return out, e
	}
	if len(members) != len(digests) {
		return out, invalid()
	}
	for _, member := range members {
		if _, exists := digests[member["operation_id"].(string)]; !exists {
			return out, invalid()
		}
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		prior, found, e := withdrawalRow(tx, instance, batch)
		if e != nil {
			return e
		}
		if found {
			if prior.approved != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			if _, e = verifyBatchMembership(tx, instance, batch, m); e != nil {
				return e
			}
			out = prior
			return nil
		}
		_, found, e = financialRow(tx, instance, batch)
		if e != nil {
			return e
		}
		occupied, e := one(tx, "SELECT 1 FROM ex_credit_aliases WHERE instance=? AND id=?", instance, batch)
		if e != nil {
			return e
		}
		if found || occupied != nil {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if e = s.capacity(tx, "ex_financial_ops"); e != nil {
			return e
		}
		ids := make([]string, 0, len(digests))
		for operation, digest := range digests {
			row, exists, e := withdrawalRow(tx, instance, operation)
			if e != nil {
				return e
			}
			f, financialExists, e := financialRow(tx, instance, operation)
			if e != nil {
				return e
			}
			if !exists || !financialExists || row.state != "AUTHORIZED" || f.state != "PENDING" || f.kind != "WITHDRAWAL" || f.alias != alias {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			a, e := row.Approved()
			if e != nil {
				return e
			}
			if _, exists = a["members"]; exists {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			h, e := recordDigest(a)
			if e != nil {
				return e
			}
			if h != digest {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			member, e := one(tx, "SELECT 1 FROM ex_batch_members WHERE instance=? AND operation=?", instance, operation)
			if e != nil {
				return e
			}
			if member != nil {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			ids = append(ids, operation)
		}
		sort.Strings(ids)
		if _, e = tx.Exec("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state) VALUES (?,?,?,'WITHDRAWAL_BATCH',?,'PENDING')", instance, batch, alias, detailPayload); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_withdrawals(instance,operation,approved,state) VALUES (?,?,?,'AUTHORIZED')", instance, batch, payload); e != nil {
			return e
		}
		if e = withdrawalHistory(tx, instance, batch, "", "AUTHORIZED"); e != nil {
			return e
		}
		for _, operation := range ids {
			if _, e = tx.Exec("INSERT INTO ex_batch_members VALUES (?,?,?)", instance, operation, batch); e != nil {
				return e
			}
			if _, e = tx.Exec("UPDATE ex_withdrawals SET state='BATCHED' WHERE instance=? AND operation=?", instance, operation); e != nil {
				return e
			}
			if _, e = tx.Exec("DELETE FROM ex_batch_queue WHERE instance=? AND operation=?", instance, operation); e != nil {
				return e
			}
			if e = withdrawalHistory(tx, instance, operation, "AUTHORIZED", "BATCHED"); e != nil {
				return e
			}
		}
		if _, e = verifyBatchMembership(tx, instance, batch, m); e != nil {
			return e
		}
		out, _, e = withdrawalRow(tx, instance, batch)
		return e
	})
	return
}
func (s *Store) RecordBatchSelection(ctx context.Context, instance, batch string, evidence any) error {
	if identifiers(instance, batch) != nil {
		return invalid()
	}
	payload, e := Canonical(evidence)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("INSERT INTO ex_batch_selection VALUES (?,?,?) ON CONFLICT(instance,batch) DO UPDATE SET evidence=excluded.evidence", instance, batch, payload)
		return e
	})
}
func (s *Store) MemberBatch(ctx context.Context, instance, operation string) (out string, found bool, err error) {
	if identifiers(instance, operation) != nil {
		return "", false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT batch FROM ex_batch_members WHERE instance=? AND operation=?", instance, operation)
		if e == nil && r != nil {
			out, found = r[0].(string), true
		}
		return e
	})
	return
}
func (s *Store) BatchSelection(ctx context.Context, instance, batch string) (out any, found bool, err error) {
	if identifiers(instance, batch) != nil {
		return nil, false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT evidence FROM ex_batch_selection WHERE instance=? AND batch=?", instance, batch)
		if e != nil || r == nil {
			return e
		}
		out, e = decoded(r[0].(string))
		found = e == nil
		return e
	})
	return
}
func (s *Store) BatchMemberRows(ctx context.Context, instance, batch string) (out []WithdrawalRecord, err error) {
	if identifiers(instance, batch) != nil {
		return nil, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		p, e := tx.Query("SELECT operation FROM ex_batch_members WHERE instance=? AND batch=? ORDER BY operation", 500, instance, batch)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		for _, r := range p.Rows {
			row, found, e := withdrawalRow(tx, instance, r[0].(string))
			if e != nil {
				return e
			}
			if !found {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			out = append(out, row)
		}
		return nil
	})
	return
}
func (s *Store) syncBatchMembers(tx *sqlite.Tx, instance, batch, state string) error {
	p, e := tx.Query("SELECT operation FROM ex_batch_members WHERE instance=? AND batch=?", 500, instance, batch)
	if e != nil {
		return e
	}
	if p.More {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if len(p.Rows) == 0 || !slices.Contains([]string{"SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"}, state) {
		return nil
	}
	row, found, e := withdrawalRow(tx, instance, batch)
	if e != nil {
		return e
	}
	if !found {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	approved, e := row.Approved()
	if e != nil {
		return e
	}
	members, e := approvedMembers(approved)
	if e != nil {
		return e
	}
	weights := make([]FeeMember, 0, len(members))
	limits := map[string]int64{}
	for _, m := range members {
		units, e := number(m["units"])
		if e != nil {
			return e
		}
		a, e := amounts.New(units)
		if e != nil {
			return e
		}
		operation := m["operation_id"].(string)
		weights = append(weights, FeeMember{operation, a})
		maximum, e := number(m["maximum_network_fee"])
		if e != nil {
			return e
		}
		limits[operation] = maximum
	}
	method := "proportional"
	if v, exists := approved["fee_allocation"]; exists {
		var ok bool
		method, ok = v.(string)
		if !ok {
			return invalid()
		}
	}
	fee := amounts.Amount{}
	if row.fee != nil {
		fee, e = amounts.New(*row.fee)
		if e != nil {
			return e
		}
	}
	shares, e := AllocateNetworkFee(fee, weights, method)
	if e != nil {
		return e
	}
	for operation, share := range shares {
		if share.Units() > limits[operation] {
			return financial(sdk.SPENDING_LIMIT_EXCEEDED)
		}
	}
	mapped := map[string]any{}
	if row.mapping != "" {
		v, e := decoded(row.mapping)
		if e != nil {
			return e
		}
		list, ok := v.([]any)
		if !ok {
			return invalid()
		}
		for _, entry := range list {
			m, ok := entry.(map[string]any)
			if !ok {
				return invalid()
			}
			operation, ok := m["operation_id"].(string)
			if !ok {
				return invalid()
			}
			if _, exists := mapped[operation]; exists {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			mapped[operation] = m
		}
	}
	for _, record := range p.Rows {
		operation := record[0].(string)
		before, found, e := withdrawalRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if !found {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		mapping := []any{}
		if v, exists := mapped[operation]; exists {
			mapping = append(mapping, v)
		}
		payload, e := Canonical(mapping)
		if e != nil {
			return e
		}
		share, exists := shares[operation]
		if !exists {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if _, e = tx.Exec("UPDATE ex_withdrawals SET state=?,txid=?,wtxid=?,submission=?,mapping=?,fee=? WHERE instance=? AND operation=?", state, nullable(row.txid), nullable(row.wtxid), nullable(row.submission), payload, share.Units(), instance, operation); e != nil {
			return e
		}
		if e = withdrawalHistory(tx, instance, operation, before.state, state); e != nil {
			return e
		}
		if state == "SUBMITTED" || state == "CONFIRMED" {
			financialState := "PENDING"
			if state == "CONFIRMED" {
				financialState = "SETTLED"
			}
			if _, e = tx.Exec("UPDATE ex_financial_ops SET state=?,txid=?,network_fee=? WHERE instance=? AND id=?", financialState, nullable(row.txid), share.Units(), instance, operation); e != nil {
				return e
			}
			if e = releaseFinancialEpoch(tx, instance, operation); e != nil {
				return e
			}
		} else {
			if _, e = tx.Exec("UPDATE ex_financial_ops SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND id=?", instance, operation); e != nil {
				return e
			}
		}
	}
	return nil
}
