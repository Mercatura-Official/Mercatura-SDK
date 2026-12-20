//go:build !cgo || !linux

// SPDX-License-Identifier: MIT
package sqlite

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
)

type backend struct{}

func Available() bool  { return false }
func Version() string  { return "" }
func SourceID() string { return "" }
func Open(context.Context, string, Options) (*DB, error) {
	return nil, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func (db *DB) Close() error { return nil }
func (db *DB) Space() error { return failure.New(sdk.DEPENDENCY_UNAVAILABLE) }
func (db *DB) Exec(context.Context, string, ...any) (Result, error) {
	return Result{}, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func (db *DB) Query(context.Context, string, int, ...any) (Page, error) {
	return Page{}, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func (db *DB) Transaction(context.Context, func(*Tx) error) (TransactionResult, error) {
	return TransactionResult{}, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func (db *DB) ReadTransaction(context.Context, func(*Tx) error) (TransactionResult, error) {
	return TransactionResult{}, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func (db *DB) Integrity(context.Context) error { return failure.New(sdk.DEPENDENCY_UNAVAILABLE) }
func (t *Tx) Exec(string, ...any) (Result, error) {
	return Result{}, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func (t *Tx) Query(string, int, ...any) (Page, error) {
	return Page{}, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}

func (db *DB) DiskUsage() (DiskUsage, error) {
	return DiskUsage{}, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func (db *DB) Path() string { return "" }

func (db *DB) Snapshot(context.Context, string, SnapshotOptions) error {
	return failure.New(sdk.DEPENDENCY_UNAVAILABLE)
}
func (t *Tx) Snapshot(string, SnapshotOptions) error { return failure.New(sdk.DEPENDENCY_UNAVAILABLE) }
