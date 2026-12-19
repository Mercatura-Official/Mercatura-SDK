# Mercatura SDK8 final qualification report

SDK8 accepted implementation progress is100%; overall SDK progress is76%. Project-owner completion acceptance is pending. SDK9 has not begun.

SDK version1.0.0-dev, stable target1.0.0. Branch main. Authorized authoritative origin: https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK. Pinned unmodified Core1.0.4: a2e485bfa85c621a9dbace3e6a587544ac3fafdd.

Synchronized SDK8.16 completion commit: `a6087801d8c0647f8dce54f261e7232aff6b9440`. The subsequent completion-receipt commit contains this report and the complete accepted commit table; its exact authoritative HEAD is recorded in persistent final-sync evidence and the owner handoff.

| Subphase | Acceptance | Commit |
| --- | --- | --- |
| SDK8.1 — Baseline and architecture | ACCEPTED | 8fe864fc321ea7b454edcaf5312369041d0b179c |
| SDK8.2 — Payment URIs and QR integration | ACCEPTED | 1b7e8eef4787884d457f25434ff419db898dae75 |
| SDK8.3 — Merchant identities, storage and address allocation | ACCEPTED | 502cdaeaa47e8ede6e5dcf6021557f4e0ab01d19 |
| SDK8.4 — Invoice generation and lifecycle | ACCEPTED | 44a4f4fce76fc7d645a40d21532e42463b5a5509 |
| SDK8.5 — Payment detection and accounting | ACCEPTED | e40654de07e33d98220d21d85ec6ff16152589a9 |
| SDK8.6 — Confirmations, settlement and reorganizations | ACCEPTED | 83a941a081afe76b072d6f57de2a76da27a0d124 |
| SDK8.7 — Partial, excess, expired and late payments | ACCEPTED | 978330334ff2cec4571dbe3866e08d466b385f39 |
| SDK8.8 — Notifications, events and webhooks | ACCEPTED | c7418fc0abe5c7475722ca2cb430b2a2d93b5104 |
| SDK8.9 — Refund management | ACCEPTED | 2f852070439258ecc44d8435e1010788f7cca2cf |
| SDK8.10 — Merchant treasury and payouts | ACCEPTED | 44c1eec92b148f82b0c891e7c10b8d12e889e06c |
| SDK8.11 — MercaWeave consolidation | ACCEPTED | 9ea75153db4d862abf653e908fa0e3263e383baf |
| SDK8.12 — Payment processor and multi-merchant support | ACCEPTED | fdde92a106d166f51f7a8535122bf4224b4a7153 |
| SDK8.13 — Integration APIs and access controls | ACCEPTED | 0de68ae7131661df755c68abd1302caaf0d996a9 |
| SDK8.14 — Documentation and examples | ACCEPTED | 76720b4f5b88026f424621de037cdc9814cb182b |
| SDK8.15 — Integrated qualification | ACCEPTED | c90636c211afb72c46f2274e1486503c66a4235e |
| SDK8.16 — Final audit and acceptance | ACCEPTED | a6087801d8c0647f8dce54f261e7232aff6b9440 |

Requirements traceability covers all16subphases and83requirements in SDK8_TRACEABILITY.json. The approved webhook contract and SDK7 owner acceptance remain recorded. Exact prior accepted SDK7 records report596source and596installed checks,2000generated cases,3840historical checks and110frozen specification hashes; these are inherited recorded counts rather than estimates or claims of new expensive execution.

The current accumulated source and installed-wheel qualification each covers792unique test IDs, represented by798entries in the current discovery inventory. Accepted execution runs were a complete796-test baseline (790unique IDs) and a20-test current API supplement, or816actual accepted executions per mode.18baseline API cases were superseded by the current supplement; six inherited SDK4 cases are discovered twice and remain explicitly reported as duplicate occurrences. Every accepted execution passed, with0failures,0errors and0skips. SDK8_16_TEST_ACCOUNTING.json contains the exact IDs and arithmetic.

The supplement closes SDK8-ACCESS-001: a public deployment could previously receive a read-only consolidation planner retaining a private owner handle. The corrected facade requires a genuine WATCH_ONLY database, no vault, no owner handle, matching source UUID/network and fresh checks on every call.20current source/20fresh-wheel cases pass. The current wheel differs from the complete baseline only in api.py and RECORD;53other API functions are AST-identical. Only affected cases were repeated. Baseline Python in-process line coverage was89.93%, excluding native internals, child processes and live Core; it is not relabelled current single-run coverage or a security proof.

New merchant state-transition qualification exercises1000generated receipt/status/depth/duplicate/incomplete-history cases against an independent exact model. The complete baseline also executes1000URI cases and1000existing group-container cases in each mode. Generated public containers are not claimed valid financial spends. Source and installed environments are separated; retained exact wheels and input hashes support the composite evidence.

| Recorded live financial and merchant gate | Result |
| --- | --- |
| Original receipt/accounting audit |10transaction outputs;62,857base units;10current invoice snapshots across native, Core and watch sources; no duplicate output attribution |
| Settlement and reorganization | Default6/configured2confirmation crossings; actual surviving-receipt-block depth loss;7positive and3reversal effects; current public reconciliation PASS |
| Partial/excess/expiry/late | Multiple partial receipts, exact totals, excess, expired unpaid, late discovery, default REVIEW and explicit ACCEPT, permanent ownership and no automatic refunds PASS |
| Refunds |3original refunds: two partials and one full;22,500principal and18fees; concurrent exclusion, over-refund rejection and one uncertain original submission recovered across restart PASS |
| Treasury/payouts |2,000hot-to-cold,250cold-to-hot,600batched Standard/MercaWeave payout principal;18fees; explicit policy, liquidity exclusion and original signed evidence PASS |
| Cold/backup/recovery | Actual native backup/restore and restored2,000receipt; offline PSBT handoff;1,744cold ownership at the qualified boundary, original/restored wallets counted once |
| Authorized MercaWeave consolidation | Two original5,000receipts, one authorization group,6fee;5,520serialized bytes,6,054weight, fee-accounting size5,520 and verification cost6 |
| Consolidation comparison | Same-count hypothetical Standard baseline10,716bytes/11fee versus grouped5,520bytes/6fee;5,196bytes and5base-unit potential saving for that eligible structure |
| Independent previews | Original native33,500/4input owner preview retained; current actual key-free watch23,857/5input quote,16,208serialized bytes, no authorization/reservation/submission |
| Final financial original audit | All7original signed refund/treasury/consolidation transactions reverified; finance wallet15,114units; refund principal22,500 retained;0new financial operations, transactions or blocks |

All amounts above are exact integer base units;100units equal one MCA. Financial wallet liquidity, invoice settlement, refunds and overlapping public/private wallet projections remain distinct. The public watch projection includes owner receipts and is never added again as a second balance. Addresses, original obligations, refund destinations, recipient mappings, submission bytes and ownership evidence remain permanent.

The actual key-free gateway recognizes Standard123 and MercaWeave234units (357total) with two-confirmation settlement, duplicate-safe accounting and a separate actual daemon/public-database restart. The initial owner issuance component closes private custody before public monitoring in that same job; separate OS monitoring execution is established by the later restart script, not by that initial owner context. Current public monitoring and consolidation preview require no private vault/owner handle. Multi-merchant qualification includes10actual unsafe scope/source/alias rejections, independent event consumers, actual Core endpoint/wallet uniqueness and per-call application grants/revocation.

Current two-merchant authenticated HTTPS qualification delivered61original events:38native-shop and23rpc-shop, including all9refund events. Original IDs/body hashes, separate merchant secrets/inboxes and zero receiver financial records were verified. The earlier actual20-event/21-request sender/receiver restart, lost-response retry and durable deduplication evidence is reused for unchanged delivery functions. Authentication is the approved versioned length-framed HMAC-SHA3-384 over timestamp, stable event ID and exact body bytes, constant-time verification,±300seconds, at most6attempts and15/60/300/900/3600second retry delays. Each retry authenticates a fresh timestamp while retaining event/body. Four OpenSSL-checked cross-language reference vectors and exact TypeScript BigInt/Go uint64 instructions are preserved. Notifications never authorize spending; distributed exactly-once delivery is not claimed.

Frozen historical integrity passed:110specification hashes; unchanged accepted3840historical-check counts and validator/input digests; prior implementation snapshots139/215/410/628/698 and83SDK7evidence files; unchanged pinned Core source/binaries. Core tracked tree is clean; existing owner untracked build/support artifacts remain untouched.11native artifacts and48exports match accepted hashes; applicable prior sanitizer qualification is reused because production native code/artifacts are unchanged. No native rebuild, mature-chain regeneration or repeat of old million-record benchmarks was required.

Current package inventory is118exact files, zero runtime dependencies, with unexpected/duplicate/modified-artifact rejection. Dependency/license review verifies7existing pinned versions,494RECORD files and21license digests. No new dependency, cryptographic algorithm, database backend, merchant wallet engine or application server was introduced. The current implementation snapshot has676files; compact evidence snapshot88records. Documentation inventory has20guides,68public exports,222methods,37local links and one safe executable example qualified in3source/3installed tests. Every applicable guide covers eligible shared MercaWeave authorization, potential fees/storage/congestion savings, custody/recovery, Standard PQ alternatives and configurable policy.

Ten technical SDK8findings and one LOW test-accounting clarification are resolved and evidenced; no unresolved SDK8HIGH or CRITICAL finding remains. Failed/incomplete attempts, including harness table-name/Enum-identity/bootstrap checks and final-audit legacy status/count-label corrections, remain preserved and are not counted as successful gates. Some pre-SDK8 sole /tmp logs were lost in the Windows restart and are not claimed recovered. Accepted tracked records and independently verified unchanged inputs are reused; all new indispensable SDK8logs, original signed evidence, backups, fixtures, retained wheels and checkpoints persist in Git-ignored .qualification/. The protected persistent digest inventory records380important files without exposing their private contents.

Restrictions remain: development qualification on recorded Linux x86-64/Python3.10.12 and pinned regtest, not unrestricted production, other-platform or stable-release approval. Source distributions/public publication/tags are unqualified or unauthorized. TypeScript/Go merchant implementations are future scope; this phase supplies portable semantics/vectors and preserves existing Python/Core/native interoperability, not unexecuted language-port claims. Offline cold qualification demonstrates runtime network disablement/zero connections and real handoffs, not a physical air-gap. Application authentication is external; IDs are not credentials and Python facades do not sandbox hostile in-process code. Ordinary confirmations do not guarantee finality. Six merchant confirmations estimate15minutes and24exchange confirmations60minutes at150second target spacing, without guarantees.

Retain SDK3-BUILD-001 restricted setuptools84.2.1/offline pinned builds/explicit packages/exact artifacts;100confirmation candidate eligibility versus101normal wallet selection; repeated-destination Core RPC restrictions with qualified ordered construction and no silent merging; and SDK4-HISTORY-001 deferred Core internal wallet-history costs while SDK processing stays bounded. Core and frozen protocol inputs were not modified. Production wallet data was not touched.

The owned main fixture is stopped at128and the owned cold fixture at125. Active qualification jobs are finished. Permanent financial/ownership evidence and continuation instructions remain under .qualification/sdk8/. Final clean-tree and authoritative-HEAD verification is required and recorded with the completion receipt. Stop for project-owner SDK8acceptance; SDK9 has not begun.
