# Mercatura SDK4 — Approved Master Implementation Work Order

## 1. Authorization and objective

The project owner has approved the complete SDK4 architecture, all eighteen numbered subphases and their associated design requirements.

You are authorized to implement SDK4.1 through SDK4.18 autonomously, subject to the security, financial safety, compatibility, testing and stopping requirements in this work order.

SDK4 shall deliver a comprehensive, reusable, Core-backed exchange integration framework built upon the completed SDK3 Python SDK.

The primary objectives are:

- Minimize the engineering effort required for exchanges to integrate Mercatura.
- Provide reliable deposit monitoring and withdrawal processing.
- Provide exact financial accounting and durable reconciliation.
- Prevent duplicate deposits, duplicate withdrawals and unauthorized financial operations.
- Make MercaWeave adoption straightforward and economically attractive.
- Provide reusable components for future payment processor, merchant, custodial and mining pool integrations.
- Preserve independent operation without mandatory Mercatura-hosted services.

Do not begin SDK5.

## 2. Starting baseline

SDK3.1–SDK3.16 are complete and accepted within their approved implementation and qualification scope.

SDK3 completion commit:

e3f942e6174fec9a3d54f209ec517f6b0a3ac431

Reported SDK3 completion evidence:

- 88 implementation tests passed against source and isolated installed wheel.
- 4,000 generated property cases.
- Eight integration/example scripts.
- 95.80% measured line coverage.
- All 3,840 historical specification checks passed.
- All 110 historical baseline hashes verified.
- 332 master requirements mapped.
- 34 historical major requirements mapped.
- 30 deferred requirements mapped.
- 139-file versioned snapshot validated.
- Exact qualified 32-file wheel.
- Zero mandatory third-party Python runtime dependencies.
- Both HIGH findings resolved.
- MEDIUM build finding remains mitigated under restricted-build conditions.
- Core source and pinned binaries unchanged.

SDK3 weighted completion: 100%.

Overall SDK weighted completion: 25%.

SDK4 represents 8% of overall SDK development effort.

Treat the actual repository and persistent completion evidence as authoritative. Investigate any unexpected discrepancy rather than silently replacing historical evidence.

## 3. Repository and development environment

SDK repository:

~/projects/Mercatura-SDK

Authoritative origin:

https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK

Active SDK branch: main.

Pinned Core repository:

~/projects/mercatura

Pinned Core version: 1.0.4.

Pinned Core branch: v1.0.4.

Pinned Core commit:

a2e485bfa85c621a9dbace3e6a587544ac3fafdd

Pinned Core binaries are located under:

~/projects/mercatura/build-v1.0.4-release/bin

SDK development version remains 1.0.0-dev.

Stable target remains 1.0.0.

Preserve Python 3.10+ compatibility.

The self-hosted Git repository remains authoritative. Public GitHub mirrors are a separately managed activity.

Do not push to GitHub, create mirrors, publish releases or create release tags during this work order.

Do not modify pinned Core source or binaries.

Do not interfere with unrelated Core nodes, wallets, processes, blockchain data or user files.

## 4. Initial audit and execution preparation

Before implementation:

1. Verify SDK repository status and synchronization.
2. Verify non-interactive authentication to the existing origin.
3. Read the SDK3 completion report and maintained requirements registers.
4. Read the SDK2 exchange specification and applicable transaction, wallet, event, monetary, security and dependency specifications.
5. Review existing SDK3 implementation interfaces and qualification evidence.
6. Verify pinned Core identity and integrity.
7. Verify historical baseline integrity.
8. Establish the SDK4 requirements traceability register.
9. Establish a persistent SDK4 execution checkpoint.
10. Record the approved SDK4 subphases, weights and acceptance criteria.

Avoid repeated broad repository scans.

Do not regenerate frozen SDK2 historical manifests to accommodate current implementation changes.

Maintain separate current implementation qualification evidence.

## 5. Mandatory SDK4 policy defaults

The following defaults are approved:

- Ordinary exchange deposit settlement: 24 confirmations.
- Expected time for 24 confirmations: approximately 60 minutes at the 150-second target block interval, assuming prompt inclusion.
- Higher-value deposit thresholds: configurable and nondecreasing with amount.
- Zero-confirmation settlement: disabled.
- Deposit address reassignment across customers: prohibited.
- Standard PQ: fully supported.
- MercaWeave: prominently recommended for eligible high-volume workflows.
- Explicit withdrawal authorization: mandatory.
- Withdrawal batching: supported and explicitly enabled.
- Automatic financial mutation retries: prohibited.
- Automatic deposit sweeping: disabled.
- Automatic hot-wallet replenishment: disabled.
- Automatic cold-wallet transfers: disabled.
- Default network fee payer: exchange.
- Proportional fee allocation: deterministic largest-remainder method.
- Default durable storage: SQLite.
- Mandatory third-party Python runtime dependencies: zero.
- Mandatory blockchain monitoring foundation: RPC polling.
- ZMQ: optional and capability-dependent.
- Unresolved financial reconciliation: affected operations suspended.
- Silent merging of repeated destination outputs: prohibited.

The 24-confirmation default explicitly supersedes the earlier six-confirmation exchange settlement default.

Apply this change consistently to current exchange implementation defaults, current specifications, configuration examples, tests, integration guides and exchange listing documentation.

Preserve historical SDK2 artifacts unchanged. Record the approved policy supersession separately.

Do not interpret the exchange settlement threshold as a consensus rule or as a guarantee of irreversible finality.

## 6. SDK4.1 — Exchange architecture and foundation

Weight: 3%.

Implement:

A. Build directly upon qualified SDK3 interfaces.

B. Preserve Core-backed exchange architecture without independent native cryptography.

C. Establish the dedicated mercatura.exchange module.

D. Maintain zero mandatory third-party Python runtime dependencies.

E. Support multiple independent exchange instances, wallets and Core nodes.

F. Require explicit network identity and Core compatibility verification.

G. Implement SQLite as the default durable storage backend with replaceable storage interfaces.

H. Separate exchange integration records from external customer and trading ledgers.

I. Provide synchronous interfaces and suitable asynchronous monitoring capabilities.

J. Disable automated financial operations by default.

K. Preserve SDK3 security protections and historical qualification evidence.

L. Establish persistent operation identifiers and auditable operation lifecycles.

Define storage schemas, migration behavior, uniqueness constraints, transaction boundaries and lifecycle ownership.

Qualify database initialization, reopening, isolation, migration failure handling and independent exchange instances.

Do not introduce speculative infrastructure or unnecessary abstractions.

## 7. SDK4.2 — Exchange wallet management

Weight: 5%.

Implement:

A. Dedicated deposit, hot, cold and monitoring wallet roles.

B. Explicit combination of wallet roles for simpler deployments.

C. Explicit wallet creation, loading and selection.

D. Standard PQ and MercaWeave capability support.

E. Wallet synchronization and recovery-readiness verification.

F. Separate confirmed, unconfirmed, immature, locked and available balances.

G. Multiple wallets per operational role.

H. Encrypted Core wallet support and explicit unlocking policies.

I. No automatic unauthorized wallet unlocking.

J. Wallet and network substitution prevention.

K. Wallet backup verification and recovery monitoring.

L. Wallet health and operational readiness reporting.

Do not infer ownership or spending readiness solely from wallet connectivity.

Require qualified wallet identity, synchronization, accounting and recovery evidence before financial operations.

Do not invent unsupported Core capabilities.

## 8. SDK4.3 — Deposit address allocation

Weight: 5%.

Implement:

A. Dedicated deposit address allocation for individual customer accounts.

B. Standard PQ and MercaWeave deposit addresses.

C. Prominent MercaWeave recommendations for suitable high-volume deployments.

D. Explicit address-generation policy selection.

E. Durable customer-to-address association before returning the address.

F. Permanent prohibition against reassignment to another customer.

G. Permanent deposit addresses and optional address rotation.

H. Controlled address preallocation.

I. Wallet, network and address-type identity records.

J. MercaWeave group information through qualified Core interfaces.

K. Required recovery records before MercaWeave address distribution.

L. Recoverable allocation following interruption or database failure.

M. Customer privacy and minimal identifying information exposure.

Address allocation must be idempotent for the same authorized operation.

If Core generates an address but local persistence fails, do not distribute that address until reconciliation establishes its association and recovery readiness.

Never reuse an uncertain address allocation for another customer.

## 9. SDK4.4 — Deposit detection and monitoring

Weight: 7%.

Implement:

A. Incoming transaction detection for allocated deposit addresses.

B. Deposit identity based on network genesis, transaction ID and output index.

C. Multiple deposits within one transaction.

D. Repeated payments to the same deposit address.

E. Standard PQ and MercaWeave deposit recognition.

F. Separate unconfirmed and confirmed transaction monitoring.

G. SDK3 durable events and polling integration.

H. Historical deposit recovery following downtime.

I. Duplicate deposit recognition and credit-request prevention.

J. Conflicted, replaced and reorganized transaction tracking.

K. Distinction between unknown transaction status and confirmed absence.

L. Bounded historical scanning and checkpointed recovery.

M. Detection of incomplete accounting caused by pruning, synchronization or recovery problems.

N. Fail-closed behavior when reliable deposit accounting cannot be established.

Persist deposit recognition before delivering external accounting events.

Use durable uniqueness constraints rather than relying only on in-memory duplicate suppression.

## 10. SDK4.5 — Confirmation and settlement policy

Weight: 5%.

Implement:

A. Default ordinary deposit settlement threshold of 24 confirmations.

B. Configurable exchange confirmation thresholds.

C. Higher confirmation requirements for larger deposits.

D. Nondecreasing amount-dependent confirmation thresholds.

E. Zero-confirmation settlement disabled by default.

F. Separation of payment detection from credit eligibility.

G. Separation of credit eligibility from external customer-ledger crediting.

H. Active-chain membership and confirmation-loss tracking.

I. Configurable minimum deposit amounts.

J. Exact accounting for below-minimum deposits.

K. Preservation of pinned Core's qualified 100/101 coinbase maturity distinction.

L. No representation of Proof-of-Work confirmations as absolute finality.

M. Settlement suspension when chain or wallet accounting is unreliable.

Test ordinary deposits at 23, 24 and 25 confirmations.

Test amount-dependent thresholds, confirmation losses and reorganization across settlement boundaries.

Do not apply the ordinary 24-confirmation threshold as a substitute for coinbase maturity.

## 11. SDK4.6 — Exchange accounting and reconciliation

Weight: 7%.

Implement:

A. Exact integer MCA base-unit accounting.

B. Durable deposit and withdrawal operation records.

C. Idempotent external customer-ledger integration interfaces.

D. Duplicate deposit credit-request prevention.

E. Duplicate withdrawal execution prevention.

F. Transaction IDs, output indexes, amounts and operation identifiers.

G. Separate network fees and customer charges.

H. Pending, settled, reversed and reconciliation-required states.

I. Reconciliation against Core wallet balances and transaction history.

J. Detection of missing, inconsistent and unexpected transactions.

K. Exportable reconciliation reports.

L. Atomic local database updates.

M. Explicit non-atomic boundaries between SDK storage, Core RPC and external databases.

N. Durable event delivery and acknowledgements.

O. No automatic concealment of discrepancies through balance adjustments.

Use at-least-once event delivery with durable event identifiers and idempotent consumer contracts.

Do not claim exactly-once external accounting or distributed atomicity.

Do not implement a complete exchange trading ledger.

## 12. SDK4.7 — Withdrawal authorization and lifecycle

Weight: 7%.

Implement:

A. Unique durable withdrawal operation identifiers.

B. Explicit withdrawal authorization.

C. Destination, network, amount and fee-limit validation.

D. Standard PQ and MercaWeave destination support.

E. Immutable approved withdrawal details.

F. Configurable per-transaction and aggregate withdrawal limits.

G. External approval and multi-person authorization policy interfaces.

H. Durable fund and input reservations.

I. Concurrent worker exclusion and duplicate-execution prevention.

J. Separate construction, funding, signing, validation and broadcasting.

K. Durable signed transaction identity and output mapping before submission.

L. Prohibition against automatic recreation or replacement following ambiguous submission.

M. Cancellation only when non-submission is safely established.

N. Post-broadcast confirmation and reorganization tracking.

O. Controlled manual reconciliation procedures.

An operation identifier reused with different immutable details must be rejected.

Use durable compare-and-update operation claims and reservation constraints.

An expired claim, timeout or disconnected RPC session is not proof that a transaction was never submitted.

Never permit a generic retry mechanism to bypass financial mutation safeguards.

## 13. SDK4.8 — Ordered transaction construction

Weight: 6%.

Resolve the outstanding SDK3 repeated-destination limitation.

The pinned Core RPC ParseOutputs restriction rejects repeated decoded destinations. This is not a destination-uniqueness consensus rule.

Implement:

A. Reusable ordered unsigned raw transaction construction.

B. Preservation of individual caller-specified outputs.

C. Repeated destinations with identical and different amounts.

D. Absolute prohibition against silent output merging.

E. Existing Core funding interfaces where qualified.

F. Recipient output-order verification following funding.

G. Change output identification and validation.

H. Exact withdrawal-to-output-index associations.

I. Core raw transaction signing.

J. Core PSBT conversion, processing and finalization.

K. Standard PQ and MercaWeave combinations.

L. Final transaction verification against approved original requests.

M. Preservation of SDK3 fee, resource and authorization safeguards.

N. No Core modifications without separate owner approval.

O. Verified closure of the repeated-destination backlog item.

The preferred candidate workflow is:

1. Construct an ordered unsigned transaction.
2. Fund it using fundrawtransaction.
3. Verify recipient outputs, change, input selection and exact fees.
4. Use qualified Core raw signing or converttopsbt and Core PSBT processing.
5. Verify the final signed transaction.
6. Persist durable submission evidence.
7. Broadcast only following explicit authorization.

Qualify repeated outputs at runtime against pinned Core.

Do not use joinpsbts as an order-preserving construction mechanism.

Do not rely on an unqualified standalone transaction utility.

Test identical outputs, different amounts, multiple repeated destinations, mixed address types, change insertion and exact output-index mapping.

Keep the reusable transaction primitive outside unnecessarily exchange-specific abstractions.

## 14. SDK4.9 — Batched withdrawals

Weight: 7%.

Implement:

A. Multiple authorized withdrawals in a single transaction.

B. Configurable batching intervals.

C. Configurable maximum batch sizes.

D. Transaction size, verification-cost and standardness limits.

E. Preservation of every customer's withdrawal amount and destination.

F. Separate repeated-destination outputs.

G. Durable withdrawal-to-output mappings.

H. Mixed Standard PQ and MercaWeave recipient addresses.

I. Economically beneficial eligible MercaWeave input grouping.

J. Deterministic batch splitting before submission where necessary.

K. No automatic splitting or rebuilding following ambiguous submission.

L. Individual withdrawal lifecycle tracking within a batch.

M. Configurable urgency and scheduling policies.

N. Final fee, change and recipient verification.

O. Duplicate-withdrawal prevention following batch failure.

Batch membership and approved details must remain auditable.

Do not silently deduct fees from recipient amounts unless explicitly authorized under the selected fee policy.

If a proposed batch cannot satisfy all authorization and financial limits, reject or replan it before submission.

## 15. SDK4.10 — Fee management and allocation

Weight: 5%.

Implement:

A. Exact integer fee calculations using SDK3 monetary primitives.

B. Core fee estimation and applicable relay policy.

C. No witness discount.

D. Applicable verification-cost accounting.

E. Configurable absolute fee and fee-rate limits.

F. Exchange-paid network fees as default.

G. Customer-paid network fees.

H. Fixed customer withdrawal charges.

I. Equal and proportional network-fee allocation.

J. Deterministic largest-remainder allocation.

K. Exact allocated fee totals.

L. Separate actual network fees and exchange service charges.

M. Separate estimated and final fees.

N. MercaWeave fee-saving estimates and measured results.

O. Rejection of transactions exceeding approved financial limits.

For proportional allocation, use exact integer arithmetic.

Allocate floor shares first, then distribute remaining base units by descending fractional remainder, with deterministic ascending operation-identifier tie-breaking.

Preserve approved customer payout semantics.

Revalidate fees after funding, after signing and immediately before broadcast.

Do not use floating-point monetary calculations.

## 16. SDK4.11 — MercaWeave optimization

Weight: 8%.

MercaWeave is a fundamental Mercatura scaling technology and a first-class SDK4 requirement.

Implement:

A. First-class MercaWeave exchange integration.

B. MercaWeave deposit address allocation.

C. Recovery-readiness verification before address distribution.

D. Qualified authorization-group information.

E. Group-aware input selection where Core interfaces permit it.

F. Economically beneficial grouping rather than unconditional MercaWeave preference.

G. Mixed Standard PQ and MercaWeave spending inputs.

H. Group-aware deposit consolidation.

I. Group-aware withdrawal batching.

J. Estimated and actual authorization group counts.

K. Estimated and actual signature counts.

L. Serialized transaction size, verification cost and network-fee measurements.

M. Standard PQ versus MercaWeave comparison reports.

N. Realistic exchange workload benchmarks.

O. Preservation of backup and recovery requirements.

P. No bypass of recovery safeguards for compression.

Q. Explicit documentation of grouping limitations and uneconomical cases.

R. Core remains the cryptographic authority.

Use the pinned MercaWeave specification and qualified Core behavior as the technical authority.

Do not assume that arbitrary MercaWeave inputs belong to the same authorization group.

Do not assume that paying a MercaWeave destination compresses the current transaction's spending authorization.

Distinguish authorization witness savings, total transaction-size savings, verification-cost savings and actual fee savings.

Use measured final transactions for actual savings reports.

Where Core does not expose sufficient group information, document the capability limitation and avoid fabricated grouping predictions.

Do not implement independent native MercaWeave cryptography during SDK4.

## 17. SDK4.12 — Deposit consolidation and sweeping

Weight: 5%.

Implement:

A. Identification of eligible deposit UTXOs.

B. Consolidation into explicitly authorized exchange wallets.

C. Group-aware MercaWeave consolidation.

D. Configurable UTXO-count and balance thresholds.

E. Configurable consolidation schedules.

F. Fee-sensitive consolidation planning.

G. Exclusion of immature, locked, reserved and ineligible inputs.

H. Transaction size and verification-cost limits.

I. Prevention of interference with pending withdrawals.

J. Consolidation previews without broadcasting.

K. Separate consolidation fee accounting.

L. Automatic sweeping disabled by default.

M. Explicit authorization and limits before automation is enabled.

Use the common withdrawal and treasury transaction safety primitives rather than creating an alternative unsafe broadcasting path.

Consolidation must not alter customer deposit accounting.

## 18. SDK4.13 — Hot and cold wallet management

Weight: 5%.

Implement:

A. Configurable hot-wallet balance targets.

B. Minimum and maximum operational liquidity thresholds.

C. Replenishment and excess-balance alerts.

D. Explicitly authorized cold-custody transfers.

E. Externally authorized cold-to-hot replenishment.

F. Offline Core-backed PSBT workflows where qualified.

G. Cold private material kept outside online exchange services.

H. Approved destination allowlists for treasury transfers.

I. Separate treasury operation records.

J. Standard PQ and MercaWeave custody workflows.

K. Prevention of accidental cold-fund use for ordinary withdrawals.

L. Automatic cold transfers and replenishment disabled by default.

M. Explicit deferral of independent native custody cryptography to SDK5–SDK7.

Do not claim that a wallet is cold merely because it has been assigned a cold-wallet label.

Distinguish actual offline signing, watch-only monitoring and separately controlled online signing.

Qualify applicable offline Core-backed workflows without exposing private material to the online integration process.

If a required offline capability is unavailable, fail closed and document the exact limitation.

## 19. SDK4.14 — Reorganizations and failure recovery

Weight: 7%.

Implement:

A. SDK3 durable blockchain event integration.

B. Reorganization and confirmation-loss detection.

C. Identification of affected deposits and withdrawals.

D. Reversal of deposit eligibility below policy thresholds.

E. External ledger reconciliation notifications.

F. No assumption that previously credited customer funds can automatically be recovered.

G. Reorganized withdrawal tracking without automatic recreation.

H. Transaction submission reconciliation following connection failures.

I. Process restart and interrupted-operation recovery.

J. Safe recovery of operation claims and reservations.

K. Distinction between expired claims and proof of non-execution.

L. Historical replay and duplicate suppression.

M. Suspension of affected financial operations during unresolved reconciliation.

N. Fail-closed deep-reorganization behavior.

O. Controlled operator recovery procedures.

P. Actual process interruption and durable database recovery tests.

Test interruptions at critical boundaries, including:

- Before and after deposit recognition persistence.
- Before and after external event acknowledgement.
- During withdrawal reservation.
- After funding.
- After signing.
- After durable submission evidence is written.
- During ambiguous RPC submission.
- After successful submission but before local state advancement.

Never infer remote non-execution from a missing local completion record.

Do not automatically recreate withdrawals or issue compensating financial transactions.

## 20. SDK4.15 — Operational monitoring and security

Weight: 5%.

Implement:

A. Core connectivity, identity and synchronization reporting.

B. Wallet synchronization and accounting readiness.

C. Deposit-processing delay monitoring.

D. Withdrawal queue and failure monitoring.

E. Hot-wallet liquidity monitoring.

F. MercaWeave recovery-readiness monitoring.

G. Reconciliation-required status reporting.

H. Structured sanitized operational logs.

I. External monitoring-compatible metrics interfaces.

J. Configurable alerts and emergency withdrawal suspension.

K. Least-privilege integration principles.

L. Protection of RPC credentials, wallet secrets and customer information.

M. Bounded concurrency, queues and resource usage.

N. Explicit shutdown and safe service restart.

O. Regression preservation for SDK3-RPC-001 and SDK3-NET-002.

P. Continued SDK3-BUILD-001 restricted-build controls.

Do not expose secrets through logs, exceptions, diagnostics, metrics, example configuration or test artifacts.

Do not introduce mandatory external monitoring services.

Emergency suspension must prevent new unauthorized financial execution without destroying durable reconciliation evidence.

## 21. SDK4.16 — Exchange integration documentation

Weight: 4%.

Produce:

A. Exchange integration quick-start guide.

B. Mercatura Core installation and configuration guide.

C. Python SDK installation and compatibility guide.

D. Deposit address allocation tutorial.

E. Deposit monitoring and confirmation tutorial.

F. Withdrawal implementation tutorial.

G. Batched withdrawal tutorial.

H. Fee management and allocation guide.

I. Hot and cold wallet operations guide.

J. Reorganization and failure recovery guide.

K. Security and production deployment checklist.

L. Complete working Python integration examples.

M. API reference and structured error documentation.

N. Troubleshooting and common integration mistakes.

O. Mandatory role-specific MercaWeave explanations.

P. Practical MercaWeave scaling and fee comparisons.

Q. MercaWeave backup, recovery and operational safety guide.

R. Documented limitations and supported Core versions.

S. Exchange listing technical information package.

The technical listing package must include verified:

- Project name and ticker.
- Decimal precision.
- Network identity and genesis information.
- Address formats and supported authorization schemes.
- Block timing.
- Default 24-confirmation exchange settlement recommendation.
- Coinbase maturity distinction where relevant.
- RPC interfaces.
- Explorer information.
- Wallet and node operational requirements.
- Core and SDK compatibility information.
- Standard PQ and MercaWeave support.
- Integration and security limitations.

Explain that Mercatura uses post-quantum ownership authorization rather than inherited Bitcoin ECDSA or Schnorr ownership signatures.

Do not invent network parameters, RPC interfaces, hosted services or supported capabilities.

Examples must default to safe isolated development environments.

## 22. Mandatory MercaWeave documentation policy

This is a cross-cutting project-owner requirement.

Every integration guide for every type of Mercatura integrator must contain a role-specific MercaWeave rundown.

This requirement applies throughout SDK4 and all future SDK phases.

Each applicable guide must explain:

- What MercaWeave is.
- Why grouped post-quantum authorization matters.
- Its scaling benefits.
- Reduced signature overhead.
- Potential transaction-fee savings.
- Reduced block-space consumption and congestion pressure.
- Practical SDK usage.
- Authorization-group eligibility.
- Group-aware UTXO management.
- Transaction batching and consolidation.
- Backup and recovery requirements.
- Operational safety and limitations.
- Links to comprehensive MercaWeave documentation.

Tailor the explanation to the specific integration role.

Do not satisfy this requirement by merely adding a generic link or copying an identical paragraph into every guide.

Where grouping is irrelevant to a particular operation, explain that distinction accurately.

MercaWeave adoption should be encouraged through practical economic and scaling benefits, not forced at the expense of operational safety.

## 23. SDK4.17 — Integrated exchange qualification

Weight: 7%.

Perform:

A. Accumulated SDK3 and SDK4 regression testing.

B. Historical specification integrity verification.

C. Complete deposit-to-withdrawal workflows against isolated pinned Core.

D. Standard PQ and MercaWeave interoperability testing.

E. Repeated-destination construction qualification.

F. Large withdrawal batch testing.

G. Concurrent withdrawal worker and duplicate-operation testing.

H. Generated property testing of exact monetary and fee accounting.

I. Deposit and withdrawal reorganization testing.

J. Process crash and ambiguous submission testing.

K. Durable database recovery and historical reconciliation testing.

L. Hot and cold wallet workflow qualification.

M. Wallet backup and recovery qualification.

N. Deposit monitoring, batching and consolidation benchmarks.

O. Realistic MercaWeave scaling measurements.

P. Dependency security, packaging and artifact-content review.

Q. Resolution of all blocking HIGH and CRITICAL findings.

R. Explicit review and disposition of remaining MEDIUM findings.

S. Measured test coverage.

T. Comprehensive exchange qualification report.

Test both source and freshly installed isolated-wheel environments.

Coverage is supporting evidence, not proof of correctness.

Do not count skipped, unavailable or unexecuted tests as passed.

Clearly distinguish actual live Core tests from mocked, simulated or reference-vector tests.

Use isolated temporary Core nodes and synthetic funds only.

Do not perform live mainnet financial operations.

## 24. SDK4.18 — Final audit and completion

Weight: 2%.

Perform:

A. Verification of all eighteen completed subphases.

B. Joint Core and SDK compatibility audit.

C. Compatibility matrix update.

D. Requirements traceability validation.

E. Outstanding and deferred requirements review.

F. Exchange integration documentation audit.

G. Mandatory MercaWeave documentation audit.

H. Security and financial safety evidence review.

I. Source and installed-wheel qualification.

J. Final versioned implementation inventory validation.

K. Consolidated SDK4 completion report.

L. Exchange-specific production-release readiness assessment.

M. Clean authoritative repository synchronization.

N. Stop for project-owner acceptance before SDK5.

Distinguish SDK4 implementation completion from unrestricted production deployment qualification.

Identify any exchange-specific portions of SDK11 and SDK12 that must be brought forward before a production exchange integration release.

Do not publish a stable release.

## 25. Outstanding SDK3 patch register

Preserve all three outstanding matters until verified resolution.

### SDK3-BUILD-001

MEDIUM build-time security finding associated with reported CVE-2026-145817.

Affected pinned builder: setuptools==84.2.1.

Reported issue: Unicode normalization mismatch affecting build_py.exclude_data_files and discovery._Filter, potentially allowing unintended artifact contents.

Preserve:

- Explicit package enumeration.
- include-package-data=false.
- Explicitly approved package data only.
- Exact qualified wheel inventory.
- Rejection of unexpected and duplicate entries.
- Hash-pinned build artifacts.
- Isolated local build scope.
- Artifact-content and provenance verification.

SDK4 will necessarily change the existing 32-file wheel inventory.

Do not blindly preserve the numerical file count. Review and qualify the new exact inventory as approved files are added.

Do not automatically upgrade Setuptools or introduce an unapproved replacement.

If a verified upstream fix becomes available, document the candidate and qualification requirements. Permanent closure requires qualification of both affected matching paths.

Preserve separate source-distribution qualification requirements.

No unrestricted public distribution approval is granted.

### Repeated destination outputs

Resolve through SDK4.8.

Do not close until the complete ordered raw and PSBT workflows pass dedicated runtime qualification.

### Coinbase maturity discrepancy

Pinned Core behavior remains:

- Consensus next-candidate spend eligibility at 100 confirmations.
- Normal wallet selection eligibility at 101 confirmations.

Preserve both concepts.

A separate Core maintenance audit will investigate aligning wallet behavior with consensus.

Do not modify Core during SDK4.

Do not treat this discrepancy as an SDK4 blocker.

Any future Core correction requires the mandatory joint Core and SDK compatibility audit.

## 26. Global financial safety and security invariants

Apply throughout every subphase.

- Exact integer base-unit monetary arithmetic.
- One MCA equals 100 base units.
- No floating-point financial accounting.
- Explicit network identity and compatibility verification.
- Fail closed on unknown or inconsistent security-critical evidence.
- Explicit wallet and operation identity.
- Explicit authorization before financial execution.
- Immutable approved withdrawal details.
- Durable operation identifiers.
- Durable input and fund reservations.
- Separate construction, funding, signing, verification and broadcasting.
- Signed transaction identity and submission evidence persisted before broadcast.
- No blind automatic financial mutation retries.
- No automatic recreation following ambiguous execution.
- No silent output merging.
- No unauthorized fee deduction.
- No fabricated settlement or ownership claims.
- No secret disclosure.
- No automatic wallet unlocking without authorization.
- No bypass of MercaWeave recovery requirements.
- No external exactly-once or distributed atomicity claims.
- No unapproved runtime dependencies.
- No independent cryptographic implementation during SDK4.

Where these invariants conflict with convenience or performance, financial safety and security take precedence.

## 27. Testing environment and resource isolation

Use the existing pinned Core compatibility baseline.

The existing SDK regtest environment must not be used for destructive qualification unless explicitly authorized.

Create dedicated temporary datadirs and separate ports for state-changing tests.

Use loopback-only isolated nodes with public networking disabled.

Use synthetic wallets, credentials and funds.

Track ownership of all temporary processes and directories.

Stop and clean up only resources created by the current qualification operation.

Never terminate unrelated Mercatura processes.

Never remove existing user blockchain data, wallet files or project directories.

Use appropriate operation-specific mining and RPC timeouts.

Do not weaken acceptance criteria merely because MercaHash fixture mining takes longer than ordinary RPC operations.

Preserve concise failure evidence before cleaning up failed fixtures.

## 28. Dependency and packaging policy

Preserve zero mandatory third-party Python runtime dependencies.

Use standard-library facilities where practical.

Reuse already qualified development and testing dependencies.

Do not automatically install, upgrade or replace dependencies.

Any new mandatory dependency requires separate approval.

Review exact pins, provenance, licensing, security status and scope qualification.

Preserve SDK3 restricted-build conditions.

Requalify the exact wheel inventory whenever package contents change.

Perform isolated installed-wheel testing.

Do not publish packages or release artifacts.

## 29. Execution efficiency and testing cadence

Use the efficient execution methodology established during SDK3.

- Read authoritative specifications and inventories once, then use targeted reads.
- Avoid repeatedly printing large files or reference vectors.
- Avoid unnecessary architectural exploration.
- Reuse existing SDK3 primitives and qualified fixtures.
- Run focused tests during implementation.
- Run accumulated implementation tests at each numbered subphase boundary.
- Verify historical baseline integrity at each boundary.
- Verify pinned Core integrity at appropriate boundaries.
- Reuse unchanged historical validation evidence when inputs and environment remain unchanged.
- Rerun historical validators whenever relevant inputs change.
- Run the complete 3,840-check historical suite at major qualification checkpoints, including SDK4.8, SDK4.14, SDK4.17 and SDK4.18.
- Keep command output and progress narration compact.
- Report counts and relevant failure diagnostics rather than full cryptographic data or large JSON artifacts.

Do not sacrifice mandatory testing, correctness or security to conserve Codex allowance.

An intermediate numbered subphase completion is not a stopping condition.

Immediately begin the next approved subphase while execution resources remain available.

## 30. Commit, checkpoint and synchronization discipline

For every completed numbered subphase:

1. Run its required acceptance tests.
2. Run accumulated regression tests.
3. Review the actual implementation diff.
4. Verify historical and Core integrity as applicable.
5. Update requirements traceability.
6. Update the persistent execution checkpoint.
7. Commit the completed coherent subphase.
8. Push to the authoritative self-hosted origin.
9. Verify synchronization.
10. Immediately begin the next approved subphase.

Independent production defects and security corrections must receive separate coherent commits.

Do not include unrelated or parked work in a completed subphase commit.

Do not force-push.

Do not overwrite unexpected user changes.

Do not mark a subphase fully accepted if mandatory synchronization remains incomplete.

If Git authentication fails, preserve local commits and the exact blocker checkpoint. Never request that credentials be printed or embedded in scripts.

## 31. Mandatory stopping conditions

Continue autonomously unless a genuine blocking condition occurs.

Stop for:

- Contradictory authoritative requirements.
- Required Core functionality unavailable without unapproved scope expansion.
- Confirmed CRITICAL or HIGH security findings.
- Unresolved UNKNOWN security findings requiring investigation.
- Financial safety invariants that cannot be satisfied.
- Mandatory acceptance test failure that cannot be corrected within approved scope.
- Required unapproved dependency.
- Required Core modification.
- Unexpected repository changes or Git conflicts.
- Mandatory synchronization failure.
- Genuine execution-resource or context limitations.
- Completion of SDK4.18.

Do not stop merely because a numbered subphase is complete.

Do not stop for routine design approval.

If stopping is necessary:

1. Identify the exact violated requirement.
2. Provide concise supporting evidence.
3. Classify severity and impact.
4. Identify affected acceptance gates.
5. Preserve and inventory partial implementation.
6. Identify the smallest coherent corrective action.
7. Record the exact resume instructions.
8. Synchronize the checkpoint where possible.
9. Report verified weighted progress.

Do not mark affected functionality accepted while a mandatory gate remains reopened.

## 32. Weighted progress tracking

Use the following approved SDK4 weights and cumulative milestones:

| Subphase | Weight | Cumulative SDK4 |
|---|---:|---:|
| SDK4.1 | 3% | 3% |
| SDK4.2 | 5% | 8% |
| SDK4.3 | 5% | 13% |
| SDK4.4 | 7% | 20% |
| SDK4.5 | 5% | 25% |
| SDK4.6 | 7% | 32% |
| SDK4.7 | 7% | 39% |
| SDK4.8 | 6% | 45% |
| SDK4.9 | 7% | 52% |
| SDK4.10 | 5% | 57% |
| SDK4.11 | 8% | 65% |
| SDK4.12 | 5% | 70% |
| SDK4.13 | 5% | 75% |
| SDK4.14 | 7% | 82% |
| SDK4.15 | 5% | 87% |
| SDK4.16 | 4% | 91% |
| SDK4.17 | 7% | 98% |
| SDK4.18 | 2% | 100% |

Overall SDK completion:

25% + (SDK4 weighted completion × 0.08).

Report verified accepted progress separately from partially implemented or locally qualified but unsynchronized work.

## 33. Explicit scope exclusions

Do not implement:

- Exchange trading engines.
- Order books.
- Complete customer trading ledgers.
- KYC or AML platforms.
- Fiat payment infrastructure.
- Independent native PQ cryptography.
- Independent native wallet engines.
- Native MercaWeave cryptography.
- Hardware wallet firmware.
- Merchant invoicing platforms.
- TypeScript SDK.
- Go SDK.
- Mandatory Mercatura-hosted services.
- Public package distribution.
- Stable release publication.
- Core consensus or wallet-policy modifications.
- SDK5 or later implementation.

Reusable primitives that directly support approved SDK4 requirements are encouraged.

Do not use future reuse as justification for unnecessary scope expansion.

## 34. Final completion report

At SDK4.18 completion, provide one consolidated report containing:

- All eighteen completed subphases.
- Implementation and corrective commit hashes.
- Final SDK4 completion commit.
- Source and installed-wheel test results.
- Generated property-test counts.
- Live Core integration qualification.
- Deposit-to-withdrawal lifecycle qualification.
- Repeated-destination qualification.
- MercaWeave interoperability and scaling benchmarks.
- Financial safety and reconciliation qualification.
- Process interruption and database recovery qualification.
- Reorganization qualification.
- Measured coverage.
- Historical regression and integrity results.
- Pinned Core integrity results.
- Dependency and packaging qualification.
- Security finding dispositions.
- Requirements traceability.
- Compatibility matrix status.
- Documentation and MercaWeave education audit.
- Outstanding and deferred requirements.
- Exchange-specific production-readiness assessment.
- Repository cleanliness and synchronization.
- SDK5 readiness assessment.

Report:

SDK4 weighted completion: 100%.

Overall SDK weighted completion: 33%.

Only report these values when all mandatory SDK4 acceptance gates are satisfied.

Stop for final project-owner acceptance.

Do not begin SDK5.

## 35. Execution authorization

All eighteen SDK4 subphases and their lettered design requirements are approved.

The 24-confirmation default is explicitly approved and supersedes the earlier six-confirmation exchange default.

No additional routine design approvals are required.

Begin with the initial repository, compatibility and requirements audit, then implement SDK4.1.

Continue autonomously through SDK4.18 under this work order.

Begin execution now.
