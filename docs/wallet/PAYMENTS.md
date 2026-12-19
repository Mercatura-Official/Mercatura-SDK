# Independent payments, selection, change and fees

SDK1.0.0-dev / Core1.0.4. Construction, financial approval, input reservation, signing, local/Core validation and submission are separate steps. Native Standard PQ signing keeps private material outside Core. Prefer the qualified controllers over direct low-level storage transitions.

1. Obtain complete current public accounting and explicit recipient/network/amount approvals.
2. Plan eligible inputs with WalletCoinSelector and an approved exact fee budget.
3. Allocate owned branch1 change deliberately, then build a WalletFeePlanner preview.
4. StandardWalletSigner.approve retains the immutable request and reserves inputs. Its returned InputReservation includes the durable claim.
5. Explicitly sign with that original operation and claim. Signed evidence is persisted before return.
6. Separately authorize WalletSubmitter.broadcast with the same operation/claim and shared durable journal.

The [working two-recipient example](../../examples/python_independent_payment.py) exposes preview/sign/broadcast functions and defaults to no financial execution. The [offline example](../../examples/python_independent_offline.py) demonstrates a real native signature over synthetic previous-output evidence without a node; its outputs are not spendable funds. Actual isolated Core spending evidence is recorded in [SDK6.12](../implementation/sdk6/SDK6_12_LIVE_QUALIFICATION.json), [SDK6.13](../implementation/sdk6/SDK6_13_LIVE_QUALIFICATION.json) and [SDK6.14](../implementation/sdk6/SDK6_14_LIVE_QUALIFICATION.json).

Use Amount(integer_base_units), exact RPC decimal conversion and rational FeeRate. Never use binary floating-point money. Standard PQ signatures are3309 bytes and public keys1952 bytes; fees include complete serialized authorization bytes, with no witness discount. FeeSize.effective also respects verification cost, while weight is separately3*stripped+serialized. Do not conflate serialized bytes, weight, effective fee size, verification cost or database counts.

TransactionResources defaults to400000 serialized bytes, separate400000 weight,16000 verification-cost budget and1000 input/output ceilings. Wallet mutation/selection budgets may be tighter. These are application/Core policy constraints, not a claim that arbitrary transactions of that size are standard. Core policy validation remains mandatory before submission. The earlier SDK4 confirmed101012-byte correction remains valid.

SelectionPolicy supports deterministic largest_first(default) or oldest_first and explicit ordered input selection. Default candidate/input/page budgets are4096/128/128. Immature, uncertain, reserved or stale outputs cannot be selected. Planning is not authorization. Concurrent durable reservations exclude duplicate use; a timeout cannot release an uncertain signed/submitted input. Do not change immutable approved details under a reused operation ID.

WalletFeePlanner issues permanent owned change and verifies actual final fees. The caller supplies a bounded fee-aware fixed framing estimate to selection; the final preview rebuilds the complete output set and rejects insufficient inputs or limits. Default relay dust policy uses full output serialization plus the pinned Core148-byte policy spend term, minimum2 base units. That148-byte term is policy, not the actual Standard PQ input size. Small excess fees require explicit `allow_fee_remainder=True`; customer payouts are never silently reduced.

Use configured Core fee quotes or an explicit exact rate. An unavailable historical estimate remains unavailable, with no fabricated fallback. FeeLimits caps absolute fees and effective fee rate; approval binds those limits before signing and Core acceptance rechecks final accounting. Negative totals, mismatched previous amounts/scripts, altered outputs/change/input order or unauthorized fee increases fail closed.

`construct_standard` preserves every caller output and recipient index. Repeated destinations with identical/different amounts remain separate; Core ParseOutputs RPC duplicate-destination rejection is not a consensus uniqueness rule. The qualified ordered raw/PSBT alternative is retained; no silent output merging and no joinpsbts ordering assumption. Supported Standard PQ/MercaWeave recipients are validated against explicit network identity. All independently spent inputs here must be Standard PQ.

Signing requires explicit authorization, authenticated key ownership, complete trusted previous transactions and exact approved domain/network digest. Local verification checks every witness before persistence. Offline signing validates the supplied evidence but cannot establish present chain spendability. A failure after private signing can leave durable quarantined evidence: read/reconcile the original rather than signing again. See [offline PSBT](OFFLINE_PSBT.md), [submission/reorganization recovery](SUBMISSION_RECOVERY.md) and [security/errors](SECURITY_ERRORS.md).

## MercaWeave for payment and batching developers

MercaWeave replaces multiple eligible input authorizations with qualified grouped authorization, potentially reducing large signature overhead, transaction size, verification work, actual fees and congestion. Group-aware UTXO selection, batching and consolidation should compare measured final economics and retain required group recovery records. Arbitrary inputs cannot be treated as eligible, and paying a MercaWeave destination does not shrink this Standard PQ transaction's spending witnesses.

SDK7 GroupCoinSelector, GroupFeePlanner and GroupWalletSigner support independent grouped/mixed inputs and Standard-only dispatch. Standard APIs above retain their original behavior. Choose explicit policies and fee/resource limits; never regroup/rebuild/split an ambiguous original. Shared group compromise can affect associated funds, so retain complete encrypted backups and independently current issuance/financial records before seeking savings. Existing SDK4 Core-backed batching/consolidation remains supported. See [group payments and exact comparisons](../mercaweave/PAYMENTS_FEES.md), [comprehensive MercaWeave guidance](../native/MERCAWEAVE.md) and the [specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
