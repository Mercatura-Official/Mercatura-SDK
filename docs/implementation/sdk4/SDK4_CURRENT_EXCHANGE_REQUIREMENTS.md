# Current exchange requirements — SDK4

Authority: approved SDK4 master order, accepted SDK3 baseline e3f942e, pinned Core
1.0.4 a2e485bfa85c621a9dbace3e6a587544ac3fafdd, then historical SDK2 requirements.
This maintained supplement does not rewrite frozen SDK2 artifacts.

## Approved policy supersession

Ordinary exchange deposits require **24 confirmations by default**, superseding
SDK2 exchange specification section 12 and EXCHANGE_INTERFACE_DEFAULTS.json's six.
At the 150-second target interval this is about 60 minutes after prompt inclusion,
not a finality or latency guarantee. Current exchange implementation/configuration,
tests, tutorials and listing material must use 24. Generic SDK3 event thresholds do
not constitute exchange settlement policy and must be explicitly overridden.
Amount-dependent requirements must be nondecreasing; zero-confirmation settlement
is disabled. Detection, eligibility and external-ledger credit remain separate.

Coinbase consensus candidate eligibility remains 100 confirmations, normal Core
wallet selection 101; neither is replaced by the 24-confirmation settlement policy.
Alignment remains a separate Core maintenance review with mandatory joint audit.

Automatic sweeping, replenishment and cold transfers are disabled. Batching requires
explicit enablement; every financial execution requires explicit authorization.
Network fees default to exchange-paid. Proportional allocation is integer largest
remainder, descending remainder then ascending ASCII operation ID. No fee deductions,
output merging, financial retries or replacement on ambiguity may be implicit.

## Storage and execution boundaries

SQLite is the default local backend, with structural replaceable store contracts.
Dedicated private local POSIX directories and working fsync/FULL synchronization are
required until other ACL/filesystem behavior is qualified. Records bind instance,
network genesis/activation/signet challenge, explicit node and wallet identities.
Durable SQL uniqueness and compare/update claims govern operation ownership; an
expired lease or missing completion never proves Core non-execution.

SDK records, Core mutation and the external customer/trading ledger are separate
transactions. No exactly-once external effect or distributed atomicity is claimed.
Unresolved financial reconciliation suspends affected execution. Journal data and
customer identifiers are excluded from ordinary representations/diagnostics.

## Three maintained SDK3 matters and deferred Core history limitation

- SDK3-BUILD-001 MEDIUM: retain pinned Setuptools, explicit packages, approved package
  data and exact wheel allowlist with duplicate/unexpected entry rejection. Qualify
  each inventory revision, not an obsolete numerical count. Source distributions
  remain separately unqualified. No unapproved builder upgrade or public release.
- Repeated destinations: SDK4.8 qualifies explicit ordered construction plus complete
  Core raw/PSBT workflows, subject to containing commit/push acceptance. Legacy SDK3
  RPC constructors retain their parser restriction. The current patch register records
  verified closure; no silent merging, joinpsbts ordering, standalone utility or Core change.
- Coinbase policy discrepancy: preserve 100/101 and defer Core changes, not a blocker.

- SDK4-HISTORY-001 MEDIUM: owner approves bounded SDK resources separately from
  internal Core1.0.4 history-prefix/scan work. Defer Core modifications until the
  entire SDK is complete, then qualify bounded identity pagination, SDK integration
  and a joint compatibility audit. No incomplete reconciliation or unrestricted
  production scalability claim is authorized.

## Mandatory MercaWeave education

Every integrator/language guide must explain grouped PQ authorization, eligibility,
scaling and economic/fee/block-space benefits, practical qualified SDK usage,
group-aware UTXOs/batching/consolidation, issued-range backups, recovery readiness,
limits and comprehensive references. Tailor each explanation to its role; neither
a generic link nor repeated boilerplate satisfies the requirement. Paying a v3
destination does not compress unrelated current spending inputs. Core is the
cryptographic authority; independent native cryptography is outside SDK4.
