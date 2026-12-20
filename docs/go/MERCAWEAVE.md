# Go MercaWeave wallets and transactions

MercaWeave addresses share an eligible authorization key. A transaction can use
one signature for several inputs in the same authorization group, and can mix
grouped inputs with independently authorized Standard PQ inputs. Shared custody
also shares the consequences of key compromise. Choose groups around a common
custody and recovery responsibility, rather than joining unrelated owners merely
to reduce fees. Standard PQ remains the independent-key alternative.

The module is
`git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go`, version
`1.0.0-dev`. Follow [installation and custody](INDEPENDENT_WALLETS.md) for the
qualified Go1.27.5/Linuxamd64/GCC11.4/cgo/SQLite/native configuration. Applications
need Go, the qualified native library and SQLite; Python, Node and TypeScript are
maintainer verification tools only. Imports perform no financial action or
library loading. Ordinary RPC/public-format builds remain available with
`CGO_ENABLED=0`; independent custody and SQLite require cgo.

## Create and distribute permanent addresses

Create/open an encrypted wallet in an owned0700 directory, unlock it explicitly,
and keep the native library alive until its wallets close. New and reopened
encrypted wallets start locked. `Encrypted` owns its database. Every controller
below borrows its explicit owners and starts no background worker.

```go
groups, err := wallet.NewGroupManager(database,
    wallet.GroupManagerOptions{Wallet: owned})
if err != nil { return err }
group, err := groups.Create(ctx, "receiving-group:1",
    wallet.GroupCreateOptions{Account: 0, Purpose: 0, Authorize: true})
if err != nil { return err }
addresses, err := wallet.NewGroupAddressManager(groups)
if err != nil { return err }
receive, err := addresses.Allocate(ctx, "customer:permanent:42", group, true)
if err != nil { return err }
_ = receive.Address()
```

Each deterministic group prepares64 permanently owned addresses. Purposes are
0receiving,1change and2mining; account/group coordinates are unsigned32-bit
values. Repeating an operation returns its original identity; changing its target
fails. Allocation commits distribution evidence before returning an address.
`Inspect`, `Page`, `Label` and `Retire` preserve permanent ownership. Retirement
prevents new distribution; an original issued address remains retrievable and
its funds remain spendable. Keep the original distribution and retirement
operations in an independently current ledger.

Zero controller/group/address values are invalid. Zero policy fields choose
documented defaults. Public byte getters return copies. A stored observation,
successful native authentication or matching balance grants no spending consent.
Wallet locking revokes subsequent private dispatch; it cannot undo a signature
that already completed. Automatic locking defaults to300seconds.

For Core-managed custody, construct `GroupManager` with `GroupManagerOptions.Core`
and use `ReceiveCore` with explicit authorization. The controller permanently
binds endpoint scheme/host/port and wallet scope and uses typed Core interfaces.
Independent custody uses native handles and never imports its private keys into
a Core wallet. Network identity and signet challenge verification remain required
on every newly established physical RPC connection.

## Select, fund, approve, sign and submit

Use `NewCoreBlockchainProvider` and the shared `Synchronizer` to independently
discover exact UTXOs, full history, mempool changes and reorganizations. Use
`GroupCoinSelector.Plan` with a `SelectionRequest`, then
`GroupFeePlanner.Preview` with complete ordered `wire.SpentOutput` context and an
issued purpose-one `GroupAddress`. `FundGrouped` is the public construction
primitive when the application independently supplies that context. A Standard
PQ selection uses the same exact funding policy and remains a Standard PQ
construction through `GroupPrepared.Standard()`.

The default selection policy searches4096candidates, selects at most128inputs,
uses128-row pages, requires one confirmation (101for coinbase), and tries at most
16bounded strategies. Strategies are `automatic`, `prefer_mercaweave`,
`lowest_estimated_fee`, `standard_only`, `selected_groups`, `manual`, and
`consolidation`. `SelectedGroups` is valid only with `selected_groups`. A nonnil
`ExplicitInputs` slice preserves exact order or fails; `manual` requires it.
These are deterministic bounded heuristics, not global fee optimization.

Create issued change through a purpose-one group and `GroupFeePlanner.IssueChange`.
The planner checks permanent membership/distribution and native commitments.
Recipients retain exact output ordering, including repeated destinations.
Fee remainder below the explicit dust/change policy requires separate consent.
One MCA equals100integer base units; use `amounts.Amount`, exact `FeeRate` and
explicit `FeeLimits`. Monetary accounting uses no floating point.

```go
signer, err := wallet.NewGroupSigner(groups, provider, selectionPolicy,
    resources, wallet.DefaultDustRate())
if err != nil { return err }
reservation, err := signer.Approve(ctx, "payment:approved:42", preview, true)
if err != nil { return err }
signed, err := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
// Retain any returned original bytes even when err is nonnil.
if err != nil { return err }
_ = signed.Raw()
```

Approval, signing and broadcast are separate explicit permissions. Signing
revalidates original immutable intent, owned change, full previous transactions,
current UTXOs, maturity, anchor, native ownership and custody generation. Each
completed group or Standard PQ signature is persisted as an original partial
PSBT before another private operation. Permanent claims/reservations fence
competing handles. Use `SigningStore.ArtifactPage` to inspect held partials.

Submit through the public `Submitter` and an explicit durable
`transactions.Journal`. That controller retains no private wallet. It journals
intent/original bytes before dispatch and never automatically replays ambiguous
financial execution. `Reconcile` requires positive original-transaction evidence;
an unknown response is not proof of failure. Lock/cancel/close races retain
completed evidence under reconciliation holds. Inspect typed error execution
outcomes with `errors.As`; a cancellation does not mean native work or a database
commit never occurred. Close drains accepted work; finalizers are not cleanup.

## Offline and separate-owner PSBT

`psbt.PrepareGrouped` builds public canonical metadata from the unsigned
transaction, all full previous transactions, members and Standard PQ public
keys. Every Standard PQ input needs its public key; grouped positions use nil
Standard keys. Exact native field namespaces, earlier anchors, commitments,
unknown fields and existing signatures are checked independently.

Construct `GroupPSBTController` with an explicit candidate height. `Approve`
names every ordered recipient and every change index with explicit limits.
`Export` permanently records external signing exposure before returning bytes.
An exposed transaction cannot be canceled as provably unsigned. Offline custody
must separately approve and call `Sign`; `allowPartial` explicitly permits
contributions by separate owners. `psbt.Container.Merge` rejects conflicting
evidence. `InspectGrouped` verifies all supplied authority; `FinalizeGrouped`
requires complete valid signatures, full previous transactions, exact fees and
resource limits. `GroupedTransaction` assembles bytes only and is not verification.

A watch-only `GroupManager` uses `GroupManagerOptions{Native: library}` and no
private wallet. Its PSBT controller can approve/export/accept verified external
results and retain originals, but cannot sign. `Accept` checks the exact stored
approval before durable completion. Watch-only controllers and public monitors
retain no private wallet handles. A Standard PQ PSBT uses the separate established
`PSBTController`; it cannot load a grouped authorization approval.

## Monitoring, consolidation and costs

`NewGroupMonitor` retains only public storage/provider state, even when its
constructor receives a private group controller. `Step` uses the existing bounded
chain/mempool/reorganization engine; `WalletBalances` includes Standard PQ too.
`Balances(ctx, group, address, restart)` advances one durable report for all
MercaWeave ownership, one group, or an address in that group. Its default budget
is128records/member transitions per call. Exact `amounts.Aggregate` totals may
exceed one valid monetary amount. `Available` stays nil until both report and
independent wallet accounting are complete at the anchor. A stale ledger/member
target requires explicit restart; corrupt report data places a durable hold.

`GroupConsolidationPlanner.Preview` creates no reservation or financial authority.
It quotes one exact output from a bounded sample, requires at least two inputs by
default, and defaults to an owned issued destination. External destinations
require configured policy. The resulting funding preview still requires separate
`GroupSigner.Approve`/`Sign` and `Submitter.Broadcast`. Scheduled work or liquidity
observations do not authorize consolidation or any other spending.

`CompareGroupCosts` compares the same qualified container against a
counterfactual Standard PQ layout. It distinguishes estimates from measured
container shape; measuring bytes does not establish valid signatures or Core
acceptance. `SavedBytes`/`SavedFeeUnits` can be negative. Percentage methods return
new exact rational values; zero counterfactual fee has no percentage denominator.
One grouped anchor adds33witness bytes against one Standard PQ signature; eligible
additional members can amortize it. Qualified shared authorization can reduce
transaction size, fees and congestion, subject to exact structure, policies and
shared custody. No universal savings, performance or finality guarantee applies.

## Portable ownership, authenticated backup and recovery

`GroupManager.PublicRecords` exports the established `MCAPQGRP` format with the
native MAC. It samples at most4097members in indexed permanent address order,
rejects overflow, and sorts only the bounded sample by original reservation/member
order. Competing handles may finish out of reservation order without losing
ownership or producing noncanonical export. The4096-record/8179815-byte portable
file limit is not a lifetime group/address ceiling. Use authenticated full backups
for larger complete state. Accepted Python still requires serialized group
completion for its inherited portable export restriction; its full backups retain
ownership. Accepted TypeScript and Go use the canonical bounded ordering.

For watch-only import, independently pin the monitoring signer's commitment using
`TrustMonitoringSigner`, then supply its `MonitoringCertificate` to `ImportRecords`.
Never trust a certificate by taking its own public key as the trusted pin. Private
imports verify native MAC/derivation. Original proof bytes, namespace identity and
permanent ownership survive interruption and idempotent resume. Import/restoration
installs a recovery hold; authentication proves neither freshness nor completeness.

Use shared `CreateBackup`/`CreateWatchOnlyBackup`/`RestoreBackup`. A submission
journal is mandatory when submission records exist. Archives authenticate all
content before SQLite parsing and restore locked with unknown freshness. Portable
closed archives, PSBT, records and certificates are the qualified interchange
paths; simultaneous live cross-language SQLite access is not supported.

`GroupRecovery` requires independent original distribution/retirement evidence,
complete per-group issuance digests, all namespace highwaters, Standard PQ
highwaters, custody verification, full available history and financial/journal
reconciliation. Restore distribution/retirement before attesting group snapshots.
`AttestNamespaces` accepts the exhausted2^32sentinel without allowing rollback.
Each step is bounded; restoration never immediately establishes current readiness.
Offline custody authorization is separate from current chain/financial readiness.
Attestation hashes identify operator evidence and cannot authenticate an external
operator's assertion; known missing original signed evidence remains held.

Accepted recovery **attestation** JSON differs: Python uses integer0/1 for
retirement, TypeScript uses a boolean. `GroupIssuanceDigest`/`AttestGroup` retain
the Python/Go grammar. For TypeScript ledgers explicitly select
`GroupAttestationTypeScriptV1` with `GroupIssuanceDigestForFormat` and
`AttestGroupForFormat`; `GroupAttestationPythonV1` explicitly selects the default.
Go validates the same current complete snapshot and retains the original
format/digest/evidence atomically. It never guesses a grammar. This difference
does not change Core commitments, portable record MACs, certificates or signatures.
See `SDK10-GROUP-INTEROP-001` in the [finding register](../implementation/sdk10/SDK10_FINDINGS_REGISTER.json).

## Limits and development qualification

The public manifest grammar has256groups,1024members per group and4096grouped
inputs. The current independent transaction/PSBT operational bound is1000inputs
and outputs,8MiBcontainer bytes,400000weight and16000verification cost, with
narrower default transaction-byte budgets. Core coordinator ceilings do not
expand these application bounds. Mainnet/testnet/regtest/signet activation and
challenge requirements remain profile-specific; examples explicitly activate
owned regtest and never spend production funds.

The [executable creation example](../../sdk/go/examples/mercaweave/main.go) creates
two addresses, locks and exits without RPC/signing/spending. Compile it with
`go build ./examples/mercaweave`; execute with an existing private directory,
an absolute `-library` and `SDK_EXAMPLE_PASSWORD`. The owned live qualification
also exercises mixed/repeated outputs, grouped offline PSBT, confirmation and
authenticated full history/journal recovery using synthetic funds and no
application subprocesses. Linux development qualification is not a stable release
or additional-platform security certification.

All six inherited restrictions remain recorded: restricted setuptools builds;
100-confirmation candidate consensus eligibility versus101normal Core selection;
repeated-destination Core construction limitations; Core internal wallet-history
RPC costs; Node24's independent24-byte OpenSSL exit allocation; and Python's
concurrent portable group export limitation. Go SDK10 changes none of Core,
consensus, accepted wallet policy, Python, TypeScript or the qualified native engine.
