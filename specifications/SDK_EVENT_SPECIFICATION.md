# Mercatura SDK Events, Confirmations and Reorganizations

Specification version: 1.0
Development phase: SDK2.14
Status: Approved architecture; implementation qualification pending.
Core reference: CORE_REFERENCE_COMMIT

## 1. Scope

Define shared event infrastructure for Python,
TypeScript and Go.

Support wallets, exchanges, merchants and independent
applications through one reusable event architecture.

Reuse existing blockchain, transaction, wallet,
accounting and RPC interfaces.

Do not implement a separate blockchain consensus engine.

## 2. Event sources

Supported event sources:

- RPC_POLLING
- ZMQ
- LOCAL_OPERATION
- HISTORICAL_RESCAN

RPC polling is the mandatory baseline.

ZeroMQ is an optional notification accelerator.

Local operation events describe SDK activity and do
not independently establish blockchain acceptance.

Historical rescanning supports recovery and reconciliation.

## 3. Authoritative financial state

Notifications are observations or change signals.

Financial settlement requires authoritative Core
verification and applicable readiness checks.

Do not authorize credits, fulfillment, refunds or
withdrawals solely from a notification.

Do not treat ZeroMQ delivery as proof of confirmation.

## 4. Network and source identity

Associate every stream with an explicit genesis hash,
source identity and logical stream identifier.

Verify the configured Core network before processing
financially relevant observations.

Do not merge unidentified network streams.

Network mismatches fail closed.

## 5. Subscriptions

Support filtering by:

- Event category
- Wallet identity
- Address
- Transaction identifier
- Invoice identifier
- Deposit identifier
- Withdrawal identifier
- Refund identifier

Subscriber filtering must not suppress internal
reconciliation of relevant chain changes.

Enforce applicable merchant and wallet isolation.

## 6. Normalized event envelope

Every normalized event contains:

- Schema version
- Event identifier
- Event type
- Genesis hash
- Source identifier
- Source type
- Stream identifier
- Local sequence
- UTC observation timestamp
- Typed payload

Optional metadata includes correlation identifiers
and historical replay indicators.

Observation timestamps are not proof of original
transaction broadcast times.

Local sequence numbers are distinct from Core
notification counters.

## 7. Blockchain event categories

Support:

- BLOCK_CONNECTED
- BLOCK_DISCONNECTED
- CHAIN_TIP_CHANGED
- CHAIN_SYNC_CHANGED
- CHAIN_REORGANIZED
- HISTORICAL_SCAN_PROGRESS
- CHAIN_RECONCILIATION_REQUIRED

A tip notification does not necessarily represent
every intermediate connected block.

Reconcile ancestry before deriving missing block events.

## 8. Transaction event categories

Support:

- TRANSACTION_DETECTED
- MEMPOOL_OBSERVED
- TRANSACTION_CONFIRMED
- CONFIRMATIONS_CHANGED
- CONFIRMATION_THRESHOLD_REACHED
- CONFIRMATION_THRESHOLD_LOST
- TRANSACTION_CONFLICTED
- TRANSACTION_REPLACED
- TRANSACTION_EVICTED
- TRANSACTION_REORGANIZED
- TRANSACTION_STATUS_UNKNOWN

Distinguish txid and wtxid.

Do not infer a specific removal reason from
mempool disappearance alone.

## 9. Wallet event categories

Support:

- WALLET_LOADED
- WALLET_LOCKED
- WALLET_UNLOCKED
- WALLET_BALANCE_CHANGED
- WALLET_ADDRESS_ISSUED
- WALLET_RECOVERY_PROGRESS
- WALLET_READINESS_CHANGED

Wallet events may be derived from authoritative
wallet observations or completed local operations.

Not every wallet event has a corresponding
native Core notification topic.

## 10. Exchange event categories

Support:

- DEPOSIT_DETECTED
- DEPOSIT_CREDIT_ELIGIBLE
- DEPOSIT_REORGANIZED
- WITHDRAWAL_SUBMITTED
- WITHDRAWAL_CONFIRMATIONS_CHANGED
- WITHDRAWAL_RECONCILIATION_REQUIRED

Reuse the approved exchange accounting architecture.

External exchange ledgers remain authoritative
for their own accounting mutations.

## 11. Merchant event categories

Support:

- INVOICE_CREATED
- PAYMENT_DETECTED
- PARTIAL_PAYMENT_RECEIVED
- INVOICE_PAID
- INVOICE_EXPIRED
- LATE_PAYMENT_RECEIVED
- EXCESS_PAYMENT_RECEIVED
- PAYMENT_REORGANIZED
- REFUND_STATUS_CHANGED

Reuse the approved merchant payment architecture.

Do not equate payment settlement with merchant
fulfillment or delivery of goods.

## 12. Operational event categories

Support:

- CONNECTION_CHANGED
- EVENT_SOURCE_GAP
- EVENT_DELIVERY_FAILED
- RECONCILIATION_REQUIRED

Operational events communicate uncertainty and
recovery requirements.

They must not falsely indicate financial readiness.

## 13. Monitoring defaults

Active RPC polling interval: 5 seconds.

Initial degraded retry interval: 15 seconds.

Maximum degraded retry interval: 60 seconds.

Maximum concurrent reconciliation per stream: 1.

Automatic historical reconciliation is enabled.

Automatic financial mutations are disabled.

Intervals are configurable engineering defaults,
not guaranteed detection latency.

Use bounded retry scheduling and avoid overlapping
reconciliation operations for one logical stream.

## 14. Core RPC baseline

Reuse the pinned Core interfaces:

- getblockchaininfo
- getbestblockhash
- getblockhash
- getblockheader
- getblock
- getchaintips
- getrawmempool
- getmempoolentry

Use waitfornewblock, waitforblock and
waitforblockheight where supported and appropriate.

Blocking RPC operations require bounded timeouts
and cancellation handling.

Do not require ZeroMQ for baseline operation.

## 15. Wallet reconciliation RPCs

Reuse:

- listsinceblock
- listtransactions
- gettransaction
- getwalletinfo
- listunspent
- rescanblockchain

Use wallet-scoped RPC routing.

listsinceblock supports removed transaction reporting
and returns a lastblock checkpoint.

The removed array is not a complete standalone
description of current transaction state.

Reconcile affected transactions against current
authoritative wallet and blockchain information.

Do not assume historical block data is available
on pruned nodes.

## 16. Wallet processed-block checkpoints

Use lastprocessedblock where exposed by Core.

Wallet processed height and hash must be evaluated
against the applicable active-chain state.

A synchronized node does not necessarily imply
a synchronized or recovery-ready wallet.

Apply all previously specified PQ and MercaWeave
accounting and recovery readiness requirements.

## 17. ZeroMQ capability discovery

Core source contains:

- hashblock
- hashtx
- rawblock
- rawtx
- sequence

getzmqnotifications is available only when the
applicable runtime supports the interface.

Source presence does not establish runtime availability.

The audited SDK development runtime does not expose
getzmqnotifications in its public RPC help inventory.

RPC polling remains fully supported without ZeroMQ.

## 18. ZeroMQ message framing

A Core notification contains three frames:

1. Topic.
2. Message body.
3. Four-byte little-endian unsigned message counter.

Reject malformed frame counts and counter lengths.

Validate topic-specific body lengths and configured
resource limits before processing.

The message counter is uint32.

Track counters per configured publisher/notifier
identity and topic.

Do not compare counters from unrelated publishers.

## 19. ZeroMQ hash representation

Hash notification bodies contain 32-byte hashes in
the byte order used by RPC display identifiers.

Convert these bytes directly to lowercase hexadecimal
for RPC-compatible identifiers.

Do not reverse the bytes a second time.

Raw transaction notifications include witness
serialization in the pinned implementation.

Do not confuse transaction identifiers with
witness transaction identifiers.

## 20. ZeroMQ sequence topic

The sequence body begins with:

- 32-byte hash
- One-byte ASCII event label

Block labels:

- C: block connected
- D: block disconnected

Block sequence bodies are exactly 33 bytes.

Mempool labels:

- A: transaction accepted
- R: transaction removed

Mempool sequence bodies additionally contain an
eight-byte little-endian unsigned mempool sequence.

Mempool sequence bodies are exactly 41 bytes.

Reject unknown labels and invalid body lengths.

## 21. Notification counter semantics

The four-byte message counter is distinct from the
eight-byte mempool sequence.

Message counters increment modulo 2^32.

A transition from 4294967295 to zero can represent
normal counter wraparound.

A discontinuity requires reconciliation unless
already explained by established source state.

A repeated counter alone does not establish that
two notifications contain identical data.

Publisher restart and reconnection require
authoritative reconciliation.

Do not assume mempool sequence values are consecutive
across all observable notification types.

## 22. ZeroMQ reliability

ZeroMQ notifications may be missed or duplicated.

Initial subscription is not proof of complete history.

Do not assume uninterrupted delivery.

On startup, reconnect, source restart or detected gap,
reconcile against authoritative RPC state.

Treat hashblock as a tip signal rather than proof
that every intermediate block was delivered.

Use sequence notifications as reconciliation hints.

Do not expose unauthenticated notification endpoints
to untrusted networks.

## 23. Confirmation calculations

For a transaction in a verified active-chain block:

    confirmations = tip_height - block_height + 1

Require nonnegative heights and block_height not
greater than tip_height.

An unconfirmed transaction has zero confirmations.

Unknown, unavailable and conflicted transaction states
remain distinct from ordinary unconfirmed status.

Do not calculate positive confirmations for an
inactive-chain block.

## 24. Confirmation thresholds

Default merchant and exchange threshold: 6.

Default zero-confirmation settlement: disabled.

Coinbase maturity: 100 blocks under the pinned Core
consensus reference.

Support configurable positive confirmation thresholds
and amount-dependent policies.

Maturity and settlement thresholds are separate
conditions.

Confirmations are not guarantees of irreversibility.

## 25. Reversible confirmation state

Confirmation counts can increase or decrease.

Emit threshold-reached events when an applicable
threshold changes from unsatisfied to satisfied.

Emit threshold-lost events for the reverse transition.

Recompute applicable financial readiness.

Do not erase historical settlement or fulfillment
records when current eligibility changes.

## 26. Chain checkpoints

Persist both height and block hash.

Associate checkpoints with the network genesis,
authoritative source and logical stream.

A height-only checkpoint is insufficient.

Persist the applicable wallet reconciliation cursor
separately from the node chain checkpoint.

Do not advance a checkpoint beyond durably
reconciled local state.

## 27. Reorganization detection

Compare the stored chain checkpoint with current
authoritative active-chain membership.

If the stored block is no longer active, identify
the common ancestor using verified ancestry.

Handle same-height replacement, shorter active
chains and multi-block reorganizations.

Do not select chains using block height alone.

Core remains authoritative for chain selection.

## 28. Reorganization processing

Process disconnected blocks in descending height order.

Process newly connected blocks in ascending height order.

Reconcile affected transaction and wallet state.

Suspend affected financial readiness while the
reconciliation result is incomplete or uncertain.

Publish reconciled settlement transitions only after
applicable authoritative verification.

If the chain changes during reconciliation, detect
the inconsistency and repeat or resume safely.

Multiple RPC calls are not an atomic chain snapshot.

## 29. Deep reorganizations

Default retained recent-block history: 2048 blocks.

This is a local storage and recovery parameter,
not a consensus reorganization limit.

If the common ancestor cannot be established using
retained history, require broader reconciliation.

If historical data is unavailable, remain in
reconciliation-required state.

Never invent missing historical information.

## 30. Durable event journal

Use a replaceable storage interface.

SQLite is the default local implementation.

Persist:

- Normalized events
- Chain checkpoints
- Wallet reconciliation cursors
- Subscription acknowledgement cursors
- Delivery attempts and outcomes
- Reconciliation state

Commit related local accounting transitions and
event records atomically where possible.

External RPC calls and external accounting systems
cannot share an assumed local database transaction.

## 31. Event identity and ordering

Assign a durable unique event identifier.

Preserve the identifier during replay and retry.

Assign monotonically increasing local sequence
numbers within each logical stream.

Represent shared uint64 sequence values as canonical
decimal strings to avoid JavaScript precision loss.

Do not wrap local durable sequence numbers.

Exhaustion requires explicit stream lifecycle handling.

Do not promise global ordering across independent
streams, nodes or external systems.

## 32. Delivery guarantees

Provide at-least-once delivery for durably recorded
events while the applicable journal is available.

Consumers must process events idempotently.

Do not promise exactly-once delivery across
external application boundaries.

Do not claim at-least-once delivery for raw ZeroMQ
notifications.

## 33. Subscription acknowledgement

Persist acknowledgement cursors per subscription
and logical stream.

Advance acknowledgement only after successful
applicable consumer processing.

Do not skip unresolved earlier events when advancing
a contiguous acknowledgement cursor.

Repeated acknowledgement is idempotent.

Reject acknowledgement beyond the delivered
or available applicable event range.

## 34. Replay and history recovery

Resume from the last acknowledged durable cursor.

Preserve original event identity and sequence.

A replay indicator describes delivery context,
not a new financial event.

If requested history has been deleted or is unavailable,
return an explicit reconciliation-required result.

Do not silently advance past unavailable history.

## 35. Resource limits

Default pending in-memory queue: 4096 events.

Default retrieval batch: 100 events.

Maximum retrieval batch: 1000 events.

Maximum serialized event payload: 262144 bytes.

Default acknowledged event retention: 30 days.

These are SDK resource defaults, not Core consensus
or network message limits.

Raw block and transaction ingestion require their
own applicable resource limits.

Do not place arbitrary raw blocks in normalized
event payloads.

## 36. Backpressure and retention

Do not silently discard financially relevant events
when an in-memory queue fills.

Pause subscriber delivery and recover from the
durable journal where possible.

If durable storage fails, suspend affected readiness
and require reconciliation.

Do not delete unacknowledged financial events solely
because the retention period has elapsed.

Retention must respect applicable subscription
acknowledgements and recovery requirements.

## 37. Crash and restart recovery

Restore durable checkpoints and event cursors.

Verify network and authoritative source identity.

Compare stored chain state against current Core state.

Reconcile interrupted or uncertain operations.

Do not assume a clean previous shutdown.

A restored local database is not independent proof
that no events or financial operations occurred later.

Apply the approved rollback and recovery policies.

## 38. Consumer interfaces

Support callbacks, asynchronous subscriptions and
bounded event retrieval.

Provide cancellation and graceful shutdown.

Slow or failing subscribers must not indefinitely
block authoritative chain reconciliation.

Persist delivery failures and allow bounded retries.

Do not run unbounded callback queues.

## 39. Webhook integration

Reuse the approved merchant webhook architecture.

Require HTTPS, HMAC-SHA3-384 authentication,
dedicated secrets, event identity and replay protection.

Use bounded delivery attempts and durable outcomes.

Webhook retries preserve the original event identity.

Exact authentication envelope, timestamp tolerance
and retry schedule remain implementation decisions.

## 40. Multiple-node monitoring

Support explicitly configured independent Core sources.

Use one designated authoritative node per
reconciliation context by default.

Secondary nodes provide additional observations.

Conflicting observations require explicit handling.

Do not silently select the node reporting the
highest block height.

Authority changes require network verification
and reconciliation before financial processing resumes.

## 41. Security and privacy

Treat incoming event data as untrusted.

Validate schemas, network identity, resource limits
and applicable authorization boundaries.

Protect journals and subscription configuration.

Never include wallet seeds, private keys,
passphrases or RPC credentials in event payloads.

Apply bounded and redacted diagnostic logging.

## 42. Financial readiness

Required conditions include applicable:

- Verified network
- Qualified compatibility
- Synchronized blockchain
- Synchronized wallet
- Complete accounting
- Reconciled chain checkpoint
- Reconciled wallet recovery
- Available durable journal

Unknown required conditions fail closed.

Event delivery availability is not equivalent
to financial readiness.

## 43. Permanent validation

Reference and implementation tests cover:

- Confirmation arithmetic and boundaries
- Coinbase maturity
- Threshold rollback
- Reorganization ordering
- Same-height replacement
- Deep history reconciliation
- ZeroMQ framing and byte order
- Message counter wraparound
- Duplicate and missing notifications
- Durable event uniqueness
- Subscription acknowledgement
- Network isolation
- Backpressure and retention
- Crash and restart recovery

## 44. Core test reuse

Relevant pinned Core tests include:

- interface_zmq.py
- mempool_reorg.py
- mempool_persist.py
- mercatura_chain_reorg.py
- mercatura_pq_reorg.py
- mercatura_pq_mempool_persistence.py
- rpc_invalidateblock.py
- wallet_listsinceblock.py
- wallet_reorgsrestore.py

Reuse applicable test patterns during SDK
implementation and qualification.

Source inventory is not evidence that these tests
were executed during SDK2.14.

## 45. Qualification boundaries

SDK2.14 establishes architecture and reference behavior.

Production event delivery, actual Core reorganizations,
ZeroMQ runtime interoperability, concurrent journal
processing and crash durability remain unqualified.

The audited regtest runtime remains at height zero
and reports initial block download in progress.

Do not treat this runtime as financially ready.

Apply the mandatory joint Core and SDK compatibility
audit before release.
