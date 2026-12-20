// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// GroupBalancePolicy bounds one resumable report call, not historical records.
// Zero selects 128 records/member transitions per call.
type GroupBalancePolicy struct{ RecordsPerStep int }

// GroupBalanceSnapshot exposes exact immutable aggregates. Available nil means
// financial completeness is held, even if enumeration has finished.
type GroupBalanceSnapshot struct {
	Scope                                                           string
	Confirmed, Unconfirmed, Immature, Unknown, Conflicted, Reserved amounts.Aggregate
	Available                                                       *amounts.Aggregate
	Height                                                          int64
	BlockHash                                                       *id.BlockHash
	LedgerRevision                                                  int64
	CompleteAtAnchor                                                bool
	State                                                           string
	Processed                                                       int
}

// GroupMonitor retains a database and public provider only, even when created
// from a private group controller. It has no encrypted wallet, seed or secret
// owner. It starts no worker; zero is invalid and all resources are borrowed.
type GroupMonitor struct {
	database *Database
	sync     *Synchronizer
	policy   GroupBalancePolicy
}

func NewGroupMonitor(groups *GroupManager, provider BlockchainProvider, policy GroupBalancePolicy, syncPolicy SyncPolicy) (*GroupMonitor, error) {
	if groups == nil || groups.database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if policy.RecordsPerStep == 0 {
		policy.RecordsPerStep = 128
	}
	if policy.RecordsPerStep < 1 || policy.RecordsPerStep > 16384 || policy.RecordsPerStep > groups.database.Policy().MutationBatch() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	sync, e := NewSynchronizer(groups.database, provider, syncPolicy)
	if e != nil {
		return nil, e
	}
	return &GroupMonitor{groups.database, sync, policy}, nil
}
func (m *GroupMonitor) Step(ctx context.Context) (SyncProgress, error) {
	if m == nil || m.sync == nil {
		return SyncProgress{}, walletError(sdk.INVALID_CONFIGURATION)
	}
	return m.sync.Step(ctx)
}
func (m *GroupMonitor) WalletBalances(ctx context.Context) (BalanceSnapshot, error) {
	if m == nil || m.sync == nil {
		return BalanceSnapshot{}, walletError(sdk.INVALID_CONFIGURATION)
	}
	return m.sync.Balances(ctx)
}

type groupBalanceWork struct {
	scope                                               string
	revision, memberTarget, outputTarget, member, after int64
	done                                                bool
	totals                                              []*big.Int
}

func readGroupBalanceWork(value map[string]any) (groupBalanceWork, error) {
	var w groupBalanceWork
	if value == nil || len(value) != 8 {
		return w, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	var e error
	w.scope, e = cursorString(value, "scope")
	if e != nil {
		return w, e
	}
	for name, target := range map[string]*int64{"ledger_revision": &w.revision, "member_target": &w.memberTarget, "output_target": &w.outputTarget, "member": &w.member, "output_after": &w.after} {
		*target, e = cursorNumber(value, name)
		if e != nil {
			return w, e
		}
	}
	var ok bool
	w.done, ok = value["done"].(bool)
	if !ok || w.after > w.outputTarget || w.member > w.memberTarget {
		return w, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	totals, e := requestMap(value, "totals")
	if e != nil || len(totals) != 7 {
		return w, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	w.totals = make([]*big.Int, 7)
	for i, name := range balanceColumns {
		text, ok := totals[name].(string)
		if !ok || !balanceDecimal.MatchString(text) {
			return w, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		w.totals[i], _ = new(big.Int).SetString(text, 10)
	}
	return w, nil
}
func (w groupBalanceWork) record() map[string]any {
	totals := map[string]any{}
	for i, name := range balanceColumns {
		totals[name] = w.totals[i].String()
	}
	return map[string]any{"scope": w.scope, "ledger_revision": w.revision, "member_target": w.memberTarget, "output_target": w.outputTarget, "member": w.member, "output_after": w.after, "done": w.done, "totals": totals}
}
func groupMemberTarget(tx *sqlite.Tx, group int64, address *GroupAddress) (int64, error) {
	if address != nil {
		r, e := dbOne(tx, "SELECT address_sequence FROM wallet_group_members WHERE address_sequence=? AND group_sequence=?", address.record.Sequence, group)
		if e != nil {
			return 0, e
		}
		if len(r) != 1 {
			return 0, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		return rowNumber(r, 0)
	}
	query := "SELECT coalesce(max(address_sequence),0) FROM wallet_group_members"
	var args []any
	if group > 0 {
		query += " WHERE group_sequence=?"
		args = append(args, group)
	}
	r, e := dbOne(tx, query, args...)
	if e != nil {
		return 0, e
	}
	return rowNumber(r, 0)
}

// Balances advances one durable report for all MercaWeave ownership (group nil),
// one group, or an address in that group. Restart explicitly replaces a stale
// report. Standard PQ balances are separate from the all-MercaWeave report.
func (m *GroupMonitor) Balances(ctx context.Context, group *WalletGroup, address *GroupAddress, restart bool) (GroupBalanceSnapshot, error) {
	result, e := m.balances(ctx, group, address, restart)
	if errors.Is(e, sdk.INVALID_RECOVERY_RECORD) && m != nil && m.database != nil && ctx != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cancel()
		if hold := m.database.atomic(cleanup, true, func(tx *sqlite.Tx) error {
			if _, e := tx.Exec("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1 WHERE singleton=1"); e != nil {
				return e
			}
			return walletAudit(tx, "GROUP_BALANCE_HOLD", map[string]any{"sdk_code": 6008}, nil)
		}); hold != nil {
			return GroupBalanceSnapshot{}, hold
		}
	}
	return result, e
}
func (m *GroupMonitor) balances(ctx context.Context, group *WalletGroup, address *GroupAddress, restart bool) (GroupBalanceSnapshot, error) {
	var zero GroupBalanceSnapshot
	if m == nil || m.database == nil || ctx == nil {
		return zero, walletError(sdk.INVALID_CONFIGURATION)
	}
	identity, e := m.database.Identity()
	if e != nil {
		return zero, e
	}
	scope := "all"
	var current StoredGroup
	if group != nil {
		if group.walletID != identity.WalletID() || group.genesis != identity.Network().GenesisHash() {
			return zero, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		var found bool
		current, found, e = (&groupStore{m.database}).lookup(ctx, group.RecordID())
		if e != nil {
			return zero, e
		}
		if !found {
			return zero, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		scope = current.RecordID
	}
	if address != nil {
		if group == nil || address.walletID != identity.WalletID() || address.genesis != identity.Network().GenesisHash() || address.groupID != current.RecordID {
			return zero, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		scope += fmt.Sprintf(":%d", address.record.Sequence)
	}
	name := "__sdk7_balances:" + scope
	var work groupBalanceWork
	stale := false
	processed := 0
	e = m.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, revision, e := balanceTotals(tx)
		if e != nil {
			return e
		}
		target, e := groupMemberTarget(tx, current.Sequence, address)
		if e != nil {
			return e
		}
		saved, e := internalCheckpoint(tx, name)
		if e != nil {
			return e
		}
		if saved != nil {
			work, e = readGroupBalanceWork(saved)
			if e != nil {
				return e
			}
			if work.scope != scope {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			stale = work.revision != revision || work.memberTarget != target
		}
		if saved == nil || restart {
			r, e := dbOne(tx, "SELECT coalesce(max(sequence),0) FROM wallet_outputs")
			if e != nil {
				return e
			}
			outputTarget, e := rowNumber(r, 0)
			if e != nil {
				return e
			}
			work = groupBalanceWork{scope: scope, revision: revision, memberTarget: target, outputTarget: outputTarget, totals: make([]*big.Int, 7)}
			for i := range work.totals {
				work.totals[i] = new(big.Int)
			}
			stale = false
		}
		if !stale {
			budget := m.policy.RecordsPerStep
			findMember := func(after int64) (int64, error) {
				query := "SELECT address_sequence FROM wallet_group_members WHERE address_sequence>? AND address_sequence<=?"
				args := []any{after, target}
				if current.Sequence > 0 {
					query += " AND group_sequence=?"
					args = append(args, current.Sequence)
				}
				r, e := dbOne(tx, query+" ORDER BY address_sequence LIMIT 1", args...)
				if e != nil {
					return 0, e
				}
				if r == nil {
					return 0, nil
				}
				return rowNumber(r, 0)
			}
			for budget > 0 && !work.done {
				if work.member == 0 {
					if address != nil {
						work.member = address.record.Sequence
					} else {
						work.member, e = findMember(0)
						if e != nil {
							return e
						}
					}
					if work.member == 0 {
						work.done = true
						break
					}
				}
				limit := budget
				page, e := tx.Query("SELECT o.sequence,b.bucket,b.reserved,b.units FROM wallet_outputs o LEFT JOIN wallet_output_buckets b ON b.output_sequence=o.sequence WHERE o.address_sequence=? AND o.sequence>? AND o.sequence<=? ORDER BY o.sequence LIMIT ?", limit, work.member, work.after, work.outputTarget, limit)
				if e != nil {
					return e
				}
				for _, r := range page.Rows {
					sequence, e := rowNumber(r, 0)
					if e != nil {
						return e
					}
					bucket, ok := r[1].(string)
					if !ok {
						return walletError(sdk.INVALID_RECOVERY_RECORD)
					}
					reserved, e := rowNumber(r, 2)
					if e != nil || reserved < 0 || reserved > 1 {
						return walletError(sdk.INVALID_RECOVERY_RECORD)
					}
					units, e := rowNumber(r, 3)
					if e != nil || units < 0 {
						return walletError(sdk.INVALID_RECOVERY_RECORD)
					}
					add, e := contributions(bucket, reserved == 1, units)
					if e != nil {
						return e
					}
					for i, n := range add {
						work.totals[i].Add(work.totals[i], big.NewInt(n))
						if !balanceDecimal.MatchString(work.totals[i].String()) {
							return walletError(sdk.INVALID_RECOVERY_RECORD)
						}
					}
					work.after = sequence
					processed++
					budget--
				}
				if len(page.Rows) < limit {
					if address != nil {
						work.done = true
						break
					}
					next, e := findMember(work.member)
					if e != nil {
						return e
					}
					if next == 0 {
						work.done = true
						break
					}
					work.member = next
					work.after = 0
					budget--
					processed++
				}
			}
			if e = saveInternalCheckpoint(tx, name, work.record(), work.done); e != nil {
				return e
			}
		}
		if work.totals[6].Cmp(work.totals[0]) > 0 || work.totals[6].Cmp(work.totals[5]) > 0 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil
	})
	if e != nil {
		return zero, e
	}
	final, e := m.sync.Balances(ctx)
	if e != nil {
		return zero, e
	}
	unchanged := false
	e = m.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		_, revision, e := balanceTotals(tx)
		if e != nil {
			return e
		}
		target, e := groupMemberTarget(tx, current.Sequence, address)
		if e != nil {
			return e
		}
		unchanged = revision == work.revision && target == work.memberTarget
		return nil
	})
	if e != nil {
		return zero, e
	}
	ready := !stale && unchanged && work.done && final.CompleteAtAnchor
	values := make([]amounts.Aggregate, 7)
	for i, n := range work.totals {
		values[i], e = amounts.HistoricalTotal([]string{n.String()}, 1, 64)
		if e != nil {
			return zero, e
		}
	}
	state := "SCANNING"
	if stale || !unchanged {
		state = "STALE_RESTART_REQUIRED"
	} else if ready {
		state = "COMPLETE"
	} else if work.done {
		state = "ACCOUNTING_HELD"
	}
	var available *amounts.Aggregate
	if ready {
		n := new(big.Int).Sub(work.totals[0], work.totals[6])
		v, e := amounts.HistoricalTotal([]string{n.String()}, 1, 64)
		if e != nil {
			return zero, e
		}
		available = &v
	}
	return GroupBalanceSnapshot{scope, values[0], values[1], values[2], values[3], values[4], values[5], available, final.Height, final.BlockHash, work.revision, ready, state, processed}, nil
}
