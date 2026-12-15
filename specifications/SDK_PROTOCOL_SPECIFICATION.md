# Mercatura SDK Protocol Specification

Specification version: 1.0
SDK version: 0.1.0-dev
Core reference: v1.0.4
Core commit: a2e485bfa85c621a9dbace3e6a587544ac3fafdd
Status: Specification validated

## 1. Protocol authority

Mercatura Core remains the authoritative implementation
of consensus and protocol behavior.

PROTOCOL_CONSTANTS.json is the shared machine-readable
SDK protocol reference.

Language implementations must consume this reference
or generate their constants from it.

Independent redefinition of protocol constants is prohibited.

## 2. Supported networks

The initial SDK supports mainnet, public testnet,
signet and regtest.

Inherited Testnet4 is excluded.

Connected clients must verify the RPC chain name
and expected genesis hash before sensitive operations.

Address prefixes and network ports alone are insufficient
to establish network identity.

Unknown network identities are rejected by default.

## 3. Custom network configurations

Alternative regtest genesis identities and activation
overrides require explicit configuration.

Genesis identity alone does not establish the activation
state of every regtest configuration.

Custom signet challenges require explicit configuration
and appropriate runtime verification.

Unsupported configurations must not silently inherit
mainnet behavior.

## 4. Monetary representation

One MCA equals 100 integer base units.

Mercatura uses two decimal places.

Consensus amounts use signed 64-bit integers.

MAX_MONEY is an arithmetic validity bound, not a
fixed aggregate monetary supply cap.

Large monetary constants are represented as decimal
strings in JSON to preserve cross-language precision.

Floating-point financial arithmetic is prohibited.

## 5. Native addresses

Standard PQ uses witness version 2.

MercaWeave uses witness version 3.

Both use Bech32m encoding with exact 32-byte programs
and 34-byte native output scripts.

Classical ownership formats are not supported as
normal SDK payment destinations.

Unknown witness versions are rejected by default
for payment construction.

## 6. Cryptographic parameters

Both native authorization schemes use ML-DSA-65.

The shared reference defines key sizes, signature sizes,
seed sizes, randomness requirements, commitment sizes,
derivation identifiers and authorization domains.

Domain identifiers must be preserved byte for byte.

Displayed genesis hashes and canonical serialized
genesis bytes must be distinguished explicitly.

Production signing requires secure randomness.

Cryptographic interoperability requires permanent
Core-compatible test vectors.

## 7. Block capacity

Mainnet and regtest begin with 4 MiB capacity.

Public testnet begins with 1 MiB and transitions
to a 4 MiB base at height 8000.

Signet begins with 1 MiB capacity.

Capacity doubles every 1051200 blocks using
absolute block height.

Maximum scheduled capacity is 1024 MiB.

Initial capacity and scheduled capacity transitions
are distinct properties.

Capacity accounting includes all serialized witness bytes.

Negative capacity heights are rejected by the SDK.

## 8. Consensus activation

Activation uses the applicable network configuration
and candidate block height.

A null activation height represents no scheduled
activation in the selected default profile.

It does not represent activation at height zero.

Network identity and activation state are separate.

Custom runtime configurations require explicit handling.

## 9. Transaction measurements

The SDK distinguishes:

- Total serialized transaction size
- Stripped transaction size
- Transaction weight
- Virtual transaction size
- Effective transaction fee size
- Authorization verification cost

Effective fee weight is:

max(total_serialized_bytes * 4,
    sigop_cost * bytes_per_sigop)

Effective fee size is fee weight divided by four,
rounded upward.

Witness bytes receive no effective fee discount.

Policy defaults are not immutable consensus requirements.

## 10. Verification resource accounting

Standard PQ authorization costs four sigop units
per applicable native input.

MercaWeave grouped authorization costs:

4 * group_count + grouped_input_count

Other applicable script costs must also be included.

Verification costs are accounting units, not measured
cryptographic execution times.

Witness resource limits follow the applicable
network activation configuration.

## 11. Emission

The shared reference documents bootstrap and
adaptive emission constants.

Adaptive emission depends on branch-local state.

The initial SDK obtains authoritative current
emission information from Core RPC.

It does not independently reproduce the adaptive
emission controller.

## 12. Shared reference maintenance

Generated language constants must retain their
source reference and be checked for drift.

Integer precision and exact cryptographic bytes
must be preserved across all language bindings.

The JSON reference schema is independently versioned.

## 13. Validation evidence

The permanent validator is:

scripts/sdk_protocol_validate.py

SDK2.3 completed 219 validation checks:

- 185 source and configuration checks
- 34 arithmetic and activation boundary checks
- Zero failures

Runtime regtest genesis and RPC chain identity
were independently confirmed.

No Core source modifications were required.

## 14. Qualification limitations

Source-pattern validation is not an exhaustive
consensus compatibility proof.

Arithmetic boundary checks exercise SDK reference
calculations rather than executable Core consensus.

Not every JSON field is independently verified
by the current validator.

Custom network runtime qualification, cryptographic
interoperability, generated language constants and
full SDK regression testing remain outstanding.

This specification does not authorize a production release.

## 15. Release compatibility

Every Core and SDK release must follow the mandatory
joint compatibility audit policy.

Protocol changes require review of the shared reference,
affected implementations, permanent test vectors and
compatibility matrix.

SDK versions change only when justified by actual
SDK changes or compatibility requirements.
