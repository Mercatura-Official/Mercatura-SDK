# Independent Standard PQ wallet developer guide

Mercatura SDK1.0.0-dev provides independent encrypted Standard PQ custody, deterministic addresses, durable wallet state, local native signing, Core-compatible PSBTs and backup/recovery. Core1.0.4 remains a verified public blockchain-data/broadcast provider. It never receives independent-wallet seeds or private keys. Mercatura ownership authorization is post-quantum ML-DSA-65, rather than inherited Bitcoin ECDSA/Schnorr signatures.

Start with [wallet creation and encryption](LIFECYCLE_ADDRESSES.md), [public providers and balances](PROVIDERS_BALANCES.md), then [payments and fees](PAYMENTS.md). Separate guides cover [offline PSBT](OFFLINE_PSBT.md), [submission recovery](SUBMISSION_RECOVERY.md), [backups](BACKUP_RECOVERY.md) and [security/errors](SECURITY_ERRORS.md). [API reference](API_REFERENCE.md) and [machine-readable inventory](API_INVENTORY.json) describe version-specific interfaces. These maintained Markdown files are suitable for the future unified documentation portal; no portal service is required.

## Installation and compatibility

Python3.10+ and zero mandatory third-party Python runtime dependencies are preserved. RPC-only SDK3/SDK4 operation does not require libmercatura. Independent private custody/signing requires an explicitly loaded, verified native library; watch-only preparation and public RPC need no private native handle. Linux x86-64, GCC11.4/glibc2.35 and CPython3.10 are the measured native/installed-package baseline. Windows/macOS/ARM64 native wallet qualification is not claimed. See the [current compatibility matrix](COMPATIBILITY.json).

Use the reviewed source and pinned native dependencies, existing qualified tools and [native build instructions](../native/BUILD_INSTALLATION.md). For the current encrypted-custody/recovery capability build:

```sh
cmake -S native -B build/native-wallet -DCMAKE_BUILD_TYPE=Release -DMCA_WALLET_CRYPTO=ON -DMCA_WARNINGS_AS_ERRORS=ON
cmake --build build/native-wallet --parallel 2
```

Install only a reviewed local artifact into a dedicated environment, with `python -m pip install --no-index --no-deps /absolute/path/to/reviewed.whl`. No runtime dependency downloads, public package publication or stable release are authorized. Keep SDK3-BUILD-001 restrictions: approved explicit package enumeration/data, include-package-data=false, hash-pinned builders/artifacts, exact wheel/native inventories and rejection of unexpected/duplicate entries. A source distribution needs separate qualification. Do not automatically upgrade Setuptools84.2.1.

`NativeLibrary('/absolute/trusted/path/libmercatura.so')` explicitly verifies ABI1.0/version/capabilities; it does not certify an arbitrary library as safe. Current SDK7 native builds expose48 reviewed functions/total capability1023, including optional512 group-record authentication. Older compatible libraries can lack optional features; required capability calls fail explicitly. See [native artifact checksums](../implementation/sdk7/SDK7_NATIVE_ARTIFACTS.json). No Core-managed signing path is automatically replaced.

## Safe quickstart

From a source checkout, set SDK6_NATIVE_LIBRARY to your verified absolute native path, then run:

```sh
PYTHONPATH=sdk/python/src python3 examples/python_independent_wallet.py
PYTHONPATH=sdk/python/src python3 examples/python_independent_offline.py
PYTHONPATH=sdk/python/src python3 examples/python_independent_payment.py
```

These examples use temporary regtest custody, synthetic previous transactions or API-contract validation. They create no node and broadcast no payment. The first demonstrates private/watch identities and a reconciliation-held full restore. The second makes a real local native signature over a clearly synthetic previous output and preserves two repeated outputs. The third exposes reusable explicitly authorized preview/sign/broadcast functions; its CLI does not execute a transfer. [Live qualification scripts](../implementation/sdk6/SDK6_15_QUALIFICATION.json) separately document actual unmodified Core interoperability; synthetic examples are not counted as live Core throughput.

Required production application inputs include explicit network/genesis, wallet identity, trusted native path for custody, verified provider, durable operation identifiers, financial approvals and local private storage/journal. Optional settings include memory locking, automatic lock timeout, processing/storage policies, selection strategy and explicit fee rates. Unknown readiness/reconciliation must not be filled in with assumed success.

## MercaWeave for application developers

Standard PQ gives each input a separate post-quantum authorization. MercaWeave can combine eligible related inputs under qualified group authorization, reducing signature overhead, transaction bytes, potential fees and block-space/congestion pressure. High-volume applications should plan group-aware UTXO management, batching and consolidation around actual group eligibility and economic benefit. Paying a MercaWeave recipient does not compress the present transaction's Standard PQ inputs.

SDK6 Standard PQ APIs remain supported. SDK7 adds independent group creation, permanent address issuance, bounded group discovery, configured selection, native grouped/mixed signing, PSBT handoff and authenticated group recovery within the same wallet framework. Preserve eligibility, private custody, current issuance/financial evidence and exact original operations. See the [SDK7 integration guide](../mercaweave/README.md), [comprehensive MercaWeave guidance](../native/MERCAWEAVE.md) and the [authoritative specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
