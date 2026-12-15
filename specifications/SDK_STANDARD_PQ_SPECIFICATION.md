# Mercatura SDK Standard PQ Specification

Specification version: 1.0
SDK development version: 1.0.0-dev
Status: Approved architecture; implementation qualification pending.
Core reference: a2e485bfa85c621a9dbace3e6a587544ac3fafdd

## 1. Scope

Standard PQ means Mercatura PQ Authorization v1, using native
witness version 2 and ML-DSA-65.

The SDK shall preserve Core protocol compatibility and use the
shared native cryptographic library defined in SDK2.9.

Independent cryptographic operations shall not require a running
Core node. Chain availability and acceptance remain separate.

## 2. Master seed

Generate exactly 32 bytes using an operating-system CSPRNG.
Failure to obtain secure randomness shall fail closed.

The master seed is secret and shall never be logged or included
in ordinary wallet metadata, diagnostics or public test vectors.

Synthetic public test seeds are permitted only in test fixtures.

## 3. Deterministic derivation

Use HKDF-HMAC-SHA3-384.

Extract with salt ASCII Mercatura/PQWalletMaster/v1 and the
32-byte master seed as input key material.

The resulting PRK is 48 bytes.

Expand to exactly 32 bytes using the following info:

- ASCII Mercatura/MLDSA65Key/v1
- One zero byte
- Canonical raw 32-byte genesis hash
- Account encoded as unsigned LE32
- Branch encoded as one byte
- Index encoded as unsigned LE32

No terminating NUL is included in either ASCII domain.

The genesis hash is serialized in Core uint256 byte order,
not the human-readable hexadecimal display order.

Branch zero is receive. Branch one is change.
Other branch values are invalid.

No BIP32, xpub, xprv or public-child derivation is supported.

## 4. Address issuance

Maintain independent issuance counters for each account and branch.

Valid child indexes range from zero through 4294967295.

The SDK metadata may represent 4294967296 as an exhausted
next-index sentinel. This sentinel is never a derivation index.

Persist issuance reservations before releasing addresses.
Do not wrap indexes or silently reuse previously issued addresses.

Recovery reconciliation is required before issuance resumes
when the authoritative issuance history is uncertain.

## 5. Native key material

Use the pinned native ML-DSA-65 implementation.

Master seed: 32 bytes.
Child seed: 32 bytes.
Public key: 1952 bytes.
Expanded secret key: 4032 bytes.
Signature: 3309 bytes.

Prefer deriving expanded keys when required.
Any caching must follow the native secret-memory contract.

Do not expose private keys through ordinary metadata objects.

## 6. Public-key commitment

Let T be SHA256 of ASCII Mercatura/PQKeyCommitment/v1.

The commitment is SHA256 of T concatenated with T and the
exact 1952-byte public key.

The commitment is exactly 32 bytes.

The commitment function rejects incorrectly sized public keys.
A matching commitment alone does not prove possession of a key.

## 7. Addresses and output scripts

Use Bech32m with witness version 2 and a 32-byte program.

Mainnet HRP: mca.
Testnet HRP: tmca.
Signet HRP: tmca.
Regtest HRP: mcrt.

The native output script is OP_2, direct push of 32 bytes,
and the 32-byte commitment.

Its hexadecimal prefix is 5220 and total length is 34 bytes.

Address encoding validity is distinct from network identity,
feature activation and spendability.

The shared testnet and signet HRP does not identify a chain.

## 8. Transaction construction

Reuse the SDK2.7 transaction representation.

Support multiple inputs and outputs, recipient batching,
change outputs, locktime and sequence values.

Use exact integer base-unit accounting.

Construction, funding, signing, validation and broadcasting
are distinct operations.

Unsupported authorization types shall fail closed.

## 9. Previous outputs

Standard PQ authorization commits to every input's spent output.

Require complete previous-output amounts and scripts in input
order, together with the corresponding outpoints.

A missing or inconsistent previous output prevents signing.

Verify full previous transactions against their outpoint hashes
and indexes when they are supplied.

Witness UTXO information is not independent proof that an
output exists or remains unspent.

## 10. Domain-separated authorization hashing

PQH384(tag, payload) is SHA3-384 over:

- Canonical CompactSize encoding of the ASCII tag length
- Exact ASCII tag bytes
- Payload bytes

No terminating NUL is included.

## 11. Component commitments

Use the following domains under Mercatura/PQAuth/v1:

Prevouts: concatenated serialized outpoints in input order.
Each outpoint is a canonical raw 32-byte transaction hash
followed by its unsigned LE32 output index.

Amounts: concatenated spent amounts as signed LE64 values,
subject to valid nonnegative monetary bounds.

ScriptPubKeys: concatenated spent scripts, each preceded
by its canonical CompactSize byte length.

Sequences: concatenated unsigned LE32 input sequences.

Outputs: concatenated serialized transaction outputs.
Each output contains its signed LE64 amount and its
CompactSize-prefixed scriptPubKey.

Do not prepend component vector counts.
The component commitments are each 48 bytes.

## 12. Final authorization digest

Use domain Mercatura/PQAuth/v1/Final.

The final payload is exactly 300 bytes, in this order:

| Field | Encoding | Offset |
|---|---|---:|
| Version | 4-byte Core serialization | 0 |
| Locktime | uint32 LE | 4 |
| Input count | uint64 LE | 8 |
| Output count | uint64 LE | 16 |
| Genesis hash | canonical raw 32 bytes | 24 |
| Prevouts hash | 48 raw bytes | 56 |
| Amounts hash | 48 raw bytes | 104 |
| Scripts hash | 48 raw bytes | 152 |
| Sequences hash | 48 raw bytes | 200 |
| Outputs hash | 48 raw bytes | 248 |
| Signing input index | uint32 LE | 296 |

The domain prefix is outside the 300-byte payload.

The signing input index must identify an existing input.

Do not reuse stale component commitments after a transaction
or spent-output context changes.

## 13. Signature policy

Use the exact 48-byte authorization digest as the message
to ML-DSA-65 with context Mercatura/PQAuth/v1.

The context excludes a terminating NUL.

Use 32 fresh secure random bytes per production signature.

Zero-randomness signing is restricted to deterministic tests.

There is one fixed authorization mode. No alternate Bitcoin
signature hash algorithm or appended sighash byte is permitted.

## 14. Witness representation

The native witness contains exactly two elements:

1. Raw 3309-byte ML-DSA-65 signature.
2. Raw 1952-byte ML-DSA-65 public key.

The native scriptSig must be empty.

The serialized witness stack occupies 5268 bytes:

1-byte stack count, 3-byte signature length, 3309-byte
signature, 3-byte public-key length and 1952-byte public key.

This size excludes transaction-level witness marker and flag.

## 15. Authorization completeness

Distinguish unsigned, partially signed and fully signed
transactions.

Correct element dimensions are necessary but insufficient.

Verify the public-key commitment, exact transaction context
and cryptographic signature for every applicable input.

Unsupported inputs cannot be silently counted as authorized.

Mixed Standard PQ and MercaWeave transactions require the
applicable verification rules for both authorization types.

## 16. Transaction identity

Use Core-compatible transaction serialization and hashing.

TxId identifies non-witness serialization.
WTxId identifies witness-inclusive serialization.

Do not use a WTxId as an outpoint transaction identifier.

Changing authorization may change WTxId without changing TxId.

## 17. Fees and measurements

Follow SDK2.4 and SDK2.7.

Track serialized size, stripped size, weight, virtual size,
effective fee size and verification cost separately.

Standard PQ verification cost is four units per applicable input.

Do not assume Bitcoin's witness fee discount.

Check absolute and rate-based fee limits before signing
and against the final serialized transaction before broadcast.

## 18. Verification layers

Structural verification checks representation and dimensions.

Commitment verification checks the public key against the
previous output commitment.

Cryptographic verification checks authorization signatures.

Consensus verification requires all applicable consensus
conditions and sufficient authoritative context.

Policy verification requires applicable node policy.

Blockchain verification establishes current chain observations,
including input availability and confirmations.

Offline authorization verification is not proof of consensus
acceptance, mempool admission or current spendability.

## 19. PSBT format

Preserve Core-compatible PSBT version zero workflows.

Standard PQ uses proprietary input fields with identifier
Mercatura and empty proprietary key data.

Subtype 1 contains the exact 1952-byte public key.
Subtype 2 contains the exact 3309-byte signature.

The proprietary key body consists of type 0xfc,
CompactSize-prefixed identifier and CompactSize subtype.

Public-key key body: fc094d657263617475726101
Signature key body: fc094d657263617475726102

The outer PSBT key length and value length are serialized
separately using canonical CompactSize encoding.

Do not substitute classical partial-signature fields or
BIP32 key metadata for Standard PQ authorization.

## 20. PSBT signing mode

An omitted sighash field or SIGHASH_DEFAULT value zero
is permitted for Standard PQ.

Other explicit sighash values are rejected.

No sighash byte is appended to the signature.

## 21. PSBT merging and finalization

Reject merging different underlying transactions.

Reject conflicting recognized Standard PQ proprietary values.

Preserve unknown fields within applicable resource limits.
Unknown fields do not establish authorization.

Validate recognized field dimensions and empty key data.

The SDK shall preflight conflicts before committing a merge
result, rather than expose partially merged state on failure.

Require all spent-output information for the authorization
digest.

Verify the candidate witness before finalization.

A valid native witness UTXO may be retained for subsequent
processing. It does not prove current chain availability.

Final scriptSig is empty and final witness is signature
followed by public key.

The SDK shall not extract a transaction as fully authorized
unless every required authorization has been verified.

## 22. Wallet metadata

Store explicit network and genesis identity, account
identifiers, branch issuance state and recovery status.

The wallet metadata schema is not an encrypted wallet
container and does not contain master seeds or private keys.

Wallet storage, encryption, backup and recovery formats
are specified in SDK2.12.

## 23. Watch-only wallets

Support explicitly supplied addresses and public information.

Watch-only wallets cannot sign.

They cannot derive arbitrary future addresses from a public
master key because Standard PQ derivation is private-only.

Monitoring coverage and signing authority are separate.

## 24. Recovery

A deterministic master seed restores derived key material,
but does not independently restore every imported key,
issuance record or historical wallet observation.

Do not resume address issuance or financial operations
until applicable recovery reconciliation is complete.

## 25. Interoperability

Require native Core-compatible derivation, commitments,
address encoding, authorization serialization and PSBT behavior.

Maintain the distinction between Standard PQ and MercaWeave
derivation and authorization.

Qualify actual native execution in SDK5 and independent
wallet and transaction workflows in SDK6.

## 26. Financial safety

No automatic broadcast after signing.

Require explicit network verification, compatible Core
capabilities, complete authorization, financial readiness,
fee checks and durable operation journaling.

Reconcile ambiguous broadcast outcomes without creating
an unauthorized replacement payment.

## 27. Reference testing

Retain Core-derived known-answer vectors for HKDF and PQH384.

Use synthetic public test inputs only.

Architecture vectors validate boundaries and safety contracts.

Reference mathematical checks are not qualification of the
shipping native cryptographic implementation.

Require cross-language, cross-platform and Core parity tests
during implementation.

## 28. Qualification boundaries

This specification does not implement a wallet, PSBT parser,
transaction serializer or ML-DSA signer.

The reference validator is not a complete JSON Schema
conformance engine or a consensus verifier.

No live funds or mainnet transactions are used.

Exact runtime compatibility, full PSBT interoperability,
secure persistence and native cryptographic qualification
remain implementation-phase release requirements.
