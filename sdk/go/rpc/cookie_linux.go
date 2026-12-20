//go:build linux

// SPDX-License-Identifier: MIT
package rpc

import (
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"io"
	"os"
	"strings"
	"syscall"
	"unicode/utf8"
)

func readCookie(path string) (Credentials, error) {
	fd, e := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if e != nil {
		return Credentials{}, failure(sdk.INVALID_COOKIE, m.NotSubmitted)
	}
	f := os.NewFile(uintptr(fd), "[COOKIE]")
	defer f.Close()
	stat, e := f.Stat()
	if e != nil {
		return Credentials{}, failure(sdk.INVALID_COOKIE, m.NotSubmitted)
	}
	owner, ok := stat.Sys().(*syscall.Stat_t)
	if !ok || !stat.Mode().IsRegular() || int(owner.Uid) != os.Getuid() || stat.Mode().Perm()&0077 != 0 {
		return Credentials{}, failure(sdk.INSECURE_CREDENTIAL_STORAGE, m.NotSubmitted)
	}
	if stat.Size() > 8192 {
		return Credentials{}, failure(sdk.INVALID_COOKIE, m.NotSubmitted)
	}
	raw, e := io.ReadAll(io.LimitReader(f, 8193))
	defer clear(raw)
	if e != nil || len(raw) > 8192 || !utf8.Valid(raw) {
		return Credentials{}, failure(sdk.INVALID_COOKIE, m.NotSubmitted)
	}
	text := strings.TrimSuffix(string(raw), "\n")
	name, password, ok := strings.Cut(text, ":")
	if !ok {
		return Credentials{}, failure(sdk.INVALID_COOKIE, m.NotSubmitted)
	}
	return NewCredentials(name, password)
}
