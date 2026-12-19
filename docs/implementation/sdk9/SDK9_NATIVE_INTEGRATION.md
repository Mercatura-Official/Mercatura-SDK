# TypeScript native integration

`NativeLibrary.load({addonPath,libraryPath,addonSHA256?,librarySHA256?})` explicitly
loads trusted absolute paths. Imports do not load native code. Hash checks verify
selected bytes before loading; the administrator must control the files and
parent directories, because hashing and loading are separate operations. Native
code executes with application authority. There are no downloads, library search,
Python processes, runtime compilation or extra npm runtime packages.

The Linux x86-64 package ships a Node-API8 adapter compiled with GCC11.4/C++20 and
Node22.24.0 headers. It uses the unchanged qualified `libmercatura` ABI65536,
version1.0.0-dev, with48 exports and capabilities1023. The adapter dynamically
loads that explicitly selected artifact. Existing native cryptography, randomness,
secure allocation, ML-DSA-65, derivation, hashing, authenticated encryption and
Argon2id remain implemented by libmercatura. The qualified11-artifact inventory
and its provenance remain authoritative. The package does not redistribute the
native library or Node runtime. Node API header MIT notices are included.

Build only the adapter with the qualified Node runtime:

```sh
CXX=/usr/bin/g++ MCA_NATIVE_PREFIX=/trusted/libmercatura-prefix npm run build:native
```

`MCA_NODE_HEADERS` may select the approved `include/node` directory. The resulting
adapter is `dist/native/mercatura.node`. Build provenance goes to the persistent
local qualification directory, or the explicit `MCA_ADDON_BUILD_RECORD` location;
it is not included in the package. The current build is Linux only. No portable
or production release qualification is implied. Runtime dependencies include the
qualified Node runtime, libmercatura, glibc, libstdc++, libgcc_s and libm; zero npm
runtime packages does not mean zero native/runtime dependencies.

`NativeLibrary`, `MasterSeed`, `SecretKey`, `PublicKey` and `WalletKey` expose the
complete applicable ABI through typed operations. The generated API inventory
records exact declarations. Handles have private construction, opaque formatting,
serialization rejection and explicit `.close()`. Every created handle must be
closed. Wallet keys cannot export their encryption bytes. Seed/secret-key and
portable plaintext exports require `{consent:true}`; the caller owns protection
and erasure of returned managed buffers. Public keys and signatures are public
bytes. Generic ML-DSA contexts and protocol-context validation are distinct.
A false verification result means status7007 only; malformed inputs and inability
to verify remain errors. Older qualified ABI1.0 libraries load with capability
checks, and unavailable additive features fail5004.

Heavy operations run asynchronously. Accepted operations retain native resources
and the loaded library until completion, so closing a key or library prevents
new operations without racing destruction against the native call. Cancellation
rejects locally, skips queued work where possible, and discards outputs from
already-running work after it safely drains. It does not undo completed native
work or authorize financial recreation. Worker termination drains active jobs,
releases callback references, destroys undelivered native outputs and then permits
environment finalization. Finalizers provide a fallback; deterministic callers
must still close handles.

Each environment accepts at most256 outstanding jobs, executes at most4 at a
time, and retains at most32MiB of copied input. A job has at most16MiB of input;
an individual validation copy can temporarily add at most16MiB. Random output is
bounded to1MiB, HKDF to12,240bytes, contexts to native-qualified limits, backup
plaintext chunks to1MiB, and record-MAC metadata to the native4,096-record limit.
Inputs are snapshotted before queuing; shared or detached buffers are rejected.
Native temporary input/output vectors are erased on disposal. Managed caller
inputs and explicit exports remain caller-owned; memory locking is not a host
compromise guarantee. Native owned secret storage reports actual locking status,
and `{requireLock:true}` fails if it cannot establish the required lock.
The unchanged native Argon2 provider permits at most2 concurrent KDF operations
process-wide, each using64MiB with3passes/4lanes. Contention can return9008;
applications must bound custody work and handle this explicit resource outcome.
No automatic cryptographic or financial retry is introduced.

All20 native component cases pass on Node22.24.0 and24.24.0. Isolated ESM/CJS
consumers independently exercise the actual package. Python/TypeScript signatures
cross-verify in both directions; deterministic public keys, both portable formats
and group record MACs match. Python is a maintainer-only qualification oracle.
The Node22 adapter suite also passes ASan, UBSan and LeakSanitizer, including
forced Worker termination, without suppressions. SDK9-NATIVE-001 (shutdown abort)
and SDK9-NATIVE-002 (stranded promise-deferred allocations) are resolved in the
adapter. Failed attempts remain preserved.

SDK9-NATIVE-003 is a LOW runtime restriction: untouched Node24.24.0 reports one
24-byte OpenSSL compression-context allocation at process exit under LeakSanitizer,
including an empty `node -e` invocation with no SDK or addon. The native suite's
Node24 sanitizer invocation remains a recorded failure with that same diagnostic;
zero-leak Node24 qualification is not claimed. No suppression, disabled check or
runtime modification is used. Node22 supplies the clean sanitizer baseline for
the identical adapter. Preserve this finding for integrated and release review.

MercaWeave derivation, nonce, commitments and record-MAC operations support the
existing eligible shared authorization model. A MAC alone establishes neither
ownership nor freshness, complete monitoring or recovery. Preserve issuance,
distribution, retirement and backup evidence, keep custody and merchant scopes
separate, and enforce recovery holds. Potential size, fee, storage and congestion
benefits depend on eligible inputs and transaction structure. Standard PQ remains
the separate-authorization alternative. Choose policies explicitly; these native
primitives do not constitute a wallet, spending permission or guaranteed savings.
