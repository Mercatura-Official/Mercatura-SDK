# Package psbt

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="maximumbytes"></a>

## MaximumBytes

```go
const MaximumBytes = 8 << 20
```

[Source](../../../sdk/go/psbt/container.go)

<a id="maximumentries"></a>

## MaximumEntries

```go
const MaximumEntries = 4096
```

[Source](../../../sdk/go/psbt/container.go)

<a id="entry"></a>

## Entry

Entry is caller-owned. Constructors copy every key and value.

```go
type Entry struct{ Key, Value []byte }
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container"></a>

## Container

Container owns immutable maps and an independently decoded unsigned transaction.
Its zero value is invalid. Unknown proprietary fields are preserved exactly.

```go
type Container struct {
	globals         []Entry
	inputs, outputs [][]Entry
	unsigned        wire.Transaction
	valid           bool
}
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-valid"></a>

## Container.Valid

```go
func (c Container) Valid() bool
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-global"></a>

## Container.Global

```go
func (c Container) Global() []Entry
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-inputs"></a>

## Container.Inputs

```go
func (c Container) Inputs() [][]Entry
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-outputs"></a>

## Container.Outputs

```go
func (c Container) Outputs() [][]Entry
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-unsigned"></a>

## Container.Unsigned

```go
func (c Container) Unsigned() wire.Transaction
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-string"></a>

## Container.String

```go
func (c Container) String() string
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-gostring"></a>

## Container.GoString

```go
func (c Container) GoString() string
```

[Source](../../../sdk/go/psbt/container.go)

<a id="decodeencoding"></a>

## DecodeEncoding

DecodeEncoding validates bounded canonical Base64 and PSBT magic. Core may use
this envelope with a zero-input draft; full Parse additionally requires a real
unsigned transaction with at least one ordinary input.

```go
// DecodeEncoding validates bounded canonical Base64 and PSBT magic. Core may use
// this envelope with a zero-input draft; full Parse additionally requires a real
// unsigned transaction with at least one ordinary input.
func DecodeEncoding(text string) ([]byte, error)
```

[Source](../../../sdk/go/psbt/container.go)

<a id="field"></a>

## Field

Field separates a minimally encoded field type from its key data.

```go
// Field separates a minimally encoded field type from its key data.
func Field(key []byte) (uint64, []byte, error)
```

[Source](../../../sdk/go/psbt/container.go)

<a id="parse"></a>

## Parse

```go
func Parse(text string) (Container, error)
```

[Source](../../../sdk/go/psbt/container.go)

<a id="parsebytes"></a>

## ParseBytes

```go
func ParseBytes(raw []byte) (Container, error)
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-bytes"></a>

## Container.Bytes

```go
func (c Container) Bytes() ([]byte, error)
```

[Source](../../../sdk/go/psbt/container.go)

<a id="container-encoded"></a>

## Container.Encoded

```go
func (c Container) Encoded() (string, error)
```

[Source](../../../sdk/go/psbt/container.go)

<a id="new"></a>

## New

New validates through the same parser; no unchecked maps enter a Container.

```go
// New validates through the same parser; no unchecked maps enter a Container.
func New(globals []Entry, inputs, outputs [][]Entry) (Container, error)
```

[Source](../../../sdk/go/psbt/container.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="container-merge"></a>

## Container.Merge

Merge preserves unknown fields and rejects conflicting evidence. The unsigned
transaction must be byte-identical; merging never signs or changes recipients.

```go
// Merge preserves unknown fields and rejects conflicting evidence. The unsigned
// transaction must be byte-identical; merging never signs or changes recipients.
func (c Container) Merge(other Container) (Container, error)
```

[Source](../../../sdk/go/psbt/container.go)

<a id="groupnoncefield"></a>

## GroupNonceField

The frozen MercaWeave proprietary namespace is independent of the Standard PQ
namespace. Every returned key is caller-owned; no private operation occurs.

```go
// The frozen MercaWeave proprietary namespace is independent of the Standard PQ
// namespace. Every returned key is caller-owned; no private operation occurs.
func GroupNonceField() []byte
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="groupreferencefield"></a>

## GroupReferenceField

```go
func GroupReferenceField() []byte
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="grouppublickeyfield"></a>

## GroupPublicKeyField

```go
func GroupPublicKeyField() []byte
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="groupsignaturefield"></a>

## GroupSignatureField

```go
func GroupSignatureField() []byte
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-validategrouped"></a>

## Container.ValidateGrouped

ValidateGrouped enforces the accepted strict coordinator map/field rules,
canonical earlier anchors, required witness UTXOs and exact final evidence.
The shared immutable container has an 8MiB/1000-input operational bound; Core
coordinator ceilings are not a promise that this wallet supports larger data.

```go
// ValidateGrouped enforces the accepted strict coordinator map/field rules,
// canonical earlier anchors, required witness UTXOs and exact final evidence.
// The shared immutable container has an 8MiB/1000-input operational bound; Core
// coordinator ceilings are not a promise that this wallet supports larger data.
func (c Container) ValidateGrouped() error
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="preparegrouped"></a>

## PrepareGrouped

PrepareGrouped creates canonical public PSBT metadata from complete previous
transactions. Standard public keys are required at every Standard PQ input;
grouped positions require nil Standard keys. No native/private work occurs.

```go
// PrepareGrouped creates canonical public PSBT metadata from complete previous
// transactions. Standard public keys are required at every Standard PQ input;
// grouped positions require nil Standard keys. No native/private work occurs.
func PrepareGrouped(transaction wire.Transaction, previous []wire.Transaction, members []mercaweave.Member, standardPublicKeys [][]byte) (Container, error)
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-preparedgrouped"></a>

## Container.PreparedGrouped

PreparedGrouped independently validates all commitments and reconstructs the
exact original transaction and canonical manifest before public inspection.

```go
// PreparedGrouped independently validates all commitments and reconstructs the
// exact original transaction and canonical manifest before public inspection.
func (c Container) PreparedGrouped(ctx context.Context, library *native.Library, profile network.Parameters, candidateHeight int64, resources wire.TransactionResources) (mercaweave.Prepared, error)
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="groupinspection"></a>

## GroupInspection

GroupInspection holds independently verified supplied signatures; false
completeness retains unsigned inputs. Placeholder witnesses are public shape
evidence only and cannot finalize until every completeness bit is true.

```go
type GroupInspection struct {
	prepared  mercaweave.Prepared
	complete  []bool
	witnesses [][][]byte
}
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="groupinspection-prepared"></a>

## GroupInspection.Prepared

```go
func (v GroupInspection) Prepared() mercaweave.Prepared
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="groupinspection-complete"></a>

## GroupInspection.Complete

```go
func (v GroupInspection) Complete() []bool
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="groupinspection-witnesses"></a>

## GroupInspection.Witnesses

```go
func (v GroupInspection) Witnesses() [][][]byte
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-inspectgrouped"></a>

## Container.InspectGrouped

```go
func (c Container) InspectGrouped(ctx context.Context, library *native.Library, profile network.Parameters, candidateHeight int64, resources wire.TransactionResources) (GroupInspection, error)
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-withgroupsignature"></a>

## Container.WithGroupSignature

WithGroupSignature adds original public evidence at an anchor. Conflicts never
overwrite earlier evidence; callers inspect before adding private authority.

```go
// WithGroupSignature adds original public evidence at an anchor. Conflicts never
// overwrite earlier evidence; callers inspect before adding private authority.
func (c Container) WithGroupSignature(anchor int, signature []byte) (Container, error)
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-withgroupedstandardsignature"></a>

## Container.WithGroupedStandardSignature

```go
func (c Container) WithGroupedStandardSignature(index int, public, signature []byte) (Container, error)
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-groupedstandardauthority"></a>

## Container.GroupedStandardAuthority

GroupedStandardAuthority exposes copied Standard PQ evidence within a strict
mixed container, including containers carrying completed group final witnesses.

```go
// GroupedStandardAuthority exposes copied Standard PQ evidence within a strict
// mixed container, including containers carrying completed group final witnesses.
func (c Container) GroupedStandardAuthority(index int) (public, signature []byte, err error)
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-groupedtransaction"></a>

## Container.GroupedTransaction

GroupedTransaction assembles complete public evidence without verifying
signatures, fees or chain eligibility. Financial callers must independently
finalize/verify it; assembling bytes grants no spending/submission authority.

```go
// GroupedTransaction assembles complete public evidence without verifying
// signatures, fees or chain eligibility. Financial callers must independently
// finalize/verify it; assembling bytes grants no spending/submission authority.
func (c Container) GroupedTransaction(maximumBytes int) (wire.Transaction, error)
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-finalizegrouped"></a>

## Container.FinalizeGrouped

FinalizeGrouped verifies full previous transactions, every native signature,
exact accounting and configured resources. It performs no signing or broadcast.

```go
// FinalizeGrouped verifies full previous transactions, every native signature,
// exact accounting and configured resources. It performs no signing or broadcast.
func (c Container) FinalizeGrouped(ctx context.Context, library *native.Library, profile network.Parameters, candidateHeight int64, options FinalizeOptions) ([]byte, error)
```

[Source](../../../sdk/go/psbt/grouped.go)

<a id="container-previousoutputs"></a>

## Container.PreviousOutputs

PreviousOutputs validates every supplied full previous transaction and witness
UTXO. requireFull is mandatory for independent offline signing; a witness UTXO
alone is permitted only when another authority independently verifies it.

```go
// PreviousOutputs validates every supplied full previous transaction and witness
// UTXO. requireFull is mandatory for independent offline signing; a witness UTXO
// alone is permitted only when another authority independently verifies it.
func (c Container) PreviousOutputs(requireFull bool) ([]wire.SpentOutput, error)
```

[Source](../../../sdk/go/psbt/previous.go)

<a id="standardpublickeyfield"></a>

## StandardPublicKeyField

StandardPublicKeyField and StandardSignatureField return copied, frozen
Mercatura proprietary keys. Field insertion alone grants no signing authority.

```go
// StandardPublicKeyField and StandardSignatureField return copied, frozen
// Mercatura proprietary keys. Field insertion alone grants no signing authority.
func StandardPublicKeyField() []byte
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="standardsignaturefield"></a>

## StandardSignatureField

```go
func StandardSignatureField() []byte
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="container-validatestandard"></a>

## Container.ValidateStandard

ValidateStandard checks Standard PQ PSBT input semantics while preserving
unknown fields. It rejects ECDSA partial signatures and conflicting final data.

```go
// ValidateStandard checks Standard PQ PSBT input semantics while preserving
// unknown fields. It rejects ECDSA partial signatures and conflicting final data.
func (c Container) ValidateStandard() error
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="container-withinputfields"></a>

## Container.WithInputFields

WithInputFields returns a fully preflighted immutable container. Existing
values may be repeated identically; conflicting fields never overwrite evidence.

```go
// WithInputFields returns a fully preflighted immutable container. Existing
// values may be repeated identically; conflicting fields never overwrite evidence.
func (c Container) WithInputFields(index int, fields []Entry) (Container, error)
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="container-withstandardsignature"></a>

## Container.WithStandardSignature

WithStandardSignature retains supplied public signature evidence. It never
invokes private custody; FinalizeStandard independently verifies all authority.

```go
// WithStandardSignature retains supplied public signature evidence. It never
// invokes private custody; FinalizeStandard independently verifies all authority.
func (c Container) WithStandardSignature(index int, public, signature []byte) (Container, error)
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="finalizeoptions"></a>

## FinalizeOptions

FinalizeOptions requires explicit exact fee limits and immutable resource
bounds. A zero Limits value is invalid. No submission is performed.

```go
type FinalizeOptions struct {
	Limits    amounts.FeeLimits
	Resources wire.TransactionResources
}
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="container-finalizestandard"></a>

## Container.FinalizeStandard

FinalizeStandard verifies every full previous transaction, native commitment,
Standard PQ signature, fee and resource limit before assembling original bytes.
This public container operation authorizes no wallet action or broadcast.

```go
// FinalizeStandard verifies every full previous transaction, native commitment,
// Standard PQ signature, fee and resource limit before assembling original bytes.
// This public container operation authorizes no wallet action or broadcast.
func (c Container) FinalizeStandard(ctx context.Context, library *native.Library, profile network.Parameters, options FinalizeOptions) ([]byte, error)
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="container-standardauthority"></a>

## Container.StandardAuthority

StandardAuthority returns copied public authority fields. Missing authority is
represented by nil bytes; this observation never grants signing permission.

```go
// StandardAuthority returns copied public authority fields. Missing authority is
// represented by nil bytes; this observation never grants signing permission.
func (c Container) StandardAuthority(index int) (public, signature []byte, err error)
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="container-verifysuppliedstandard"></a>

## Container.VerifySuppliedStandard

VerifySuppliedStandard checks every supplied public commitment and signature
before additional authority is added. Unsigned inputs remain unsigned.

```go
// VerifySuppliedStandard checks every supplied public commitment and signature
// before additional authority is added. Unsigned inputs remain unsigned.
func (c Container) VerifySuppliedStandard(ctx context.Context, library *native.Library, profile network.Parameters) error
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="container-standardtransaction"></a>

## Container.StandardTransaction

StandardTransaction assembles complete supplied witness fields without invoking
cryptography. Use FinalizeStandard to validate signatures, fees and resources.
This method exists to retain original bytes after interrupted native work.

```go
// StandardTransaction assembles complete supplied witness fields without invoking
// cryptography. Use FinalizeStandard to validate signatures, fees and resources.
// This method exists to retain original bytes after interrupted native work.
func (c Container) StandardTransaction(maximum int) (wire.Transaction, error)
```

[Source](../../../sdk/go/psbt/standard.go)

<a id="preparestandard"></a>

## PrepareStandard

PrepareStandard creates public PSBT handoff data with canonical stripped full
previous transactions. It uses no native operations or private custody.

```go
// PrepareStandard creates public PSBT handoff data with canonical stripped full
// previous transactions. It uses no native operations or private custody.
func PrepareStandard(unsigned wire.Transaction, previous []wire.Transaction, publicKeys [][]byte) (Container, error)
```

[Source](../../../sdk/go/psbt/standard.go)
