# Mercatura SDK Blockchain and Transaction Specification

Specification version: 1.0
Schema version: 1
SDK release target: 1.0.0
Core reference version: 1.0.4
Core reference commit: a2e485bfa85c621a9dbace3e6a587544ac3fafdd

Status: Approved architecture; implementation qualification pending.

## 1. Purpose

Define language-independent blockchain, transaction, UTXO,
mempool, construction, and broadcasting interfaces.

Python, TypeScript, and Go shall preserve equivalent semantics.

## 2. Authoritative references

The following specifications remain authoritative:

- SDK_ARCHITECTURE.md
- SDK_PROTOCOL_SPECIFICATION.md
- PROTOCOL_CONSTANTS.json
- SDK_MONETARY_SPECIFICATION.md
- SDK_RPC_TRANSPORT_SPECIFICATION.md
- SDK_RPC_SCHEMA_SPECIFICATION.md
- SDK_ERROR_CODES.json
- CORE_RPC_CATALOGUE.json
- CORE_RPC_DOCUMENTATION.json
- CORE_SDK_RELEASE_POLICY.md

Mercatura Core remains authoritative for consensus, chain state,
wallet state, and transaction acceptance.

## 3. Blockchain information

The blockchain interface shall expose:

- Network identity.
- Current block height.
- Best block hash.
- Header synchronization.
- Blockchain synchronization.
- Verification progress.
- Difficulty.
- Chainwork.
- Pruning status.
- Historical data availability.
- Consensus activation information.
- Applicable block capacity.
- Emission information.

Only information supported by the applicable Core contract shall
be presented as authoritative.

Derived values shall be identified as derived.

## 4. Readiness separation

Transport connectivity does not establish blockchain readiness.

Blockchain readiness does not establish wallet readiness.

Wallet readiness does not establish financial readiness.

Financial readiness requires the applicable wallet, accounting,
recovery, synchronization, compatibility, and operational checks.

Unknown readiness conditions shall fail closed.

## 5. Block identification

Blocks may be requested by height or hash.

Height-based retrieval shall resolve the applicable active-chain
block hash before obtaining block data.

A height is not a permanent block identifier.

A block hash identifies a particular block, including a block
that may no longer belong to the active chain.

## 6. Block retrieval

The interface shall support:

- Block hash retrieval.
- Block header retrieval.
- Raw serialized blocks.
- Decoded blocks.
- Transaction identifiers.
- Decoded transactions where supported.
- Block statistics.
- Active-chain membership information.

Verbosity shall be explicit.

Unsupported verbosity levels shall fail explicitly.

Resource limits shall account for the applicable block capacity
and potentially larger decoded representations.

## 7. Historical availability

Pruned nodes may lack historical block bodies.

Transaction indexes may be unavailable, disabled, or incomplete.

Wallet transaction knowledge is distinct from general blockchain
transaction knowledge.

Unavailable data shall not be represented as nonexistent data.

Historical availability shall be evaluated in the context of the
requested operation and connected node capabilities.

## 8. Transaction identification

TxId and WTxId are distinct semantic types.

Both use canonical 64-character lowercase hexadecimal display
representations.

Internal serialized byte order shall remain distinct from
display order.

The SDK shall not assume that TxId and WTxId are interchangeable.

A transaction identifier alone does not establish existence,
confirmation, ownership, or spendability.

## 9. Transaction retrieval

The interface shall support:

- Raw transaction retrieval.
- Decoded transaction retrieval.
- Wallet transaction retrieval.
- Mempool transaction retrieval.
- Transaction decoding.
- Transaction confirmation observations.

Retrieval shall preserve the source and limitations of the
available information.

An unsuccessful lookup shall not automatically establish that
the transaction never existed.

## 10. Shared transaction model

The common transaction model includes:

- Transaction.
- TransactionInput.
- TransactionOutput.
- OutPoint.
- SpentOutput.
- TransactionMetrics.
- TransactionStatus.
- TransactionFee.
- BlockReference.
- WitnessStack.

The canonical interchange schema is:

schemas/transaction.schema.json

The interchange schema is not a direct Core RPC response schema.

RPC adapters shall map Core responses into the common model
without silently inventing unavailable information.

## 11. Transaction inputs

Ordinary transaction inputs identify a previous output using
a TxId and unsigned 32-bit output index.

Coinbase inputs shall be represented separately.

Sequence numbers shall preserve their unsigned 32-bit values.

Script and witness data shall preserve exact serialized bytes.

Previous output amounts and scripts shall not be fabricated
when unavailable.

## 12. Transaction outputs

Each transaction output shall preserve:

- Output index.
- Exact amount in base units.
- Serialized locking script.
- Optional recognized destination information.

Output indexes shall be unique and contiguous.

Destination information is descriptive and shall not replace
the authoritative locking script.

Unknown destination information shall remain explicitly unknown.

## 13. Monetary representation

All amounts shall follow SDK_MONETARY_SPECIFICATION.md.

Canonical transaction amounts use decimal strings representing
integer base units.

Mercatura has 100 base units per MCA.

Floating-point monetary arithmetic is prohibited.

Missing previous output amounts shall not be replaced with zero.

## 14. Transaction fee calculation

For an ordinary transaction with authoritative previous outputs:

fee = sum(input amounts) - sum(output amounts)

The SDK shall reject:

- Missing required previous outputs.
- Duplicate ordinary inputs.
- Negative output amounts.
- Amounts outside the permitted monetary range.
- Arithmetic overflow.
- Outputs exceeding inputs.

Coinbase transactions shall not use ordinary transaction fee
calculation.

Historical aggregate calculations shall remain separate from
individual transaction monetary limits.

## 15. Transaction measurements

Preserve six separate measurement categories:

1. Serialized size.
2. Stripped size.
3. Consensus weight.
4. Virtual size.
5. Effective fee size.
6. Verification cost.

Measurements shall identify their applicable calculation rules.

Estimated measurements shall not be represented as final
serialized measurements.

## 16. Weight and fee accounting

Mercatura removes the inherited witness fee discount.

The applicable transaction weight and fee-size rules shall
follow the pinned Core implementation and monetary specification.

For the approved full-byte accounting model:

weight = 4 * total serialized bytes

virtual size = ceil(weight / 4)

Effective fee size additionally accounts for applicable
verification-cost policy.

Fee weight = max(weight, verification cost * bytes per sigop)

Effective fee size = ceil(fee weight / 4)

The SDK shall not assume that serialized size always equals
effective fee size.

## 17. Standard PQ recognition

Native witness version 2 with a 32-byte program identifies the
Standard PQ locking-script form.

Recognition requires the applicable network and protocol context.

Recognition alone does not establish ownership, authorization
validity, or spendability.

Standard PQ signing and verification shall follow the separately
approved native cryptography specifications.

## 18. MercaWeave recognition

Native witness version 3 with a 32-byte program identifies the
MercaWeave locking-script form.

The transaction model shall distinguish:

- MercaWeave group anchors.
- MercaWeave group members.
- Standard PQ inputs.
- Mixed authorization transactions.

Witness shape alone does not establish valid group authorization.

Previous output scripts, group commitments, manifest constraints,
activation state, and cryptographic verification remain necessary.

## 19. Other authorization forms

Unknown witness versions shall remain unrecognized or explicitly
unsupported.

Non-signature scripts shall remain separately classified.

The SDK shall not classify arbitrary non-witness scripts as
spendable or authorized.

Inherited classical ownership forms shall not be presented as
normal Mercatura payment destinations.

## 20. UTXO information

The UTXO interface shall support:

- Individual output lookup.
- Wallet unspent output enumeration.
- UTXO set statistics.
- Supported UTXO scanning.
- Coinbase maturity observations.
- Wallet output-lock observations.

UTXO observations shall preserve their source and chain context.

## 21. UTXO state distinctions

The following observations shall remain distinguishable:

- Confirmed unspent.
- Unconfirmed unspent.
- Immature.
- Wallet locked.
- Spent with supporting evidence.
- Unknown.

Wallet locking and maturity are additional conditions and may
coexist with an unspent output observation.

A missing gettxout result does not independently prove spending.

An unknown output shall not be treated as available funds.

## 22. Coinbase maturity

Coinbase maturity shall follow the applicable consensus parameters.

The initial maturity requirement is 100 blocks.

Candidate spend height shall be used when determining whether
a coinbase output satisfies the consensus maturity condition.

A maturity observation does not independently establish wallet
ownership or transaction acceptance.

## 23. Transaction construction

The transaction builder shall support:

- Explicit input selection.
- Explicit output construction.
- Multiple recipients.
- Change outputs.
- Locktime.
- Sequence numbers.
- Standard PQ destinations.
- MercaWeave destinations.
- Exact monetary arithmetic.
- Duplicate input detection.
- Size and fee estimation.

Construction shall not automatically sign or broadcast.

## 24. Construction stages

The following operations shall remain separate:

1. Draft construction.
2. Funding.
3. Signing.
4. Local validation.
5. Broadcasting.
6. Observation and reconciliation.

RPC-backed construction shall be implemented before independent
offline construction.

Offline construction shall not require a connected Core node.

Offline validation cannot establish current chain-state validity.

## 25. Transaction lifecycle

The shared lifecycle vocabulary includes:

- DRAFT
- FUNDED
- SIGNED
- LOCALLY_VALIDATED
- BROADCAST_SUBMITTED
- MEMPOOL_OBSERVED
- CONFIRMED
- CONFIRMATION_REQUIREMENT_MET
- REJECTED
- AMBIGUOUS
- CONFLICTED
- REPLACED
- EVICTED
- REORGANIZED
- UNKNOWN

Lifecycle states are observations, not an irreversible sequence.

Applications may first discover a transaction after confirmation.

A successful broadcast response does not establish confirmation.

## 26. Confirmation observations

Confirmation observations shall preserve:

- Transaction identifier.
- Block hash where known.
- Block height where known.
- Observed chain tip where known.
- Confirmation count where available.
- Observation source.

For a block established to belong to the active chain:

confirmations = tip height - block height + 1

Height arithmetic alone does not establish active-chain membership.

Negative wallet confirmation counts shall preserve conflict semantics.

## 27. Reorganizations

A previously confirmed transaction may become:

- Unconfirmed.
- Confirmed in a different block.
- Conflicted.
- Unknown.

The SDK shall not permanently cache confirmation status without
chain-context invalidation.

Applications shall be able to reconcile previous observations.

Meeting a confirmation requirement does not establish irreversible
finality.

Detailed event and reorganization delivery contracts are deferred
to SDK2.14.

## 28. Mempool interfaces

Provide typed interfaces for:

- Mempool information.
- Mempool transaction entries.
- Ancestor information.
- Descendant information.
- Fee estimation.
- Transaction acceptance testing.
- Replacement observations.

Mempool observations are node-local and time-dependent.

Mempool absence does not establish transaction nonexistence.

## 29. Validation distinctions

The SDK shall distinguish:

- Structural validity.
- Cryptographic validity.
- Consensus validity.
- Current mempool policy acceptance.
- Broadcast acceptance.
- Active-chain confirmation.

No validation stage shall imply a stronger stage without
supporting evidence.

A successful testmempoolaccept result is not a guarantee of
subsequent broadcast acceptance.

## 30. Broadcasting

Broadcasting shall require an explicit operation.

High-level financial broadcasting shall require:

- Verified network identity.
- Applicable compatibility qualification.
- Complete transaction authorization.
- Applicable financial readiness.
- Authorized fee limits.
- Durable operation journal persistence.

The signed transaction and locally established identifier shall
be retained securely before submission.

Raw RPC broadcasting remains subject to transport safety rules.

## 31. Ambiguous broadcasting

A lost or malformed response may leave the execution outcome
unknown.

The SDK shall preserve ambiguous execution state.

Automatic creation of a replacement payment is prohibited.

Reconciliation shall use available transaction identifiers,
wallet observations, mempool observations, and chain observations.

Mempool absence alone shall not authorize another payment.

Explicit rebroadcast of identical signed bytes is distinct from
creating a new transaction and requires the applicable policy.

## 32. Resource limits

Large responses shall be bounded before unrestricted allocation.

Method-specific resource limits shall follow the RPC transport
specification.

Limits shall account for scheduled block capacity growth.

Applications may explicitly authorize larger bounded responses.

The SDK shall not silently truncate financial or transaction data.

## 33. Pagination and iteration

Provide bounded iteration for supported historical queries.

Page size and cancellation shall be configurable.

Server-side pagination shall only be exposed where Core supports it.

Client-side iteration shall not imply server-side pagination.

Resumable checkpoints shall preserve network identity and
sufficient chain context to detect invalidated progress.

## 34. Compatibility

Every typed RPC mapping shall be checked against the pinned
Core method catalogue and applicable runtime capabilities.

Optional indexes and wallet capabilities shall be detected.

Unsupported methods shall fail explicitly.

No compatibility fallback shall silently change financial
operation semantics.

## 35. Testing

Shared reference vectors shall cover:

- Transaction identifiers.
- Outpoint indexes.
- Monetary arithmetic.
- Duplicate inputs.
- Missing previous outputs.
- Transaction measurements.
- Authorization recognition.
- Coinbase maturity.
- UTXO uncertainty.
- Confirmation changes.
- Reorganization handling.
- Mempool uncertainty.
- Broadcasting prerequisites.
- Ambiguous execution.
- Resource limits.
- Pagination behavior.

Production qualification requires isolated regtest integration
and cross-language implementation testing.

## 36. Acceptance criteria

SDK2.7 requires:

- Formal blockchain specification.
- Machine-readable interface defaults.
- Shared transaction interchange schema.
- Permanent reference vectors.
- Executable reference validator.
- Existing regression checks.
- Unchanged Core reference.
- Clean staged whitespace audit.
- Commit and push to the self-hosted repository.

This specification does not establish production readiness.
