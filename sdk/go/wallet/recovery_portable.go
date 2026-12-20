// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

const recoveryRanges = "__sdk6_recover_account:"
const recoveryVerify = "__sdk6_recover_verify"

func publishPortable(ctx context.Context, destination string, record []byte) (string, error) {
	if ctx == nil {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	if e := privatePath(destination); e != nil {
		return "", e
	}
	if ctx.Err() != nil {
		return "", walletContextError(ctx)
	}
	parent := filepath.Dir(destination)
	temp, e := os.MkdirTemp(parent, ".sdk10-portable-")
	if e != nil {
		return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer os.RemoveAll(temp)
	stage := filepath.Join(temp, "record")
	file, e := createPrivateFile(stage)
	if e != nil {
		return "", e
	}
	if _, e = file.Write(record); e == nil {
		e = file.Sync()
	}
	closed := file.Close()
	if e != nil || closed != nil {
		return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if ctx.Err() != nil {
		return "", walletContextError(ctx)
	}
	if e = os.Link(stage, destination); e != nil {
		if os.IsExist(e) {
			return "", walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if e = os.Remove(stage); e != nil {
		return destination, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if e = syncDirectory(parent); e != nil {
		return destination, e
	}
	return destination, nil
}

// ExportSeedRecord explicitly publishes a plaintext portable .pqseed recovery
// record. This intentional secret export makes one managed record buffer, cleared
// after writing; Go does not guarantee erasure. Protect the private destination.
// Exhausted 2^32 counters cannot fit the Core record and are never truncated.
func ExportSeedRecord(ctx context.Context, wallet *Encrypted, destination string, account uint32, authorize bool) (string, error) {
	if !authorize {
		return "", walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if wallet == nil || wallet.state == nil {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	if e := privatePath(destination); e != nil {
		return "", e
	}
	if _, e := os.Lstat(destination); !os.IsNotExist(e) {
		return "", walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	var result string
	e := wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return use.session.withMaster(ctx, func(ctx context.Context, master *native.MasterSeed, session sessionUse) error {
			metadata := native.SeedMetadata{Account: account}
			e := wallet.state.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
				page, e := tx.Query("SELECT branch,next_index FROM key_counters WHERE account=? ORDER BY branch", 2, account)
				if e != nil {
					return e
				}
				if page.More {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				for _, row := range page.Rows {
					branch, e := rowNumber(row, 0)
					if e != nil {
						return e
					}
					index, e := rowNumber(row, 1)
					if e != nil || index < 0 || index > math.MaxUint32 {
						return walletError(sdk.RECOVERY_RANGE_EXCEEDED)
					}
					if branch == 0 {
						metadata.NextReceiving = uint32(index)
					} else if branch == 1 {
						metadata.NextChange = uint32(index)
					} else {
						return walletError(sdk.INVALID_RECOVERY_RECORD)
					}
				}
				return nil
			})
			if e != nil {
				return e
			}
			genesis, e := native.GenesisFromNetwork(wallet.state.identity.Network())
			if e != nil {
				return e
			}
			record, e := master.ExportPortable(ctx, genesis, native.PortableSeed, &metadata, true)
			if e != nil {
				return e
			}
			defer clear(record)
			if e = use.current(ctx); e != nil {
				return e
			}
			result, e = publishPortable(ctx, destination, record)
			return e
		})
	})
	return result, e
}

// ExportPrivateRecord explicitly publishes one imported plaintext .pqkey record.
// It never exports the wallet root or invokes a blockchain service.
func ExportPrivateRecord(ctx context.Context, wallet *Encrypted, key KeyRecord, destination string, authorize bool) (string, error) {
	if !authorize {
		return "", walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if wallet == nil || wallet.state == nil || key.Origin != Imported {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	if e := privatePath(destination); e != nil {
		return "", e
	}
	if _, e := os.Lstat(destination); !os.IsNotExist(e) {
		return "", walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	var result string
	e := wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return wallet.withImported(ctx, use, key, func(ctx context.Context, child *native.MasterSeed) error {
			genesis, e := native.GenesisFromNetwork(wallet.state.identity.Network())
			if e != nil {
				return e
			}
			record, e := child.ExportPortable(ctx, genesis, native.PortableKey, nil, true)
			if e != nil {
				return e
			}
			defer clear(record)
			if e = use.current(ctx); e != nil {
				return e
			}
			result, e = publishPortable(ctx, destination, record)
			return e
		})
	})
	return result, e
}
func encryptedFromMaster(ctx context.Context, path string, master *native.MasterSeed, profile network.Parameters, password []byte, library *native.Library, kind Kind, options EncryptedOptions) (*Encrypted, error) {
	root, e := rootCommitment(ctx, master, profile, options.RequireLock)
	if e != nil {
		return nil, e
	}
	id, e := uuid()
	if e != nil {
		return nil, e
	}
	identity, e := NewIdentity(id, kind, profile, root)
	if e != nil {
		return nil, e
	}
	database, e := CreateDatabase(ctx, path, identity, options.StoragePolicy)
	if e != nil {
		return nil, e
	}
	wallet, e := OpenEncrypted(ctx, database, library, options)
	if e != nil {
		database.Close()
		return nil, e
	}
	success := false
	defer func() {
		if !success {
			wallet.Close()
		}
	}()
	key, e := library.GenerateWalletKey(ctx, native.SecretOptions{RequireLock: options.RequireLock})
	if e != nil {
		return nil, e
	}
	defer key.Close()
	record, e := uuid()
	if e != nil {
		return nil, e
	}
	wrapContext, e := CustodyContext(identity, record, 0)
	if e != nil {
		return nil, e
	}
	seedContext, e := CustodyContext(identity, record, 1)
	if e != nil {
		return nil, e
	}
	wrapped, e := key.Wrap(ctx, password, wrapContext)
	if e != nil {
		return nil, e
	}
	cipher, e := key.SealSeed(ctx, master, seedContext)
	if e != nil {
		return nil, e
	}
	if e = database.InitializeVault(ctx, record, wrapped, cipher); e != nil {
		return nil, e
	}
	success = true
	return wallet, nil
}

// RestorePortableOptions requires an explicit Core portable format. Empty Kind
// selects Private; OfflineSigner is also supported. No freshness is inferred.
type RestorePortableOptions struct {
	Format    native.PortableFormat
	Kind      Kind
	Encrypted EncryptedOptions
}

// RestorePortable authenticates the established record with the native engine,
// then creates independent encrypted custody in a new directory. Seed counters
// are retained as recovery targets, never as proof of current complete issuance.
// It returns locked, under independent issuance and financial reconciliation holds.
func RestorePortable(ctx context.Context, source, destination string, password []byte, profile network.Parameters, library *native.Library, options RestorePortableOptions, authorize bool) (string, error) {
	if !authorize {
		return "", walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if ctx == nil || library == nil || !profile.Valid() || !validPassword(password) || options.Format != native.PortableSeed && options.Format != native.PortableKey {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	kind := options.Kind
	if kind == "" {
		kind = Private
	}
	if kind != Private && kind != OfflineSigner {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	if e := privatePath(destination); e != nil {
		return "", e
	}
	if _, e := os.Lstat(destination); !os.IsNotExist(e) {
		return "", walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	input, before, e := openPrivateFile(source)
	if e != nil {
		return "", e
	}
	length := int64(144)
	if options.Format == native.PortableKey {
		length = 160
	}
	if before.Size() != length {
		input.Close()
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	record := make([]byte, int(length))
	defer clear(record)
	if _, e = io.ReadFull(input, record); e != nil {
		input.Close()
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	opened, e := input.Stat()
	closed := input.Close()
	after, statError := privateFile(source)
	if e != nil || closed != nil || statError != nil || !sameFileStamp(before, opened) || !sameFileStamp(before, after) {
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	genesis, e := native.GenesisFromNetwork(profile)
	if e != nil {
		return "", e
	}
	master, metadata, e := library.ImportPortable(ctx, record, genesis, options.Format, native.SecretOptions{RequireLock: options.Encrypted.RequireLock})
	if e != nil {
		return "", e
	}
	defer master.Close()
	parent := filepath.Dir(destination)
	temp, e := os.MkdirTemp(parent, ".sdk10-portable-restore-")
	if e != nil {
		return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer os.RemoveAll(temp)
	var wallet *Encrypted
	if options.Format == native.PortableSeed {
		wallet, e = encryptedFromMaster(ctx, filepath.Join(temp, "wallet.sqlite"), master, profile, password, library, kind, options.Encrypted)
	} else {
		wallet, e = CreateEncrypted(ctx, filepath.Join(temp, "wallet.sqlite"), profile, password, library, kind, options.Encrypted)
	}
	if e != nil {
		return "", e
	}
	defer wallet.Close()
	if options.Format == native.PortableKey {
		if e = wallet.Unlock(ctx, password); e != nil {
			return "", e
		}
		key, e := wallet.ImportNativeChild(ctx, "portable-import", master, true)
		if e != nil {
			return "", e
		}
		manager, e := NewAddressManager(wallet.state.database, wallet)
		if e != nil {
			return "", e
		}
		if _, e = manager.AllocateImported(ctx, "portable-imported-address", key); e != nil {
			return "", e
		}
	}
	category := "MASTER_SEED"
	if options.Format == native.PortableKey {
		category = "PRIVATE_CHILD_KEY"
	}
	if e = initializeRecovery(ctx, wallet.state.database, category, map[string]any{"portable_sha256": shaHex(record)}); e != nil {
		return "", e
	}
	if options.Format == native.PortableSeed {
		e = wallet.state.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if _, e := tx.Exec("INSERT INTO key_counters VALUES(?,?,?)", metadata.Account, 0, metadata.NextReceiving); e != nil {
				return e
			}
			if _, e := tx.Exec("INSERT INTO key_counters VALUES(?,?,?)", metadata.Account, 1, metadata.NextChange); e != nil {
				return e
			}
			return saveInternalCheckpoint(tx, recoveryRanges+fmt.Sprintf("%08x", metadata.Account), map[string]any{"account": metadata.Account, "targets": []uint32{metadata.NextReceiving, metadata.NextChange}, "branch": 0, "index": 0}, false)
		})
		if e != nil {
			return "", e
		}
	}
	if e = wallet.Close(); e != nil {
		return "", e
	}
	if ctx.Err() != nil {
		return "", walletContextError(ctx)
	}
	if e = syncDirectory(temp); e != nil {
		return "", e
	}
	if e = os.Mkdir(destination, 0700); e != nil {
		if os.IsExist(e) {
			return "", walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	claim, e := os.Lstat(destination)
	if e != nil {
		return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if e = replaceOwnedDirectory(temp, destination, claim); e != nil {
		current, statError := os.Lstat(destination)
		if statError == nil && os.SameFile(claim, current) {
			_ = os.Remove(destination)
		}
		return "", e
	}
	if e = syncDirectory(parent); e != nil {
		return destination, e
	}
	return destination, nil
}
