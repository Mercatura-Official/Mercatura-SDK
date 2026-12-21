# Wallet development

The SDK can route operations to a Core-backed wallet or open an independent local wallet on its [qualified Linux profile](compatibility.md). Start with a trusted native library, choose the network and custody mode explicitly, and create the wallet in a private directory. Keep the authoritative owner identity and durable issuance records for every address.

- **Standard PQ** uses witness version 2 with separate input authorization. Use the [wallet scope and lifecycle guide](../wallet/LIFECYCLE_ADDRESSES.md) for persistent address issuance and local custody.
- **MercaWeave** uses witness version 3. Eligible inputs can share group authorization. Keep construction and custody group-aware. [MercaWeave guide](mercaweave.md)
- **Watch-only** retains public monitoring, ownership references and applicable certificates. Perform approvals and signing in the independently authorized custody environment.
- **Offline signer** uses a qualified PSBT with the original transaction and previous-output evidence. Verify the exact signed result and the owning wallet before import or submission. [Offline PSBT](../wallet/OFFLINE_PSBT.md)

## Prepare, sign and reconcile

Verify synchronization, eligibility, reservations and fee limits before presenting a preview. Approve the immutable operation and claim it once before signing. Preserve signed bytes, disable financial replay and reconcile the original transaction after an ambiguous attempt. Lock or close the wallet when custody work is finished. [Coin selection](../wallet/COIN_SELECTION.md) · [Signing](../wallet/SIGNING.md) · [Submission recovery](../wallet/SUBMISSION_RECOVERY.md)

## Backup and recovery

Keep authenticated full backups and test restoration on a separate private directory. Preserve network identity, issued ranges, retired groups, and signed or uncertain transaction evidence. Portable records have format-specific recovery scope. SDK 1.0.1 supports canonical Python portable export of groups completed out of order. Preserve named retirement-attestation grammars and their original digests.

A successful restore recovers authenticated data. Financial readiness also requires complete ownership, history, transaction and accounting evidence. Keep the wallet held when any necessary evidence is unavailable. [Detailed backup and recovery](../wallet/BACKUP_RECOVERY.md)

Run [the disposable Python wallet example](../../examples/python_independent_wallet.py) with the installed wheel and verified `SDK6_NATIVE_LIBRARY` path to try creation, watch-only monitoring and held restoration without a node. [Go wallet example](../../sdk/go/examples/independent-wallet/main.go)

[Developer index](README.md) · [First transaction](first-transaction.md) · [Deployment security](security.md)
