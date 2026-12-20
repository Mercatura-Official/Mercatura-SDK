# SDK9.12 merchant integration

Merchant controllers implement the accepted SDK8 invoice, receipt, settlement,
handling, refund, treasury, consolidation, processor and application-access behavior
in TypeScript. They reuse existing qualified RPC, native wallet, SQLite, exchange,
transaction, PSBT and durable event components. Authenticated webhook delivery has
its own SDK9.13 acceptance gate. No Python runtime is required by the package or
the recorded installed applications.

The public interfaces and exact signatures are in `SDK9_API_INVENTORY.json`.
`SDK9_12_QUALIFICATION.json`, `SDK9_12_PACKAGE_QUALIFICATION.json` and
`SDK9_12_IMPLEMENTATION_SNAPSHOT.json` bind source, package and evidence digests.
Fifty-five accepted Python declarations map to these merchant implementations;
the fifteen webhook declarations remain assigned to SDK9.13. See the
[merchant guide](../../guides/typescript/merchant.md) and
[safe executable policy example](../../../examples/typescript/merchant-policy.mjs).

Qualification passed 81 unique merchant cases in two source and four independently
installed runtime/module contexts:162 source executions,324 installed executions
and8 import/declaration checks. Thirty-nine adjacent existing exchange/event cases
passed. The120-module package contains487 exact inventoried files,360 runtime
exports,178 explicit type exports and240 declaration files. There are no new npm
runtime dependencies or native/backend rebuilds.

Generated qualification independently exercised128 exact ledger scenarios and512
financial observations on each pinned Node runtime, including integers beyond
JavaScript's safe-number range. Each runtime's128 generated URI requests were
checked against the retained unchanged pinned Core Qt parser adapter. Raw Qt
PrettyDecoded reserved escapes remain in the evidence; the semantic text comparison
preserves the existing documented Python behavior. Destinations and exact amounts
are compared without alteration. No Core parser change or rebuild was required.

Two independent-process refund races passed, one per pinned runtime. Each retained
exactly one60-unit authorization, rejected the competing authorization through an
established financial/resource guard, reserved60units, left40available and sent no
transaction. This preserves the accepted concurrency contract; shared accounting
resource exclusion can precede the eventual budget-overflow check.

Actual installed regtest execution passed31 stages in34 preserved attempts. It
covered Standard PQ and MercaWeave receiving, immutable invoices and idempotency,
partial/excess/expired/late accounting, configurable settlement and confirmation
loss with the receipt block still active, independent merchants, durable event
replay, watch-only monitoring, partial/full refunds, repeated-destination payouts,
group-aware consolidation and offline cold PSBT handoffs. An actual restored cold
wallet independently recognized the same394-unit final balance as its original.
The key-free gateway recognized100Standard PQ and100MercaWeave units without
opening the owner wallet or receiving a private handle.

The first refund deliberately lost the successful Core response. The SDK preserved
and recovered the original transaction after one actual send. A subsequent harness
field-name error was resumed through the original recovery claim with zero new
sends, signatures or replacement payments. All original signed evidence remains
in Git-ignored persistent qualification storage.

An independent read-only audit established:

```text
15,002 received = 13,209 merchant hot + 394 cold
                + 1,002 retained invoice receipts
                + 350 external refunds/payouts + 47 operation fees
difference = 0 base units
```

The47units cover the seven signed merchant financial transactions; synthetic
faucet-funding transaction fees are separate. Nine financial operation records
include two payout members sharing one signed batch transaction. Those members
must not be counted as separately signed transactions.

The existing mature chains were reused at height164 and ended at178. Only14 blocks
needed by new confirmation/financial gates were generated. Both owned nodes are
stopped, the cold node remained disconnected and all three retained earlier
offline inputs remained unspent. Core source/binaries, native provenance, frozen
specifications, historical validators and accepted Python sources remain unchanged.
The110 frozen hashes and existing3,840 historical checks are reused on matching
inputs; the792 accepted Python source/wheel cases were not unnecessarily repeated.

All failed attempts remain visible:14 failures among621 physical unit-test
occurrences,11 strict diagnostics across three initial build attempts, four
initial concurrency-harness failures, one initial Qt-oracle comparison, three
live-harness failures and one initial read-only audit failure. These are not
additional unique coverage. Current final gates pass with no skipped or cancelled
unit cases. The two implementation corrections were explicit-null policy
validation and reuse of the established withdrawal DAO; their reproduction,
focused corrections and complete regressions are recorded.

Application grants preserve per-call revocation, original spending-policy matching
and explicit financial authorization. SDK8-ACCESS-001 remains enforced: watch-only
and noncustodial READ facades reject private refund, payout, treasury and group
planner services. Shared source high-water advancement closes stale readiness
until all affected controllers catch up. Events never authorize financial work.

MercaWeave savings require eligible shared authorization and actual transaction
structure. The recorded consolidation used one Standard PQ and two MercaWeave
inputs, with a hypothetical same-count Standard PQ comparison; this is no universal
savings or global-optimum claim. Retain group distribution, retirement, full
backups, issuance freshness and recovery evidence. Keep Standard PQ as the separate
authorization alternative and never group across unauthorized custody/merchant
boundaries.

Merchant settlement remains6 configurable confirmations and exchange settlement24.
Ordinary confirmations are not guaranteed finality. Existing Linux/platform,
production and release restrictions, SDK3-BUILD-001, coinbase100/101 distinction,
ordered repeated destinations, SDK4-HISTORY-001, Node24 exit-allocation diagnostic
and the Python concurrent portable-group-export restriction remain documented.
No SDK11 or public publication is included. Acceptance weight is recorded only
after committing, pushing and directly verifying authoritative synchronization.
