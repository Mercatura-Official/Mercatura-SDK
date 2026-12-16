# Mercatura Python SDK

Distribution: `mercatura-sdk`. Import: `mercatura`. Requires Python 3.10+.
Original SDK code is MIT licensed. There are no third-party runtime dependencies.

The root exports `mercatura.__version__`. SDK3.2 adds `mercatura.network`
with explicit network profiles and immutable protocol constants. SDK3.3 adds exact monetary
arithmetic in `mercatura.amounts`. RPC infrastructure is implemented; financial transaction and independent
cryptographic workflows remain pending. Importing requires no Core installation,
credentials or native library, and starts no connections or background workers.

Root `VERSION` is the authoritative distribution version; Setuptools normalizes
`1.0.0-dev` to `1.0.0.dev0`. The version module is checked against it during tests.

With the qualified build artifact available in a local wheelhouse:

```sh
.venv/bin/python -m pip install --no-index --find-links=/path/to/wheelhouse -r packaging/python-build-requirements.txt
.venv/bin/python -m pip install --no-index --no-build-isolation --no-deps -e .
.venv/bin/python -m unittest discover -s sdk/python/tests -v
.venv/bin/python -m pip wheel --no-index --no-build-isolation --no-deps . -w /tmp/mercatura-wheels
```

Run these commands from the repository root. Build tools are development-only.
No stable release or cross-platform qualification is claimed.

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

Timeout qualification: overall monotonic budgets are checked before/after blocking
operations and between response reads. Socket timeouts bound inactivity. Python's
platform resolver and `http.client` header/internal read loops cannot be forcibly
interrupted by this synchronous implementation; total deadlines and cancellation
are cooperative, not hard wall-clock guarantees. Closing a client does not reverse
Core execution. Idle connections expire on subsequent pool acquisition. No Windows
or macOS runtime transport qualification is claimed.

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
