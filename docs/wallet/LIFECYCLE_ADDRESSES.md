# Wallet lifecycle, encryption and addresses

SDK1.0.0-dev / Core1.0.4. An independent PRIVATE wallet owns native encrypted custody. OFFLINE_SIGNER uses the same ownership controls without requiring a live node for PSBT signing. WATCH_ONLY contains public ownership and accounting records with no signing authority. RPC_BACKED remains the separate qualified Core-wallet architecture; use its existing WalletClient rather than describing Core's private custody as independent.

A WalletIdentity permanently binds a UUID, wallet kind, explicit NetworkParameters/genesis and private-root commitment where applicable. Do not infer network from an address prefix or wallet filename. Opening a file does not establish synchronization or spending readiness.

```python
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager

# native: explicitly verified NativeLibrary; network: explicit NetworkParameters.
# private_path: new absolute filename under an owner-only0700 directory.
with EncryptedWallet.create(private_path, network, password, native=native) as wallet:
    wallet.unlock(password)
    addresses = AddressManager(wallet.database, wallet=wallet)
    receiving = addresses.allocate("permanent-receiving-operation", account=0, branch=0)
    wallet.lock()
```

`EncryptedWallet(database, native, *, automatic_lock_seconds=300, require_lock=False)` opens locked. `unlock(password)` is explicit; `lock()`/`close()` clean native session resources. The default automatic lock is300 seconds;0 disables that timer by deliberate policy. `require_lock=True` requests native memory locking and fails on unavailable capability/resource limits; no silent downgrade occurs. Memory locking and cleanup do not protect every host/swap/debugger compromise.

Encryption preserves Argon2id salt32/key32 and XChaCha20-Poly1305 nonce24/tag16. Password changes use `change_password(old_password, new_password, authorize=True)` and atomic key rewrapping/generation advancement, then lock the session. Other sessions detect generation changes. Older backups retain their original password access and cannot be revoked through a local password change.

`AddressManager.allocate(operation, *, account=0, branch=0)` derives a witness-v2 Bech32m Standard PQ receiving address; branch1 is change. Mainnet/testnet/signet/regtest profiles use qualified commitments and network binding. Operation IDs, derivation indexes and permanent ownership persist before return. Reusing a key/address operation does not permit different coordinates or ownership reassignment. Index exhaustion fails rather than wraps. Never restore an older issuance counter as authoritative over a trusted newer checkpoint.

For imported child material use explicit `wallet.import_child_seed(operation, bytes32, authorize=True)` or a qualified opaque `import_native_child`; then `allocate_imported` requires authenticated durable recovery material. Imported keys are separate from deterministic master recovery. Do not persist expanded private keys unnecessarily. [Portable/full backups](BACKUP_RECOVERY.md) distinguish these categories accurately.

Watch-only setup uses `WalletSession.create(WalletKind.WATCH_ONLY, network)`, then `WalletDatabase(new_path, identity=session.identity)` and `AddressManager(database).watch(operation, address, authorize=True)`. This records a caller's public ownership association, not private authority or proof of complete funds. Permanent public records never turn into a signer just because a provider connects. Use indexed `page(after=..., limit=...)` and `lookup(script)` rather than materializing lifetime history.

Restored wallets remain issuance/financial-held until applicable independent freshness, authentication and recovery checks complete. OFFLINE_CUSTODY_READY is explicitly separate from online accounting completion. SessionReadiness describes custody/lifetime; its fields are not a replacement for controller-specific financial checks or `balances().complete_at_anchor`.

## MercaWeave for custody and address issuers

MercaWeave groups eligible spending authorization, allowing fewer large post-quantum signatures and potentially smaller transactions and lower fees with less block-space and congestion pressure. Custody applications should retain group identity and recovery metadata and plan group-aware UTXOs before issuing addresses for high-volume batching/consolidation. Arbitrary MercaWeave inputs cannot be assumed to share a group, and a grouped recipient address alone does not reduce current Standard PQ signature overhead.

The Standard AddressManager remains available. SDK7 GroupManager and GroupAddressManager independently create groups and permanently issue their addresses before distribution, while Core-backed roles delegate to qualified Core interfaces. Keep group custody separate from monitoring data; compromise can expose associated funds. Configure group/import budgets and preserve current issuance records and backups. See [group lifecycle](../mercaweave/GROUPS_ADDRESSES.md), [MercaWeave overview](../native/MERCAWEAVE.md), [recovery guidance](BACKUP_RECOVERY.md) and the [specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
