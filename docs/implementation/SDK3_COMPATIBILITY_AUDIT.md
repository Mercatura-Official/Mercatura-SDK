# Joint Core and SDK development compatibility audit

This SDK3 development audit supplements the frozen SDK2 matrix. It is not the
joint production-release audit deferred to SDK11/SDK12. Historical specifications,
vectors, schemas and checksums remain unchanged at SDK2 commit `a774a53`.

Core reference: `a2e485bfa85c621a9dbace3e6a587544ac3fafdd`, version 1.0.4,
RPC version 10004. SDK repository version: 1.0.0-dev; distribution: 1.0.0.dev0.
Both pinned daemon/CLI binary hashes and tracked Core integrity pass before/after
qualification. Pre-existing untracked Core resources and existing node data remain
untouched. Hash matching is not independent build provenance or a reproducible release.

| Compatibility surface | SDK3 qualification and limits |
|---|---|
| Linux WSL2 x86-64 / CPython 3.10.12 | Unit, generated property, isolated integration, installed-wheel and example qualification |
| Other Python 3.10+ runtimes | Declared language contract; execution not qualified beyond 3.10.12 |
| Windows/macOS | Execution not qualified; cookie/journal ACL operations fail closed outside POSIX |
| Default regtest | Standard PQ, typed RPC, blockchain/UTXO, exact amounts, 100/101 maturity, wallet and live forks |
| Explicit regtest MercaWeave height 0 | Matching SDK profile, v3 issuance, two-input grouped raw and PSBT lifecycle, encrypted recovery |
| Default/custom signet | Five actual isolated Core acceptance/rejection scenarios plus malformed/missing/reconnect unit regressions |
| Mainnet/testnet profiles | Pinned source/constants and unit identity tests; no public-network financial qualification |
| RPC catalogue | 160 public source metadata entries; unavailable runtime ZMQ remains conditional, not advertised as usable transport |
| Typed contracts | Seven formal base method contracts plus validated domain wrappers; catalogue presence does not qualify every Core RPC |
| Monetary accounting | Integer base units, exact decimals, rational rates, input/output conservation and explicit fee ceilings |
| Measurements | Core conventional transaction weight preserved; Core decoder vsize is full serialized bytes; effective fee size additionally includes verification policy. These quantities are not interchangeable |
| Construction | Separate exact ordered distinct-destination outputs; repeated-destination construction explicitly disabled |
| Authorization | Core-backed Standard PQ/MercaWeave signing and policy validation; native independent SDK cryptography absent |
| PSBT | Native DEFAULT mode, unsigned identity preservation, partial processing and explicit finalization |
| Wallet recovery | Full Core backup/restore, issued-range assertion and durable explicit full-rescan gate; no independent storage or seed/child export API |
| Events | Mandatory durable polling, ordered forks, reversible thresholds, replay/ack/restart; no exactly-once external effects |
| Optional ZMQ | Runtime unavailable; discovery and hint protocol only. Actual transport not implemented or passed |
| Release | No stable package, release tag, authenticated release artifact, cross-language or production-readiness claim |

## Source and live parity review

Targeted pinned-source review and the isolated fixtures agree on:

- `src/rpc/rawtransaction_util.cpp`: normalized arrays preserve ordering but
  `ParseOutputs` rejects duplicate decoded destinations; `joinpsbts` in
  `src/rpc/rawtransaction.cpp` shuffles output/input order and invalidates
  transaction-bound authorization. No qualified order-preserving alternative was
  established in SDK3. See the precise [limitation](SDK3_TRANSACTION_LIMITATIONS.md).
- `src/psbt.cpp` and wallet signing: native PQ permits only DEFAULT signing mode;
  processing without finalization can report incomplete even with signing data.
  Core finalization/extraction and mempool acceptance are separately tested.
- `src/consensus/validation.h`, RPC serialization and wallet fee policy: conventional
  weight remains distinct from full-byte/effective fee accounting. Local unsigned
  limits are conservative; missing prevout amounts never become zero.
- `src/wallet/wallet.cpp` maturity and `src/wallet/spend.cpp` normal selection:
  consensus candidate eligibility is 100 confirmations, wallet selection 101.
  Both boundaries pass actual isolated qualification. No SDK override or Core
  alignment was implemented. The separate maintenance review requires a joint
  compatibility audit and explicit baseline revision if behavior changes.
- `src/wallet/rpc/wallet.cpp` and `rpc/util.cpp`: PQ/accounting indicators do not
  independently establish ordinary historical rescan completion. Encrypted restore
  is gated durably until explicit unlock/full rescan with ready evidence succeeds.
- `src/kernel/chainparams.cpp` and connection verification: default/custom signet
  share genesis, so expected challenges must be pinned/configured independently.
  All application operations retain reconnect verification; implicit HTTP auto-open
  is disabled. Both prior HIGH findings remain resolved.
- Wallet `listsinceblock` is a reconciliation source, not finality. Removed entries
  are reobserved with `gettransaction`; missing/current counts remain unknown or
  conflicted as appropriate. Source-bound cursor, ancestry and event/checkpoint
  commits survive abrupt delivery process exit without acknowledgement.

## Financial and operational audit

Every qualified mutation is explicit and one-shot. Signed transaction identity,
outputs and bytes are durable before broadcast. Lost accepted-broadcast replies are
AMBIGUOUS, block another journal mutation and reconcile the same transaction after
restart. No blind recreation, replacement, automatic financial retry or output merge
occurs. Wallet lifecycle and issuance require explicit scope/authorization; secrets
are excluded from diagnostics/evidence. Imports access no credentials, sockets,
databases or native SDK library. Only temporary fixture nodes are mutated.

SQLite durability is qualified for trusted private local POSIX directories and FULL
synchronization semantics, with schema checks, exact operation claims and atomic
event/checkpoint updates. Hardware power-loss, hostile database files and non-POSIX
ACL durability are not qualified. Resolver/header deadlines remain cooperative.
Default response sizes, queue/history/payload/tracked-wallet bounds and deep-fork
limitations remain explicit. Notifications never grant financial authorization.

The API review confirms RPC-backed functionality only, zero mandatory third-party
Python runtime dependencies, qualified exact build/schema tools, preserved MIT/Core
encoding attribution and no scope expansion into SDK4 or native wallet engines.
All major requirement/deferred dispositions are recorded in the separate SDK3
traceability register; historical NOT_IMPLEMENTED statuses remain historical.
