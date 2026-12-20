//go:build !cgo || !linux

// SPDX-License-Identifier: MIT
package native

import (
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"os"
)

// Available reports whether this build includes the Linux cgo adapter.
func Available() bool { return false }
func createImageFile() (*os.File, error) {
	return nil, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func sealImageFile(*os.File) error { return failure.New(sdk.DEPENDENCY_UNAVAILABLE) }
func loadEngine(string) (engine, Info, error) {
	return nil, Info{}, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
