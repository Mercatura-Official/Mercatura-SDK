# Mercatura exchange listing technical package

This package is generated/reviewed against pinned Core 1.0.4 source and SDK evidence.
The [machine-readable facts](../implementation/sdk4/SDK4_LISTING_FACTS.json) and
[compatibility matrix](../implementation/sdk4/SDK4_COMPATIBILITY_MATRIX.json) are
separate from the frozen SDK2 baseline. Listing review is not stable-release approval.

| Item | Verified baseline |
| --- | --- |
| Project / ticker | Mercatura / MCA |
| Precision |2 decimal places;1 MCA=100 integer base units |
| SDK / Python |1.0.0-dev; stable 1.0.0 remains a target; Python 3.10+ |
| Core |1.0.4; a2e485bfa85c621a9dbace3e6a587544ac3fafdd |
| Block timing |150-second target; stochastic inclusion/confirmation times |
| Ordinary exchange settlement |24 confirmations; nominal60 minutes assuming prompt inclusion; no absolute finality |
| Coinbase |100 confirmations for consensus next-candidate spend;101 for normal Core wallet selection |
| Ownership authorization |Native post-quantum ML-DSA-65; Standard PQ witnessv2 and MercaWeave witnessv3; not inherited Bitcoin ECDSA/Schnorr ownership signatures |
| Native addresses |Bech32m;32-byte native witness program,34-byte script; version2 prefix5220/version3 prefix5320 |
| Runtime dependencies |Zero mandatory third-party Python packages; Core-backed cryptography |

## Network identity

The following exact pinned values must be matched to the configured endpoint.
An address HRP alone is insufficient, especially for testnet/signet.

| Network | Genesis hash | Native HRP | P2P / RPC default ports |
| --- | --- | --- | --- |
| mainnet | `e10822155d7901d42232ed8a75eff88ab6016a8aac7805d6fa9012ccb952f3e3` | mca | 27777 / 27776 |
| testnet | `b3fc707c9a89dc45d1cf6a837284b22ad2b6fd41b99af601079db9dcbeff6920` | tmca | 27778 / 27775 |
| signet | `eebe2b23469b0d91056cc9240387ba7ee601ce138160da3c508142e039e1f36b` | tmca | 27779 / 27774 |
| regtest | `8e2308efb3a16b126e69444329cc0ed81bea0596e99db1032ccd750e7028f685` | mcrt | 27780 / 27773 |

Activation heights are recorded per network in the machine-readable package. Do
not assume regtest/testnet/signet share mainnet activation. Custom signet requires
its explicit challenge and derived identity. SDK4 live tests use an owned synthetic
regtest profile with explicit MercaWeave activation0. Network identities are
implemented; that does not make production mainnet financial/deployment tests passed.

## Integration interfaces and node/wallet operation

The authoritative financial/chain evidence comes from the exchange's own Core node.
Qualified interfaces include chain/block/header and wallet/accounting observations,
`getnewaddress`, `getnewmercaweaveaddress`, `getaddressinfo`, `gettransaction`,
`gettxout`, raw construction/funding/signing/acceptance/submission, and native Core
PSBT funding/processing/finalization. The exact pinned catalogue is in
[Core RPC evidence](../../specifications/CORE_RPC_CATALOGUE.json); current wrappers
are in the [API reference](API.md). A catalogue entry alone does not authorize a
mutation or qualify an unsupported wallet/watch-only capability.

Run synchronized wallets with complete native recovery/accounting and required block
history. Use private RPC credentials, explicit wallet anchors/roles, durable operation
IDs, integer accounting, permanent deposit addresses and explicit external approvals.
Follow [Core setup](CORE_SETUP.md), [wallet management](WALLETS.md),
[backup/recovery](BACKUP_RECOVERY.md) and [security operations](SECURITY_OPERATIONS.md).
No hosted Mercatura service is mandatory.

The optional [Mercatura Explorer](https://explorer.mercaturacore.com/?network=mainnet)
landing page was reachable through read-only HTTPS review on2026-12-17 and advertises
block/transaction/V2/V3 address search. See the [verification scope](../implementation/sdk4/SDK4_EXPLORER_VERIFICATION.json).
This is a human-facing reference, not a qualified settlement authority, mandatory
indexer, public API contract, security audit or availability SLA. Verify the correct
network independently; never use explorer absence as proof of non-payment.

## Production-release checklist and restrictions

- Establish deployment-specific network, Core build provenance, RPC/TLS/access controls,
  wallet identities, approvals and private storage/backup permissions.
- Qualify external customer-ledger idempotency, reconciliation and handling of credited
  funds after confirmation losses. The SDK does not provide a complete trading ledger.
- Rehearse node/wallet/SDK/event/ledger recovery, actual storage/power-loss assumptions,
  cold-host/media isolation and incident suspension procedures in the exchange's environment.
- Provision measured storage/latency/concurrency capacity for the actual workload.
  SDK-bounded history/settlement/Core accounting has qualified evidence. Core1.0.4
  internal history-prefix/scan costs remain deferred under SDK4-HISTORY-001;
  unrestricted production scalability is not qualified.
- Preserve SDK3-BUILD-001 restricted-build controls and exact artifact provenance.
  Public/source/stable distribution remains unqualified; no automatic builder upgrade.
- Preserve original submission evidence and reconcile ambiguities without recreation.
  Ordered raw/Core PSBT construction supports separate repeated-destination outputs;
  the legacy RPC ParseOutputs duplicate restriction is not a consensus uniqueness rule.
- Retain100/101 coinbase behavior. Any separately approved future Core wallet-policy
  alignment requires a joint Core/SDK compatibility audit.

Before an exchange production integration release, bring forward applicable
[SDK11 qualification](../../specifications/SDK_IMPLEMENTATION_ROADMAP.md): exchange
platform/interoperability, recovery/persistence, security and applicable sanitizer
coverage with blocking findings resolved. Bring forward applicable SDK12 production
documentation, exact release/dependency inventories, third-party notices, authenticated
signing, checksums/provenance and the mandatory joint Core/SDK audit. Add the
exchange-specific deployment, external-ledger and custody operational review. SDK4 implementation completion
alone is not unrestricted deployment approval. No release/tag/publication occurs here.

## MercaWeave for exchange listing and integration teams

MercaWeave is a first-class native grouped post-quantum authorization scheme. It can
reduce repeated signatures/public keys, transaction bytes, actual network fees and
block-space/congestion pressure when compatible exchange deposit UTXOs are batched
or consolidated. Both Standard PQ and MercaWeave remain supported; integration does
not force grouping when it is unavailable or uneconomical.

Choose the explicit MercaWeave address policy, retain Core-authenticated group
eligibility and use group-aware UTXO planning. Arbitrary v3 inputs are not one group;
paying v3 does not compress unrelated spending inputs. For the measured matched
19-input synthetic workload, total serialization was101012(Standard PQ) vs6923 bytes,
with102 vs7 fee base units. These are qualified transaction observations, not a
production throughput or universal savings promise. See [measured comparisons](MERCAWEAVE.md).

Require native group/issued-range backups and verified recovery before distributing
addresses. Preserve permanent SDK ownership/financial evidence through maintenance;
never bypass authorization, fee or recovery safeguards for compression. Follow
[backup procedures](BACKUP_RECOVERY.md), [batching](BATCHING.md),
[consolidation](CONSOLIDATION.md) and the
[complete MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
