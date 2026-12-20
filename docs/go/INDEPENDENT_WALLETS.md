# Independent Go wallets

The Go SDK provides independent Standard PQ custody, discovery, signing, offline
PSBT, submission and recovery. Core supplies public chain data and validates
transactions; independent addresses and private keys do not belong to a Core
wallet. The development version is `1.0.0-dev`.

The qualified development configuration is Go 1.27.5, Linux amd64 on Ubuntu
22.04/WSL2, GCC 11.4.0, the existing qualified `libmercatura` C ABI and SQLite
3.37.2-2ubuntu0.10. The module language directive is 1.25; it does not qualify
that older compiler. Applications require neither Python nor Node, JavaScript,
TypeScript, a child-process database copier, nor a hidden service. Maintainer
interoperability tools use the unchanged accepted reference implementations.

Use the module
`git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go`. Build with
`CGO_ENABLED=1`, SQLite development headers and the qualified native installation.
Open the native library explicitly with `native.Open(ctx, native.Config{Path:
absoluteLibraryPath})`. The default library digest pins the accepted artifact;
alternate digests are explicit application trust and are not qualified compatibility.
See the [native contract](../implementation/sdk10/SDK10_7_NATIVE_BINDING.md) and
[storage contract](../implementation/sdk10/SDK10_8_DURABLE_STORAGE.md).

Imports load no library, open no wallet, start no worker and perform no financial
action. `CGO_ENABLED=0` retains ordinary RPC and public formats; native/SQLite
opens return `DEPENDENCY_UNAVAILABLE`. Those builds cannot sign or store a wallet.

## Create, open and own resources

Create an existing owned private directory, mode0700, with no symlink components.
Wallets, journals, backups and portable records must be regular0600 files with
one hard link. Never place them in a shared directory. Creation is exclusive and
does not replace an existing wallet.

```go
ctx := context.Background()
profile, err := network.New(network.Regtest, network.Options{})
if err != nil { return err }
library, err := native.Open(ctx, native.Config{Path: absoluteLibraryPath})
if err != nil { return err }
defer library.Close()
owned, err := wallet.CreateEncrypted(ctx, walletPath, profile, password,
    library, wallet.Private, wallet.EncryptedOptions{})
if err != nil { return err }
defer owned.Close()
if err := owned.Unlock(ctx, password); err != nil { return err }
database, err := owned.Database()
if err != nil { return err }
addresses, err := wallet.NewAddressManager(database, owned)
if err != nil { return err }
receive, err := addresses.Allocate(ctx, "customer:permanent:1",
    wallet.DeriveOptions{Account: 0, Branch: 0})
if err != nil { return err }
_ = receive.Address
```

Keep the native owner alive until every wallet/handle closes. A successful
`CreateEncrypted`/`OpenEncrypted` transfers ownership of its database to
`Encrypted`; `Database()` and `Session()` return borrowed aliases. Closing one
alias revokes it for all users. Controllers borrow their stated database, custody,
provider and journal; they do not independently close these owners. Close a
controller's callers before its owners. Explicit `Close` drains accepted work;
finalizers are not sensitive-resource cleanup.

`CreateEncrypted` returns locked. Reopen with `OpenDatabase`, then
`OpenEncrypted`; reopening stays locked. `Unlock`, `Lock`, `ChangePassword` and
import operations take explicit authority where required. The default automatic
lock interval is300seconds. `EncryptedOptions.AutomaticLock` is a duration pointer:
nil selects the default, a pointer to zero disables that timer, and a positive
value sets an interval up to24hours. `RequireLock` fails when native memory locking
cannot be established; best-effort native storage exposes actual lock status.

Root and child seeds stay in opaque native handles. `ImportChildSeed` accepts a
caller-owned32-byte seed; `ImportNativeChild` accepts an existing native seed
without transferring that caller's handle. Encrypted imports use the existing
authenticated data key, identity context and durable custody generation. Password
changes rewrap that key and invalidate other handles' prior generation. An older
backup retains its original password; password change is not remote backup erasure.

`CreateSession`/`OpenSession` support scoped RAM-only custody and explicit native
master adoption. An `OpenSession` failure leaves master ownership with its caller.
Bind a session to its exact identity/network through `Database.OpenSession` or
`NewKeyManager`. RAM-only key imports are rejected once encrypted custody exists.
Watch-only sessions reject private masters and native owners.

Default/zero policies select documented bounds. Zero amounts are valid. Zero
wallets/sessions/databases are closed; uninitialized controllers are invalid.
Public records are copied observations; mutating a record cannot mutate stored
authority. Methods recheck durable identities, claims, current ownership and epochs.
`SessionReadiness` reports custody only: loaded private material does not establish
transaction or financial readiness.

## Constructor and controller map

| Entry point | Context and ownership |
| --- | --- |
| `CreateEncrypted`, `OpenEncrypted` | Own encrypted wallet/database; borrow native library; return locked. |
| `CreateSession`, `OpenSession`, `Database.OpenSession` | Own adopted opaque seed/imports; borrow library/database; no financial readiness. |
| `NewKeyManager`, `NewAddressManager` | Borrow exact public storage and optional custody; permanent idempotent issuance. |
| `NewCoreBlockchainProvider` | Borrow root RPC client and explicit verified network; no private custody or workers. |
| `NewStateStore`, `NewSigningStore` | Borrow storage; expose copied evidence and bounded pages; no spending permission. |
| `NewSynchronizer` | Borrow storage/provider; caller explicitly schedules each bounded `Step`. |
| `NewCoinSelector`, `NewFeePlanner`, `NewStandardSigner` | Separate planning, owned change, reservation and explicit private signing. |
| `NewPSBTController` | Borrow exact storage and optional custody; nil custody requires watch-only identity. |
| `NewSubmitter` | Borrow public Core provider, storage and journal; retain no private wallet/native owner. |
| `NewRecovery` | Borrow storage and explicitly configured optional custody/provider/journal; no broadcast. |
| `CreateBackup`, `CreateWatchOnlyBackup`, `RestoreBackup`, `RestorePortable` | Explicit authorized private-file publication; restoration stays locked and held. |

## Network verification and discovery

Configure `rpc.NewEndpoint` and explicit cookie/static credentials for the intended
network, then `rpc.New`. HTTP/HTTPS, wallet routes and custom signet challenges
follow the [RPC guide](../implementation/sdk10/SDK10_RPC.md). Every new physical
connection verifies genesis/network identity before application dispatch. Generic
RPC calls cannot bypass typed financial controllers.

Construct `NewCoreBlockchainProvider(rootClient, profile, ProviderPolicy{})` with
the root route. Identity, supported Core version, synchronized tip and pruning
availability are checked. The default provider accepts at most64MiB per RPC
response and100000 transactions per block, and uses16-header pages with maximum128.
It checks the client's configured response cap. Increase explicit compatible
bounds only where the application's resource policy permits it.

Use `NewSynchronizer(database, provider, SyncPolicy{})` and call `Step(ctx)` until
`Complete`. Each default step applies at most128 durable events. Work resumes after
reopen using checked cursors and revisions. It scans full available history from
height1, owned transactions and dependency-ordered captured mempool contents.
Newly issued addresses trigger bounded historical rescanning. Pruned/unavailable
history and unavailable possible mempool spends retain a reconciliation hold.
Captured transactions mined during processing require positive active-chain
evidence already covered by the complete local scan.

Reorganizations retain original ownership, histories, signed bytes and financial
evidence. Orphaned/removed transactions are not erased. Unknown state remains
unknown until positive evidence resolves it. Automatic scanning is not automatic
spending. Callers schedule bounded work; no hidden poller is created.

`Balances(ctx)` returns exact aggregates for confirmed, unconfirmed, immature,
unknown, conflicted and reserved assets. `Available` is nil until all applicable
chain, mempool, cursor, recovery and financial-operation gates pass at the current
anchor. A reported matching balance or synchronized node is insufficient. Session,
provider and backup-readiness observations do not independently grant authority.

## Exact fees, ordered payments and authorization

One MCA equals100 integer base units. `amounts.Amount` uses checked integer
accounting; JSON integer tokens remain exact beyond JavaScript's safe integer
range. Individual valid monetary values and larger accounting aggregates have
separate bounds. `amounts.Aggregate` exposes no mutable big integer.

`CoinSelector.Plan` chooses indexed bounded candidates or explicit outpoints.
Defaults cap one selection at4096 candidates and128 inputs, with128-row pages.
These are per-operation limits, not lifetime wallet limits. Normal coinbase
selection requires101confirmations; consensus candidate eligibility at100 does
not change Core wallet policy. Inputs must have current exact previous-output
evidence and unspent observations. Unconfirmed/unknown/held assets are ineligible.

`FeePlanner.IssueChange` permanently issues owned branch1 change. Its `Preview`
returns exact ordered recipient indexes, optional change index, required fee,
encoded fee and signed resource estimates. Repeated destinations remain separate
outputs. `FundingOptions.AllowFeeRemainder` defaults false; an unexpected remainder
is never silently converted into a larger fee. Explicit limits bound amount and
effective rate. Fee estimates, native verification cost, serialized bytes,
transaction weight and fee-accounting size remain distinct concepts. Pinned Core
charges its full serialized fee size for native witnesses; BIP141 discount is not
substituted. `CoreBlockchainProvider.FeeQuote` preserves unavailable estimates and
rejects an explicit rate below observed relay/mempool policy instead of raising it.

Use `StandardSigner.Approve(ctx, operation, preview, true)` for durable immutable
intent, one-time claim and atomic input reservation. Signing requires a separate
`Sign(ctx, operation, claim, true)`. That boundary rechecks ownership, exact full
previous transactions, current UTXOs, maturity, chain anchor, limits, custody epoch
and generation. Authorization uses the existing native ML-DSA-65/PQH384 contracts;
no second cryptographic engine is introduced. Approving/planning does not broadcast.

After each native signature, the SDK retains a partial PSBT before dispatching
another private input. Once complete it retains the original serialized signed
transaction. Inspect a returned `SignedPayment` even alongside an error: nonempty
`Raw()` is completed evidence. `errors.As` exposes `*errors.Error` and its execution
outcome; `errors.Is` preserves registry identity through wrapping. Completed
signatures remain completed after cancellation or locking. Never automatically
retry signing or recreate an uncertain transaction. Preserve claims, reservations,
partial artifacts and original signed bytes for reconciliation.

`Submitter.Broadcast` requires explicit consent and original durable evidence.
It checks current independent readiness, exact previous outputs, Core's mempool
policy and immutable approved limits, then records submission intent before one
controlled `sendrawtransaction`. It retains no private wallet. Locking custody
does not erase an already approved signed transaction or independently authorize
its submission. A possible dispatch followed by disconnect/cancellation remains
ambiguous; there is no automatic replay. `Reconcile` performs only public queries
against the original txid/witness bytes and positive active-chain/mempool or real
conflict evidence. Absence alone is not proof of failure.

## Watch-only and offline PSBT

A watch-only identity uses `NewIdentity(..., WatchOnly, profile, "")` and
`CreateDatabase`. Construct `NewAddressManager(database, nil)` and explicitly
register each permanent receiving address with `Watch`. Read-only controllers
must not retain a private `Encrypted` handle. Addresses alone do not prove private
ownership, recovery completeness or readiness.

For an offline signer use `OfflineSigner` encrypted custody. `psbt.PrepareStandard`
requires exact full previous transactions; unknown fields are preserved, duplicate
keys/conflicting authorizations and inappropriate ECDSA fields are rejected.
Both the watch-only gateway and offline signer explicitly approve exact recipients,
change indexes and fee/resource limits through `PSBTController.Approve`. `Export`
durably records external exposure before returning the container; exposed or
started operations cannot be canceled as unsigned. No chain provider is required
for offline signing. Offline signing proves format, ownership and explicit intent;
it does not claim current chain or unspentness verification.

`Sign(..., authorize=true, allowPartial=true)` permits multiple owners to contribute
their own inputs after verifying all supplied authorizations. Each owner consents
independently. Existing signatures are retained and conflicts fail. `Accept`
verifies the complete result and immutable approved recipients/fees using public
native operations and stores exact original bytes. `FinalizeStandard` validates
native commitments/signatures and resource/fee limits. Submission remains a
separate explicitly authorized online action. Portable PSBT transfer is supported;
simultaneous cross-language access to a live SQLite wallet is not qualified.

## Backup, restoration and historical recovery

`CreateBackup` creates the established authenticated `MCA6BKP1` archive, using
SQLite's native backup API under a consistent read transaction, streaming native
authenticated chunks, bounded snapshot size and a private no-overwrite destination.
Pass the original `transactions.Journal` through `BackupOptions.Journal` whenever
submission records exist. Missing journals are rejected. The watch-only variant
accepts public storage plus a borrowed native library solely for authentication;
it retains no private wallet or signing owner.

Default bounds are64KiB chunks,1GiB total snapshots,128 copy pages,120seconds and a
64MiB free-space reserve. Explicit zero free reserve remains supported. These are
operation budgets, not lifetime record limits. `BackupReceipt.Path` can be nonempty
when file publication succeeded but a later receipt write failed; preserve and
reconcile that published file. Backup freshness is a local inventory comparison,
not anti-rollback proof, chain readiness or authorization.

`RestoreBackup` authenticates the complete archive and file hashes before opening
SQLite, validates exact identity/schema/custody/submission evidence, and publishes
a new private directory atomically. It returns locked with issuance and financial
recovery holds and unknown freshness. It never overwrites an existing directory.
Neither a valid password nor an authentic archive proves that newer issuance,
spending or external evidence is absent.

`ExportSeedRecord` and `ExportPrivateRecord` explicitly publish plaintext portable
records in the accepted native formats. Protect those files as secrets. That
intentional export makes a managed Go record buffer which is cleared after use;
Go does not guarantee memory erasure. Ordinary signing never exports private keys.
The exhausted2^32 high-water sentinel cannot fit a32-bit portable counter and is
rejected instead of truncated. `RestorePortable` creates locked encrypted custody,
preserves seed targets or imported child ownership, and retains recovery holds.

Use `NewRecovery(database, RecoveryOptions{...})`. Separately attest complete
per-account issuance highwaters with `AttestIssuance`, and absence of missing
financial evidence with `AttestFinancialReconciliation`. Proof hashes identify the
operator's external evidence; the SDK cannot authenticate that assertion for the
operator. Known missing signed evidence cannot be cleared by an assertion. `Step`
then verifies keys/addresses, replays bounded full history, checks original signed
transactions and reconciles the original journal before setting `COMPLETE`.
`AuthorizeOfflineCustody` is available only for watch/offline identities after
explicit local evidence checks; it grants no online chain readiness. Recovery
never signs, broadcasts or recreates an uncertain payment.

## Concurrency and cancellation

Every I/O/expensive operation accepts a context. Bound application work queues and
keep owner lifetimes explicit. Separate handles share durable generation, revision,
reservation and claim fences. Local lock immediately revokes later private
dispatch; already dispatched C work is retained until C returns. Close drains
accepted work and permits bounded durable cleanup of completed evidence. A canceled
transaction racing a SQLite commit is not proof of rollback. Prefer inspection
and reconciliation to assumptions about a deadline.

The SDK independently bounds native active/queued work, loaded handles, database
admission, RPC bytes/connections, scan events, per-operation candidate sets, query
pages and materialized bytes. Indexed keyset pages avoid complete-history sorts
or application-memory collection. Core's inherited wallet-history processing cost
is not claimed bounded by the SDK's own processing limits.

## MercaWeave and qualification boundary

Standard PQ uses separate authorization per input. MercaWeave shares eligible
authorization within appropriate groups and may reduce transaction size, fees and
congestion for qualified structures. Shared custody requires explicit group
distribution, retirement, permanent ownership and recovery responsibilities.
Configurable integration policies do not independently authorize spending. There
is no universal saving or finality guarantee. See the [MercaWeave guide](MERCAWEAVE.md)
for independent group/mixed wallets, bounded selection and monitoring, exact fees,
offline/watch-only PSBT, permanent issuance and recovery. Standard PQ readiness
grants no group authority. The accepted Python concurrent portable-group-export restriction
requires serialized Python completion; full authenticated backups preserve ownership.

The [executable example](../../sdk/go/examples/independent-wallet/main.go) creates
regtest custody and one address only. Compile it with `go build
./examples/independent-wallet`, then provide an absolute `-directory`, absolute
`-library` and `SDK_EXAMPLE_PASSWORD`. It never signs or spends. Store application
secrets through the application's approved secret-management mechanism.

Source/race/strict-cgo/sanitizer, real process interruption, isolated module
consumers, owned regtest and actual Python/TypeScript portable interoperability
are recorded separately in the SDK10.9 technical qualification. Race detection
does not establish C memory safety; C sanitizers do not establish Go concurrency
correctness. The unchanged native engine and SQLite shared library are not claimed
rebuilt with the new Go adapter instrumentation. This is development qualification
on the stated platform, with later SDK11–12 security/platform/stable-release gates.
