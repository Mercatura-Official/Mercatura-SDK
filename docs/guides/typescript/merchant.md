# TypeScript merchant integration

Use the private development package `@mercatura/sdk` at `1.0.0-dev`. Its qualified
Node and native requirements are in the package README and SDK9 dependency
inventory. The package supports ESM and CommonJS independently, strict TypeScript
declarations and exact `bigint` accounting. No Python runtime, web framework,
hosted service or new database provider is required by an application.

An `Amount(123n)` is 123 base units, or 1.23 MCA. Never convert financial values to
JavaScript floating point. Keep requested, observed, accounted, confirmed, settled
and refunded values distinct. Historical totals can exceed a single transaction's
monetary limit; the API retains exact integer totals rather than imposing a
lifetime transaction count or monetary record ceiling.

## Checkout and point of sale

`PaymentURI`, `parsePaymentURI` and `QRPayload` implement `mercatura:` requests for
Standard PQ and MercaWeave addresses on an explicitly verified network. URI amounts
are exact MCA decimal text. Labels and messages use canonical UTF-8 percent
encoding; literal plus signs are not form-encoded spaces. Required fields use the
qualified `req-` aliases. Duplicate names, alias ambiguity, malformed escapes and
unknown required fields fail validation. Supported unknown optional fields are
validated then ignored, consistent with the established parser contract. Core Qt
PrettyDecoded retains some reserved escapes in internal labels/messages; the SDK
returns fully decoded UTF-8 semantic text, matching accepted Python behavior.
Core destination and exact monetary interpretation remain unchanged.

URI validity and GUI display limits are separate. The adapter applies a conservative
255-byte UTF-8 QR budget, byte mode and error correction L. Core Qt's
255-character GUI limit is distinct; neither limit defines general URI validity. Applications
provide an explicitly configured renderer through `QRRenderer`; the SDK does not
install an image or QR dependency. A valid larger URI need not fit that display.

An administrator explicitly opens the existing `SQLiteExchangeStore`, constructs
a `MerchantStore` with an `ExchangeIdentity`, registers a merchant and binds its
wallet. `IndependentMerchantIssuer` reuses `AddressManager` or
`GroupAddressManager`. `RPCMerchantIssuer.open` reuses `AddressAllocator` and the
existing verified Core wallet and backup path. These controllers issue permanent
unique receiving addresses; they do not create another wallet engine.

Construct `MerchantAddressAllocator`, then `InvoiceService` with an independently
verified `BlockchainProvider`. `InvoicePolicy` defaults to six confirmations and
1,800 seconds. `create(invoiceId, orderReference, new Amount(123n), {authorize:true})`
persists the original amount, receiving identity, creation time, expiry and policy.
An identical request recovers that invoice. Conflicting reuse fails safely.
Never replace an original order reference merely to bypass an unresolved issuance.

`InvoiceReader.get` returns the original invoice or `null`; `page` uses bounded
keyset enumeration. `InvoiceLifecycle.expire` and `cancel` require explicit
authorization. Expiry, cancellation and merchant retirement never erase receiving
ownership or an incoming payment. Reconcile interrupted issuance through the
original allocator operation and verified backup evidence.

## Monitoring, accounting and settlement

Use `CoreReceiptSource.open` over the existing `DepositMonitor`, or
`NativeReceiptSource` over a `WalletSynchronizer` and the established wallet ledger.
Create `MerchantPaymentMonitor`, `MerchantSettlementEngine` and, where applicable,
`InvoicePaymentHandling`. Advance them with explicit bounded `step` operations and
persist their existing SQLite checkpoints. A step reporting incomplete work is not
financial readiness. Source continuity, ownership and current chain evidence must
all be established before current totals or refund budgets are available.

Every receipt is identified by network, transaction and output index. Repeated
observations cannot create a second receipt or settlement effect. Multiple partial
payments retain their separate evidence and exact aggregate total. Excess payments
remain recorded. `InvoiceHandlingPolicy` preserves the original review/accept
choices for late and excess amounts; no policy silently changes the obligation,
recipient or refundable destination. Unknown historical broadcast time is not
invented from the date of a later replay.

Merchant settlement defaults to six configurable confirmations, approximately
15 minutes at the 150-second target spacing. The exchange default stays at
24 confirmations, approximately 60 minutes. These estimates are not guarantees.
Observation, confirmation, merchant settlement, consensus maturity and future
instant finality are distinct. Zero-confirmation display never means final or
guaranteed payment. Coinbase eligibility preserves the established candidate-at-100
versus normal Core wallet selection-at-101 distinction.

The settlement queue reevaluates height thresholds even when a receipt's own block
remains active during a later-block reorganization. Confirmation loss reverses
eligibility with permanent evidence. Reconciliation holds close current financial
readiness; a previously visible balance does not override a fresh hold.

## Events and application callbacks

Open a `SQLiteEventStore` with `MerchantEventStream.identity`, construct the stream,
subscribe an independent consumer, then publish bounded outbox pages. `read` returns
immutable event identities and copied exact body bytes. Acknowledge only after
application processing succeeds. Callback failure leaves the event replayable.
Application event delivery is at least once; distributed exactly-once delivery is
not claimed. Notifications never authorize refunds, settlement disbursement or any
other spending. Authenticated webhook integration has its separate SDK9.13 gate and
must preserve the approved wire contract.

## Refunds

`RefundService.open` composes a merchant settlement engine and an existing
`WithdrawalService` over a separately bound merchant finance wallet. Establish a
refund destination explicitly; original transaction input addresses are not refund
instructions. `preview` is nonauthorizing and returns the exact principal budget
separately from estimated network fees. `authorize` binds the original invoice,
refund identity, destination, amount, fee limits and approval digest permanently.
Multiple partial refunds consume the shared durable principal budget; concurrent
authorization cannot exceed the eligible amount.

Use the original `claim`, `reserve`, `construct`, `fund`, `sign`, `validate`,
`broadcast` and `reconcile` workflow. Funding, signing and submission require their
own explicit `authorize:true`. A grant, invoice, callback or preview does not supply
that consent. When submission is uncertain, retain the original signed bytes,
reservation, principal budget and operation identity. `recoverSubmission` recovers
only that operation; never recreate a possibly executed transaction. Cancellation
releases a principal reservation only after established non-submission evidence.

## Treasury, payouts and consolidation

`MerchantPayouts.open` wraps `BatchWithdrawalService`, an explicit destination allow
list, immutable configuration identity and `LiquidityPolicy`. `balance` and
`preview` establish neither a reservation nor spending authorization.
`authorizePayout` and `authorizeBatch` bind original instructions. `enqueue` and
`previewSchedule` schedule only existing explicit approvals. Repeated destinations
remain separate ordered outputs; no silent aggregation occurs. Each execution
rechecks liquidity, adding back only its own existing reservations.

`MerchantColdTreasury.open` wraps `TreasuryService`. Provision an offline manifest
using `merchantCustodyIdentity(instance, merchant, localId)`; register that manifest
explicitly. `authorizeTransfer` prepares hot-to-cold work. `requestReplenishment`
returns a public `TreasuryEnvelope` for the established offline signer. Import and
submit the original signed PSBT through `claimReplenishment`,
`importReplenishment` and `broadcastReplenishment`. Keep the cold private wallet
offline; an operator isolation assertion is not physical-isolation proof by the SDK.

`MerchantConsolidation.open` composes the existing Core consolidation engine and
validates source and target merchant bindings. A permanent customer receiving
address cannot be repurposed as an internal treasury destination.
`IndependentMerchantConsolidation` exposes only the existing SDK7 group planner's
nonfinancial preview; an independently authorized wallet signer must still approve
any later spend. Byte size, weight, verification cost and fee-accounting size remain
separate. Comparisons use a hypothetical same-count Standard PQ baseline and never
claim a global optimum or universal savings.

## Multi-merchant, watch-only and application access

`MerchantProcessor` supports single-merchant, noncustodial, explicitly authorized
custodial and watch-only gateway deployments. `ProcessorPolicy` and permanent wallet
roles bind each scope. Merchant identities, invoices, outputs, balances, refunds,
events, reconciliation and spending remain separate. A single-merchant deployment
cannot substitute a new merchant after retiring its original identity.

`MerchantAccessAdmin` creates immutable application grants and durably revokes them.
Actor and grant identifiers are metadata, not authentication credentials; the host
application authenticates callers before selecting these capabilities. Financial
grants require a configured financial role, the matching original engine approval
policy and separate explicit spending authorization.

`MerchantClient` returns scoped invoice, monitoring, event and financial APIs.
Permission, role, merchant scope and revocation are checked per operation.
Read-only facades expose neither their private underlying service nor custody
handles. In watch-only or noncustodial deployments, even a READ financial facade
rejects private refund, payout, cold-treasury and consolidation services. Only a
genuine key-free `IndependentMerchantConsolidation` planner is eligible there, with
a WATCH_ONLY database, no private vault and no group owner wallet. Monitoring also
requires a genuine public source. Trusted direct SDK objects remain administrator
capabilities; this integration boundary is not a sandbox against arbitrary code
executing inside the same process.

An owner-side `WatchOnlyMerchantIssuer` may mirror original public issuance into a
gateway database, but must not be handed to that gateway as an issuance capability.
The gateway receives public records, invoice metadata and independent monitoring.

## MercaWeave custody and recovery

MercaWeave is appropriate when inputs share eligible authorization under an approved
custody boundary. Grouped signatures can reduce transaction size, fees and stored
witness data and can reduce network congestion. Actual savings depend on group
eligibility and transaction structure; separate Standard PQ authorization remains
the alternative. Configure group and receiving policies explicitly. Never group
across unauthorized merchants or custodians.

Preserve original group commitments, namespace inventories, distribution and
retirement evidence, issuance order/customer mappings, signed transactions and
submission journals. Portable public group records alone do not prove complete
issuance or retirement history. Authenticated backups require independently current
issuance and financial attestations plus bounded chain replay before spending.
Retirement blocks new distribution while retaining permanent ownership and original
operation recovery. The inherited Python concurrent portable-export restriction
remains documented; no concurrent live database interchange is claimed.

## Restart, bounds and maintained restrictions

Store databases, authenticated backups, original signed bytes, journals and important
continuation evidence in persistent private directories. Close stores, consumers,
wallets, native handles and RPC clients explicitly. Resume the same operations and
checkpoints after interruption. Do not erase recovery holds or financial evidence to
make a balance appear ready. Bounded keyset queries and explicit work limits apply;
the inherited Core internal wallet-history RPC cost limitation remains.

Dependency, package, source, installed-consumer, isolated-regtest and final acceptance
evidence are separate recorded gates. Preserve the SDK3 restricted Python build
conditions, coinbase distinction, ordered repeated-destination restriction and
SDK4-HISTORY-001. No unrestricted production, stable-release or cross-platform
qualification is claimed. This phase changes no Core source, binaries or policy.
