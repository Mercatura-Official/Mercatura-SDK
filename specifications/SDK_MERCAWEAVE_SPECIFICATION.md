# Mercatura SDK MercaWeave Specification

Specification version: 1.0
Development phase: SDK2.11
Core compatibility: CORE_REFERENCE_COMMIT
Status: Architectural specification; implementation qualification pending.

## 1. Scope

MercaWeave is a first-class native witness-v3 authorization
scheme alongside Standard PQ witness-v2.

The SDK SHALL preserve the existing Mercatura Core protocol.
This specification introduces no consensus changes.

## 2. Architecture and reuse

Reuse the existing standalone MercaWeave production components
where practical. The shared libmercatura native library SHALL
provide cryptography, derivation, encoding and authorization.

Python, TypeScript and Go SHALL share the native implementation.
RPC-only applications SHALL NOT require the native library.

Offline operations SHALL NOT require a running Core node.

## 3. Cryptography

Use ML-DSA-65, SHA3-384, SHA-256 and HKDF-HMAC-SHA3-384
as defined by the pinned Core implementation.

Preserve the approved native cryptography specification.
No alternate signature scheme or BIP32 derivation is introduced.

## 4. Deterministic derivation

Use a 32-byte private master seed and network-bound
HKDF-HMAC-SHA3-384 derivation.

Preserve the existing domains:

- Mercatura/PQGroupWalletMaster/v1
- Mercatura/PQGroupMLDSA65Key/v1
- Mercatura/PQGroupAddrNonce/v1

Preserve canonical genesis serialization, account, purpose,
group and optional address-index encoding.

Group child seeds and address nonces are each 32 bytes.
Public-child derivation is unsupported.

Exact native derivation interoperability SHALL be qualified
against the existing Core derivation vectors during SDK5/SDK7.

## 5. Wallet hierarchy

Accounts and groups use unsigned 32-bit indexes.

Purpose values:

- 0: receiving
- 1: change
- 2: mining

Each deterministic wallet group contains 64 address positions.

For each account and purpose, allocation follows:

    group = sequence // 64
    address_index = sequence % 64

Wallet allocation is distinct from consensus group membership.

## 6. Address issuance

Persist issuance before releasing an address.

Do not reuse an address following an interrupted issuance.
Reject exhausted ranges and arithmetic overflow.

Require recovery reconciliation when issuance history is uncertain.

Wallet records SHALL preserve sequential allocation independently
for each account and purpose and reject duplicate scripts.

## 7. Address commitment

Preserve the Core tagged SHA-256 commitment using:

    Mercatura/PQGroupKey/v1

The committed data consists of canonical genesis bytes,
the 1952-byte group public key and the 32-byte address nonce.

The resulting commitment is 32 bytes.

## 8. Address encoding

Use native witness version 3 with a 32-byte witness program
and Bech32m encoding.

The script is 34 bytes with hexadecimal prefix 5320.

Use the network HRPs defined by the protocol specification.

Address recognition does not establish ownership, activation,
spendability or financial readiness.

## 9. Group authorization

Every grouped input SHALL independently match its authoritative
previous-output commitment.

Each group has one anchor and its associated members.

Anchor indexes and member indexes SHALL be strictly increasing.
The anchor is the first member.

Reject duplicate input assignments and duplicate group public keys.
Members must reference an earlier valid anchor.

Native witness-v3 inputs require an empty scriptSig.
Wrapped witness-v3 authorization is unsupported.

## 10. Anchor witness

The witness contains:

- 3309-byte ML-DSA-65 signature
- 1952-byte group public key
- 32-byte address nonce

Serialized size: 5301 bytes, including stack serialization.

## 11. Member witness

The witness contains:

- 32-byte address nonce
- 4-byte unsigned little-endian anchor input reference

Serialized size: 39 bytes, including stack serialization.

## 12. Canonical manifest

Preserve the Core canonical manifest representation.

The manifest contains a CompactSize group count followed
by each group's anchor index, public key, CompactSize member
count and ordered member indexes and nonces.

Indexes are unsigned 32-bit little-endian values.

Reject noncanonical encoding, duplicate membership,
invalid references and inconsistent group assignments.

The existing Core oracle is authoritative for serialization
known-answer comparisons.

## 13. Authorization hashing

Use SHA3-384 with the existing domain family:

    Mercatura/PQGroupAuth/v1

Component suffixes:

- Prevouts
- Amounts
- ScriptPubKeys
- Sequences
- Outputs
- Tx
- Manifest
- Final

Preserve Core CompactSize-prefixed domain separation.

The transaction body contains version, locktime, input count,
output count, canonical genesis and five component hashes.

The transaction body is 296 bytes.

The final authorization payload is 2085 bytes and includes
the authorization version, genesis, transaction commitment,
manifest commitment, anchor index and group public key.

All authorization digests are 48 bytes.

Exact component serialization and field ordering SHALL be
verified against Core before native implementation qualification.

## 14. Signing

Use ML-DSA-65 with context:

    Mercatura/PQGroupAuth/v1

Production signatures require fresh 32-byte secure randomness.
Deterministic test signing is restricted to reference testing.

Require complete transaction and previous-output context.

Prepare all required group signatures before publishing
transaction modifications. Signing failure SHALL leave the
original transaction unchanged.

## 15. Consensus resource limits

Maximum grouped inputs: 4096.
Maximum authorization groups: 256.
Maximum members per group: 1024.

These limits do not supersede transaction weight, fee,
relay policy or other applicable resource constraints.

Validate resource limits before expensive processing.

## 16. Transaction construction

Support multiple inputs, recipients, change outputs and batching.

Preserve explicit amounts, sequences, locktime and fee limits.

Group inputs only according to actual authorization relationships.

Do not silently change recipients or combine unrelated keys.

## 17. Mixed authorization

Support Standard PQ and MercaWeave inputs in one transaction.

Each input must independently satisfy its applicable scheme.

Unsupported inputs SHALL NOT be reported as authorized.

Preserve the complete transaction context required by both schemes.

## 18. Transaction size

Standard PQ witness size is 5268 bytes per input.

MercaWeave witness size for a single group of N inputs is:

    5301 + 39 * (N - 1)

This calculation excludes other transaction serialization.

## 19. Verification cost

Standard PQ contributes four cost units per input.

MercaWeave contributes four cost units per authorization group
plus one cost unit per grouped input.

Apply the existing monetary and transaction specifications.
Do not assume witness discounting.

## 20. PSBT

Preserve PSBT version 0 and proprietary identifier MercaWeave.

Subtypes:

- 1: nonce, 32 bytes
- 2: anchor reference, 4 bytes
- 3: public key, 1952 bytes
- 4: signature, 3309 bytes

Reuse the existing Core coordinator implementation where practical.

Reject conflicting authorization data and malformed fields.
Do not finalize incomplete authorizations.

Exact merge and finalization interoperability SHALL be qualified
against Core during SDK7.

## 21. PSBT coordinator limits

Maximum inputs and outputs: 4096 each.
Maximum serialized PSBT: 16 MiB.
Maximum unknown/proprietary fields per map: 256.
Maximum total unknown/proprietary fields: 32768.
Maximum field key: 4096 bytes.
Maximum field value: 4 MiB.

These are coordinator resource limits, not consensus limits.

## 22. Verification boundaries

Distinguish:

- Structural validity
- Group consistency
- Previous-output commitment matching
- Cryptographic authorization
- Applicable consensus requirements
- Relay policy
- Current blockchain state

Offline verification does not establish current spendability.

## 23. Activation

Mainnet activation height: 0.
Testnet activation height: 23000.

Regtest activation depends on configuration.
Signet requires explicit qualification.

Evaluate activation using the applicable candidate block height
and authoritative network configuration.

## 24. Wallet record authentication

Preserve Core wallet record version and derivation version 1.

Record authentication uses HMAC-SHA3-384 keyed by the master
seed over the domain:

    Mercatura/PQGroupCWalletRecords/v1

The authenticated metadata contains version, derivation,
genesis and serialized issued records.

Require timing-resistant MAC comparison, structural validation
and deterministic record verification.

Do not treat successful decoding as authenticated ownership.

## 25. Monitoring certificates

Preserve the ML-DSA-65 monitoring context:

    Mercatura/PQGroupMonitoring/v1

Verify the certificate against serialized records and an
independently trusted native PQ signer commitment.

A certificate supplied with an arbitrary signer is insufficient.

Authentication does not establish completeness or freshness.

Exact certificate serialization and native signer-locator
interoperability SHALL be qualified during SDK7.

## 26. Monitoring readiness

Track authentication, catchup, scanning and reconciliation
independently.

Incomplete history SHALL NOT be reported as complete accounting.

Watch-only monitoring SHALL NOT expose private signing material.

## 27. Recovery

Preserve Core-compatible deterministic recovery and record import.

Master seed recovery alone does not establish complete issuance
history, imported records or current accounting.

Require reconciliation before issuing additional addresses
when recovery completeness is uncertain.

Detailed storage and portable backup contracts belong to SDK2.12.

## 28. Shared schemas

The wallet and transaction schemas describe SDK metadata.

They are not replacements for Core wire or wallet serialization.

Semantic constraints, cross-record uniqueness, network binding
and cryptographic validation require dedicated validators.

Schema conformance alone is insufficient for signing or spending.

## 29. Reference vectors

Reuse the pinned Core MercaWeave reference oracle and vectors.

Record SHA-256 source fingerprints to preserve provenance.

Retain independent reference coverage of size arithmetic,
allocation, resource boundaries and verification costs.

Do not print full cryptographic fixtures during ordinary validation.

## 30. Qualification

SDK2.11 establishes architecture and reference checks only.

Native ML-DSA execution, full schema validation, canonical
serialization parity, PSBT interoperability, monitoring
interoperability, malformed-input testing and end-to-end
wallet testing remain required during implementation.

No production readiness claim follows from reference checks.

## 31. Compatibility

Every Core and SDK release requires the joint compatibility
audit defined by CORE_SDK_RELEASE_POLICY.md.

Changes to consensus, derivation, authorization, PSBT,
monitoring or recovery require explicit impact assessment.

Do not change pinned dependencies automatically.
