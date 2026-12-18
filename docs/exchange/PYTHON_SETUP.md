# Python SDK installation for exchange application engineers

Use Python 3.10+ and development version 1.0.0-dev(distribution1.0.0.dev0). Stable 1.0.0
is a target, not a published release. Zero third-party Python runtime dependencies
are mandatory. The [compatibility matrix](../implementation/sdk4/SDK4_COMPATIBILITY_MATRIX.json)
and [Core guide](CORE_SETUP.md) describe the qualified Core 1.0.4 baseline.

Use the operator-approved exact wheel and its recorded SHA256/inventory qualification.
Choose a new private environment path, preserving existing service environments.
In that isolated environment, install the local artifact without dependency
resolution or network package lookup:

```sh
python3 -m venv /absolute/private/path/exchange-venv
/absolute/private/path/exchange-venv/bin/python -m pip install --no-index --no-deps /absolute/path/to/qualified/mercatura_sdk-1.0.0.dev0-py3-none-any.whl
```

The path is intentionally explicit. This is not permission to publish a wheel, fetch
an unreviewed package or substitute an arbitrary same-version artifact. Use Python's
normal `venv`/pip facilities already provisioned by the operator; do not automatically
install or upgrade build/test dependencies. Development builds require the exact
existing hash-pinned restricted builder and [packaging evidence](../../packaging/python-build-qualification.json).

SDK3-BUILD-001 remains MEDIUM: pinned setuptools 84.2.1 has a reported Unicode matching
issue affecting two exclusion/filter paths. Explicit packages, disabled implicit
package data, approved data only, duplicate/unexpected wheel-entry rejection and
artifact/provenance checks mitigate the local restricted workflow. Current qualified
SDK4.17 inventory is 52 files; later approved changes must requalify exact contents,
not preserve a historical numerical count. Source distributions and unrestricted
public distribution remain unqualified.

Create owner-only application data directories for `SQLiteExchangeStore`, the shared
`SubmissionJournal`, SDK3 event store and backup artifacts. Share the same stores
between cooperating workers in one safety domain. Independent exchange instances
use independent identities and wallets; independent databases cannot coordinate
duplicate prevention for a shared wallet by themselves.

Run the [example](../../examples/python_exchange_workflow.py) without options first;
it performs only a configuration check. Follow [quick start](QUICKSTART.md),
[API/error reference](API.md) and [troubleshooting](TROUBLESHOOTING.md). The SDK does
not configure an exchange HTTP authentication layer or customer trading ledger.

## MercaWeave for Python exchange developers

MercaWeave groups compatible native PQ input authorization, reducing repeated
signature overhead and potentially fees, transaction bytes and congestion pressure
in high-volume batching/consolidation. Python exposes Core-backed policies and public
group metadata; no Python/native signing engine is installed. Use exact integer
`Amount` values and rational `FeeRate`, including when presenting estimated savings.

Choose `AddressPolicy.MERCAWEAVE` explicitly, preserve authenticated eligibility and
issued-range backups, and select compatible UTXOs through qualified optimizer/service
interfaces. Arbitrary grouped inputs do not share one authorization and paying v3
does not compress current unrelated inputs. Standard PQ remains supported and may
be cheaper for small/ungrouped spends. Recovery, fee and authorization gates take
precedence over compression. Read the practical [optimizer guide](MERCAWEAVE.md),
[backup/recovery](BACKUP_RECOVERY.md) and the
[complete MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
