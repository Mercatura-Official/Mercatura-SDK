# Package addresses

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="kind"></a>

## Kind

```go
type Kind string
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="standardpq"></a>

## StandardPQ

```go
const StandardPQ Kind = "STANDARD_PQ"
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="mercaweave"></a>

## MercaWeave

```go
const MercaWeave Kind = "MERCAWEAVE"
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="unknown"></a>

## Unknown

```go
const Unknown Kind = "UNKNOWN"
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="recognize"></a>

## Recognize

```go
func Recognize(version, size int) Kind
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address"></a>

## Address

```go
type Address struct {
	network network.Parameters
	version byte
	program [32]byte
}
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="new"></a>

## New

New constructs an immutable native address from a copied 32-byte program.

```go
// New constructs an immutable native address from a copied 32-byte program.
func New(params network.Parameters, version byte, program []byte) (Address, error)
```

[Source](../../../sdk/go/addresses/addresses.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="address-valid"></a>

## Address.Valid

```go
func (a Address) Valid() bool
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address-network"></a>

## Address.Network

```go
func (a Address) Network() network.Parameters
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address-witnessversion"></a>

## Address.WitnessVersion

```go
func (a Address) WitnessVersion() byte
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address-program"></a>

## Address.Program

```go
func (a Address) Program() []byte
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address-kind"></a>

## Address.Kind

```go
func (a Address) Kind() Kind
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address-string"></a>

## Address.String

```go
func (a Address) String() string
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address-marshaljson"></a>

## Address.MarshalJSON

```go
func (a Address) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address-scriptpubkey"></a>

## Address.ScriptPubKey

```go
func (a Address) ScriptPubKey() []byte
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="address-equal"></a>

## Address.Equal

```go
func (a Address) Equal(b Address) bool
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="parse"></a>

## Parse

Parse verifies checksum, native witness version, exact length and network HRP.
Fully uppercase encoding is accepted and normalized; mixed case is rejected.

```go
// Parse verifies checksum, native witness version, exact length and network HRP.
// Fully uppercase encoding is accepted and normalized; mixed case is rejected.
func Parse(text string, params network.Parameters) (Address, error)
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="scriptpubkey"></a>

## ScriptPubKey

ScriptPubKey preserves arbitrary observed scripts; only native v2/v3 scripts
can be converted into supported payment destinations. Zero is an empty script.

```go
type ScriptPubKey struct{ raw []byte }
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="newscriptpubkey"></a>

## NewScriptPubKey

```go
func NewScriptPubKey(raw []byte) (ScriptPubKey, error)
```

[Source](../../../sdk/go/addresses/addresses.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="scriptpubkey-raw"></a>

## ScriptPubKey.Raw

```go
func (s ScriptPubKey) Raw() []byte
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="scriptpubkey-kind"></a>

## ScriptPubKey.Kind

```go
func (s ScriptPubKey) Kind() Kind
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="scriptpubkey-address"></a>

## ScriptPubKey.Address

```go
func (s ScriptPubKey) Address(params network.Parameters) (Address, error)
```

[Source](../../../sdk/go/addresses/addresses.go)

<a id="observation"></a>

## Observation

Observation separates address syntax, Core recognition and unknown ownership.

```go
type Observation struct {
	Address                Address
	SyntaxValid, CoreValid bool
	Owned, Spendable       *bool
}
```

[Source](../../../sdk/go/addresses/client.go)

<a id="client"></a>

## Client

Client borrows RPC and retains no private wallet handle. Zero is invalid.

```go
type Client struct{ rpc *rpc.Client }
```

[Source](../../../sdk/go/addresses/client.go)

<a id="newclient"></a>

## NewClient

```go
func NewClient(client *rpc.Client) (*Client, error)
```

[Source](../../../sdk/go/addresses/client.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="client-validate"></a>

## *Client.Validate

```go
func (c *Client) Validate(ctx context.Context, address Address) (Observation, error)
```

[Source](../../../sdk/go/addresses/client.go)
