// SPDX-License-Identifier: MIT
package exchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

type BackupEvidence struct {
	Status, Digest string
	BytesVerified  int64
}

func (b BackupEvidence) valid() error {
	if b.Status != "COPY_REPORTED" && b.Status != "HASH_VERIFIED" || b.BytesVerified < 0 {
		return invalid()
	}
	if b.Status == "HASH_VERIFIED" {
		if _, e := id.ParseHash256(b.Digest); e != nil || b.BytesVerified == 0 {
			return invalid()
		}
	}
	return nil
}
func (b BackupEvidence) String() string   { return "ExchangeBackupEvidence([CONTENTS REDACTED])" }
func (b BackupEvidence) GoString() string { return b.String() }

// BackupVerifier checks an explicitly requested Core backup. Implementations
// must verify the original bytes, not merely accept a successful backup RPC.
type BackupVerifier interface {
	Preflight(context.Context, string) error
	Verify(context.Context, string) (BackupEvidence, error)
}

// LocalBackupVerifier supports the qualified Linux POSIX development platform.
// Zero is invalid; constructor requires an explicit assertion that Core's backup
// path is on this local owned filesystem. No remote path is silently mapped.
type LocalBackupVerifier struct{ maximum int64 }

func NewLocalBackupVerifier(assertLocalCore bool, maximumBytes int64) (*LocalBackupVerifier, error) {
	if !assertLocalCore {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if maximumBytes == 0 {
		maximumBytes = 268435456
	}
	if maximumBytes < 4096 {
		return nil, invalid()
	}
	return &LocalBackupVerifier{maximumBytes}, nil
}
func (v *LocalBackupVerifier) parent(ctx context.Context, path string) (os.FileInfo, error) {
	if ctx == nil || v == nil || v.maximum < 4096 {
		return nil, invalid()
	}
	if ctx.Err() != nil {
		return nil, contextError(ctx)
	}
	if !filepath.IsAbs(path) || len(path) > 4096 {
		return nil, financial(sdk.STORAGE_ERROR)
	}
	meta, e := os.Lstat(filepath.Dir(path))
	if e != nil {
		return nil, financial(sdk.STORAGE_ERROR)
	}
	stat, ok := meta.Sys().(*syscall.Stat_t)
	if !meta.IsDir() || meta.Mode()&0077 != 0 || !ok || stat.Uid != uint32(os.Getuid()) {
		return nil, financial(sdk.STORAGE_ERROR)
	}
	return meta, nil
}
func (v *LocalBackupVerifier) Preflight(ctx context.Context, path string) error {
	if _, e := v.parent(ctx, path); e != nil {
		return e
	}
	_, e := os.Lstat(path)
	if !os.IsNotExist(e) {
		return financial(sdk.STORAGE_ERROR)
	}
	return nil
}
func (v *LocalBackupVerifier) Verify(ctx context.Context, path string) (out BackupEvidence, err error) {
	parent, e := v.parent(ctx, path)
	if e != nil {
		return out, e
	}
	fd, e := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if e != nil {
		return out, financial(sdk.STORAGE_ERROR)
	}
	file := os.NewFile(uintptr(fd), "owned-core-backup")
	defer file.Close()
	before, e := file.Stat()
	if e != nil {
		return out, financial(sdk.STORAGE_ERROR)
	}
	stat, ok := before.Sys().(*syscall.Stat_t)
	if !ok || !before.Mode().IsRegular() || stat.Uid != uint32(os.Getuid()) || stat.Nlink != 1 || before.Mode()&0077 != 0 || before.Size() < 16 || before.Size() > v.maximum {
		return out, financial(sdk.STORAGE_ERROR)
	}
	digest := sha256.New()
	buffer := make([]byte, 1<<20)
	count := int64(0)
	header := make([]byte, 0, 16)
	for {
		if ctx.Err() != nil {
			return out, contextError(ctx)
		}
		n, e := file.Read(buffer)
		if n > 0 {
			if count > v.maximum-int64(n) {
				return out, financial(sdk.STORAGE_ERROR)
			}
			count += int64(n)
			if len(header) < 16 {
				header = append(header, buffer[:min(16-len(header), n)]...)
			}
			digest.Write(buffer[:n])
		}
		if e == io.EOF {
			break
		}
		if e != nil || n == 0 {
			return out, financial(sdk.STORAGE_ERROR)
		}
	}
	after, e := file.Stat()
	if e != nil {
		return out, financial(sdk.STORAGE_ERROR)
	}
	current, e := os.Lstat(path)
	if e != nil {
		return out, financial(sdk.STORAGE_ERROR)
	}
	afterStat, afterOK := after.Sys().(*syscall.Stat_t)
	currentStat, currentOK := current.Sys().(*syscall.Stat_t)
	if !afterOK || !currentOK || afterStat.Nlink != 1 || currentStat.Nlink != 1 || afterStat.Uid != uint32(os.Getuid()) || currentStat.Uid != uint32(os.Getuid()) || after.Mode()&0077 != 0 || current.Mode()&0077 != 0 {
		return out, financial(sdk.STORAGE_ERROR)
	}
	currentParent, e := os.Lstat(filepath.Dir(path))
	if e != nil || !os.SameFile(parent, currentParent) || !os.SameFile(before, current) || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) || before.Size() != after.Size() || count != before.Size() || !bytes.Equal(header, []byte("SQLite format 3\x00")) {
		return out, financial(sdk.STORAGE_ERROR)
	}
	return BackupEvidence{"HASH_VERIFIED", hex.EncodeToString(digest.Sum(nil)), count}, nil
}
