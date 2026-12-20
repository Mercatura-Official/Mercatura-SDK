// SPDX-License-Identifier: MIT
package native

import (
	"context"
	"encoding/binary"
	"errors"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
)

func memoryLocked(ctx context.Context, h *handle, op operation) (bool, error) {
	r, _, e := h.library().perform(ctx, SecureMemory, invocation{op: op}, h)
	if e != nil {
		return false, e
	}
	return r.numbers[0]&1 != 0, nil
}
func (k *MasterSeed) MemoryLocked(ctx context.Context) (bool, error) {
	return memoryLocked(ctx, k.resource(), op_mca_master_seed_memory_status)
}
func (k *SecretKey) MemoryLocked(ctx context.Context) (bool, error) {
	return memoryLocked(ctx, k.resource(), op_mca_secret_key_memory_status)
}
func (k *WalletKey) MemoryLocked(ctx context.Context) (bool, error) {
	return memoryLocked(ctx, k.resource(), op_mca_wallet_key_memory_status)
}

// ExportSecret is a deliberate managed-memory plaintext export. A false consent
// value fails before dispatch. Ordinary derivation/signing never exports secrets.
func (k *MasterSeed) ExportSecret(ctx context.Context, consent bool) ([]byte, error) {
	if !consent {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	h := k.resource()
	return dataCall(ctx, h.library(), SecureMemory, invocation{op: op_mca_master_seed_export, numbers: []uint32{1}, output: SeedBytes}, h)
}
func (k *SecretKey) ExportSecret(ctx context.Context, consent bool) ([]byte, error) {
	if !consent {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	h := k.resource()
	return dataCall(ctx, h.library(), SecureMemory, invocation{op: op_mca_secret_key_export, numbers: []uint32{1}, output: SecretKeyBytes}, h)
}
func (k *MasterSeed) Keypair(ctx context.Context, o SecretOptions) (*SecretKey, *PublicKey, error) {
	h := k.resource()
	return pairCall(ctx, h.library(), OpaqueSeedKeypair|MLDSA65, invocation{op: op_mca_master_seed_keypair, numbers: []uint32{o.flags()}}, h)
}
func (k *MasterSeed) DeriveStandard(ctx context.Context, genesis Genesis, account, branch, index uint32, o SecretOptions) (*SecretKey, *PublicKey, error) {
	h := k.resource()
	return pairCall(ctx, h.library(), Domains|MLDSA65, invocation{op: op_mca_standard_keypair_derive, inputs: [][]byte{genesis[:]}, numbers: []uint32{account, branch, index, o.flags()}}, h)
}
func (k *MasterSeed) DeriveMercaWeave(ctx context.Context, genesis Genesis, account, purpose, group uint32, o SecretOptions) (*SecretKey, *PublicKey, error) {
	h := k.resource()
	return pairCall(ctx, h.library(), Domains|MLDSA65, invocation{op: op_mca_mercaweave_keypair_derive, inputs: [][]byte{genesis[:]}, numbers: []uint32{account, purpose, group, o.flags()}}, h)
}

// AddressNonce is a native derivation primitive. Higher wallet layers separately
// enforce the64-member issuance, distribution, permanent ownership and group policy.
func (k *MasterSeed) AddressNonce(ctx context.Context, genesis Genesis, account, purpose, group, index uint32) ([]byte, error) {
	h := k.resource()
	return dataCall(ctx, h.library(), Domains, invocation{op: op_mca_mercaweave_address_nonce, inputs: [][]byte{genesis[:]}, numbers: []uint32{account, purpose, group, index}, output: 32}, h)
}

// GroupRecordsMAC authenticates the canonical public record object using an
// opaque seed. It proves neither deterministic ownership nor recovery freshness.
func (k *MasterSeed) GroupRecordsMAC(ctx context.Context, genesis Genesis, metadata []byte) ([]byte, error) {
	h := k.resource()
	return dataCall(ctx, h.library(), MercaWeaveRecordMAC, invocation{op: op_mca_mercaweave_records_mac, inputs: [][]byte{genesis[:], metadata}, output: 48}, h)
}
func (k *MasterSeed) ExportPortable(ctx context.Context, genesis Genesis, format PortableFormat, metadata *SeedMetadata, consent bool) ([]byte, error) {
	if !consent || format != PortableSeed && format != PortableKey || format == PortableSeed && metadata == nil || format == PortableKey && metadata != nil {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	var data []byte
	size := 160
	if format == PortableSeed {
		size = 144
		data = make([]byte, 12)
		binary.LittleEndian.PutUint32(data[:4], metadata.Account)
		binary.LittleEndian.PutUint32(data[4:8], metadata.NextReceiving)
		binary.LittleEndian.PutUint32(data[8:], metadata.NextChange)
	}
	h := k.resource()
	return dataCall(ctx, h.library(), PortableRecovery, invocation{op: op_mca_portable_export, inputs: [][]byte{genesis[:], data}, numbers: []uint32{uint32(format), 1}, output: size}, h)
}
func (k *SecretKey) PublicKey(ctx context.Context) (*PublicKey, error) {
	h := k.resource()
	_, created, e := h.library().perform(ctx, SecureMemory, invocation{op: op_mca_secret_key_public_key, creates: []kind{publicKind}}, h)
	if e != nil {
		return nil, e
	}
	return &PublicKey{publicState: created[0]}, nil
}

// Sign obtains fresh native OS randomness. If cancellation or Close races a
// completed native signature, the complete bytes are returned alongside the
// error with Outcome=COMPLETED. Retain them for higher-level reconciliation;
// cancellation cannot establish that private-key work was never performed.
func (k *SecretKey) Sign(ctx context.Context, message, signatureContext []byte) ([]byte, error) {
	h := k.resource()
	r, _, e := h.library().perform(ctx, MLDSA65|OSRandom, invocation{op: op_mca_mldsa65_sign, inputs: [][]byte{message, signatureContext}, output: SignatureBytes}, h)
	return r.data, e
}
func (k *PublicKey) Export(ctx context.Context) ([]byte, error) {
	h := k.resource()
	return dataCall(ctx, h.library(), SecureMemory, invocation{op: op_mca_public_key_export, output: PublicKeyBytes}, h)
}

// Verify returns false,nil only for a completed cryptographically invalid
// signature. Invalid inputs and inability to verify remain structured errors.
// Success alone establishes no transaction, chain or spending validity.
func (k *PublicKey) Verify(ctx context.Context, message, signature, signatureContext []byte) (bool, error) {
	h := k.resource()
	r, _, e := h.library().perform(ctx, MLDSA65, invocation{op: op_mca_mldsa65_verify, inputs: [][]byte{message, signatureContext, signature}}, h)
	if r.code == uint32(sdk.INVALID_SIGNATURE) && errors.Is(e, sdk.INVALID_SIGNATURE) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	return true, nil
}
func (k *PublicKey) StandardCommitment(ctx context.Context) ([]byte, error) {
	h := k.resource()
	return dataCall(ctx, h.library(), Domains, invocation{op: op_mca_standard_key_commitment, output: 32}, h)
}
func (k *PublicKey) MercaWeaveCommitment(ctx context.Context, genesis Genesis, nonce []byte) ([]byte, error) {
	h := k.resource()
	return dataCall(ctx, h.library(), Domains, invocation{op: op_mca_mercaweave_key_commitment, inputs: [][]byte{genesis[:], nonce}, output: 32}, h)
}

// Wrap delegates the fixed Argon2id/XChaCha20-Poly1305 native envelope. The opaque
// data key is never copied into Go. Password bytes are caller-owned and borrowed.
func (k *WalletKey) Wrap(ctx context.Context, password, binding []byte) ([]byte, error) {
	h := k.resource()
	return dataCall(ctx, h.library(), WalletEncryption, invocation{op: op_mca_wallet_key_wrap, inputs: [][]byte{password, binding}, output: WrappedWalletKeyBytes}, h)
}
func (k *WalletKey) SealSeed(ctx context.Context, seed *MasterSeed, binding []byte) ([]byte, error) {
	h := k.resource()
	return dataCall(ctx, h.library(), WalletEncryption, invocation{op: op_mca_wallet_key_seal_seed, inputs: [][]byte{binding}, output: EncryptedSeedBytes}, h, seed.resource())
}
func (k *WalletKey) OpenSeed(ctx context.Context, binding, envelope []byte, o SecretOptions) (*MasterSeed, error) {
	h := k.resource()
	_, created, e := h.library().perform(ctx, WalletEncryption, invocation{op: op_mca_wallet_key_open_seed, inputs: [][]byte{binding, envelope}, numbers: []uint32{o.flags()}, creates: []kind{seedKind}}, h)
	if e != nil {
		return nil, e
	}
	return &MasterSeed{seedState: created[0]}, nil
}
func (k *WalletKey) SealChunk(ctx context.Context, plaintext, binding []byte) ([]byte, error) {
	if len(plaintext) > MaximumChunkBytes {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	h := k.resource()
	return dataCall(ctx, h.library(), BackupChunks, invocation{op: op_mca_wallet_key_seal_chunk, inputs: [][]byte{binding, plaintext}, output: len(plaintext) + 56}, h)
}
func (k *WalletKey) OpenChunk(ctx context.Context, envelope, binding []byte) ([]byte, error) {
	if len(envelope) < 56 || len(envelope) > MaximumChunkBytes+56 {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	h := k.resource()
	return dataCall(ctx, h.library(), BackupChunks, invocation{op: op_mca_wallet_key_open_chunk, inputs: [][]byte{binding, envelope}, output: len(envelope) - 56}, h)
}
