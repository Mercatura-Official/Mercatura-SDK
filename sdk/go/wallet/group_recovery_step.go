// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"fmt"
	"math"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

func (r *GroupRecovery) verifyCustody(ctx context.Context, group StoredGroup, rows []recoveryGroupMember) (int64, error) {
	genesis, e := native.GenesisFromNetwork(r.database.state.identity.Network())
	if e != nil {
		return 0, e
	}
	if r.wallet != nil {
		if group.Origin != "DERIVED" && group.Origin != "RECOVERED" || len(rows) != 64 {
			return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		var generation int64
		e := r.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
			generation = use.generation
			return r.groups.withOwnedGroupKey(ctx, use, group, func(ctx context.Context, master *native.MasterSeed, _ *native.SecretKey, public *native.PublicKey) error {
				for _, row := range rows {
					if e := use.current(ctx); e != nil {
						return e
					}
					nonce, e := master.AddressNonce(ctx, genesis, group.Account, group.Purpose, group.GroupIndex, row.index)
					if e != nil {
						return e
					}
					program, e := public.MercaWeaveCommitment(ctx, genesis, row.nonce)
					if e != nil {
						return e
					}
					if !bytes.Equal(nonce, row.nonce) || !bytes.Equal(append([]byte{0x53, 32}, program...), row.script) {
						return walletError(sdk.INVALID_RECOVERY_RECORD)
					}
				}
				return nil
			})
		})
		return generation, e
	}
	var proof []any
	e = r.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		proof, e = dbOne(tx, "SELECT CASE WHEN typeof(p.records)='blob' AND length(p.records)<=8179815 THEN p.records ELSE NULL END,CASE WHEN typeof(p.certificate)='blob' AND length(p.certificate)=5265 THEN p.certificate ELSE NULL END,CASE WHEN typeof(p.trusted_commitment)='blob' AND length(p.trusted_commitment)=32 THEN p.trusted_commitment ELSE NULL END FROM wallet_group_proof_links l JOIN wallet_group_proofs p ON p.sequence=l.proof_sequence WHERE l.group_sequence=? ORDER BY l.proof_sequence DESC LIMIT 1", group.Sequence)
		return e
	})
	if e != nil {
		return 0, e
	}
	if len(proof) != 3 {
		return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	data, ok := proof[0].([]byte)
	if !ok {
		return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	encoded, ok := proof[1].([]byte)
	if !ok {
		return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	trusted, ok := proof[2].([]byte)
	if !ok || len(trusted) != 32 {
		return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	records, e := mercaweave.ParseRecords(data, r.database.state.identity.Network())
	if e != nil {
		return 0, e
	}
	certificate, e := mercaweave.ParseMonitoringCertificate(encoded)
	if e != nil {
		return 0, e
	}
	if e = certificate.Verify(ctx, records, r.groups.library, trusted); e != nil {
		return 0, e
	}
	entries := make([]mercaweave.Entry, 0, 64)
	for _, entry := range records.Entries() {
		if entry.Account() == group.Account && entry.Purpose() == group.Purpose && entry.Group() == group.GroupIndex {
			entries = append(entries, entry)
		}
	}
	if len(entries) != len(rows) {
		return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	public, e := r.groups.library.ImportPublicKey(ctx, group.PublicKey)
	if e != nil {
		return 0, e
	}
	defer public.Close()
	for i, row := range rows {
		entry := entries[i]
		if entry.Position() != row.index || !bytes.Equal(entry.PublicKey(), group.PublicKey) || !bytes.Equal(entry.Nonce(), row.nonce) {
			return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		program, e := public.MercaWeaveCommitment(ctx, genesis, row.nonce)
		if e != nil {
			return 0, e
		}
		if !bytes.Equal(append([]byte{0x53, 32}, program...), row.script) {
			return 0, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	return 0, nil
}
func groupNamespaceValue(value map[string]any) (uint32, uint32, int64, int64, error) {
	if len(value) != 4 {
		return 0, 0, 0, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	account, e := cursorNumber(value, "account")
	if e != nil || account > math.MaxUint32 {
		return 0, 0, 0, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	purpose, e := cursorNumber(value, "purpose")
	if e != nil || purpose > 2 {
		return 0, 0, 0, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	target, e := cursorNumber(value, "target")
	if e != nil || target > 1<<32 {
		return 0, 0, 0, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	index, e := cursorNumber(value, "index")
	if e != nil || index > target {
		return 0, 0, 0, 0, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return uint32(account), uint32(purpose), target, index, nil
}

func (r *GroupRecovery) groupStep(ctx context.Context) (*RecoveryProgress, error) {
	var state, meta map[string]any
	var names groupRecoveryNames
	pending := ""
	completed := false
	e := r.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		state, e = recoveryState(tx)
		if e != nil {
			return e
		}
		if state != nil && (state["phase"] == "COMPLETE" || state["phase"] == "OFFLINE_CUSTODY_READY") {
			completed = true
			return nil
		}
		state, names, meta, e = r.meta(tx, false, "")
		if e != nil {
			return e
		}
		if meta == nil || meta["expected"] == nil {
			return nil
		}
		expected, e := cursorNumber(meta, "expected")
		if e != nil {
			return e
		}
		attested, e := cursorNumber(meta, "attested")
		if e != nil {
			return e
		}
		if expected != attested {
			return nil
		}
		targets, e := requestArray(meta, "targets")
		if e != nil {
			return e
		}
		target, _ := jsonSigned(targets[0])
		if state["category"] == "MERCAWEAVE_RECORDS" && target == 0 {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if meta["stage"] == "complete" {
			completed = true
			return nil
		}
		row, e := dbOne(tx, "SELECT name FROM wallet_checkpoints WHERE name>=? AND name<? AND complete=0 ORDER BY name LIMIT 1", names.ranges, names.ranges+"~")
		if e != nil {
			return e
		}
		if row != nil {
			var ok bool
			pending, ok = row[0].(string)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if completed {
		return nil, nil
	}
	if meta == nil || meta["expected"] == nil {
		return &RecoveryProgress{"GROUP_RECONCILIATION_REQUIRED", 0, false}, nil
	}
	expected, _ := cursorNumber(meta, "expected")
	attested, _ := cursorNumber(meta, "attested")
	if expected != attested {
		return &RecoveryProgress{"GROUP_RECONCILIATION_REQUIRED", 0, false}, nil
	}
	if pending != "" {
		processed := 0
		for processed < r.policy.GroupsPerStep {
			var previous map[string]any
			var group StoredGroup
			var rows []recoveryGroupMember
			var digest string
			target, index := int64(0), int64(0)
			matched := false
			e = r.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
				var e error
				previous, e = internalCheckpoint(tx, pending)
				if e != nil {
					return e
				}
				account, purpose, t, i, e := groupNamespaceValue(previous)
				if e != nil {
					return e
				}
				target, index = t, i
				if index >= target {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				row, e := dbOne(tx, "SELECT "+groupColumns+" FROM wallet_groups WHERE account=? AND purpose=? AND group_index=?", account, purpose, index)
				if e != nil {
					return e
				}
				if row == nil {
					return walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
				group, e = storedGroup(row)
				if e != nil {
					return e
				}
				expected, e := internalCheckpoint(tx, names.attestations+fmt.Sprintf("%016x", group.Sequence))
				if e != nil {
					return e
				}
				digest, e = groupIssuanceDigest(tx, group, r.database.state.identity.Network().GenesisHash())
				if e != nil {
					return e
				}
				matched = canonicalEqual(expected, map[string]any{"digest": digest, "group_id": group.RecordID}, 4096)
				if !matched {
					return nil
				}
				rows, e = recoveryGroupMembers(tx, group)
				return e
			})
			if e != nil {
				return nil, e
			}
			if !matched {
				return &RecoveryProgress{"GROUP_RECONCILIATION_REQUIRED", processed, false}, nil
			}
			generation, e := r.verifyCustody(ctx, group, rows)
			if e != nil {
				return nil, e
			}
			e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
				if _, _, _, e := r.meta(tx, false, ""); e != nil {
					return e
				}
				if e := sameCheckpoint(tx, pending, previous); e != nil {
					return e
				}
				fresh, found, e := r.groups.store.lookupTx(tx, group.RecordID)
				if e != nil {
					return e
				}
				if !found {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				actual, e := groupIssuanceDigest(tx, fresh, r.database.state.identity.Network().GenesisHash())
				if e != nil {
					return e
				}
				if actual != digest {
					return walletError(sdk.RECOVERY_RECORD_CONFLICT)
				}
				if r.wallet != nil {
					if e = requireGeneration(tx, generation); e != nil {
						return e
					}
				}
				previous["index"] = index + 1
				return saveInternalCheckpoint(tx, pending, previous, index+1 == target)
			})
			if e != nil {
				return nil, e
			}
			processed++
			if index+1 == target {
				break
			}
		}
		return &RecoveryProgress{"VERIFYING_GROUP_CUSTODY", processed, false}, nil
	}
	budget := min(r.database.Policy().MutationBatch(), r.database.Policy().MaximumPageSize())
	progress := RecoveryProgress{}
	e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, names, meta, e := r.meta(tx, false, "")
		if e != nil {
			return e
		}
		if meta == nil {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if meta["stage"] == "ranges" || meta["stage"] == "counters" {
			meta["stage"] = "counters"
			after, e := requestArray(meta, "counter_after")
			if e != nil {
				return e
			}
			a, _ := jsonSigned(after[0])
			p, _ := jsonSigned(after[1])
			page, e := tx.Query("SELECT account,purpose,next_group FROM wallet_group_counters WHERE (account,purpose)>(?,?) ORDER BY account,purpose LIMIT ?", budget, a, p, budget)
			if e != nil {
				return e
			}
			observed, e := cursorNumber(meta, "observed")
			if e != nil {
				return e
			}
			for _, row := range page.Rows {
				account, e := rowNumber(row, 0)
				if e != nil || account > math.MaxUint32 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				purpose, e := rowNumber(row, 1)
				if e != nil || purpose > 2 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				target, e := rowNumber(row, 2)
				if e != nil || target > 1<<32 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				value, e := internalCheckpoint(tx, names.ranges+fmt.Sprintf("%08x:%d", account, purpose))
				if e != nil {
					return e
				}
				if !canonicalEqual(value, map[string]any{"account": account, "purpose": purpose, "target": target, "index": target}, 4096) {
					return walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
				extra, e := dbOne(tx, "SELECT 1 FROM wallet_groups WHERE account=? AND purpose=? AND group_index>=? LIMIT 1", account, purpose, target)
				if e != nil {
					return e
				}
				if extra != nil {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				meta["counter_after"] = []int64{account, purpose}
				observed++
			}
			meta["observed"] = observed
			if len(page.Rows) == 0 {
				expected, e := cursorNumber(meta, "expected")
				if e != nil {
					return e
				}
				if observed != expected {
					return walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
				meta["stage"] = "groups"
			}
			if e = saveInternalCheckpoint(tx, names.meta, meta, false); e != nil {
				return e
			}
			progress = RecoveryProgress{"VERIFYING_GROUP_NAMESPACES", len(page.Rows), false}
			return nil
		}
		if meta["stage"] != "groups" {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		after, e := cursorNumber(meta, "group_after")
		if e != nil {
			return e
		}
		targets, e := requestArray(meta, "targets")
		if e != nil {
			return e
		}
		target, _ := jsonSigned(targets[0])
		page, e := tx.Query("SELECT sequence,account,purpose,group_index FROM wallet_groups WHERE sequence>? AND sequence<=? ORDER BY sequence LIMIT ?", budget, after, target, budget)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			sequence, e := rowNumber(row, 0)
			if e != nil {
				return e
			}
			account, e := rowNumber(row, 1)
			if e != nil {
				return e
			}
			purpose, e := rowNumber(row, 2)
			if e != nil {
				return e
			}
			index, e := rowNumber(row, 3)
			if e != nil {
				return e
			}
			value, e := internalCheckpoint(tx, names.ranges+fmt.Sprintf("%08x:%d", account, purpose))
			if e != nil {
				return e
			}
			_, _, limit, processed, e := groupNamespaceValue(value)
			if e != nil {
				return e
			}
			if index >= processed || processed != limit {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			meta["group_after"] = sequence
		}
		if len(page.Rows) == 0 {
			meta["stage"] = "complete"
		}
		if e = saveInternalCheckpoint(tx, names.meta, meta, false); e != nil {
			return e
		}
		progress = RecoveryProgress{"VERIFYING_GROUP_COMPLETENESS", len(page.Rows), false}
		return nil
	})
	return &progress, e
}

// Step performs bounded group evidence/custody verification before delegating
// to the shared full-history/financial recovery engine. It never signs or submits.
func (r *GroupRecovery) withStep(ctx context.Context, work func(context.Context) (RecoveryProgress, error)) (RecoveryProgress, error) {
	if r == nil || r.Recovery == nil || ctx == nil || r.gate == nil {
		return RecoveryProgress{}, walletError(sdk.INVALID_PARAMETER)
	}
	select {
	case r.pending <- struct{}{}:
		defer func() { <-r.pending }()
	default:
		return RecoveryProgress{}, walletError(sdk.QUEUE_LIMIT_EXCEEDED)
	}
	select {
	case r.gate <- struct{}{}:
		defer func() { <-r.gate }()
	case <-ctx.Done():
		return RecoveryProgress{}, walletContextError(ctx)
	}
	ctx, release, e := r.database.leaseContext(ctx)
	if e != nil {
		return RecoveryProgress{}, e
	}
	defer release()
	return work(ctx)
}

func (r *GroupRecovery) Step(ctx context.Context) (RecoveryProgress, error) {
	return r.withStep(ctx, func(ctx context.Context) (RecoveryProgress, error) {
		progress, e := r.groupStep(ctx)
		if e != nil {
			return RecoveryProgress{}, e
		}
		if progress != nil {
			return *progress, nil
		}
		return r.Recovery.Step(ctx)
	})
}

func (r *GroupRecovery) AuthorizeOfflineCustody(ctx context.Context, evidence string, authorize bool) (RecoveryProgress, error) {
	if !authorize {
		return RecoveryProgress{}, walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	return r.withStep(ctx, func(ctx context.Context) (RecoveryProgress, error) {
		progress, e := r.groupStep(ctx)
		if e != nil {
			return RecoveryProgress{}, e
		}
		if progress != nil {
			return RecoveryProgress{}, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return r.Recovery.AuthorizeOfflineCustody(ctx, evidence, true)
	})
}
