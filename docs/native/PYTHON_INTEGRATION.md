# Python native integration

Python3.10+ uses standard-library ctypes; no mandatory third-party runtime package
is added. Linux CPython3.10.12 is tested. Inside the selected application virtual
environment, use the already approved installer and a locally verified wheel:

```sh
python -m pip install --no-index --no-deps /absolute/verified/mercatura_sdk-1.0.0.dev0-py3-none-any.whl
```

Use the reviewed local wheel under the
existing restricted-build policy, then separately install the native artifacts as
in [build instructions](BUILD_INSTALLATION.md). There is no automatic download,
search-path discovery or Core node requirement for native operations. Existing RPC
and exchange imports work when libmercatura is absent.

Load an explicitly trusted absolute path:

```python
from mercatura.crypto import NativeLibrary

native = NativeLibrary("/absolute/verified/lib/libmercatura.so")
secret, public = native.keypair()
with secret, public:
    signature = secret.sign(b"disposable local message")
    assert public.verify(b"disposable local message", signature)
```

This signs ordinary bytes with an empty algorithm context, not a transaction.
Do not automatically replace Core wallet signing or exchange authorization with it.
The [working example](../../examples/native_crypto.py) also exercises
Standard PQ and MercaWeave derivation using an explicitly supplied raw genesis.
It creates disposable keys, distributes no addresses, spends nothing and prints
no key, seed or signature material.

NativeLibrary validates ABI65536, discovers capabilities and maps errors through
mercatura.errors. A missing/relative path raises CryptographyError7001; an
incompatible ABI raises CompatibilityError5007. Invalid parameters raise
ValidationError4001. PublicKey.verify returns False only for7007 invalid signature;
randomness, allocation and internal verification failures raise errors. No retry,
Core RPC or financial mutation occurs. Do not log caller buffers to diagnose them.

NativeLibrary methods include master_seed(data=None, require_lock=False),
keypair(seed=None, require_lock=False), public_key(data), random_bytes(length),
sha256, sha3_384, double_sha256, tagged_sha256, hmac_sha3_384, hkdf_sha3_384,
pqh384, domain and validate_protocol_context. Hash/KDF arguments are exact bytes;
HKDF length is0..12240. Python random_bytes limits each allocation to1MiB, which is
a per-call budget, not a key count or lifetime limit. Integer arguments reject bool,
negative values and overflow rather than silently narrowing them.

MasterSeed supports derive_standard(genesis, account, branch, index),
derive_mercaweave(genesis, account, purpose, group) and
address_nonce(genesis, account, purpose, group, address_index). Genesis must be32
canonical raw Core serialization bytes: displayed block-hash hex is reversed
before serialization. Obtain/verify network identity through qualified SDK/Core
interfaces. Primitive byte-length checking does not certify a chosen network.

SecretKey supports sign and public_key. PublicKey supports export, verify,
standard_commitment and mercaweave_commitment. MasterSeed and SecretKey expose
memory_locked and explicit export_secret(consent=True). Every created handle owns
its own lifetime; close it or use a context manager, including public handles
returned through extraction or import. Repeated close is harmless, later use fails.
Handles retain their library and serialize operations/destruction with a per-handle
lock; separate live handles can be used by independent workers. Handles reject
pickling and show only opaque representations. Do not pass private implementation
pointers between libraries or serialize them.

Imports borrow bytes/bytearray storage; bytearrays stay pinned during a call.
The library cannot cleanse caller immutable bytes, interpreter copies, backups or
OS snapshots. Explicit secret export returns caller-managed bytes; temporary
native export buffers are cleansed. Prefer native generation and protected handles
to unnecessary exports. Loading executable code is a trust decision: ABI checking
cannot make an untrusted library safe.

## MercaWeave for Python application and exchange developers

Use Standard PQ for independently authorized spends and MercaWeave where qualified
inputs share an authorization group. Grouping can reduce signature overhead,
transaction size, fees, block-space consumption and congestion pressure in busy
exchange batching and consolidation workloads. Deriving a group key in Python does
not select UTXOs, construct a valid grouped witness or prove that arbitrary inputs
can share authorization. Keep current transfers on the qualified Core-backed SDK4
interfaces and use authenticated group metadata, measured transaction economics,
per-withdrawal output mapping and explicit authorization. Merely paying a MercaWeave
destination does not compress unrelated sender inputs. Preserve group-aware seed,
issuance and recovery records before addresses are distributed; do not use this
primitive example as a recovery-ready wallet. See [MercaWeave practical boundaries](MERCAWEAVE.md),
[exchange guidance](../exchange/MERCAWEAVE.md) and the
[comprehensive specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
