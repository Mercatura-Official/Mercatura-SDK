# Go SDK architecture and acceptance boundary

SDK10 implements independent Go equivalents of accepted SDK3–SDK8 behavior.
Module: `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go`.
Development version remains `1.0.0-dev`. SDK9 owner acceptance is recorded in
`SDK10_OWNER_AUTHORIZATION.json`; its synchronized receipt is
`9a18ba2a85a694adb9d2bb54ee51059a31cff594`.

The supported development target is Linux amd64, Ubuntu 22.04 under WSL2,
Go 1.27.5, GCC/G++ 11.4.0 (Ubuntu security package revision .5), glibc 2.35.
The frozen initial minimum language version is Go 1.25; compatibility with that
obsolete toolchain is not inferred from the module's language directive.
Only the explicitly tested compiler is a qualified development baseline.
The project-private toolchain is checksum verified against official HTTPS release
metadata. `scripts/sdk10_go.sh` disables automatic toolchain downloads and selects
explicit compiler paths; no system tool changes or application-time downloads.

## Packages and dependency direction

Pure Go foundations: `amounts`, `addresses`, `identifiers`, `network`, `errors`.
Compatibility values live in the root and `rpc` packages.
Transport and read interfaces: `rpc`, `blockchain`, `mining`.
Protocol serialization and typed authorization: `transactions`, `psbt`.
Native C ABI ownership: `native`; public cryptographic composition: `crypto`.
SQLite provider/schema machinery: `internal/sqlite` and sealed `internal/financialdb`
plus public storage owners in `wallet`, `exchange`, `events` and `transactions`.
Independent Standard PQ custody, durable state and recovery compose the `wallet`
package. MercaWeave public records live in `mercaweave`; wallet group controllers
compose them. No separate `standardpq` or `recovery` package stub is needed.
Integrations: `exchange`, `merchant`; shared replay/authentication: `events`.
Executable examples import only controlled public packages.

The root package contains development identity and shared lifecycle/capability
contracts. Foundational packages do not depend on wallets or integrations.
Integration packages compose public wallet, transaction and event capabilities;
read-only facades never retain private wallet authority. No type or interface is
counted as implemented financial functionality merely because it compiles.

Public values use private fields and validated constructors where invariants are
necessary. Zero amounts are valid; uninitialized network, wallet, transport,
native and storage instances fail closed. Returned slices and large integer
values do not expose internal mutable state. Exact JSON uses `json.Number`, raw
messages and canonical decimal strings; no monetary conversion through floats.
Individual amounts remain distinct from bounded exact historical aggregates.

## Resource and execution ownership

Context is explicit for I/O, expensive native operations and durable operations.
Admission is bounded; caller goroutines perform synchronous native calls, with a
bounded semaphore controlling expensive dispatch. Cancellation before dispatch
releases admission; after dispatch it cannot reverse completed cryptographic or
financial execution. Native objects remain retained until C has returned.
`Close` is explicit, idempotent and synchronized with in-flight use. Finalizers
are not the primary sensitive-resource lifecycle. No package initialization
creates workers, opens wallets, loads executable libraries or dispatches RPC.

RPC connections are explicitly owned and verified on the actual physical socket
before use. Transport reconnects repeat identity/challenge verification. Generic
public calls reject financial operations; typed financial authorizations and
permanent journals preserve original signed bytes and uncertain execution.
Only controlled read-only operations may retry. Cancellation racing dispatch or
commit preserves ambiguity; it never establishes remote rollback.

Native integration uses only the existing qualified public C ABI (48 exports,
ABI 65536, capabilities 1023); no second cryptographic engine, Core modification
or private C++ interface. RPC-only packages build with `CGO_ENABLED=0`; disabled
native paths return structured capability errors. Actual native provenance,
installation, linking/loading and cgo lifetime behavior require independent gates.

SQLite remains the accepted engine and schema semantics. A minimal in-repository
cgo provider is selected for qualification using the already installed patched
Ubuntu `3.37.2-2ubuntu0.10` library. Alternatives considered are an external Go
SQLite module and a separate bundled engine. Selection adds no external Go module
and reuses the accepted engine without claiming provider equivalence. Exact
integer binding, transaction/interrupt/backup APIs, historical migrations and
new Go process-failure tests are mandatory. Dynamic library/header/distribution
checksums and licenses are explicit; production eligibility remains future work.
No direct simultaneous live database interchange is claimed.

## Scope and compatibility

The 405 declaration and 902 method inventories from SDK9 seed explicit Go
capability mappings. Each mapping remains unimplemented until actual behavior and
independent Go evidence exist; idiomatic composition is permitted. Existing
Python/TypeScript/native evidence is reused only for unchanged, hash-verified
inputs. It does not establish Go provider, custody, concurrency or financial safety.
Owned mature regtest fixtures remain stopped until required, with nonce/PID/binary
checks and three never-spend offline outpoints retained in the private checkpoint.
No production wallets or funds, publication, release tags, Core policy changes,
SDK11 or SDK12 work is authorized.

Each subphase requires its mandatory evidence and separate synchronized commit.
Progress is `82 + 0.06 × accepted SDK10 percentage`. Future security, additional
platforms and stable release remain separate milestones. Ordinary engineering
choices use the owner-authorized conservative decision policy, with private
material decisions preserved locally and technical restrictions disclosed here.

## Six inherited maintenance matters

1. SDK3-BUILD-001: restricted setuptools builds; preserve explicit package and
   artifact checks. No upstream permanent correction is claimed.
2. Consensus candidate eligibility at 100 confirmations differs from normal Core
   wallet selection at 101. Preserve Core selection policy.
3. Core repeated-destination construction restriction is not a consensus rule.
   Preserve separately ordered outputs and exact recipient mapping.
4. SDK4-HISTORY-001: bounded SDK processing does not bound Core's internal history
   RPC cost. Preserve orphan/removed evidence and completeness checks.
5. SDK9-NATIVE-003 LOW: Node24's independently reproduced 24-byte OpenSSL exit
   allocation; Node22 sanitizer evidence remains qualified. Not a Go finding.
6. SDK9-GROUP-001-PYTHON MEDIUM: Python portable group export requires serialized
   completion. Go must implement TypeScript's canonical bounded reservation/member
   ordering with sentinel detection, without changing accepted Python sources.

MercaWeave provides eligible shared authorization, with possible transaction size,
fee and congestion savings for qualified structures. It requires explicit custody,
group distribution, retirement and recovery responsibilities. Standard PQ remains
available where independent authorization is appropriate; no universal savings.
