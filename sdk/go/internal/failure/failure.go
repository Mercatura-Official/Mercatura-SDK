// SPDX-License-Identifier: MIT
// Package failure creates sanitized pre-dispatch failures for validated SDK paths.
package failure

import (
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

func New(code sdk.Code) error {
	e, invalid := sdk.New(code, sdk.Options{Outcome: m.NotSubmitted})
	if invalid != nil {
		fallback, _ := sdk.New(sdk.INTERNAL_ERROR, sdk.Options{Outcome: m.NotSubmitted})
		return fallback
	}
	return e
}
