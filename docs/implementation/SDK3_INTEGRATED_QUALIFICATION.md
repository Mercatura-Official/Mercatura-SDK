# SDK3 integrated qualification

SDK3.15 machine-readable evidence: [SDK3_15_QUALIFICATION.json](SDK3_15_QUALIFICATION.json).
The final SDK3.16 run records the same mandatory gates separately. These qualify
the Python RPC foundation, not a stable release or independent native wallet.

Reproduce on the qualified Linux environment with the exact installed build/schema
pins and local socket/thread permissions:

```sh
.venv/bin/python scripts/sdk_integrated_qualify.py --phase SDK3.15 --output /tmp/sdk3-qualification.json
```

The seven integration scripts use freshly created temporary Core datadirs,
loopback-only RPC, no peers, dedicated wallets and ports, and guaranteed teardown.
Mining, invalidation, signing and wallet backups affect only these fixtures.
Pinned Core source/binaries and the existing SDK regtest environment are preserved.

| Evidence category | SDK3.15 result |
|---|---|
| Accumulated implementation units | 88 passed, zero failed/skipped |
| Installed wheel units | Same 88 passed in a fresh isolated venv with no test/build dependencies |
| Generated properties | Four deterministic properties, 1000 cases each; 4000 total |
| Integration | Seven scenario scripts, including eight typed RPC observations and five signet identity cases |
| Schema qualification | 21 metaschemas, 124 errors, seven methods, seven live RPC results, 40 event envelopes, one checkpoint |
| Historical specification regression | 16 suites; 3840 passed, zero failed |
| Historical artifacts/Core | 110 artifact hashes; pinned source HEAD, tracked-file state and both binary hashes intact |
| Package | Exact 32-file wheel, MIT/encoding notices, zero third-party runtime requirements |
| Dependencies | Seven exact versions, 494 installed RECORD files, 21 qualified license hashes reverified |
| Python line execution | 2664 of 2783 executable hand-maintained production lines, 95.72% |

Unit and installed-wheel counts are repeated executions of the same tests, not 176
unique tests. Security/financial-safety and fault-injection cases are identified as
a subset of those units in the machine record; they are not added again to totals.
Property cases use standard-library deterministic generation, not Hypothesis.
Coverage includes unit, property and isolated integration executions in the runner;
generated registries, child-process import auditing and Core/native internals are
excluded. Line coverage does not establish branch coverage or security completeness.

Controlled fault cases include lost responses after an actually accepted broadcast,
one-shot financial submission, global ambiguous-operation exclusion, restart and
reconciliation of the original signed transaction, abrupt child exit after a durable
PREPARED claim, abrupt event-delivery process exit without acknowledgement, callback
failure/replay, storage rollback, changing tips, deep forks and identity rejection.
All targets are authorized local fixtures. No speculative external exploitation is
part of this qualification.

The instrumented resource baseline for 1000 combined property iterations is 5.47
seconds and 183410 peak traced Python bytes on the recorded WSL2/CPython 3.10.12
environment. This includes tracing/tracemalloc overhead; it is a diagnostic baseline,
not a throughput promise or acceptance target. Integration elapsed times are also
recorded. Scheduled maximum-size blocks, power-loss hardware behavior, other Python
versions and Windows/macOS execution are not qualified by these results.

HIGH findings SDK3-RPC-001 and SDK3-NET-002 remain resolved and their regressions pass.
The non-security Git authentication blocker is resolved. MEDIUM SDK3-BUILD-001 retains
its restricted local-build disposition, exact inventory and package-data controls;
no public publication is authorized. System TLS/SQLite qualification and limitations
remain in the packaging records. No unresolved critical/high/unknown finding is
accepted or waived.

Runtime ZMQ transport is unavailable in this Core build; discovery and the optional
hint boundary are qualified, actual ZMQ delivery is not implemented or counted as
passing. Polling remains the complete baseline. RPC deadlines/cancellation are
cooperative; hard resolver/header deadlines are not claimed. Durable journals require
trusted private POSIX directories and local filesystems honoring SQLite FULL sync.

Repeated destinations remain an explicitly disabled RPC construction path; separate
outputs are never merged. The precise Core limitation and SDK4 implications are in
[SDK3_TRANSACTION_LIMITATIONS.md](SDK3_TRANSACTION_LIMITATIONS.md). The deferred
100/101-confirmation Core wallet-policy review and mandatory role-specific MercaWeave
documentation acceptance remain in [SDK3_MAINTAINED_REQUIREMENTS.md](SDK3_MAINTAINED_REQUIREMENTS.md).
