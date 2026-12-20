# SDK10.13 — durable events and authenticated notifications

Go implements the accepted shared observation/consumer architecture and merchant
webhook contract. The exact approved framing, four vectors, timestamp tolerance,
retry schedule and original body/identity are preserved. No new dependency,
cryptographic engine, database schema or background service was introduced.

The [interface map](SDK10_13_INTERFACE_MAP.json) reuses the SDK9 reference inventory
for24 declarations and the corresponding class methods. Private identifier/key/
canonical helpers compose public validated operations; optional provider/hint
protocols are Go interfaces. SQLite and RPC polling are bundled; no ZeroMQ hint
implementation is claimed.

The [qualification record](SDK10_13_QUALIFICATION.json) distinguishes current
unique case IDs, repeated contexts, copied-module consumers, actual TLS,
three-language exact wire verification, pointer checks and sanitizer scope.
A SIGKILL after remote inbox commit preserves the durable consumed attempt and
original bytes; restart waits the policy delay and deduplicates at the receiver.
Cancellation after delivery, competing handles, stale-worker fencing, six-attempt
exhaustion, grant revocation, limits and Close are independently qualified.

SDK10-EVENT-001 is resolved: full stored event envelopes are validated before
advancing consumer delivery. Nine corruption regressions leave the original
consumer state unchanged. This is a code-inspection finding; no pre-correction
financial exploit is claimed. No HIGH or CRITICAL SDK10 finding remains unresolved.

Failed harness attempts remain in private qualification evidence: initial TLS
handler cleanup waited for disconnect without consuming the request body; a
copied-module test initially referenced repository-relative vectors; and an
exchange race context exceeded a120second test timeout during concurrent suites.
The handler and module testdata were corrected. Completed package contexts remain
valid; affected exchange event/history cases were separately rerun with a suitable
timeout. Acceptance never counts failed or unfinished cases as passing.

[Developer guidance](../../go/EVENTS_AND_WEBHOOKS.md) documents exact authentication,
resource ownership, immutable configuration, scoped notification grants, retries,
receiver deduplication and cancellation. The safe example compiles independently
with CGO enabled/disabled and uses no Python/Node application runtime.

All six inherited matters remain open/restricted: SDK3-BUILD-001;100/101
coinbase policy; repeated-destination Core construction; SDK4-HISTORY-001;
SDK9-NATIVE-003 Node24 allocation; SDK9-GROUP-001-PYTHON serialized portable group
completion. Explicit Python/TypeScript group-attestation grammar restrictions
also remain. No Core, consensus, accepted Python/TypeScript or native artifact was
changed. Both owned regtest fixtures remain stopped at234 and no funds are spent
by notification qualification. Notification delivery grants no financial authority
and does not promise distributed exactly-once effects.
