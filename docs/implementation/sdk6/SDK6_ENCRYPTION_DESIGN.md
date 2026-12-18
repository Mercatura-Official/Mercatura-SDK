# SDK6 encrypted custody integration review

This implementation-stage design preserves the frozen Argon2id salt32/key32 and
XChaCha20-Poly1305 nonce24/tag16 requirements. It adds no cryptographic algorithm.
Only Linux x86-64 is initially qualified. Dependency adoption requires candidate
integration tests before vendoring; source provenance and licenses remain mandatory.

Profile1: Argon2id v0x13, 65536 KiB, three passes, four lanes, one worker thread.
The RFC9106 second recommended resource profile supplies the resource choices;
its example salt16 does not supersede Mercatura's required salt32. One worker
preserves four-lane output while bounding native concurrency. At most two KDFs
per library instance execute concurrently; excess requests return9008 without
waiting. Password input is explicit bytes, length1..1024; no implicit Unicode
normalization. Unknown profile/format or invalid lengths fail before allocation.
The memory workspace and password copy use SDK5 secure buffers and cleanup.
Required locking propagates to workspace; insufficient lock capacity fails9008.
Ordinary optional locking is best effort and truthfully reported for held keys.

A random32-byte opaque data-encryption key encrypts master/imported child seeds.
Argon2id derives a temporary wrapping key from password and random32-byte salt.
A password change rewraps the data key atomically, avoiding reencrypting every
historical private record. No public API exports the data key. Calls are safe
concurrently with immutable handles; destroy must not race use, as in SDK5.

The canonical112-byte context is magic `SDK6CTX1` (8), UUID wallet bytes(16), raw
Core genesis bytes(32), SHA256 canonical network configuration(32), record UUID
bytes(16), little-endian record kind(4), little-endian context version1(4).
Kind0 wraps the data key; kind1 is master; kind2 is imported child. Context plus
full clear envelope header are AEAD associated data. Authentication binds identity,
network configuration, record kind, format and profile. Wrong passwords, contexts,
nonces, ciphertext or tag never return unauthenticated private material (6009).

Wrapped-key envelope124: magic `MCA6KEY1`(8), version1 LE32, profile1 LE32,
salt32, nonce24, ciphertext length48 LE32, ciphertext32+tag16.
Encrypted-seed envelope88: magic `MCA6SED1`(8), version1 LE32, nonce24,
ciphertext length48 LE32, ciphertext32+tag16. Fresh salt/nonce/keys come only from
SDK5 OS randomness. No test deterministic key/signing export is introduced.

The additive C ABI uses an opaque mca_wallet_key_t, capability64, explicit lengths
and capacities, and eight operations: generate, memory_status, destroy, wrap,
unwrap, seal_seed, open_seed, profile discovery. ABI1.0 and existing35 signatures
are preserved. Output creation slots must be null; buffers must not alias inputs.
Exceptions remain contained. Python wrappers retain explicit resource ownership.

The sodium custom randomness callback serves only the pinned initializer's16-byte
allocator canary. Fresh SDK5 OS bytes are acquired before entering C, so entropy
failure returns7002 without unwinding through C or sodium's fatal entropy fallback.
The bytes are consumed exactly once and wiped. AEAD needs no dependency RNG;
all actual wallet randomness remains SDK5. Additional unexpected callback requests
are an internal invariant violation and fail closed. Dependency symbols must be
private for static as well as shared consumers; no host sodium state is changed.
This restriction is tested and recorded, not a general sodium API service.

This record does not establish wallet lifecycle/backup qualification or production
certification. Integration tests, sanitized builds, package inventory and later
SDK6.6/17 acceptance remain required.
