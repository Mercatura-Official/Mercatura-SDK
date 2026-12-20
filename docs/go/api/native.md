# Package native

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native`.

[Capability guide](../LIFECYCLE_AND_RECOVERY.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="available"></a>

## Available

Available reports whether this build includes the Linux cgo adapter. It does
not imply that a native library is installed, trusted or loaded.

```go
// Available reports whether this build includes the Linux cgo adapter. It does
// not imply that a native library is installed, trusted or loaded.
func Available() bool
```

[Source](../../../sdk/go/native/engine_cgo.go)

<a id="available"></a>

## Available

Available reports whether this build includes the Linux cgo adapter.

```go
// Available reports whether this build includes the Linux cgo adapter.
func Available() bool
```

[Source](../../../sdk/go/native/engine_stub.go)

<a id="masterseed-memorylocked"></a>

## *MasterSeed.MemoryLocked

```go
func (k *MasterSeed) MemoryLocked(ctx context.Context) (bool, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="secretkey-memorylocked"></a>

## *SecretKey.MemoryLocked

```go
func (k *SecretKey) MemoryLocked(ctx context.Context) (bool, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="walletkey-memorylocked"></a>

## *WalletKey.MemoryLocked

```go
func (k *WalletKey) MemoryLocked(ctx context.Context) (bool, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="masterseed-exportsecret"></a>

## *MasterSeed.ExportSecret

ExportSecret is a deliberate managed-memory plaintext export. A false consent
value fails before dispatch. Ordinary derivation/signing never exports secrets.

```go
// ExportSecret is a deliberate managed-memory plaintext export. A false consent
// value fails before dispatch. Ordinary derivation/signing never exports secrets.
func (k *MasterSeed) ExportSecret(ctx context.Context, consent bool) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="secretkey-exportsecret"></a>

## *SecretKey.ExportSecret

```go
func (k *SecretKey) ExportSecret(ctx context.Context, consent bool) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="masterseed-keypair"></a>

## *MasterSeed.Keypair

```go
func (k *MasterSeed) Keypair(ctx context.Context, o SecretOptions) (*SecretKey, *PublicKey, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="masterseed-derivestandard"></a>

## *MasterSeed.DeriveStandard

```go
func (k *MasterSeed) DeriveStandard(ctx context.Context, genesis Genesis, account, branch, index uint32, o SecretOptions) (*SecretKey, *PublicKey, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="masterseed-derivemercaweave"></a>

## *MasterSeed.DeriveMercaWeave

```go
func (k *MasterSeed) DeriveMercaWeave(ctx context.Context, genesis Genesis, account, purpose, group uint32, o SecretOptions) (*SecretKey, *PublicKey, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="masterseed-addressnonce"></a>

## *MasterSeed.AddressNonce

AddressNonce is a native derivation primitive. Higher wallet layers separately
enforce the64-member issuance, distribution, permanent ownership and group policy.

```go
// AddressNonce is a native derivation primitive. Higher wallet layers separately
// enforce the64-member issuance, distribution, permanent ownership and group policy.
func (k *MasterSeed) AddressNonce(ctx context.Context, genesis Genesis, account, purpose, group, index uint32) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="masterseed-grouprecordsmac"></a>

## *MasterSeed.GroupRecordsMAC

GroupRecordsMAC authenticates the canonical public record object using an
opaque seed. It proves neither deterministic ownership nor recovery freshness.

```go
// GroupRecordsMAC authenticates the canonical public record object using an
// opaque seed. It proves neither deterministic ownership nor recovery freshness.
func (k *MasterSeed) GroupRecordsMAC(ctx context.Context, genesis Genesis, metadata []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="masterseed-exportportable"></a>

## *MasterSeed.ExportPortable

```go
func (k *MasterSeed) ExportPortable(ctx context.Context, genesis Genesis, format PortableFormat, metadata *SeedMetadata, consent bool) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="secretkey-publickey"></a>

## *SecretKey.PublicKey

```go
func (k *SecretKey) PublicKey(ctx context.Context) (*PublicKey, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="secretkey-sign"></a>

## *SecretKey.Sign

Sign obtains fresh native OS randomness. If cancellation or Close races a
completed native signature, the complete bytes are returned alongside the
error with Outcome=COMPLETED. Retain them for higher-level reconciliation;
cancellation cannot establish that private-key work was never performed.

```go
// Sign obtains fresh native OS randomness. If cancellation or Close races a
// completed native signature, the complete bytes are returned alongside the
// error with Outcome=COMPLETED. Retain them for higher-level reconciliation;
// cancellation cannot establish that private-key work was never performed.
func (k *SecretKey) Sign(ctx context.Context, message, signatureContext []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="publickey-export"></a>

## *PublicKey.Export

```go
func (k *PublicKey) Export(ctx context.Context) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="publickey-verify"></a>

## *PublicKey.Verify

Verify returns false,nil only for a completed cryptographically invalid
signature. Invalid inputs and inability to verify remain structured errors.
Success alone establishes no transaction, chain or spending validity.

```go
// Verify returns false,nil only for a completed cryptographically invalid
// signature. Invalid inputs and inability to verify remain structured errors.
// Success alone establishes no transaction, chain or spending validity.
func (k *PublicKey) Verify(ctx context.Context, message, signature, signatureContext []byte) (bool, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="publickey-standardcommitment"></a>

## *PublicKey.StandardCommitment

```go
func (k *PublicKey) StandardCommitment(ctx context.Context) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="publickey-mercaweavecommitment"></a>

## *PublicKey.MercaWeaveCommitment

```go
func (k *PublicKey) MercaWeaveCommitment(ctx context.Context, genesis Genesis, nonce []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="walletkey-wrap"></a>

## *WalletKey.Wrap

Wrap delegates the fixed Argon2id/XChaCha20-Poly1305 native envelope. The opaque
data key is never copied into Go. Password bytes are caller-owned and borrowed.

```go
// Wrap delegates the fixed Argon2id/XChaCha20-Poly1305 native envelope. The opaque
// data key is never copied into Go. Password bytes are caller-owned and borrowed.
func (k *WalletKey) Wrap(ctx context.Context, password, binding []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="walletkey-sealseed"></a>

## *WalletKey.SealSeed

```go
func (k *WalletKey) SealSeed(ctx context.Context, seed *MasterSeed, binding []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="walletkey-openseed"></a>

## *WalletKey.OpenSeed

```go
func (k *WalletKey) OpenSeed(ctx context.Context, binding, envelope []byte, o SecretOptions) (*MasterSeed, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="walletkey-sealchunk"></a>

## *WalletKey.SealChunk

```go
func (k *WalletKey) SealChunk(ctx context.Context, plaintext, binding []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="walletkey-openchunk"></a>

## *WalletKey.OpenChunk

```go
func (k *WalletKey) OpenChunk(ctx context.Context, envelope, binding []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/handle_methods.go)

<a id="secretoptions"></a>

## SecretOptions

SecretOptions controls actual native protected-memory policy. Zero selects
best-effort locking; MemoryLocked reports the observed per-handle result.

```go
type SecretOptions struct{ RequireLock bool }
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-randombytes"></a>

## *Library.RandomBytes

RandomBytes uses the native OS CSPRNG and never an insecure fallback.

```go
// RandomBytes uses the native OS CSPRNG and never an insecure fallback.
func (l *Library) RandomBytes(ctx context.Context, length int) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-generatemasterseed"></a>

## *Library.GenerateMasterSeed

GenerateMasterSeed creates exactly32 protected native bytes. Caller owns Close.

```go
// GenerateMasterSeed creates exactly32 protected native bytes. Caller owns Close.
func (l *Library) GenerateMasterSeed(ctx context.Context, o SecretOptions) (*MasterSeed, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-importmasterseed"></a>

## *Library.ImportMasterSeed

ImportMasterSeed borrows caller bytes only for this call, then retains only an
opaque native copy. Caller controls the lifetime of the original managed bytes.

```go
// ImportMasterSeed borrows caller bytes only for this call, then retains only an
// opaque native copy. Caller controls the lifetime of the original managed bytes.
func (l *Library) ImportMasterSeed(ctx context.Context, seed []byte, o SecretOptions) (*MasterSeed, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-generatekeypair"></a>

## *Library.GenerateKeypair

GenerateKeypair uses fresh operating-system randomness. No deterministic
signing option or test RNG is exposed through this production binding.

```go
// GenerateKeypair uses fresh operating-system randomness. No deterministic
// signing option or test RNG is exposed through this production binding.
func (l *Library) GenerateKeypair(ctx context.Context, o SecretOptions) (*SecretKey, *PublicKey, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-keypairfromseed"></a>

## *Library.KeypairFromSeed

KeypairFromSeed preserves the qualified32-byte deterministic key derivation.

```go
// KeypairFromSeed preserves the qualified32-byte deterministic key derivation.
func (l *Library) KeypairFromSeed(ctx context.Context, seed []byte, o SecretOptions) (*SecretKey, *PublicKey, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-importpublickey"></a>

## *Library.ImportPublicKey

ImportPublicKey validates native ML-DSA-65 public bytes. Caller owns Close.

```go
// ImportPublicKey validates native ML-DSA-65 public bytes. Caller owns Close.
func (l *Library) ImportPublicKey(ctx context.Context, public []byte) (*PublicKey, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-sha256"></a>

## *Library.SHA256

```go
func (l *Library) SHA256(ctx context.Context, data []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-sha3-384"></a>

## *Library.SHA3_384

```go
func (l *Library) SHA3_384(ctx context.Context, data []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-doublesha256"></a>

## *Library.DoubleSHA256

```go
func (l *Library) DoubleSHA256(ctx context.Context, data []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-taggedsha256"></a>

## *Library.TaggedSHA256

```go
func (l *Library) TaggedSHA256(ctx context.Context, tag, data []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-hmacsha3-384"></a>

## *Library.HMACSHA3_384

```go
func (l *Library) HMACSHA3_384(ctx context.Context, key, data []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-hkdfsha3-384"></a>

## *Library.HKDFSHA3_384

```go
func (l *Library) HKDFSHA3_384(ctx context.Context, ikm, salt, info []byte, length int) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-pqh384"></a>

## *Library.PQH384

PQH384 delegates Core's qualified length-framed hash helper; arbitrary tags do
not become recognized consensus domains or transaction authorization.

```go
// PQH384 delegates Core's qualified length-framed hash helper; arbitrary tags do
// not become recognized consensus domains or transaction authorization.
func (l *Library) PQH384(ctx context.Context, tag, data []byte) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-domain"></a>

## *Library.Domain

Domain returns the exact approved registry bytes without a terminating NUL.

```go
// Domain returns the exact approved registry bytes without a terminating NUL.
func (l *Library) Domain(ctx context.Context, id uint32) ([]byte, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-validateprotocolcontext"></a>

## *Library.ValidateProtocolContext

```go
func (l *Library) ValidateProtocolContext(ctx context.Context, id uint32, data []byte) error
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="cryptoprofile"></a>

## CryptoProfile

CryptoProfile describes the fixed, qualified Argon2id/native AEAD profile;
callers cannot select weaker password parameters through this API.

```go
type CryptoProfile struct{ Profile, MemoryKiB, Passes, Lanes, SaltBytes uint32 }
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-walletcryptoprofile"></a>

## *Library.WalletCryptoProfile

```go
func (l *Library) WalletCryptoProfile(ctx context.Context) (CryptoProfile, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-generatewalletkey"></a>

## *Library.GenerateWalletKey

GenerateWalletKey creates a non-exportable native data-encryption key.

```go
// GenerateWalletKey creates a non-exportable native data-encryption key.
func (l *Library) GenerateWalletKey(ctx context.Context, o SecretOptions) (*WalletKey, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-unwrapwalletkey"></a>

## *Library.UnwrapWalletKey

```go
func (l *Library) UnwrapWalletKey(ctx context.Context, password, binding, envelope []byte, o SecretOptions) (*WalletKey, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="portableformat"></a>

## PortableFormat

```go
type PortableFormat uint32
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="portableseed"></a>

## PortableSeed

```go
const PortableSeed PortableFormat = 1
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="portablekey"></a>

## PortableKey

```go
const PortableKey PortableFormat = 2
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="seedmetadata"></a>

## SeedMetadata

SeedMetadata preserves account and independent next-receiving/change indexes in
the existing portable seed format. Import does not establish current readiness.

```go
type SeedMetadata struct{ Account, NextReceiving, NextChange uint32 }
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="library-importportable"></a>

## *Library.ImportPortable

```go
func (l *Library) ImportPortable(ctx context.Context, record []byte, genesis Genesis, format PortableFormat, o SecretOptions) (*MasterSeed, SeedMetadata, error)
```

[Source](../../../sdk/go/native/library_methods.go)

<a id="abiversion"></a>

## ABIVersion

```go
const ABIVersion uint32 = 65536
```

[Source](../../../sdk/go/native/native.go)

<a id="qualifiedlibrarysha256"></a>

## QualifiedLibrarySHA256

```go
const QualifiedLibrarySHA256 = "d1a9045178cb86fc408885e88a63addbbe0740e336d826f18cca7c5564f413e2"
```

[Source](../../../sdk/go/native/native.go)

<a id="publickeybytes"></a>

## PublicKeyBytes

```go
const PublicKeyBytes = 1952
```

[Source](../../../sdk/go/native/native.go)

<a id="secretkeybytes"></a>

## SecretKeyBytes

```go
const SecretKeyBytes = 4032
```

[Source](../../../sdk/go/native/native.go)

<a id="signaturebytes"></a>

## SignatureBytes

```go
const SignatureBytes = 3309
```

[Source](../../../sdk/go/native/native.go)

<a id="seedbytes"></a>

## SeedBytes

```go
const SeedBytes = 32
```

[Source](../../../sdk/go/native/native.go)

<a id="maximumcontextbytes"></a>

## MaximumContextBytes

```go
const MaximumContextBytes = 255
```

[Source](../../../sdk/go/native/native.go)

<a id="maximumhkdfbytes"></a>

## MaximumHKDFBytes

```go
const MaximumHKDFBytes = 12240
```

[Source](../../../sdk/go/native/native.go)

<a id="walletcontextbytes"></a>

## WalletContextBytes

```go
const WalletContextBytes = 112
```

[Source](../../../sdk/go/native/native.go)

<a id="wrappedwalletkeybytes"></a>

## WrappedWalletKeyBytes

```go
const WrappedWalletKeyBytes = 124
```

[Source](../../../sdk/go/native/native.go)

<a id="encryptedseedbytes"></a>

## EncryptedSeedBytes

```go
const EncryptedSeedBytes = 88
```

[Source](../../../sdk/go/native/native.go)

<a id="maximumchunkbytes"></a>

## MaximumChunkBytes

```go
const MaximumChunkBytes = 1048576
```

[Source](../../../sdk/go/native/native.go)

<a id="capability"></a>

## Capability

```go
type Capability uint64
```

[Source](../../../sdk/go/native/native.go)

<a id="securememory"></a>

## SecureMemory

```go
const SecureMemory Capability = 1 << iota
```

[Source](../../../sdk/go/native/native.go)

<a id="osrandom"></a>

## OSRandom

```go
const OSRandom
```

[Source](../../../sdk/go/native/native.go)

<a id="mldsa65"></a>

## MLDSA65

```go
const MLDSA65
```

[Source](../../../sdk/go/native/native.go)

<a id="hashkdf"></a>

## HashKDF

```go
const HashKDF
```

[Source](../../../sdk/go/native/native.go)

<a id="domains"></a>

## Domains

```go
const Domains
```

[Source](../../../sdk/go/native/native.go)

<a id="opaqueseedkeypair"></a>

## OpaqueSeedKeypair

```go
const OpaqueSeedKeypair
```

[Source](../../../sdk/go/native/native.go)

<a id="walletencryption"></a>

## WalletEncryption

```go
const WalletEncryption
```

[Source](../../../sdk/go/native/native.go)

<a id="portablerecovery"></a>

## PortableRecovery

```go
const PortableRecovery
```

[Source](../../../sdk/go/native/native.go)

<a id="backupchunks"></a>

## BackupChunks

```go
const BackupChunks
```

[Source](../../../sdk/go/native/native.go)

<a id="mercaweaverecordmac"></a>

## MercaWeaveRecordMAC

```go
const MercaWeaveRecordMAC
```

[Source](../../../sdk/go/native/native.go)

<a id="info"></a>

## Info

Info describes the loaded artifact and ABI, independently of wallet readiness
or release qualification. Its zero value describes no loaded implementation.

```go
type Info struct {
	ABIVersion        uint32
	Version           string
	Capabilities      Capability
	SHA256            string
	ReferenceArtifact bool
}
```

[Source](../../../sdk/go/native/native.go)

<a id="info-has"></a>

## Info.Has

```go
func (i Info) Has(bits Capability) bool
```

[Source](../../../sdk/go/native/native.go)

<a id="config"></a>

## Config

Config selects a trusted absolute library, never a loader search or download.
An empty ExpectedSHA256 selects the exact currently qualified artifact. An
explicit different digest is a caller trust decision, not SDK qualification.
Zero resource fields select two concurrent calls,64queued,4096live handles,
64MiBinput and60seconds per operation. Limits are not lifetime record ceilings.

```go
type Config struct {
	Path, ExpectedSHA256                                   string
	MinimumCapabilities                                    Capability
	Concurrency, Queued, MaximumHandles, MaximumInputBytes int
	Timeout                                                time.Duration
}
```

[Source](../../../sdk/go/native/native.go)

<a id="genesis"></a>

## Genesis

Genesis is canonical raw Core serialization, never displayed hexadecimal order.

```go
type Genesis [32]byte
```

[Source](../../../sdk/go/native/native.go)

<a id="genesisfromnetwork"></a>

## GenesisFromNetwork

```go
func GenesisFromNetwork(profile network.Parameters) (Genesis, error)
```

[Source](../../../sdk/go/native/native.go)

<a id="library"></a>

## Library

Library is an alias-safe owner. Closing any copied Library revokes its shared
state, drains dispatched C calls, destroys live child handles, then unloads it.
Zero is closed. No finalizer is required for sensitive resource cleanup.

```go
type Library struct{ state *libraryState }
```

[Source](../../../sdk/go/native/native.go)

<a id="masterseed"></a>

## MasterSeed

MasterSeed, SecretKey, PublicKey and WalletKey share opaque state on copying.
Close through any alias revokes all aliases. WalletKey has no secret export.

```go
type MasterSeed struct{ seedState *handle }
```

[Source](../../../sdk/go/native/native.go)

<a id="secretkey"></a>

## SecretKey

```go
type SecretKey struct{ secretState *handle }
```

[Source](../../../sdk/go/native/native.go)

<a id="publickey"></a>

## PublicKey

```go
type PublicKey struct{ publicState *handle }
```

[Source](../../../sdk/go/native/native.go)

<a id="walletkey"></a>

## WalletKey

```go
type WalletKey struct{ walletState *handle }
```

[Source](../../../sdk/go/native/native.go)

<a id="open"></a>

## Open

Open verifies the selected artifact before loading and checks the actual ABI,
version and capabilities. No key or wallet is created. Caller owns Close.

```go
// Open verifies the selected artifact before loading and checks the actual ABI,
// version and capabilities. No key or wallet is created. Caller owns Close.
func Open(ctx context.Context, config Config) (*Library, error)
```

[Source](../../../sdk/go/native/native.go)

Construction: follow the [capability guide](../LIFECYCLE_AND_RECOVERY.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="library-info"></a>

## *Library.Info

```go
func (l *Library) Info() Info
```

[Source](../../../sdk/go/native/native.go)

<a id="library-closed"></a>

## *Library.Closed

```go
func (l *Library) Closed() bool
```

[Source](../../../sdk/go/native/native.go)

<a id="library-close"></a>

## *Library.Close

```go
func (l *Library) Close() error
```

[Source](../../../sdk/go/native/native.go)

<a id="masterseed-close"></a>

## *MasterSeed.Close

```go
func (k *MasterSeed) Close() error
```

[Source](../../../sdk/go/native/native.go)

<a id="secretkey-close"></a>

## *SecretKey.Close

```go
func (k *SecretKey) Close() error
```

[Source](../../../sdk/go/native/native.go)

<a id="publickey-close"></a>

## *PublicKey.Close

```go
func (k *PublicKey) Close() error
```

[Source](../../../sdk/go/native/native.go)

<a id="walletkey-close"></a>

## *WalletKey.Close

```go
func (k *WalletKey) Close() error
```

[Source](../../../sdk/go/native/native.go)

<a id="library-string"></a>

## Library.String

```go
func (l Library) String() string
```

[Source](../../../sdk/go/native/native.go)

<a id="library-gostring"></a>

## Library.GoString

```go
func (l Library) GoString() string
```

[Source](../../../sdk/go/native/native.go)

<a id="masterseed-string"></a>

## MasterSeed.String

```go
func (k MasterSeed) String() string
```

[Source](../../../sdk/go/native/native.go)

<a id="masterseed-gostring"></a>

## MasterSeed.GoString

```go
func (k MasterSeed) GoString() string
```

[Source](../../../sdk/go/native/native.go)

<a id="secretkey-string"></a>

## SecretKey.String

```go
func (k SecretKey) String() string
```

[Source](../../../sdk/go/native/native.go)

<a id="secretkey-gostring"></a>

## SecretKey.GoString

```go
func (k SecretKey) GoString() string
```

[Source](../../../sdk/go/native/native.go)

<a id="publickey-string"></a>

## PublicKey.String

```go
func (k PublicKey) String() string
```

[Source](../../../sdk/go/native/native.go)

<a id="publickey-gostring"></a>

## PublicKey.GoString

```go
func (k PublicKey) GoString() string
```

[Source](../../../sdk/go/native/native.go)

<a id="walletkey-string"></a>

## WalletKey.String

```go
func (k WalletKey) String() string
```

[Source](../../../sdk/go/native/native.go)

<a id="walletkey-gostring"></a>

## WalletKey.GoString

```go
func (k WalletKey) GoString() string
```

[Source](../../../sdk/go/native/native.go)

<a id="library-marshaljson"></a>

## Library.MarshalJSON

```go
func (l Library) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/native/native.go)

<a id="masterseed-marshaljson"></a>

## MasterSeed.MarshalJSON

```go
func (k MasterSeed) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/native/native.go)

<a id="secretkey-marshaljson"></a>

## SecretKey.MarshalJSON

```go
func (k SecretKey) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/native/native.go)

<a id="publickey-marshaljson"></a>

## PublicKey.MarshalJSON

```go
func (k PublicKey) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/native/native.go)

<a id="walletkey-marshaljson"></a>

## WalletKey.MarshalJSON

```go
func (k WalletKey) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/native/native.go)

<a id="resourcestatus"></a>

## ResourceStatus

ResourceStatus is a bounded current resource observation, not custody readiness.

```go
type ResourceStatus struct {
	Closed                                       bool
	LiveHandles, ReservedHandles, ActiveOrQueued int
}
```

[Source](../../../sdk/go/native/native.go)

<a id="library-resources"></a>

## *Library.Resources

```go
func (l *Library) Resources() ResourceStatus
```

[Source](../../../sdk/go/native/native.go)

<a id="library-ownsmasterseed"></a>

## *Library.OwnsMasterSeed

OwnsMasterSeed checks opaque resource ownership without exposing a pointer or
transferring authority. It is a current observation; subsequent Close can revoke it.

```go
// OwnsMasterSeed checks opaque resource ownership without exposing a pointer or
// transferring authority. It is a current observation; subsequent Close can revoke it.
func (l *Library) OwnsMasterSeed(seed *MasterSeed) bool
```

[Source](../../../sdk/go/native/native.go)
