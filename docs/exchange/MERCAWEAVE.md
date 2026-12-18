# MercaWeave optimization for exchange operators

MercaWeave is Mercatura's native grouped post-quantum authorization. Eligible inputs
with an authenticated common group can share one ML-DSA authorization instead of
repeating a signature and public key per input. For exchanges accumulating many
deposit UTXOs, this can reduce signature overhead, actual network fees, full serialized
block space and congestion pressure. Core performs all cryptography and consensus
validation; the SDK neither derives keys nor implements a native signing engine.

Use MercaWeave deposit allocation for suitable high-volume accounts, preserve Core's
group metadata with allocations, and consider group-aware withdrawal batches or
consolidation. Standard PQ remains fully supported. Paying a MercaWeave destination
does not compress unrelated spending inputs in the current transaction. Arbitrary
MercaWeave inputs need not share a group, even when they come from one wallet.

## Safe operational previews

`MercaWeaveOptimizer(registry, wallet_alias).inventory()` groups eligible unlocked,
confirmed, spendable Core-owned UTXOs using authenticated wallet group information.
It excludes local reservations, locked/immature/unsafe outputs and requires current
identity, accounting, signer and backup/recovery evidence. It does not unlock wallets.
An unavailable group proof fails closed rather than generating a grouping prediction.
Public group identifiers and input records are hidden from ordinary representations;
keep exported inventory private to avoid leaking wallet relationships.

`plan_inputs(amount, maximum_fee=...)` compares bounded greedy/group candidates and
returns an immutable input/estimate preview. It creates no claim or reservation and
grants no financial authorization. A subsequent financial operation must still pass
fresh reconciliation and the common durable withdrawal/treasury lifecycle. The plan
does not claim global optimality. It can prefer a large Standard PQ input over several
grouped inputs when that has lower estimated overhead.

`consolidation_candidates()` identifies economically useful eligible groups with at
least two inputs. It is a preview only. Actual consolidation is separately authorized
under SDK4.12; sweeping is disabled by default. Consolidation must not change customer
deposit accounting or consume withdrawal reservations.

## Measure the complete transaction

Standard PQ witness overhead is5268 bytes per input. A MercaWeave group uses5301
bytes plus39 for each additional member. These numbers exclude input/output/container
bytes. One grouped input has33 more witness bytes than one Standard PQ input, so
grouping is not an unconditional preference. Change, fee rounding, input amounts,
verification cost, urgency and relay policy also affect the result.

For a measured19-input synthetic matched workload, complete Standard PQ serialization
was101012 bytes with19 signatures,76 verification-cost units and102 fee base units.
MercaWeave was6923 bytes with one signature/group,23 cost units and7 fee base units.
Both transactions were confirmed by isolated pinned Core. This is qualified workload
evidence, not a promise of future savings or production throughput. The benchmark
register distinguishes authorization-witness savings, full size, cost and actual fees.

`FeeManager.measure_signed` uses Core acceptance and public witness structure to
measure a final signed candidate. It does not itself broadcast or prove payment.
`compare_fee_outcomes` labels estimated versus measured comparisons and preserves
zero/negative savings. Core's full-byte fee accounting has no witness discount;
conventional weight remains a separate standardness check. Do not advertise savings
derived from conventional virtual size as actual fee savings.

The [isolated workload qualification](../../scripts/sdk4_mercaweave_qualify.py) measures
matched1/2/8/64-input fragmented-UTXO workloads and reuses the verified19-input record.
Synthetic fragments originate from a controlled funding transaction; timing is local
diagnostic evidence, not exchange-arrival-rate or service-level qualification. Mixed
Standard PQ/MercaWeave input/output interoperability is separately qualified by the
[ordered raw/PSBT fixture](../../scripts/sdk4_ordered_qualify.py).

## Backup, recovery and compatibility limits

Back up native group state and issued ranges before distributing addresses. A seed
or stale wallet copy alone does not prove complete group accounting or prevent range
reuse. Restore/rescan, authentication and catch-up gates remain mandatory. Never bypass
them for compression or fee reduction. Keep SDK associations, Core wallet backups and
external ledger receipts together in recovery procedures, while keeping cold private
material outside online exchange services.

Core1.0.4 wallet-owned authenticated group interfaces are the qualified authority.
External/watch-only information that cannot establish eligibility is insufficient.
The optimizer examines at most 1000 UTXO candidates per observation and labels each
group with `candidate_view_complete`. An incomplete view is a candidate subset, not
a wallet-wide inventory or proof of global optimality. Plans carry the same flag in
`estimates`; insufficient candidates reject the plan without changing funds. It
fails closed on pruned/incomplete accounting or exceeded operation limits. Group-aware change is not silently
issued during funding; the current common workflow uses the registered owned Standard
PQ change anchor. No independent native custody or MercaWeave cryptography is provided.

MercaWeave does not change the ordinary24-confirmation settlement recommendation,
Proof-of-Work reorganization risk or the100/101 coinbase distinction. See the complete
[MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md),
[fee guide](FEES.md), [batching guide](BATCHING.md) and [allocation guide](ADDRESSES.md).
