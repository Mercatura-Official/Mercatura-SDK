//go:build !linux

// SPDX-License-Identifier: MIT
package rpc

import (
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

func readCookie(string) (Credentials, error) {
	return Credentials{}, failure(sdk.INSECURE_CREDENTIAL_STORAGE, m.NotSubmitted)
}
