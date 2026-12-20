# SDK10 comprehensive Go SDK completion report

SDK version `1.0.0-dev`; stable target1.0.0 remains future authorization.
SDK9 owner acceptance and authorization for SDK10.1–16 are recorded in
[the authorization record](SDK10_OWNER_AUTHORIZATION.json). SDK9 receipt:
`9a18ba2a85a694adb9d2bb54ee51059a31cff594`.

All16 SDK10 subphases are qualified, separately committed and accepted after
authoritative synchronization: SDK10 **100%**, overall SDK **88%**.
The [completion receipt](SDK10_COMPLETION_RECEIPT.json) records exact implementation
commit references and verified synchronization. Final receipt HEAD equality and a
clean tree are verified after that receipt is pushed.

## Accepted implementation commits

| Subphase | Capability | Exact implementation commit | Status |
| --- | --- | --- | --- |
| SDK10.1 | Baseline and architecture | 25f02d3e17689aab6aab09c49b4dc866d5531d77 | Accepted and synchronized |
| SDK10.2 | Go module and public interfaces | a635e141c2f270c0ca1833a36c6e7a77b30b720b | Accepted and synchronized |
| SDK10.3 | Network and monetary primitives | 38f90255df1662bccce8715ca880e97bfc24bd92 | Accepted and synchronized |
| SDK10.4 | Unified error architecture | b9d1ec9097428e4e2ade26deef824c5ee38f9b15 | Accepted and synchronized |
| SDK10.5 | RPC transport and compatibility | 3b5d6cf0e9e78e24e77c80e13c13ad107a948ab8 | Accepted and synchronized |
| SDK10.6 | Blockchain and transaction interfaces | 402766f49aa083fd3187680775afc96252048bc1 | Accepted and synchronized |
| SDK10.7 | Native cgo binding | a33e8ce6ce43f2bcac78a90788009c161adc524e | Accepted and synchronized |
| SDK10.8 | Storage and durable state | 3d61a97e753c643cead53effd98722921719c99f | Accepted and synchronized |
| SDK10.9 | Independent Standard PQ wallets | 7ada301eb8d05403d49e6afe6c6517f2e0611a21 | Accepted and synchronized |
| SDK10.10 | MercaWeave wallets and transactions | 692a6332c2e731069d4ed14ad87d7fdbe659a187 | Accepted and synchronized |
| SDK10.11 | Exchange integration | 974d01b173c636ede1249dd10467f629eb89c059 | Accepted and synchronized |
| SDK10.12 | Merchant integration | 6dc4f6c790c80a221e0b340dedd08a4d1a642726 | Accepted and synchronized |
| SDK10.13 | Events and webhooks | 678b6eb2ed94d4e8a968d4575a27dc7f6bdf0564 | Accepted and synchronized |
| SDK10.14 | Documentation and examples | 8800e352241eda1b225abbb8c4606c4d49cfb676 | Accepted and synchronized |
| SDK10.15 | Integrated qualification | bd18248fcf985924b4acebe5d8d3ddb7843883c3 | Accepted and synchronized |
| SDK10.16 | Final audit | 97103cd8fd138c4d02a68855d3692c698f65ccc5 | Accepted and synchronized |

The first four distinct implementation commits were synchronized together after
owner-restored authentication. Later subphases have individual direct-authority
receipts. SDK10.5 has an additional qualified reporting receipt commit
`e9ec459929e35d9cbeb14dd4bb9ef9ce0ecf5c9f`. Accepted history was never rewritten.
The completion receipt records the synchronized SDK10.16 implementation and
all16 accepted commits. Its containing Git commit records final receipt metadata;
exact final receipt HEAD equality and clean-tree evidence are retained in the
persistent local continuation/final-sync records.

## Implemented capabilities

Module `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go` independently
implements the approved SDK3–8 observable scope through19 idiomatic public packages.
It provides exact monetary/aggregate/network/address primitives, all124 error IDs,
160-entry classified RPC catalogue, physical-connection identity verification,
blockchain/mining/raw transaction/ordered repeated-output/PSBT interfaces, and
opaque resource-safe integration with the existing48-export native C ABI.

Independent Standard PQ and MercaWeave wallets support encrypted custody, imports,
locked reopening, epochs/revocation, permanent issuance, bounded discovery/reorgs,
exact balances, reservations, selection/fees, explicit signing, mixed transactions,
offline/watch-only PSBT, original signed evidence, durable submission/reconciliation,
authenticated backup and held restoration/recovery. Canonical group export retains
reservation/member order even when competing handles finish out of order.

Exchange controllers provide permanent deposits,24-confirmation configurable
settlement, credits, accounting, explicitly approved withdrawals/batches/repeated
outputs, exact fee allocation, consolidation, hot/cold/offline treasury, claims,
fencing, durable events and reconciliation. Merchant controllers provide permanent
invoices/URIs/QR adapter contracts, partial/excess/late/expired payments,6-confirmation
configurable settlement, explicitly authorized refunds/destinations, payouts,
treasury/consolidation, merchant isolation, access grants/revocation, watch-only
processors and durable reporting. QR image/scanner generation is a trusted caller
adapter, not a bundled qualified scanner or hosted payment service.

Shared events preserve stable identities, ordering, independent consumers, bounded
replay and acknowledgements. Webhooks use the exact approved versioned length-framed
HMAC-SHA3-384 over timestamp/ID/original body, inclusive300second tolerance, six
attempts with15/60/300/900/3600second delays, fresh retry authentication, pinned
verified TLS, immutable configuration, merchant-specific secrets, durable leases,
stale-worker fencing and permanent receiver deduplication. Notifications never
authorize financial action. Optional CheckpointStore/hint protocols are interfaces;
SQLite and authoritative RPC polling are the bundled qualified implementations.
No ZeroMQ hint implementation or alternative database is claimed.

The [complete compatibility matrix](SDK10_THREE_LANGUAGE_COMPATIBILITY.json) maps
405 accepted reference declarations,179 classes and902 methods to actual Go or
composed equivalents with requirement IDs and evidence.102 SQLite provider
operations are covered. The [public inventory](SDK10_API_INVENTORY.json) contains
2633 exported declarations; these counts index coverage, not unique tests.
The [requirement gates](SDK10_REQUIREMENT_GATES.json) and
[deferred disposition](SDK10_DEFERRED_REQUIREMENTS_DISPOSITION.json) retain the
frozen semantics and all future-phase boundaries. No mandatory SDK10 item is deferred.

## Qualification and evidence

| Current execution context | Qualified named leaf cases/executions |
| --- | ---: |
| Complete current Go source (`go test`, native paths enabled) |1122 |
| Complete current Go race (`go test -race`, same exact case IDs) |1122 |
| Isolated copied current module, CGO disabled |819 |

There are1122 unique current unconditional named cases,2244 current source/race
leaf executions and819 separately counted copied-module executions. The819 are
not extra unique cases. Seven examples compile/run independently; an additional
actual owned-Core read and local SQLite inbox exercise their explicit modes.
CGO1/0 external consumer binaries execute with `PATH=/nonexistent`. Application
runtime has no Python/Node/TypeScript/JavaScript subprocess or hidden service.

[Integrated qualification](SDK10_15_QUALIFICATION.json) records separate actual
contexts: `go vet`, cgocheck2, applicable ASan/UBSan/LSan, bounded functional fuzz
and property tests, all36 historical migration versions,483 accepted schema
objects, process interruption, indexed queries/resource exhaustion, backup/restart,
current custody concurrency and cross-language formats. Latest webhook and URI
fuzz runs execute11387 and15129 inputs; they do not inflate named-case counts.
Go race and C sanitizer evidence have distinct scopes. Unchanged native-engine
and accepted Python/TypeScript evidence is reused only for matching relevant
inputs/runtime assumptions; new Go paths have independent qualification.

Owned pinned-Core evidence covers independent Standard PQ/MercaWeave/mixed and
offline transactions, exchange withdrawals/batches/consolidation/treasury, merchant
partial/full refunds, ordered repeated-destination payouts and separate cold
custody. SDK10.12 preserves six original signed financial transactions, each with
6base-unit fee, and original reorganization recovery. This is fixture-specific,
not a universal fee claim. No original live stage was replayed for integrated
qualification. Both owned nodes are stopped at234 with their original tip,
all three reserved offline inputs unspent and the sealed SDK9 database intact.

Python/Go and TypeScript/Go verify applicable real signatures/transactions, PSBT,
portable/authenticated backup and recovery records, exact public wire values,
errors, constants and four webhook vectors. Go reverse receiver tests retain
one permanent ID/body across Python/TypeScript retries. Random signatures need
not be byte-identical. No direct simultaneous live SQLite interchange is claimed.

[Documentation](SDK10_DOCUMENTATION_INVENTORY.json) covers installation, native/CGO,
first RPC, exact amounts, independent/group/mixed/watch/offline/PSBT/recovery,
exchange/merchant/treasury/events/webhooks/reconciliation/errors/contexts/resources,
2633 signatures and156 constructors. Every applicable guide explains MercaWeave
eligibility, conditional savings, shared custody, distribution/retirement/recovery,
Standard PQ alternatives and configurable policies. All local links and actual
examples were qualified. See [the developer guide](../../go/GETTING_STARTED.md).

## Dependencies, findings and preserved integrity

Go1.27.5/Linuxamd64 on Ubuntu22.04/WSL2, GCC11.4.0, glibc2.35 and existing
SQLite3.37.2-2ubuntu0.10 are the qualified development baseline. Module language
minimum1.25 does not qualify older compilers. There are no external Go modules.
Native custody uses the existing libmercatura installation:11 artifacts,48 exports,
ABI65536/capabilities1023. CGO-disabled builds retain RPC/public formats/authentication;
native/SQLite opens report DEPENDENCY_UNAVAILABLE. Installation remains explicit.

The [module/dependency inventory](SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json) and
[dependency recheck](SDK10_DEPENDENCY_SECURITY_RECHECK.json) preserve exact versions,
checksums, source references, licensing, runtime/build roles and relevant advisories.
Licenses include SDK MIT/Bech32 notices, Go BSD-3-Clause, SQLite public domain,
existing mldsa-native MIT/libsodium ISC/Argon2 Apache-2.0 and the existing compiler/
libstdc++ runtime exception. No unapproved dependency or second crypto engine was added.

The [finding register](SDK10_FINDINGS_REGISTER.json) has no unresolved SDK10 HIGH
or CRITICAL. Corrections retain failed attempts and current passing evidence.
LOW SDK10-EVIDENCE-001 explicitly excludes three stale derived summary hashes:
an overwritten baseline summary and two qualifier stdout files originally hashed
while empty.617 underlying recorded files match; fresh baseline and complete
current gates independently supply evidence. Accepted historical report digests
were not rewritten to conceal the discrepancy.

All110 frozen specification hashes, pinned Core source/binaries
`a2e485bfa85c621a9dbace3e6a587544ac3fafdd` (Core1.0.4), accepted Python/TypeScript,
native artifacts/header/ABI and3840 historical evidence checks remain intact.
Private qualification/owner decision records are ignored and untracked. The full
combined private decision history remains LOCAL-ONLY in the owner report; technical
findings and limitations remain public here.

## Six inherited maintenance matters and limits

1. SDK3-BUILD-001: restricted Python setuptools conditions; preserve explicit
   inclusion/exact artifact controls; upstream permanent correction is not claimed.
2. Coinbase maturity:100-confirmation candidate consensus eligibility versus101
   normal Core wallet selection; no policy or consensus change.
3. Repeated-destination Core RPC construction restriction: ordered SDK outputs
   remain separate; this is not a destination-uniqueness consensus rule.
4. SDK4-HISTORY-001: SDK processing is bounded; inherited Core internal history
   RPC costs are not claimed bounded. Retain orphan/removed evidence.
5. SDK9-NATIVE-003 LOW: independent Node24 OpenSSL24-byte exit allocation;
   Node22 sanitizer evidence remains qualified, no Go defect or Node24 zero-leak claim.
6. SDK9-GROUP-001-PYTHON MEDIUM: serialize Python group completion for portable
   export; full authenticated backups preserve ownership. Go canonical export is
   qualified; the accepted Python source was not modified.

Python-v1 and TypeScript-v1 local group-attestation retirement grammars differ;
Go explicitly qualifies both named formats and preserves original attestations.
Core commitments/transaction formats remain compatible. Notification key material
in managed Go memory has no guaranteed-erasure claim. Trusted callbacks/providers/
clocks must honor their contracts. Matching balances alone never establish readiness.
There is no guarantee of ordinary-confirmation finality, wall-clock settlement,
distributed exactly-once delivery or universal MercaWeave size/fee/performance savings.

Final comprehensive security, independent release-binary provenance, additional
platforms and stable-release authorization remain SDK11–12. No SDK11/12 work,
Core/consensus/wallet-policy changes, mainnet financial activity, production-wallet
access, public package publication, stable tags or unrelated mirrors were started.
An SDK11 continuation checkpoint is prepared locally only. Stop for owner SDK10
acceptance; SDK11 requires separate authorization.
