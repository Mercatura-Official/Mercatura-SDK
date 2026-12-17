# Exchange MercaWeave backup and recovery operations

Maintain three distinct forms of durable evidence: Core private wallet/group backups,
SDK identity/operation/event databases and external customer-ledger receipts. They
commit independently. A wallet backup hash establishes artifact identity, not a
successful restore, complete issued ranges or an atomic snapshot of all systems.

## Before distributing addresses

Explicitly choose Standard PQ or MercaWeave allocation. The allocator persists customer
association, checks Core ownership/group metadata, creates a new authorized backup
and verifies its private local artifact before returning an address. Preserve every
issued range and permanent customer-address identity, including rotated addresses.
An older backup or seed alone may omit native group state issued afterwards.

Use owner-only directories and configured finite backup verification budgets.
Verification streams data in bounded chunks; configure a larger explicit budget for
large wallets instead of weakening private-file checks. Remote backup attestation is
not invented by the local verifier. Keep cold backups/private material offline and
separate from online custody manifests and monitoring processes.

## Restore drill

1. Suspend affected financial execution explicitly and preserve all original journals,
   transaction bytes, submission evidence and external receipts.
2. Create an owned isolated Core test environment with the correct pinned version,
   network/genesis/activation identity and no public networking or production keys.
3. Restore the private native wallet backup under an explicit authorized operation.
   Reconcile all previously issued ranges/addresses against SDK issuance evidence;
   Core cannot discover missing issuance history merely from a stale backup.
4. Unlock only through the approved policy if required, then perform an authorized
   full rescan with sufficient required block history. The journal's restore hold
   survives restart and prevents financial readiness until recovery completes.
5. Require complete native accounting, authenticated group state, no recovery/catch-up
   error and exact chain/wallet tip agreement. Core's scheduled group catch-up can
   finish after the rescan RPC returns; the SDK waits using reads for a finite budget
   (default 10 seconds, configurable 0..60). It never repeats the mutation. Timeout
   leaves ambiguity/holds for investigation rather than weakening readiness.
6. Check owned Standard PQ and MercaWeave addresses, issued ranges, balances and
   original transaction/UTXO history. For cold custody, test native Core PSBT signing
   offline and verify public recipient/change/fee evidence without moving private
   material into the online service.
7. Reconcile SDK operations/events and external ledger effects using original durable
   IDs. Restore consumer cursors independently; do not reset acknowledgement history
   to manufacture new credits. Resume execution explicitly only after all applicable
   financial and recovery gates pass.

Actual hardware power-loss behavior, physical airgap certification and an exchange's
production restoration procedures require deployment-specific qualification. The
SDK's same-host offline-worker tests demonstrate API/private-material separation,
not physical isolation. See [treasury controls](TREASURY.md),
[reorganization recovery](RECOVERY.md) and [production checklist](LISTING.md).

## MercaWeave economics and recovery tradeoffs

For an exchange vault with many compatible deposit UTXOs, MercaWeave can share PQ
signatures/public keys across eligible inputs, reducing authorization overhead,
transaction bytes, actual fees and block-space/congestion pressure. Retaining group
metadata supports economical future batching and consolidation after recovery.

The benefit depends on actual group eligibility and input structure. Arbitrary v3
inputs need not share one group, a single grouped input can cost more than Standard
PQ, and receiving into v3 does not compress current sender inputs. Use qualified Core
metadata and measured final transactions; never trade recovery certainty for an
estimated compression ratio. Full Standard PQ support remains available.

Backups and operational records must preserve native group state and issued ranges
as well as keys. Keep group-aware UTXO metadata private where it reveals exchange
relationships. Follow [optimization/economic comparisons](MERCAWEAVE.md),
[batching](BATCHING.md) and the
[comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
