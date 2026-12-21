# Mercatura Python SDK

Distribution: `mercatura-sdk`. Import: `mercatura`. Requires Python 3.10+.
Original SDK code is MIT licensed. There are no third-party runtime dependencies.

The SDK provides explicit network profiles, exact amounts, Core RPC and blockchain
access, Standard PQ and MercaWeave wallets, and exchange and merchant integration.
Importing requires no Core installation, credentials or native library, and starts
no connections or background workers. Native wallet operations require the
qualified libmercatura library.

Root `VERSION` is the authoritative distribution version. The distribution and
the `mercatura.__version__` export both report 1.0.1 in this maintenance candidate.

With the qualified build artifact available in a local wheelhouse:

```sh
export PIP_CONFIG_FILE=/dev/null
.venv/bin/python -m pip install --no-index --no-deps --require-hashes --find-links=/path/to/wheelhouse -r packaging/python-build-requirements.txt
SDK_WHEEL_BUILD=$(mktemp -d)
.venv/bin/python scripts/sdk_python_wheel_validate.py --stage "$SDK_WHEEL_BUILD/source"
.venv/bin/python -m pip wheel --no-index --no-build-isolation --no-deps "$SDK_WHEEL_BUILD/source" -w "$SDK_WHEEL_BUILD/dist"
.venv/bin/python scripts/sdk_python_wheel_validate.py "$SDK_WHEEL_BUILD/dist/"*.whl
```

Run these commands from the repository root. Build tools are development-only.
Use the platform scope in the repository compatibility matrix. Install the
verified wheel into an isolated consumer environment with `--no-index --no-deps`.

Select profiles with `network_parameters("regtest")`; there is no default network.
`verify_identity` checks supplied RPC chain and genesis evidence; it makes no RPC
calls and does not establish synchronization or financial readiness. Custom signet
profiles require exact challenge evidence. Regtest supports the pinned default,
MercaHash V2 and mining-stress genesis configurations with consistent activation
settings. Unsupported activation overrides are rejected. Policy defaults remain
separate from consensus constants in `PROTOCOL`. The isolated SDK node uses
explicit port 29776; the protocol regtest RPC default remains 27773.

`Amount(123)` means 123 base units; `Amount.parse("1.23")` is explicit MCA
parsing. RPC parsing is separate and preserves exact decimal tokens. `FeeLimits`
requires explicit absolute and rational rate limits; no spending defaults exist.

`mercatura.errors` provides stable SDK codes, separate Core codes and execution
state metadata. Remote messages are omitted from diagnostic serialization.
Retry metadata requires explicit read-only classification and never performs a
retry. Ambiguous financial errors require reconciliation.

`mercatura.rpc.JSONRPCCodec` encodes bounded JSON-RPC 2.0 and correlates replies.
It accepts exact `Amount`/`Decimal` values and rejects floats, duplicate keys and
nonstandard numbers. Batch codec support does not authorize mutation batching;
execution policy belongs to the subsequent RPC client. HTTP transport and verified RPC client are available.

`Endpoint` requires a network profile. Credentials are separate lazy providers,
never URL components. `private_tunnel=True` is an explicit application assertion
that nonloopback plaintext travels through an externally secured private tunnel.
TLS uses certificate and hostname verification with optional private CA trust.
Cookie authentication is qualified only on POSIX; other platforms fail closed
until ACL checks are qualified. Static/environment/application providers remain
available. Credential rotation does not authorize request replay.

`HTTPTransport` uses a bounded pool, never retries requests or follows redirects,
and never changes origin. Close it explicitly or use a context manager. Cancellation
and connection failure after transmission leave execution ambiguous.

Socket timeouts bound inactivity. On an established socket, the monotonic total
deadline interrupts buffered reads and network identity verification. The operating
system resolver and application-provided credentials still have their own blocking
and cancellation behavior. After possible dispatch, a timeout leaves the outcome
ambiguous and financial submission requires reconciliation. Idle connections
expire on subsequent pool acquisition. Python runtime qualification covers the
recorded Linux environment.

`RPCClient` verifies chain, genesis and Core 1.0.4 before application RPCs on each
new connection. `READY`, synchronization and financial readiness are separate.
Read-only retries are bounded; raw unknown/financial mutations remain unavailable.
Use the explicitly authorized journal-backed transaction workflows. Qualified admin mutations
require `authorize_mutation=True`. Closing a wallet-scoped client preserves parent
resources. Node synchronization is a cached observation, not an atomic live snapshot.

Read-only regtest smoke (explicit local cookie path and port):

```sh
.venv/bin/python scripts/sdk_rpc_smoke.py --network regtest --rpc-port 29776 --cookie /path/to/regtest/.cookie
```

`TypedRPC` supplies validated chain/network/header/UTXO/wallet response models and
explicit request types. Additional fields are preserved; missing, null and invalid
values remain distinct. `TypedCall[T]` lets later interfaces share the execution
gate with their own decoder; it does not qualify arbitrary custom models.
The 160-entry Core catalogue is metadata, not a promise that every method is an
operational SDK API. Hidden methods are excluded and unknown execution fails closed.
Wallet-required calls require explicit wallet scope, including low-level calls.
Runtime method registration, wallet availability and financial readiness are separate.

Schema tooling uses development-only pins in `packaging/python-schema-requirements.txt`.
Run `scripts/sdk_schema_qualify.py` offline after installing qualified artifacts.

`mercatura.blockchain.BlockchainClient` provides chain inspection, raw/decoded
blocks, statistics, emission and checked confirmation observations. Block-range
iteration is bounded and client-side. Multi-call tip checks detect observed chain
changes but are not atomic snapshots or finality guarantees. Historical availability
is reported with chain context; an expected body is not proof it remains retrievable.
Emission RPC values use integer base units and remain Core-authoritative.

Large-block readers can explicitly set `RPCClient(max_response_bytes=...)` to a
finite platform-sized budget above the ordinary 64 MiB response default. This
changes resource authorization, not consensus limits; callers must provision memory
for JSON and decoded copies. Large scheduled block sizes are not runtime qualified.

`mercatura.addresses` encodes/decodes Standard PQ witness-v2 and MercaWeave
witness-v3 Bech32m addresses. Network context is explicit; shared testnet/signet
formats do not prove identity. Address validity does not establish ownership,
activation or spendability. Encoding attribution is included in the distribution.

`mercatura.blockchain.utxo` provides canonical outpoints, source-aware observations,
bounded wallet enumeration and explicit Core scanning. Missing `gettxout` results
remain UNKNOWN. Coinbase candidate maturity is separate from Core wallet selection:
the pinned wallet keeps an additional confirmation, and SDK wallet eligibility
uses Core's normal selection results. Unknown, locked and immature observations are
not eligible spending authorizations. Totals describe observed value, not available
balance. Scan start/abort is explicit and never automatically retried; use a separate
client for concurrent scan control. Enumeration raises on overflow rather than
silently truncating or inventing server pagination.

`mercatura.transactions.TransactionClient` keeps construction, funding, signing,
policy testing and broadcasting separate. Pass exact `Amount` values, network-bound
`Address` objects, explicit change addresses, rational `FeeRate`, `FeeLimits`, a
private local `SubmissionJournal` and unique operation IDs. Funding, signing and
broadcast require `authorize=True`; no workflow automatically retries these calls.
Core performs signing and cryptographic validation. A partial signature or successful
policy test is not confirmation. Transaction IDs and witness IDs are distinct.
Raw bytes are independently correlated with Core's decoded container and hashes.
PSBT creation, inspection, funding, processing and finalization are separate APIs.

Store the submission journal in a dedicated owner-only directory on a local
filesystem that honors SQLite FULL synchronization. Signed bytes and identities are
committed before broadcast. Retain and protect this database as financial evidence.
An ambiguous operation blocks further mutations in that journal, including after
restart. `reconcile(operation_id)` observes the existing transaction; absence stays
UNKNOWN and never authorizes a replacement payment. Sign/fund ambiguities require
operator investigation; this API does not automatically resolve them. Applications
must coordinate journals and operation identities across their own workers; creating
another journal is not a reconciliation procedure. POSIX journal permissions are
qualified here; other platforms fail closed pending filesystem/ACL qualification.

Distinct destination batches preserve exact amounts and output ordering, with an
explicit recorded change position. Repeated destinations fail explicitly; see
[Core construction limits](../../docs/implementation/SDK3_TRANSACTION_LIMITATIONS.md).
Fee limits are checked conservatively using current authoritative prevouts; missing
prevouts fail closed. Unsigned-size checks may be stricter than a final signed-size
fee-rate check. No implicit fee estimate fallback is selected.

For Python RPC application and wallet developers, MercaWeave is Mercatura's native
witness-v3 grouped authorization scheme alongside Standard PQ witness-v2. Eligible
inputs with the same authenticated group key share one ML-DSA authorization anchor;
members reference that anchor. This reduces repeated public-key/signature overhead,
transaction fees, block-space use and congestion pressure when spending multiple
eligible inputs. Savings depend on the actual group layout and Core's effective
fee-size policy; different keys do not become one group just because they share a
wallet or transaction.

Use Core-issued v3 addresses only on an activated network with recovery-complete
wallet evidence. `TransactionClient.fund(..., spending_mode='v3')` requests v3 input
selection, while `automatic` permits the qualified Core policy and `v2` selects
Standard PQ inputs. Recipient and change types are explicit and independent of
input selection. Sign, process PSBTs, test acceptance and broadcast through the same
authorized journal-backed stages. Keep UTXO group information when planning batches;
address recognition and witness shape alone do not prove grouping eligibility.
Core remains responsible for commitment checks and transaction-bound authorization.

Core deterministic allocation rotates group keys after 64 issued addresses; that
allocation rule differs from consensus group limits. Preserve full wallet backups,
issued-range records and authenticated ownership/recovery metadata. A seed alone
does not establish complete historical accounting, and uncertain issuance must not
cause address/index reuse. Never bypass pending authentication, catch-up, scanning
or accounting gates to obtain fee savings. Do not log keys, seeds or PSBT contents.
Independent native derivation and signing remain later SDK work. See the complete
[MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md) and
[backup and recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).

`mercatura.wallet.WalletClient` provides explicit wallet inventory, creation,
loading/unloading, typed information, exact balances, bounded history, address
information, readiness, issuance, lock/unlock, rescan and full Core backup/restore.
Obtain a scoped client with `for_wallet(name)`; constructors do not contact Core.
Every mutation requires a unique journal operation ID and `authorize=True`.
Passphrases are sent only to Core, excluded from durable evidence, and never logged
by the SDK. Python cannot guarantee erasure of managed passphrase copies.

Balances distinguish confirmed amounts, Core's trusted amount (which can include
unconfirmed change), untrusted pending amounts and immature coinbase amounts.
Incomplete accounting returns unavailable amounts as `None`; it never reports zero
funds or authorizes spending. A ready wallet is a fresh multi-call observation,
not a lock on future chain state. Current issuance conservatively requires wallet
and chain readiness. Missing evidence fails closed.

For Core-backed wallet and custody integrations using MercaWeave, explicitly select
`receive(mercaweave=True, ...)` and retain group-aware UTXO/batch information for the
authorization and fee savings described above. Standard PQ remains the default.
Call Core's full `backup(node_path, ...)` after grouped issuance and before sharing
addresses externally. Paths refer to the Core host. Restoring an older backup can
omit issued ranges and repeat addresses even after a rescan; `restore` requires an
explicit `issued_ranges_reconciled=True` assertion after operator reconciliation.
Recheck accounting, authentication and catch-up readiness after recovery. Full-wallet
backup/restore is the qualified SDK3 recovery interface; seed and child-key export
are not operational SDK3 APIs. See the comprehensive MercaWeave and recovery links
above. Preserve the qualified 100-confirmation consensus/101-confirmation wallet
selection distinction; a later Core policy change requires the deferred joint audit.

Restore durably sets a journal recovery gate before requesting Core execution.
Balances remain unavailable and mutation submission is blocked until an explicitly
authorized full `rescan(start=0, ...)` reaches the current tip with ready Core
evidence. Unlock, lock and rescan operations for the recovering wallet remain
available. Keep the same journal across recovery and subsequent transactions; a
new journal cannot establish that history was recovered. Journal schema 2 migrates
schema 1 in place; older SDK code rejects schema 2 rather than ignoring its gates.

`mercatura.events` provides bounded RPC polling with a replaceable `CheckpointStore`
and private local `SQLiteEventStore`. Bind each store to `stream_identity(rpc,
source_id=..., stream_id=...)`, then create an `EventPoller` with the same identity.
Endpoint, wallet, genesis, signet challenge and explicit activation profile are bound
to that identity. Subscription IDs, durable event IDs and uint64 decimal sequences
survive restart. Call `subscribe`, `poll`, `read` and acknowledge each successfully
processed sequence in order; `consume` supplies that callback pattern. A failed
callback leaves the event available for replay. Delivery attempts/outcomes persist.
Consumers must be idempotent: external delivery is at least once, and external
side effects cannot share the SQLite commit.

Polling starts at genesis unless an explicit `start_height` defines a narrower
monitoring boundary. Initial catch-up is chunked; wallet cursors do not skip earlier
chunks. The default retained ancestry is 2048 blocks, pending durable backlog 4096,
retrieval batch 100 (maximum 1000), payload limit 256 KiB, interval 5 seconds and
degraded backoff 15–60 seconds. Deep reorganizations, unavailable history, resource
limits and changed tips require reconciliation; checkpoints do not advance past
failed observations. Disconnects descend in height, connects ascend, and confirmation
thresholds (default 6) can be reached and lost. These thresholds are separate from
coinbase maturity. No financial mutation runs from an event handler inside the SDK.
Tracked wallet transaction capacity is 4096; exceeding it requires an explicit
monitoring/reconciliation plan, never silent eviction. Pending events do not expire;
explicit pruning only removes events acknowledged by every subscription after 30 days.

The checkpoint's readiness describes completed chain reconciliation, not settlement
authorization. Wallet accounting stays conservatively false without the shared
submission `wallet_journal`; even with it, use fresh wallet/transaction readiness
before financial decisions. `run`, cooperative `close`, and `run_async` provide
subscription scheduling. Callbacks execute only when the application consumes a
batch, separately from authoritative polling. Async tests require local socket/thread
permissions for Python event-loop wakeups, as do the existing transport fixtures.
ZMQ discovery is available and `NotificationTransport` defines an optional hint
boundary; actual ZMQ transport is not implemented or qualified. Polling is complete
without it. No exchange or merchant business events are fabricated.

For Python monitoring applications and explorer integrators, MercaWeave's grouped
authorization can reduce the authorization bytes, effective fees and congestion
generated by eligible same-key input batches. Count transaction inputs, group anchors
and members separately; a v3 output or witness shape is recognition, not proof of
valid grouping or ownership. Use Core-backed transaction decoding and acceptance,
retain exact output identities, and reconcile reversible confirmations independently
of apparent signature count. Wallet operators must preserve issued-range backups
and authenticated recovery state when collecting group-aware UTXOs for later
batching. The MercaWeave and recovery specifications linked above describe full
eligibility, backup, compatibility and operational constraints.

For exchanges and payment processors, eligible same-key MercaWeave input batches
reduce repeated authorizations, fees and congestion, while each withdrawal/customer
output retains its exact identity and amount. For merchants, efficient later spending
of receipts/change does not replace settlement or refund authorization. Mining pools
can use explicit mining-purpose v3 issuance and group-aware payout planning, while
preserving the qualified maturity distinction. These roles must retain issued-range
backups and recovery evidence; no grouping benefit permits cross-key assumptions,
silent destination merging or ambiguous-payment recreation. The complete
[role-specific Python integration guide](../../docs/python/INTEGRATION_GUIDE.md)
covers all integrator roles and the supported language boundary.

SDK4's `mercatura.exchange` foundation adds network/node/instance-bound private
SQLite records and auditable local operation ownership. `Exchange.open` explicitly
opens the default SQLite backend; an injected store remains caller-owned, as does
the SDK3 RPC client. Exchange foundation constructors do not contact Core or create/unlock wallets.
`observe`/`observe_async` provide read-only verified Core observations, never financial
authorization. Exchange deposit policy defaults to 24 confirmations (about 60 minutes
at target timing after prompt inclusion), with zero-confirmation settlement disabled.
This supersedes the historical six-confirmation exchange default; maturity remains
100 candidate/101 wallet confirmations. Automated financial operations are disabled.

For exchange integrators, MercaWeave groups eligible same-key spending inputs to
reduce repeated PQ authorization bytes, fees and congestion in eligible qualified
batching/consolidation workflows. SDK4 implements explicitly authorized withdrawals,
ordered repeated-destination batches, group-aware consolidation and offline Core PSBT
treasury workflows. Paying a v3 destination alone does not compress unrelated
spending authorization. Preserve group-aware UTXO
information, issued-range backups and complete recovery evidence; never merge
customer outputs or bypass explicit authorization to obtain compression. See the
[comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [current SDK4 requirements](../../docs/implementation/sdk4/SDK4_CURRENT_EXCHANGE_REQUIREMENTS.md).

SDK4 wallet roles use `WalletRegistry`, explicit role/alias selection, a public
Standard PQ identity anchor and bounded manual `UnlockPolicy`. Exact balance classes
remain separate; unresolved journal claims, incomplete recovery or unverified/lost
backups suspend withdrawal readiness. Hash verification and actual restore testing
are distinct. A cold role label never proves offline isolation. See the
[exchange wallet guide](../../docs/exchange/WALLETS.md) for MercaWeave capability,
group-aware UTXO planning, issued-range backups, policy and qualified limitations.

For the completed Core-backed exchange scope, start with the
[exchange quickstart](../../docs/exchange/QUICKSTART.md),
[API reference](../../docs/exchange/API.md) and
[storage/reconciliation operating limits](../../docs/exchange/STORAGE.md).
The ordinary settlement default is24 confirmations, with exact integer accounting
and explicit operation authorization. MercaWeave optimization uses Core-qualified
groups and measured transaction economics, with permanent customer/output identities
and mandatory backup/recovery evidence. A bounded candidate view is not a whole-wallet
balance. Ambiguous execution suspends affected work; never recreate or blindly retry
a financial mutation.

SDK4 implementation qualification is separate from unrestricted production release.
The restricted builder finding remains open, source distributions/public publication
are unqualified, and Core1.0.4 history RPC internals retain deferred resource costs.
Archival/eviction and additional database backends are not implemented. Use the
[security/deployment checklist](../../docs/exchange/SECURITY_OPERATIONS.md) and
[listing/compatibility package](../../docs/exchange/LISTING.md) to plan deployment-
specific approval, ledger, custody, recovery and capacity qualification. SDK5/native
independent custody and cryptography are outside the completed SDK4 scope.


## Optional SDK5 native primitives

The separate libmercatura development library supplies Core-compatible ML-DSA-65,
hashing/KDF and Standard PQ/MercaWeave derivation primitives without a Core node.
[Explicit ctypes loading and ownership](../../docs/native/PYTHON_INTEGRATION.md)
keep native absence independent of existing RPC/exchange functions. This does not
replace Core-managed financial signing or implement future independent wallets.
For eligible MercaWeave inputs, group-aware Core-backed batching can reduce
signature overhead, transaction fees, block-space use and congestion pressure.
Preserve backup, group eligibility and recovery readiness before distribution;
[SDK5 MercaWeave scope](../../docs/native/MERCAWEAVE.md) explains those boundaries.
