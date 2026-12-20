// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"time"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

const backupMagic = "MCA6BKP1"

// BackupPolicy bounds streaming work. Zero fields select 64 KiB chunks, a 1 GiB
// snapshot cap, 120 seconds and 128 pages per copy. Nil free-space reserve means
// 64 MiB; an explicit zero remains supported. It imposes no lifetime record cap.
type BackupPolicy struct {
	ChunkBytes           int
	MaximumSnapshotBytes int64
	MaximumDuration      time.Duration
	CopyPages            int
	MinimumFreeBytes     *uint64
}
type backupPolicy struct {
	chunk, pages int
	maximum      int64
	duration     time.Duration
	minimum      uint64
}

func (p BackupPolicy) normalized() (backupPolicy, error) {
	v := backupPolicy{65536, 128, 1073741824, 120 * time.Second, 67108864}
	if p.ChunkBytes != 0 {
		v.chunk = p.ChunkBytes
	}
	if p.MaximumSnapshotBytes != 0 {
		v.maximum = p.MaximumSnapshotBytes
	}
	if p.MaximumDuration != 0 {
		v.duration = p.MaximumDuration
	}
	if p.CopyPages != 0 {
		v.pages = p.CopyPages
	}
	if p.MinimumFreeBytes != nil {
		v.minimum = *p.MinimumFreeBytes
	}
	if v.chunk < 4096 || v.chunk > 1048576 || v.maximum < 1048576 || v.maximum > 1<<50 || v.duration < time.Second || v.duration > 24*time.Hour || v.pages < 1 || v.pages > 4096 || v.minimum > 1<<63-1 {
		return v, walletError(sdk.INVALID_PARAMETER)
	}
	return v, nil
}

// BackupReceipt records an actually published no-overwrite file. A nonempty Path
// alongside an error means publication completed but a later receipt step failed.
// Authentication alone does not establish freshness or financial readiness.
type BackupReceipt struct {
	BackupID, Category, Path, SHA256 string
	SnapshotBytes                    int64
}

// BackupOptions borrows an optional complete submission journal. The journal is
// mandatory when wallet submission records exist; it is never inferred or omitted.
type BackupOptions struct {
	Policy  BackupPolicy
	Journal *transactions.Journal
}

func backupBudget(ctx context.Context, parent string, p backupPolicy) error {
	if ctx == nil {
		return walletError(sdk.INVALID_PARAMETER)
	}
	if ctx.Err() != nil {
		return walletContextError(ctx)
	}
	free, e := filesystemFree(parent)
	if e != nil {
		return e
	}
	if free < p.minimum {
		return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return nil
}
func syncDirectory(path string) error {
	file, e := os.Open(path)
	if e != nil {
		return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	e = file.Sync()
	closed := file.Close()
	if e != nil || closed != nil {
		return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return nil
}
func hashBackupFile(ctx context.Context, path string, p backupPolicy) (string, error) {
	file, _, e := openPrivateFile(path)
	if e != nil {
		return "", e
	}
	defer file.Close()
	digest := sha256.New()
	buffer := make([]byte, 1048576)
	for {
		if e = backupBudget(ctx, filepath.Dir(path), p); e != nil {
			return "", e
		}
		n, readError := file.Read(buffer)
		if n > 0 {
			digest.Write(buffer[:n])
		}
		if readError == io.EOF {
			break
		}
		if readError != nil {
			return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}
func backupFingerprint(tx *sqlite.Tx) ([]int64, error) {
	queries := []string{"SELECT revision FROM wallet_sync WHERE singleton=1", "SELECT coalesce(max(sequence),0) FROM wallet_keys", "SELECT coalesce(max(sequence),0) FROM wallet_addresses", "SELECT coalesce(max(sequence),0) FROM wallet_audit", "SELECT coalesce((SELECT generation FROM encrypted_vault WHERE singleton=1),0)"}
	values := make([]int64, len(queries))
	for i, query := range queries {
		row, e := dbOne(tx, query)
		if e != nil {
			return nil, e
		}
		n, e := rowNumber(row, 0)
		if e != nil || n < 0 {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		values[i] = n
	}
	return values, nil
}
func BackupContext(header map[string]any, index uint32, chunk uint64, length uint32) ([]byte, error) {
	encoded, e := walletJSON(header, 8192)
	if e != nil {
		return nil, e
	}
	text, e := cursorString(header, "identity")
	if e != nil {
		return nil, e
	}
	identity, e := DecodeIdentity(text)
	if e != nil {
		return nil, e
	}
	backupID, e := cursorString(header, "backup_id")
	if e != nil {
		return nil, e
	}
	idBytes, e := uuidBytes(backupID)
	if e != nil {
		return nil, e
	}
	h := sha256.Sum256(encoded)
	context := append([]byte("SDK6BAK1"), h[:]...)
	context = append(context, idBytes...)
	context = append(context, identity.Network().GenesisBytes()...)
	context = binary.LittleEndian.AppendUint32(context, index)
	context = binary.LittleEndian.AppendUint64(context, chunk)
	context = binary.LittleEndian.AppendUint32(context, length)
	context = binary.LittleEndian.AppendUint64(context, 1)
	if len(context) != 112 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return context, nil
}

// CreateBackup captures opaque encrypted custody, durable wallet state and any
// required submission journal in the established authenticated MCA6BKP1 format.
// Source custody must be unlocked; no private key is exported into Go memory.
func CreateBackup(ctx context.Context, source *Encrypted, destination string, password []byte, options BackupOptions, authorize bool) (BackupReceipt, error) {
	var receipt BackupReceipt
	if !authorize {
		return receipt, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if source == nil || source.state == nil {
		return receipt, walletError(sdk.INVALID_PARAMETER)
	}
	e := source.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		var e error
		receipt, e = createBackup(ctx, source.state.database, source.state.library, use.key, "FULL_ENCRYPTED_WALLET", destination, password, options, use.current)
		return e
	})
	return receipt, e
}

// CreateWatchOnlyBackup uses a dedicated ephemeral native data key and retains
// no private wallet owner. Its plaintext snapshot must contain no custody rows.
func CreateWatchOnlyBackup(ctx context.Context, database *Database, library *native.Library, destination string, password []byte, options BackupOptions, authorize bool) (BackupReceipt, error) {
	var receipt BackupReceipt
	if !authorize {
		return receipt, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if database == nil || library == nil {
		return receipt, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := database.Identity()
	if e != nil {
		return receipt, e
	}
	if identity.Kind() != WatchOnly {
		return receipt, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	ctx, release, e := database.leaseContext(ctx)
	if e != nil {
		return receipt, e
	}
	defer release()
	key, e := library.GenerateWalletKey(ctx, native.SecretOptions{})
	if e != nil {
		return receipt, e
	}
	defer key.Close()
	return createBackup(ctx, database, library, key, "WATCH_ONLY", destination, password, options, func(ctx context.Context) error {
		if ctx.Err() != nil {
			return walletContextError(ctx)
		}
		return nil
	})
}
func createBackup(ctx context.Context, database *Database, library *native.Library, key *native.WalletKey, category, destination string, password []byte, options BackupOptions, current func(context.Context) error) (BackupReceipt, error) {
	var receipt BackupReceipt
	if !validPassword(password) {
		return receipt, walletError(sdk.INVALID_PARAMETER)
	}
	policy, e := options.Policy.normalized()
	if e != nil {
		return receipt, e
	}
	if e = privatePath(destination); e != nil {
		return receipt, e
	}
	if _, e = os.Lstat(destination); !os.IsNotExist(e) {
		return receipt, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	ctx, cancel := context.WithTimeout(ctx, policy.duration)
	defer cancel()
	parent := filepath.Dir(destination)
	if e = backupBudget(ctx, parent, policy); e != nil {
		return receipt, e
	}
	backupID, e := uuid()
	if e != nil {
		return receipt, e
	}
	temp, e := os.MkdirTemp(parent, ".sdk10-backup-")
	if e != nil {
		return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer os.RemoveAll(temp)
	walletPath := filepath.Join(temp, "wallet.sqlite")
	var fingerprint []int64
	e = database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		needed, e := dbOne(tx, "SELECT 1 FROM wallet_submissions LIMIT 1")
		if e != nil {
			return e
		}
		if needed != nil && options.Journal == nil {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if category == "WATCH_ONLY" {
			custody, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM encrypted_vault) OR EXISTS(SELECT 1 FROM encrypted_imports)")
			if e != nil {
				return e
			}
			if custody != nil {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		}
		fingerprint, e = backupFingerprint(tx)
		if e != nil {
			return e
		}
		return tx.Snapshot(walletPath, sqlite.SnapshotOptions{MaximumBytes: policy.maximum, PagesPerStep: policy.pages, MinimumFreeBytes: policy.minimum, AllowZeroMinimumFree: true})
	})
	if e != nil {
		return receipt, e
	}
	names := []string{"wallet.sqlite"}
	if options.Journal != nil {
		if e = options.Journal.Snapshot(ctx, filepath.Join(temp, "journal.sqlite"), transactions.SnapshotOptions{MaximumBytes: policy.maximum, PagesPerStep: policy.pages, MinimumFreeBytes: policy.minimum, AllowZeroMinimumFree: true}); e != nil {
			return receipt, e
		}
		names = append(names, "journal.sqlite")
	}
	journalPath := ""
	if len(names) == 2 {
		journalPath = filepath.Join(temp, "journal.sqlite")
	}
	if e = validateSubmissionSnapshots(ctx, walletPath, journalPath, policy); e != nil {
		return receipt, e
	}
	identity, e := database.Identity()
	if e != nil {
		return receipt, e
	}
	encodedIdentity, e := identity.Encode()
	if e != nil {
		return receipt, e
	}
	files := make([]any, len(names))
	var total int64
	for i, name := range names {
		path := filepath.Join(temp, name)
		stat, e := privateFile(path)
		if e != nil {
			return receipt, e
		}
		if stat.Size() < 4096 || stat.Size() > policy.maximum-total {
			return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		total += stat.Size()
		digest, e := hashBackupFile(ctx, path, policy)
		if e != nil {
			return receipt, e
		}
		files[i] = map[string]any{"name": name, "size": stat.Size(), "sha256": digest}
	}
	binding, e := CustodyContext(identity, backupID, 0)
	if e != nil {
		return receipt, e
	}
	wrapped, e := key.Wrap(ctx, password, binding)
	if e != nil {
		return receipt, e
	}
	header := map[string]any{"version": 1, "backup_id": backupID, "category": category, "identity": encodedIdentity, "chunk_bytes": policy.chunk, "files": files, "fingerprint": fingerprint, "wrapped_key": hex.EncodeToString(wrapped)}
	encoded, e := walletJSON(header, 8192)
	if e != nil {
		return receipt, e
	}
	stage := filepath.Join(temp, "container")
	output, e := createPrivateFile(stage)
	if e != nil {
		return receipt, e
	}
	closed := false
	defer func() {
		if !closed {
			output.Close()
		}
	}()
	prefix := binary.LittleEndian.AppendUint32([]byte(backupMagic), uint32(len(encoded)))
	prefix = append(prefix, encoded...)
	if _, e = output.Write(prefix); e != nil {
		return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	for index, name := range names {
		input, stat, e := openPrivateFile(filepath.Join(temp, name))
		if e != nil {
			return receipt, e
		}
		remaining := stat.Size()
		buffer := make([]byte, policy.chunk)
		chunk := uint64(0)
		for remaining > 0 {
			if e = backupBudget(ctx, parent, policy); e != nil {
				input.Close()
				return receipt, e
			}
			size := int64(policy.chunk)
			if remaining < size {
				size = remaining
			}
			if _, e = io.ReadFull(input, buffer[:int(size)]); e != nil {
				input.Close()
				return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			binding, e := BackupContext(header, uint32(index), chunk, uint32(size))
			if e != nil {
				input.Close()
				return receipt, e
			}
			envelope, e := key.SealChunk(ctx, buffer[:int(size)], binding)
			if e != nil {
				input.Close()
				return receipt, e
			}
			length := binary.LittleEndian.AppendUint32(nil, uint32(len(envelope)))
			if _, e = output.Write(length); e == nil {
				_, e = output.Write(envelope)
			}
			if e != nil {
				input.Close()
				return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			remaining -= size
			chunk++
		}
		if e = input.Close(); e != nil {
			return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
	}
	if e = output.Sync(); e != nil {
		return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	e = output.Close()
	closed = true
	if e != nil {
		return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	digest, e := hashBackupFile(ctx, stage, policy)
	if e != nil {
		return receipt, e
	}
	if e = current(ctx); e != nil {
		return receipt, e
	}
	if e = backupBudget(ctx, parent, policy); e != nil {
		return receipt, e
	}
	if e = os.Link(stage, destination); e != nil {
		if os.IsExist(e) {
			return receipt, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	receipt = BackupReceipt{backupID, category, destination, digest, total}
	if e = os.Remove(stage); e != nil {
		return receipt, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if e = syncDirectory(parent); e != nil {
		return receipt, e
	}
	e = database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		return saveInternalCheckpoint(tx, "__sdk6_backup", map[string]any{"backup_id": backupID, "category": category, "sha256": digest, "fingerprint": fingerprint}, true)
	})
	return receipt, e
}
