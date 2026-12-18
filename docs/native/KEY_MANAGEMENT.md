# Native key custody and recovery boundaries

libmercatura provides cryptographic primitives and protected ownership of master
seeds and expanded ML-DSA-65 secret keys. It is not a complete wallet, keystore,
recovery protocol, hardware signer, secure enclave or production-certified custody
system. Independent wallet and transaction authorization workflows are future SDK
phases. Preserve existing Core-backed offline/PSBT and exchange treasury safeguards.

Native generation obtains32-byte seeds/signing randomness from the OS. There is
no zero-randomness or ordinary PRNG fallback. A failed random request returns7002
and cleanses any partially filled caller output. Signing never publishes a partial
signature. Explicit deterministic32-byte seed import is for approved derivation,
recovery and controlled test use; do not generate production seeds with ordinary
application pseudorandomness or reuse public test fixtures.

Owned secret buffers use OS allocations, cleanup before release and memory locking
where supported. Flags0 mean best effort; inspect memory_locked to observe the
actual result. REQUIRE_LOCK1 fails closed if owned memory cannot be locked.
Request required locking separately for each desired generated/derived secret
handle. No promise covers every backend stack intermediate, managed copy, swap or
host compromise. Linux no-dump advice is best effort, not a complete dump defense.
Protect host permissions, core dumps, backups, process access and operational logs.

Secret export requires explicit consent. Store backup material only through a
separately approved encrypted custody/recovery procedure; this library does not
supply a new wallet backup format or encryption scheme. Keep master seed identity,
network raw genesis, derivation account/branch or purpose/group/index, issuance
ranges and applicable recovery metadata together under the required confidentiality
and integrity policy. A public key or successful verification is not proof that a
wallet is backed up or recoverable. Test restoration with disposable material,
then qualify the real custody environment before financial use. Never paste seeds,
expanded keys, credentials or private backups into logs, exception text or examples.

## MercaWeave for custodians and wallet developers

Standard PQ and MercaWeave share ML-DSA-65 but have distinct derivation domains and
key commitments. Eligible MercaWeave spending inputs can share authorization,
reducing signature overhead, transaction size and potential network fees while
lowering block-space use and congestion pressure. Group-aware UTXO management,
batching and consolidation improve economics only when authenticated inputs are
actually eligible; arbitrary group mixing is unsafe and may cost more.

The economic benefit does not permit weaker recovery. Group seed, purpose/group
indices, issued address ranges, network binding and recovery evidence must survive
backup and restoration. Native group-key/nonce derivation does not implement the
64-position wallet issuance policy, address allocation, monitoring authorization or
complete group wallet recovery. Never distribute derived addresses solely because
a native commitment can be computed. Continue qualified Core/SDK4 readiness checks
and offline custody controls. See [native MercaWeave scope](MERCAWEAVE.md),
[Core-backed backup guidance](../exchange/BACKUP_RECOVERY.md),
[wallet recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md)
and [comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
