# Package mercatura

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="capabilitystate"></a>

## CapabilityState

CapabilityState distinguishes unavailable evidence from a known capability.
Its zero value is Unknown. Availability does not establish financial readiness.

```go
type CapabilityState uint8
```

[Source](../../../sdk/go/contracts.go)

<a id="unknown"></a>

## Unknown

```go
const Unknown CapabilityState = iota
```

[Source](../../../sdk/go/contracts.go)

<a id="available"></a>

## Available

```go
const Available
```

[Source](../../../sdk/go/contracts.go)

<a id="unavailable"></a>

## Unavailable

```go
const Unavailable
```

[Source](../../../sdk/go/contracts.go)

<a id="capabilitystate-string"></a>

## CapabilityState.String

```go
func (s CapabilityState) String() string
```

[Source](../../../sdk/go/contracts.go)

<a id="qualificationstate"></a>

## QualificationState

QualificationState records tested scope independently from capability discovery.
The zero value is NotTested.

```go
type QualificationState uint8
```

[Source](../../../sdk/go/contracts.go)

<a id="nottested"></a>

## NotTested

```go
const NotTested QualificationState = iota
```

[Source](../../../sdk/go/contracts.go)

<a id="inprogress"></a>

## InProgress

```go
const InProgress
```

[Source](../../../sdk/go/contracts.go)

<a id="qualified"></a>

## Qualified

```go
const Qualified
```

[Source](../../../sdk/go/contracts.go)

<a id="qualifiedwithrestrictions"></a>

## QualifiedWithRestrictions

```go
const QualifiedWithRestrictions
```

[Source](../../../sdk/go/contracts.go)

<a id="incompatible"></a>

## Incompatible

```go
const Incompatible
```

[Source](../../../sdk/go/contracts.go)

<a id="qualificationstate-string"></a>

## QualificationState.String

```go
func (s QualificationState) String() string
```

[Source](../../../sdk/go/contracts.go)

<a id="executionoutcome"></a>

## ExecutionOutcome

ExecutionOutcome is evidence about execution. Its zero value is UnknownOutcome;
absent information is never classified as rejection or proof of no dispatch.

```go
type ExecutionOutcome uint8
```

[Source](../../../sdk/go/contracts.go)

<a id="unknownoutcome"></a>

## UnknownOutcome

```go
const UnknownOutcome ExecutionOutcome = iota
```

[Source](../../../sdk/go/contracts.go)

<a id="notsubmitted"></a>

## NotSubmitted

```go
const NotSubmitted
```

[Source](../../../sdk/go/contracts.go)

<a id="rejected"></a>

## Rejected

```go
const Rejected
```

[Source](../../../sdk/go/contracts.go)

<a id="completed"></a>

## Completed

```go
const Completed
```

[Source](../../../sdk/go/contracts.go)

<a id="rpcerror"></a>

## RPCError

```go
const RPCError
```

[Source](../../../sdk/go/contracts.go)

<a id="ambiguous"></a>

## Ambiguous

```go
const Ambiguous
```

[Source](../../../sdk/go/contracts.go)

<a id="executionoutcome-string"></a>

## ExecutionOutcome.String

```go
func (s ExecutionOutcome) String() string
```

[Source](../../../sdk/go/contracts.go)

<a id="resourcebudget"></a>

## ResourceBudget

ResourceBudget bounds a single unit of work, not lifetime financial history.
Its zero value is invalid. Callers must supply all three limits explicitly.

```go
type ResourceBudget struct {
	MaximumRows  uint32
	MaximumBytes uint64
	Timeout      time.Duration
}
```

[Source](../../../sdk/go/contracts.go)

<a id="resourcebudget-validate"></a>

## ResourceBudget.Validate

Validate rejects absent or excessive per-operation limits.

```go
// Validate rejects absent or excessive per-operation limits.
func (b ResourceBudget) Validate() error
```

[Source](../../../sdk/go/contracts.go)

<a id="resourcebudget-context"></a>

## ResourceBudget.Context

Context bounds work by both the caller context and this budget. The caller owns
the returned cancel function. Cancellation cannot reverse an already committed
database transaction, native signature or remote financial operation.

```go
// Context bounds work by both the caller context and this budget. The caller owns
// the returned cancel function. Cancellation cannot reverse an already committed
// database transaction, native signature or remote financial operation.
func (b ResourceBudget) Context(parent context.Context) (context.Context, context.CancelFunc, error)
```

[Source](../../../sdk/go/contracts.go)

<a id="page"></a>

## Page

Page is a bounded snapshot with an explicit continuation cursor. Complete must
be checked independently from record count. The zero value proves no completion.
Records are owned by the caller; implementations must not expose mutable state.

```go
type Page[T any, Cursor any] struct {
	Records  []T
	Next     *Cursor
	Complete bool
}
```

[Source](../../../sdk/go/contracts.go)

<a id="qualificationevidence"></a>

## QualificationEvidence

QualificationEvidence describes specific input-bound testing, not authorization.
The zero value contains no qualification evidence.

```go
type QualificationEvidence struct {
	State              QualificationState
	Scope              string
	SourceCommit       string
	EvidenceReferences []string
}
```

[Source](../../../sdk/go/contracts.go)

<a id="version"></a>

## Version

Version is the development SDK version, independent of Core or the native ABI.

```go
const Version = "1.0.0-dev"
```

[Source](../../../sdk/go/doc.go)

<a id="coreversion"></a>

## CoreVersion

CoreVersion identifies the pinned development compatibility target.

```go
const CoreVersion = "1.0.4"
```

[Source](../../../sdk/go/doc.go)

<a id="corereference"></a>

## CoreReference

CoreReference identifies the immutable Core source used for qualification.

```go
const CoreReference = "a2e485bfa85c621a9dbace3e6a587544ac3fafdd"
```

[Source](../../../sdk/go/doc.go)
