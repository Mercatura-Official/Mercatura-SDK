# Independent Standard PQ fees and change

All amounts use integer base units (100 per MCA). `FeeRate` is an exact rational
rate in base units per byte. Round the combined fee upward once. Standard PQ
witnesses contribute5268 bytes per input plus the transaction marker. This is not
Bitcoin witness-discount accounting: fees use full serialized bytes. Serialized
bytes, weight, verification units and effective fee size remain distinct guards.

```python
from mercatura.amounts import Amount, FeeLimits, FeeRate
from mercatura.wallet.fees import WalletFeePlanner

planner = WalletFeePlanner(wallet)
change = planner.issue_change("persistent-change-operation", authorize=True)
# Issuance invalidates synchronization readiness. Complete bounded monitoring
# before selecting/reserving live funds; retain this operation across restart.
# selection: explicit ready SelectionPlan; recipients: original output tuple.
limits = FeeLimits(Amount(1000), FeeRate(1, 100))
preview = planner.preview(selection, recipients, change=change, limits=limits)
```

`WalletFeePlanner.preview(selection, recipients, *, change, limits, **options)`
requires a permanent owned derived change record on branch1. Another wallet's record,
a receive-branch address or an unknown key cannot establish change ownership.
`issue_change(operation, *, account=0, authorize=False)` reuses durable branch1
issuance and rejects missing authorization/locked custody. Repeating the same
operation returns the same record; interruptions never roll indexes backward.
An issued address remains retained even if later funding fails. Complete the fresh
address's bounded discovery horizon before live input reservation. Wallet recovery
must preserve change metadata as well as private material.

The pure lower-level `fund_standard(network, selection, recipients, *,
change_address, limits, dust_rate=FeeRate(1,1000), change_position=None, locktime=0,
allow_fee_remainder=False, resources=None, sequences=None)` requires caller-trusted selection data
and explicit network. It computes exact Standard PQ signed size and outputs.
Its arbitrary proposed change address is not ownership evidence; use the wallet
planner for that proof. Recipient amounts/order/repeated outputs stay unchanged.
Optional explicit input sequences preserve approved uint32 values.
Change pays the residual after network fees. A sub-dust residual becomes extra fee
only with explicit `allow_fee_remainder=True` and within both absolute and rate
limits. No recipient fee deduction or automatic financial retry exists.

The pinned Core dust formula is `max(2, ceil(dust_rate * (output_bytes + 148)))`.
For witness-v2/v3 outputs this uses191 bytes and defaults to2 base units. Core's148
is its policy future-input estimate; it is not the actual Standard PQ input size.
Dust is relay/wallet policy, not a consensus prohibition. Operators must supply the
known configured dust relay rate for custom nodes: the qualified RPC does not expose
that option. Final Core acceptance still must be checked; do not invent a getter or
silently adjust a rejected transaction. The default is qualified against pinned
Core source and the owned fixture's default options.

`CoreBlockchainProvider.fee_quote(serialized_bytes, verification_cost, *, limits,
confirmation_target=6, rate=None)` reuses SDK4's qualified fee estimator. It verifies
network/version, node synchronization and unchanged tip, applies current relay and
mempool minimums, and rejects rates exceeding explicit limits. An unavailable Core
historical estimate stays unavailable; choose an explicit authorized rate or defer
preparation. No automatic fallback changes financial policy. The isolated live
fixture qualified the unavailable-history path and a positive explicit-rate quote;
a positive historical estimator response is separately covered by synthetic RPC
tests. Fee-estimation confirmation target6 is unrelated to exchange settlement24
or coinbase maturity100/101.

`preview.encoded_fee` is the fee implied by selected input amounts and funded
outputs, not proof of payment. `required_fee` is the target rate's rounded estimate.
`verify_signed_fees(preview, raw)` verifies unchanged inputs/sequence/locktime,
recipients/change, fixed Standard PQ witness lengths, actual full-byte size and fee
limits. It requires trusted previous-output amounts in the selection. It does not
validate signatures, prove chain membership or authorize broadcast. Run independent
cryptographic/ownership verification and current Core acceptance before submission.
Changing fees after immutable signing approval requires a new explicit approval;
never rebuild an ambiguously submitted payment. A strict maximum actual rate must
allow any intended integer rounding: encoded fee divided by full bytes can slightly
exceed the unrounded target rate.

## MercaWeave economics for wallet fee planners

MercaWeave groups eligible post-quantum authorizations and can reduce signature
bytes, actual transaction fees, block-space use and congestion. A transfer to a
MercaWeave address alone does not compress its current Standard PQ spending inputs.
Input group membership, group-aware UTXO management and batching/consolidation drive
the benefit; unrelated or small groups may offer little saving. This planner's
spending estimates are Standard PQ only. Mixed witness-v2/v3 recipients are supported;
independent grouped/mixed-input spending and estimates are SDK7 work. Qualified
Core-backed SDK3/4 MercaWeave workflows remain available separately. Keep required
group backup, recovery and address-distribution evidence; an attractive fee estimate
never permits bypassing those controls. Compare actual validated final transactions
for measured savings, distinct from witness, total-size and verification savings.
See the [comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[input selection](COIN_SELECTION.md) and [transaction containers](TRANSACTION_CONTAINERS.md).
