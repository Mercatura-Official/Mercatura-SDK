# Package errors

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors`.

[Capability guide](../GETTING_STARTED.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="code"></a>

## Code

Code is a stable machine identifier and an errors.Is target. Unknown values
cannot construct an SDK Error and never acquire a valid category implicitly.

```go
type Code int
```

[Source](../../../sdk/go/errors/errors.go)

<a id="code-error"></a>

## Code.Error

```go
func (c Code) Error() string
```

[Source](../../../sdk/go/errors/errors.go)

<a id="category"></a>

## Category

Category identifies the frozen shared error families. Category inspection
replaces language-specific inheritance while preserving all original families.

```go
type Category string
```

[Source](../../../sdk/go/errors/errors.go)

<a id="transport"></a>

## Transport

```go
const Transport Category = "transport"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="httpauthentication"></a>

## HTTPAuthentication

```go
const HTTPAuthentication Category = "http_authentication"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="protocol"></a>

## Protocol

```go
const Protocol Category = "protocol"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="validation"></a>

## Validation

```go
const Validation Category = "validation"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="compatibility"></a>

## Compatibility

```go
const Compatibility Category = "compatibility"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="walletrecovery"></a>

## WalletRecovery

```go
const WalletRecovery Category = "wallet_recovery"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="cryptography"></a>

## Cryptography

```go
const Cryptography Category = "cryptography"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="financialsafety"></a>

## FinancialSafety

```go
const FinancialSafety Category = "financial_safety"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="resourceinternal"></a>

## ResourceInternal

```go
const ResourceInternal Category = "resource_internal"
```

[Source](../../../sdk/go/errors/errors.go)

<a id="entry"></a>

## Entry

```go
type Entry struct {
	Code     Code
	Name     string
	Category Category
}
```

[Source](../../../sdk/go/errors/errors.go)

<a id="lookup"></a>

## Lookup

Lookup returns a copy, preventing external registry modification.

```go
// Lookup returns a copy, preventing external registry modification.
func Lookup(code Code) (Entry, bool)
```

[Source](../../../sdk/go/errors/errors.go)

<a id="registry"></a>

## Registry

Registry returns an independent sorted inventory of all 124 identifiers.

```go
// Registry returns an independent sorted inventory of all 124 identifiers.
func Registry() []Entry
```

[Source](../../../sdk/go/errors/errors.go)

<a id="context"></a>

## Context

Context retains bounded identifiers for explicit programmatic inspection. It
is excluded from all ordinary error formatting and wire records. Applications
must treat their own operation identifiers as potentially sensitive.

```go
type Context struct{ Method, RequestID, OperationID, Field, Network, TransactionID string }
```

[Source](../../../sdk/go/errors/errors.go)

<a id="options"></a>

## Options

Options supplies explicit outcome and reconciliation evidence. The zero value
means ambiguous execution, with retries disabled. UntrustedMessage is discarded.
Causes retain only SDK errors or canonical context cancellation/deadline
sentinels; arbitrary messages, URLs, credentials and remote objects are dropped.

```go
type Options struct {
	Outcome                                                           m.ExecutionOutcome
	Retryable, ReconciliationRequired, ReadOnly, FinanciallySensitive bool
	CoreRPCCode                                                       *int32
	HTTPStatus                                                        *uint16
	Context                                                           Context
	Compatibility                                                     m.QualificationState
	Cause                                                             error
	UntrustedMessage                                                  string
}
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error"></a>

## Error

Error is immutable after construction. Its zero value is an invalid SDK error,
displayed safely and classified conservatively as ambiguous execution.

```go
type Error struct {
	entry            Entry
	outcome          m.ExecutionOutcome
	retry, reconcile bool
	core             *int32
	status           *uint16
	context          Context
	compatibility    m.QualificationState
	cause            error
}
```

[Source](../../../sdk/go/errors/errors.go)

<a id="new"></a>

## New

New validates metadata and derives mandatory reconciliation holds. It never
retains arbitrary remote text and does not initiate retries or recovery.

```go
// New validates metadata and derives mandatory reconciliation holds. It never
// retains arbitrary remote text and does not initiate retries or recovery.
func New(code Code, options Options) (*Error, error)
```

[Source](../../../sdk/go/errors/errors.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="newcore"></a>

## NewCore

NewCore preserves the signed Core RPC code, never the remote error message.

```go
// NewCore preserves the signed Core RPC code, never the remote error message.
func NewCore(coreCode int32, sensitive bool) (*Error, error)
```

[Source](../../../sdk/go/errors/errors.go)

Construction: follow the [capability guide](../GETTING_STARTED.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="error-error"></a>

## *Error.Error

```go
func (e *Error) Error() string
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-gostring"></a>

## *Error.GoString

```go
func (e *Error) GoString() string
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-format"></a>

## *Error.Format

```go
func (e *Error) Format(s fmt.State, verb rune)
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-code"></a>

## *Error.Code

```go
func (e *Error) Code() Code
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-name"></a>

## *Error.Name

```go
func (e *Error) Name() string
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-category"></a>

## *Error.Category

```go
func (e *Error) Category() Category
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-outcome"></a>

## *Error.Outcome

```go
func (e *Error) Outcome() m.ExecutionOutcome
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-retryable"></a>

## *Error.Retryable

```go
func (e *Error) Retryable() bool
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-reconciliationrequired"></a>

## *Error.ReconciliationRequired

```go
func (e *Error) ReconciliationRequired() bool
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-corerpccode"></a>

## *Error.CoreRPCCode

```go
func (e *Error) CoreRPCCode() (int32, bool)
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-httpstatus"></a>

## *Error.HTTPStatus

```go
func (e *Error) HTTPStatus() (uint16, bool)
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-context"></a>

## *Error.Context

```go
func (e *Error) Context() Context
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-compatibility"></a>

## *Error.Compatibility

```go
func (e *Error) Compatibility() m.QualificationState
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-unwrap"></a>

## *Error.Unwrap

```go
func (e *Error) Unwrap() error
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-is"></a>

## *Error.Is

Is matches stable identifiers through arbitrary standard Go wrapping.

```go
// Is matches stable identifiers through arbitrary standard Go wrapping.
func (e *Error) Is(target error) bool
```

[Source](../../../sdk/go/errors/errors.go)

<a id="record"></a>

## Record

Record is the shared allowlisted, sanitized wire representation. Optional codes
are copies; modifying a returned Record cannot change the originating Error.

```go
type Record struct {
	SchemaVersion          int      `json:"schema_version"`
	SDKCode                Code     `json:"sdk_code"`
	Name                   string   `json:"name"`
	Category               Category `json:"category"`
	Message                string   `json:"message"`
	Retryable              bool     `json:"retryable"`
	ExecutionState         string   `json:"execution_state"`
	ReconciliationRequired bool     `json:"reconciliation_required"`
	CoreRPCCode            *int32   `json:"core_rpc_code,omitempty"`
	HTTPStatus             *uint16  `json:"http_status,omitempty"`
}
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-record"></a>

## *Error.Record

```go
func (e *Error) Record() Record
```

[Source](../../../sdk/go/errors/errors.go)

<a id="error-marshaljson"></a>

## *Error.MarshalJSON

```go
func (e *Error) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/errors/errors.go)

<a id="incategory"></a>

## InCategory

InCategory inspects through wrappers; unknown errors match no SDK category.

```go
// InCategory inspects through wrappers; unknown errors match no SDK category.
func InCategory(err error, category Category) bool
```

[Source](../../../sdk/go/errors/errors.go)

<a id="connection-failed"></a>

## CONNECTION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CONNECTION_FAILED Code = 1001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="connection-timeout"></a>

## CONNECTION_TIMEOUT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CONNECTION_TIMEOUT Code = 1002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="response-timeout"></a>

## RESPONSE_TIMEOUT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RESPONSE_TIMEOUT Code = 1003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="request-deadline-exceeded"></a>

## REQUEST_DEADLINE_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const REQUEST_DEADLINE_EXCEEDED Code = 1004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="connection-lost"></a>

## CONNECTION_LOST

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CONNECTION_LOST Code = 1005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="client-closed"></a>

## CLIENT_CLOSED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CLIENT_CLOSED Code = 1006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="request-cancelled"></a>

## REQUEST_CANCELLED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const REQUEST_CANCELLED Code = 1007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="pool-acquisition-timeout"></a>

## POOL_ACQUISITION_TIMEOUT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const POOL_ACQUISITION_TIMEOUT Code = 1008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="transport-unavailable"></a>

## TRANSPORT_UNAVAILABLE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const TRANSPORT_UNAVAILABLE Code = 1009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="ambiguous-execution"></a>

## AMBIGUOUS_EXECUTION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const AMBIGUOUS_EXECUTION Code = 1010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="http-error"></a>

## HTTP_ERROR

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const HTTP_ERROR Code = 2001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="authentication-failed"></a>

## AUTHENTICATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const AUTHENTICATION_FAILED Code = 2002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="authorization-failed"></a>

## AUTHORIZATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const AUTHORIZATION_FAILED Code = 2003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="credentials-unavailable"></a>

## CREDENTIALS_UNAVAILABLE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CREDENTIALS_UNAVAILABLE Code = 2004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-cookie"></a>

## INVALID_COOKIE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_COOKIE Code = 2005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="insecure-credential-storage"></a>

## INSECURE_CREDENTIAL_STORAGE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INSECURE_CREDENTIAL_STORAGE Code = 2006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="tls-validation-failed"></a>

## TLS_VALIDATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const TLS_VALIDATION_FAILED Code = 2007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="insecure-transport"></a>

## INSECURE_TRANSPORT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INSECURE_TRANSPORT Code = 2008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="redirect-rejected"></a>

## REDIRECT_REJECTED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const REDIRECT_REJECTED Code = 2009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="credential-provider-failed"></a>

## CREDENTIAL_PROVIDER_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CREDENTIAL_PROVIDER_FAILED Code = 2010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-json"></a>

## INVALID_JSON

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_JSON Code = 3001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-jsonrpc-version"></a>

## INVALID_JSONRPC_VERSION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_JSONRPC_VERSION Code = 3002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-rpc-response"></a>

## INVALID_RPC_RESPONSE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_RPC_RESPONSE Code = 3003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="response-id-mismatch"></a>

## RESPONSE_ID_MISMATCH

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RESPONSE_ID_MISMATCH Code = 3004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="duplicate-json-key"></a>

## DUPLICATE_JSON_KEY

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const DUPLICATE_JSON_KEY Code = 3005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-rpc-error"></a>

## INVALID_RPC_ERROR

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_RPC_ERROR Code = 3006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="missing-batch-response"></a>

## MISSING_BATCH_RESPONSE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const MISSING_BATCH_RESPONSE Code = 3007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="duplicate-response-id"></a>

## DUPLICATE_RESPONSE_ID

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const DUPLICATE_RESPONSE_ID Code = 3008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="unexpected-response-id"></a>

## UNEXPECTED_RESPONSE_ID

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const UNEXPECTED_RESPONSE_ID Code = 3009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="core-rpc-error"></a>

## CORE_RPC_ERROR

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CORE_RPC_ERROR Code = 3010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-batch-response"></a>

## INVALID_BATCH_RESPONSE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_BATCH_RESPONSE Code = 3011
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-rpc-request"></a>

## INVALID_RPC_REQUEST

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_RPC_REQUEST Code = 3012
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-parameter"></a>

## INVALID_PARAMETER

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_PARAMETER Code = 4001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="missing-parameter"></a>

## MISSING_PARAMETER

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const MISSING_PARAMETER Code = 4002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="unexpected-parameter"></a>

## UNEXPECTED_PARAMETER

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const UNEXPECTED_PARAMETER Code = 4003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-parameter-type"></a>

## INVALID_PARAMETER_TYPE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_PARAMETER_TYPE Code = 4004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-response-field"></a>

## INVALID_RESPONSE_FIELD

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_RESPONSE_FIELD Code = 4005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="missing-response-field"></a>

## MISSING_RESPONSE_FIELD

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const MISSING_RESPONSE_FIELD Code = 4006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-amount"></a>

## INVALID_AMOUNT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_AMOUNT Code = 4007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="amount-out-of-range"></a>

## AMOUNT_OUT_OF_RANGE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const AMOUNT_OUT_OF_RANGE Code = 4008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="precision-loss"></a>

## PRECISION_LOSS

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const PRECISION_LOSS Code = 4009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="arithmetic-overflow"></a>

## ARITHMETIC_OVERFLOW

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const ARITHMETIC_OVERFLOW Code = 4010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-fee-rate"></a>

## INVALID_FEE_RATE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_FEE_RATE Code = 4011
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-address"></a>

## INVALID_ADDRESS

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_ADDRESS Code = 4012
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-hash"></a>

## INVALID_HASH

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_HASH Code = 4013
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-transaction"></a>

## INVALID_TRANSACTION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_TRANSACTION Code = 4014
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-psbt"></a>

## INVALID_PSBT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_PSBT Code = 4015
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-block-height"></a>

## INVALID_BLOCK_HEIGHT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_BLOCK_HEIGHT Code = 4016
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-wallet-name"></a>

## INVALID_WALLET_NAME

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_WALLET_NAME Code = 4017
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-encoding"></a>

## INVALID_ENCODING

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_ENCODING Code = 4018
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-outpoint"></a>

## INVALID_OUTPOINT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_OUTPOINT Code = 4019
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-configuration"></a>

## INVALID_CONFIGURATION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_CONFIGURATION Code = 4020
```

[Source](../../../sdk/go/errors/registry.go)

<a id="network-mismatch"></a>

## NETWORK_MISMATCH

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const NETWORK_MISMATCH Code = 5001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="genesis-mismatch"></a>

## GENESIS_MISMATCH

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const GENESIS_MISMATCH Code = 5002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="unsupported-core-version"></a>

## UNSUPPORTED_CORE_VERSION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const UNSUPPORTED_CORE_VERSION Code = 5003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="capability-unavailable"></a>

## CAPABILITY_UNAVAILABLE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CAPABILITY_UNAVAILABLE Code = 5004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="unsupported-rpc-method"></a>

## UNSUPPORTED_RPC_METHOD

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const UNSUPPORTED_RPC_METHOD Code = 5005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="unsupported-schema-version"></a>

## UNSUPPORTED_SCHEMA_VERSION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const UNSUPPORTED_SCHEMA_VERSION Code = 5006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="native-abi-mismatch"></a>

## NATIVE_ABI_MISMATCH

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const NATIVE_ABI_MISMATCH Code = 5007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="feature-not-active"></a>

## FEATURE_NOT_ACTIVE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const FEATURE_NOT_ACTIVE Code = 5008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="unqualified-compatibility"></a>

## UNQUALIFIED_COMPATIBILITY

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const UNQUALIFIED_COMPATIBILITY Code = 5009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="network-configuration-mismatch"></a>

## NETWORK_CONFIGURATION_MISMATCH

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const NETWORK_CONFIGURATION_MISMATCH Code = 5010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="wallet-required"></a>

## WALLET_REQUIRED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const WALLET_REQUIRED Code = 6001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="wallet-not-found"></a>

## WALLET_NOT_FOUND

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const WALLET_NOT_FOUND Code = 6002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="wallet-not-loaded"></a>

## WALLET_NOT_LOADED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const WALLET_NOT_LOADED Code = 6003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="wallet-locked"></a>

## WALLET_LOCKED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const WALLET_LOCKED Code = 6004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="wallet-not-synchronized"></a>

## WALLET_NOT_SYNCHRONIZED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const WALLET_NOT_SYNCHRONIZED Code = 6005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="recovery-incomplete"></a>

## RECOVERY_INCOMPLETE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RECOVERY_INCOMPLETE Code = 6006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="accounting-incomplete"></a>

## ACCOUNTING_INCOMPLETE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const ACCOUNTING_INCOMPLETE Code = 6007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-recovery-record"></a>

## INVALID_RECOVERY_RECORD

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_RECOVERY_RECORD Code = 6008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="recovery-authentication-failed"></a>

## RECOVERY_AUTHENTICATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RECOVERY_AUTHENTICATION_FAILED Code = 6009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="recovery-network-mismatch"></a>

## RECOVERY_NETWORK_MISMATCH

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RECOVERY_NETWORK_MISMATCH Code = 6010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="recovery-record-conflict"></a>

## RECOVERY_RECORD_CONFLICT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RECOVERY_RECORD_CONFLICT Code = 6011
```

[Source](../../../sdk/go/errors/registry.go)

<a id="recovery-range-exceeded"></a>

## RECOVERY_RANGE_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RECOVERY_RANGE_EXCEEDED Code = 6012
```

[Source](../../../sdk/go/errors/registry.go)

<a id="issuance-reconciliation-required"></a>

## ISSUANCE_RECONCILIATION_REQUIRED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const ISSUANCE_RECONCILIATION_REQUIRED Code = 6013
```

[Source](../../../sdk/go/errors/registry.go)

<a id="wallet-capability-unavailable"></a>

## WALLET_CAPABILITY_UNAVAILABLE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const WALLET_CAPABILITY_UNAVAILABLE Code = 6014
```

[Source](../../../sdk/go/errors/registry.go)

<a id="backup-failed"></a>

## BACKUP_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const BACKUP_FAILED Code = 6015
```

[Source](../../../sdk/go/errors/registry.go)

<a id="recovery-history-unavailable"></a>

## RECOVERY_HISTORY_UNAVAILABLE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RECOVERY_HISTORY_UNAVAILABLE Code = 6016
```

[Source](../../../sdk/go/errors/registry.go)

<a id="native-library-unavailable"></a>

## NATIVE_LIBRARY_UNAVAILABLE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const NATIVE_LIBRARY_UNAVAILABLE Code = 7001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="secure-randomness-unavailable"></a>

## SECURE_RANDOMNESS_UNAVAILABLE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const SECURE_RANDOMNESS_UNAVAILABLE Code = 7002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="key-generation-failed"></a>

## KEY_GENERATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const KEY_GENERATION_FAILED Code = 7003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="key-derivation-failed"></a>

## KEY_DERIVATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const KEY_DERIVATION_FAILED Code = 7004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-public-key"></a>

## INVALID_PUBLIC_KEY

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_PUBLIC_KEY Code = 7005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-private-key"></a>

## INVALID_PRIVATE_KEY

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_PRIVATE_KEY Code = 7006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-signature"></a>

## INVALID_SIGNATURE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_SIGNATURE Code = 7007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="signing-failed"></a>

## SIGNING_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const SIGNING_FAILED Code = 7008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="signature-verification-failed"></a>

## SIGNATURE_VERIFICATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const SIGNATURE_VERIFICATION_FAILED Code = 7009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="key-commitment-mismatch"></a>

## KEY_COMMITMENT_MISMATCH

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const KEY_COMMITMENT_MISMATCH Code = 7010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="authorization-digest-failed"></a>

## AUTHORIZATION_DIGEST_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const AUTHORIZATION_DIGEST_FAILED Code = 7011
```

[Source](../../../sdk/go/errors/registry.go)

<a id="unsupported-witness-version"></a>

## UNSUPPORTED_WITNESS_VERSION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const UNSUPPORTED_WITNESS_VERSION Code = 7012
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-group-manifest"></a>

## INVALID_GROUP_MANIFEST

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_GROUP_MANIFEST Code = 7013
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-group-reference"></a>

## INVALID_GROUP_REFERENCE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_GROUP_REFERENCE Code = 7014
```

[Source](../../../sdk/go/errors/registry.go)

<a id="incomplete-authorization"></a>

## INCOMPLETE_AUTHORIZATION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INCOMPLETE_AUTHORIZATION Code = 7015
```

[Source](../../../sdk/go/errors/registry.go)

<a id="cryptographic-operation-failed"></a>

## CRYPTOGRAPHIC_OPERATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CRYPTOGRAPHIC_OPERATION_FAILED Code = 7016
```

[Source](../../../sdk/go/errors/registry.go)

<a id="ambiguous-broadcast"></a>

## AMBIGUOUS_BROADCAST

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const AMBIGUOUS_BROADCAST Code = 8001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="fee-limit-exceeded"></a>

## FEE_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const FEE_LIMIT_EXCEEDED Code = 8002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="insufficient-funds"></a>

## INSUFFICIENT_FUNDS

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INSUFFICIENT_FUNDS Code = 8003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="missing-prevout"></a>

## MISSING_PREVOUT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const MISSING_PREVOUT Code = 8004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="duplicate-input"></a>

## DUPLICATE_INPUT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const DUPLICATE_INPUT Code = 8005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="invalid-transaction-balance"></a>

## INVALID_TRANSACTION_BALANCE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INVALID_TRANSACTION_BALANCE Code = 8006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="spending-limit-exceeded"></a>

## SPENDING_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const SPENDING_LIMIT_EXCEEDED Code = 8007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="reconciliation-required"></a>

## RECONCILIATION_REQUIRED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RECONCILIATION_REQUIRED Code = 8008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="duplicate-operation"></a>

## DUPLICATE_OPERATION

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const DUPLICATE_OPERATION Code = 8009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="chain-not-synchronized"></a>

## CHAIN_NOT_SYNCHRONIZED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CHAIN_NOT_SYNCHRONIZED Code = 8010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="financial-readiness-failed"></a>

## FINANCIAL_READINESS_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const FINANCIAL_READINESS_FAILED Code = 8011
```

[Source](../../../sdk/go/errors/registry.go)

<a id="transaction-not-fully-signed"></a>

## TRANSACTION_NOT_FULLY_SIGNED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const TRANSACTION_NOT_FULLY_SIGNED Code = 8012
```

[Source](../../../sdk/go/errors/registry.go)

<a id="transaction-policy-rejected"></a>

## TRANSACTION_POLICY_REJECTED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const TRANSACTION_POLICY_REJECTED Code = 8013
```

[Source](../../../sdk/go/errors/registry.go)

<a id="operation-journal-failed"></a>

## OPERATION_JOURNAL_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const OPERATION_JOURNAL_FAILED Code = 8014
```

[Source](../../../sdk/go/errors/registry.go)

<a id="confirmation-requirement-not-met"></a>

## CONFIRMATION_REQUIREMENT_NOT_MET

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const CONFIRMATION_REQUIREMENT_NOT_MET Code = 8015
```

[Source](../../../sdk/go/errors/registry.go)

<a id="reorganization-detected"></a>

## REORGANIZATION_DETECTED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const REORGANIZATION_DETECTED Code = 8016
```

[Source](../../../sdk/go/errors/registry.go)

<a id="ambiguous-payment"></a>

## AMBIGUOUS_PAYMENT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const AMBIGUOUS_PAYMENT Code = 8017
```

[Source](../../../sdk/go/errors/registry.go)

<a id="operation-id-conflict"></a>

## OPERATION_ID_CONFLICT

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const OPERATION_ID_CONFLICT Code = 8018
```

[Source](../../../sdk/go/errors/registry.go)

<a id="request-size-limit-exceeded"></a>

## REQUEST_SIZE_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const REQUEST_SIZE_LIMIT_EXCEEDED Code = 9001
```

[Source](../../../sdk/go/errors/registry.go)

<a id="response-size-limit-exceeded"></a>

## RESPONSE_SIZE_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RESPONSE_SIZE_LIMIT_EXCEEDED Code = 9002
```

[Source](../../../sdk/go/errors/registry.go)

<a id="json-depth-limit-exceeded"></a>

## JSON_DEPTH_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const JSON_DEPTH_LIMIT_EXCEEDED Code = 9003
```

[Source](../../../sdk/go/errors/registry.go)

<a id="numeric-token-limit-exceeded"></a>

## NUMERIC_TOKEN_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const NUMERIC_TOKEN_LIMIT_EXCEEDED Code = 9004
```

[Source](../../../sdk/go/errors/registry.go)

<a id="batch-limit-exceeded"></a>

## BATCH_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const BATCH_LIMIT_EXCEEDED Code = 9005
```

[Source](../../../sdk/go/errors/registry.go)

<a id="queue-limit-exceeded"></a>

## QUEUE_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const QUEUE_LIMIT_EXCEEDED Code = 9006
```

[Source](../../../sdk/go/errors/registry.go)

<a id="memory-allocation-failed"></a>

## MEMORY_ALLOCATION_FAILED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const MEMORY_ALLOCATION_FAILED Code = 9007
```

[Source](../../../sdk/go/errors/registry.go)

<a id="resource-limit-exceeded"></a>

## RESOURCE_LIMIT_EXCEEDED

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const RESOURCE_LIMIT_EXCEEDED Code = 9008
```

[Source](../../../sdk/go/errors/registry.go)

<a id="internal-error"></a>

## INTERNAL_ERROR

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const INTERNAL_ERROR Code = 9009
```

[Source](../../../sdk/go/errors/registry.go)

<a id="unimplemented-feature"></a>

## UNIMPLEMENTED_FEATURE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const UNIMPLEMENTED_FEATURE Code = 9010
```

[Source](../../../sdk/go/errors/registry.go)

<a id="storage-error"></a>

## STORAGE_ERROR

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const STORAGE_ERROR Code = 9011
```

[Source](../../../sdk/go/errors/registry.go)

<a id="dependency-unavailable"></a>

## DEPENDENCY_UNAVAILABLE

Stable registry identifiers. Codes also act as errors.Is targets.

```go
const DEPENDENCY_UNAVAILABLE Code = 9012
```

[Source](../../../sdk/go/errors/registry.go)

<a id="registrysha256"></a>

## RegistrySHA256

```go
const RegistrySHA256 = "5ad02a422bfa48d67464811437653cae270c0abc0cabd7ab6c34c6881c0a8983"
```

[Source](../../../sdk/go/errors/registry.go)
