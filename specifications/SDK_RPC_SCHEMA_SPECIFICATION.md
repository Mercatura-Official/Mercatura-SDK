# Mercatura SDK RPC Schema and Error Specification

Specification version: 1.0
Schema version: 1
SDK release target: 1.0.0
Core reference version: 1.0.4
Core reference commit: a2e485bfa85c621a9dbace3e6a587544ac3fafdd

Status: Approved architecture; implementation qualification pending.

## 1. Purpose

This specification establishes the language-independent RPC method,
parameter, response, compatibility, and error contracts for the
Mercatura SDK.

Python, TypeScript, and Go implementations shall preserve equivalent
observable semantics.

Language-specific conveniences shall not weaken financial safety,
validation, compatibility, or security requirements.

## 2. Authoritative references

The authoritative baseline consists of:

- CORE_REFERENCE_COMMIT
- CORE_RPC_CATALOGUE.json
- CORE_RPC_RUNTIME_CATALOGUE.json
- CORE_RPC_DOCUMENTATION.json
- PROTOCOL_CONSTANTS.json
- RPC_TRANSPORT_DEFAULTS.json
- SDK_MONETARY_SPECIFICATION.md
- SDK_RPC_TRANSPORT_SPECIFICATION.md
- CORE_SDK_RELEASE_POLICY.md

Mercatura Core remains authoritative for consensus, chain state,
wallet state, transaction policy, and RPC execution behavior.

SDK metadata shall not override Core consensus or invent unsupported
RPC functionality.

## 3. RPC catalogue coverage

The pinned Core source audit identified:

- 180 registered RPC methods.
- 160 public RPC methods.
- 20 hidden RPC methods.
- 159 public methods available in the audited runtime build.

The missing public runtime method is getzmqnotifications because
the audited Core build has ZMQ disabled.

The SDK shall eventually expose typed interfaces for every public
RPC method applicable to the connected Core build.

Hidden methods shall not receive ordinary public typed wrappers.

Raw RPC access remains available under the transport specification.

Raw RPC access does not bypass transport security, resource limits,
network identity verification, or conservative execution handling.

## 4. Shared schema standard

RPC method and structured error metadata shall use JSON Schema
Draft 2020-12.

The authoritative schema documents are:

- schemas/rpc-method.schema.json
- schemas/rpc-error.schema.json

The initial schema version is 1.

Schema versions are independent of SDK and Core release versions.

Unsupported schema versions shall fail explicitly.

Schema metadata shall reject unknown top-level metadata fields.

RPC response objects may tolerate unknown additional fields where
the applicable result schema permits them.

## 5. Method definition requirements

Every typed RPC method definition shall identify:

- RPC method name.
- Functional category.
- Human-readable description.
- Public or hidden visibility.
- Wallet routing requirements.
- Execution classification.
- Ordered parameter definitions.
- Result definition.
- Core compatibility requirements.
- Required optional capabilities.
- Applicable SDK and Core errors where known.

Method definitions may additionally identify:

- Sensitive parameters.
- Sensitive results.
- Long-running operations.
- Deprecated functionality.
- Manually maintained wrapper requirements.

Method names shall match the authoritative Core catalogue.

A schema definition does not establish that a method has been
implemented or qualified.

## 6. Parameter definitions

Each parameter definition shall include:

- Canonical parameter name.
- Zero-based positional index.
- Required or optional status.
- Nullability.
- Value schema.

Optional metadata includes semantic type, description, default,
sensitivity, and accepted aliases.

Parameter positions shall be unique and contiguous.

Canonical names shall be unique within a method.

Aliases shall not conflict with canonical names or other aliases.

Parameter defaults shall be validated against their applicable
value schemas.

Aliases shall only be accepted when supported by the applicable
Core RPC contract.

The SDK shall not invent aliases for undocumented Core parameters.

## 7. Parameter omission and nullability

Omitted parameters and explicitly supplied null values are distinct.

An omitted optional parameter may permit Core to apply its default.

An explicit null shall only be transmitted when supported by the
applicable method contract.

Language bindings shall provide a representation of omission that
does not silently become null.

Positional gaps shall not be filled with null unless the applicable
Core RPC method explicitly permits that representation.

Named parameters should be used where they avoid positional ambiguity.

The SDK shall not materialize documented defaults automatically
unless required by an explicitly defined wrapper contract.

## 8. Parameter validation

Typed wrappers shall validate parameters before transmission.

Validation includes:

- Required parameter presence.
- Unknown parameter rejection.
- Positional and named argument consistency.
- Exact value types.
- Numeric bounds.
- String and collection limits.
- Enumerations.
- Nested object requirements.
- Nullability.
- Semantic type requirements.
- Method-specific cross-field constraints.

Boolean values shall not be accepted as integers.

Financial values shall follow SDK_MONETARY_SPECIFICATION.md.

Local validation shall not claim to establish chain-state validity,
wallet-state validity, consensus validity, or transaction acceptance.

## 9. Response validation

Typed wrappers shall validate the RPC response envelope before
validating method-specific result data.

Required result fields shall be present and correctly typed.

Null results shall only be accepted where permitted.

Additional result fields may be retained or ignored according to
the applicable result schema.

Unknown fields shall never establish authorization, financial
readiness, compatibility, or successful transaction execution.

Missing required fields shall produce explicit validation errors.

Malformed monetary values shall not be rounded or silently coerced.

Response validation failures after a potentially executed mutation
shall preserve the uncertainty of the execution outcome.

A malformed response does not establish that Core performed no
state changes.

## 10. Shared semantic types

The initial shared semantic type catalogue consists of:

- Amount
- SignedAmount
- FeeRate
- BlockHash
- TxId
- WTxId
- BlockHeight
- OutPoint
- Address
- ScriptPubKey
- RawTransaction
- PSBT
- Network
- WalletName
- Timestamp
- ConfirmationCount

Semantic validation supplements structural JSON Schema validation.

Language bindings shall preserve semantic distinctions even when
multiple types use identical underlying representations.

## 11. Monetary semantic types

Amount, SignedAmount, and FeeRate shall follow the approved monetary
specification without modification.

Floating-point monetary arithmetic is prohibited.

RPC numeric tokens shall be decoded without precision loss.

Canonical shared financial representations shall use exact decimal
strings or integer base-unit strings as specified.

A method-specific RPC encoding shall not redefine the shared
monetary representation.

## 12. Blockchain identifiers

BlockHash, TxId, and WTxId shall represent exactly 32 bytes.

Canonical textual representation shall use 64 lowercase hexadecimal
characters in Core display order.

Uppercase hexadecimal input may be normalized when explicitly accepted.

Display-order identifiers shall not be confused with internal
serialized byte order.

TxId and WTxId shall remain distinct semantic types.

OutPoint shall contain a TxId and an unsigned 32-bit output index.

Coinbase-specific null outpoints shall not be treated as ordinary
spendable transaction inputs.

## 13. Heights and confirmation counts

Ordinary BlockHeight values shall be nonnegative integers.

Method-specific sentinel values shall be represented explicitly
rather than accepted as ordinary block heights.

ConfirmationCount shall support the signed confirmation semantics
required by the applicable Core RPC response.

Negative confirmations shall not be interpreted as confirmed funds.

A confirmation count alone does not establish finality or financial
readiness.

## 14. Address and encoding types

Address validation shall use the explicitly selected network.

Standard PQ and MercaWeave shall remain distinct address types.

A matching human-readable prefix alone does not establish complete
network identity or address validity.

ScriptPubKey and RawTransaction shall preserve exact serialized bytes.

Hexadecimal representations shall reject odd lengths and invalid
characters.

PSBT representations shall follow the applicable Core encoding and
native authorization requirements.

Structural encoding validation does not establish spendability.

## 15. Wallet and network types

Network shall identify mainnet, testnet, signet, or regtest.

Custom network configurations shall require explicit configuration
and identity verification.

WalletName shall represent an explicit wallet selection.

Wallet names shall not be interpreted as filesystem paths by the SDK.

Wallet endpoint encoding shall follow the RPC transport specification.

The SDK shall not silently select, create, load, unlock, or substitute
a wallet.

## 16. Timestamp semantics

Timestamp values shall represent Unix timestamps in seconds unless
a method-specific schema explicitly defines another representation.

Milliseconds and seconds shall not be silently interchanged.

Timestamps shall not be treated as authoritative evidence of
transaction finality or blockchain synchronization.

## 17. Wallet routing classifications

The supported wallet scopes are:

- node
- wallet_required
- wallet_optional

Node methods use the node endpoint.

Wallet-required methods require explicit wallet selection.

Wallet-optional methods shall follow the audited Core contract.

The SDK shall not silently fall back from a wallet endpoint to the
node endpoint or another wallet.

## 18. Execution classifications

The supported execution classes are:

- read_only
- mutation
- financial
- broadcast
- unknown

Classification shall reflect actual behavior, not method naming.

Unknown methods shall default to unknown execution classification.

Unknown operations shall not receive automatic retries.

Address issuance, wallet changes, signing operations, imports,
exports with filesystem side effects, and payment operations shall
not be classified as read-only merely because they return data.

Execution classifications shall be audited against Core behavior.

## 19. Unified error model

The common conceptual error hierarchy is:

MercaturaError
- TransportError
- HTTPError
- ProtocolError
- CoreRPCError
- ValidationError
- SecurityError
- FinancialSafetyError
- CompatibilityError

Language bindings may implement additional specialized error types.

Wallet, recovery, cryptography, resource, and internal errors shall
remain distinguishable through stable categories and identifiers.

Python may use exceptions.

TypeScript may use typed Error subclasses.

Go may use structured errors and errors.Is or errors.As semantics.

Equivalent error information shall remain accessible across languages.

## 20. Stable numerical identifiers

The authoritative SDK error registry is SDK_ERROR_CODES.json.

Reserved categories are:

- 1000-1999: transport.
- 2000-2999: HTTP and authentication.
- 3000-3999: protocol.
- 4000-4999: validation.
- 5000-5999: compatibility.
- 6000-6999: wallet and recovery.
- 7000-7999: cryptography.
- 8000-8999: financial safety.
- 9000-9999: resource and internal.

The initial registry contains 124 assigned identifiers.

Every assigned numerical code and symbolic name shall be unique.

Published identifiers shall not be reassigned to unrelated errors.

Retired numerical identifiers shall not be reused.

Additional identifiers may be allocated through audited registry changes.

Error messages are descriptive text, not machine identifiers.

## 21. Core RPC error preservation

Core RPC error codes shall be preserved separately from SDK codes.

CORE_RPC_ERROR is the generic SDK representation of a valid Core
RPC error when no more specific mapping applies.

More specific SDK mappings may be used where their meaning is
established by the method and execution context.

The original Core RPC code shall remain available.

Core error messages shall be treated as untrusted diagnostic data.

Error-message text shall not be the sole basis for financial decisions.

Unknown Core error codes shall remain representable.

Unknown errors shall not automatically become retryable.

## 22. Structured error metadata

Structured errors shall follow schemas/rpc-error.schema.json.

Required fields include:

- schema_version
- sdk_code
- name
- category
- message
- retryable
- execution_state
- reconciliation_required

Optional context includes:

- method
- request_id
- operation_id
- core_rpc_code
- core_rpc_message
- http_status
- network
- txid

The code, name, and category shall match the authoritative registry.

Structural schema validation alone does not establish registry parity.

Cross-field semantic validation is mandatory.

## 23. Diagnostic sanitization

Ordinary diagnostics shall never expose:

- Authentication credentials.
- Authorization headers.
- RPC cookie contents.
- Wallet passwords.
- Private keys.
- Master seeds.
- Child seeds.
- Recovery secrets.
- Sensitive request parameters.
- Sensitive response contents.

Remote error messages shall not be copied into ordinary diagnostics
without an approved sanitization policy.

When safe sanitization cannot be established, omit the remote
message and retain the numerical Core error code.

Sensitive fields shall be identified through schema metadata and
additional method-specific rules.

Unknown data shall not be assumed safe to log.

## 24. Execution outcome states

The supported execution states are:

NOT_SUBMITTED:
The request was definitively not transmitted.

REJECTED:
Definitive rejection before execution has been established.

COMPLETED:
A valid successful RPC response has been received.

RPC_ERROR:
A valid Core RPC error response has been received.

AMBIGUOUS:
The execution outcome cannot be established.

RPC_ERROR does not automatically establish absence of side effects.

COMPLETED does not establish confirmation, finality, or successful
downstream financial reconciliation.

## 25. Retry and reconciliation

Retry eligibility shall depend on the operation classification,
execution state, failure cause, and remaining retry budget.

A numerical error code alone shall never authorize retry.

Financial operations with uncertain execution shall require
reconciliation.

A reconciliation-required error shall not be retryable.

Ambiguous financial operations shall not be automatically replayed.

A request identifier is not a financial idempotency identifier.

Application operation identifiers and durable journals shall follow
the approved financial execution architecture.

## 26. Compatibility requirements

Every typed method definition shall identify its reference Core
version, reference commit, required capabilities, and qualification.

Supported qualification states are:

- NOT_TESTED
- IN_PROGRESS
- QUALIFIED
- QUALIFIED_WITH_RESTRICTIONS
- INCOMPATIBLE

Optional capability detection shall not substitute for version
compatibility or network identity verification.

Unsupported functionality shall fail explicitly.

The SDK shall not silently replace unsupported operations with
different financial operations.

## 27. Wrapper generation

Machine-readable schemas shall support deterministic generation of:

- Typed method signatures.
- Parameter definitions.
- Routine validation logic.
- Response mappings.
- Method documentation.
- Basic reference tests.

Generated artifacts shall identify their source schema revision.

Generated artifacts shall be reproducible.

Generated code shall not contain independently invented protocol
constants or financial policies.

Generation shall not automatically classify unknown operations as
read-only.

## 28. Manually maintained interfaces

Security-sensitive or financially complex methods may require
manually maintained wrappers.

These include:

- Payment execution.
- Transaction funding and signing.
- Transaction broadcasting.
- Wallet recovery.
- Native cryptographic operations.
- MercaWeave authorization.
- Exchange reconciliation.
- Merchant payment verification.

Manual wrappers shall use the same shared schemas, error registry,
monetary rules, and transport safety requirements.

Generated and manual interfaces shall not expose conflicting behavior.

## 29. Forward compatibility

Unknown optional RPC response fields may be tolerated where permitted.

Unknown required capabilities shall fail explicitly.

Unknown execution classifications shall fail closed.

Unknown error identifiers shall not become retryable automatically.

New public Core RPC methods shall enter the SDK through an audited
catalogue update.

Schema changes shall be reviewed for backward compatibility.

Breaking public contract changes require explicit versioning review.

## 30. Testing requirements

Permanent shared reference vectors shall cover:

- Valid and invalid method metadata.
- Parameter presence and omission.
- Explicit null handling.
- Parameter name and position uniqueness.
- Response field validation.
- Semantic type validation.
- Monetary precision.
- Error registry consistency.
- Error-code uniqueness.
- Core error preservation.
- Financial execution states.
- Retry restrictions.
- Compatibility qualification.
- Diagnostic sanitization requirements.
- Unknown-field behavior.

Reference vectors shall be shared across supported languages.

Production qualification requires actual implementation tests.

Structural reference checks do not establish full JSON Schema
conformance or runtime security.

## 31. Release compatibility

Every Core and SDK release shall follow CORE_SDK_RELEASE_POLICY.md.

The joint compatibility audit shall review changes affecting:

- RPC method availability.
- Parameter contracts.
- Result contracts.
- Error semantics.
- Execution classifications.
- Financial readiness.
- Optional capabilities.
- Generated language bindings.

The compatibility matrix shall identify tested versions and
qualification restrictions.

Unimplemented or untested functionality shall not be represented
as qualified.

## 32. Implementation boundaries

SDK2 establishes architecture and permanent reference contracts.

SDK3 shall implement the Python RPC client, typed method catalogue,
schema validation, response mapping, and executable error handling.

Later language implementations shall reuse the shared contracts.

Native cryptography, independent wallets, MercaWeave, exchange,
and merchant functionality shall follow their dedicated specifications.

This specification does not establish production readiness.

## 33. Acceptance criteria

SDK2.6 is complete when:

- Shared RPC method and error schemas exist.
- The permanent error registry exists.
- The formal specification exists.
- Permanent reference vectors exist.
- The reference validator passes.
- Existing protocol, monetary, and transport regressions pass.
- The pinned Core reference remains unchanged.
- The staged whitespace audit passes.
- The coherent SDK2.6 commit is pushed to the self-hosted repository.

Production implementation and security qualification remain
separate acceptance milestones.
