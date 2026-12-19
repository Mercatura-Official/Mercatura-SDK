# Merchant treasury and payouts

Use the existing SDK4 `AccountingService`, `BatchWithdrawalService` and
`TreasuryService` with `MerchantPayouts` and `MerchantColdTreasury`. These facades
add merchant ownership, permanent local identities, explicit destination policies
and scoped custody names. They create neither a new wallet engine nor a database
backend. The underlying registry, accounting source and merchant binding must
identify the same instance, network and authorized financial wallet.

Configure a `MerchantWalletBinding` with explicitly approved spending capability
when establishing financial custody. Monitoring and address issuance bindings do
not acquire spending authority through these interfaces. Noncustodial merchants
operate their own wallet and signing infrastructure. An authorized custodial
processor must provision each merchant's separate binding and spending policy.
The SDK never assumes custody or silently moves funds between merchants.

Invoice settlement and wallet liquidity answer different questions. Use
`settlement_preview(settlement_engine, invoice_id)` for the original invoice's
current policy eligibility, or `MerchantSettlementEngine` directly for monitoring.
Its default is six confirmations; individual invoices can configure another count.
This is gross original receipt eligibility: use `RefundService.balance` and
`totals` for reserved and refunded principal. `MerchantPayouts.balance` reports the
selected financial wallet's currently available eligible, unreserved liquidity,
which may include separately funded operating capital. Do not treat any of these
figures as interchangeable or as guaranteed finality. The exchange default remains
24 confirmations. At the 150-second target spacing, six and 24 confirmations are
approximately 15 and 60 minutes; neither duration is guaranteed. Ordinary wallet
spend eligibility and consensus maturity are separate from merchant settlement.

Create `MerchantPayouts` with a configured tuple of allowed typed destinations and
a `LiquidityPolicy(minimum, target, maximum)`. Creating a new configuration needs
explicit authorization; an existing configuration identity recovers only identical
terms. A deliberately new configuration identity can establish another approved
policy. Destinations are never inferred, replaced or redirected. All monetary
constructors take integer base units: one MCA is 100 units.

`preview(destination=..., amount=..., fee_limits=...)` reports a bounded liquidity
preview and explicit fee ceiling. It creates no spend or input reservation.
`authorize_payout(local_id, ..., authorize=True)` records immutable intent before
calling the existing approval policy. A retry uses the original identity and terms;
a conflicting reuse fails. Authorization alone does not guarantee future liquidity.
The per-step policy rechecks available funds before reserving, constructing,
funding, signing, validation and submission. This operation's own reserved inputs
are accounted for; another worker's reservations remain unavailable. Incomplete
inventory or readiness produces a hold or rejection, never a sampled balance
presented as complete. The policy's minimum retained liquidity is enforced at
execution. The configured target/maximum are observations, not automatic transfers.

For batching, explicitly configure the existing exchange's batching opt-in and
`BatchPolicy`. Authorize individual payouts, then `enqueue` their original IDs.
`preview_schedule` returns only this merchant facade's payout membership. Neither
queueing nor scheduling signs or submits anything. Call `authorize_batch` with
the selected local IDs and explicit fee limits/approval. Batch membership and
each original recipient remain permanent. The existing ordered construction path
preserves output order and identity; it does not silently combine repeated
destinations. The SDK4 batching policy controls interval, maximum members, bytes,
weight and verification cost.

An owned claim drives `reserve`, `construct`, `fund`, `sign`, `validate`,
`broadcast` and `reconcile`. Funding, signing and submission each require their
explicit authorization. Financial readiness and actual recipient/fee checks stay
in the existing controller. Retain claim tokens in private durable worker storage.
Keep one bounded active authorization call per controller. Concurrent admission
can fail with resource error 9011; separate workers still rely on transactional
input exclusion and original identities.

For cold custody, compute `merchant_custody_identity(instance, merchant, local_id)`
before provisioning the offline manifest. This public name grants no authority.
The offline worker uses the existing `OfflineCoreSigner` and native Core backup,
restore and rescan qualification to export an `OfflineCustodyManifest`. Pin that
manifest and its independently verified recovery evidence in the existing
`ConfiguredOfflineVerifier`. `MerchantColdTreasury.register_custody` checks the
merchant namespace and delegates the manifest, destination and recovery checks to
`TreasuryService`. No private cold keys, backups or cold RPC credentials belong in
the online treasury interface. An SDK assertion does not prove physical isolation.

`authorize_transfer` uses an established cold destination. For cold replenishment,
`request_replenishment` returns the original public `TreasuryEnvelope`; the offline
signer explicitly signs the exact request using the pinned backup and allowed hot
destination. Transfer the signed PSBT through an authenticated file handoff.
`claim_replenishment`, `import_replenishment` and `broadcast_replenishment` reuse
SDK4's input ownership, exact amount, fee, recipient and signed-artifact validation.
The offline signer remains a separate wallet workflow. Offline operation must
meet the existing network-disabled and zero-connection readiness conditions.

An uncertain submission retains its original bytes, reservations and identity.
Explicit `recover_submission` or `recover_replenishment` grants reconciliation
alone. Never rebuild or blindly resubmit it. `cancel` is restricted to owned,
known unsubmitted operations. Preserve original claim tokens, journals, handoff
files, public manifests and recovery evidence across restarts. If original proof
or claim ownership is missing, quarantine the operation for operator reconciliation;
do not claim unrestricted automatic recovery. Notification delivery never grants
financial authorization. A confirmed SDK4 transaction means an active-chain
observation, not guaranteed finality.

MercaWeave receiving and payout destinations use the existing wallet interfaces.
Eligible inputs with shared authorization may reduce signature bytes, fees and
storage, helping reduce network congestion. Savings depend on actual input
eligibility and transaction structure; bytes, weight, fee-accounting size and
verification cost remain distinct. Configure group and consolidation policies
deliberately. Preserve group custody, issued-address ownership, native backups and
recovery responsibilities; never group funds across unauthorized merchant or
custody boundaries. Standard PQ is an available alternative. SDK6/SDK7 independent
wallet and PSBT workflows remain available for independent custody; this facade
uses the qualified Core-backed treasury and batch controllers.

Qualification uses owned pinned Core regtest fixtures and synthetic funds, including
separate online/offline nodes, actual native backup/restore, a MercaWeave receipt,
PSBT replenishment, ordered payout batching and competing reservations. Production,
platform, release and inherited SDK3–SDK7 maintenance restrictions remain in force.
