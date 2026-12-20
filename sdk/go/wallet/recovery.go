// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

// RecoveryOptions borrows explicit custody/public evidence. Provider nil supports
// OfflineSigner and WatchOnly custody reconciliation, never financial readiness.
type RecoveryOptions struct {
	Wallet     *Encrypted
	Provider   BlockchainProvider
	Journal    *transactions.Journal
	SyncPolicy SyncPolicy
}

// RecoveryProgress separates local custody progress from full chain readiness.
type RecoveryProgress struct {
	Phase     string
	Processed int
	Complete  bool
}

// Recovery performs bounded resumable verification and never signs or broadcasts.
// All resources are borrowed; scheduling is explicit and no workers start.
type Recovery struct {
	database      *Database
	wallet        *Encrypted
	provider      BlockchainProvider
	journal       *transactions.Journal
	monitor       *Synchronizer
	store         *StateStore
	gate, pending chan struct{}
	groupScope    func(*sqlite.Tx, map[string]any) error
}

func NewRecovery(database *Database, options RecoveryOptions) (*Recovery, error) {
	store, e := NewStateStore(database)
	if e != nil {
		return nil, e
	}
	identity, e := database.Identity()
	if e != nil {
		return nil, e
	}
	if options.Wallet != nil && (options.Wallet.state == nil || options.Wallet.state.database.state != database.state || identity.Kind() == WatchOnly) {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if options.Provider == nil && identity.Kind() != OfflineSigner && identity.Kind() != WatchOnly {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	var monitor *Synchronizer
	if options.Provider != nil {
		monitor, e = NewSynchronizer(database, options.Provider, options.SyncPolicy)
		if e != nil {
			return nil, e
		}
	}
	return &Recovery{database, options.Wallet, options.Provider, options.Journal, monitor, store, make(chan struct{}, 1), make(chan struct{}, 257), nil}, nil
}

// IssuanceRange contains trusted complete per-account highwaters, including the
// exhausted 2^32 sentinel. It is not inferred from a seed or an address gap scan.
type IssuanceRange struct {
	Account           uint32
	Receiving, Change uint64
}

// AttestIssuance records independently trusted complete evidence in bounded pages.
// A hash identifies the caller's evidence; the SDK cannot authenticate an external
// operator's assertion. Existing known highwaters can never be reduced.
func (r *Recovery) AttestIssuance(ctx context.Context, ranges []IssuanceRange, evidenceSHA256 string, authorize bool) error {
	if !authorize {
		return walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if r == nil || r.database == nil || !commitmentPattern.MatchString(evidenceSHA256) || len(ranges) > r.database.Policy().MutationBatch() {
		return walletError(sdk.INVALID_PARAMETER)
	}
	seen := map[uint32]bool{}
	for _, v := range ranges {
		if seen[v.Account] || v.Receiving > 1<<32 || v.Change > 1<<32 {
			return walletError(sdk.INVALID_PARAMETER)
		}
		seen[v.Account] = true
	}
	if len(ranges) > 0 && r.wallet == nil {
		return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	return r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, e := recoveryState(tx)
		if e != nil {
			return e
		}
		if state == nil || state["phase"] == "COMPLETE" || state["issuance_evidence"] != nil && state["issuance_evidence"] != evidenceSHA256 {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		for _, v := range ranges {
			page, e := tx.Query("SELECT branch,next_index FROM key_counters WHERE account=?", 2, v.Account)
			if e != nil {
				return e
			}
			if page.More {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			targets := [2]uint64{v.Receiving, v.Change}
			for _, row := range page.Rows {
				branch, e := rowNumber(row, 0)
				if e != nil || branch < 0 || branch > 1 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				counter, e := rowNumber(row, 1)
				if e != nil || counter < 0 || uint64(counter) > targets[branch] {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
			}
			name := recoveryRanges + fmt.Sprintf("%08x", v.Account)
			old, e := internalCheckpoint(tx, name)
			if e != nil {
				return e
			}
			same := false
			if old != nil {
				values, e := requestArray(old, "targets")
				if e != nil || len(values) != 2 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				a, ok := jsonInt(values[0])
				b, bok := jsonInt(values[1])
				if !ok || !bok || a < 0 || b < 0 || uint64(a) > v.Receiving || uint64(b) > v.Change {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				same = uint64(a) == v.Receiving && uint64(b) == v.Change
			}
			if !same {
				if e = saveInternalCheckpoint(tx, name, map[string]any{"account": v.Account, "targets": []uint64{v.Receiving, v.Change}, "branch": 0, "index": 0}, false); e != nil {
					return e
				}
			}
			for branch, target := range targets {
				if _, e = tx.Exec("INSERT INTO key_counters VALUES(?,?,?) ON CONFLICT(account,branch) DO UPDATE SET next_index=excluded.next_index", v.Account, branch, target); e != nil {
					return e
				}
			}
		}
		state["issuance_evidence"] = evidenceSHA256
		state["freshness"] = "VERIFIED_EXTERNAL"
		return saveInternalCheckpoint(tx, "__sdk6_recovery", state, false)
	})
}

// AttestFinancialReconciliation requires an independent assertion that no signed
// operation evidence is missing. Authentication and matching balances do not
// satisfy it; retained operations are subsequently verified independently.
func (r *Recovery) AttestFinancialReconciliation(ctx context.Context, evidenceSHA256 string, noMissingOperationEvidence, authorize bool) error {
	if !authorize {
		return walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if r == nil || r.database == nil || !commitmentPattern.MatchString(evidenceSHA256) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	if !noMissingOperationEvidence {
		return walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	return r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, e := recoveryState(tx)
		if e != nil {
			return e
		}
		if state == nil || state["phase"] == "COMPLETE" || state["financial_evidence"] != nil && state["financial_evidence"] != evidenceSHA256 {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		state["financial_evidence"] = evidenceSHA256
		if e = saveInternalCheckpoint(tx, "__sdk6_recovery", state, false); e != nil {
			return e
		}
		work, e := internalCheckpoint(tx, recoveryVerify)
		if e != nil {
			return e
		}
		if work == nil {
			return saveInternalCheckpoint(tx, recoveryVerify, map[string]any{"stage": "accounts", "account_after": -1, "operation_after": 0}, false)
		}
		return nil
	})
}

// AuthorizeOfflineCustody permits local issuance/offline signing only after
// recovery has verified custody and issuance. It never establishes a spendable
// balance, chain synchronization or broadcasting readiness.
func (r *Recovery) AuthorizeOfflineCustody(ctx context.Context, evidenceSHA256 string, authorize bool) (RecoveryProgress, error) {
	progress := RecoveryProgress{Phase: "OFFLINE_CUSTODY_READY"}
	if !authorize {
		return progress, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if r == nil || r.database == nil || !commitmentPattern.MatchString(evidenceSHA256) {
		return progress, walletError(sdk.INVALID_PARAMETER)
	}
	kind := r.database.state.identity.Kind()
	if kind != OfflineSigner && kind != WatchOnly {
		return progress, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	e := r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		state, e := recoveryState(tx)
		if e != nil {
			return e
		}
		if e = r.recoveryScope(tx, state); e != nil {
			return e
		}
		work, e := internalCheckpoint(tx, recoveryVerify)
		if e != nil {
			return e
		}
		if state == nil || state["phase"] != "SCANNING" || work == nil || work["stage"] != "begin_replay" && work["stage"] != "scan" || state["issuance_evidence"] == nil || state["financial_evidence"] == nil {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		holds, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SIGNED','EXTERNAL_SIGNING','SUBMITTING','AMBIGUOUS','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')")
		if e != nil {
			return e
		}
		if holds != nil {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		provenance, ok := state["provenance"].(map[string]any)
		if !ok {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		state["phase"] = "OFFLINE_CUSTODY_READY"
		provenance["offline_custody_evidence"] = evidenceSHA256
		if e = saveInternalCheckpoint(tx, "__sdk6_recovery", state, false); e != nil {
			return e
		}
		return walletAudit(tx, "OFFLINE_CUSTODY_RECONCILED", map[string]any{"evidence_sha256": evidenceSHA256}, nil)
	})
	return progress, e
}
func standardRecoveryScope(tx *sqlite.Tx, state map[string]any) error {
	row, e := dbOne(tx, "SELECT 1 FROM wallet_groups LIMIT 1")
	if e != nil {
		return e
	}
	if row != nil || state != nil && state["category"] == "MERCAWEAVE_RECORDS" {
		return walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	return nil
}

func (r *Recovery) recoveryScope(tx *sqlite.Tx, state map[string]any) error {
	if r.groupScope != nil {
		return r.groupScope(tx, state)
	}
	return standardRecoveryScope(tx, state)
}
func sameCheckpoint(tx *sqlite.Tx, name string, expected map[string]any) error {
	current, e := internalCheckpoint(tx, name)
	if e != nil {
		return e
	}
	if current == nil || !canonicalEqual(current, expected, 16384) {
		return walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	return nil
}
func (r *Recovery) recoverKey(ctx context.Context, account, branch, index uint32) error {
	if r.wallet == nil {
		return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	return r.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return use.session.withMaster(ctx, func(ctx context.Context, master *native.MasterSeed, session sessionUse) error {
			genesis, e := native.GenesisFromNetwork(r.database.state.identity.Network())
			if e != nil {
				return e
			}
			secret, public, e := master.DeriveStandard(ctx, genesis, account, branch, index, native.SecretOptions{RequireLock: r.wallet.state.requireLock})
			if e != nil {
				return e
			}
			defer secret.Close()
			defer public.Close()
			publicBytes, e := public.Export(ctx)
			if e != nil {
				return e
			}
			commitment, e := public.StandardCommitment(ctx)
			if e != nil {
				return e
			}
			if e = use.current(ctx); e != nil {
				return e
			}
			var sequence int64
			e = r.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
				if e := requireGeneration(tx, use.generation); e != nil {
					return e
				}
				row, e := dbOne(tx, "SELECT sequence,operation,state,public_key,commitment FROM wallet_keys WHERE account=? AND branch=? AND child_index=?", account, branch, index)
				if e != nil {
					return e
				}
				if row == nil {
					record, e := uuid()
					if e != nil {
						return e
					}
					operation := fmt.Sprintf("recovery-key:%x:%d:%x", account, branch, index)
					if _, e = tx.Exec("INSERT INTO wallet_keys(record_id,operation,origin,account,branch,child_index,state,public_key,commitment) VALUES(?,?,'DERIVED',?,?,?,'READY',?,?)", record, operation, account, branch, index, publicBytes, hex.EncodeToString(commitment)); e != nil {
						return e
					}
					row, e = dbOne(tx, "SELECT sequence FROM wallet_keys WHERE operation=?", operation)
					if e != nil {
						return e
					}
					sequence, e = rowNumber(row, 0)
					return e
				}
				sequence, e = rowNumber(row, 0)
				if e != nil {
					return e
				}
				stored, ok := row[3].([]byte)
				if row[2] == "READY" && (!ok || !bytes.Equal(stored, publicBytes) || row[4] != hex.EncodeToString(commitment)) {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				if row[2] == "PENDING" {
					_, e = tx.Exec("UPDATE wallet_keys SET state='READY',public_key=?,commitment=? WHERE sequence=?", publicBytes, hex.EncodeToString(commitment), sequence)
					return e
				}
				if row[2] != "READY" {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				return nil
			})
			if e != nil {
				return e
			}
			address, e := addresses.New(r.database.state.identity.Network(), 2, commitment)
			if e != nil {
				return e
			}
			known := false
			e = r.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
				row, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE key_sequence=?", sequence)
				if e != nil {
					return e
				}
				if row != nil {
					script, ok := row[0].([]byte)
					if !ok || !bytes.Equal(script, address.ScriptPubKey()) {
						return walletError(sdk.INVALID_RECOVERY_RECORD)
					}
					known = true
				}
				return nil
			})
			if e != nil {
				return e
			}
			if !known {
				_, e = r.database.RegisterAddress(ctx, fmt.Sprintf("recovery-address:%x:%d:%x", account, branch, index), address, AddressRegistration{KeySequence: sequence, Origin: Derived, Generation: use.generation, FreshDerivation: false})
			}
			return e
		})
	})
}
