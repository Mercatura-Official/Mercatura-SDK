//go:build !linux

// SPDX-License-Identifier: MIT
package wallet

import (
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"os"
)

func privatePath(string) error                   { return walletError(sdk.DEPENDENCY_UNAVAILABLE) }
func privateFile(string) (os.FileInfo, error)    { return nil, walletError(sdk.DEPENDENCY_UNAVAILABLE) }
func createPrivateFile(string) (*os.File, error) { return nil, walletError(sdk.DEPENDENCY_UNAVAILABLE) }
func openPrivateFile(string) (*os.File, os.FileInfo, error) {
	return nil, nil, walletError(sdk.DEPENDENCY_UNAVAILABLE)
}
func sameFileStamp(os.FileInfo, os.FileInfo) bool { return false }
func filesystemFree(string) (uint64, error)       { return 0, walletError(sdk.DEPENDENCY_UNAVAILABLE) }
func replaceOwnedDirectory(string, string, os.FileInfo) error {
	return walletError(sdk.DEPENDENCY_UNAVAILABLE)
}
