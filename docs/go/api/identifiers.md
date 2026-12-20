# Package identifiers

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="hash256"></a>

## Hash256

Hash256 holds display-order bytes by value. Its zero value is the all-zero hash.

```go
type Hash256 [32]byte
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="parsehash256"></a>

## ParseHash256

```go
func ParseHash256(text string) (Hash256, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="hash256-string"></a>

## Hash256.String

```go
func (h Hash256) String() string
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="hash256-wirebytes"></a>

## Hash256.WireBytes

```go
func (h Hash256) WireBytes() []byte
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="hash256-marshaljson"></a>

## Hash256.MarshalJSON

```go
func (h Hash256) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="hash256-unmarshaljson"></a>

## *Hash256.UnmarshalJSON

```go
func (h *Hash256) UnmarshalJSON(raw []byte) error
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="transactionid"></a>

## TransactionID

```go
type TransactionID Hash256
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="witnesstransactionid"></a>

## WitnessTransactionID

```go
type WitnessTransactionID Hash256
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="blockhash"></a>

## BlockHash

```go
type BlockHash Hash256
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="parsetransactionid"></a>

## ParseTransactionID

```go
func ParseTransactionID(text string) (TransactionID, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="parsewitnesstransactionid"></a>

## ParseWitnessTransactionID

```go
func ParseWitnessTransactionID(text string) (WitnessTransactionID, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="parseblockhash"></a>

## ParseBlockHash

```go
func ParseBlockHash(text string) (BlockHash, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="transactionid-string"></a>

## TransactionID.String

```go
func (h TransactionID) String() string
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="transactionid-wirebytes"></a>

## TransactionID.WireBytes

```go
func (h TransactionID) WireBytes() []byte
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="transactionid-marshaljson"></a>

## TransactionID.MarshalJSON

```go
func (h TransactionID) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="transactionid-unmarshaljson"></a>

## *TransactionID.UnmarshalJSON

```go
func (h *TransactionID) UnmarshalJSON(raw []byte) error
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="witnesstransactionid-string"></a>

## WitnessTransactionID.String

```go
func (h WitnessTransactionID) String() string
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="witnesstransactionid-wirebytes"></a>

## WitnessTransactionID.WireBytes

```go
func (h WitnessTransactionID) WireBytes() []byte
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="witnesstransactionid-marshaljson"></a>

## WitnessTransactionID.MarshalJSON

```go
func (h WitnessTransactionID) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="witnesstransactionid-unmarshaljson"></a>

## *WitnessTransactionID.UnmarshalJSON

```go
func (h *WitnessTransactionID) UnmarshalJSON(raw []byte) error
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="blockhash-string"></a>

## BlockHash.String

```go
func (h BlockHash) String() string
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="blockhash-wirebytes"></a>

## BlockHash.WireBytes

```go
func (h BlockHash) WireBytes() []byte
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="blockhash-marshaljson"></a>

## BlockHash.MarshalJSON

```go
func (h BlockHash) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="blockhash-unmarshaljson"></a>

## *BlockHash.UnmarshalJSON

```go
func (h *BlockHash) UnmarshalJSON(raw []byte) error
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="outpoint"></a>

## Outpoint

Outpoint identifies one exact output. Output ordering is never merged by address.

```go
type Outpoint struct {
	Transaction TransactionID
	Index       uint32
}
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="outpoint-string"></a>

## Outpoint.String

```go
func (o Outpoint) String() string
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="parseoutpoint"></a>

## ParseOutpoint

```go
func ParseOutpoint(text string) (Outpoint, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="blockheight"></a>

## BlockHeight

BlockHeight is a validated nonnegative signed64 height. Its zero value is zero.

```go
type BlockHeight struct{ height int64 }
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="newblockheight"></a>

## NewBlockHeight

```go
func NewBlockHeight(n int64) (BlockHeight, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="blockheight-int64"></a>

## BlockHeight.Int64

```go
func (h BlockHeight) Int64() int64
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="blockheight-marshaljson"></a>

## BlockHeight.MarshalJSON

```go
func (h BlockHeight) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="confirmations"></a>

## Confirmations

Confirmations permits Core's negative conflicted observations; zero is unconfirmed.

```go
type Confirmations int64
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="confirmations-confirmed"></a>

## Confirmations.Confirmed

```go
func (c Confirmations) Confirmed() bool
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="confirmations-conflicted"></a>

## Confirmations.Conflicted

```go
func (c Confirmations) Conflicted() bool
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="confirmations-walleteligible"></a>

## Confirmations.WalletEligible

WalletEligible preserves normal Core wallet selection policy (101 confirmations
for coinbase) separately from 100-confirmation candidate consensus eligibility.

```go
// WalletEligible preserves normal Core wallet selection policy (101 confirmations
// for coinbase) separately from 100-confirmation candidate consensus eligibility.
func (c Confirmations) WalletEligible(coinbase bool) bool
```

[Source](../../../sdk/go/identifiers/identifiers.go)

<a id="confirmations-candidateeligible"></a>

## Confirmations.CandidateEligible

```go
func (c Confirmations) CandidateEligible(coinbase bool) bool
```

[Source](../../../sdk/go/identifiers/identifiers.go)
