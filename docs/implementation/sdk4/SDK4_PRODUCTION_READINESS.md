# Exchange-specific production readiness disposition

SDK4 technical implementation qualification is distinct from an unrestricted
production integration release. Version remains1.0.0-dev (distribution1.0.0.dev0);
no stable/public release, package publication, tags or hosted service is approved.

## SDK11 work required before an exchange production release

- Independent security/financial safety review of exchange authentication, approvals,
  idempotent external-ledger consumers, least-privilege RPC/TLS, secret handling and
  emergency procedures in the actual deployment. Codex implementation tests are not
  an independent security audit or formal verification.
- Deployment-specific performance, wallet-history size, RPC latency/lock/memory,
  storage exhaustion/backup, recovery and deep-reorganization exercises. Core1.0.4
  listtransactions internally constructs count+skip prefixes and other history
  interfaces scan state; SDK page bounds do not bound that Core work. Owner defers
  Core modifications until the entire SDK is complete. Do not claim unrestricted
  production scalability or Core transaction throughput from SQLite measurements.
- Applicable cross-platform/filesystem/ACL, Python-version and fault/power-loss
  qualification. Current environment is Linux CPython3.10.12, private local POSIX
  SQLite FULL synchronization; hardware power-loss certification is absent.
- Actual cold-host/media isolation and out-of-band manifest/backup/recovery drills.
  Same-host isolated Core workers qualify the protocol, not physical airgap security.
- Preserve at-least-once delivery, external idempotency, inability to recover already
  credited customer funds automatically, and original signed-transaction reconciliation.
  Never infer remote non-execution from local process death or an expired claim.

## SDK12 work required before release

- Resolve or separately approve SDK3-BUILD-001 for the intended production build/
  distribution scope. Setuptools84.2.1 stays pinned. Explicit packages/data, exact
  source-parity/allowlist checks, duplicate/unexpected-entry rejection, offline pins
  and provenance mitigate restricted local builds only. Upstream proposals [5375](https://github.com/pypa/setuptools/pull/5375) and
  [5398](https://github.com/pypa/setuptools/pull/5398) were open at2026-12-17 review;
  neither is a qualified released SDK builder.
  Permanent resolution must qualify both affected matching paths.
- Separately qualify source distributions, release artifacts, dependencies/licenses,
  authenticated signing, checksums, provenance and installation in the approved
  production environments. No production package distribution is approved here.
- Perform the mandatory joint Core/SDK compatibility/security audit and maintain
  operator guides for the selected deployment. A future Core wallet-maturity
  correction or new bounded history API requires SDK integration and joint
  compatibility, migration/recovery, concurrency/reorg and source/wheel qualification.

## Current retained limitations

RETAIN_ALL is the sole qualified historical retention policy. There is no archive/
eviction or PostgreSQL backend; permanent addresses, deposit/operation/event IDs and
signed submission evidence must remain discoverable. Provision additional storage
or suspend controlled writes. Current schema17 normalized history was measured at
100003 payments/600018 linked records; prior foundation at1m workflows/table and
7,000,157 linked records, event replay at1,000,003. These demonstrate those fixtures,
not unlimited current-schema capacity, live Core throughput or a production SLA.

Use maximum_page_size>=128 for common financial readiness gates; explicit smaller
bounded calls do not qualify the full financial workflow. Current candidate/input
and active wallet-lock observations have per-operation limits; incomplete liquidity
is a labeled lower bound. Legacy list conveniences reject over-budget results.
The native RPC integer range, finite transport/transaction limits and SQLite/
filesystem capacity remain constraints. Schema17 migration preservation/recovery is
qualified on representative fixtures; no fresh million-record17 upgrade downtime
benchmark is claimed.

Ordinary settlement24 confirmations is policy, not irreversible finality. Coinbase
consensus next-candidate eligibility100 and normal wallet selection101 remain
distinct. No Core source/binary or compatibility baseline was changed. SDK5/native
independent custody/cryptography and all later work remain unstarted.

## MercaWeave deployment review for exchange operators

MercaWeave lets eligible post-quantum spending inputs share authorization overhead.
Before production, measure signature count, serialized size, verification cost and
actual network fees separately with your own deposit fragmentation and batching
patterns. Economical grouping can lower fees and reduce block-space consumption
and congestion pressure; a single grouped input is not automatically cheaper.
Use MercaWeaveOptimizer inventory/plan_inputs and the common authorized batching
workflow, checking candidate completeness and Core-authenticated group eligibility.
Arbitrary v3 inputs do not form one group, and paying a v3 destination does not
compress unrelated sender inputs. Retain each customer output, durable submission
identity and external ledger event even when authorization is shared.

Production recovery drills must include issued address ranges, authenticated group
state, native wallet backups, SDK records and external receipts. Never bypass
recovery readiness, offline custody controls, exact fee limits or ambiguous-send
holds for compression. Start with the [exchange MercaWeave guide](../../exchange/MERCAWEAVE.md)
and [comprehensive specification](../../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
