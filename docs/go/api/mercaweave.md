# Package mercaweave

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave`.

[Capability guide](../MERCAWEAVE.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="maximumrecords"></a>

## MaximumRecords

```go
const MaximumRecords = 4096
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="maximumrecordfilebytes"></a>

## MaximumRecordFileBytes

```go
const MaximumRecordFileBytes = 8179815
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="monitoringsignaturecontext"></a>

## MonitoringSignatureContext

```go
const MonitoringSignatureContext = "Mercatura/PQGroupMonitoring/v1"
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="entry"></a>

## Entry

Entry contains one immutable public issued group record. Coordinates are
account/purpose/group/position; each deterministic group has64positions.

```go
type Entry struct {
	account, purpose, group, position uint32
	public, nonce                     []byte
}
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="newentry"></a>

## NewEntry

```go
func NewEntry(account, purpose, group, position uint32, public, nonce []byte) (Entry, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

Construction: follow the [capability guide](../MERCAWEAVE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="entry-account"></a>

## Entry.Account

```go
func (e Entry) Account() uint32
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="entry-purpose"></a>

## Entry.Purpose

```go
func (e Entry) Purpose() uint32
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="entry-group"></a>

## Entry.Group

```go
func (e Entry) Group() uint32
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="entry-position"></a>

## Entry.Position

```go
func (e Entry) Position() uint32
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="entry-publickey"></a>

## Entry.PublicKey

```go
func (e Entry) PublicKey() []byte
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="entry-nonce"></a>

## Entry.Nonce

```go
func (e Entry) Nonce() []byte
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="entry-encode"></a>

## Entry.Encode

```go
func (e Entry) Encode() ([]byte, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records"></a>

## Records

Records is immutable canonical public metadata plus its native master MAC.
Successful parsing establishes format only, not authentication, ownership,
completeness, freshness, current history or financial readiness. Zero is invalid.

```go
type Records struct {
	profile network.Parameters
	entries []Entry
	mac     []byte
}
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="newrecords"></a>

## NewRecords

NewRecords checks bounded sequential namespace ordering and permanent-script
uniqueness. Canonical export controllers must order their bounded record sample
by original group reservation/member order before invoking this constructor.

```go
// NewRecords checks bounded sequential namespace ordering and permanent-script
// uniqueness. Canonical export controllers must order their bounded record sample
// by original group reservation/member order before invoking this constructor.
func NewRecords(profile network.Parameters, entries []Entry, mac []byte) (Records, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

Construction: follow the [capability guide](../MERCAWEAVE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="records-valid"></a>

## Records.Valid

```go
func (r Records) Valid() bool
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records-network"></a>

## Records.Network

```go
func (r Records) Network() network.Parameters
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records-entries"></a>

## Records.Entries

```go
func (r Records) Entries() []Entry
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records-mac"></a>

## Records.MAC

```go
func (r Records) MAC() []byte
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records-metadata"></a>

## Records.Metadata

```go
func (r Records) Metadata() ([]byte, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records-serialized"></a>

## Records.Serialized

```go
func (r Records) Serialized() ([]byte, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records-encode"></a>

## Records.Encode

```go
func (r Records) Encode() ([]byte, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="parserecords"></a>

## ParseRecords

ParseRecords accepts only the exact version1 portable record grammar, bound to
the explicit canonical genesis. The maximum file size is a per-object bound.

```go
// ParseRecords accepts only the exact version1 portable record grammar, bound to
// the explicit canonical genesis. The maximum file size is a per-object bound.
func ParseRecords(raw []byte, profile network.Parameters) (Records, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records-verifypublic"></a>

## Records.VerifyPublic

VerifyPublic checks every native v3 commitment and rejects duplicate scripts.
It cannot authenticate ownership or the completeness of this bounded object.

```go
// VerifyPublic checks every native v3 commitment and rejects duplicate scripts.
// It cannot authenticate ownership or the completeness of this bounded object.
func (r Records) VerifyPublic(ctx context.Context, library *native.Library) error
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="privaterecordoptions"></a>

## PrivateRecordOptions

```go
type PrivateRecordOptions struct {
	MaximumGroups int
	RequireLock   bool
}
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="records-verifyprivate"></a>

## Records.VerifyPrivate

VerifyPrivate delegates MAC and deterministic key/nonce checks to the existing
native master. The master remains caller-owned; successful authentication does
not establish complete issuance, fresh financial state or recovery readiness.

```go
// VerifyPrivate delegates MAC and deterministic key/nonce checks to the existing
// native master. The master remains caller-owned; successful authentication does
// not establish complete issuance, fresh financial state or recovery readiness.
func (r Records) VerifyPrivate(ctx context.Context, master *native.MasterSeed, options PrivateRecordOptions) error
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="monitoringcertificate"></a>

## MonitoringCertificate

MonitoringCertificate is copied public signature evidence. Verification always
requires an independently trusted Standard PQ signer commitment.

```go
type MonitoringCertificate struct{ public, signature []byte }
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="newmonitoringcertificate"></a>

## NewMonitoringCertificate

```go
func NewMonitoringCertificate(public, signature []byte) (MonitoringCertificate, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

Construction: follow the [capability guide](../MERCAWEAVE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="monitoringcertificate-publickey"></a>

## MonitoringCertificate.PublicKey

```go
func (c MonitoringCertificate) PublicKey() []byte
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="monitoringcertificate-signature"></a>

## MonitoringCertificate.Signature

```go
func (c MonitoringCertificate) Signature() []byte
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="monitoringcertificate-encode"></a>

## MonitoringCertificate.Encode

```go
func (c MonitoringCertificate) Encode() ([]byte, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="parsemonitoringcertificate"></a>

## ParseMonitoringCertificate

```go
func ParseMonitoringCertificate(raw []byte) (MonitoringCertificate, error)
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="monitoringcertificate-verify"></a>

## MonitoringCertificate.Verify

```go
func (c MonitoringCertificate) Verify(ctx context.Context, records Records, library *native.Library, trustedCommitment []byte) error
```

[Source](../../../sdk/go/mercaweave/records.go)

<a id="maximumgroupedinputs"></a>

## MaximumGroupedInputs

```go
const MaximumGroupedInputs = 4096
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="maximumgroups"></a>

## MaximumGroups

```go
const MaximumGroups = 256
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="maximumgroupmembers"></a>

## MaximumGroupMembers

```go
const MaximumGroupMembers = 1024
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="member"></a>

## Member

Member is an immutable input/key/nonce assignment. Zero is invalid; all byte
arguments and returned slices are copied. A public assignment is not ownership.

```go
type Member struct {
	index         uint32
	public, nonce []byte
}
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="newmember"></a>

## NewMember

```go
func NewMember(index uint32, public, nonce []byte) (Member, error)
```

[Source](../../../sdk/go/mercaweave/transaction.go)

Construction: follow the [capability guide](../MERCAWEAVE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="member-inputindex"></a>

## Member.InputIndex

```go
func (m Member) InputIndex() uint32
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="member-publickey"></a>

## Member.PublicKey

```go
func (m Member) PublicKey() []byte
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="member-nonce"></a>

## Member.Nonce

```go
func (m Member) Nonce() []byte
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="authorizationgroup"></a>

## AuthorizationGroup

AuthorizationGroup is an immutable ordered group, whose anchor is its first
member. NewAuthorizationGroup validates format, not previous-output provenance.

```go
type AuthorizationGroup struct {
	anchor  uint32
	public  []byte
	members []Member
}
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="newauthorizationgroup"></a>

## NewAuthorizationGroup

```go
func NewAuthorizationGroup(anchor uint32, public []byte, members []Member) (AuthorizationGroup, error)
```

[Source](../../../sdk/go/mercaweave/transaction.go)

Construction: follow the [capability guide](../MERCAWEAVE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="authorizationgroup-anchor"></a>

## AuthorizationGroup.Anchor

```go
func (g AuthorizationGroup) Anchor() uint32
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="authorizationgroup-publickey"></a>

## AuthorizationGroup.PublicKey

```go
func (g AuthorizationGroup) PublicKey() []byte
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="authorizationgroup-members"></a>

## AuthorizationGroup.Members

```go
func (g AuthorizationGroup) Members() []Member
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="manifest"></a>

## Manifest

Manifest encodes the frozen canonical Core manifest. It rejects duplicate
assignments and keys; its bounded sort is over one transaction, never history.

```go
// Manifest encodes the frozen canonical Core manifest. It rejects duplicate
// assignments and keys; its bounded sort is over one transaction, never history.
func Manifest(groups []AuthorizationGroup) ([]byte, error)
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared"></a>

## Prepared

Prepared is immutable public transaction context. Native commitment matching
is checked at construction; the supplied prevouts still require independent
provenance/unspentness checks at a financial boundary. Zero is invalid.

```go
type Prepared struct {
	valid       bool
	profile     network.Parameters
	transaction wire.Transaction
	recipients  []int
	change      *int
	metrics     amounts.FeeSize
	cost        int64
	groups      []AuthorizationGroup
	spent       []wire.SpentOutput
	height      int64
	resources   wire.TransactionResources
}
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-valid"></a>

## Prepared.Valid

```go
func (p Prepared) Valid() bool
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-network"></a>

## Prepared.Network

```go
func (p Prepared) Network() network.Parameters
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-transaction"></a>

## Prepared.Transaction

```go
func (p Prepared) Transaction() wire.Transaction
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-recipientindexes"></a>

## Prepared.RecipientIndexes

```go
func (p Prepared) RecipientIndexes() []int
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-changeindex"></a>

## Prepared.ChangeIndex

```go
func (p Prepared) ChangeIndex() *int
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-estimatedsignedmetrics"></a>

## Prepared.EstimatedSignedMetrics

```go
func (p Prepared) EstimatedSignedMetrics() amounts.FeeSize
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-verificationcost"></a>

## Prepared.VerificationCost

```go
func (p Prepared) VerificationCost() int64
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-groups"></a>

## Prepared.Groups

```go
func (p Prepared) Groups() []AuthorizationGroup
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-previousoutputs"></a>

## Prepared.PreviousOutputs

```go
func (p Prepared) PreviousOutputs() []wire.SpentOutput
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-candidateheight"></a>

## Prepared.CandidateHeight

```go
func (p Prepared) CandidateHeight() int64
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="prepared-resources"></a>

## Prepared.Resources

```go
func (p Prepared) Resources() wire.TransactionResources
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="constructoptions"></a>

## ConstructOptions

```go
type ConstructOptions struct {
	CandidateHeight int64
	Change          *wire.Recipient
	ChangePosition  *int
	Locktime        uint32
	Resources       wire.TransactionResources
}
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="construct"></a>

## Construct

Construct validates bounded native v2/v3 inputs and exact ordered recipients,
groups by actual equal public keys, and checks every v3 commitment. It performs
public native work only and requires explicit candidate-height activation.

```go
// Construct validates bounded native v2/v3 inputs and exact ordered recipients,
// groups by actual equal public keys, and checks every v3 commitment. It performs
// public native work only and requires explicit candidate-height activation.
func Construct(ctx context.Context, library *native.Library, profile network.Parameters, inputs []wire.Input, recipients []wire.Recipient, spent []wire.SpentOutput, members []Member, options ConstructOptions) (Prepared, error)
```

[Source](../../../sdk/go/mercaweave/transaction.go)

<a id="attachsignatures"></a>

## AttachSignatures

AttachSignatures assembles copied public witness bytes only after every group
and Standard PQ witness is available. It does not verify or grant authority.

```go
// AttachSignatures assembles copied public witness bytes only after every group
// and Standard PQ witness is available. It does not verify or grant authority.
func AttachSignatures(prepared Prepared, signatures [][]byte, standard [][][]byte) ([]byte, error)
```

[Source](../../../sdk/go/mercaweave/transaction.go)
