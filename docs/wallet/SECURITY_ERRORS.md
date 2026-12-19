# Wallet security, operational errors and recovery

SDK1.0.0-dev is qualified within the recorded Linux/Core baseline, not independently certified or publicly released. Keep private SQLite files, backups, portable records, cookie credentials and submission journals in owned private directories with0600 files/0700 directories and reliable fsync. Symlinks/unsafe ownership/link counts are rejected where applicable. Protect host access and verify native binaries before explicit loading; ABI compatibility alone does not make an arbitrary library trusted.

Use least-privilege loopback authenticated RPC for data/broadcast and separate private custody. Core must never receive independent seeds/keys. Keep imported-key backups separate from master-only recovery. MercaWeave-related Core custody has additional recovery prerequisites. Do not emit seeds, passwords, private keys, plaintext portable records or credential-bearing diagnostics. Avoid putting customer information/secrets in operation IDs or filenames used by application logs.

Financial execution needs exact network/wallet identity, complete accounting, applicable recovery, explicit approval, durable claims/reservations, original signed evidence and current validation. Restored wallets start held; authentication and a copied cursor do not prove freshness/history. Never clear an unknown operation because its worker expired, response timed out or local completion row is missing. Reconcile only the original transaction; no automatic recreation, replacement, blind retry or compensating payment.

For emergency suspension, stop new application authorization/queue intake, stop financial workers, lock/close private custody and retain databases/journals/evidence. Locking alone cannot revoke already exported/signed artifacts. Continue controlled public monitoring/reconciliation separately; never delete evidence to force a restart. The independent framework does not invent a remote revocation or distributed exactly-once service.

## Error contract

Catch MercaturaError and inspect its structured SDK code, category and execution state. Keep sanitized diagnostics. Error numbers describe a condition, not permission to retry. Exact class details come from the [machine-readable error reference](ERROR_REFERENCE.json) and frozen project registry.

| SDK codes | Meaning and action |
|---|---|
|4001/4005|Invalid parameters/format; correct the request before approval.|
|5001/5003/5004/5007|Identity/version/capability/ABI incompatibility; fail closed and verify the pinned deployment.|
|6004|Custody locked/unavailable; unlock only through explicit policy.|
|6007/6008|Readiness hold or inconsistent evidence; preserve data and investigate/reconcile.|
|6009/6010|Authentication failure or wrong network; do not downgrade or substitute identities.|
|6011/6014|Conflicting state/claim/duplicate or missing authority; do not bypass with a new operation ID.|
|7001/7007|Native loading unavailable / invalid signature; distinguish cryptographic invalidity from inability to verify.|
|8002/8006/8007|FEE_LIMIT_EXCEEDED, INVALID_TRANSACTION_BALANCE and SPENDING_LIMIT_EXCEEDED. Current SDK6 approval gates also emit8007 for absent explicit authorization; reject execution.|
|8008/8009|Ambiguity/duplicate operation; retain original evidence and reconcile.|
|9008/9011|Resource/storage/journal failure; restore capacity safely, retaining all financial records.|

Core availability is not proof of wallet ownership/readiness. Pruning, incomplete recovery, unknown previous outputs or source/provider substitution can suspend spending. Reorganizations can remove confirmations; Proof-of-Work confirmations are not irreversible finality. Preserve the qualified100-consensus/101-wallet coinbase distinction. The exchange24-confirmation settlement default is separate.

## Troubleshooting

If native loading fails, verify the explicit absolute library path, ABI1.0, capability bits and reviewed checksums; RPC-only functionality remains usable. If a restored wallet cannot issue addresses, supply independently verified latest issuance and financial evidence and finish bounded recovery; do not replace it with arbitrary hashes. If balances are unavailable, inspect complete_at_anchor, provider identity/synchronization/pruning, unknown outputs and durable operation holds. If a duplicate operation is rejected, recover the original claim/evidence. If storage fills or contends, provision capacity and resume bounded work; do not delete permanent identities or submission evidence.

The four inherited maintenance items remain: SDK3-BUILD-001 restricted Setuptools84.2.1 local builds; Core100/101 coinbase wallet-policy review; repeated-destination Core RPC restriction with qualified ordered SDK alternative; and internal Core wallet-history materialization limits. SDK-side bounded resources do not establish unrestricted Core scalability. Source distributions, additional native platforms, independent security audit, production threat/operational controls and release qualification remain separate gates. No public release, Core modification or SDK8 workflow is implied.

## MercaWeave for security and recovery operators

MercaWeave's eligible grouped authorization can lower signature overhead, bytes, fees, block-space use and congestion, but those gains depend on correct group identity, input eligibility and recovery readiness. Security operators should verify group-aware UTXO/batch policies and retain full group recovery material rather than forcing compression or assuming unrelated inputs combine. A grouped recipient does not compress current Standard PQ authorizations.

SDK7 extends independent custody/signing to qualified MercaWeave groups and mixed inputs. A compromised group secret can affect associated funds, so configure grouping and custody separation deliberately. A master seed alone is not complete group/issuance/financial recovery, and an ambiguous submission must never be rebuilt for fee savings. Preserve encrypted backups and independently current external issuance/financial evidence. See [MercaWeave safety guidance](../native/MERCAWEAVE.md), [backup/recovery](BACKUP_RECOVERY.md) and [group troubleshooting](../mercaweave/TROUBLESHOOTING.md).
