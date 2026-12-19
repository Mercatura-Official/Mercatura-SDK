# SDK8 approved merchant architecture

Owner authorization: implement and qualify all sixteen merchant subphases continuously, stop after SDK8.16 for owner acceptance, no SDK9. This implementation register records the current owner order; frozen specifications and pinned Core remain authoritative. Version1.0.0-dev; stable target1.0.0. Start72%, end76%; overall=72+0.04*accepted SDK8 percentage. Count only qualified, committed and authoritatively synchronized subphases.

## Baseline and boundaries

SDK7 completion52194766c759043f9e11cf68e688000f30d0787d is clean and self-hosted synchronized. SDK7_OWNER_ACCEPTANCE.json records explicit owner acceptance and the separately synchronized receipt. Core1.0.4/a2e485bfa85c621a9dbace3e6a587544ac3fafdd remains unchanged. Frozen110/prior snapshots139/215/410/628 and SDK7 implementation698/evidence83 are Git-pinned. Exact prior qualification:596source/596installed current composite,2000generated,3840historical in16suites,11native artifacts/48exports,99wheel entries,92runtime modules. Original595case full reports each594PASS/1migrationfixtureerror remain FAIL, superseded by13current cases replacing12;583unchanged cases reused. SDK7 original tmp fixture/raw logs lost; do not claim their recovery. Reuse verified durable reports; no original transaction recreation.

SDK8 adds merchant semantics rather than a new wallet or financial engine. Core-backed integration is first. Independent Standard PQ, MercaWeave, watch-only, offline signer, noncustodial and explicitly authorized custodial processor roles reuse qualified SDK6/7 controllers. Python interfaces define portable contracts for later TypeScript/Go implementations. No hosted server, shopping plugin, fiat/banking service, subscriptions, regulatory platform, new backend/dependency/cryptography, public release or SDK9.

## Component reuse map

| Responsibility | Existing implementation | SDK8 extension |
|---|---|---|
| Network/RPC/amount/address/errors | mercatura.network/rpc/amounts/addresses/errors | Explicit genesis and wallet scope; integer-only invoice and URI fields |
| Persistent merchant ledger | exchange.store.SQLiteExchangeStore / StoragePolicy / versioned migration | Add merchant-scoped immutable invoices, bindings, allocations, receipts, lifecycle/refund/delivery/checkpoint records in the existing SQLite store; no separate merchant wallet database |
| Durable issuance | exchange.addresses.AddressAllocator, wallet.addresses.AddressManager, wallet.group_addresses.GroupAddressManager | Stable merchant/invoice operation namespaces, preserve original allocations and explicit reconciliation across independent stores |
| Receipt recognition/history | exchange.deposits.DepositMonitor, exchange.history.WalletHistoryPager, wallet.provider/sync/balance_ledger | Attribute authoritative owned outputs to permanent invoices; reuse bounded replay and checkpoints |
| Confirmations/settlement | exchange.settlement.ConfirmationPolicy/SettlementEngine | Explicit merchant policy defaults6; persist policy per invoice; leave exchange24 unchanged; rescan threshold crossings at every changed tip |
| Events | events.SQLiteEventStore, exchange durable sequencing/consumer delivery/replay | Transactional merchant outbox joined to immutable lifecycle effects, independent consumers and authenticated delivery adapter |
| Refund/payout authorization | exchange.withdrawals/batches/treasury/reconciliation; wallet.signing/psbt/submission | Merchant-scoped obligations, refundable reservations, explicit destinations and approvals; original-only uncertain submission reconciliation |
| MercaWeave consolidation | exchange.consolidation, wallet.group_consolidation/selection/fees | Merchant/ownership-scoped receipt selection and previews; no duplicate signing/fee engine |
| Backup/recovery | exchange.recovery, wallet.backup/recovery, wallet.group_recovery, shared journal | Preserve permanent merchant-to-address/output/operation associations; external freshness and accounting completeness gates remain mandatory |

## Financial invariants

Immutable invoice terms: merchant, invoice/order identity, wallet, genesis, requested integer units, dedicated receiving address/scheme, UTC Unix creation/expiry seconds, confirmation policy. Allocate/persist before publishing. Identical idempotency requests recover original terms; conflicts fail. Expiry, cancellation and merchant retirement never release ownership or permit reuse. URI/address recognition never establishes ownership/readiness. MercaWeave requires explicit selection, activation and recovery readiness; Standard PQ default.

Receipt identity is genesis+txid+vout, unique across sources and merchants. Preserve immutable destination and amount. Conflicting immutable evidence holds reconciliation. Distinguish requested, observed, confirmed, settled, refunded and accounted amounts. Historical totals may exceed protocol MAX_MONEY but remain bounded per operation; protocol values use Amount. Unknown/incomplete ownership/history/readiness fails closed. No floating-point financial values, silent obligation/recipient changes, guessed missing data or notification-authorized financial effects.

Merchant settlement defaults6 configurable positive confirmations; zero-conf observations remain provisional. Exchange24 preserved. At150s target spacing,6~15minutes and24~60minutes, estimates only. Coinbase candidate100 and normal wallet101 are separate. Active-chain reorganization may reverse eligibility even if receipt block survives but tip depth falls. Keep auditable settlement and reversal identities, deduplicated effects, and separate merchant fulfillment/disposition. Late observation time does not prove broadcast time; partial/excess/late funds remain accounted without automatic refund or reassignment.

Refunds reserve exact remaining authorized refundable balance under durable concurrent exclusion before construction. Destination must be explicitly established; never infer from transaction inputs. Use existing approval, immutable outputs, fees, signed bytes, input reservations, one-time submission and original reconciliation. Multiple partial refunds cannot exceed authorization. Treasury schedules/thresholds are observations, not spending authorization. Group consolidation cannot cross unauthorized merchant/custody boundaries. Settlement liabilities are not automatically spendable wallet liquidity.

## Roles and access boundaries

Monitoring and watch-only services require public ownership/history evidence, not treasury secrets. Read-only views, address issuance, accounting mutation, spending approval, signing, and administration are separate capabilities. Every operation binds merchant+wallet+network; no unscoped fallback. Noncustodial processors never obtain signing authority by monitoring. Custodial processing requires separately explicit wallet binding and spending policy. Multi-merchant financial operations must preserve input/obligation attribution; shared-wallet pooling is not implicitly authorized. Treat this as a required implementation gate rather than claim it already works.

## Notifications and external integration

Reuse normalized event identities/sequences, independent consumers, durable acknowledge/replay and bounded retry/backpressure. Transactional merchant state and its outbox must not diverge. Application callbacks and polling are separate from webhook delivery and spending authorization. No distributed exactly-once claim.

Frozen merchant sections28–29 require a versioned canonical HMAC-SHA3-384 envelope, exact replay tolerance and retry schedule approval before implementation. Owner approval is now recorded in SDK8_WEBHOOK_APPROVAL.json; SDK8.8 must implement its exact format and qualify the adapter and configurable safety bounds; existing reference HMAC vectors are not an approved production envelope. Use a dedicated secret through established libraries, validated explicitly trusted HTTPS destinations, certificate validation, no automatic redirects, bounded request/response/timeouts, replay protection and stable event identity. Never log custody/authentication secrets. Local qualification endpoints must be owned and explicitly isolated; no third-party exploitation tests.

## URI and QR constraints

Pinned Core GUIUtil parseBitcoinURI/formatBitcoinURI, paymentserver and URI tests govern mercatura: compatibility. SDK rejects double slash, duplicate recognized or req-alias parameters, invalid exact monetary text and wrong explicit network. Unknown required parameters fail; unknown optional parameters may be ignored. Canonical amounts have two decimals, labels/messages UTF-8 percent encoded. Core formatting uppercases Bech32 for QR efficiency; shared qualified Address normalizes lowercase and both cases decode. Qt's PrettyDecoded internal text differs for reserved escapes; do not infer SDK semantic decoded text from raw Qt test strings. SDK validates actual native destinations independently, unlike the GUI URI-only parser.

Expose canonical QR payload bytes and a rendering adapter rather than add an image library. Initial profile255UTF-8bytes, error correctionL, byte mode. Core Qt255character display constraint is not a protocol URI/consensus limit. Never truncate to fit. Render/scan/platform claims require corresponding adapter qualification; payload tests alone are not scanner certification.

## Qualification, persistence and checkpoints

Focused source/fresh installed tests per coherent runtime change; full accumulated source/wheel, generated properties, actual owned regtest merchant receipts/refunds/payout/consolidation, authenticated webhook, isolation, interruption/backup and financial gates at8.15. Reuse unchanged native and accepted historical evidence by hashes. Native changes are not planned. No repeat million-record benchmarks or mature-chain mining without affected guarantees. Store indispensable logs/fixtures/checkpoints only under persistent Git-ignored .qualification/sdk8, private permissions, no credentials/private custody in Git. Preserve failed/incomplete attempts separately; never count skips/incomplete work as passed.

All16 phase weights and requirement IDs are in SDK8_TRACEABILITY.json; detailed acceptance only through evidence. Keep implementation progress separate from accepted weights. Compact tracked evidence plus durable digests; exact local active jobs, owned fixtures, unfinished files and next action in SDK8_RESUME_STATE.json and .qualification/CONTINUATION.md. Commit/push only authorized self-hosted main; no force/history rewrite, new token, releases or tags. If authentication fails, request interactive existing credentials. Pause only affected material incompatibility, HIGH/CRITICAL, dependency/Core/policy/sync/resource blockers; continue independent authorized work. Stop owner after8.16, no SDK9.

## Inherited restrictions

Preserve SDK3-BUILD-001 pinned setuptools/explicit package list/isolated build/exact contents; no unrestricted distribution/sdist certification. Preserve100/101maturity, ordered repeated-output alternative without merging obligations, and SDK4-HISTORY-001 bounded SDK work versus unbounded Core-internal history costs. Controlled Linux development qualification is not unrestricted production, additional-platform, independent audit or guaranteed-finality certification. Preserve all original maintenance register entries and release limits.
