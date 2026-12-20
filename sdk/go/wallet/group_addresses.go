// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

// GroupAddress is immutable permanently owned address/distribution evidence.
// An empty distribution operation means the prepared address has not been issued.
type GroupAddress struct {
	walletID, genesis, groupID string
	position                   uint32
	nonce                      []byte
	record                     AddressRecord
	distribution               string
}

func (a GroupAddress) WalletID() string    { return a.walletID }
func (a GroupAddress) GenesisHash() string { return a.genesis }
func (a GroupAddress) GroupID() string     { return a.groupID }
func (a GroupAddress) Position() uint32    { return a.position }
func (a GroupAddress) Nonce() []byte       { return bytes.Clone(a.nonce) }
func (a GroupAddress) Address() string     { return a.record.Address }
func (a GroupAddress) Script() []byte      { return bytes.Clone(a.record.Script) }
func (a GroupAddress) Record() AddressRecord {
	r := a.record
	r.Script = bytes.Clone(r.Script)
	return r
}
func (a GroupAddress) DistributionOperation() (string, bool) {
	return a.distribution, a.distribution != ""
}

// GroupAddressManager borrows its explicitly configured group controller. A
// watch-only manager inherits no private wallet/seed owner. Zero is invalid.
type GroupAddressManager struct{ groups *GroupManager }

func NewGroupAddressManager(groups *GroupManager) (*GroupAddressManager, error) {
	if groups == nil || groups.database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if _, e := groups.database.Identity(); e != nil {
		return nil, e
	}
	return &GroupAddressManager{groups}, nil
}

func (g *GroupManager) ownershipFailure(ctx context.Context, group string) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()
	if e := initializeRecovery(cleanup, g.database, "MERCAWEAVE_RECORDS", map[string]any{"reason": "GROUP_ADDRESS_OWNERSHIP_MISMATCH", "group": group}); e != nil {
		return e
	}
	return walletError(sdk.INVALID_RECOVERY_RECORD)
}
func (a *GroupAddressManager) record(ctx context.Context, group StoredGroup, record AddressRecord, operation string) (GroupAddress, error) {
	var zero GroupAddress
	if record.Origin != MercaWeaveOrigin || !uuidPattern.MatchString(record.RecordID) || record.Sequence < 1 || record.KeySequence != 0 || operation != "" && !operationPattern.MatchString(operation) {
		return zero, a.groups.ownershipFailure(ctx, group.RecordID)
	}
	parsed, e := addresses.Parse(record.Address, a.groups.database.state.identity.Network())
	if e != nil || parsed.Kind() != addresses.MercaWeave || !bytes.Equal(parsed.ScriptPubKey(), record.Script) {
		return zero, a.groups.ownershipFailure(ctx, group.RecordID)
	}
	var position uint32
	var nonce []byte
	e = a.groups.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT address_index,CASE WHEN typeof(nonce)='blob' AND length(nonce)=32 THEN nonce ELSE NULL END FROM wallet_group_members WHERE address_sequence=? AND group_sequence=?", record.Sequence, group.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 2 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		n, e := rowNumber(row, 0)
		if e != nil || n < 0 || n > 63 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		b, ok := row[1].([]byte)
		if !ok || len(b) != 32 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		position = uint32(n)
		nonce = bytes.Clone(b)
		return nil
	})
	if e != nil {
		if errors.Is(e, sdk.INVALID_RECOVERY_RECORD) {
			return zero, a.groups.ownershipFailure(ctx, group.RecordID)
		}
		return zero, e
	}
	record.Script = bytes.Clone(record.Script)
	return GroupAddress{a.groups.database.state.identity.WalletID(), a.groups.database.state.identity.Network().GenesisHash(), group.RecordID, position, nonce, record, operation}, nil
}

// withOwnedGroupKey is package-private scoped authority. Stored public identity,
// vault binding and deterministic native derivation must all match before use.
func (g *GroupManager) withOwnedGroupKey(ctx context.Context, use custodyUse, group StoredGroup, work func(context.Context, *native.MasterSeed, *native.SecretKey, *native.PublicKey) error) error {
	if g == nil || g.wallet == nil || work == nil || group.Origin != "DERIVED" && group.Origin != "RECOVERED" || group.State != "READY" {
		return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	return use.session.withMaster(ctx, func(ctx context.Context, master *native.MasterSeed, session sessionUse) error {
		if e := use.current(ctx); e != nil {
			return e
		}
		if e := session.current(ctx); e != nil {
			return e
		}
		vault, found, e := g.database.Vault(ctx)
		if e != nil {
			return e
		}
		if !found || vault.RecordID != group.VaultRecordID || vault.Generation != use.generation {
			return walletError(sdk.WALLET_LOCKED)
		}
		genesis, e := native.GenesisFromNetwork(g.database.state.identity.Network())
		if e != nil {
			return e
		}
		secret, public, e := master.DeriveMercaWeave(ctx, genesis, group.Account, group.Purpose, group.GroupIndex, native.SecretOptions{RequireLock: g.wallet.state.requireLock})
		if e != nil {
			return e
		}
		defer secret.Close()
		defer public.Close()
		exported, e := public.Export(ctx)
		if e != nil {
			return e
		}
		if !bytes.Equal(exported, group.PublicKey) {
			return g.ownershipFailure(ctx, group.RecordID)
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		return work(ctx, master, secret, public)
	})
}

// Allocate commits a permanent one-time distribution before returning the exact
// native-verified owned address. Retirement never removes earlier distributions.
// A later error retains the committed identity; it is never redistributed.
func (a *GroupAddressManager) Allocate(ctx context.Context, operation string, group WalletGroup, authorize bool) (GroupAddress, error) {
	var result GroupAddress
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if a == nil || a.groups == nil || !operationPattern.MatchString(operation) || ctx == nil {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	g := a.groups
	current, e := g.current(ctx, group)
	if e != nil {
		return result, e
	}
	if g.library == nil {
		return result, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	perform := func(ctx context.Context, master *native.MasterSeed, public *native.PublicKey) error {
		raw, e := g.store.issue(ctx, operation, current.RecordID)
		if e != nil {
			return e
		}
		record, e := a.record(ctx, current, raw, operation)
		if e != nil {
			return e
		}
		result = record
		genesis, e := native.GenesisFromNetwork(g.database.state.identity.Network())
		if e != nil {
			return e
		}
		if master != nil {
			nonce, e := master.AddressNonce(ctx, genesis, current.Account, current.Purpose, current.GroupIndex, record.position)
			if e != nil {
				return e
			}
			if !bytes.Equal(nonce, record.nonce) {
				return g.ownershipFailure(ctx, current.RecordID)
			}
		}
		program, e := public.MercaWeaveCommitment(ctx, genesis, record.nonce)
		if e != nil {
			return e
		}
		parsed, e := addresses.Parse(record.Address(), g.database.state.identity.Network())
		if e != nil || !bytes.Equal(parsed.Program(), program) {
			return g.ownershipFailure(ctx, current.RecordID)
		}
		return nil
	}
	if g.wallet != nil {
		e = g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
			return g.withOwnedGroupKey(ctx, use, current, func(ctx context.Context, master *native.MasterSeed, _ *native.SecretKey, public *native.PublicKey) error {
				e := perform(ctx, master, public)
				if e != nil {
					return e
				}
				return use.current(ctx)
			})
		})
	} else {
		ctx, release, err := g.database.leaseContext(ctx)
		if err != nil {
			return result, err
		}
		defer release()
		public, err := g.library.ImportPublicKey(ctx, current.PublicKey)
		if err != nil {
			return result, err
		}
		defer public.Close()
		e = perform(ctx, nil, public)
	}
	return result, e
}

// Page returns copied public ownership and original distribution evidence. It
// verifies address/member consistency but does not grant financial authority.
func (a *GroupAddressManager) Page(ctx context.Context, group WalletGroup, after, limit int) ([]GroupAddress, error) {
	if a == nil || a.groups == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	g := a.groups
	current, e := g.current(ctx, group)
	if e != nil {
		return nil, e
	}
	rows, e := g.store.members(ctx, current.RecordID, after, limit)
	if e != nil {
		return nil, e
	}
	result := make([]GroupAddress, 0, len(rows))
	for _, row := range rows {
		operation := ""
		e := g.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			issued, e := dbOne(tx, "SELECT operation FROM wallet_group_issuance WHERE address_sequence=?", row.Address.Sequence)
			if e != nil {
				return e
			}
			if issued != nil {
				var ok bool
				operation, ok = issued[0].(string)
				if !ok || !operationPattern.MatchString(operation) {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
			}
			return nil
		})
		if e != nil {
			return nil, e
		}
		record, e := a.record(ctx, current, row.Address, operation)
		if e != nil {
			return nil, e
		}
		result = append(result, record)
	}
	return result, nil
}
func (a *GroupAddressManager) ReceiveCore(ctx context.Context, operation string, options CoreReceiveOptions) (addresses.Address, error) {
	if a == nil || a.groups == nil {
		return addresses.Address{}, walletError(sdk.INVALID_PARAMETER)
	}
	return a.groups.ReceiveCore(ctx, operation, options)
}
