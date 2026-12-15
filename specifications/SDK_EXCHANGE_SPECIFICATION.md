# Mercatura SDK Exchange Integration Specification

Specification version: 1.0
Schema version: 1
SDK release target: 1.0.0
Core reference version: 1.0.4
Core reference commit: a2e485bfa85c621a9dbace3e6a587544ac3fafdd

Status: Approved architecture; implementation qualification pending.

## 1. Purpose

Provide a standardized integration architecture for exchanges,
custodial platforms, payment processors, and institutional
Mercatura services.

The SDK shall reduce integration complexity without weakening
financial safety, native post-quantum authorization, or
recovery requirements.

## 2. Authoritative references

- SDK_ARCHITECTURE.md
- SDK_PROTOCOL_SPECIFICATION.md
- SDK_MONETARY_SPECIFICATION.md
- SDK_RPC_TRANSPORT_SPECIFICATION.md
- SDK_RPC_SCHEMA_SPECIFICATION.md
- SDK_BLOCKCHAIN_SPECIFICATION.md
- SDK_ERROR_CODES.json
- CORE_RPC_CATALOGUE.json
- CORE_RPC_DOCUMENTATION.json
- CORE_SDK_RELEASE_POLICY.md

Mercatura Core remains authoritative for consensus, blockchain
state, wallet state, and transaction acceptance.

## 3. Integration architecture

The exchange module shall build upon the shared RPC, blockchain,
monetary, transaction, wallet, and error interfaces.

Initial exchange integration shall be RPC-backed.

Independent native signing shall be introduced through the
subsequent native cryptography and wallet implementation phases.

Exchange applications shall not need to implement Mercatura
cryptographic algorithms independently.

## 4. Wallet separation

Support the following logical wallet roles:

- Deposit wallet.
- Hot withdrawal wallet.
- Cold custody wallet.
- Monitoring-only wallet where supported.

Separate wallets are supported but not mandatory.

A single-wallet deployment may be used with appropriate
operational controls.

Wallet selection shall be explicit.

No operation shall silently fall back to another wallet.

## 5. Cold custody

Cold custody may operate independently of the online exchange
application and connected Mercatura Core node.

The exchange SDK shall not require possession of cold-wallet
private keys.

Offline signing and PSBT workflows shall follow the applicable
native authorization specifications.

Cold custody shall not be represented as operationally safe
without verified backup and recovery procedures.

## 6. Deposit address types

Supported native deposit address types are:

- Standard PQ.
- MercaWeave.

Standard PQ is the initial default.

MercaWeave requires explicit enablement and applicable wallet,
recovery, and address issuance readiness.

Classical ownership addresses shall not be offered as ordinary
Mercatura deposit destinations.

## 7. Deposit address assignment

Deposit address assignment shall preserve:

- Network genesis identity.
- Wallet identity.
- Customer or deposit assignment identifier.
- Address.
- Authorization type.
- Issuance identifier.
- Issuance timestamp where available.

An issued address shall not be silently reassigned to another
customer.

Address assignments shall be durably recorded before an address
is returned for customer use.

An interrupted issuance operation shall be reconciled before
another address is issued for the same assignment.

## 8. Address recovery

Address issuance shall respect the applicable Standard PQ or
MercaWeave recovery requirements.

MercaWeave issuance shall preserve authenticated group records,
required backups, issuance ranges, and reconciliation evidence.

An apparently successful address generation RPC response does
not independently establish recovery-safe issuance.

## 9. Deposit identity

A deposit is identified by:

network genesis hash + TxId + output index

The output index is an unsigned 32-bit integer.

A deposit identity shall remain stable across repeated observations
and changes in confirmation status.

Different outputs within the same transaction are distinct
deposit identities.

A WTxId shall not replace the TxId in deposit identity.

## 10. Deposit detection

Deposit detection shall use applicable wallet observations and
blockchain reconciliation.

Each recognized output shall preserve its exact amount, assigned
destination, transaction identity, and available chain context.

A deposit may first be observed while unconfirmed or after it
has already been confirmed.

Historical scans and live observations shall share the same
deposit identity and deduplication rules.

## 11. Deposit deduplication

Repeated observations shall not create duplicate deposit records
or duplicate customer credits.

Deposit uniqueness shall be enforced durably.

Conflicting immutable information for an existing deposit
identity shall require reconciliation.

Observation updates shall not silently change the original
customer assignment or deposit amount.

## 12. Deposit confirmation policy

The default deposit confirmation requirement is six blocks.

Zero-confirmation crediting is disabled by default.

Exchanges may configure higher confirmation requirements and
amount-dependent confirmation policies.

Confirmation requirements shall be evaluated against current
active-chain observations.

The default is an operational starting value, not a guarantee
of sufficient security for every exchange or deposit.

## 13. Coinbase deposits

Coinbase outputs shall remain subject to applicable consensus
maturity requirements.

The initial maturity requirement is 100 blocks.

An immature coinbase output shall not be represented as
available withdrawal liquidity.

Coinbase maturity and exchange deposit confirmation requirements
are distinct conditions.

## 14. Deposit lifecycle

The deposit lifecycle includes:

- DETECTED
- PENDING_CONFIRMATIONS
- CONFIRMATION_REQUIREMENT_MET
- CREDIT_ELIGIBLE
- CREDITED
- REORGANIZED
- CONFLICTED
- HELD
- RECONCILIATION_REQUIRED

Lifecycle observations may change following a reorganization.

The exchange ledger remains authoritative for customer credits.

## 15. Credit eligibility

Credit eligibility requires:

- Verified network identity.
- Recognized deposit assignment.
- Valid exact deposit amount.
- Required confirmations.
- Active-chain membership.
- Applicable coinbase maturity.
- Applicable accounting and recovery readiness.
- No unresolved deposit conflict.
- No applicable operational hold.

Credit eligibility is not proof that a customer has been credited.

The SDK shall not independently modify the exchange ledger.

## 16. Customer credit idempotency

Customer credit requests shall use a stable deposit identity.

The exchange shall apply durable uniqueness constraints or an
equivalent idempotent ledger operation.

A crash between credit submission and acknowledgment shall
require ledger reconciliation.

The SDK shall not claim exactly-once crediting across independent
systems without an established transactional or idempotent
integration contract.

## 17. Withdrawal requests

A withdrawal request shall preserve:

- Application operation identifier.
- Network identity.
- Source wallet identity.
- Destination address.
- Exact recipient amount.
- Applicable fee policy.
- Exchange authorization status.
- Applicable spending limits.

Withdrawal construction shall not begin until the applicable
request validation and authorization requirements are satisfied.

## 18. Withdrawal idempotency

An operation identifier shall identify one immutable withdrawal
request within its defined application namespace.

Repeated submission of identical immutable details shall refer
to the existing operation.

Reuse of an operation identifier with different immutable
details shall fail with OPERATION_ID_CONFLICT.

An existing ambiguous operation shall not be converted into
a new payment request.

## 19. Withdrawal batching

Preserve Core multi-output transaction functionality.

Support multiple independent withdrawals within one transaction.

Standard PQ and MercaWeave destinations may coexist within a
batch where supported by the applicable Core implementation.

Every withdrawal shall retain an independent ledger identity.

The final transaction output mapping shall be durably recorded.

Repeated destination addresses shall not cause individual
withdrawal obligations to be silently merged or lost.

## 20. Batch constraints

Batch construction shall respect:

- Applicable transaction weight limits.
- Applicable verification-cost limits.
- Applicable relay and wallet policy.
- Available inputs.
- Exact monetary limits.
- Authorized transaction fees.
- Exchange operational limits.

The SDK shall not assume a universal maximum recipient count.

Batch capacity shall be evaluated using the applicable transaction
structure and authorization type.

## 21. Withdrawal lifecycle

The withdrawal lifecycle includes:

- REQUESTED
- APPROVED
- QUEUED
- FUNDED
- SIGNED
- SUBMISSION_PENDING
- BROADCAST_SUBMITTED
- MEMPOOL_OBSERVED
- CONFIRMED
- COMPLETED
- AMBIGUOUS
- FAILED
- CANCELLED
- RECONCILIATION_REQUIRED

The lifecycle is not strictly irreversible.

Previously confirmed withdrawals may require reconciliation
following a chain reorganization.

## 22. Withdrawal cancellation

Cancellation shall only be represented as successful when the
applicable operation is established to be safely cancellable.

An already submitted transaction cannot be reversed by changing
its application state.

Signed transactions and uncertain submissions require additional
reconciliation before cancellation or input release.

## 23. Fee policies

Supported customer fee policies include:

- EXCHANGE_PAYS
- CUSTOMER_PAYS_NETWORK_FEE
- FIXED_CUSTOMER_CHARGE

Supported batch network-fee allocation methods include:

- EQUAL
- PROPORTIONAL

The actual blockchain transaction fee shall remain distinct
from any customer withdrawal charge.

The requested recipient amount shall not be silently reduced
by fee allocation.

## 24. Deterministic fee allocation

All allocation arithmetic shall use integer base units.

For equal allocation, every eligible withdrawal receives weight 1.

For proportional allocation, each eligible withdrawal receives
a weight equal to its positive recipient amount in base units.

For each withdrawal:

allocated fee = floor(total fee * weight / total weight)

Remaining base units shall be assigned by descending fractional
remainder.

Equal fractional remainders shall be resolved by ascending
canonical ASCII operation identifier.

The final allocated fees shall sum exactly to the transaction fee.

Intermediate arithmetic shall use sufficiently wide integers.

## 25. Hot wallet monitoring

Support configurable minimum and maximum hot-wallet balance
thresholds.

Monitoring shall distinguish confirmed, unconfirmed, immature,
locked, reserved, and uncertain funds.

A reported wallet balance shall not independently establish
available withdrawal liquidity.

Threshold observations shall not automatically authorize
financial transfers.

## 26. Deposit sweeping

Deposit sweeping shall be supported as an explicitly configured
and authorized workflow.

Automatic sweeping is disabled by default.

Sweeping shall respect input reservations, fee limits, wallet
readiness, destination verification, and operation journaling.

Internal transfers shall not be credited as external customer
deposits.

## 27. Cold storage transfers

Cold-storage transfers shall require explicit configuration
and applicable financial authorization.

Automatic cold-storage transfers are disabled by default.

Destination identity and recovery readiness shall be verified
before transfer.

## 28. Hot wallet replenishment

Hot-wallet replenishment shall support approved online and
offline custody workflows.

Automatic replenishment is disabled by default.

A low-balance observation shall not independently authorize
spending from cold custody.

## 29. Accounting boundaries

The SDK shall preserve exact blockchain and wallet amounts.

Customer liabilities and exchange ledger balances remain under
the exchange's control.

Wallet assets shall not be assumed to equal customer liabilities.

Overlapping classifications such as locked and reserved funds
shall not be blindly added or subtracted as disjoint categories.

## 30. Reconciliation

Reconciliation shall compare applicable:

- Blockchain observations.
- Wallet observations.
- Deposit records.
- Withdrawal records.
- Batch records.
- Network fees.
- Internal transfers.
- Outstanding reservations.
- Exchange ledger acknowledgments.

Unresolved discrepancies shall be explicitly reported.

The SDK shall not silently repair financial records by inventing
transactions, amounts, or customer credits.

## 31. Operation journal

Provide a storage-independent durable journal interface.

The journal shall preserve immutable operation details, deposit
identities, batch membership, signed transactions, submission
outcomes, state transitions, and reconciliation evidence.

Sensitive journal contents shall be protected from unauthorized
access and ordinary diagnostic logging.

## 32. Persistence requirements

Production journal implementations shall support:

- Atomic persistence.
- Durable uniqueness constraints.
- Concurrency control.
- Crash recovery.
- Versioned state transitions.
- Reconciliation of interrupted operations.

A SQLite reference adapter may be provided.

Production exchanges may supply their own database adapter.

Storage implementation shall not weaken the journal contract.

## 33. Submission boundary

Before transaction submission, persist:

- Applicable operation identifiers.
- Final batch membership.
- Signed transaction bytes.
- Locally established transaction identifiers.
- Final recipient output mapping.
- Authorized fees.
- Submission-pending state.

Submission shall not proceed if required durable persistence fails.

A database transaction and an external RPC submission shall not
be assumed to form one atomic transaction.

## 34. Ambiguous execution

Timeouts, connection loss, malformed responses, and interrupted
submission acknowledgment may leave the outcome unknown.

An ambiguous outcome shall require reconciliation.

No automatic replacement payment shall be created.

Mempool absence does not establish nonexecution.

Identical signed-transaction rebroadcast is distinct from
creating a new transaction and remains subject to explicit
policy and reconciliation requirements.

## 35. Deposit reorganizations

A previously credited deposit may lose active-chain confirmation.

The SDK shall report the invalidated observation and emit an
explicit reconciliation event.

The exchange determines the applicable customer-account action.

The SDK shall not automatically reverse customer credits.

## 36. Withdrawal reorganizations

A previously confirmed withdrawal may become unconfirmed,
conflicted, or uncertain.

The original withdrawal identity and signed transaction shall
remain available for reconciliation.

A reorganization shall not automatically authorize a second
payment.

## 37. Operational readiness

Applicable financial operations require:

- Verified network identity.
- Qualified Core compatibility.
- Blockchain synchronization.
- Wallet synchronization.
- Complete wallet accounting.
- Standard PQ recovery readiness.
- Applicable MercaWeave recovery readiness.
- Address issuance reconciliation.
- Available durable journal.
- Exchange authorization.

Unknown required conditions shall fail closed.

Read-only diagnostics may remain available where safe.

## 38. Concurrent workers

Multiple workers shall coordinate using durable operation claims.

State transitions shall use atomic compare-and-update semantics
or an equivalent transactional mechanism.

Input reservations shall be coordinated across workers.

An expired worker claim does not establish that a previous
submission failed.

## 39. Crash recovery

Interrupted operations shall be recovered from durable records.

A restarted worker shall inspect existing operation state,
signed transaction identity, submission evidence, and applicable
reservations before continuing.

Uncertain operations shall enter reconciliation rather than
automatic payment reconstruction.

## 40. Security boundaries

The SDK shall not expose an internet-facing wallet RPC service.

Use restricted credentials, protected transport, explicit wallet
selection, application authorization, spending limits, and
sanitized audit logging.

Exchange business authorization and native transaction
authorization remain separate.

Private keys, recovery seeds, wallet credentials, and sensitive
journal contents shall not appear in ordinary logs.

## 41. Testing

Permanent reference vectors shall cover:

- Deposit identity.
- Deposit deduplication.
- Address assignment.
- Confirmation policy.
- Credit eligibility.
- Reorganization observations.
- Withdrawal idempotency.
- Batch membership.
- Exact fee allocation.
- Wallet balance thresholds.
- Operational readiness.
- Submission prerequisites.
- Ambiguous outcomes.
- Worker claims.
- Journal transitions.
- Crash recovery decisions.

Production qualification requires isolated regtest integration,
concurrency tests, interruption tests, and recovery exercises.

## 42. Acceptance criteria

SDK2.8 requires:

- Formal exchange specification.
- Machine-readable interface defaults.
- Deposit interchange schema.
- Withdrawal interchange schema.
- Permanent reference vectors.
- Executable reference validator.
- Existing regression checks.
- Unchanged Core reference.
- Clean staged whitespace audit.
- Commit and push to the self-hosted repository.

This specification does not establish production readiness.
