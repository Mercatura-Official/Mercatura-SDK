// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// WithdrawalRecord retains original immutable approval and signing/submission
// artifacts across holds, restart and worker fencing. Accessors return copies.
type WithdrawalRecord struct {
	operation, approved, state, owner, inputs, raw, mapping, txid, wtxid, submission string
	reserved                                                                         int64
	fee                                                                              *int64
	change                                                                           *int64
}

func (w WithdrawalRecord) OperationID() string               { return w.operation }
func (w WithdrawalRecord) State() string                     { return w.state }
func (w WithdrawalRecord) Approved() (map[string]any, error) { return asMap(w.approved) }
func (w WithdrawalRecord) Inputs() (any, error) {
	if w.inputs == "" {
		return nil, nil
	}
	return decoded(w.inputs)
}
func (w WithdrawalRecord) Mapping() (any, error) {
	if w.mapping == "" {
		return nil, nil
	}
	return decoded(w.mapping)
}
func (w WithdrawalRecord) SignedOrConstructedBytes() string { return w.raw }
func (w WithdrawalRecord) TxID() string                     { return w.txid }
func (w WithdrawalRecord) WitnessTxID() string              { return w.wtxid }
func (w WithdrawalRecord) SubmissionOperationID() string    { return w.submission }
func (w WithdrawalRecord) ReservedUnits() int64             { return w.reserved }
func (w WithdrawalRecord) NetworkFee() (amounts.Amount, bool, error) {
	if w.fee == nil {
		return amounts.Amount{}, false, nil
	}
	v, e := amounts.New(*w.fee)
	return v, true, e
}
func (w WithdrawalRecord) ChangePosition() (int64, bool) {
	if w.change == nil {
		return 0, false
	}
	return *w.change, true
}
func (w WithdrawalRecord) String() string   { return "ExchangeWithdrawal([CONTENTS REDACTED])" }
func (w WithdrawalRecord) GoString() string { return w.String() }
func withdrawalRow(tx *sqlite.Tx, instance, operation string) (w WithdrawalRecord, found bool, err error) {
	r, e := one(tx, "SELECT operation,approved,state,owner,inputs,reserved_units,raw,fee,change_position,mapping,txid,wtxid,submission FROM ex_withdrawals WHERE instance=? AND operation=?", instance, operation)
	if e != nil || r == nil {
		return w, false, e
	}
	if len(r) != 13 {
		return w, false, invalid()
	}
	targets := map[int]*string{0: &w.operation, 1: &w.approved, 2: &w.state, 3: &w.owner, 4: &w.inputs, 6: &w.raw, 9: &w.mapping, 10: &w.txid, 11: &w.wtxid, 12: &w.submission}
	for i, target := range targets {
		if r[i] != nil {
			v, ok := r[i].(string)
			if !ok {
				return w, false, invalid()
			}
			*target = v
		}
	}
	var ok bool
	w.reserved, ok = r[5].(int64)
	if !ok || w.reserved < 0 {
		return w, false, invalid()
	}
	for i, target := range map[int]**int64{7: &w.fee, 8: &w.change} {
		if r[i] != nil {
			v, ok := r[i].(int64)
			if !ok {
				return w, false, invalid()
			}
			*target = &v
		}
	}
	if _, e = w.Approved(); e != nil {
		return w, false, e
	}
	for _, text := range []string{w.inputs, w.mapping} {
		if text != "" {
			if _, e = decoded(text); e != nil {
				return w, false, e
			}
		}
	}
	return w, true, nil
}
func withdrawalOwner(row WithdrawalRecord, claim OperationClaim, expected []string) error {
	if !tokenPattern.MatchString(claim.token) || row.operation != claim.operation || !slices.Contains(expected, row.state) || row.owner != claimOwner(claim.token) {
		return financial(sdk.DUPLICATE_OPERATION)
	}
	return nil
}
func withdrawalHistory(tx *sqlite.Tx, instance, operation, previous, current string) error {
	_, e := tx.Exec("INSERT INTO ex_withdrawal_history(instance,operation,previous,current,timestamp) VALUES (?,?,?,?,?)", instance, operation, nullable(previous), current, time.Now().Unix())
	return e
}
func (s *Store) Withdrawal(ctx context.Context, instance, operation string) (out WithdrawalRecord, found bool, err error) {
	if identifiers(instance, operation) != nil {
		return out, false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		out, found, e = withdrawalRow(tx, instance, operation)
		return e
	})
	return
}
func (s *Store) BindWithdrawalSettings(ctx context.Context, instance string, settings any) error {
	return s.bindPolicy(ctx, "ex_withdrawal_settings", "settings", instance, "", settings)
}

// AuthorizeWithdrawal records a controller-approved immutable intent. This
// storage transition dispatches no RPC and cannot bypass the typed spending gates.
func (s *Store) AuthorizeWithdrawal(ctx context.Context, instance, operation string, approved any) (out WithdrawalRecord, err error) {
	if identifiers(instance, operation) != nil {
		return out, invalid()
	}
	payload, e := Canonical(approved)
	if e != nil {
		return out, e
	}
	if _, e = asMap(payload); e != nil {
		return out, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		f, found, e := financialRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if !found || f.kind != "WITHDRAWAL" && f.kind != "WITHDRAWAL_BATCH" || f.state != "PENDING" {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		prior, found, e := withdrawalRow(tx, instance, operation)
		if e != nil {
			return e
		}
		if found {
			if prior.approved != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			out = prior
			return nil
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
func (s *Store) ClaimWithdrawal(ctx context.Context, instance, operation string) (claim OperationClaim, err error) {
	if identifiers(instance, operation) != nil {
		return claim, invalid()
	}
	token, e := newToken()
	if e != nil {
		return claim, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireExecution(tx, instance); e != nil {
			return e
		}
		r, e := tx.Exec("UPDATE ex_withdrawals SET state='CLAIMED',owner=? WHERE instance=? AND operation=? AND state='AUTHORIZED'", claimOwner(token), instance, operation)
		if e != nil {
			return e
		}
		if r.Changes != 1 {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		return withdrawalHistory(tx, instance, operation, "AUTHORIZED", "CLAIMED")
	})
	if err == nil {
		claim = OperationClaim{operation, token}
	}
	return
}

// InputCandidate contains independently verified spendable previous-output
// evidence. Storage enforces uniqueness and ownership of the financial claim;
// controllers still verify current Core eligibility before construction/signing.
type InputCandidate struct {
	TxID   string
	Vout   uint32
	Amount amounts.Amount
	Script string
}

func (c InputCandidate) record() (map[string]any, error) {
	if _, e := id.ParseTransactionID(c.TxID); e != nil {
		return nil, e
	}
	script, e := hex.DecodeString(c.Script)
	if e != nil || len(script) != 34 || hex.EncodeToString(script) != c.Script || c.Amount.Units() == 0 {
		return nil, invalid()
	}
	return map[string]any{"txid": c.TxID, "vout": c.Vout, "units": c.Amount.Units(), "script": c.Script}, nil
}
func candidateRecords(candidates []InputCandidate) ([]any, error) {
	if len(candidates) > 1000 {
		return nil, invalid()
	}
	seen := map[string]bool{}
	out := make([]any, 0, len(candidates))
	for _, c := range candidates {
		m, e := c.record()
		if e != nil {
			return nil, e
		}
		key := fmtPoint(c.TxID, c.Vout)
		if seen[key] {
			return nil, financial(sdk.DUPLICATE_INPUT)
		}
		seen[key] = true
		out = append(out, m)
	}
	return out, nil
}
func fmtPoint(txid string, index uint32) string {
	return txid + ":" + strconv.FormatUint(uint64(index), 10)
}
func candidateAvailable(tx *sqlite.Tx, genesis string, c InputCandidate) (bool, error) {
	r, e := one(tx, "SELECT 1 FROM ex_custody_addresses WHERE genesis=? AND script=?", genesis, c.Script)
	if e != nil || r != nil {
		return false, e
	}
	r, e = one(tx, "SELECT 1 FROM ex_input_reservations WHERE genesis=? AND txid=? AND vout=?", genesis, c.TxID, c.Vout)
	return r == nil, e
}
func (s *Store) UnreservedCandidates(ctx context.Context, genesis string, candidates []InputCandidate) (out []InputCandidate, err error) {
	if _, e := id.ParseHash256(genesis); e != nil {
		return nil, e
	}
	candidates = slices.Clone(candidates)
	if _, e := candidateRecords(candidates); e != nil {
		return nil, e
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for _, c := range candidates {
			ok, e := candidateAvailable(tx, genesis, c)
			if e != nil {
				return e
			}
			if ok {
				out = append(out, c)
			}
		}
		return nil
	})
	return
}
func (s *Store) ReserveWithdrawal(ctx context.Context, instance string, claim OperationClaim, candidates []InputCandidate, required, aggregateLimit amounts.Amount) (out WithdrawalRecord, err error) {
	return s.reserveInputs(ctx, instance, claim, candidates, required, aggregateLimit, false)
}
func (s *Store) ReserveExactInputs(ctx context.Context, instance string, claim OperationClaim, candidates []InputCandidate, aggregateLimit amounts.Amount) (out WithdrawalRecord, err error) {
	return s.reserveInputs(ctx, instance, claim, candidates, amounts.Amount{}, aggregateLimit, true)
}
func (s *Store) reserveInputs(ctx context.Context, instance string, claim OperationClaim, candidates []InputCandidate, required, aggregateLimit amounts.Amount, exact bool) (out WithdrawalRecord, err error) {
	if identifiers(instance, claim.operation) != nil || !tokenPattern.MatchString(claim.token) || !exact && required.Units() == 0 || aggregateLimit.Units() < required.Units() {
		return out, invalid()
	}
	candidates = slices.Clone(candidates)
	records, e := candidateRecords(candidates)
	if e != nil {
		return out, e
	}
	if exact && len(candidates) == 0 {
		return out, invalid()
	}
	if !exact {
		sort.Slice(candidates, func(i, j int) bool {
			a, b := candidates[i], candidates[j]
			if a.Amount != b.Amount {
				return a.Amount.Units() > b.Amount.Units()
			}
			if a.TxID != b.TxID {
				return a.TxID < b.TxID
			}
			return a.Vout < b.Vout
		})
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireExecution(tx, instance); e != nil {
			return e
		}
		row, _, e := withdrawalRow(tx, instance, claim.operation)
		if e != nil {
			return e
		}
		if e = withdrawalOwner(row, claim, []string{"CLAIMED"}); e != nil {
			return e
		}
		approved, e := row.Approved()
		if e != nil {
			return e
		}
		genesis, ok := approved["genesis"].(string)
		if !ok {
			return invalid()
		}
		if _, e = id.ParseHash256(genesis); e != nil {
			return e
		}
		if exact {
			if approved["purpose"] != "TREASURY_IN" {
				return financial(sdk.INVALID_TRANSACTION_BALANCE)
			}
			units, e := number(approved["units"])
			if e != nil {
				return e
			}
			maximum, e := number(approved["maximum_network_fee"])
			if e != nil {
				return e
			}
			payout, e := amounts.New(units)
			if e != nil {
				return e
			}
			fee, e := amounts.New(maximum)
			if e != nil {
				return e
			}
			required, e = payout.Add(fee)
			if e != nil {
				return e
			}
		}
		selected := make([]InputCandidate, 0)
		total := amounts.Amount{}
		for _, candidate := range candidates {
			available, e := candidateAvailable(tx, genesis, candidate)
			if exact {
				reservation, probeError := one(tx, "SELECT 1 FROM ex_input_reservations WHERE genesis=? AND txid=? AND vout=?", genesis, candidate.TxID, candidate.Vout)
				available, e = reservation == nil, probeError
			}
			if e != nil {
				return e
			}
			if !available {
				if exact {
					return financial(sdk.DUPLICATE_OPERATION)
				}
				continue
			}
			selected = append(selected, candidate)
			total, e = total.Add(candidate.Amount)
			if e != nil {
				return e
			}
			if !exact && total.Units() >= required.Units() {
				break
			}
		}
		minimum := required.Units()
		if exact {
			minimum, e = number(approved["units"])
			if e != nil {
				return e
			}
		}
		if total.Units() < minimum {
			return financial(sdk.INVALID_TRANSACTION_BALANCE)
		}
		reserved, e := integer(tx, "SELECT coalesce(sum(reserved_units),0) FROM ex_withdrawals WHERE instance=? AND reserved_units>0", instance)
		if e != nil {
			return e
		}
		if reserved < 0 || reserved > aggregateLimit.Units() || required.Units() > aggregateLimit.Units()-reserved {
			return financial(sdk.SPENDING_LIMIT_EXCEEDED)
		}
		for _, candidate := range selected {
			if _, e = tx.Exec("INSERT INTO ex_input_reservations VALUES (?,?,?,?,?)", genesis, candidate.TxID, candidate.Vout, instance, claim.operation); e != nil {
				return e
			}
		}
		if !exact {
			records, e = candidateRecords(selected)
			if e != nil {
				return e
			}
		}
		payload, e := Canonical(records)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_withdrawals SET state='RESERVED',inputs=?,reserved_units=? WHERE instance=? AND operation=?", payload, required.Units(), instance, claim.operation); e != nil {
			return e
		}
		if e = withdrawalHistory(tx, instance, claim.operation, "CLAIMED", "RESERVED"); e != nil {
			return e
		}
		out, _, e = withdrawalRow(tx, instance, claim.operation)
		return e
	})
	return
}

// WithdrawalUpdate has a closed field set. Nil retains prior evidence. Complete
// original signed bytes cannot be replaced after SIGNED, including during recovery.
type WithdrawalUpdate struct {
	Raw, TxID, WitnessTxID, Submission *string
	Fee                                *amounts.Amount
	ChangePosition                     *int64
	Mapping                            any
}

var withdrawalTransitions = map[string][]string{"RESERVED": {"CONSTRUCTED"}, "CONSTRUCTED": {"FUNDED"}, "FUNDED": {"SIGNED"}, "SIGNED": {"VALIDATED"}, "VALIDATED": {"SUBMISSION_PREPARED"}, "SUBMISSION_PREPARED": {"SUBMITTED", "CONFIRMED"}, "SUBMITTED": {"CONFIRMED"}, "RECONCILIATION_REQUIRED": {"SUBMITTED", "CONFIRMED"}}

func (s *Store) TransitionWithdrawal(ctx context.Context, instance string, claim OperationClaim, expected []string, current string, update WithdrawalUpdate) (out WithdrawalRecord, err error) {
	if identifiers(instance, claim.operation) != nil || len(expected) < 1 || len(expected) > 10 {
		return out, invalid()
	}
	expected = slices.Clone(expected)
	for _, state := range expected {
		if !slices.Contains(withdrawalTransitions[state], current) {
			return out, invalid()
		}
	}
	if update.Raw != nil {
		if len(*update.Raw) < 1 || len(*update.Raw) > 16<<20 || len(*update.Raw)%2 != 0 {
			return out, invalid()
		}
		raw, e := hex.DecodeString(*update.Raw)
		if e != nil || hex.EncodeToString(raw) != *update.Raw {
			return out, invalid()
		}
	}
	for _, hash := range []*string{update.TxID, update.WitnessTxID} {
		if hash != nil {
			if _, e := id.ParseHash256(*hash); e != nil {
				return out, e
			}
		}
	}
	if update.Submission != nil && identifiers(*update.Submission) != nil {
		return out, invalid()
	}
	if update.ChangePosition != nil && (*update.ChangePosition < -1 || *update.ChangePosition >= 1000) {
		return out, invalid()
	}
	mapping := ""
	if update.Mapping != nil {
		var e error
		mapping, e = Canonical(update.Mapping)
		if e != nil {
			return out, e
		}
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if current != "SUBMITTED" && current != "CONFIRMED" {
			if e := requireExecution(tx, instance); e != nil {
				return e
			}
		}
		row, _, e := withdrawalRow(tx, instance, claim.operation)
		if e != nil {
			return e
		}
		if e = withdrawalOwner(row, claim, expected); e != nil {
			return e
		}
		if update.Raw != nil && row.state != "RESERVED" && row.state != "CONSTRUCTED" && row.state != "FUNDED" && *update.Raw != row.raw {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		// Once signed, transaction identity, fee, recipient mapping and change
		// evidence remain bound to those original bytes across every later state.
		if update.TxID != nil && row.txid != "" && *update.TxID != row.txid || update.WitnessTxID != nil && row.wtxid != "" && *update.WitnessTxID != row.wtxid || update.Submission != nil && row.submission != "" && *update.Submission != row.submission {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if row.txid != "" {
			if update.Fee != nil && (row.fee == nil || update.Fee.Units() != *row.fee) || update.ChangePosition != nil && (row.change == nil || *update.ChangePosition != *row.change) || mapping != "" && mapping != row.mapping {
				return financial(sdk.DUPLICATE_OPERATION)
			}
		}
		assignments := []string{"state=?"}
		values := []any{current}
		for _, field := range []struct {
			name  string
			value *string
		}{{"raw", update.Raw}, {"txid", update.TxID}, {"wtxid", update.WitnessTxID}, {"submission", update.Submission}} {
			if field.value != nil {
				assignments = append(assignments, field.name+"=?")
				values = append(values, *field.value)
			}
		}
		if update.Fee != nil {
			assignments = append(assignments, "fee=?")
			values = append(values, update.Fee.Units())
		}
		if update.ChangePosition != nil {
			assignments = append(assignments, "change_position=?")
			values = append(values, *update.ChangePosition)
		}
		if mapping != "" {
			assignments = append(assignments, "mapping=?")
			values = append(values, mapping)
		}
		values = append(values, instance, claim.operation)
		if _, e = tx.Exec("UPDATE ex_withdrawals SET "+strings.Join(assignments, ",")+" WHERE instance=? AND operation=?", values...); e != nil {
			return e
		}
		if e = withdrawalHistory(tx, instance, claim.operation, row.state, current); e != nil {
			return e
		}
		if current == "SUBMITTED" || current == "CONFIRMED" {
			txid, fee := row.txid, row.fee
			if update.TxID != nil {
				txid = *update.TxID
			}
			if update.Fee != nil {
				v := update.Fee.Units()
				fee = &v
			}
			if txid == "" || fee == nil {
				return financial(sdk.RECONCILIATION_REQUIRED)
			}
			state := "PENDING"
			if current == "CONFIRMED" {
				state = "SETTLED"
			}
			if _, e = tx.Exec("UPDATE ex_financial_ops SET txid=?,network_fee=?,state=? WHERE instance=? AND id=?", txid, *fee, state, instance, claim.operation); e != nil {
				return e
			}
			if e = releaseFinancialEpoch(tx, instance, claim.operation); e != nil {
				return e
			}
		}
		if current == "CONFIRMED" {
			if _, e = tx.Exec("UPDATE ex_withdrawals SET reserved_units=0 WHERE instance=? AND operation=?", instance, claim.operation); e != nil {
				return e
			}
		}
		if e = s.syncBatchMembers(tx, instance, claim.operation, current); e != nil {
			return e
		}
		out, _, e = withdrawalRow(tx, instance, claim.operation)
		return e
	})
	return
}
func (s *Store) HoldWithdrawal(ctx context.Context, instance string, claim OperationClaim) error {
	if identifiers(instance, claim.operation) != nil {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, _, e := withdrawalRow(tx, instance, claim.operation)
		if e != nil {
			return e
		}
		if e = withdrawalOwner(row, claim, []string{"CLAIMED", "RESERVED", "CONSTRUCTED", "FUNDED", "SIGNED", "VALIDATED", "SUBMISSION_PREPARED", "SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"}); e != nil {
			return e
		}
		if row.state != "RECONCILIATION_REQUIRED" {
			if _, e = tx.Exec("UPDATE ex_withdrawals SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND operation=?", instance, claim.operation); e != nil {
				return e
			}
			if e = withdrawalHistory(tx, instance, claim.operation, row.state, "RECONCILIATION_REQUIRED"); e != nil {
				return e
			}
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND id=?", instance, claim.operation); e != nil {
			return e
		}
		return s.syncBatchMembers(tx, instance, claim.operation, "RECONCILIATION_REQUIRED")
	})
}

// RecoverSubmissionClaim rotates worker ownership into reconciliation only. It
// never expires a claim, releases inputs or authorizes rebroadcast/reconstruction.
func (s *Store) RecoverSubmissionClaim(ctx context.Context, instance string, observed WithdrawalRecord) (claim OperationClaim, err error) {
	if identifiers(instance, observed.operation) != nil || !slices.Contains([]string{"SUBMISSION_PREPARED", "SUBMITTED", "CONFIRMED", "RECONCILIATION_REQUIRED"}, observed.state) || observed.submission == "" || observed.txid == "" || observed.wtxid == "" || observed.raw == "" || observed.owner == "" {
		return claim, financial(sdk.RECONCILIATION_REQUIRED)
	}
	token, e := newToken()
	if e != nil {
		return claim, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		changed, e := tx.Exec("UPDATE ex_withdrawals SET owner=?,state='RECONCILIATION_REQUIRED' WHERE instance=? AND operation=? AND owner=? AND state=? AND txid=? AND wtxid=? AND submission=? AND raw=?", claimOwner(token), instance, observed.operation, observed.owner, observed.state, observed.txid, observed.wtxid, observed.submission, observed.raw)
		if e != nil {
			return e
		}
		if changed.Changes != 1 {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if e = withdrawalHistory(tx, instance, observed.operation, observed.state, "RECONCILIATION_REQUIRED"); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND id=?", instance, observed.operation); e != nil {
			return e
		}
		return s.syncBatchMembers(tx, instance, observed.operation, "RECONCILIATION_REQUIRED")
	})
	if err == nil {
		claim = OperationClaim{observed.operation, token}
	}
	return
}

// ConfirmWithdrawalObservation releases an accounting epoch after controllers
// independently reverify the unchanged original signed submission on Core.
func (s *Store) ConfirmWithdrawalObservation(ctx context.Context, instance string, claim OperationClaim, state string) (out WithdrawalRecord, err error) {
	if identifiers(instance, claim.operation) != nil || state != "SUBMITTED" && state != "CONFIRMED" {
		return out, invalid()
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, _, e := withdrawalRow(tx, instance, claim.operation)
		if e != nil {
			return e
		}
		if e = withdrawalOwner(row, claim, []string{state}); e != nil {
			return e
		}
		if row.submission == "" || row.txid == "" || row.raw == "" {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		if e = releaseFinancialEpoch(tx, instance, claim.operation); e != nil {
			return e
		}
		p, e := tx.Query("SELECT operation FROM ex_batch_members WHERE instance=? AND batch=?", 500, instance, claim.operation)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		for _, r := range p.Rows {
			if e = releaseFinancialEpoch(tx, instance, r[0].(string)); e != nil {
				return e
			}
		}
		out = row
		return nil
	})
	return
}
func (s *Store) CancelWithdrawal(ctx context.Context, instance string, claim OperationClaim) error {
	if identifiers(instance, claim.operation) != nil {
		return invalid()
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, _, e := withdrawalRow(tx, instance, claim.operation)
		if e != nil {
			return e
		}
		if e = withdrawalOwner(row, claim, []string{"CLAIMED", "RESERVED", "CONSTRUCTED", "FUNDED", "SIGNED", "VALIDATED"}); e != nil {
			return e
		}
		if row.submission != "" {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		if _, e = tx.Exec("UPDATE ex_withdrawals SET state='CANCELLED',reserved_units=0 WHERE instance=? AND operation=?", instance, claim.operation); e != nil {
			return e
		}
		if _, e = tx.Exec("DELETE FROM ex_input_reservations WHERE instance=? AND operation=?", instance, claim.operation); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE ex_financial_ops SET state='CANCELLED' WHERE instance=? AND id=?", instance, claim.operation); e != nil {
			return e
		}
		approved, e := row.Approved()
		if e != nil {
			return e
		}
		if approved["purpose"] == "CONSOLIDATION" && approved["wallet_alias"] != approved["target_alias"] {
			receipt, e := internalReceiptID(instance, claim.operation)
			if e != nil {
				return e
			}
			target, found, e := financialRow(tx, instance, receipt)
			if e != nil {
				return e
			}
			if !found || target.kind != "INTERNAL_RECEIPT" || target.txid != "" {
				return financial(sdk.RECONCILIATION_REQUIRED)
			}
			if _, e = tx.Exec("UPDATE ex_financial_ops SET state='CANCELLED' WHERE instance=? AND id=?", instance, receipt); e != nil {
				return e
			}
		}
		if e = withdrawalHistory(tx, instance, claim.operation, row.state, "CANCELLED"); e != nil {
			return e
		}
		p, e := tx.Query("SELECT operation FROM ex_batch_members WHERE instance=? AND batch=?", 500, instance, claim.operation)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		for _, r := range p.Rows {
			if _, e = tx.Exec("UPDATE ex_withdrawals SET state='AUTHORIZED' WHERE instance=? AND operation=?", instance, r[0]); e != nil {
				return e
			}
			if e = withdrawalHistory(tx, instance, r[0].(string), "BATCHED", "AUTHORIZED"); e != nil {
				return e
			}
		}
		_, e = tx.Exec("DELETE FROM ex_batch_members WHERE instance=? AND batch=?", instance, claim.operation)
		return e
	})
}
func internalReceiptID(instance, operation string) (string, error) {
	digest, e := recordDigest([]any{instance, operation})
	return "sdk4-internal-" + digest, e
}

// RecoveryRecord is a bounded review, never evidence that an uncertain submission
// failed. Claim rotation requires the complete observed original withdrawal.
type RecoveryRecord struct {
	OperationID, Kind, FinancialState, ExecutionState, TxID              string
	SubmissionEvidencePresent, SignedArtifactPresent, WorkerClaimPresent bool
	ReservedUnits                                                        int64
}
type RecoveryPage struct {
	Records   []RecoveryRecord
	NextAfter string
}

func (s *Store) RecoveryPage(ctx context.Context, instance, alias, after string, limit int) (out RecoveryPage, err error) {
	if identifiers(instance, alias) != nil || after != "" && identifiers(after) != nil || limit < 1 || limit > s.Policy().MaximumPageSize() {
		return out, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		p, e := tx.Query("SELECT f.id,f.kind,f.state,w.state,w.txid,w.submission IS NOT NULL,w.raw IS NOT NULL,w.owner IS NOT NULL,coalesce(w.reserved_units,0) FROM ex_financial_ops AS f INDEXED BY ex_financial_wallet LEFT JOIN ex_withdrawals AS w ON w.instance=f.instance AND w.operation=f.id WHERE f.instance=? AND f.alias=? AND f.id>? ORDER BY f.id LIMIT ?", limit+1, instance, alias, after, limit+1)
		if e != nil {
			return e
		}
		for _, r := range p.Rows[:min(limit, len(p.Rows))] {
			record := RecoveryRecord{OperationID: r[0].(string), Kind: r[1].(string), FinancialState: r[2].(string), SubmissionEvidencePresent: r[5] == int64(1), SignedArtifactPresent: r[6] == int64(1), WorkerClaimPresent: r[7] == int64(1), ReservedUnits: r[8].(int64)}
			if r[3] != nil {
				record.ExecutionState = r[3].(string)
			}
			if r[4] != nil {
				record.TxID = r[4].(string)
			}
			out.Records = append(out.Records, record)
		}
		if len(p.Rows) > limit {
			out.NextAfter = out.Records[len(out.Records)-1].OperationID
		}
		return nil
	})
	return
}
