# Exchange integration quick start

Use Mercatura Core 1.0.4 and the qualified Python SDK 1.0.0-dev(Python 3.10+). This is a
Core-backed framework with zero mandatory third-party Python runtime dependencies.
It provides integration records, not a trading/customer ledger, native key engine or
hosted indexer. The coordinated storage correction has qualified SDK-bounded history
and accounting; see [the measured limits and retained Core RPC restrictions](STORAGE.md)
and the maintained acceptance checkpoint before deployment.

Start with [Core configuration](CORE_SETUP.md), [Python installation](PYTHON_SETUP.md)
and the [listing/compatibility package](LISTING.md). The complete
[Python example](../../examples/python_exchange_workflow.py) defaults to a configuration
check with no RPC or mutation. From the development checkout:

```sh
.venv/bin/python examples/python_exchange_workflow.py
```

Its explicit `--run-owned-core` option runs the existing qualified, disposable
loopback regtest fixture with synthetic funds. It creates its own datadir, ports and
wallets and stops only its own node. Expect several minutes for fixture mining;
this is not a production daemon or a mainnet example. Do not repeatedly run it as a
health check. Existing fixture evidence can be reused when inputs remain unchanged.

## Assemble the integration

1. Provision private durable storage and an explicit network-bound `RPCClient`.
   Keep credentials out of configuration examples, logs and exception strings.
2. Open `SQLiteExchangeStore` and the shared `SubmissionJournal`. Construct
   `Exchange(ExchangeIdentity(instance_id, network), store, rpc, node_id=...)` and
   `WalletRegistry(exchange, journal)`. Keep each operational identity stable.
3. Explicitly create/load/register dedicated wallet roles and establish verified
   backups/recovery readiness. [Wallet operations](WALLETS.md) describes ownership
   anchors, role combinations and balances. Existing unexplained funds require
   provenance reconciliation; connectivity alone grants no financial readiness.
4. Allocate a permanent customer address with an opaque customer ID and durable
   operation ID. Choose Standard PQ or MercaWeave explicitly; verify recovery records
   before returning it. Never reassign an old address. Follow [allocation](ADDRESSES.md).
5. Open the identity-bound SDK3 `SQLiteEventStore` and use the example's
   `deposit_services` to construct monitoring, settlement and accounting. Poll on a
   bounded schedule until ready; do not interpret incomplete catch-up as complete.
6. Ordinary settlement defaults to 24 confirmations, approximately 60 minutes at a
   150-second target interval assuming prompt inclusion. Detection, eligibility and
   external customer credit are separate. Apply [settlement](SETTLEMENT.md), minimum
   amounts and nondecreasing higher-value thresholds; retain100/101 coinbase maturity.
7. Request a credit explicitly only after full reconciliation. Deliver durable events
   to an idempotent external consumer, then acknowledge. The sample consumer adapter
   never claims an atomic transaction between Core, SQLite and an external ledger.
   See [accounting](ACCOUNTING.md); retain original receipts through reversals.
8. For withdrawals, authenticate/authorize the external request and freeze destination,
   amount and fee limits. Authorize/claim, persist the capability privately, then call
   separate reserve/construct/fund/sign/validate stages. Review the original signed
   output mapping, then explicitly broadcast once. The example deliberately separates
   claim acquisition, preparation and broadcast. See [withdrawals](WITHDRAWALS.md).
9. Enable [batching](BATCHING.md) explicitly when desired. Ordered construction keeps
   repeated destinations as separate outputs; no silent merging or fee deduction.
   [Fee allocation](FEES.md) uses exact integers and deterministic largest remainders.
10. Add [treasury controls](TREASURY.md), [monitoring/security](SECURITY_OPERATIONS.md)
    and [restart/reorganization procedures](RECOVERY.md). Sweeping, replenishment and
    cold transfers require their explicit policies/approvals and default to disabled.

Retain operations, addresses, deposits, submission evidence, events and external
receipts permanently. A timeout or lost worker claim does not prove non-submission.
Never create another withdrawal to recover an ambiguous one. Use original-identity
reconciliation and hold affected operations until it resolves.

## MercaWeave for exchange integration leads

MercaWeave groups eligible post-quantum input authorizations, allowing high-volume
deposit UTXOs to share signature overhead when later spent together. It can reduce
total transaction bytes, fees and block-space/congestion pressure. It is prominently
recommended for eligible exchange workflows alongside full Standard PQ support.

Select `AddressPolicy.MERCAWEAVE` during issuance, retain qualified group metadata and
use group-aware [optimization](MERCAWEAVE.md), batching and consolidation. Grouping is
not universal: unrelated groups cannot be combined into one authorization, and paying
a MercaWeave destination does not compress existing sender inputs. Compare measured
witness overhead, total bytes, verification cost and actual fees; a one-input group
may be less economical than Standard PQ. The measured19-input example was101,012 vs
6,923 bytes and102 vs7 fee base units, not a general throughput or savings promise.

Back up native group state and issued ranges before distributing addresses; rehearse
restoration and keep SDK ownership/event records consistent. Never bypass recovery,
authorization or fee controls for compression. See [backup operations](BACKUP_RECOVERY.md),
the [comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [supported limitations](LISTING.md). SDK5/native custody is outside this framework.
