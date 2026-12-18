# SDK5 C ABI technical review before implementation freeze

Scope: version1.0 development C ABI over the owner-approved architecture. Reviewer:
Codex implementation/contract review; no independent cryptographic audit claimed.
Historical NATIVE_ABI_CONTRACT.json remains unchanged and explicitly proposes
names rather than approved signatures. This maintained review establishes exact
signatures in the current header/JSON duringSDK5.4, within owner-approved scope.

Use uint32_t stable registry status codes, uint64_t capability bits, size_t explicit
byte lengths/capacities, const input pointers and library-owned opaque master/secret/
public handles. No C++ layouts/exceptions or allocator release across the boundary.
Introspection returns immutable process-lifetime version data; production capability
bits advertise implemented operations only. Unavailable staged operations fail
with5004, never pretend crypto success. No new registry identities are invented.

Creation outputs require valid distinct pointers initializedNULL. On failure no
handle is published. Native allocation is released only by corresponding destroy;
NULL destruction is harmless. Invalid/destroyed pointers and destruction racing
with use are outside the C pointer contract. Independent operations and concurrent
immutable reads are supported; callers synchronize destruction. Python wrappers
will serialize close/use and retain the loaded library while handles exist.

All byte ranges must be valid for their stated lengths. Zero-length input may be
NULL, nonzero may not. Reject overflow/unsupported flags and output/input overlap.
Fixed output capacities must hold the entire declared result; no partial successful
crypto result. Algorithm context is at most255 bytes. Production signing obtains
fresh32-byte OS randomness; there is no production caller-supplied signing RNG or
zero-randomness flag. RNG failure is distinct and cleanses partial buffers.

Seed import/export and key export are explicitly named sensitive operations. Export
requires the explicit secret-export consent flag; no repr/ordinary getter exports
private material. Native memory locking reports actual per-handle state; required
locking failure rejects the operation. This covers owned secret storage, not every
backend stack/managed-language copy or host compromise. Backend default constant-
time barriers/zeroization remain unchanged. Master/child seed semantic types are
separate internally; public derivation may return key handles directly without
exposing a private child seed.

Verification returnsVALID only for native success. Wrong shapes/contexts are invalid
input; cryptographically invalid signature is7007; inability/internal failure is
an error. Core's bool verification wrapper collapses backend errors, so the SDK
will retain raw approved backend verification status to distinguish-6 invalid
signature from allocation/internal failures, preserving the exact FIPS prefix and
Core cryptographic semantics. No C++ exception text or secrets become diagnostics.

Known Core domain strings and raw32-byte genesis encoding remain explicit and
immutable per operation. Standard branch0/1 and MercaWeave purpose0/1/2 are checked
before encoding. Primitive derivation is not wallet issuance, backup, transaction
construction or spending authorization. No global wallet/network selection, new
consensus domain or automatic replacement of Core-managed signing is introduced.

Final review gates: C/C++ consumers, symbol inventory/visibility, header-to-ctypes
argument widths, buffer/lifecycle/errors/concurrency, no exported test signing,
Core vectors and platform scope. Only Linux x86-64 is mandatory now.
