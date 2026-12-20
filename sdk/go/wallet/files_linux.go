//go:build linux

// SPDX-License-Identifier: MIT
package wallet

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

func privatePath(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || len(path) < 1 || len(path) > 4096 || strings.ContainsRune(path, 0) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	parent := filepath.Dir(path)
	resolved, e := filepath.EvalSymlinks(parent)
	if e != nil || resolved != parent {
		return walletError(sdk.INVALID_PARAMETER)
	}
	stat, e := os.Lstat(parent)
	if e != nil || !stat.IsDir() || stat.Mode().Perm()&0077 != 0 {
		return walletError(sdk.INVALID_PARAMETER)
	}
	owner, ok := stat.Sys().(*syscall.Stat_t)
	if !ok || int(owner.Uid) != os.Getuid() {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return nil
}
func privateFile(path string) (os.FileInfo, error) {
	if e := privatePath(path); e != nil {
		return nil, e
	}
	stat, e := os.Lstat(path)
	if e != nil || !stat.Mode().IsRegular() || stat.Mode().Perm()&0077 != 0 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	owner, ok := stat.Sys().(*syscall.Stat_t)
	if !ok || int(owner.Uid) != os.Getuid() || owner.Nlink != 1 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return stat, nil
}
func createPrivateFile(path string) (*os.File, error) {
	if e := privatePath(path); e != nil {
		return nil, e
	}
	file, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY|syscall.O_NOFOLLOW, 0600)
	if os.IsExist(e) {
		return nil, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	if e != nil {
		return nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return file, nil
}
func openPrivateFile(path string) (*os.File, os.FileInfo, error) {
	stat, e := privateFile(path)
	if e != nil {
		return nil, nil, e
	}
	file, e := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	opened, e := file.Stat()
	if e != nil || !os.SameFile(stat, opened) || !sameFileStamp(stat, opened) {
		file.Close()
		return nil, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return file, stat, nil
}
func sameFileStamp(before, after os.FileInfo) bool {
	if before == nil || after == nil || !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return false
	}
	a, aok := before.Sys().(*syscall.Stat_t)
	b, bok := after.Sys().(*syscall.Stat_t)
	return aok && bok && a.Ctim == b.Ctim
}
func filesystemFree(path string) (uint64, error) {
	var stat syscall.Statfs_t
	if e := syscall.Statfs(path, &stat); e != nil {
		return 0, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if stat.Bsize <= 0 || stat.Bavail > mathMaxUint64/uint64(stat.Bsize) {
		return 0, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return stat.Bavail * uint64(stat.Bsize), nil
}

const mathMaxUint64 = ^uint64(0)

// replaceOwnedDirectory uses the qualified POSIX primitive because Go os.Rename
// deliberately rejects an existing directory even when it is our empty claim.
// Both parent paths are private and the exact destination inode is rechecked.
func replaceOwnedDirectory(source, destination string, claim os.FileInfo) error {
	if e := privatePath(source); e != nil {
		return e
	}
	if e := privatePath(destination); e != nil {
		return e
	}
	current, e := os.Lstat(destination)
	if e != nil || !current.IsDir() || !os.SameFile(claim, current) {
		return walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	entries, e := os.ReadDir(destination)
	if e != nil || len(entries) != 0 {
		return walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	if e = syscall.Rename(source, destination); e != nil {
		return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return nil
}
