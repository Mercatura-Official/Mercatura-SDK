// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"math"
	"sort"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

// GroupPolicy bounds one authenticated portable import. Zero selects64groups
// and4096records; these are operation budgets, never lifetime ownership ceilings.
type GroupPolicy struct{ MaximumImportGroups, MaximumImportRecords int }

func (p GroupPolicy) normalized() (GroupPolicy, error) {
	if p.MaximumImportGroups == 0 {
		p.MaximumImportGroups = 64
	}
	if p.MaximumImportRecords == 0 {
		p.MaximumImportRecords = 4096
	}
	if p.MaximumImportGroups < 1 || p.MaximumImportGroups > 4096 || p.MaximumImportRecords < 1 || p.MaximumImportRecords > 4096 {
		return p, walletError(sdk.INVALID_PARAMETER)
	}
	return p, nil
}

// WalletGroup is an immutable wallet/network-bound reference. Its copied record
// is public evidence, not private or financial authority. Zero is invalid.
type WalletGroup struct {
	walletID, genesis string
	record            StoredGroup
}

func (g WalletGroup) WalletID() string    { return g.walletID }
func (g WalletGroup) GenesisHash() string { return g.genesis }
func (g WalletGroup) RecordID() string    { return g.record.RecordID }
func (g WalletGroup) Record() StoredGroup {
	record := g.record
	record.PublicKey = bytes.Clone(record.PublicKey)
	return record
}

type GroupManagerOptions struct {
	Wallet *Encrypted
	Native *native.Library
	Core   *CoreClient
	Policy GroupPolicy
}

// GroupManager borrows public storage and explicitly configured custody/native
// or Core owners. Watch-only construction retains no private wallet. It starts
// no worker; zero is invalid. Close the supplied owners after their callers stop.
type GroupManager struct {
	database *Database
	wallet   *Encrypted
	library  *native.Library
	core     *CoreClient
	store    *groupStore
	policy   GroupPolicy
}

func NewGroupManager(database *Database, options GroupManagerOptions) (*GroupManager, error) {
	if database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := database.Identity()
	if e != nil {
		return nil, e
	}
	policy, e := options.Policy.normalized()
	if e != nil {
		return nil, e
	}
	library := options.Native
	if options.Wallet != nil {
		owned, e := options.Wallet.Database()
		if e != nil {
			return nil, e
		}
		if owned.state != database.state || library != nil && library != options.Wallet.state.library || identity.Kind() != Private && identity.Kind() != OfflineSigner {
			return nil, walletError(sdk.INVALID_PARAMETER)
		}
		library = options.Wallet.state.library
	}
	if identity.Kind() == WatchOnly && options.Wallet != nil {
		return nil, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	if options.Core != nil {
		endpoint, _, e := options.Core.PublicBinding()
		if e != nil {
			return nil, e
		}
		if identity.Kind() != RPCBacked || !endpoint.Network().Equal(identity.Network()) {
			return nil, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
		}
	}
	return &GroupManager{database, options.Wallet, library, options.Core, &groupStore{database}, policy}, nil
}
func (g *GroupManager) bound(record StoredGroup) WalletGroup {
	return WalletGroup{g.database.state.identity.WalletID(), g.database.state.identity.Network().GenesisHash(), record}
}
func (g *GroupManager) current(ctx context.Context, group WalletGroup) (StoredGroup, error) {
	if g == nil || g.database == nil {
		return StoredGroup{}, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := g.database.Identity()
	if e != nil {
		return StoredGroup{}, e
	}
	if group.walletID != identity.WalletID() || group.genesis != identity.Network().GenesisHash() {
		return StoredGroup{}, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	current, found, e := g.store.lookup(ctx, group.RecordID())
	if e != nil {
		return StoredGroup{}, e
	}
	if !found {
		return StoredGroup{}, walletError(sdk.RECOVERY_INCOMPLETE)
	}
	return current, nil
}

// Capabilities returns the accepted public capability identifiers and a current
// durable group-recovery observation. Private capability does not imply unlocked
// custody or financial readiness; each execution boundary rechecks authority.
func (g *GroupManager) Capabilities(ctx context.Context) (map[string]bool, error) {
	if g == nil || g.database == nil || ctx == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := g.database.Identity()
	if e != nil {
		return nil, e
	}
	core := identity.Kind() == RPCBacked
	complete := false
	e = g.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		state, e := recoveryState(tx)
		if e != nil {
			return e
		}
		complete = !core && (state == nil || state["phase"] == "COMPLETE")
		return nil
	})
	if e != nil {
		return nil, e
	}
	return map[string]bool{"independent_creation": g.wallet != nil, "private_custody": g.wallet != nil, "monitoring_import": identity.Kind() == WatchOnly && g.library != nil, "public_inspection": !core, "retirement": !core, "core_receive": core, "group_recovery_complete": complete}, nil
}

type GroupCreateOptions struct {
	Account, Purpose uint32
	Label            string
	Authorize        bool
}

// Create permanently reserves a namespace group and prepares all64owned addresses
// before returning. Identical operations resume their original reservation. It
// never signs a transaction, submits it or establishes financial readiness.
func (g *GroupManager) Create(ctx context.Context, operation string, options GroupCreateOptions) (WalletGroup, error) {
	var result WalletGroup
	if !options.Authorize {
		return result, walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if g == nil || g.wallet == nil {
		return result, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	if !operationPattern.MatchString(operation) || options.Purpose > 2 || groupLabel(options.Label) != nil {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if g.database.Policy().MutationBatch() < 64 {
		return result, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	e := g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return use.session.withMaster(ctx, func(privateCtx context.Context, master *native.MasterSeed, session sessionUse) error {
			genesis, e := native.GenesisFromNetwork(g.database.state.identity.Network())
			if e != nil {
				return e
			}
			for attempt := 0; attempt < 32; attempt++ {
				prior, found, e := g.store.byOperation(privateCtx, operation)
				if e != nil {
					return e
				}
				if found && (prior.Account != options.Account || prior.Purpose != options.Purpose) {
					return walletError(sdk.RECOVERY_RECORD_CONFLICT)
				}
				index := uint64(prior.GroupIndex)
				if !found {
					index, e = g.store.next(privateCtx, options.Account, options.Purpose)
					if e != nil {
						return e
					}
				}
				if index > math.MaxUint32 {
					return walletError(sdk.RECOVERY_RANGE_EXCEEDED)
				}
				if e = use.current(privateCtx); e != nil {
					return e
				}
				if e = session.current(privateCtx); e != nil {
					return e
				}
				secret, public, e := master.DeriveMercaWeave(privateCtx, genesis, options.Account, options.Purpose, uint32(index), native.SecretOptions{RequireLock: g.wallet.state.requireLock})
				if e != nil {
					return e
				}
				secret.Close()
				publicBytes, e := public.Export(privateCtx)
				if e != nil {
					public.Close()
					return e
				}
				if e = use.current(privateCtx); e != nil {
					public.Close()
					return e
				}
				reserved, e := g.store.reserve(privateCtx, operation, options.Account, options.Purpose, uint32(index), publicBytes, groupReservationOptions{Generation: use.generation, Label: options.Label})
				if e != nil {
					public.Close()
					if !found && errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
						continue
					}
					return e
				}
				members := make([]preparedGroupMember, 64)
				for position := range members {
					nonce, e := master.AddressNonce(privateCtx, genesis, options.Account, options.Purpose, uint32(index), uint32(position))
					if e != nil {
						public.Close()
						return e
					}
					program, e := public.MercaWeaveCommitment(privateCtx, genesis, nonce)
					if e != nil {
						public.Close()
						return e
					}
					address, e := addresses.New(g.database.state.identity.Network(), 3, program)
					if e != nil {
						public.Close()
						return e
					}
					members[position] = preparedGroupMember{uint32(position), nonce, address}
				}
				public.Close()
				if e = use.current(privateCtx); e != nil {
					return e
				}
				completed, e := g.store.finish(privateCtx, reserved.RecordID, members, use.generation, false)
				if e != nil {
					return e
				}
				result = g.bound(completed)
				return nil
			}
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		})
	})
	return result, e
}
func (g *GroupManager) Inspect(ctx context.Context, group WalletGroup) (WalletGroup, error) {
	record, e := g.current(ctx, group)
	if e != nil {
		return WalletGroup{}, e
	}
	return g.bound(record), nil
}
func (g *GroupManager) Page(ctx context.Context, options GroupPageOptions) ([]WalletGroup, error) {
	if g == nil || g.database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if g.database.state.identity.Kind() == RPCBacked {
		return nil, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	rows, e := g.store.page(ctx, options)
	if e != nil {
		return nil, e
	}
	result := make([]WalletGroup, len(rows))
	for i, row := range rows {
		result[i] = g.bound(row)
	}
	return result, nil
}
func (g *GroupManager) Label(ctx context.Context, operation string, group WalletGroup, label string, authorize bool) (WalletGroup, error) {
	if !authorize {
		return WalletGroup{}, walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	current, e := g.current(ctx, group)
	if e != nil {
		return WalletGroup{}, e
	}
	if g.database.state.identity.Kind() == RPCBacked {
		return WalletGroup{}, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	record, e := g.store.metadata(ctx, operation, current.RecordID, &label, false)
	if e != nil {
		return WalletGroup{}, e
	}
	return g.bound(record), nil
}
func (g *GroupManager) Retire(ctx context.Context, operation string, group WalletGroup, authorize bool) (WalletGroup, error) {
	if !authorize {
		return WalletGroup{}, walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	current, e := g.current(ctx, group)
	if e != nil {
		return WalletGroup{}, e
	}
	if g.database.state.identity.Kind() == RPCBacked {
		return WalletGroup{}, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	record, e := g.store.metadata(ctx, operation, current.RecordID, nil, true)
	if e != nil {
		return WalletGroup{}, e
	}
	return g.bound(record), nil
}

// ReceiveCore delegates explicitly authorized issuance to the already qualified
// selected Core wallet. Its permanent local node/wallet binding cannot be moved.
func (g *GroupManager) ReceiveCore(ctx context.Context, operation string, options CoreReceiveOptions) (addresses.Address, error) {
	if !options.Authorize {
		return addresses.Address{}, walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if g == nil || g.database == nil || g.database.state.identity.Kind() != RPCBacked || g.core == nil {
		return addresses.Address{}, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	endpoint, scope, e := g.core.PublicBinding()
	if e != nil {
		return addresses.Address{}, e
	}
	if !endpoint.Network().Equal(g.database.state.identity.Network()) {
		return addresses.Address{}, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	binding := map[string]any{"scope": scope, "host": endpoint.Host(), "port": endpoint.Port(), "scheme": endpoint.Scheme()}
	e = g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		prior, e := internalCheckpoint(tx, "__sdk7_core_binding")
		if e != nil {
			return e
		}
		if prior != nil && !canonicalEqual(prior, binding, 4096) {
			// SDK10.10's public copier redacted native integer activation
			// heights. The durable wallet identity independently pins the full
			// network (verified above). Permit only this exact historical
			// projection at the same endpoint and wallet, retain its original
			// evidence, and replace it with the complete canonical scope.
			legacyScope := map[string]any{}
			for key, value := range scope {
				legacyScope[key] = value
			}
			for _, key := range []string{"mercahash_v2_height", "mercaweave_height", "witness_resource_height"} {
				if legacyScope[key] != nil {
					legacyScope[key] = "[REDACTED]"
				}
			}
			legacy := map[string]any{"scope": legacyScope, "host": endpoint.Host(), "port": endpoint.Port(), "scheme": endpoint.Scheme()}
			if !canonicalEqual(prior, legacy, 4096) {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			saved, e := internalCheckpoint(tx, "__sdk7_core_binding_legacy")
			if e != nil {
				return e
			}
			if saved != nil && !canonicalEqual(saved, prior, 4096) {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			if saved == nil {
				if e = saveInternalCheckpoint(tx, "__sdk7_core_binding_legacy", prior, true); e != nil {
					return e
				}
			}
			return saveInternalCheckpoint(tx, "__sdk7_core_binding", binding, true)
		}
		if prior == nil {
			return saveInternalCheckpoint(tx, "__sdk7_core_binding", binding, true)
		}
		return nil
	})
	if e != nil {
		return addresses.Address{}, e
	}
	options.OperationID = operation
	options.MercaWeave = true
	return g.core.Receive(ctx, options)
}

// PublicRecords uses the accepted bounded4097-row sample and sentinel. Only that
// bounded sample is sorted by reservation/member order; no historical sort or
// silent truncation is introduced. Concurrent completion order cannot reorder it.
func (g *GroupManager) PublicRecords(ctx context.Context, authorize bool) (mercaweave.Records, error) {
	var result mercaweave.Records
	if !authorize {
		return result, walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if g == nil || g.wallet == nil {
		return result, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	e := g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return use.session.withMaster(ctx, func(privateCtx context.Context, master *native.MasterSeed, session sessionUse) error {
			var rows [][]any
			e := g.database.atomic(privateCtx, false, func(tx *sqlite.Tx) error {
				page, e := tx.Query("SELECT g.sequence,g.account,g.purpose,g.group_index,m.address_index,CASE WHEN typeof(g.public_key)='blob' AND length(g.public_key)=1952 THEN g.public_key ELSE NULL END,CASE WHEN typeof(m.nonce)='blob' AND length(m.nonce)=32 THEN m.nonce ELSE NULL END FROM wallet_group_members m CROSS JOIN wallet_groups g WHERE g.sequence=m.group_sequence ORDER BY m.address_sequence LIMIT 4097", 4097)
				if e != nil {
					return e
				}
				if page.More || len(page.Rows) < 1 || len(page.Rows) > 4096 {
					return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
				}
				rows = page.Rows
				return nil
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				if len(row) != 7 {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				for i := 0; i < 5; i++ {
					n, e := rowNumber(row, i)
					if e != nil || n < 0 || i == 0 && n < 1 || i > 0 && n > math.MaxUint32 || i == 2 && n > 2 || i == 4 && n > 63 {
						return walletError(sdk.INVALID_RECOVERY_RECORD)
					}
				}
			}
			sort.Slice(rows, func(i, j int) bool {
				a, b := rows[i][0].(int64), rows[j][0].(int64)
				if a == b {
					return rows[i][4].(int64) < rows[j][4].(int64)
				}
				return a < b
			})
			entries := make([]mercaweave.Entry, len(rows))
			for i, row := range rows {
				public, ok := row[5].([]byte)
				if !ok {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				nonce, ok := row[6].([]byte)
				if !ok {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				entries[i], e = mercaweave.NewEntry(uint32(row[1].(int64)), uint32(row[2].(int64)), uint32(row[3].(int64)), uint32(row[4].(int64)), public, nonce)
				if e != nil {
					return e
				}
			}
			provisional, e := mercaweave.NewRecords(g.database.state.identity.Network(), entries, make([]byte, 48))
			if e != nil {
				return e
			}
			metadata, e := provisional.Metadata()
			if e != nil {
				return e
			}
			genesis, e := native.GenesisFromNetwork(provisional.Network())
			if e != nil {
				return e
			}
			mac, e := master.GroupRecordsMAC(privateCtx, genesis, metadata)
			if e != nil {
				return e
			}
			if e = use.current(privateCtx); e != nil {
				return e
			}
			result, e = mercaweave.NewRecords(provisional.Network(), entries, mac)
			return e
		})
	})
	return result, e
}

// TrustMonitoringSigner is explicit independent watch-only trust configuration.
// Replacement requires the exact old commitment and an immutable operation proof.
func (g *GroupManager) TrustMonitoringSigner(ctx context.Context, operation string, commitment []byte, evidence string, previous []byte, authorize bool) error {
	if !authorize {
		return walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if g == nil || g.database == nil || g.database.state.identity.Kind() != WatchOnly || !operationPattern.MatchString(operation) || !commitmentPattern.MatchString(evidence) || len(commitment) != 32 || previous != nil && len(previous) != 32 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	var old any
	if previous != nil {
		old = hex.EncodeToString(previous)
	}
	details := map[string]any{"commitment": hex.EncodeToString(commitment), "evidence": evidence, "previous": old}
	name := "__sdk7_trust_" + shaHex([]byte(operation))
	return g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		prior, e := internalCheckpoint(tx, name)
		if e != nil {
			return e
		}
		if prior != nil {
			if !canonicalEqual(prior, details, 4096) {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			return nil
		}
		current, e := internalCheckpoint(tx, "__sdk7_monitor_signer")
		if e != nil {
			return e
		}
		if current != nil && current["commitment"] != details["commitment"] && current["commitment"] != old || current == nil && previous != nil {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if e = saveInternalCheckpoint(tx, "__sdk7_monitor_signer", map[string]any{"commitment": details["commitment"], "evidence": evidence}, true); e != nil {
			return e
		}
		if e = saveInternalCheckpoint(tx, name, details, true); e != nil {
			return e
		}
		return walletAudit(tx, "GROUP_MONITOR_TRUST", map[string]any{"operation": operation, "commitment": details["commitment"]}, nil)
	})
}

type MonitoringSignerLocator struct{ Account, Branch, Index uint32 }

// MonitoringCertificate authenticates exact native-MAC-checked records with the
// permanent Standard PQ locator. It does not establish freshness or readiness.
func (g *GroupManager) MonitoringCertificate(ctx context.Context, records mercaweave.Records, authorize bool) (mercaweave.MonitoringCertificate, MonitoringSignerLocator, error) {
	var certificate mercaweave.MonitoringCertificate
	var locator MonitoringSignerLocator
	if !authorize {
		return certificate, locator, walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if g == nil || g.wallet == nil || !records.Valid() || !records.Network().Equal(g.database.state.identity.Network()) {
		return certificate, locator, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	e := g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		manager, e := NewKeyManager(use.session, g.database)
		if e != nil {
			return e
		}
		key, e := manager.Derive(ctx, "mw.monitoring-signer.v1", DeriveOptions{Account: 0, Branch: 1})
		if e != nil {
			return e
		}
		locator = MonitoringSignerLocator{key.Account, key.Branch, key.Index}
		return use.session.withMaster(ctx, func(privateCtx context.Context, master *native.MasterSeed, session sessionUse) error {
			if e := records.VerifyPrivate(privateCtx, master, mercaweave.PrivateRecordOptions{MaximumGroups: g.policy.MaximumImportGroups, RequireLock: g.wallet.state.requireLock}); e != nil {
				return e
			}
			genesis, e := native.GenesisFromNetwork(records.Network())
			if e != nil {
				return e
			}
			secret, public, e := master.DeriveStandard(privateCtx, genesis, key.Account, key.Branch, key.Index, native.SecretOptions{RequireLock: g.wallet.state.requireLock})
			if e != nil {
				return e
			}
			defer secret.Close()
			defer public.Close()
			exported, e := public.Export(privateCtx)
			if e != nil {
				return e
			}
			if !bytes.Equal(exported, key.PublicKey) {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			serialized, e := records.Serialized()
			if e != nil {
				return e
			}
			signature, signError := secret.Sign(privateCtx, serialized, []byte(mercaweave.MonitoringSignatureContext))
			if len(signature) == native.SignatureBytes {
				certificate, e = mercaweave.NewMonitoringCertificate(exported, signature)
				if e != nil {
					return e
				}
			}
			if signError != nil {
				return signError
			}
			return use.current(privateCtx)
		})
	})
	return certificate, locator, e
}
