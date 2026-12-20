// SPDX-License-Identifier: MIT
// Package merchantaccess seals borrowed SQLite transactions to SDK merchant
// controllers. It carries no wallet state, private key or spending authority.
package merchantaccess

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

type Permit struct{ marker *byte }

func Controller() Permit     { return Permit{new(byte)} }
func (p Permit) Valid() bool { return p.marker != nil }

// Backend borrows the existing accepted exchange store and its lifecycle,
// transaction, cancellation, schema, capacity and resource controls.
type Backend struct {
	Atomic         func(context.Context, bool, func(*sqlite.Tx) error) error
	MaximumPending int
	Acknowledge    func(*sqlite.Tx, string, string, string) error
}
