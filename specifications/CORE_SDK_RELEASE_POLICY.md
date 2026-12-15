# Mercatura Core and SDK Joint Release Policy

Policy version: 1.0

## 1. Authority

Mercatura Core is the authoritative implementation of the
Mercatura protocol.

The Mercatura SDK provides stable developer interfaces and
compatible implementations of supported protocol functionality.

Core and SDK maintain independent version numbers.

## 2. Mandatory joint release audit

Once the SDK is operational, every Core release and every
SDK release must undergo a joint compatibility audit.

Neither project may receive final release approval while
applicable mandatory compatibility checks remain unresolved.

An SDK version increment is required only when SDK changes
justify a new release.

## 3. Change-impact review

Each release audit must examine changes affecting:

- RPC methods, arguments, responses and error behavior.
- Network identity and genesis parameters.
- Monetary units and amount validation.
- Transaction serialization.
- Transaction fee and relay policy.
- Standard PQ authorization.
- MercaWeave grouped authorization.
- Cryptographic dependencies.
- Wallet derivation and key management.
- Portable wallet and recovery formats.
- PSBT creation, signing and finalization.
- Consensus activation rules.
- Exchange, merchant and wallet integration behavior.
- Supported language bindings.
- Supported operating systems and architectures.

Each area must be classified as affected, unaffected,
or requiring further investigation.

## 4. Version and dependency pinning

Every compatibility qualification must identify:

- Exact Core version and Git commit.
- Exact SDK version and Git commit.
- Native cryptographic dependency revisions.
- Native library build configuration.
- Tested operating systems and architectures.
- Tested Core runtime configurations.
- Test evidence and artifact fingerprints.

A version string alone is insufficient evidence.

## 5. Mandatory regression coverage

Applicable regression testing must include:

- RPC transport and authentication.
- RPC request and response compatibility.
- Network identity verification.
- Monetary precision and amount limits.
- Standard PQ address generation.
- MercaWeave address generation.
- Cryptographic known-answer tests.
- Permanent consensus compatibility vectors.
- Standard PQ transaction authorization.
- MercaWeave transaction authorization.
- Mixed authorization transactions.
- Transaction serialization and decoding.
- Fee calculation.
- PSBT interoperability.
- Wallet encryption and recovery.
- Portable backup interoperability.
- Exchange deposit monitoring.
- Exchange withdrawal processing.
- Exchange transaction batching.
- Blockchain reorganization handling.
- Exchange accounting reconciliation.
- Merchant payment verification.
- Supported language binding interoperability.

Tests for functionality not yet implemented must remain
explicitly unqualified rather than being marked as passed.

## 6. Security-sensitive changes

Changes affecting cryptography, consensus, signing,
secret storage, recovery or financial accounting require
additional targeted security review.

Failed security-critical checks block release approval.

## 7. Compatibility matrix

Maintain a permanent compatibility matrix identifying
qualified Core and SDK version combinations.

Permitted qualification states:

- NOT_TESTED
- IN_PROGRESS
- QUALIFIED
- QUALIFIED_WITH_RESTRICTIONS
- INCOMPATIBLE

Source discovery alone does not establish qualification.

Restrictions must be documented explicitly.

## 8. Testing infrastructure

Mining and proof-of-work-related testing must run locally
on controlled infrastructure.

Hosted CI must not execute mining, regtest mining,
proof-of-work benchmarks or mining-dependent soak tests.

Hosted build-only workflows require separate approval
and infrastructure review.

Experimental nodes must use isolated data directories,
network ports and RPC ports.

Production nodes and wallets must not be modified by
compatibility testing.

## 9. Release evidence

Preserve:

- Change-impact assessment.
- Source and dependency references.
- Build configuration.
- Test results.
- Known limitations.
- Artifact fingerprints.
- Compatibility matrix updates.
- Final release verdict.

## 10. Release approval

Compatibility qualification is mandatory before publication.

A compatible Core update does not automatically require
a new SDK release.

A compatible SDK update does not automatically require
a new Core release.

GitHub releases, where applicable, must be prepared and
verified as drafts before manual publication approval.

No release may claim broader compatibility than its
available evidence supports.
