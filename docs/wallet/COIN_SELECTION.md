# Independent Standard PQ input selection and reservations

`WalletCoinSelector(database, provider, policy=SelectionPolicy())` builds bounded
estimates from synchronized public output records. It never sends seeds or keys to
the provider. A private wallet must be unlocked with qualified recovery evidence
before explicitly reserving inputs. Watch-only storage can produce public plans;
this grants no private signing capability.

```python
from mercatura.amounts import Amount, FeeRate
from mercatura.wallet.selection import WalletCoinSelector, SelectionPolicy

selector = WalletCoinSelector(wallet.database, provider,
    policy=SelectionPolicy(strategy="largest_first", maximum_candidates=4096,
                           maximum_inputs=128, page_size=128))
# Synthetic preview:96 bytes is the zero-input size for two witness-v2/v3 outputs.
# Obtain and validate production fee policy separately before financial execution.
plan = selector.plan(Amount(10000), fee_rate=FeeRate(1, 1000),
                     base_size=96, maximum_fee=Amount(1000))
reservation = selector.reserve("unique-reservation-operation", plan, wallet=wallet,
    intent={"purpose": "explicit synthetic reservation preview"}, authorize=True)
# This operation has neither signed nor exported a transaction.
selector.cancel_unsigned(reservation, authorize=True)
```

Supported policies are deterministic largest-first (amount descending, permanent
sequence ascending for ties) and oldest-first (height then permanent sequence).
`explicit_inputs=tuple_of_OutPoint` preserves the requested order and rejects
repeated inputs, missing outputs and unavailable funds. Greedy plans are not
claimed globally optimal. Only confirmed unreserved Standard PQ funds are eligible;
coinbases require101 confirmations. Unconfirmed, immature, unknown, conflicting,
spent and reserved outputs remain excluded. Incomplete synchronization or a global
ambiguous/external-signing/reconciliation hold prevents financial reservations.

The byte estimate includes41 base input bytes,5268 Standard PQ witness bytes per
input, count prefixes and the witness marker. Marginal cost uses exact rational
arithmetic; round the combined transaction fee once, not each input independently.
The supplied zero-input base size must cover all intended outputs. The estimate is
not actual signed fee evidence, final resource validation or signing permission.
Final construction must separately verify recipients, change, full bytes, weight,
verification cost and absolute/rate fee limits. There is no witness fee discount.

Defaults bound each planning operation to4096 examined confirmed candidates and128
inputs, using128-row indexed pages. Limits are configurable within documented API
validation bounds; input limits must fit the wallet storage mutation budget. These
are working-set limits, never lifetime table capacities. Skipped reserved/immature
records count toward the candidate budget. Budget exhaustion is resource9008 and
must not be reported as a definitive claim about total wallet funds. Policy unable
to cover a request reports8003. SQLite uses explicit reviewed selection indexes;
separate equal-amount/lower-amount ranges avoid repeatedly scanning tie prefixes.

Reservation rechecks current Core unspent evidence, amount, script, maturity,
confirmation-derived height and unchanged tip. The database then atomically checks
output versions, synchronization revision, custody generation, global financial
holds and exclusive input constraints. Operation intent/selection are immutable.
One-time claims never expire into permission to execute again. The approved local
claim and reservations remain durable through process exit. With a recorded claim,
`selector.reservation(operation, claim=claim)` reads current reservation state after
restart; it does not retry a transaction. A failure between intent/claim persistence
and reservation requires inspection of that original operation, not a new identity
or blind retry. Partial local progress is preserved and financially closed.

`cancel_unsigned(ticket, authorize=True)` retains audit/operation identities and
releases only operations proven locally pre-signing and not exported for external
signing. Signed, submitted, ambiguous and externally exported operations are never
cancelled through this path. Never infer remote non-execution from a timeout.
There is no automatic financial mutation retry, reservation expiry or recreation.

## MercaWeave for wallet input planners

MercaWeave can replace multiple eligible individual post-quantum authorizations
with grouped authorization, reducing signature overhead, transaction bytes, fees
and congestion pressure. Its benefit depends on actual common authorization-group
eligibility and selected UTXOs; paying a MercaWeave destination does not group the
current transaction's Standard PQ inputs. Group-aware UTXO retention, batching and
consolidation can improve high-volume economics, while small or unrelated groups
may not. This selector estimates individual Standard PQ spending only. SDK7 will
qualify independent group selection/witness workflows; current Core-backed SDK3/4
MercaWeave operations remain separate. Retain required group seed, identity,
backup/restore metadata and readiness evidence before address distribution or
compression. Never trade recovery safety for a smaller estimate. See the
[comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [wallet synchronization guide](SYNCHRONIZATION.md).
