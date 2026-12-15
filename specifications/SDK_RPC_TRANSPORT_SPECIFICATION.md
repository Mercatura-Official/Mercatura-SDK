# Mercatura SDK RPC Transport Specification

Specification version: 1.0
SDK development version: 1.0.0-dev
Core reference: v1.0.4
Core commit: a2e485bfa85c621a9dbace3e6a587544ac3fafdd
Status: Approved design; implementation pending

## 1. Purpose

This specification defines the common RPC transport architecture,
authentication, connection management, protocol validation,
resource protection and financial safety requirements for all
Mercatura SDK language implementations.

The authoritative runtime defaults are defined in
RPC_TRANSPORT_DEFAULTS.json.

Network constants are defined in PROTOCOL_CONSTANTS.json.

Monetary representation follows SDK_MONETARY_SPECIFICATION.md.

## 2. Architecture

The RPC transport shall remain independent of the native
cryptographic library.

The architectural layers are:

1. Applications and integrations.
2. Public language SDK interfaces.
3. Typed RPC methods.
4. RPC transport and protocol handling.
5. Mercatura Core.

RPC-only applications shall not require native cryptographic
components.

The initial Python RPC implementation shall use the standard
library wherever practical.

The transport interface shall be injectable for testing.

Multiple independent client instances shall be supported.

## 3. Connection configuration

Network selection shall be explicit.

The default host is 127.0.0.1.

Default RPC ports are obtained from PROTOCOL_CONSTANTS.json.

Custom hosts and ports shall be supported.

The SDK shall not automatically discover public RPC servers,
install nodes, switch networks or select alternative nodes.

Local daemon and Qt wallet RPC connections shall be supported.

Remote connections shall comply with the transport security
requirements of this specification.

## 4. Connection lifecycle

The defined connection states are:

- DISCONNECTED
- CONNECTING
- VERIFYING
- READY
- DEGRADED
- CLOSED

DISCONNECTED indicates a configured client without an active
verified connection.

CONNECTING indicates connection establishment and authentication.

VERIFYING indicates network and capability verification.

READY indicates successful RPC communication and verified
network identity.

DEGRADED indicates a communication or availability problem.

CLOSED indicates that client resources have been released.

READY does not imply blockchain synchronization, wallet
accounting completeness, recovery completion or financial
readiness.

Financial readiness shall be evaluated separately.

## 5. Network identity

Before entering READY, the client shall verify:

- Expected RPC chain identifier.
- Expected genesis block hash.
- Required RPC capabilities.
- Applicable Core version compatibility.
- Explicit custom-network configuration where necessary.

Network identity shall be reverified following reconnection
before normal operations resume.

Ports and address prefixes alone shall not establish network
identity.

Genesis verification protects against accidental network
mismatch but does not prove that a remote node is honest.

## 6. JSON-RPC protocol

JSON-RPC 2.0 is the default supported protocol.

Requests shall use HTTP POST and UTF-8 JSON.

Positional and named parameters shall be supported.

Every ordinary request shall contain:

- jsonrpc with value 2.0.
- A unique string request identifier.
- A method name.
- Parameters represented as an array or object.

Legacy JSON-RPC and notifications are deferred.

WebSocket RPC is outside the initial implementation scope.

## 7. Request identifiers

Request identifiers shall be generated automatically.

Identifiers shall be unique among outstanding requests.

Identifier generation shall be concurrency-safe.

Identifiers shall not contain credentials or sensitive data.

Timestamp-only identifier generation is insufficient.

Responses shall be correlated using exact identifier equality.

Request identifiers are not financial idempotency keys.

Reusing an identifier does not prevent repeated Core execution.

## 8. Response validation

The SDK shall validate JSON syntax, protocol version, response
identifier and response structure.

Successful responses shall contain a result field and no
error field.

Error responses shall contain an error field and no result
field.

A legitimate null result shall remain distinguishable from
a missing result field.

Error objects shall contain an integer code and string message.

Optional Core error data shall be preserved where supplied,
subject to credential and secret redaction.

Duplicate JSON keys shall be rejected.

Unexpected, missing or mismatched response identifiers shall
be rejected.

HTTP success does not imply RPC success.

## 9. Numeric representation

JSON numeric values shall be decoded without precision loss.

Monetary values shall follow the approved monetary specification.

NaN, Infinity and nonstandard numeric representations shall
be rejected.

Binary floating-point conversion shall not be used for
monetary amounts or exact protocol integers.

Method-specific schemas shall determine numeric ranges,
signedness and monetary interpretation.

## 10. Error separation

The SDK shall distinguish:

- Transport errors.
- HTTP errors.
- Protocol errors.
- Core RPC errors.
- SDK validation errors.

Core RPC error codes shall be preserved.

HTTP authentication failures shall remain distinguishable
from Core application errors.

Diagnostic information shall be sanitized before exposure.

The final public error taxonomy shall be defined in SDK2.6.

## 11. Authentication

HTTP Basic authentication shall be supported.

Supported credential sources include:

- Core cookie files.
- Explicit RPC usernames and passwords.
- Credentials corresponding to Core rpcauth configuration.
- Environment variables.
- Application-provided credential providers.

Cookie authentication is preferred for local connections.

Authentication is mandatory.

The SDK shall not generate plaintext credential configuration
files or embed credentials in connection URLs.

OS credential-manager integration may be added subsequently.

## 12. Credential security

Credentials, cookie contents and authorization headers shall
never be written to logs.

Exceptions and diagnostics shall redact sensitive information.

Cookie files shall receive appropriate platform-specific
access and file-type validation.

Cookie rotation following Core restarts shall be supported.

Credentials shall not be automatically forwarded to another
host or endpoint.

A definitive authentication rejection may permit credential
refresh.

Credential refresh shall not authorize replay of an
ambiguously executed state-changing operation.

## 13. Wallet endpoint routing

Node-level RPC uses the root endpoint.

Wallet-specific RPC uses:

/wallet/<encoded-wallet-name>

Wallet names shall be encoded as individual UTF-8 URL path
components.

Wallet selection shall be explicit and immutable within a
wallet-scoped interface.

Wallet interfaces may share their parent node transport.

The SDK shall not silently select another wallet, create a
wallet, load a wallet or unlock an encrypted wallet.

Routing failures shall not trigger fallback to the default
wallet.

Wallet readiness shall be evaluated separately from node
connectivity.

## 14. Timeout defaults

Initial configurable defaults are:

- Connection establishment: 5 seconds.
- Response inactivity: 30 seconds.
- Ordinary total request deadline: 60 seconds.
- Idle connection lifetime: 60 seconds.
- Connection pool acquisition: 5 seconds.

Long-running operations shall use method-specific deadlines.

The total request deadline shall include retry delays.

Timeout and cancellation do not establish that Core stopped
executing a request.

Timeout values remain subject to implementation benchmarking.

## 15. Connection management

Persistent HTTP connections shall be reused where supported.

The transport shall provide bounded connection pools, stale
connection detection and deterministic resource cleanup.

Concurrent request handling shall be safe.

Reconnection shall not automatically replay state-changing
operations.

Network identity shall be verified before normal operations
resume following reconnection.

## 16. Retry classification

Automatic retries are permitted only for explicitly classified
read-only methods and eligible transient transport failures.

Examples include read-only blockchain queries, read-only
wallet queries and fee estimation.

Automatic retries shall be disabled for:

- Address generation.
- Wallet creation or modification.
- Transaction signing.
- Transaction broadcasting.
- Payments and withdrawals.
- Unknown raw RPC methods.

Malformed responses, invalid parameters, ordinary Core RPC
errors and general authentication failures shall not trigger
automatic retries.

Definitive cookie rejection handling is a separate mechanism.

## 17. Retry defaults

The initial read-only retry defaults are:

- Maximum retries: 2.
- Initial delay: 500 milliseconds.
- Backoff multiplier: 2.
- Maximum delay: 5000 milliseconds.
- Randomized jitter: enabled.

All attempts and delays shall remain within the original
request deadline.

These defaults are configurable and require benchmarking.

## 18. Ambiguous execution

A timeout, interrupted response or connection failure after
possible request submission may leave execution ambiguous.

The SDK shall distinguish definitive failures from ambiguous
execution outcomes.

Ambiguous financial operations shall require reconciliation.

The SDK shall not automatically create replacement payments
or replay ambiguously executed financial mutations.

Reconciliation may use transaction identifiers, wallet
records, blockchain information and application journals.

Absence from the current mempool does not prove that an
operation was never executed.

## 19. Financial idempotency

Exchange and merchant integrations shall support persistent
application-level operation identifiers.

JSON-RPC request identifiers shall not be used as financial
idempotency guarantees.

For independently constructed transactions, the signed
transaction and transaction identifier shall be recorded
before broadcast.

Any authorized resubmission shall distinguish rebroadcasting
the same signed transaction from constructing a new payment.

Persistent journals containing sensitive transaction data
shall receive appropriate access protection.

## 20. Batch requests

Native JSON-RPC batch requests shall be supported.

Batch responses shall be correlated by request identifier
rather than response position.

Results shall be returned in original application request
order.

Individual Core RPC failures shall remain identifiable.

Missing, duplicate and unexpected identifiers shall be
detected.

Batches are not atomic transactions.

Execution order shall not be assumed.

Dependent operations shall execute sequentially.

State-changing methods shall be excluded from ordinary
batches by default.

Ambiguous batch failures shall not cause automatic mutation
replay.

## 21. Concurrency defaults

Initial configurable defaults are:

- Maximum requests per batch: 100.
- Maximum concurrent HTTP requests per client: 4.
- Maximum queued requests per client: 256.
- Maximum persistent connections per client: 4.

Resource exhaustion shall produce explicit errors rather
than unbounded allocation or queue growth.

These defaults are engineering starting points, not
demonstrated throughput limits.

## 22. Language concurrency architecture

Python shall provide a synchronous interface first.

An asynchronous Python interface may be added subsequently.

TypeScript shall provide a Promise-based asynchronous
interface.

Go shall provide a context-aware concurrent interface.

The native cryptographic library shall remain independent
of RPC transport.

Protocol and financial safety semantics shall remain
consistent across language implementations.

## 23. Remote transport security

Loopback HTTP connections shall be supported.

Remote HTTPS connections through an appropriately configured
gateway shall be supported.

Externally configured SSH tunnels and encrypted private
VPN connections shall be supported.

Mutual TLS gateway support may be added subsequently.

Unencrypted public Internet RPC shall be prohibited.

Non-loopback plaintext HTTP shall be rejected by default.

Explicit private-tunnel configuration may permit plaintext
HTTP inside an independently established encrypted tunnel.

The SDK shall not claim to verify the security of an external
tunnel merely because the operator configured it.

## 24. TLS requirements

HTTPS shall require certificate-chain and hostname validation.

The minimum supported TLS version shall be TLS 1.2.

TLS 1.3 shall be supported where available.

Explicitly configured private certificate authorities shall
be supported.

Automatic certificate-verification bypass is prohibited.

HTTP redirects shall be disabled by default.

Authentication credentials shall not be forwarded through
unapproved endpoint changes.

## 25. Resource protection

Initial ordinary RPC resource defaults are:

- Maximum request size: 16777216 bytes.
- Maximum response size: 67108864 bytes.
- Maximum JSON nesting depth: 64.
- Maximum numeric token length: 256 characters.
- Maximum requests per batch: 100.

Message processing shall remain bounded.

Size limits shall be enforced during reception and before
unbounded parsing or allocation.

Method-specific limits shall support legitimate larger
blocks, native PQ transactions and MercaWeave PSBTs.

The SDK shall account for scheduled Mercatura block-capacity
growth.

Current block capacity shall not be treated as a permanent
transport limit.

## 26. Typed and raw RPC interfaces

Typed RPC interfaces are preferred for ordinary application
development.

A raw RPC interface shall also be supported.

Raw RPC shall preserve authentication, transport security,
lossless decoding and protocol validation.

Raw RPC shall not bypass connection identity verification.

Unknown raw methods shall not be automatically retried.

Raw RPC shall not be represented as providing the same
method-specific financial safeguards as typed interfaces.

## 27. Testing requirements

Three testing layers are required:

1. Shared permanent reference vectors.
2. Controlled local mock HTTP servers.
3. Isolated Mercatura Core regtest integration.

Permanent vectors shall cover serialization, response
validation, request correlation, monetary precision,
authentication, wallet routing, retries, financial safety,
network identity, resource limits and lifecycle behavior.

Mock servers shall exercise controlled communication failures,
delayed responses and malformed messages.

Actual Core integration shall verify runtime compatibility.

Production wallets and live funds shall not be used.

## 28. Cross-language compatibility

All language implementations shall consume the same
authoritative transport defaults and permanent vectors.

Differences in language-specific APIs shall not change
protocol behavior or financial safety guarantees.

Applicable cross-language regression tests are mandatory
before release qualification.

## 29. Release compatibility

Every applicable Core and SDK release shall follow
CORE_SDK_RELEASE_POLICY.md.

Changes affecting RPC methods, authentication, transport
behavior, wallet routing, network identity or monetary
representation shall receive compatibility review.

The compatibility matrix shall distinguish specification
approval from implemented and tested behavior.

## 30. Qualification limitations

This document establishes the approved transport design.

It does not certify a production RPC implementation.

The numerical defaults have not yet been benchmarked.

Executable transport behavior, TLS integration, cookie-file
security, connection lifecycle, actual Core compatibility
and cross-language behavior remain subject to qualification.

Production transport implementation begins in SDK3.

The specification shall not be interpreted as authorization
to expose Mercatura Core RPC publicly or to use unqualified
SDK implementations with live funds.
