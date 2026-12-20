// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

// AddressManager borrows explicit public storage and optional private custody.
// Watch-only construction accepts no private owner; read-only services must use
// that form. Zero is invalid. Allocation never establishes financial readiness.
type AddressManager struct {
	database *Database
	wallet   *Encrypted
}

func NewAddressManager(database *Database, wallet *Encrypted) (*AddressManager, error) {
	if database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := database.Identity()
	if e != nil {
		return nil, e
	}
	if wallet == nil {
		if identity.Kind() != WatchOnly {
			return nil, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
		}
	} else {
		owned, e := wallet.Database()
		if e != nil {
			return nil, e
		}
		if owned.state != database.state {
			return nil, walletError(sdk.INVALID_PARAMETER)
		}
	}
	return &AddressManager{database, wallet}, nil
}
func (a *AddressManager) Allocate(ctx context.Context, operation string, options DeriveOptions) (AddressRecord, error) {
	var result AddressRecord
	if a == nil || a.database == nil || !operationPattern.MatchString(operation) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if a.wallet == nil {
		return result, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	if e := a.database.atomic(ctx, false, requireIssuance); e != nil {
		return result, e
	}
	e := a.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		_, exists, e := a.database.KeyRecord(ctx, operation)
		if e != nil {
			return e
		}
		manager, e := NewKeyManager(use.session, a.database)
		if e != nil {
			return e
		}
		record, e := manager.Derive(ctx, operation, options)
		if e != nil {
			return e
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		program, e := hex.DecodeString(record.Commitment)
		if e != nil {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		address, e := addresses.New(a.wallet.state.identity.Network(), 2, program)
		if e != nil {
			return e
		}
		result, e = a.database.RegisterAddress(ctx, operation, address, AddressRegistration{KeySequence: record.Sequence, Origin: Derived, Generation: use.generation, FreshDerivation: !exists})
		return e
	})
	return result, e
}
func (a *AddressManager) AllocateImported(ctx context.Context, operation string, key KeyRecord) (AddressRecord, error) {
	var result AddressRecord
	if a == nil || a.database == nil || a.wallet == nil || key.Origin != Imported {
		return result, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	if !operationPattern.MatchString(operation) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if e := a.database.atomic(ctx, false, requireIssuance); e != nil {
		return result, e
	}
	e := a.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return a.wallet.withImported(ctx, use, key, func(ctx context.Context, seed *native.MasterSeed) error {
			secret, public, e := seed.Keypair(ctx, native.SecretOptions{RequireLock: a.wallet.state.requireLock})
			if e != nil {
				return e
			}
			defer secret.Close()
			defer public.Close()
			commitment, e := public.StandardCommitment(ctx)
			if e != nil {
				return e
			}
			if hex.EncodeToString(commitment) != key.Commitment {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if e = use.current(ctx); e != nil {
				return e
			}
			address, e := addresses.New(a.wallet.state.identity.Network(), 2, commitment)
			if e != nil {
				return e
			}
			result, e = a.database.RegisterAddress(ctx, operation, address, AddressRegistration{KeySequence: key.Sequence, Origin: Imported, Generation: use.generation})
			return e
		})
	})
	return result, e
}
func (a *AddressManager) Watch(ctx context.Context, operation string, address addresses.Address, authorize bool) (AddressRecord, error) {
	if a == nil || a.database == nil || !operationPattern.MatchString(operation) {
		return AddressRecord{}, walletError(sdk.INVALID_PARAMETER)
	}
	if !authorize {
		return AddressRecord{}, walletError(sdk.FINANCIAL_READINESS_FAILED)
	}
	if a.wallet != nil {
		return AddressRecord{}, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	identity, e := a.database.Identity()
	if e != nil {
		return AddressRecord{}, e
	}
	if !address.Network().Equal(identity.Network()) {
		return AddressRecord{}, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	if address.Kind() != addresses.StandardPQ {
		return AddressRecord{}, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	if e = a.database.atomic(ctx, false, requireIssuance); e != nil {
		return AddressRecord{}, e
	}
	return a.database.RegisterAddress(ctx, operation, address, AddressRegistration{})
}
func (a *AddressManager) Destination(text string) (addresses.Address, error) {
	if a == nil || a.database == nil {
		return addresses.Address{}, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := a.database.Identity()
	if e != nil {
		return addresses.Address{}, e
	}
	return addresses.Parse(text, identity.Network())
}
func (a *AddressManager) Page(ctx context.Context, after int64, limit int) ([]AddressRecord, error) {
	if a == nil || a.database == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return a.database.AddressPage(ctx, after, limit)
}
func (a *AddressManager) Lookup(ctx context.Context, script []byte) (AddressRecord, bool, error) {
	if a == nil || a.database == nil {
		return AddressRecord{}, false, walletError(sdk.INVALID_PARAMETER)
	}
	return a.database.AddressLookup(ctx, script)
}
