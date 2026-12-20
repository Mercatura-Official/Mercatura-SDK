# SDK10.7 — Go native binding

The `native` package binds the unchanged, reviewed 48-export libmercatura ABI.
`crypto` provides aliases for applications that organize cryptography separately.
Importing either package creates no keys, loads no library and starts no worker.
The module remains `1.0.0-dev`; this is Linux amd64 development qualification.
Independent wallet, recovery, exchange and merchant acceptance are later SDK10
gates. Primitive signing does not establish financial readiness or authorize a
transaction controller to spend.

## Installation and ownership

Use the qualified Go 1.27.5 compiler, `CGO_ENABLED=1`, GCC 11.4.0 and the existing
qualified native installation. The module includes the exact reviewed C header;
it links its adapter against the platform dynamic loader. Applications explicitly
provide an absolute library path. No native search, download, Python, Node or
hidden application service is used. Runtime dependencies of the qualified native
artifact remain the existing C/C++ platform libraries recorded in the dependency
inventory. The 11-artifact installation and 48 exported functions are unchanged.

`native.Open(ctx, native.Config{Path: absolutePath})` verifies the qualified
SHA-256 by default, ABI 65536, version and required capabilities. It hashes bytes
copied into a private anonymous Linux file, seals that image against changes,
then loads the sealed descriptor. Missing kernel sealing or a failed trust check
fails closed. Byte-identical images share code and the native global work budget;
they do not share wallet state or secret handles. The descriptor remains reserved
until every image owner has drained calls, destroyed its children and closed.
An explicitly different expected digest is a caller trust decision, with no SDK
qualification inferred. `Available()` describes the compiled adapter only.

Every library and native child has explicit `Close`. Copies share opaque state,
so closing an alias revokes every alias. Close is idempotent and waits for work
already dispatched. Close children before their borrowed library during ordinary
application shutdown; library Close also destroys remaining children. No finalizer
is needed. Go values cannot serialize opaque native resources. Wallet keys have
no byte-export method. Seed and expanded signing-key export require explicit
consent; callers requesting plaintext are responsible for its subsequent custody.

The default owner admits two calls and 64 queued calls, with 4096 live child
handles, 64 MiB accepted input per call and a 60-second operation timeout. Config
documents bounded overrides. C-owned request copies are wiped and freed; C never
retains Go-managed pointers. Native handle type and owner checks precede dispatch.
Required memory locking is explicit; best-effort policy reports actual status.

## Cancellation and revocation

Before dispatch, cancellation reports `NOT_SUBMITTED`. Once C work starts,
cancellation cannot undo that work. The binding retains resource leases until
completion. A completed signature can accompany an error whose structured outcome
is `COMPLETED`; callers must retain its bytes. Native child Close excludes future
use and waits for an in-flight signature. Wallet lock, custody epochs, transaction
reservations and durable financial reconciliation are wallet-controller duties;
their independent qualification is not replaced by these primitive tests.

## Supported operations and formats

The binding exposes OS randomness, ML-DSA-65 generation/signing/verification,
SHA-256, SHA3-384, double/tagged hashes, HMAC/HKDF, PQH384, registered domains and
protocol-context validation. Signature verification returns `false, nil` only for
the ABI's actual invalid-signature result; malformed input and inability remain
structured errors. Randomized signatures need not have identical bytes.

Opaque master seeds derive Standard PQ and MercaWeave keys with explicit raw
network genesis, account and path components. Standard PQ is the independent-key
alternative. MercaWeave supports eligible shared authorization and may reduce
transaction size, fees and congestion for qualified groups. It introduces shared
custody and group recovery responsibilities; group distribution, permanent
ownership, retirement and financial policy belong to the group controller. The
native nonce primitive accepts uint32; it does not implement the wallet's
64-member issuance policy or promise universal savings.

Wallet encryption uses the existing Argon2id/XChaCha20-Poly1305 implementation and
fixed approved profile: 65536 KiB, three passes, four lanes. The native engine's
global expensive-work budget is preserved. Wrapped wallet keys, encrypted seed
records, authenticated backup chunks and `.pqseed`/`.pqkey` portable recovery
records use the accepted formats. Group record authentication preserves canonical
metadata framing and bounded record counts. Primitive format authentication does
not establish address ownership, recovery completeness or current readiness.

## Qualification and findings

The machine-readable qualification, ABI inventory, public inventory and method
map accompany this report. Go source, race, strict cgo pointer checks, bounded
portable-record fuzzing, isolated module consumption, CGO-disabled RPC behavior
and Python/TypeScript/Go interoperability are independently qualified. The
application consumer executes with `PATH=/nonexistent`. Runtime package loading
does not depend on either reference language.

New C adapter ownership paths pass AddressSanitizer, UndefinedBehaviorSanitizer
and LeakSanitizer with leak detection enabled. Unchanged native-engine sanitizer
evidence is reused with matching artifact/source inputs; the normal installed
engine is not claimed to have been rebuilt with Go sanitizer instrumentation.
Race detection and native sanitizers make separate claims. The sanitizer build
links the existing C++ runtime at startup for exception interception. Its actual
kernel memory-lock assertions run unchanged in a separately hashed normal-build
owned child, because the [upstream sanitizer interceptor](https://github.com/llvm/llvm-project/blob/main/compiler-rt/lib/sanitizer_common/sanitizer_common_interceptors.inc)
intentionally returns success without locking. Failed attempts remain preserved;
no leak check, assertion or mandatory case is disabled.

HIGH finding `SDK10-NATIVE-001` was discovered in the unaccepted loader: immediate
descriptor release let a recycled `/proc/self/fd` pathname select an older image
after a different file had been verified. A non-ELF negative fixture reproduced
the mismatch. Shared image leases and sealed snapshots correct the provenance
and mutation boundary; original-owner close, concurrent ownership, negative
loading and final cleanup have independent regression evidence. The
[loader reference-count contract](https://man7.org/linux/man-pages/man3/dlopen.3.html)
informs ownership, while owned tests establish this implementation's behavior.

All six inherited maintenance matters remain in `SDK10_FINDINGS_REGISTER.json`,
including the distinct Node 24 exit-allocation restriction and Python concurrent
group-export restriction. No Core, accepted Python/TypeScript, native artifact,
frozen specification or financial policy was modified. No mainnet or production
wallet was accessed. Regtest fixtures remain stopped with retained offline inputs
unchanged. Other platforms, stable release and final security milestones remain
outside this development acceptance.
