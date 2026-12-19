# SDK9.10 qualification

Independent TypeScript MercaWeave wallets now reuse the established encrypted
custody, SQLite ledger, immutable approval, reservation, signing, submission,
backup and recovery controllers. Grouped and mixed Standard PQ transactions,
offline PSBT, authenticated monitoring, bounded balances and selection, explicit
consolidation, permanent issuance and retirement restoration are implemented.
The legacy Core-managed wallet adapter is also qualified. Core and native
cryptographic algorithms remain unchanged.

Acceptance is qualified pending commit and authoritative synchronization. Before
that boundary, SDK9 remains50% accepted and overall completion79%. Verified
synchronization accepts this9% subphase, raising SDK9 to59% and overall to79.54%.

There are45 unique focused cases. Current evidence supports90 source and180
installed executions across Node22.24.0/24.24.0 and ESM/CommonJS, with explicitly
verified reuse of unchanged completed inputs. The original44-case complete matrix
passed88 source and176 installed executions. A bounded-export correction added
one case and requalified all nine affected lifecycle cases on both source
runtimes and all four installed consumers. Eight import/declaration checks and45
adjacent Standard PQ/Core transaction source cases passed. All427 preserved
physical unit attempts comprise419 passes and eight corrected failures, with no
skips or cancellations. Counts include repeated occurrences; generated cases
and live executions are reported separately.

The final archive is
`993c105630e8199d5a42c321cf74cec734c296c31fc657d1f71d07c3d8977ce8`.
It contains279 exact files across68 modules. The final correction changes two
compiled wallet-group JavaScript files and the README; every declaration and
native artifact is unchanged. Detailed artifact hashes, tests, reuse checks,
failed attempts and dispositions are recorded in the qualification JSON files.
Applications require no Python runtime, compiler or external npm runtime package.

Independent interoperability covers256 generated grouped/mixed public cases and
476 authorization digests, both directions of128-record portable group files,
monitoring certificates and mixed signed PSBTs, plus four public format/resource
boundary gates. Randomized signatures are cross-verified; identical signature
bytes are not required.

The existing owned pinned Core1.0.4 regtest fixture advanced from132 to135 using
four bounded mining calls and one owned-block invalidation. Mature chain
regeneration was unnecessary. Native grouped and mixed payments preserve two
ordered250-unit recipients and charge6 and11 units respectively. Authorized
consolidation charges11 units and leaves39483 units. Actual confirmation loss
preserves original signed bytes and requires explicit financial reconciliation.

Journal-backed recovery preserves129 addresses, two original signed transactions,
two submission intents, the exact39483-unit balance, original distribution and
retirement evidence. Watch-only monitoring recognizes39483 units across128 group
addresses without a private wallet handle. A grouped offline PSBT passes Core
policy verification without submission; its source input remains reserved.
Both earlier retained offline inputs also remain unspent. The final corrected
package independently revalidates original wallets and the restored verification
copy using read-only evidence, with zero new financial signatures, submissions,
blocks or recovery replay.

SDK9-GROUP-001 corrected a concurrency defect: separate handles could finish
valid groups out of reservation order, causing address-order portable export to
reject them. Ownership was never lost. The exporter now normalizes at most4096
sampled records after the existing indexed4097-row sentinel query. It adds no
historical database sort. A controlled native reproduction, six affected
source/installed configurations and325 persistent public-membership fixture
comparisons establish the correction. The accepted Python exporter independently
reproduces this inherited edge restriction on an unfunded offline copy; serialize
its group creation/completion before portable export. Its full authenticated
backup preserves ownership. Frozen Python sources remain unchanged.

SDK9-GROUP-002 corrected unsupported option forwarding in a new funding adapter;
the constructor rejected it before approval or signing. No unresolved SDK9 HIGH
or CRITICAL findings remain. The inherited Node24 OpenSSL exit-allocation
sanitizer restriction remains documented; unchanged Node22 clean native sanitizer
evidence is reused without suppressing the failed Node24 invocation.

All110 frozen specification hashes and unchanged historical inputs/validators
pass current integrity verification. Existing3840 historical checks,792 accepted
Python unique source/wheel checks, prior snapshots and the11-artifact/48-export
native audit are reused with matching inputs. Core source/binaries, native
backend/addon, approved dependencies and accepted Python sources are unchanged.
This phase does not repeat the historical suites or native dependency builds.

SDK3-BUILD-001, coinbase100 candidate versus101 normal wallet selection, ordered
repeated destinations and SDK4-HISTORY-001 remain. Qualification covers the
recorded Linux x86_64 environment, not unrestricted production, cross-platform
release or direct concurrent/live database interchange. Ordinary confirmations
are not guaranteed finality. SDK9.11–9.16 and all SDK10 implementation remain;
SDK11 has not begun. Private owner records remain Git-ignored and excluded.
