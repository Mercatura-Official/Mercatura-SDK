# Package crypto

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto`.

[Capability guide](../INDEPENDENT_WALLETS.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="standardsignaturecontext"></a>

## StandardSignatureContext

StandardSignatureContext is the frozen ML-DSA-65 transaction context. No NUL
terminator or implicit prehash is appended by the SDK.

```go
const StandardSignatureContext = "Mercatura/PQAuth/v1"
```

[Source](../../../sdk/go/crypto/authorization.go)

<a id="standardauthorization"></a>

## StandardAuthorization

StandardAuthorization caches the five public component commitments using the
existing native PQH384 engine. It contains no secret or financial authority.
Close belongs to the borrowed native Library owner; zero is invalid.

```go
type StandardAuthorization struct {
	library  *native.Library
	prefix   []byte
	standard []bool
}
```

[Source](../../../sdk/go/crypto/authorization.go)

<a id="newstandardauthorization"></a>

## NewStandardAuthorization

NewStandardAuthorization validates exact ordered prevout identities and native
scripts. Supplied prevouts are context, not proof that an output is unspent.
Financial controllers must independently verify provenance and authorization.

```go
// NewStandardAuthorization validates exact ordered prevout identities and native
// scripts. Supplied prevouts are context, not proof that an output is unspent.
// Financial controllers must independently verify provenance and authorization.
func NewStandardAuthorization(ctx context.Context, library *native.Library, profile network.Parameters, transaction wire.Transaction, spent []wire.SpentOutput) (*StandardAuthorization, error)
```

[Source](../../../sdk/go/crypto/authorization.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="standardauthorization-digest"></a>

## *StandardAuthorization.Digest

```go
func (a *StandardAuthorization) Digest(ctx context.Context, index int) ([]byte, error)
```

[Source](../../../sdk/go/crypto/authorization.go)

<a id="standardauthdigest"></a>

## StandardAuthDigest

StandardAuthDigest calculates the frozen public transaction context. It grants
neither trust in the prevouts nor permission to sign.

```go
// StandardAuthDigest calculates the frozen public transaction context. It grants
// neither trust in the prevouts nor permission to sign.
func StandardAuthDigest(ctx context.Context, library *native.Library, profile network.Parameters, transaction wire.Transaction, spent []wire.SpentOutput, index int) ([]byte, error)
```

[Source](../../../sdk/go/crypto/authorization.go)

<a id="verifystandardinput"></a>

## VerifyStandardInput

VerifyStandardInput checks one exact two-item witness and its commitment. Mixed
transactions may call this for their Standard PQ inputs; group verification is
a separate authorization capability. Malformed inputs return structured errors.

```go
// VerifyStandardInput checks one exact two-item witness and its commitment. Mixed
// transactions may call this for their Standard PQ inputs; group verification is
// a separate authorization capability. Malformed inputs return structured errors.
func VerifyStandardInput(ctx context.Context, library *native.Library, profile network.Parameters, transaction wire.Transaction, spent []wire.SpentOutput, index int) (bool, error)
```

[Source](../../../sdk/go/crypto/authorization.go)

<a id="verifystandardtransaction"></a>

## VerifyStandardTransaction

VerifyStandardTransaction requires every input to carry Standard PQ authority.
It verifies signatures and format, not chain eligibility or spending consent.

```go
// VerifyStandardTransaction requires every input to carry Standard PQ authority.
// It verifies signatures and format, not chain eligibility or spending consent.
func VerifyStandardTransaction(ctx context.Context, library *native.Library, profile network.Parameters, transaction wire.Transaction, spent []wire.SpentOutput) (bool, error)
```

[Source](../../../sdk/go/crypto/authorization.go)

<a id="nativelibrary"></a>

## NativeLibrary

```go
type NativeLibrary = native.Library
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="config"></a>

## Config

```go
type Config = native.Config
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="info"></a>

## Info

```go
type Info = native.Info
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="masterseed"></a>

## MasterSeed

```go
type MasterSeed = native.MasterSeed
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="secretkey"></a>

## SecretKey

```go
type SecretKey = native.SecretKey
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="publickey"></a>

## PublicKey

```go
type PublicKey = native.PublicKey
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="walletkey"></a>

## WalletKey

```go
type WalletKey = native.WalletKey
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="secretoptions"></a>

## SecretOptions

```go
type SecretOptions = native.SecretOptions
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="genesis"></a>

## Genesis

```go
type Genesis = native.Genesis
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="capability"></a>

## Capability

```go
type Capability = native.Capability
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="seedmetadata"></a>

## SeedMetadata

```go
type SeedMetadata = native.SeedMetadata
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="portableformat"></a>

## PortableFormat

```go
type PortableFormat = native.PortableFormat
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="portableseed"></a>

## PortableSeed

```go
const PortableSeed = native.PortableSeed
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="portablekey"></a>

## PortableKey

```go
const PortableKey = native.PortableKey
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="open"></a>

## Open

Open binds the explicitly configured trusted native artifact and performs no
wallet, transaction or network operation. The caller must Close the library.

```go
// Open binds the explicitly configured trusted native artifact and performs no
// wallet, transaction or network operation. The caller must Close the library.
func Open(ctx context.Context, config Config) (*NativeLibrary, error)
```

[Source](../../../sdk/go/crypto/crypto.go)

Construction: follow the [capability guide](../INDEPENDENT_WALLETS.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="available"></a>

## Available

```go
func Available() bool
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="genesisfromnetwork"></a>

## GenesisFromNetwork

```go
func GenesisFromNetwork(profile network.Parameters) (Genesis, error)
```

[Source](../../../sdk/go/crypto/crypto.go)

<a id="groupsignaturecontext"></a>

## GroupSignatureContext

```go
const GroupSignatureContext = "Mercatura/PQGroupAuth/v1"
```

[Source](../../../sdk/go/crypto/group_authorization.go)

<a id="groupdigests"></a>

## GroupDigests

GroupDigests contains copied public commitments from the existing native engine.
Accessors expose no mutable internal state. Zero is invalid transaction context.

```go
type GroupDigests struct {
	components            [][]byte
	transaction, manifest []byte
	authorization         [][]byte
}
```

[Source](../../../sdk/go/crypto/group_authorization.go)

<a id="groupdigests-components"></a>

## GroupDigests.Components

```go
func (d GroupDigests) Components() [][]byte
```

[Source](../../../sdk/go/crypto/group_authorization.go)

<a id="groupdigests-transaction"></a>

## GroupDigests.Transaction

```go
func (d GroupDigests) Transaction() []byte
```

[Source](../../../sdk/go/crypto/group_authorization.go)

<a id="groupdigests-manifest"></a>

## GroupDigests.Manifest

```go
func (d GroupDigests) Manifest() []byte
```

[Source](../../../sdk/go/crypto/group_authorization.go)

<a id="groupdigests-authorization"></a>

## GroupDigests.Authorization

```go
func (d GroupDigests) Authorization() [][]byte
```

[Source](../../../sdk/go/crypto/group_authorization.go)

<a id="groupeddigests"></a>

## GroupedDigests

GroupedDigests implements only the frozen public serialization/composition over
qualified native PQH384 domains17–24. It establishes no previous-output trust,
key ownership, chain eligibility or financial consent.

```go
// GroupedDigests implements only the frozen public serialization/composition over
// qualified native PQH384 domains17–24. It establishes no previous-output trust,
// key ownership, chain eligibility or financial consent.
func GroupedDigests(ctx context.Context, library *native.Library, prepared mercaweave.Prepared) (GroupDigests, error)
```

[Source](../../../sdk/go/crypto/group_authorization.go)

<a id="verifygrouped"></a>

## VerifyGrouped

VerifyGrouped verifies every group and Standard PQ input of the original exact
prepared transaction. No callback may bypass a non-v3 input. A successful
result still requires independent chain, custody and financial-readiness gates.

```go
// VerifyGrouped verifies every group and Standard PQ input of the original exact
// prepared transaction. No callback may bypass a non-v3 input. A successful
// result still requires independent chain, custody and financial-readiness gates.
func VerifyGrouped(ctx context.Context, library *native.Library, prepared mercaweave.Prepared, raw []byte) (bool, error)
```

[Source](../../../sdk/go/crypto/group_authorization.go)
