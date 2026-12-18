# C ABI and ownership

Include [mercatura/mercatura.h](../../native/include/mercatura/mercatura.h). The
[reviewed current contract](../implementation/sdk5/SDK5_CURRENT_ABI.json) lists all
34 functions, argument types and domain lookup identifiers. The historical SDK2
ABI design is preserved separately. ABI1.0 is the reviewed development target;
this work does not authorize a stable release or future unreviewed ABI changes.

Call mca_get_abi_version first (65536: major1/minor0), inspect capabilities and
library version. Capability bits1/2/4/8/16 identify secure-memory handles, OS RNG,
ML-DSA-65, hash/KDF and domain/derivation support. Capabilities describe compiled
facilities, not a promise that OS randomness or memory locking cannot fail.

| Operations | Contract |
| --- | --- |
| random_bytes | OS cryptographic bytes; no insecure fallback; partial failure cleanses requested output |
| master_seed_generate/import | Secret32-byte master handle; flags0 best effort, REQUIRE_LOCK1 fails if owned memory cannot be locked |
| keypair_generate/from_seed | Separate secret/public handles; deterministic input exactly32 bytes; ordinary generation uses OS randomness |
| public_key_import/export, secret_key_public_key | Public key1952 bytes; extraction creates an independent public handle |
| mldsa65_sign | Signature3309 bytes; fresh OS signing randomness32 bytes; pure FIPS204 prefix00/context-length/context; context0..255 bytes |
| mldsa65_verify | Success0 only means signature verification; invalid signature7007 is distinct from inability/error |
| sha256/double_sha256/tagged_sha256 |32-byte outputs; tagged hash is SHA256(SHA256(tag)||SHA256(tag)||payload) |
| sha3_384/hmac_sha3_384 |48-byte outputs; HMAC uses SHA3-384 and block size104 |
| hkdf_sha3_384 | Extract/expand with exact byte salt/info; output0..12240 bytes |
| standard_keypair_derive | Explicit master/raw-genesis32/account/branch0..1/index; Core LE32 encoding |
| mercaweave_keypair_derive/address_nonce | Explicit purpose0..2/group; nonce also address index; no wallet issuance or address-distribution implementation |
| standard/mercaweave_key_commitment | Core tagged SHA256, with group commitment binding raw genesis, public key and nonce32 |
| get_domain/validate_protocol_context | Exact ASCII registry bytes without NUL; context identifiers4/9/10 only; byte equality required |
| pqh384 | SHA3-384(CompactSize(tag length)||tag||payload); generic helper does not register new consensus domains |
| master_seed_export/secret_key_export | Exact32/4032-byte caller-owned output; explicit consent1; no implicit export |
| *_memory_status, *_export, *_destroy | Truthful per-handle lock status; sensitive export requires consent1; matching destroy mandatory |

All byte inputs have explicit lengths; outputs have capacities. A nonzero range
must reference valid caller memory without arithmetic overflow. Zero-length input
may be NULL. Output ranges must not overlap inputs. Creation output slots must be
valid, distinct, initially NULL and caller-owned. Insufficient capacity is an
error, never truncated success. Bytes beyond a fixed result are not output.

Outputs remain unchanged on failure, except random_bytes cleanses its entire
requested output after a partial RNG failure. Failed creation publishes no handles.
Returned version text is immutable borrowed library storage: do not free it.
Opaque layouts and allocators are private. Destroy through the matching library
function; NULL destruction is harmless. Never reuse freed pointers, forge handles,
free them with a caller allocator, or race C destruction with any operation.
Immutable operations on live handles can run concurrently; the caller owns
synchronization of lifetime. Static archive backend/internal symbols are not public
ABI or supported alternate entry points. Shared dynamic exports are exactly34.

No C++ exception crosses the ABI. Return codes use the maintained SDK registry:
4001 invalid parameters/capacity/context,5004 unavailable capability,7002 OS RNG
failure,7003 key generation failure,7007 invalid signature,7008 signing failure,
7009 verification inability,9007 allocation failure,9008 resource/required-lock
failure,9009 unexpected internal failure. Raw backend invalid-signature status
alone becomes7007; other errors never become an ordinary false verification.
Never print sensitive buffers when reporting an error.

Compile the [disposable C example](../../native/examples/consumer.c) against an
installed header and library. From the checkout after the documented installation:

```sh
cc -std=c99 -Wall -Wextra -Werror -Ibuild/native-install/include native/examples/consumer.c -Lbuild/native-install/lib -Wl,-rpath,"$PWD/build/native-install/lib" -lmercatura -o build/native-example
build/native-example
```

No Core process or funds are involved. Signature
verification does not establish ownership, network identity, authorization of a
financial action, input availability, consensus validity or settlement finality.

## MercaWeave for native API implementers

Standard PQ authorizes individual post-quantum spends. MercaWeave lets eligible
inputs share grouped authorization, reducing repeated signature overhead, total
transaction size, block-space use and congestion pressure; actual fees depend on
Core policy and final transactions. The primitives here provide group-key/nonce
and commitment parity, not manifest construction, transaction sighashes, witness
assembly or an independent wallet. Use Core-backed SDK4 batching/consolidation and
authenticated group-aware UTXO selection for current financial operations.
Arbitrary v3 inputs cannot be declared one group. A single v3 output is not proof
of compression. Back up seed, network and derivation/issuance/recovery records
before distributing any addresses; nonce derivation alone does not make an address
recovery-ready. See [native MercaWeave scope](MERCAWEAVE.md) and the
[comprehensive specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
