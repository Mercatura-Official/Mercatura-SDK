# MercaWeave at the native cryptographic boundary

Mercatura uses post-quantum ML-DSA-65 ownership authorization rather than Bitcoin
ECDSA or Schnorr ownership signatures. Standard PQ spends use the standard
post-quantum authorization path. MercaWeave is Mercatura's grouped authorization
technology: eligible inputs can share repeated post-quantum signature overhead.
This can reduce total transaction bytes and fees, block-space consumption and
congestion pressure, particularly in high-volume exchange batching/consolidation.
Savings depend on group eligibility, fragmentation, transaction shape and Core
policy. Count authorization signatures, serialized bytes, verification cost and
actual fees separately; there is no inherited witness fee discount.

SDK5 supplies the same cryptographic foundation for both paths: ML-DSA-65 key
creation, signing/verification, exact domains, network-bound private derivation,
Standard PQ key commitments, group key derivation, group address nonces and group
commitments. Public keys1952, expanded secrets4032 and signatures3309 bytes remain
unchanged. No new signature algorithm, consensus domain or wallet format is added.
Generic signature verification does not validate a transaction or financial action.

For native C/Python integrators, use explicit32-byte canonical raw genesis identity,
Core-compatible LE32 account/index fields and the exact approved domain/context.
Standard branches are0/1; group purposes are0/1/2. Derivation primitives accept
uint32 coordinates; that is not authorization to bypass Core's wallet issuance or
recovery policy. Arbitrary v3 inputs are not one group, and a payment to a v3
recipient does not compress unrelated spending inputs. Do not fabricate grouping
estimates from address type alone.

SDK5 does not implement complete independent Standard PQ/MercaWeave wallets,
transaction sighashes, grouped manifests, witness assembly, native UTXO selection,
address distribution or independent monitoring proofs. Use the qualified Core-backed
SDK4 MercaWeaveOptimizer and common authorized transaction/batching/consolidation
workflows for those current operations. Existing measured SDK4 savings remain
historical evidence, not new native throughput or fee benchmarks. Use measured
final transactions to report actual economics.

Custodians must back up seeds, genesis/derivation coordinates, issued address
ranges and required recovery records before distribution. Opaque native ownership
and explicit export prevent ordinary accidental disclosure; they cannot guarantee
recovery from missing issuance metadata or a compromised host. Group-aware backups,
recovery readiness and authorization must remain intact when optimizing fees.
Future independent wallet functionality needs its own SDK6/SDK7 qualification.

Read the [comprehensive protocol specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[exchange economics and grouping](../exchange/MERCAWEAVE.md),
[Core-backed backup/recovery guide](../exchange/BACKUP_RECOVERY.md),
[native custody guide](KEY_MANAGEMENT.md) and [Python usage](PYTHON_INTEGRATION.md).
