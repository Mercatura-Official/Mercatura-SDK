# Hot liquidity and offline custody for exchanges

SDK4.13 provides explicit treasury workflows. This guide describes its interfaces;
the maintained checkpoint records acceptance and production restrictions.

Keep deposit/customer accounting separate from treasury asset movements. Configure
`LiquidityPolicy(minimum, target, maximum)` with integer `Amount` values and ordered
bands. `LiquidityMonitor.observe()` reports available hot funds after input
reservations and custody exclusions. Low/excess balance results are alerts and never
authorize transfers, unlocking or replenishment. Unknown readiness produces no
available-balance claim. UTXO candidate observations are bounded to1000 entries and
carry completeness. Partial liquidity is a lower bound (`complete=False`); it does
not prove replenishment is needed. `CANDIDATE_LOWER_BOUND` requests operator review.
Exact native wallet balances and complete accounting remain separate requirements.

## Custody boundaries

A wallet called “cold” is not evidence of offline custody. Distinguish a locked
online wallet, a separately controlled online signer, native watch-only monitoring
and a genuinely offline signing system. The ordinary withdrawal service does not
accept treasury-purpose operations. Permanent custody-address records additionally
exclude those scripts from ordinary withdrawal, consolidation and liquidity input
selection, even if a key is accidentally imported into an online wallet.

`OfflineCoreSigner` runs on the custody system with its own Core wallet and journal.
It requires an explicit offline-operator assertion, disabled Core networking, zero
peer connections, native wallet recovery/signing readiness and a reverified backup.
It does not unlock wallets automatically. Core remains the post-quantum cryptographic
authority. Independent native key engines and custody cryptography remain deferred
to SDK5–SDK7.

These software checks do not prove physical isolation. Verify the host, processes,
media transfer, access controls, recovery drill and Core installation operationally.
`ConfiguredOfflineVerifier` pins the resulting public manifest digest and recovery
test reference only after that external verification. It refuses default/unverified
configuration and reports `physical_isolation_proven_by_sdk=False`. A label or a
freshly computed untrusted digest is insufficient. This verifier receives no cold
RPC credentials, seed, wallet backup or private material.

The public manifest contains a Core-owned identity anchor, explicitly backed-up
addresses, network/activation identity, backup digest, restoration-test reference
and snapshot block identity. It is a bounded public snapshot, not a claim of live
complete cold-wallet balances. Do not infer native PQ watch-only capability from
inherited descriptor interfaces: pinned Core handles Standard PQ ownership through
its native commitment/locator map. This workflow uses public outpoint/transaction
proofs and offline Core signing rather than inventing online native watch-only support.

## Explicit hot-to-cold transfers

Register the externally verified public manifest with `register_custody(...,
authorize=True)`. Provision an exact address allowlist when constructing
`TreasuryService`. The destination must occur in both that allowlist and the verified
manifest. The hot liquidity floor, fee/amount limits, approvals and Core identity
checks apply before authorization. Use separate claim, reserve, construct, fund,
sign, validate and broadcast steps, with the existing explicit mutation guards.

Core verifies the final transaction; durable signed identity precedes submission.
Positive recipient evidence is persisted separately. Missing evidence creates a
reconciliation hold, not an automatic replacement. Retirement/profile changes do
not erase past custody ownership or financial evidence. Treasury transfers never
become customer deposit credits.

## Externally authorized cold-to-hot replenishment

The online service creates an immutable `request_replenishment` envelope identifying
the exact registered hot anchor, amount, fee ceiling, maximum rate, network and
custody manifest. Claim it once and retain the worker capability securely. Move the
public request file to the offline operator through the approved procedure.

On the custody system, independently review/authorize that request and pin the hot
destination allowlist. `OfflineCoreSigner.sign_replenishment` verifies the backup
hash and readiness, selects only eligible manifest inputs, and uses native Core
funded-PSBT processing/finalization. Optional `input_addresses` restrict selection
to an operator-chosen subset; no arbitrary group eligibility is inferred. The result
is a public `TreasuryEnvelope`, serialized with `to_json()`, containing the signed
PSBT and exact request digest. Its private wallet and RPC credentials stay offline.

The online `import_replenishment` checks that digest, all cold input scripts/current
UTXOs, recipient, cold change, actual fees, weight, verification cost and Core policy
acceptance. It reserves every signed input and persists the original signed artifact.
`broadcast_replenishment(..., authorize=True)` submits it once through the qualified
hot-node transport. Confirmation/reorganization reconciliation always refers to the
same transaction; a lost submitted capability may be recovered explicitly for
reconciliation only. Never re-enter mutation steps following a timeout or restart.

Cold-source network fees are recorded separately from received hot funds and from
customer charges. Ordinary24-confirmation customer settlement is unchanged and
does not redefine treasury ownership or absolute finality. Preserve consensus100/
normal-wallet101 coinbase maturity; this signer uses qualified wallet eligibility.
Automatic replenishment/cold transfers remain disabled; no signing daemon, mandatory
external service or automatic cold-to-hot reaction is installed.

## MercaWeave custody considerations

MercaWeave groups eligible post-quantum spending authorization, reducing repeated
signatures/public keys, transaction bytes, potential fees and block-space/congestion
pressure. A custody vault accumulating eligible grouped UTXOs can benefit when those
inputs are spent together into hot-wallet replenishment. Standard PQ and mixed input
workflows remain supported. Funding a MercaWeave destination alone does not compress
the hot wallet's current spending authorization.

Use Core-authenticated group metadata on the offline system to choose compatible
input subsets and evaluate future withdrawal batching/consolidation economics.
Do not treat all MercaWeave addresses as one group or assume every consolidation is
cheaper. Report measured signed transaction size, groups/signatures, verification
cost and fees separately; estimates are not measured savings.

Preserve native group state, issued ranges and recovery evidence before publishing
custody addresses. A seed/stale backup alone does not prove complete group recovery.
Public manifests, permanent SDK identities, native offline backups and restore drills
must stay consistent. Never bypass recovery checks to obtain compression. See the
[exchange MercaWeave guide](MERCAWEAVE.md), comprehensive
[MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md)
and [consolidation guide](CONSOLIDATION.md).
