# Exchange wallet roles and readiness (SDK4.2)

Register deposit, hot, cold and monitoring roles explicitly; roles can be combined
for a simpler deployment, and multiple wallets can serve one role. Selection requires
both role and alias. There is no first-wallet fallback. Separate private durable
stores/wallets are required for independent services unless an external coordinator
provides the full shared-reservation contract; a shared SQLite store prohibits binding
the same node endpoint/wallet to different exchange instances.

Construct WalletRegistry from a qualified Exchange and the same SubmissionJournal
used for its Core-backed mutations. create/load require explicit operation IDs and
authorization. Bootstrap encrypted wallets using explicit SDK3 unlock/receive calls
under operator control before registration. Provide a previously issued Standard PQ
control address as the identity anchor; it is not a customer deposit address. Register
the exact Core wallet name, alias, roles and custody mode with authorize=True.

Pinned Core exposes no native wallet UUID through getwalletinfo. The adapter therefore
binds instance/network/node endpoint and wallet name, then rechecks ownership and
script of the stored public v2 anchor on every selection/health/mutation. Core can
recognize that public commitment while encrypted/locked. This detects ordinary wrong-
wallet/name substitution; it is not a cryptographic attestation of every wallet key,
nor protection from a malicious trusted Core administrator. Full accounting/recovery
evidence is still required. No unsupported UUID or ownership capability is invented.

UnlockPolicy defaults to disallow unlocking. An operator can explicitly enable a
bounded maximum duration; each unlock also needs authorize=True and its own operation
ID. Monitoring-only and separately controlled custody cannot be unlocked through this
policy. Passphrases stay in the Core request, never exchange records or diagnostics.
Changing a label to cold does not create physical isolation: cold_isolation_proven
remains false; the separately qualified [offline custody workflow](TREASURY.md)
requires operator provisioning and does not claim physical isolation certification.

Health distinguishes monitoring, Core signer and exchange withdrawal readiness.
Missing/synchronizing/scanning/incomplete recovery evidence fails closed. Unresolved
PREPARED/AMBIGUOUS/RPC_ERROR claims in the shared submission journal suspend withdrawal
readiness even when Core is connected and unlocked; a timeout never releases them.
Amounts are exact base units. Confirmed, trusted, untrusted-pending, observed
unconfirmed, immature, locked and available balances are separate. Locked/immature/
confirmed categories overlap; do not add/subtract them as disjoint assets. Available
is an exact eligible UTXO value only when the bounded UTXO observation is complete
and hot-role, signer, recovery, backup and journal gates pass. Health exposes
`utxo_view_complete`; available and observed-unconfirmed amounts are None for an
incomplete candidate page. Native Core balance categories remain authoritative. Unavailable is None, not zero. Durable withdrawal reservations
and custody-script exclusions further constrain actual available spending candidates.

Core backup without a verifier reports COPY_REPORTED only. The default qualified
LocalBackupVerifier requires an explicit assertion that the SDK sees Core's local
filesystem. It checks a new destination in a private owner-only directory before RPC,
then regular owner-only file permissions, SQLite header, finite size, stable metadata
and SHA-256 after Core returns. The file hash/size is reverified on each health call;
missing/changed backups suspend readiness. External verifiers are application trust
extensions requiring their own qualification and explicit health re-verification.
Hash verification is not a claim of restore testing. Isolated qualification separately
restores the encrypted fixture, unlocks it and completes a full rescan. Restores use a
new name rather than overwriting the old wallet directory; alias replacement is not
automatic. Do not expose backup bytes, paths, keys or customer identifiers in logs.

## MercaWeave for exchange wallet operators

MercaWeave is native witness-v3 grouped post-quantum authorization. Eligible inputs
with an authenticated common group key share one ML-DSA anchor authorization, reducing
repeated signature/public-key overhead. For high-volume exchange-owned UTXOs this can
reduce transaction fees, block space and congestion in qualified batching or
consolidation workflows. Paying a v3 recipient does not compress unrelated spending
inputs, and unrelated wallet keys cannot be treated as one authorization group.

Use health(alias, mercaweave=True) to require current Core v3 capability and recovery
readiness; Standard PQ remains fully supported. Keep group information with UTXOs for
later economical selection. Roles do not determine group membership. Never bypass
authentication, catch-up, accounting, backup or spending limits for compression.
Preserve issued-range backups after grouped issuance and before distributing addresses;
a seed alone does not establish complete grouped accounting or prevent range reuse.
Use the separately qualified [address distribution](ADDRESSES.md),
[group-aware batches](BATCHING.md) and [measured economics](MERCAWEAVE.md); wallet
health alone does not authorize those operations.

See the complete [MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [backup/recovery requirements](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).
Ordinary exchange settlement defaults to 24 confirmations, independently from the
qualified 100-confirmation candidate maturity and 101-confirmation wallet selection.
Core wallet-policy alignment remains a separate maintenance work order with joint
Core/SDK compatibility audit; SDK4 does not modify that behavior.


Backup verification retains its256MiB default byte budget and fixed1MiB streaming
chunks. Operators may explicitly provision a larger finite maximum_bytes (up to the
positive signed64-bit file-size range); the former absolute1GiB ceiling is removed.
Private-file, no-symlink, SQLite-header, stable-file and hash checks are unchanged.
This permits growing high-volume MercaWeave wallet recovery records without implying
that grouping compresses backups or that a file hash proves restoration. Large-file
throughput is not rebenchmarked: only configured-budget validation changed.
