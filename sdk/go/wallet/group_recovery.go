// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"encoding/hex"
	"fmt"
	"math"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

type GroupRecoveryPolicy struct{ GroupsPerStep int }
type GroupRecoveryOptions struct {
	Provider   BlockchainProvider
	Journal    *transactions.Journal
	SyncPolicy SyncPolicy
	Policy     GroupRecoveryPolicy
}

// GroupRecovery adds complete authenticated custody, original distribution,
// retirement and namespace evidence to shared historical/financial recovery.
// All resources are borrowed; zero is invalid and no worker or spending begins.
type GroupRecovery struct {
	*Recovery
	groups        *GroupManager
	policy        GroupRecoveryPolicy
	gate, pending chan struct{}
}

func NewGroupRecovery(groups *GroupManager, options GroupRecoveryOptions) (*GroupRecovery, error) {
	if groups == nil || groups.database == nil || groups.library == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	policy := options.Policy
	if policy.GroupsPerStep == 0 {
		policy.GroupsPerStep = 1
	}
	if policy.GroupsPerStep < 1 || policy.GroupsPerStep > 128 || policy.GroupsPerStep > groups.database.Policy().MutationBatch() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	base, e := NewRecovery(groups.database, RecoveryOptions{Wallet: groups.wallet, Provider: options.Provider, Journal: options.Journal, SyncPolicy: options.SyncPolicy})
	if e != nil {
		return nil, e
	}
	r := &GroupRecovery{base, groups, policy, make(chan struct{}, 1), make(chan struct{}, 257)}
	base.groupScope = func(tx *sqlite.Tx, state map[string]any) error {
		if state == nil {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if state["phase"] == "COMPLETE" || state["phase"] == "OFFLINE_CUSTODY_READY" {
			return nil
		}
		_, _, meta, e := r.meta(tx, false, "")
		if e != nil {
			return e
		}
		if meta == nil || meta["stage"] != "complete" {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return nil
	}
	return r, nil
}

type recoveryGroupMember struct {
	index         uint32
	nonce, script []byte
	operation     any
}

func recoveryGroupMembers(tx *sqlite.Tx, group StoredGroup) ([]recoveryGroupMember, error) {
	page, e := tx.Query("SELECT m.address_index,CASE WHEN typeof(m.nonce)='blob' AND length(m.nonce)=32 THEN m.nonce ELSE NULL END,CASE WHEN typeof(a.script)='blob' AND length(a.script)=34 THEN a.script ELSE NULL END,CASE WHEN typeof(i.operation)='text' AND length(i.operation)<=128 THEN i.operation ELSE NULL END FROM wallet_group_members m JOIN wallet_addresses a ON a.sequence=m.address_sequence LEFT JOIN wallet_group_issuance i ON i.address_sequence=m.address_sequence WHERE m.group_sequence=? ORDER BY m.address_index LIMIT 65", 65, group.Sequence)
	if e != nil {
		return nil, e
	}
	if page.More || len(page.Rows) < 1 || len(page.Rows) > 64 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	result := make([]recoveryGroupMember, len(page.Rows))
	for i, row := range page.Rows {
		index, e := rowNumber(row, 0)
		if e != nil || index != int64(i) {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		nonce, ok := row[1].([]byte)
		if !ok || len(nonce) != 32 {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		script, ok := row[2].([]byte)
		if !ok || len(script) != 34 || script[0] != 0x53 || script[1] != 32 {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if row[3] != nil {
			operation, ok := row[3].(string)
			if !ok || !operationPattern.MatchString(operation) {
				return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		}
		result[i] = recoveryGroupMember{uint32(i), nonce, script, row[3]}
	}
	return result, nil
}

// GroupAttestationFormat explicitly identifies the existing reference digest
// grammar. Python/Go encode retirement as integer0/1; accepted TypeScript uses
// a JSON boolean. These are local recovery attestations, not Core commitments.
type GroupAttestationFormat string

const (
	GroupAttestationPythonV1     GroupAttestationFormat = "python-v1"
	GroupAttestationTypeScriptV1 GroupAttestationFormat = "typescript-v1"
)

func groupIssuanceDigest(tx *sqlite.Tx, group StoredGroup, genesis string) (string, error) {
	return groupIssuanceDigestFormat(tx, group, genesis, GroupAttestationPythonV1)
}
func groupIssuanceDigestFormat(tx *sqlite.Tx, group StoredGroup, genesis string, format GroupAttestationFormat) (string, error) {
	if format != GroupAttestationPythonV1 && format != GroupAttestationTypeScriptV1 {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	if group.State != "READY" {
		return "", walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	members, e := recoveryGroupMembers(tx, group)
	if e != nil {
		return "", e
	}
	rows := make([]any, len(members))
	for i, m := range members {
		rows[i] = []any{m.index, hex.EncodeToString(m.nonce), hex.EncodeToString(m.script), m.operation}
	}
	retired := 0
	if group.Retired {
		retired = 1
	}
	var retirement any = retired
	if format == GroupAttestationTypeScriptV1 {
		retirement = group.Retired
	}
	encoded, e := walletJSON(map[string]any{"genesis": genesis, "coordinates": []uint32{group.Account, group.Purpose, group.GroupIndex}, "public_key": hex.EncodeToString(group.PublicKey), "retired": retirement, "members": rows}, 65536)
	if e != nil {
		return "", e
	}
	return shaHex(encoded), nil
}

// GroupIssuanceDigest describes the current bounded source snapshot. It does not
// attest its own freshness; recovery requires an independently current ledger.
func GroupIssuanceDigest(ctx context.Context, groups *GroupManager, group WalletGroup) (string, error) {
	return GroupIssuanceDigestForFormat(ctx, groups, group, GroupAttestationPythonV1)
}

// GroupIssuanceDigestForFormat serializes one explicitly selected accepted
// reference grammar. No source is guessed and no attestation is automatically
// trusted. Applications must independently establish freshness/completeness.
func GroupIssuanceDigestForFormat(ctx context.Context, groups *GroupManager, group WalletGroup, format GroupAttestationFormat) (string, error) {
	if groups == nil {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	current, e := groups.current(ctx, group)
	if e != nil {
		return "", e
	}
	var digest string
	e = groups.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		fresh, found, e := groups.store.lookupTx(tx, current.RecordID)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		digest, e = groupIssuanceDigestFormat(tx, fresh, groups.database.state.identity.Network().GenesisHash(), format)
		return e
	})
	return digest, e
}
func (r *GroupRecovery) IssuanceDigest(ctx context.Context, group WalletGroup) (string, error) {
	if r == nil {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	return GroupIssuanceDigest(ctx, r.groups, group)
}

type groupRecoveryNames struct{ token, meta, ranges, attestations string }

func (r *GroupRecovery) names(tx *sqlite.Tx) (map[string]any, groupRecoveryNames, error) {
	state, e := recoveryState(tx)
	if e != nil {
		return nil, groupRecoveryNames{}, e
	}
	if state == nil {
		return nil, groupRecoveryNames{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	encoded, e := walletJSON(map[string]any{"category": state["category"], "provenance": state["provenance"]}, 16384)
	if e != nil {
		return nil, groupRecoveryNames{}, e
	}
	token := shaHex(encoded)
	return state, groupRecoveryNames{token, "__sdk7_gm:" + token, "__sdk7_gr:" + token + ":", "__sdk7_ga:" + token + ":"}, nil
}
func groupRecoveryTargets(tx *sqlite.Tx) ([]int64, error) {
	result := make([]int64, 3)
	for i, table := range []string{"wallet_groups", "wallet_group_issuance", "wallet_group_proofs"} {
		row, e := dbOne(tx, "SELECT coalesce(max(sequence),0) FROM "+table)
		if e != nil {
			return nil, e
		}
		value, e := rowNumber(row, 0)
		if e != nil || value < 0 {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		result[i] = value
	}
	return result, nil
}
func jsonSigned(value any) (int64, bool) {
	if v, ok := jsonInt(value); ok {
		return v, true
	}
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	}
	return 0, false
}
func (r *GroupRecovery) meta(tx *sqlite.Tx, create bool, evidence string) (map[string]any, groupRecoveryNames, map[string]any, error) {
	state, names, e := r.names(tx)
	if e != nil {
		return nil, names, nil, e
	}
	meta, e := internalCheckpoint(tx, names.meta)
	if e != nil {
		return nil, names, nil, e
	}
	targets, e := groupRecoveryTargets(tx)
	if e != nil {
		return nil, names, nil, e
	}
	if meta == nil {
		if !create {
			return state, names, nil, nil
		}
		if state["phase"] == "COMPLETE" || state["phase"] == "OFFLINE_CUSTODY_READY" {
			return nil, names, nil, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		meta = map[string]any{"token": names.token, "evidence": evidence, "expected": nil, "attested": 0, "stage": "ranges", "counter_after": []any{-1, -1}, "group_after": 0, "observed": 0, "targets": []any{targets[0], targets[1], targets[2]}}
	}
	if len(meta) != 9 || meta["token"] != names.token || meta["stage"] != "ranges" && meta["stage"] != "counters" && meta["stage"] != "groups" && meta["stage"] != "complete" {
		return nil, names, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	proof, ok := meta["evidence"].(string)
	if !ok || !commitmentPattern.MatchString(proof) {
		return nil, names, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if evidence != "" && proof != evidence {
		return nil, names, nil, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	for _, key := range []string{"attested", "group_after", "observed"} {
		if _, e = cursorNumber(meta, key); e != nil {
			return nil, names, nil, e
		}
	}
	if meta["expected"] != nil {
		if _, e = cursorNumber(meta, "expected"); e != nil {
			return nil, names, nil, e
		}
	}
	positions, e := requestArray(meta, "counter_after")
	if e != nil || len(positions) != 2 {
		return nil, names, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	for _, position := range positions {
		n, ok := jsonSigned(position)
		if !ok || n < -1 || n > math.MaxUint32 {
			return nil, names, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	stored, e := requestArray(meta, "targets")
	if e != nil || len(stored) != 3 {
		return nil, names, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	for i, item := range stored {
		n, ok := jsonSigned(item)
		if !ok || n < 0 {
			return nil, names, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if n != targets[i] {
			return nil, names, nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
	}
	return state, names, meta, nil
}

type GroupDistributionRecord struct {
	Group     WalletGroup
	Operation string
	Position  uint32
}

// RestoreDistribution reinstates exact independently known original operation
// identities before group attestations start. Portable records omit these mappings.
func (r *GroupRecovery) RestoreDistribution(ctx context.Context, records []GroupDistributionRecord, evidence string, authorize bool) error {
	if !authorize {
		return walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if r == nil || r.groups == nil || !commitmentPattern.MatchString(evidence) || len(records) > r.database.Policy().MutationBatch() {
		return walletError(sdk.INVALID_PARAMETER)
	}
	checked := make([]StoredGroup, len(records))
	for i, record := range records {
		if !operationPattern.MatchString(record.Operation) || record.Position > 63 {
			return walletError(sdk.INVALID_PARAMETER)
		}
		group, e := r.groups.current(ctx, record.Group)
		if e != nil {
			return e
		}
		checked[i] = group
	}
	return r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, names, e := r.names(tx)
		if e != nil {
			return e
		}
		old, e := internalCheckpoint(tx, names.meta)
		if e != nil {
			return e
		}
		if state["phase"] == "COMPLETE" || state["phase"] == "OFFLINE_CUSTODY_READY" || old != nil {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		for i, record := range records {
			group := checked[i]
			member, e := dbOne(tx, "SELECT address_sequence FROM wallet_group_members WHERE group_sequence=? AND address_index=?", group.Sequence, record.Position)
			if e != nil {
				return e
			}
			if len(member) != 1 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			prior, e := dbOne(tx, "SELECT group_sequence,address_sequence FROM wallet_group_issuance WHERE operation=?", record.Operation)
			if e != nil {
				return e
			}
			if prior != nil {
				if len(prior) != 2 || prior[0] != group.Sequence || prior[1] != member[0] {
					return walletError(sdk.RECOVERY_RECORD_CONFLICT)
				}
			} else if _, e = tx.Exec("INSERT INTO wallet_group_issuance(operation,group_sequence,address_sequence) VALUES(?,?,?)", record.Operation, group.Sequence, member[0]); e != nil {
				return e
			}
		}
		return walletAudit(tx, "GROUP_DISTRIBUTION_RESTORED", map[string]any{"records": len(records), "evidence_sha256": evidence}, nil)
	})
}

func (r *GroupRecovery) RestoreRetirement(ctx context.Context, operation string, group WalletGroup, evidence string, authorize bool) error {
	if !authorize {
		return walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if r == nil || r.groups == nil || !operationPattern.MatchString(operation) || !commitmentPattern.MatchString(evidence) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	current, e := r.groups.current(ctx, group)
	if e != nil {
		return e
	}
	return r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, names, e := r.names(tx)
		if e != nil {
			return e
		}
		fresh, found, e := r.groups.store.lookupTx(tx, current.RecordID)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		prior, e := dbOne(tx, "SELECT group_sequence,kind,label FROM wallet_group_actions WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if prior != nil {
			if len(prior) != 3 || prior[0] != fresh.Sequence || prior[1] != "RETIRE" || prior[2] != nil {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			if !fresh.Retired {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			return nil
		}
		meta, e := internalCheckpoint(tx, names.meta)
		if e != nil {
			return e
		}
		if state["phase"] == "COMPLETE" || state["phase"] == "OFFLINE_CUSTODY_READY" || meta != nil {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if _, e = tx.Exec("INSERT INTO wallet_group_actions(operation,group_sequence,kind,label) VALUES(?,?,'RETIRE',NULL)", operation, fresh.Sequence); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_groups SET retired=1,version=version+1 WHERE sequence=?", fresh.Sequence); e != nil {
			return e
		}
		return walletAudit(tx, "GROUP_RETIREMENT_RESTORED", map[string]any{"operation": operation, "group": fresh.RecordID, "evidence_sha256": evidence}, nil)
	})
}

func (r *GroupRecovery) AttestGroup(ctx context.Context, group WalletGroup, expectedDigest, evidence string, authorize bool) error {
	return r.AttestGroupForFormat(ctx, group, expectedDigest, GroupAttestationPythonV1, evidence, authorize)
}

// AttestGroupForFormat verifies the exact independently supplied reference
// digest against the same current complete bounded group snapshot. Original
// source format/digest/evidence are retained atomically; internal verification
// continues using the unchanged Python/Go canonical digest. No group or history
// requirement is relaxed, and unknown formats fail closed.
func (r *GroupRecovery) AttestGroupForFormat(ctx context.Context, group WalletGroup, expectedDigest string, format GroupAttestationFormat, evidence string, authorize bool) error {
	if !authorize {
		return walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if r == nil || r.groups == nil || !commitmentPattern.MatchString(expectedDigest) || !commitmentPattern.MatchString(evidence) || format != GroupAttestationPythonV1 && format != GroupAttestationTypeScriptV1 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	current, e := r.groups.current(ctx, group)
	if e != nil {
		return e
	}
	return r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, names, meta, e := r.meta(tx, true, evidence)
		if e != nil {
			return e
		}
		if state["phase"] == "COMPLETE" || state["phase"] == "OFFLINE_CUSTODY_READY" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		fresh, found, e := r.groups.store.lookupTx(tx, current.RecordID)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		digest, e := groupIssuanceDigest(tx, fresh, r.database.state.identity.Network().GenesisHash())
		if e != nil {
			return e
		}
		sourceDigest, e := groupIssuanceDigestFormat(tx, fresh, r.database.state.identity.Network().GenesisHash(), format)
		if e != nil {
			return e
		}
		if sourceDigest != expectedDigest {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		key := names.attestations + fmt.Sprintf("%016x", fresh.Sequence)
		value := map[string]any{"digest": digest, "group_id": fresh.RecordID}
		old, e := internalCheckpoint(tx, key)
		if e != nil {
			return e
		}
		if old != nil && !canonicalEqual(old, value, 4096) {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if e = saveInternalCheckpoint(tx, key, value, true); e != nil {
			return e
		}
		proofKey := "__sdk7_gd:" + names.token + fmt.Sprintf(":%016x:", fresh.Sequence) + string(format)
		proof := map[string]any{"format": string(format), "source_digest": expectedDigest, "canonical_digest": digest, "evidence_sha256": evidence, "group_id": fresh.RecordID}
		prior, e := internalCheckpoint(tx, proofKey)
		if e != nil {
			return e
		}
		if prior != nil && !canonicalEqual(prior, proof, 4096) {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if e = saveInternalCheckpoint(tx, proofKey, proof, true); e != nil {
			return e
		}
		return saveInternalCheckpoint(tx, names.meta, meta, false)
	})
}

type GroupNamespaceRange struct {
	Account, Purpose uint32
	NextGroup        uint64
}

func (r *GroupRecovery) AttestNamespaces(ctx context.Context, ranges []GroupNamespaceRange, expectedCount int64, evidence string, authorize bool) error {
	if !authorize {
		return walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if r == nil || r.groups == nil || !commitmentPattern.MatchString(evidence) || expectedCount < 0 || len(ranges) > r.database.Policy().MutationBatch() {
		return walletError(sdk.INVALID_PARAMETER)
	}
	seen := make(map[[2]uint32]bool, len(ranges))
	for _, record := range ranges {
		key := [2]uint32{record.Account, record.Purpose}
		if record.Purpose > 2 || record.NextGroup > 1<<32 || seen[key] {
			return walletError(sdk.INVALID_PARAMETER)
		}
		seen[key] = true
	}
	return r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, names, meta, e := r.meta(tx, true, evidence)
		if e != nil {
			return e
		}
		if state["phase"] == "COMPLETE" || state["phase"] == "OFFLINE_CUSTODY_READY" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if meta["expected"] != nil {
			n, e := cursorNumber(meta, "expected")
			if e != nil {
				return e
			}
			if n != expectedCount {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
		}
		attested, e := cursorNumber(meta, "attested")
		if e != nil {
			return e
		}
		for _, record := range ranges {
			counter, e := dbOne(tx, "SELECT next_group FROM wallet_group_counters WHERE account=? AND purpose=?", record.Account, record.Purpose)
			if e != nil {
				return e
			}
			target := int64(0)
			if counter != nil {
				target, e = rowNumber(counter, 0)
				if e != nil {
					return e
				}
			}
			if uint64(target) != record.NextGroup {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			key := names.ranges + fmt.Sprintf("%08x:%d", record.Account, record.Purpose)
			old, e := internalCheckpoint(tx, key)
			if e != nil {
				return e
			}
			if old != nil {
				account, e := cursorNumber(old, "account")
				if e != nil {
					return e
				}
				purpose, e := cursorNumber(old, "purpose")
				if e != nil {
					return e
				}
				existing, e := cursorNumber(old, "target")
				if e != nil {
					return e
				}
				if account != int64(record.Account) || purpose != int64(record.Purpose) || existing != target {
					return walletError(sdk.RECOVERY_RECORD_CONFLICT)
				}
			} else {
				if e = saveInternalCheckpoint(tx, key, map[string]any{"account": record.Account, "purpose": record.Purpose, "target": target, "index": 0}, target == 0); e != nil {
					return e
				}
				attested++
			}
		}
		if attested > expectedCount {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		meta["attested"] = attested
		meta["expected"] = expectedCount
		return saveInternalCheckpoint(tx, names.meta, meta, false)
	})
}
