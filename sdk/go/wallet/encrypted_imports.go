// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/custodyguard"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

func (w *Encrypted) ImportChildSeed(ctx context.Context, operation string, seed []byte, authorize bool) (KeyRecord, error) {
	if !authorize {
		return KeyRecord{}, walletError(sdk.FINANCIAL_READINESS_FAILED)
	}
	if w == nil || w.state == nil || !operationPattern.MatchString(operation) {
		return KeyRecord{}, walletError(sdk.INVALID_PARAMETER)
	}
	child, e := w.state.library.ImportMasterSeed(ctx, seed, native.SecretOptions{RequireLock: w.state.requireLock})
	if e != nil {
		return KeyRecord{}, e
	}
	defer child.Close()
	return w.ImportNativeChild(ctx, operation, child, true)
}

// ImportNativeChild borrows the input only for this call and preserves its
// encrypted recoverable seed before returning. It never takes caller ownership.
func (w *Encrypted) ImportNativeChild(ctx context.Context, operation string, child *native.MasterSeed, authorize bool) (KeyRecord, error) {
	var result KeyRecord
	if !authorize {
		return result, walletError(sdk.FINANCIAL_READINESS_FAILED)
	}
	if w == nil || w.state == nil || !operationPattern.MatchString(operation) || !w.state.library.OwnsMasterSeed(child) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	e := w.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		secret, public, e := child.Keypair(ctx, native.SecretOptions{RequireLock: w.state.requireLock})
		if e != nil {
			return e
		}
		defer secret.Close()
		defer public.Close()
		data, e := public.Export(ctx)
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
		db := w.state.database
		if e = db.ReserveImport(ctx, operation, use.generation); e != nil {
			return e
		}
		record, found, e := db.KeyRecord(ctx, operation)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		binding, e := CustodyContext(w.state.identity, record.RecordID, 2)
		if e != nil {
			return e
		}
		cipher, e := use.key.SealSeed(ctx, child, binding)
		if e != nil {
			return e
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		if e = db.FinishEncryptedImport(ctx, operation, data, hex.EncodeToString(commitment), cipher, use.generation); e != nil {
			return e
		}
		result, found, e = db.KeyRecord(ctx, operation)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return use.current(ctx)
	})
	return result, e
}
func sameKey(a, b KeyRecord) bool {
	return a.Sequence == b.Sequence && a.RecordID == b.RecordID && a.OperationID == b.OperationID && a.Origin == b.Origin && a.Account == b.Account && a.Branch == b.Branch && a.Index == b.Index && a.State == b.State && a.Commitment == b.Commitment && bytes.Equal(a.PublicKey, b.PublicKey)
}

// withImported lends a scoped opaque seed only to SDK controllers. Public export
// and signing capabilities are separately explicit; read-only controllers never
// receive this callback or retain the private wallet through a preview interface.
func (w *Encrypted) withImported(ctx context.Context, use custodyUse, record KeyRecord, work func(context.Context, *native.MasterSeed) error) error {
	if record.Origin != Imported || record.State != "READY" || work == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	s := w.state
	stored, found, e := s.database.KeyRecord(ctx, record.OperationID)
	if e != nil {
		return e
	}
	if !found || !sameKey(record, stored) {
		return walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	if e = use.current(ctx); e != nil {
		return e
	}
	cipher, e := s.database.EncryptedImport(ctx, record.Sequence)
	if e != nil {
		return e
	}
	binding, e := CustodyContext(s.identity, record.RecordID, 2)
	if e != nil {
		return e
	}
	seed, e := use.key.OpenSeed(ctx, binding, cipher, native.SecretOptions{RequireLock: s.requireLock})
	if e != nil {
		return e
	}
	defer seed.Close()
	s.mu.Lock()
	if s.closed || s.epoch != use.epoch || s.guard.Revoked() {
		s.mu.Unlock()
		return walletError(sdk.WALLET_LOCKED)
	}
	s.borrowed[seed] = struct{}{}
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.borrowed, seed); s.mu.Unlock() }()
	secret, public, e := seed.Keypair(ctx, native.SecretOptions{RequireLock: s.requireLock})
	if e != nil {
		return e
	}
	defer secret.Close()
	defer public.Close()
	data, e := public.Export(ctx)
	if e != nil {
		return e
	}
	if !bytes.Equal(data, record.PublicKey) {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if e = use.current(ctx); e != nil {
		return e
	}
	return work(ctx, seed)
}
func (w *Encrypted) ChangePassword(ctx context.Context, oldPassword, newPassword []byte, authorize bool) error {
	if !authorize {
		return walletError(sdk.FINANCIAL_READINESS_FAILED)
	}
	if len(oldPassword) < 1 || len(oldPassword) > 1024 || len(newPassword) < 1 || len(newPassword) > 1024 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return w.run(ctx, func(ctx context.Context) error {
		s := w.state
		s.mu.Lock()
		epoch := s.epoch
		guard := s.guard
		s.mu.Unlock()
		ctx = custodyguard.WithContext(ctx, guard)
		snapshot, found, e := s.database.Vault(ctx)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.RECOVERY_INCOMPLETE)
		}
		check := func() error {
			s.mu.Lock()
			valid := !s.closed && s.epoch == epoch && !guard.Revoked()
			s.mu.Unlock()
			if !valid {
				return walletError(sdk.WALLET_LOCKED)
			}
			return s.database.RequireGeneration(ctx, snapshot.Generation)
		}
		binding, e := CustodyContext(s.identity, snapshot.RecordID, 0)
		if e != nil {
			return e
		}
		key, e := s.library.UnwrapWalletKey(ctx, oldPassword, binding, snapshot.WrappedKey, native.SecretOptions{RequireLock: s.requireLock})
		if e != nil {
			return e
		}
		defer key.Close()
		if e = check(); e != nil {
			return e
		}
		seedBinding, e := CustodyContext(s.identity, snapshot.RecordID, 1)
		if e != nil {
			return e
		}
		master, e := key.OpenSeed(ctx, seedBinding, snapshot.MasterCipher, native.SecretOptions{RequireLock: s.requireLock})
		if e != nil {
			return e
		}
		defer master.Close()
		root, e := rootCommitment(ctx, master, s.identity.Network(), s.requireLock)
		if e != nil {
			return e
		}
		if root != s.identity.RootCommitment() {
			return walletError(sdk.INVALID_PARAMETER)
		}
		if e = check(); e != nil {
			return e
		}
		wrapped, e := key.Wrap(ctx, newPassword, binding)
		if e != nil {
			return e
		}
		if e = check(); e != nil {
			return e
		}
		if e = s.database.RewrapVault(ctx, snapshot.Generation, snapshot.WrappedKey, wrapped); e != nil {
			return e
		}
		return w.Lock()
	})
}
