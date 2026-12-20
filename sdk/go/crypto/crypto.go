// SPDX-License-Identifier: MIT
// Package crypto exposes the single shared native cryptographic implementation.
// It loads nothing on import; explicit Open and Close own native resources.
package crypto

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
)

type NativeLibrary = native.Library
type Config = native.Config
type Info = native.Info
type MasterSeed = native.MasterSeed
type SecretKey = native.SecretKey
type PublicKey = native.PublicKey
type WalletKey = native.WalletKey
type SecretOptions = native.SecretOptions
type Genesis = native.Genesis
type Capability = native.Capability
type SeedMetadata = native.SeedMetadata
type PortableFormat = native.PortableFormat

const (
	PortableSeed = native.PortableSeed
	PortableKey  = native.PortableKey
)

// Open binds the explicitly configured trusted native artifact and performs no
// wallet, transaction or network operation. The caller must Close the library.
func Open(ctx context.Context, config Config) (*NativeLibrary, error) {
	return native.Open(ctx, config)
}
func Available() bool { return native.Available() }
func GenesisFromNetwork(profile network.Parameters) (Genesis, error) {
	return native.GenesisFromNetwork(profile)
}
