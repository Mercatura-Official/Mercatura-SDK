// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

type backupFile struct {
	name, digest string
	size         int64
}
type backupHeader struct {
	value              map[string]any
	identity           Identity
	backupID, category string
	wrapped            []byte
	chunk              int
	files              []backupFile
	encoded            int
}

func readBackupBytes(reader io.Reader, length int) ([]byte, error) {
	if length < 0 || length > 1048632 {
		return nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	value := make([]byte, length)
	if _, e := io.ReadFull(reader, value); e != nil {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return value, nil
}
func parseBackupHeader(reader io.Reader, policy backupPolicy, profile network.Parameters) (backupHeader, error) {
	var h backupHeader
	prefix, e := readBackupBytes(reader, 12)
	if e != nil {
		return h, e
	}
	if string(prefix[:8]) != backupMagic {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	length := binary.LittleEndian.Uint32(prefix[8:])
	if length < 2 || length > 8192 {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	raw, e := readBackupBytes(reader, int(length))
	if e != nil {
		return h, e
	}
	v, e := decodeWalletJSON(raw, 8192)
	if e != nil {
		return h, e
	}
	if len(v) != 8 {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	for _, key := range []string{"version", "backup_id", "category", "identity", "chunk_bytes", "files", "fingerprint", "wrapped_key"} {
		if _, ok := v[key]; !ok {
			return h, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	version, e := cursorNumber(v, "version")
	if e != nil || version != 1 {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	h.backupID, e = cursorString(v, "backup_id")
	if e != nil || !uuidPattern.MatchString(h.backupID) {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	h.category, e = cursorString(v, "category")
	if e != nil || h.category != "FULL_ENCRYPTED_WALLET" && h.category != "WATCH_ONLY" {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	text, e := cursorString(v, "identity")
	if e != nil {
		return h, e
	}
	h.identity, e = DecodeIdentity(text)
	if e != nil {
		return h, e
	}
	if !h.identity.Network().Equal(profile) {
		return h, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	if (h.category == "WATCH_ONLY") != (h.identity.Kind() == WatchOnly) || h.category == "FULL_ENCRYPTED_WALLET" && h.identity.Kind() != Private && h.identity.Kind() != OfflineSigner {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	chunk, e := cursorNumber(v, "chunk_bytes")
	if e != nil || chunk < 4096 || chunk > 1048576 {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	h.chunk = int(chunk)
	files, e := requestArray(v, "files")
	if e != nil || len(files) < 1 || len(files) > 2 {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	total := int64(0)
	for i, item := range files {
		f, ok := item.(map[string]any)
		if !ok || len(f) != 3 {
			return h, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		name, e := cursorString(f, "name")
		if e != nil {
			return h, e
		}
		expected := "wallet.sqlite"
		if i == 1 {
			expected = "journal.sqlite"
		}
		if name != expected {
			return h, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		size, e := cursorNumber(f, "size")
		if e != nil || size < 4096 || size > policy.maximum-total {
			return h, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		total += size
		digest, e := cursorString(f, "sha256")
		if e != nil || !commitmentPattern.MatchString(digest) {
			return h, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		h.files = append(h.files, backupFile{name, digest, size})
	}
	fingerprint, e := requestArray(v, "fingerprint")
	if e != nil || len(fingerprint) != 5 {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	for _, item := range fingerprint {
		n, ok := jsonInt(item)
		if !ok || n < 0 {
			return h, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	wrapped, e := cursorString(v, "wrapped_key")
	if e != nil || len(wrapped) != 248 {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	h.wrapped, e = hex.DecodeString(wrapped)
	if e != nil || hex.EncodeToString(h.wrapped) != wrapped {
		return h, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	h.value = v
	h.encoded = len(raw)
	return h, nil
}

// RestoreBackupOptions preserves operator storage/resource policies and can
// require native locked memory. Authentication never establishes freshness.
type RestoreBackupOptions struct {
	Policy        BackupPolicy
	StoragePolicy StoragePolicy
	RequireLock   bool
}

func initializeRecovery(ctx context.Context, database *Database, category string, provenance map[string]any) error {
	return database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT coalesce(max(sequence),0) FROM wallet_addresses")
		if e != nil {
			return e
		}
		target, e := rowNumber(row, 0)
		if e != nil {
			return e
		}
		if e = saveInternalCheckpoint(tx, "__sdk6_recovery", map[string]any{"category": category, "phase": "RECONCILIATION_REQUIRED", "freshness": "UNKNOWN", "provenance": provenance, "address_after": 0, "address_target": target, "issuance_evidence": nil, "financial_evidence": nil}, false); e != nil {
			return e
		}
		if e = saveInternalCheckpoint(tx, "__sdk6_recover_verify", map[string]any{"stage": "accounts", "account_after": -1, "operation_after": 0}, false); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_sync SET state='UNSYNCED',revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		return walletAudit(tx, "RECOVERY_INITIALIZED", map[string]any{"category": category}, nil)
	})
}
func validateRestoredCustody(ctx context.Context, database *Database, key *native.WalletKey, library *native.Library, password []byte, requireLock bool, policy backupPolicy) error {
	identity, e := database.Identity()
	if e != nil {
		return e
	}
	if identity.Kind() == WatchOnly {
		return database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			row, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM encrypted_vault) OR EXISTS(SELECT 1 FROM encrypted_imports)")
			if e != nil {
				return e
			}
			if row != nil {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			return nil
		})
	}
	vault, found, e := database.Vault(ctx)
	if e != nil {
		return e
	}
	if !found {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	binding, e := CustodyContext(identity, vault.RecordID, 1)
	if e != nil {
		return e
	}
	master, e := key.OpenSeed(ctx, binding, vault.MasterCipher, native.SecretOptions{RequireLock: requireLock})
	if e != nil {
		return e
	}
	defer master.Close()
	session, e := OpenSession(ctx, identity, SessionOptions{Library: library, Master: master, RequireLock: requireLock})
	if e != nil {
		return e
	}
	if e = session.Close(); e != nil {
		return e
	}
	after := int64(0)
	for {
		var rows [][]any
		e = database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			page, e := tx.Query("SELECT k.sequence,k.record_id,CASE WHEN typeof(k.public_key)='blob' AND length(k.public_key)=1952 THEN k.public_key ELSE NULL END,k.commitment,CASE WHEN typeof(e.cipher)='blob' AND length(e.cipher)=88 THEN e.cipher ELSE NULL END FROM wallet_keys k LEFT JOIN encrypted_imports e ON e.key_sequence=k.sequence WHERE k.origin='IMPORTED' AND k.state='READY' AND k.sequence>? ORDER BY k.sequence LIMIT 128", 128, after)
			rows = page.Rows
			return e
		})
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			break
		}
		for _, row := range rows {
			if e = backupBudget(ctx, filepath.Dir(database.state.db.Path()), policy); e != nil {
				return e
			}
			sequence, e := rowNumber(row, 0)
			if e != nil || sequence <= after {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			record, ok := row[1].(string)
			public, pok := row[2].([]byte)
			commitment, cok := row[3].(string)
			cipher, kok := row[4].([]byte)
			if !ok || !pok || !cok || !kok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			binding, e := CustodyContext(identity, record, 2)
			if e != nil {
				return e
			}
			child, e := key.OpenSeed(ctx, binding, cipher, native.SecretOptions{RequireLock: requireLock})
			if e != nil {
				return e
			}
			secret, pub, e := child.Keypair(ctx, native.SecretOptions{RequireLock: requireLock})
			child.Close()
			if e != nil {
				return e
			}
			actual, e := pub.Export(ctx)
			if e != nil {
				secret.Close()
				pub.Close()
				return e
			}
			hash, e := pub.StandardCommitment(ctx)
			secret.Close()
			pub.Close()
			if e != nil {
				return e
			}
			if !bytes.Equal(public, actual) || hex.EncodeToString(hash) != commitment {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			after = sequence
		}
	}
	binding, e = CustodyContext(identity, vault.RecordID, 0)
	if e != nil {
		return e
	}
	wrapped, e := key.Wrap(ctx, password, binding)
	if e != nil {
		return e
	}
	return database.RewrapVault(ctx, vault.Generation, vault.WrappedKey, wrapped)
}

// RestoreBackup authenticates every frame and file digest before SQLite parsing.
// It publishes a new private directory only after identity/custody validation and
// durable recovery holds. The restored wallet always reopens locked and unready.
func RestoreBackup(ctx context.Context, source, destination string, password []byte, profile network.Parameters, library *native.Library, options RestoreBackupOptions, authorize bool) (string, error) {
	if !authorize {
		return "", walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if ctx == nil || library == nil || !profile.Valid() || !validPassword(password) {
		return "", walletError(sdk.INVALID_PARAMETER)
	}
	policy, e := options.Policy.normalized()
	if e != nil {
		return "", e
	}
	if e = privatePath(destination); e != nil {
		return "", e
	}
	if _, e = os.Lstat(destination); !os.IsNotExist(e) {
		return "", walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	input, before, e := openPrivateFile(source)
	if e != nil {
		return "", e
	}
	defer input.Close()
	ctx, cancel := context.WithTimeout(ctx, policy.duration)
	defer cancel()
	parent := filepath.Dir(destination)
	if e = backupBudget(ctx, parent, policy); e != nil {
		return "", e
	}
	header, e := parseBackupHeader(input, policy, profile)
	if e != nil {
		return "", e
	}
	expected := int64(12 + header.encoded)
	for _, f := range header.files {
		expected += f.size + ((f.size+int64(header.chunk)-1)/int64(header.chunk))*60
	}
	if before.Size() != expected {
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	binding, e := CustodyContext(header.identity, header.backupID, 0)
	if e != nil {
		return "", e
	}
	key, e := library.UnwrapWalletKey(ctx, password, binding, header.wrapped, native.SecretOptions{RequireLock: options.RequireLock})
	if e != nil {
		return "", e
	}
	defer key.Close()
	temp, e := os.MkdirTemp(parent, ".sdk10-restore-")
	if e != nil {
		return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	defer os.RemoveAll(temp)
	for index, item := range header.files {
		output, e := createPrivateFile(filepath.Join(temp, item.name))
		if e != nil {
			return "", e
		}
		digest := sha256.New()
		remaining := item.size
		chunk := uint64(0)
		for remaining > 0 {
			if e = backupBudget(ctx, parent, policy); e != nil {
				output.Close()
				return "", e
			}
			size := int64(header.chunk)
			if remaining < size {
				size = remaining
			}
			encodedLength, e := readBackupBytes(input, 4)
			if e != nil {
				output.Close()
				return "", e
			}
			length := binary.LittleEndian.Uint32(encodedLength)
			if int64(length) != size+56 {
				output.Close()
				return "", walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			envelope, e := readBackupBytes(input, int(length))
			if e != nil {
				output.Close()
				return "", e
			}
			binding, e := BackupContext(header.value, uint32(index), chunk, uint32(size))
			if e != nil {
				output.Close()
				return "", e
			}
			plain, e := key.OpenChunk(ctx, envelope, binding)
			if e != nil {
				output.Close()
				return "", e
			}
			if len(plain) != int(size) {
				output.Close()
				return "", walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if _, e = output.Write(plain); e != nil {
				output.Close()
				return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			digest.Write(plain)
			remaining -= size
			chunk++
		}
		if hex.EncodeToString(digest.Sum(nil)) != item.digest {
			output.Close()
			return "", walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if e = output.Sync(); e != nil {
			output.Close()
			return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		if e = output.Close(); e != nil {
			return "", walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
	}
	var tail [1]byte
	if n, e := input.Read(tail[:]); n != 0 || e != io.EOF {
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	journalPath := ""
	if len(header.files) == 2 {
		journalPath = filepath.Join(temp, "journal.sqlite")
	}
	walletPath := filepath.Join(temp, "wallet.sqlite")
	if e = validateSubmissionSnapshots(ctx, walletPath, journalPath, policy); e != nil {
		return "", fmt.Errorf("authenticated restore submission snapshots: %w", e)
	}
	database, e := OpenDatabase(ctx, walletPath, options.StoragePolicy)
	if e != nil {
		return "", e
	}
	closed := false
	defer func() {
		if !closed {
			database.Close()
		}
	}()
	identity, e := database.Identity()
	if e != nil {
		return "", e
	}
	if !identity.Equal(header.identity) {
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if e = database.state.db.Integrity(ctx); e != nil {
		return "", fmt.Errorf("authenticated restore database integrity: %w", e)
	}
	if e = validateRestoredCustody(ctx, database, key, library, password, options.RequireLock, policy); e != nil {
		return "", fmt.Errorf("authenticated restore opaque custody: %w", e)
	}
	sourceDigest, e := hashBackupFile(ctx, source, policy)
	if e != nil {
		return "", e
	}
	if e = initializeRecovery(ctx, database, header.category, map[string]any{"backup_id": header.backupID, "source_sha256": sourceDigest}); e != nil {
		return "", fmt.Errorf("authenticated restore recovery holds: %w", e)
	}
	if e = database.Close(); e != nil {
		return "", e
	}
	closed = true
	opened, e := input.Stat()
	if e != nil || !sameFileStamp(before, opened) {
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	after, e := privateFile(source)
	if e != nil || !sameFileStamp(before, after) {
		return "", walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if e = backupBudget(ctx, parent, policy); e != nil {
		return "", e
	}
	if e = syncDirectory(temp); e != nil {
		return "", fmt.Errorf("authenticated restore temporary directory sync: %w", e)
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
	published := false
	defer func() {
		if !published {
			current, e := os.Lstat(destination)
			if e == nil && os.SameFile(claim, current) {
				_ = os.Remove(destination)
			}
		}
	}()
	current, e := os.Lstat(destination)
	if e != nil || !current.IsDir() || !os.SameFile(claim, current) {
		return "", walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	entries, e := os.ReadDir(destination)
	if e != nil || len(entries) != 0 {
		return "", walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	if e = replaceOwnedDirectory(temp, destination, claim); e != nil {
		return "", fmt.Errorf("authenticated restore publication: %w", e)
	}
	published = true
	if e = syncDirectory(parent); e != nil {
		return destination, e
	}
	return destination, nil
}
