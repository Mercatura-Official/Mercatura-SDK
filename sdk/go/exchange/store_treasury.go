// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
)

func selectedFields(record map[string]any, keys ...string) (map[string]any, error) {
	out := map[string]any{}
	for _, key := range keys {
		v, exists := record[key]
		if !exists {
			return nil, invalid()
		}
		out[key] = v
	}
	return out, nil
}
func (s *Store) AuthorizeInternalTransfer(ctx context.Context, instance, operation string, approved any) (out WithdrawalRecord, err error) {
	if identifiers(instance, operation) != nil {
		return out, invalid()
	}
	payload, e := Canonical(approved)
	if e != nil {
		return out, e
	}
	m, e := asMap(payload)
	if e != nil {
		return out, e
	}
	source, ok := m["wallet_alias"].(string)
	if !ok {
		return out, invalid()
	}
	target, ok := m["target_alias"].(string)
	if !ok || identifiers(source, target) != nil {
		return out, invalid()
	}
	charge, e := number(m["customer_charge"])
	if e != nil || charge != 0 || m["purpose"] != "CONSOLIDATION" {
		return out, invalid()
	}
	units, e := validatedAmount(m["units"])
	if e != nil || units == 0 {
		return out, invalid()
	}
	details, e := selectedFields(m, "purpose", "genesis", "node", "wallet_alias", "target_alias", "destination", "script", "units", "maximum_network_fee")
	if e != nil {
		return out, e
	}
	scheduled := false
	if value, exists := m["scheduled"]; exists {
		scheduled, ok = value.(bool)
		if !ok {
			return out, invalid()
		}
	}
	deadline, interval := int64(0), int64(0)
	if scheduled {
		deadline, e = number(m["not_before"])
		if e != nil || deadline < 0 {
			return out, invalid()
		}
		interval, e = number(m["schedule_interval_seconds"])
		if e != nil || interval < 0 || interval > 31536000 {
			return out, invalid()
		}
	}
	type intent struct {
		id, alias, kind string
		details         map[string]any
	}
	intents := []intent{{operation, source, "INTERNAL_TRANSFER", details}}
	if source != target {
		receipt, e := internalReceiptID(instance, operation)
		if e != nil {
			return out, e
		}
		intents = append(intents, intent{receipt, target, "INTERNAL_RECEIPT", map[string]any{"source_operation": operation, "source_alias": source, "target_alias": target, "genesis": m["genesis"], "units": m["units"], "script": m["script"]}})
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		anchor, e := one(tx, "SELECT instance,alias,address FROM ex_internal_anchors WHERE genesis=? AND script=?", m["genesis"], m["script"])
		if e != nil {
			return e
		}
		if len(anchor) != 3 || anchor[0] != instance || anchor[1] != target || anchor[2] != m["destination"] {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		prior, found, e := withdrawalRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if found && prior.approved != payload {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if scheduled {
			job, e := one(tx, "SELECT alias,not_before FROM ex_consolidation_jobs WHERE instance=? AND operation=?", instance, operation)
			if e != nil {
				return e
			}
			if found {
				if len(job) != 2 || job[0] != source || job[1] != deadline {
					return financial(sdk.FINANCIAL_READINESS_FAILED)
				}
			} else {
				last, e := one(tx, "SELECT not_before FROM ex_consolidation_jobs WHERE instance=? AND alias=? ORDER BY not_before DESC LIMIT 1", instance, source)
				if e != nil {
					return e
				}
				if last != nil {
					previous, ok := last[0].(int64)
					if !ok || previous < 0 || previous > math.MaxInt64-interval || deadline < previous+interval {
						return financial(sdk.DUPLICATE_OPERATION)
					}
				}
				n, e := integer(tx, "SELECT count(*) FROM ex_consolidation_jobs INDEXED BY ex_consolidation_due WHERE instance=? AND alias=? AND pending=1", instance, source)
				if e != nil {
					return e
				}
				if n >= int64(s.state.policy.limits.batch) {
					return financial(sdk.STORAGE_ERROR)
				}
			}
		}
		for _, intent := range intents {
			old, exists, e := financialRow(tx, instance, intent.id)
			if e != nil {
				return e
			}
			terms, e := Canonical(intent.details)
			if e != nil {
				return e
			}
			if exists {
				if old.alias != intent.alias || old.kind != intent.kind || old.details != terms || old.charge.Units() != 0 {
					return financial(sdk.DUPLICATE_OPERATION)
				}
			} else {
				if found {
					return financial(sdk.FINANCIAL_READINESS_FAILED)
				}
				alias, e := one(tx, "SELECT 1 FROM ex_credit_aliases WHERE instance=? AND id=?", instance, intent.id)
				if e != nil {
					return e
				}
				if alias != nil {
					return financial(sdk.DUPLICATE_OPERATION)
				}
				if e = s.capacity(tx, "ex_financial_ops"); e != nil {
					return e
				}
				var proof any
				if intent.kind == "INTERNAL_TRANSFER" && source == target {
					proof, e = Canonical(map[string]any{"same_wallet": true})
					if e != nil {
						return e
					}
				}
				if _, e = tx.Exec("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state,receipt) VALUES (?,?,?,?,?,'PENDING',?)", instance, intent.id, intent.alias, intent.kind, terms, proof); e != nil {
					return e
				}
			}
		}
		if found {
			out = prior
			return nil
		}
		if _, e = tx.Exec("INSERT INTO ex_withdrawals(instance,operation,approved,state) VALUES (?,?,?,'AUTHORIZED')", instance, operation, payload); e != nil {
			return e
		}
		if scheduled {
			if _, e = tx.Exec("INSERT INTO ex_consolidation_jobs VALUES (?,?,?,?,1)", instance, operation, source, deadline); e != nil {
				return e
			}
		}
		if e = withdrawalHistory(tx, instance, operation, "", "AUTHORIZED"); e != nil {
			return e
		}
		out, _, e = withdrawalRow(tx, instance, operation)
		return e
	})
	return
}
func (s *Store) ConsolidationDeadline(ctx context.Context, instance, alias string) (out int64, found bool, err error) {
	if identifiers(instance, alias) != nil {
		return 0, false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT not_before FROM ex_consolidation_jobs WHERE instance=? AND alias=? ORDER BY not_before DESC LIMIT 1", instance, alias)
		if e != nil || r == nil {
			return e
		}
		var ok bool
		out, ok = r[0].(int64)
		if !ok || out < 0 {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		found = true
		return nil
	})
	return
}
func (s *Store) DueConsolidations(ctx context.Context, instance, alias string, now int64, limit int) (out []string, err error) {
	if identifiers(instance, alias) != nil || now < 0 || limit < 1 || limit > s.Policy().MaximumPageSize() {
		return nil, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		p, e := tx.Query("SELECT operation FROM ex_consolidation_jobs INDEXED BY ex_consolidation_due WHERE instance=? AND alias=? AND pending=1 AND not_before<=? ORDER BY not_before,operation LIMIT ?", limit, instance, alias, now, limit)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			out = append(out, r[0].(string))
		}
		return nil
	})
	return
}

// RecipientReceipt is positive chain/mempool output evidence independently
// verified by a controller. It never infers the recipient from transaction inputs.
type RecipientReceipt struct {
	TxID, Tip, Script, BlockHash string
	Vout                         uint32
	Amount                       amounts.Amount
	Confirmations                int64
}

func (r RecipientReceipt) record(internal bool) (map[string]any, error) {
	if r.Confirmations < 0 || r.Confirmations > math.MaxInt32 {
		return nil, invalid()
	}
	if _, e := id.ParseTransactionID(r.TxID); e != nil {
		return nil, e
	}
	if !internal {
		if _, e := id.ParseBlockHash(r.Tip); e != nil {
			return nil, e
		}
	}
	if r.BlockHash != "" {
		if _, e := id.ParseBlockHash(r.BlockHash); e != nil {
			return nil, e
		}
	}
	script, e := hex.DecodeString(r.Script)
	if e != nil || len(script) != 34 || hex.EncodeToString(script) != r.Script {
		return nil, invalid()
	}
	status := "UNCONFIRMED"
	if r.Confirmations > 0 {
		status = "CONFIRMED"
	}
	out := map[string]any{"units": r.Amount.Units(), "script": r.Script, "vout": r.Vout, "confirmations": r.Confirmations, "status": status}
	if internal {
		out["active_chain"] = r.Confirmations > 0
		out["block_hash"] = nullable(r.BlockHash)
	} else {
		out["txid"] = r.TxID
		out["tip"] = r.Tip
	}
	return out, nil
}
func (s *Store) ObserveInternalReceipt(ctx context.Context, instance string, claim OperationClaim, receipt RecipientReceipt) error {
	if identifiers(instance, claim.operation) != nil {
		return invalid()
	}
	value, e := receipt.record(true)
	if e != nil {
		return e
	}
	payload, e := Canonical(value)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		source, found, e := financialRow(tx, instance, claim.operation)
		if e != nil {
			return e
		}
		row, _, e := withdrawalRow(tx, instance, claim.operation)
		if e != nil {
			return e
		}
		if e = withdrawalOwner(row, claim, []string{"SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"}); e != nil {
			return e
		}
		if !found || source.kind != "INTERNAL_TRANSFER" || row.txid != receipt.TxID || row.submission == "" {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		approved, e := row.Approved()
		if e != nil {
			return e
		}
		units, e := validatedAmount(approved["units"])
		if e != nil {
			return e
		}
		mapping := []any{map[string]any{"operation_id": claim.operation, "vout": receipt.Vout, "units": units, "script": approved["script"]}}
		original, e := row.Mapping()
		if e != nil {
			return e
		}
		if units != receipt.Amount.Units() || approved["script"] != receipt.Script || !sameCanonical(mapping, original) {
			return financial(sdk.INVALID_TRANSACTION_BALANCE)
		}
		target, ok := approved["target_alias"].(string)
		if !ok {
			return invalid()
		}
		if target == source.alias {
			return nil
		}
		operation, e := internalReceiptID(instance, claim.operation)
		if e != nil {
			return e
		}
		saved, found, e := financialRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if !found || saved.alias != target || saved.kind != "INTERNAL_RECEIPT" {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		details, e := saved.Details()
		if e != nil {
			return e
		}
		if details["source_operation"] != claim.operation {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		if saved.txid != "" && saved.txid != receipt.TxID {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		state := "PENDING"
		if receipt.Confirmations > 0 {
			state = "SETTLED"
		}
		if saved.txid == receipt.TxID && saved.receipt == payload && saved.state == state && source.receipt == payload {
			return nil
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET txid=?,receipt=?,state=? WHERE instance=? AND id=?", receipt.TxID, payload, state, instance, operation); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET receipt=? WHERE instance=? AND id=?", payload, instance, claim.operation); e != nil {
			return e
		}
		return releaseFinancialEpoch(tx, instance, operation)
	})
}
func (s *Store) AuthorizeTreasury(ctx context.Context, instance, operation string, approved any) (out WithdrawalRecord, err error) {
	if identifiers(instance, operation) != nil {
		return out, invalid()
	}
	payload, e := Canonical(approved)
	if e != nil {
		return out, e
	}
	m, e := asMap(payload)
	if e != nil {
		return out, e
	}
	alias, ok := m["wallet_alias"].(string)
	if !ok || identifiers(alias) != nil {
		return out, invalid()
	}
	direction, ok := m["direction"].(string)
	if !ok || direction != "HOT_TO_COLD" && direction != "COLD_TO_HOT" {
		return out, invalid()
	}
	purpose := "TREASURY_OUT"
	if direction == "COLD_TO_HOT" {
		purpose = "TREASURY_IN"
	}
	if m["purpose"] != purpose {
		return out, invalid()
	}
	units, e := validatedAmount(m["units"])
	if e != nil || units == 0 {
		return out, invalid()
	}
	charge, e := number(m["customer_charge"])
	if e != nil || charge != 0 {
		return out, invalid()
	}
	details, e := selectedFields(m, "purpose", "direction", "custody_id", "manifest_digest", "genesis", "node", "wallet_alias", "destination", "script", "units", "maximum_network_fee")
	if e != nil {
		return out, e
	}
	detailPayload, e := Canonical(details)
	if e != nil {
		return out, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		profile, e := one(tx, "SELECT digest FROM ex_custody_profiles WHERE instance=? AND id=? AND active=1", instance, m["custody_id"])
		if e != nil {
			return e
		}
		if len(profile) != 1 || profile[0] != m["manifest_digest"] {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		old, found, e := financialRow(tx, instance, operation)
		if e != nil {
			return e
		}
		row, rowFound, e := withdrawalRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if found {
			if old.kind != purpose || old.alias != alias || old.details != detailPayload || !rowFound || row.approved != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			out = row
			return nil
		}
		occupied, e := one(tx, "SELECT 1 FROM ex_credit_aliases WHERE instance=? AND id=?", instance, operation)
		if e != nil {
			return e
		}
		if occupied != nil || rowFound {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if e = s.capacity(tx, "ex_financial_ops"); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state) VALUES (?,?,?,?,?,'PENDING')", instance, operation, alias, purpose, detailPayload); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO ex_withdrawals(instance,operation,approved,state) VALUES (?,?,?,'AUTHORIZED')", instance, operation, payload); e != nil {
			return e
		}
		if e = withdrawalHistory(tx, instance, operation, "", "AUTHORIZED"); e != nil {
			return e
		}
		out, _, e = withdrawalRow(tx, instance, operation)
		return e
	})
	return
}
func (s *Store) RecordTreasuryReceipt(ctx context.Context, instance string, claim OperationClaim, receipt RecipientReceipt) error {
	if identifiers(instance, claim.operation) != nil {
		return invalid()
	}
	value, e := receipt.record(false)
	if e != nil {
		return e
	}
	payload, e := Canonical(value)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, _, e := withdrawalRow(tx, instance, claim.operation)
		if e != nil {
			return e
		}
		if e = withdrawalOwner(row, claim, []string{"SUBMISSION_PREPARED", "SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"}); e != nil {
			return e
		}
		approved, e := row.Approved()
		if e != nil {
			return e
		}
		units, e := validatedAmount(approved["units"])
		if e != nil {
			return e
		}
		expected := []any{map[string]any{"operation_id": claim.operation, "vout": receipt.Vout, "units": units, "script": approved["script"]}}
		mapping, e := row.Mapping()
		if e != nil {
			return e
		}
		if approved["purpose"] != "TREASURY_OUT" && approved["purpose"] != "TREASURY_IN" || row.txid != receipt.TxID || units != receipt.Amount.Units() || approved["script"] != receipt.Script || !sameCanonical(expected, mapping) {
			return financial(sdk.INVALID_TRANSACTION_BALANCE)
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET receipt=? WHERE instance=? AND id=?", payload, instance, claim.operation); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET txid=txid WHERE instance=? AND id=?", instance, claim.operation); e != nil {
			return e
		}
		return releaseFinancialEpoch(tx, instance, claim.operation)
	})
}
