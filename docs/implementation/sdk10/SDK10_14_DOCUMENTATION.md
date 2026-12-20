# SDK10.14 — Go developer documentation and examples

The Go guide now covers installation, the qualified compiler/CGO/native/SQLite
baseline, isolated module consumption, first verified RPC, exact values, network
and custom signet identity, independent custody, Standard PQ/MercaWeave/mixed
transactions, offline PSBT, backup/recovery, watch-only operation, exchange,
merchant, treasury, durable events and authenticated notifications. Lifecycle and
recovery guidance explains contexts, Close ownership, zero values, grants,
concurrency, ambiguous execution and independent readiness gates.

The generated API reference records all2633 exported declarations,156 constructors
and19 public packages from the exact syntax inventory. Its constructor entries
link to capability and ownership contracts; signatures do not substitute for
behavioral qualification. Machine-readable inventories support automated integrators.
Every applicable guide explains eligible MercaWeave authorization, conditional
size/fee/congestion benefits, shared custody, distribution, retirement, recovery,
Standard PQ alternatives and configurable policy boundaries.

All seven executable examples compile and run with no Python/Node on application
PATH: first RPC, independent wallet, MercaWeave group, unsigned PSBT, exchange
planning, merchant requests and local authenticated notifications. Native examples
create exclusive new private synthetic wallets and never sign or submit a payment.
The PSBT example retains two ordered outputs to one destination. The notification
example also exercises durable receiver deduplication before and after ACK.

The first-RPC example was independently executed against the owned pinned Core
fixture: height234 and the original tip remain unchanged, all three never-spend
reserved inputs remain unspent, and the node was safely stopped. No mining,
financial signature, submission or production wallet access occurred. Python's
fixture role is maintainer-only. An initial maintainer import-path error is retained;
all example executions had passed before that harness error, and the corrected
isolated run plus actual Core read passed.

The [qualification record](SDK10_14_QUALIFICATION.json) and
[documentation inventory](SDK10_DOCUMENTATION_INVENTORY.json) record exact hashes,
local link checks and example contexts. Markdown link checking excludes code
fences so Go generic syntax is not misclassified as a link. Production Go packages
are unchanged by this documentation subphase. No new dependency was introduced.
All six inherited matters and explicit group-attestation grammar restrictions
remain documented. This is development qualification, with final security,
additional platforms and stable authorization reserved for SDK11–12.
