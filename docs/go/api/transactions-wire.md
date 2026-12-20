# Package transactions/wire

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="hash256"></a>

## Hash256

```go
type Hash256 = id.Hash256
```

[Source](../../../sdk/go/transactions/wire/identifiers.go)

<a id="transactionid"></a>

## TransactionID

```go
type TransactionID = id.TransactionID
```

[Source](../../../sdk/go/transactions/wire/identifiers.go)

<a id="witnesstransactionid"></a>

## WitnessTransactionID

```go
type WitnessTransactionID = id.WitnessTransactionID
```

[Source](../../../sdk/go/transactions/wire/identifiers.go)

<a id="outpoint"></a>

## Outpoint

```go
type Outpoint = id.Outpoint
```

[Source](../../../sdk/go/transactions/wire/identifiers.go)

<a id="blockhash"></a>

## BlockHash

```go
type BlockHash = id.BlockHash
```

[Source](../../../sdk/go/transactions/wire/identifiers.go)

<a id="resourceoptions"></a>

## ResourceOptions

ResourceOptions bounds a single independent transaction. Zero selects approved
defaults: 400000 bytes/weight, 16000 verification cost and 1000 inputs/outputs.

```go
type ResourceOptions struct{ MaximumBytes, MaximumWeight, MaximumVerificationCost, MaximumInputs, MaximumOutputs int64 }
```

[Source](../../../sdk/go/transactions/wire/resources.go)

<a id="transactionresources"></a>

## TransactionResources

TransactionResources is immutable. Zero uses the ordinary defaults; financial
callers may narrow limits but cannot exceed the qualified protocol ceilings.

```go
type TransactionResources struct{ limits ResourceOptions }
```

[Source](../../../sdk/go/transactions/wire/resources.go)

<a id="newtransactionresources"></a>

## NewTransactionResources

```go
func NewTransactionResources(o ResourceOptions) (TransactionResources, error)
```

[Source](../../../sdk/go/transactions/wire/resources.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="transactionresources-options"></a>

## TransactionResources.Options

```go
func (r TransactionResources) Options() ResourceOptions
```

[Source](../../../sdk/go/transactions/wire/resources.go)

<a id="transactionresources-validate"></a>

## TransactionResources.Validate

```go
func (r TransactionResources) Validate(metrics amounts.FeeSize, cost int64) error
```

[Source](../../../sdk/go/transactions/wire/resources.go)

<a id="maxrawbytes"></a>

## MaxRawBytes

MaxRawBytes leaves room for hexadecimal encoding within ordinary RPC limits.

```go
const MaxRawBytes = 8388608
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="compact"></a>

## Compact

Compact encodes canonical unsigned64 CompactSize without monetary conversion.

```go
// Compact encodes canonical unsigned64 CompactSize without monetary conversion.
func Compact(n uint64) []byte
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="vector"></a>

## Vector

```go
func Vector(raw []byte) ([]byte, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="state"></a>

## State

```go
type State string
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="draft"></a>

## Draft

```go
const Draft State = "DRAFT"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="funded"></a>

## Funded

```go
const Funded State = "FUNDED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="signed"></a>

## Signed

```go
const Signed State = "SIGNED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="locallyvalidated"></a>

## LocallyValidated

```go
const LocallyValidated State = "LOCALLY_VALIDATED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="broadcastsubmitted"></a>

## BroadcastSubmitted

```go
const BroadcastSubmitted State = "BROADCAST_SUBMITTED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="mempoolobserved"></a>

## MempoolObserved

```go
const MempoolObserved State = "MEMPOOL_OBSERVED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="confirmed"></a>

## Confirmed

```go
const Confirmed State = "CONFIRMED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="confirmationrequirementmet"></a>

## ConfirmationRequirementMet

```go
const ConfirmationRequirementMet State = "CONFIRMATION_REQUIREMENT_MET"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="rejected"></a>

## Rejected

```go
const Rejected State = "REJECTED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="ambiguous"></a>

## Ambiguous

```go
const Ambiguous State = "AMBIGUOUS"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="conflicted"></a>

## Conflicted

```go
const Conflicted State = "CONFLICTED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="replaced"></a>

## Replaced

```go
const Replaced State = "REPLACED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="evicted"></a>

## Evicted

```go
const Evicted State = "EVICTED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="reorganized"></a>

## Reorganized

```go
const Reorganized State = "REORGANIZED"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="unknown"></a>

## Unknown

```go
const Unknown State = "UNKNOWN"
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="input"></a>

## Input

Input owns copied script and witness data. Coinbase is derived from the null
outpoint rather than caller-declared spendability. Zero is an ordinary zero-hash
output identity, never evidence of ownership or an authorization.

```go
type Input struct {
	outpoint Outpoint
	sequence uint32
	script   []byte
	witness  [][]byte
	coinbase bool
}
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="newinput"></a>

## NewInput

```go
func NewInput(point Outpoint, sequence uint32, script []byte, witness [][]byte) (Input, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="input-outpoint"></a>

## Input.Outpoint

```go
func (i Input) Outpoint() Outpoint
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="input-sequence"></a>

## Input.Sequence

```go
func (i Input) Sequence() uint32
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="input-scriptsig"></a>

## Input.ScriptSig

```go
func (i Input) ScriptSig() []byte
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="input-witness"></a>

## Input.Witness

```go
func (i Input) Witness() [][]byte
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="input-coinbase"></a>

## Input.Coinbase

```go
func (i Input) Coinbase() bool
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="input-rpc"></a>

## Input.RPC

```go
func (i Input) RPC() map[string]any
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="input-equalidentity"></a>

## Input.EqualIdentity

```go
func (i Input) EqualIdentity(other Input) bool
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="recipient"></a>

## Recipient

Recipient is an explicit nonzero payment destination, preserving every entry's
ordering even when multiple entries share the same address.

```go
type Recipient struct {
	address addresses.Address
	amount  amounts.Amount
}
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="newrecipient"></a>

## NewRecipient

```go
func NewRecipient(address addresses.Address, amount amounts.Amount) (Recipient, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="recipient-address"></a>

## Recipient.Address

```go
func (r Recipient) Address() addresses.Address
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="recipient-amount"></a>

## Recipient.Amount

```go
func (r Recipient) Amount() amounts.Amount
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="output"></a>

## Output

Output preserves authoritative index, amount and locking script independently
of whether its destination is recognized. Zero amounts are valid observations.

```go
type Output struct {
	index  uint32
	amount amounts.Amount
	script []byte
}
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="newoutput"></a>

## NewOutput

```go
func NewOutput(index uint32, amount amounts.Amount, script []byte) (Output, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="output-index"></a>

## Output.Index

```go
func (o Output) Index() uint32
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="output-amount"></a>

## Output.Amount

```go
func (o Output) Amount() amounts.Amount
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="output-script"></a>

## Output.Script

```go
func (o Output) Script() []byte
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="output-equal"></a>

## Output.Equal

```go
func (o Output) Equal(other Output) bool
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="spentoutput"></a>

## SpentOutput

SpentOutput records explicitly supplied previous-output evidence, not a current
unspent claim. An absent tip remains absent; it is never fabricated as genesis.

```go
type SpentOutput struct {
	outpoint Outpoint
	amount   amounts.Amount
	script   []byte
	tip      *BlockHash
}
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="newspentoutput"></a>

## NewSpentOutput

```go
func NewSpentOutput(point Outpoint, amount amounts.Amount, script []byte, tip *BlockHash) (SpentOutput, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="spentoutput-outpoint"></a>

## SpentOutput.Outpoint

```go
func (s SpentOutput) Outpoint() Outpoint
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="spentoutput-amount"></a>

## SpentOutput.Amount

```go
func (s SpentOutput) Amount() amounts.Amount
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="spentoutput-script"></a>

## SpentOutput.Script

```go
func (s SpentOutput) Script() []byte
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="spentoutput-observedtip"></a>

## SpentOutput.ObservedTip

```go
func (s SpentOutput) ObservedTip() *BlockHash
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction"></a>

## Transaction

Transaction is an immutable parsed wire container. Container validity is not
cryptographic, consensus, mempool or financial validation. Zero is invalid.

```go
type Transaction struct {
	txid              TransactionID
	wtxid             WitnessTransactionID
	version, locktime uint32
	inputs            []Input
	outputs           []Output
	metrics           amounts.FeeSize
	raw               []byte
	additional        map[string]any
}
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-valid"></a>

## Transaction.Valid

```go
func (t Transaction) Valid() bool
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-draftonly"></a>

## Transaction.DraftOnly

```go
func (t Transaction) DraftOnly() bool
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-id"></a>

## Transaction.ID

```go
func (t Transaction) ID() TransactionID
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-witnessid"></a>

## Transaction.WitnessID

```go
func (t Transaction) WitnessID() WitnessTransactionID
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-version"></a>

## Transaction.Version

```go
func (t Transaction) Version() uint32
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-locktime"></a>

## Transaction.Locktime

```go
func (t Transaction) Locktime() uint32
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-inputs"></a>

## Transaction.Inputs

```go
func (t Transaction) Inputs() []Input
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-outputs"></a>

## Transaction.Outputs

```go
func (t Transaction) Outputs() []Output
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-metrics"></a>

## Transaction.Metrics

Metrics retains conventional diagnostic weight. Full-byte policy weight is
separate; verification cost remains unknown until independently established.

```go
// Metrics retains conventional diagnostic weight. Full-byte policy weight is
// separate; verification cost remains unknown until independently established.
func (t Transaction) Metrics() amounts.FeeSize
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-policyweight"></a>

## Transaction.PolicyWeight

```go
func (t Transaction) PolicyWeight() int64
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-verificationcost"></a>

## Transaction.VerificationCost

```go
func (t Transaction) VerificationCost() rpc.Field[int64]
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-raw"></a>

## Transaction.Raw

```go
func (t Transaction) Raw() []byte
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-hex"></a>

## Transaction.Hex

```go
func (t Transaction) Hex() string
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-string"></a>

## Transaction.String

```go
func (t Transaction) String() string
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-gostring"></a>

## Transaction.GoString

```go
func (t Transaction) GoString() string
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="limits"></a>

## Limits

Limits bounds one parse/serialization operation, never lifetime history.
Its zero fields select ordinary400000bytes/1000inputs/1000outputs.

```go
type Limits struct{ MaximumBytes, MaximumInputs, MaximumOutputs int }
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="reader"></a>

## Reader

WireReader owns a copy and rejects truncated or noncanonical encodings.

```go
type Reader struct {
	data     []byte
	position int
}
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="newreader"></a>

## NewReader

```go
func NewReader(raw []byte, maximum int) (*Reader, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="reader-position"></a>

## *Reader.Position

```go
func (r *Reader) Position() int
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="reader-remaining"></a>

## *Reader.Remaining

```go
func (r *Reader) Remaining() int
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="reader-take"></a>

## *Reader.Take

```go
func (r *Reader) Take(count int) ([]byte, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="reader-integer"></a>

## *Reader.Integer

```go
func (r *Reader) Integer(size int) (uint64, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="reader-compact"></a>

## *Reader.Compact

```go
func (r *Reader) Compact(maximum uint64) (uint64, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="reader-blob"></a>

## *Reader.Blob

```go
func (r *Reader) Blob(maximum int) ([]byte, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="encode"></a>

## Encode

```go
func Encode(version uint32, inputs []Input, outputs []Output, locktime uint32, witnesses [][][]byte, maximum int) ([]byte, []byte, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="decode"></a>

## Decode

```go
func Decode(raw []byte, limits Limits) (Transaction, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="serialize"></a>

## Serialize

```go
func Serialize(transaction Transaction, witnesses [][][]byte, maximum int) ([]byte, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="unsigned"></a>

## Unsigned

Unsigned preserves ordered recipient entries, including repeated destinations.
It performs no signing, reservation or financial operation.

```go
// Unsigned preserves ordered recipient entries, including repeated destinations.
// It performs no signing, reservation or financial operation.
func Unsigned(params network.Parameters, inputs []Input, recipients []Recipient, locktime uint32) (Transaction, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="fromrpc"></a>

## FromRPC

FromRPC correlates every Core field with independently parsed canonical bytes.

```go
// FromRPC correlates every Core field with independently parsed canonical bytes.
func FromRPC(value any, raw []byte) (Transaction, error)
```

[Source](../../../sdk/go/transactions/wire/wire.go)

<a id="transaction-additionalfields"></a>

## Transaction.AdditionalFields

```go
func (t Transaction) AdditionalFields() map[string]any
```

[Source](../../../sdk/go/transactions/wire/wire.go)
