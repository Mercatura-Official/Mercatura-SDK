# Package network

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="name"></a>

## Name

```go
type Name string
```

[Source](../../../sdk/go/network/network.go)

<a id="mainnet"></a>

## Mainnet

```go
const Mainnet Name = "mainnet"
```

[Source](../../../sdk/go/network/network.go)

<a id="testnet"></a>

## Testnet

```go
const Testnet Name = "testnet"
```

[Source](../../../sdk/go/network/network.go)

<a id="signet"></a>

## Signet

```go
const Signet Name = "signet"
```

[Source](../../../sdk/go/network/network.go)

<a id="regtest"></a>

## Regtest

```go
const Regtest Name = "regtest"
```

[Source](../../../sdk/go/network/network.go)

<a id="protocolversion"></a>

## ProtocolVersion

```go
const ProtocolVersion = 70017
```

[Source](../../../sdk/go/network/network.go)

<a id="currenttransactionversion"></a>

## CurrentTransactionVersion

```go
const CurrentTransactionVersion = 2
```

[Source](../../../sdk/go/network/network.go)

<a id="activation"></a>

## Activation

Activation explicitly distinguishes unscheduled activation from height zero.

```go
type Activation struct {
	Scheduled bool
	Height    int64
}
```

[Source](../../../sdk/go/network/network.go)

<a id="options"></a>

## Options

Options supplies explicit supported overrides. Nil activation pointers retain
the network defaults; &Activation{} explicitly disables a schedule.

```go
type Options struct {
	GenesisHash                              string
	MercahashV2, MercaWeave, WitnessResource *Activation
	SignetChallenge                          []byte
}
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters"></a>

## Parameters

Parameters is a validated immutable network configuration. Returned byte slices
are copies. Equality includes activation and signet challenge configuration.

```go
type Parameters struct {
	name            Name
	profile         profile
	genesis         string
	v2, mw, witness Activation
	challenge       []byte
}
```

[Source](../../../sdk/go/network/network.go)

<a id="new"></a>

## New

New constructs a recognized network. It never falls back to mainnet.

```go
// New constructs a recognized network. It never falls back to mainnet.
func New(name Name, options Options) (Parameters, error)
```

[Source](../../../sdk/go/network/network.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="parameters-valid"></a>

## Parameters.Valid

```go
func (p Parameters) Valid() bool
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-name"></a>

## Parameters.Name

```go
func (p Parameters) Name() Name
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-genesishash"></a>

## Parameters.GenesisHash

```go
func (p Parameters) GenesisHash() string
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-rpcchain"></a>

## Parameters.RPCChain

```go
func (p Parameters) RPCChain() string
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-rpcport"></a>

## Parameters.RPCPort

```go
func (p Parameters) RPCPort() int
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-p2pport"></a>

## Parameters.P2PPort

```go
func (p Parameters) P2PPort() int
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-bech32hrp"></a>

## Parameters.Bech32HRP

```go
func (p Parameters) Bech32HRP() string
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-genesisbytes"></a>

## Parameters.GenesisBytes

```go
func (p Parameters) GenesisBytes() []byte
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-signetchallenge"></a>

## Parameters.SignetChallenge

```go
func (p Parameters) SignetChallenge() []byte
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-expectedsignetchallenge"></a>

## Parameters.ExpectedSignetChallenge

```go
func (p Parameters) ExpectedSignetChallenge() []byte
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-messagestart"></a>

## Parameters.MessageStart

```go
func (p Parameters) MessageStart() []byte
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-verifyidentity"></a>

## Parameters.VerifyIdentity

VerifyIdentity requires actual chain/genesis/challenge evidence from the node.
Address HRP, ports and a matching reported balance are not network evidence.

```go
// VerifyIdentity requires actual chain/genesis/challenge evidence from the node.
// Address HRP, ports and a matching reported balance are not network evidence.
func (p Parameters) VerifyIdentity(chain, genesis string, challenge []byte) error
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-activation"></a>

## Parameters.Activation

```go
func (p Parameters) Activation(feature string, at int64) (bool, error)
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-activationheight"></a>

## Parameters.ActivationHeight

```go
func (p Parameters) ActivationHeight(feature string) (Activation, error)
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-capacitybytes"></a>

## Parameters.CapacityBytes

CapacityBytes uses absolute height and the frozen bounded doubling schedule.

```go
// CapacityBytes uses absolute height and the frozen bounded doubling schedule.
func (p Parameters) CapacityBytes(at int64) (int64, error)
```

[Source](../../../sdk/go/network/network.go)

<a id="parameters-equal"></a>

## Parameters.Equal

```go
func (p Parameters) Equal(other Parameters) bool
```

[Source](../../../sdk/go/network/network.go)

<a id="referencejson"></a>

## ReferenceJSON

ReferenceJSON returns a fresh exact copy of the authoritative protocol constants.

```go
// ReferenceJSON returns a fresh exact copy of the authoritative protocol constants.
func ReferenceJSON() []byte
```

[Source](../../../sdk/go/network/network.go)

<a id="referencesha256"></a>

## ReferenceSHA256

```go
func ReferenceSHA256() string
```

[Source](../../../sdk/go/network/network.go)
