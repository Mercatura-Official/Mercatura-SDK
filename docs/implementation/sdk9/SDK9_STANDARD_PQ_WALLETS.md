# Independent Standard PQ wallets in TypeScript

These interfaces use the qualified libmercatura C ABI for private cryptography and
Core 1.0.4 for public chain data and transaction policy. They require no Python
installation, service or subprocess. SDK9.9 acceptance is recorded separately;
complete TypeScript SDK3–SDK8 parity also requires the later SDK9 subphases.

Use the qualified Node22.24.0 or24.24.0 Linux x86-64 environment, the packaged
Node-API adapter and the pinned native library. RPC and watch-only monitoring
can operate with native addons disabled. See
[the native integration guide](SDK9_NATIVE_INTEGRATION.md) and
[storage qualification](SDK9_STORAGE.md) for provenance and platform limits.
No unrestricted production, additional-platform or stable-release claim follows.

## Responsibilities and public interfaces

| Interface | Responsibility | Authority established |
| --- | --- | --- |
| `WalletIdentity`, `WalletSession` | Permanent public identity and scoped opaque custody | Custody access only |
| `WalletDatabase` | Existing wallet16 SQLite schema, permanent allocation and evidence | Persistence only |
| `EncryptedWallet` | Locked opening, authenticated unlock, password changes and imported children | Access to owned private material |
| `KeyManager`, `AddressManager` | Durable coordinate allocation and permanent receiving ownership | Explicit private issuance or authorized watching |
| `CoreBlockchainProvider` | Checked public Core identity, blocks, transactions, unspent outputs and mempool | Public observation only |
| `WalletStateStore` | Exact outputs, transaction history, immutable intents and checkpoints | No financial permission |
| `WalletSynchronizer` | Bounded chain/mempool processing and reorganization recovery | Completeness at a checked anchor |
| `WalletCoinSelector`, `SelectionPlan` | Exact deterministic bounded input planning | A preview; reservation requires authorization |
| `WalletFeePlanner`, `FundingPreview` | Owned change, ordered recipients, exact fees and resource checks | A preview |
| `StandardWalletSigner` | Immutable approval, one-time signing claim and native signatures | Explicit signing authorization |
| `WalletSubmitter` | Original-byte submission and public reconciliation | Separate explicit broadcast authorization |
| `StandardPSBT`, `WalletPSBT` | Bounded offline containers, approval, export, signing and acceptance | Separate explicit actions |
| `createBackup`, `restoreBackup` | Authenticated no-overwrite offline snapshots | Backup/restore authorization only |
| `WalletRecovery` | Trusted issuance/financial attestations and bounded historical replay | Readiness after every required gate |

Imports perform no financial, network, custody or database operation. Public
representations and arbitrary caller checkpoints never establish readiness.
Create and open databases in dedicated private local directories. Keep wallet,
submission journal, signed artifacts and recovery evidence together across restarts.
Close each store and native resource explicitly.

## Network, amounts and fees

Use an explicit `NetworkParameters` matching the configured node. The owned
qualification fixture uses `networkParameters('regtest', {mercaweaveHeight: 0n})`;
that setting is not a public-network override. Connection verification checks the
pinned genesis, network, signet authority where applicable and Core version.

One MCA is100 base units. Construct amounts using `new Amount(100n)` or exact
decimal parsing, never floating-point accounting. Aggregate balances are exact
`bigint` accounting integers; individual protocol amounts retain their monetary
range checks. Byte counts, conventional transaction weight, verification cost
and fee-accounting size remain separate concepts.

`FeeManager.quote` and `CoreBlockchainProvider.feeQuote` retain unavailable Core
estimates. They do not silently choose a fallback. Explicit rates must satisfy
relay/mempool minima and approved limits. `ExchangeFeeQuote` is the richer quote
export; the existing monetary `FeeQuote` remains available unchanged.
`measureAuthorization` measures public witness structure and does not verify
cryptographic authority. `FeeManager.measureSigned` additionally asks Core to
validate the actual candidate.

`dustThreshold` uses the pinned policy default with a two-unit lower bound.
`fundStandard` rejects an unapproved fee remainder; callers must explicitly allow
one. Repeated destinations stay separate ordered outputs with exact recipient
indexes. No implementation merges recipients or changes their approved amounts.

## Custody and address issuance

`EncryptedWallet.create` persists authenticated encrypted custody and returns a
locked wallet. `EncryptedWallet.open` also starts locked. Unlocking validates the
native root and current durable vault generation. Sessions never advertise signing
or broadcast readiness merely because private material is loaded.

`AddressManager.allocate(operation, {account, branch})` uses branch0 for receiving
and branch1 for change. Operation identities recover their original allocation;
conflicting reuse fails. Coordinates are reserved before asynchronous native work.
An interruption cannot recycle a possibly issued coordinate. Imported children
remain encrypted and bound to their original public ownership records.

`lock()` revokes local authority immediately. Native work already dispatched retains
its inputs until completion; subsequent private actions must still pass current
custody checks. A completed signed transaction is preserved and quarantined when
local authority was revoked. An interrupted signing claim never becomes permission
to create another signature or replacement transaction automatically.

Passwords are byte buffers. SDK-owned transient copies are cleared; callers remain
responsible for their own buffers. Wallet keys and ordinary native private handles
have no implicit JSON export. Portable private export is a separate explicit action.

## Monitoring and exact accounting

A watch-only deployment creates a `WalletIdentity` with `WalletKind.WATCH_ONLY`,
opens its `WalletDatabase`, and explicitly registers trusted addresses through
`AddressManager.watch(..., {authorize: true})`. It does not construct an
`EncryptedWallet` or receive a private wallet handle through monitoring interfaces.

Call `WalletSynchronizer.step()` repeatedly under the application's work budget.
Each call persists its bounded cursor and returns `SyncProgress`. Restart by
opening the same database and continuing. The controller scans actual public
transactions, attributes exact script matches, processes mempool dependencies and
retains uncertainty when public evidence disappears. Pruned/incomplete history
cannot establish complete balances.

`balances()` returns confirmed, unconfirmed, immature, unknown, conflicted and
reserved amounts separately. `available` is `null` until chain, mempool, recovery
and financial holds permit completeness at the checked anchor. A zero available
balance is distinct from unavailable evidence. Ordinary Core confirmations do not
guarantee finality.

Normal wallet selection retains the101-confirmation coinbase boundary. This is
separate from100-confirmation candidate-block eligibility. Reorganizations revisit
affected maturity buckets, inputs and receipts without releasing permanent claims.
SDK-side bounded processing does not close inherited SDK4-HISTORY-001 Core internal
wallet-history costs.

## Authorized payment workflow

The following is a function for an already configured owned environment. Calling
it is an explicit spending action; do not run it merely to inspect a wallet.
Recipients and fee limits come from the integrator's established financial policy.

```ts
import {
  Amount, FeeRate, FeeLimits, TransactionOutput, Address,
  WalletCoinSelector, WalletFeePlanner, StandardWalletSigner, WalletSubmitter,
  type EncryptedWallet, type CoreBlockchainProvider, type SubmissionJournal,
} from '@mercatura/sdk';

async function authorizedPayment(
  wallet: EncryptedWallet,
  provider: CoreBlockchainProvider,
  journal: SubmissionJournal,
  recipient: Address,
  amount: Amount,
  rate: FeeRate,
  limits: FeeLimits,
  operation: string,
) {
  // Establish complete public discovery before selecting funds. Issuing a new
  // change address also requires completing the resulting bounded rescan.
  const planner = new WalletFeePlanner(wallet);
  const change = await planner.issueChange(operation + '.change', {authorize: true});
  return {change, amount, recipient, rate, limits, operation, wallet, provider, journal};
}
```

After completing that discovery, use `WalletCoinSelector.plan`, then
`WalletFeePlanner.preview`. `baseSize` is an explicit conservative framing input
for selection; the preview rebuilds and checks the exact ordered transaction,
change, limits and estimated signed metrics. Preserve the preview for review.

Call `StandardWalletSigner.approve(operation, preview, {authorize: true})` to retain
the immutable request and reserve inputs. Keep its claim. Call
`sign(operation, {claim, authorize: true})` only after explicit signing approval.
It rechecks original historical previous transactions, current unspent evidence,
owned custody, chain anchor, reservations and fee policy before native signing.

Use `WalletSubmitter.broadcast(operation, {claim, authorize: true})` for separately
authorized submission. It sends the original retained bytes through a public-only
Core channel. It does not unlock or sign through a Core wallet. The database intent,
submission journal and Core are distinct durable boundaries; an interruption at
any boundary remains reconciliation-held. `reconcile` observes the original
transaction and never recreates or rebroadcasts it automatically.

## Offline PSBT and watch-only handoff

`preparePSBT(unsignedRaw, previousTransactions)` creates a public Standard PQ
container with complete original previous transactions. `StandardPSBT.parse`
rejects duplicate/ambiguous fields, unsupported signing substitutions, invalid
previous-output evidence and trailing data. Unknown fields survive qualified merge.

`WalletPSBT.approve` fixes recipients, owned change indexes and exact fee limits.
`export` permanently records the handoff before another signer can act.
`sign` needs the established private wallet and explicit authorization; optional
partial signing is explicit. `accept` merges with original evidence and verifies
all supplied native signatures before retaining the completed transaction.

A watch-only instance can prepare, approve, export and accept a separately signed
result. It cannot sign or obtain private custody through that interface. Unsigned,
unexported requests may be explicitly cancelled. Exported, started or completed
signing keeps its reservations and original artifacts. PSBT processing itself is
not financial submission.

## Backup, portable records and recovery

`createBackup` uses the authenticated MCA6BKP1 format, bounded SQLite snapshots,
fixed-size authenticated chunks and the existing native wallet key. Supply the
submission journal whenever permanent wallet submission intents exist. A missing
indispensable journal prevents publication. Existing destinations are never
replaced. A published valid backup remains present even if its later receipt write
fails.

`restoreBackup` authenticates before opening SQLite, verifies exact file digests,
public identity, private root and imported children, rewraps custody and publishes
a new private directory. The wallet opens locked and remains recovery-held.
`backupFreshness` reports `UNKNOWN`, `CURRENT` or `STALE`; authentication alone is
not freshness evidence.

`exportSeedRecord` and `exportPrivateRecord` require explicit authorization and
write sensitive native portable records to private files without overwrite.
`restorePortable` preserves their supported native format and original receiving
ownership. It establishes a recovery hold, not a complete issuance/history claim.
An exhausted uint32 highwater is never truncated into a reusable coordinate.

`WalletRecovery.attestIssuance` requires independently trusted complete account and
branch highwaters. `attestFinancialReconciliation` requires separately trusted
complete financial evidence and an explicit no-missing-operation assertion. Hashes
identify that evidence; an arbitrary hash does not make an incomplete ledger true.
Do not guess highwaters or infer financial completeness from an absent mempool item.

Continue `WalletRecovery.step` through bounded key/address reconstruction, historical
replay and original-operation reconciliation. Missing signatures, submission records,
public observations or unresolved claims keep readiness closed. Offline custody
readiness is separately authorized for supported offline/watch-only roles and never
claims chain completeness or spendability.

Supported offline format interoperability is qualified separately from direct live
or concurrent database interchange. Maintain durable, private copies of required
logs and fixtures. Sole copies of essential evidence must not live in disposable
system temporary directories.

## MercaWeave alternatives and inherited limits

Standard PQ authorizes each input separately. MercaWeave is appropriate when inputs
are eligible for approved shared authorization; complete group-wallet behavior has
its own SDK9.10 gate. Potential transaction-size, fee, storage and congestion benefits
depend on actual eligibility and transaction structure. Do not promise universal
savings. Keep custody boundaries, group distribution, retirement and recovery evidence
permanent, configure policies explicitly, and retain Standard PQ when separate
input authorization is required.

Exchange and merchant settlement remain distinct higher-level policies:24 and6
confirmations respectively by default, both configurable under their qualified
rules. Neither ordinary confirmation policy is guaranteed finality. Notifications,
previews and schedules never constitute spending authorization.

Preserve SDK3-BUILD-001 for affected Python builds, coinbase maturity distinctions,
ordered repeated-destination construction, SDK4-HISTORY-001 and the native runtime
sanitizer restrictions. Core, frozen specifications and native cryptographic
algorithms are unchanged by these language controllers.
