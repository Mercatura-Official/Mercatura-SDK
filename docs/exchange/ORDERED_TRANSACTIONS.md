# Ordered exchange transaction construction

The pinned Core's ParseOutputs RPC parser rejects repeated decoded destinations.
This affects createrawtransaction, createpsbt, walletcreatefundedpsbt and wallet send
constructors. It is an RPC construction restriction, **not a destination-uniqueness
consensus rule**. Core funding of an existing unsigned wire transaction preserves
separate recipient outputs, and qualified raw/PSBT signing and validation can accept
them. SDK4.8 qualifies that path without changing Core or the historical SDK2 baseline.

Use `TransactionClient.construct_ordered(inputs, outputs)` with an ordered tuple of
TransactionOutput values. The reusable primitive lives in mercatura.transactions,
outside exchange-specific abstractions. `ordered_unsigned(network, inputs, outputs)`
encodes only the native unsigned wire container; it implements no ownership signatures,
private-key handling or consensus engine. Core decoding independently correlates its
hash, bytes and output order. The existing SDK3 RPC constructors retain their old
repeated-destination rejection; callers choose the new ordered interface explicitly.

Every caller output remains separate, including equal destination/amount pairs and
different amounts to the same destination. No deduplication, address-case trick,
silent merge, fee deduction or automatic transaction splitting occurs. Inputs are
unique unsigned non-coinbase outpoints with explicit sequences. Bounds are 1000
inputs/outputs and the existing transaction byte/monetary limits. Use an explicit
qualified network profile and Core identity; construction does not authorize spending.

## Qualified Core-backed paths

1. Construct ordered unsigned bytes and decode through Core.
2. Explicitly fund through the existing SDK3 `fund` interface. Verify every recipient,
   exact fee, input selection, change script and change position. Exchange callers
   must separately own durable input/fund reservations; a raw primitive does not
   reserve coins or authorize a customer withdrawal.
3. Sign directly with Core, or call `psbt_convert(funded.transaction.raw, limits=...,
   operation_id=..., authorize=True)`. Conversion forbids existing signatures.
4. The PSBT path uses Core converttopsbt, followed by journal-backed walletprocesspsbt
   with `sign=False` and `finalize=False` to populate qualified input metadata. This
   stage does not sign. Independently checked prevout amounts/scripts must match Core;
   missing metadata is not guessed or replaced with zero.
5. Process signing explicitly with SDK3 `psbt_process`, then finalize/extract through
   Core. Partial processing and finalization are distinct; do not treat an intermediate
   complete flag as proof of a final transaction.
6. Call `verify_ordered_outputs(final_transaction, original_outputs, funded=funded,
   change=approved_change, limits=limits)`. It verifies exact unsigned identity,
   inputs/order/locktime/version, recipient amounts/order, change and fee limits,
   returning each original caller output's exact final vout index. Repeated outputs
   remain individually mapped. Incorrect change indexes or changed amounts fail.
7. Run current Core acceptance/resource/fee checks, persist signed bytes, transaction
   identity and withdrawal mapping, then broadcast only under explicit authorization
   and the durable submission journal. The helper is accounting verification, not
   cryptographic validation or a promise of future confirmation.

The [isolated qualification example](../../scripts/sdk4_ordered_qualify.py) demonstrates
identical outputs, unequal repeated amounts, several repeated destinations, mixed
address/input schemes and change at beginning/middle/end. It uses synthetic funds in
an owned regtest node with public networking disabled. Both raw and PSBT broadcasts
are mined and confirmed. Never point development qualification at a user's existing
node, wallet or blockchain data.

Do not use joinpsbts for caller-output ordering: it shuffles input/output positions.
Combining PSBT authorization for an existing identical transaction is not ordered
construction. No standalone transaction utility is required or qualified here.
Fund/sign/broadcast remain explicit one-shot stages. A lost reply or missing local
completion never permits blind recreation, another batch or automatic financial retry.
Use the [withdrawal lifecycle](WITHDRAWALS.md) and controlled reconciliation instead.

## MercaWeave for exchange batch implementers

MercaWeave groups eligible post-quantum spending authorizations so related inputs can
share expensive signature/public-key overhead. An exchange can reduce transaction
fees, block-space consumption and congestion pressure by combining economical,
authenticated input groups with output-preserving batches. Repeated customer
destinations do not need to be merged to gain those savings.

The ordered primitive supports Standard PQ and MercaWeave recipients together, and
Core remains the authority for mixed spending inputs and grouped authorization.
Use Core-qualified group information for UTXO selection. Arbitrary MercaWeave inputs
need not share a group, and paying a MercaWeave output does not compress unrelated
inputs in the current transaction. Larger batches and grouped inputs remain subject
to actual serialized size, verification cost, fees and standardness; ordering alone
does not prove an economical batch.

Preserve group state and issued ranges in backups before distributing addresses or
issuing grouped change. Recovery/authentication/catch-up readiness and exact financial
limits take precedence over compression. Distinguish witness authorization savings,
whole-transaction size and actual fee savings; SDK4.11 supplies qualified measurements.
See [MercaWeave](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md) and
[allocation safety](ADDRESSES.md). No native cryptographic SDK implementation is used.
