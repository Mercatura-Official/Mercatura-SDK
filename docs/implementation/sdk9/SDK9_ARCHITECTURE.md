# SDK9 TypeScript architecture and qualification boundary

SDK9 implements the accepted Python SDK3–SDK8 functionality independently in
TypeScript, without a Python runtime, service or subprocess. SDK10 follows only
after every SDK9 mandatory gate is qualified, committed and synchronized. The
combined owner directive authorizes that automatic transition; stop after SDK10
and do not begin SDK11. Partial language implementation is never complete parity.

The authoritative baseline is SDK8 receipt b534ecedce97c4fef61610d289ff28c2e6f4a9c0,
implementation completion a6087801d8c0647f8dce54f261e7232aff6b9440, pinned unmodified
Core1.0.4 a2e485bfa85c621a9dbace3e6a587544ac3fafdd and SDK1.0.0-dev. The immutable
Python baseline contains405public declarations,160public RPC catalogue commands
and124stable error codes. SDK9_10_REQUIREMENTS_TRACEABILITY.json inventories
actual Python callable behavior and original requirement references. Its language
entries remain NOT_IMPLEMENTED until independent language evidence establishes
parity; Python evidence does not count as TypeScript/Go implementation testing.

The package identity is @mercatura/sdk. Strict TypeScript produces JavaScript and
declarations; ESM and CommonJS need separate isolated consumption qualification.
The qualified runtime candidates are Node22.24.0 and24.24.0 on Linuxx86-64;
TypeScript7.1.2 and pinned Node22type declarations are development tooling. Node20
is below the approved minimum and is not a qualified SDK9 runtime. Package
publication, stable tags and additional-platform claims remain unauthorized.

RPC, network, exact amounts, addresses, errors, blockchain, transactions, mining
and event interfaces must operate independently of native crypto where the frozen
architecture permits. Imports must perform no network, financial, wallet or native
loading operations. Native-dependent functionality uses explicit trusted library
paths, the qualified48-export libmercatura C ABI and Node-API. Secrets stay in
opaque native resources except explicit authorized import/export boundaries;
async work must retain resources until completion and prevent concurrent close
from destroying in-flight handles. Binding-specific sanitizer, concurrency,
cancellation and lifecycle tests are mandatory before native acceptance.

Financial storage remains SQLite with permanent ownership, exact decimal-string
aggregate records, immutable submission evidence, one-time claims, transactional
migrations, indexed bounded queries and explicit recovery holds. A language
provider is separately qualified inSDK9.8; existing backend availability is not
provider qualification or live database interchange approval. No alternate
financial engine, database platform or server framework is introduced.

Standard PQ wallets, MercaWeave groups and mixed transactions, exchange settlement,
withdrawals/batches/cold treasury, merchant invoices/payments/refunds/payouts,
watch-only access boundaries, durable events and authenticated webhooks must
preserve their accepted semantics. Spending requires explicit original financial
authorization and reconciliation. SDK8-ACCESS-001 applies to every read-only
public deployment path: no private wallet handle can be passed through a preview.

One MCA equals100base units; bigint is mandatory where precision requires it.
Individual Amount and transaction bounds remain separate from arbitrary-precision
historical aggregates. Preserve missing/null/unknown values and canonical decimal
strings, not binary floating-point accounting. Exchange confirmations default24;
merchant confirmations default6. Both are configurable; ordinary confirmations
never guarantee finality or replace consensus maturity or spending authorization.

Webhook authentication remains the approved v1 length-framed HMAC-SHA3-384 over
UTC timestamp, stable event ID and exact body bytes, constant-time comparison,
300second tolerance and at most6attempts with15/60/300/900/3600second delays.
Retries use fresh timestamp/MAC and the same event/body. Dedicated notification
secrets never substitute for custody keys. No notification grants financial
permission or distributed exactly-once guarantees.

All sixteen weighted subphases have separate acceptance records and commits.
SDK9progress is76+(0.06×acceptedSDK9percentage); SDK10starts at82and ends at88.
Accepted progress counts only qualified, committed, authoritatively synchronized
work. Full independent language/package/live qualification remains a mandatory
integrated boundary; focused implementation tests do not replace it.

Preserve the restricted setuptools maintenance matter,100candidate/101normal
wallet coinbase maturity distinction, ordered repeated-destination construction
and SDK4-HISTORY-001 Core internal history-cost restriction. Core source, binaries,
consensus and wallet policy remain unchanged. All live financial tests use owned
isolated persistent regtest nodes, synthetic keys/funds and original signed
submission evidence. New-language databases and artifacts are separate until
specific interchange qualification proves otherwise.

MercaWeave is appropriate for eligible shared authorization within approved
custody and merchant boundaries. Group structure can reduce transaction size,
fees, storage and network congestion, but savings depend on actual inputs.
Preserve group distribution, retirement, independent freshness, backup and
recovery evidence; Standard PQ remains the separate-authorization alternative.
Configure group, selection, fee, confirmation and consolidation policies explicitly.

Owner execution amendment: complete and synchronize SDK9, preserve all evidence and
the private decision log, prepare the persistent SDK10 continuation checkpoint,
then stop. SDK10 remains unstarted until an owner resume instruction. The approved
SDK10 design and future82-to88 progress formula remain recorded; automatic start
is superseded by `SDK9_STOP_AMENDMENT.json`. SDK11 remains unauthorized.
