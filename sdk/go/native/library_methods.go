// SPDX-License-Identifier: MIT
package native

import (
	"context"
	"encoding/binary"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
)

// SecretOptions controls actual native protected-memory policy. Zero selects
// best-effort locking; MemoryLocked reports the observed per-handle result.
type SecretOptions struct{ RequireLock bool }

func (o SecretOptions) flags() uint32 {
	if o.RequireLock {
		return 1
	}
	return 0
}
func dataCall(ctx context.Context, l *Library, capability Capability, call invocation, handles ...*handle) ([]byte, error) {
	r, _, e := l.perform(ctx, capability, call, handles...)
	if e != nil {
		clear(r.data)
		return nil, e
	}
	return r.data, nil
}
func pairCall(ctx context.Context, l *Library, capability Capability, call invocation, handles ...*handle) (*SecretKey, *PublicKey, error) {
	call.creates = []kind{secretKind, publicKind}
	_, created, e := l.perform(ctx, capability, call, handles...)
	if e != nil {
		return nil, nil, e
	}
	return &SecretKey{secretState: created[0]}, &PublicKey{publicState: created[1]}, nil
}

// RandomBytes uses the native OS CSPRNG and never an insecure fallback.
func (l *Library) RandomBytes(ctx context.Context, length int) ([]byte, error) {
	if length < 0 || length > 1<<20 {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	return dataCall(ctx, l, OSRandom, invocation{op: op_mca_random_bytes, output: length})
}

// GenerateMasterSeed creates exactly32 protected native bytes. Caller owns Close.
func (l *Library) GenerateMasterSeed(ctx context.Context, o SecretOptions) (*MasterSeed, error) {
	_, created, e := l.perform(ctx, SecureMemory|OSRandom, invocation{op: op_mca_master_seed_generate, numbers: []uint32{o.flags()}, creates: []kind{seedKind}})
	if e != nil {
		return nil, e
	}
	return &MasterSeed{seedState: created[0]}, nil
}

// ImportMasterSeed borrows caller bytes only for this call, then retains only an
// opaque native copy. Caller controls the lifetime of the original managed bytes.
func (l *Library) ImportMasterSeed(ctx context.Context, seed []byte, o SecretOptions) (*MasterSeed, error) {
	_, created, e := l.perform(ctx, SecureMemory, invocation{op: op_mca_master_seed_import, inputs: [][]byte{seed}, numbers: []uint32{o.flags()}, creates: []kind{seedKind}})
	if e != nil {
		return nil, e
	}
	return &MasterSeed{seedState: created[0]}, nil
}

// GenerateKeypair uses fresh operating-system randomness. No deterministic
// signing option or test RNG is exposed through this production binding.
func (l *Library) GenerateKeypair(ctx context.Context, o SecretOptions) (*SecretKey, *PublicKey, error) {
	return pairCall(ctx, l, MLDSA65|OSRandom, invocation{op: op_mca_mldsa65_keypair_generate, numbers: []uint32{o.flags()}})
}

// KeypairFromSeed preserves the qualified32-byte deterministic key derivation.
func (l *Library) KeypairFromSeed(ctx context.Context, seed []byte, o SecretOptions) (*SecretKey, *PublicKey, error) {
	return pairCall(ctx, l, MLDSA65, invocation{op: op_mca_mldsa65_keypair_from_seed, inputs: [][]byte{seed}, numbers: []uint32{o.flags()}})
}

// ImportPublicKey validates native ML-DSA-65 public bytes. Caller owns Close.
func (l *Library) ImportPublicKey(ctx context.Context, public []byte) (*PublicKey, error) {
	_, created, e := l.perform(ctx, SecureMemory, invocation{op: op_mca_public_key_import, inputs: [][]byte{public}, creates: []kind{publicKind}})
	if e != nil {
		return nil, e
	}
	return &PublicKey{publicState: created[0]}, nil
}
func (l *Library) SHA256(ctx context.Context, data []byte) ([]byte, error) {
	return dataCall(ctx, l, HashKDF, invocation{op: op_mca_sha256, inputs: [][]byte{data}, output: 32})
}
func (l *Library) SHA3_384(ctx context.Context, data []byte) ([]byte, error) {
	return dataCall(ctx, l, HashKDF, invocation{op: op_mca_sha3_384, inputs: [][]byte{data}, output: 48})
}
func (l *Library) DoubleSHA256(ctx context.Context, data []byte) ([]byte, error) {
	return dataCall(ctx, l, HashKDF, invocation{op: op_mca_double_sha256, inputs: [][]byte{data}, output: 32})
}
func (l *Library) TaggedSHA256(ctx context.Context, tag, data []byte) ([]byte, error) {
	return dataCall(ctx, l, HashKDF, invocation{op: op_mca_tagged_sha256, inputs: [][]byte{tag, data}, output: 32})
}
func (l *Library) HMACSHA3_384(ctx context.Context, key, data []byte) ([]byte, error) {
	return dataCall(ctx, l, HashKDF, invocation{op: op_mca_hmac_sha3_384, inputs: [][]byte{key, data}, output: 48})
}
func (l *Library) HKDFSHA3_384(ctx context.Context, ikm, salt, info []byte, length int) ([]byte, error) {
	if length < 0 || length > MaximumHKDFBytes {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	return dataCall(ctx, l, HashKDF, invocation{op: op_mca_hkdf_sha3_384, inputs: [][]byte{ikm, salt, info}, output: length})
}

// PQH384 delegates Core's qualified length-framed hash helper; arbitrary tags do
// not become recognized consensus domains or transaction authorization.
func (l *Library) PQH384(ctx context.Context, tag, data []byte) ([]byte, error) {
	return dataCall(ctx, l, Domains, invocation{op: op_mca_pqh384, inputs: [][]byte{tag, data}, output: 48})
}

// Domain returns the exact approved registry bytes without a terminating NUL.
func (l *Library) Domain(ctx context.Context, id uint32) ([]byte, error) {
	return dataCall(ctx, l, Domains, invocation{op: op_mca_get_domain, numbers: []uint32{id}, output: 255})
}
func (l *Library) ValidateProtocolContext(ctx context.Context, id uint32, data []byte) error {
	_, _, e := l.perform(ctx, Domains, invocation{op: op_mca_validate_protocol_context, numbers: []uint32{id}, inputs: [][]byte{data}})
	return e
}

// CryptoProfile describes the fixed, qualified Argon2id/native AEAD profile;
// callers cannot select weaker password parameters through this API.
type CryptoProfile struct{ Profile, MemoryKiB, Passes, Lanes, SaltBytes uint32 }

func (l *Library) WalletCryptoProfile(ctx context.Context) (CryptoProfile, error) {
	r, _, e := l.perform(ctx, WalletEncryption, invocation{op: op_mca_wallet_crypto_profile, numbers: []uint32{1}})
	if e != nil {
		return CryptoProfile{}, e
	}
	if r.numbers != ([3]uint32{65536, 3, 4}) {
		return CryptoProfile{}, failure.New(sdk.NATIVE_ABI_MISMATCH)
	}
	return CryptoProfile{1, r.numbers[0], r.numbers[1], r.numbers[2], 32}, nil
}

// GenerateWalletKey creates a non-exportable native data-encryption key.
func (l *Library) GenerateWalletKey(ctx context.Context, o SecretOptions) (*WalletKey, error) {
	_, created, e := l.perform(ctx, WalletEncryption, invocation{op: op_mca_wallet_key_generate, numbers: []uint32{o.flags()}, creates: []kind{walletKind}})
	if e != nil {
		return nil, e
	}
	return &WalletKey{walletState: created[0]}, nil
}
func (l *Library) UnwrapWalletKey(ctx context.Context, password, binding, envelope []byte, o SecretOptions) (*WalletKey, error) {
	_, created, e := l.perform(ctx, WalletEncryption, invocation{op: op_mca_wallet_key_unwrap, inputs: [][]byte{password, binding, envelope}, numbers: []uint32{o.flags()}, creates: []kind{walletKind}})
	if e != nil {
		return nil, e
	}
	return &WalletKey{walletState: created[0]}, nil
}

type PortableFormat uint32

const (
	PortableSeed PortableFormat = 1
	PortableKey  PortableFormat = 2
)

// SeedMetadata preserves account and independent next-receiving/change indexes in
// the existing portable seed format. Import does not establish current readiness.
type SeedMetadata struct{ Account, NextReceiving, NextChange uint32 }

func (l *Library) ImportPortable(ctx context.Context, record []byte, genesis Genesis, format PortableFormat, o SecretOptions) (*MasterSeed, SeedMetadata, error) {
	if format != PortableSeed && format != PortableKey {
		return nil, SeedMetadata{}, failure.New(sdk.INVALID_PARAMETER)
	}
	r, created, e := l.perform(ctx, PortableRecovery, invocation{op: op_mca_portable_import, inputs: [][]byte{genesis[:], record}, numbers: []uint32{uint32(format), o.flags()}, creates: []kind{seedKind}})
	if e != nil {
		return nil, SeedMetadata{}, e
	}
	metadata := SeedMetadata{binary.LittleEndian.Uint32(r.metadata[:4]), binary.LittleEndian.Uint32(r.metadata[4:8]), binary.LittleEndian.Uint32(r.metadata[8:])}
	return &MasterSeed{seedState: created[0]}, metadata, nil
}
