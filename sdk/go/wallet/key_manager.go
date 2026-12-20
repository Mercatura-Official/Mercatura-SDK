// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

// KeyManager borrows a session and its exact public database context. It owns no
// independent private handles. Zero is invalid; Close belongs to those owners.
type KeyManager struct {
	session  *Session
	database *Database
}

func NewKeyManager(session *Session, database *Database) (*KeyManager, error) {
	if session == nil || database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if e := session.bindStore(database); e != nil {
		return nil, e
	}
	return &KeyManager{session, database}, nil
}

type DeriveOptions struct{ Account, Branch uint32 }

func (k *KeyManager) Derive(ctx context.Context, operation string, options DeriveOptions) (KeyRecord, error) {
	var result KeyRecord
	if k == nil || k.session == nil || k.database == nil || !operationPattern.MatchString(operation) || options.Branch > 1 {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if e := k.database.atomic(ctx, false, requireIssuance); e != nil {
		return result, e
	}
	identity, e := k.database.Identity()
	if e != nil {
		return result, e
	}
	if e = k.session.RequireContext(identity, identity.Network()); e != nil {
		return result, e
	}
	e = k.session.withMaster(ctx, func(privateCtx context.Context, master *native.MasterSeed, use sessionUse) error {
		if e := k.database.ReserveKey(privateCtx, operation, options.Account, options.Branch); e != nil {
			return e
		}
		record, found, e := k.database.KeyRecord(privateCtx, operation)
		if e != nil {
			return e
		}
		if !found || record.Origin != Derived {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		genesis, e := native.GenesisFromNetwork(identity.Network())
		if e != nil {
			return e
		}
		secret, public, e := master.DeriveStandard(privateCtx, genesis, record.Account, record.Branch, record.Index, native.SecretOptions{RequireLock: k.session.state.requireLock})
		if e != nil {
			return e
		}
		defer secret.Close()
		defer public.Close()
		data, e := public.Export(privateCtx)
		if e != nil {
			return e
		}
		commitment, e := public.StandardCommitment(privateCtx)
		if e != nil {
			return e
		}
		if e = use.current(privateCtx); e != nil {
			return e
		}
		if e = k.database.FinishKey(privateCtx, operation, data, hex.EncodeToString(commitment), false); e != nil {
			return e
		}
		result, found, e = k.database.KeyRecord(privateCtx, operation)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return use.current(privateCtx)
	})
	return result, e
}

// ImportChildSeed is an explicitly authorized RAM-only import. Encrypted vaults
// require Encrypted.ImportChildSeed so successful imports remain recoverable.
func (k *KeyManager) ImportChildSeed(ctx context.Context, operation string, seed []byte, profile network.Parameters, authorize bool) (KeyRecord, error) {
	var result KeyRecord
	if k == nil || k.database == nil || k.session == nil || !operationPattern.MatchString(operation) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if !authorize {
		return result, walletError(sdk.FINANCIAL_READINESS_FAILED)
	}
	identity, e := k.database.Identity()
	if e != nil {
		return result, e
	}
	if !profile.Equal(identity.Network()) {
		return result, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	_, vault, e := k.database.Vault(ctx)
	if e != nil {
		return result, e
	}
	if vault {
		return result, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	e = k.session.withMaster(ctx, func(privateCtx context.Context, _ *native.MasterSeed, use sessionUse) error {
		library := k.session.state.library
		if library == nil {
			return walletError(sdk.CAPABILITY_UNAVAILABLE)
		}
		child, e := library.ImportMasterSeed(privateCtx, seed, native.SecretOptions{RequireLock: k.session.state.requireLock})
		if e != nil {
			return e
		}
		retained := false
		defer func() {
			if !retained {
				child.Close()
			}
		}()
		secret, public, e := child.Keypair(privateCtx, native.SecretOptions{RequireLock: k.session.state.requireLock})
		if e != nil {
			return e
		}
		defer secret.Close()
		defer public.Close()
		data, e := public.Export(privateCtx)
		if e != nil {
			return e
		}
		commitment, e := public.StandardCommitment(privateCtx)
		if e != nil {
			return e
		}
		if e = use.current(privateCtx); e != nil {
			return e
		}
		name := hex.EncodeToString(commitment)
		state := k.session.state
		state.mu.Lock()
		if state.closed || state.guard.Revoked() {
			state.mu.Unlock()
			return walletError(sdk.WALLET_LOCKED)
		}
		if state.imports[name] == nil {
			if len(state.imports) >= state.importLimit {
				state.mu.Unlock()
				return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			state.imports[name] = child
			retained = true
		}
		state.mu.Unlock()
		if e = k.database.FinishKey(privateCtx, operation, data, name, true); e != nil {
			if retained {
				state.mu.Lock()
				delete(state.imports, name)
				state.mu.Unlock()
				child.Close()
				retained = false
			}
			return e
		}
		var found bool
		result, found, e = k.database.KeyRecord(privateCtx, operation)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return use.current(privateCtx)
	})
	return result, e
}
func (k *KeyManager) Page(ctx context.Context, after int64, limit int) ([]KeyRecord, error) {
	if k == nil || k.database == nil || k.session == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := k.database.Identity()
	if e != nil {
		return nil, e
	}
	if e = k.session.RequireContext(identity, identity.Network()); e != nil {
		return nil, e
	}
	return k.database.KeyPage(ctx, after, limit)
}
