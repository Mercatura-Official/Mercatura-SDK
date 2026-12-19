# SDK7 architecture and acceptance boundaries

Authority is the owner-approved SDK7 master order, frozen specifications and pinned Core1.0.4 commit a2e485bfa85c621a9dbace3e6a587544ac3fafdd. SDK6 completion8edb2c1 is formally owner-accepted. No Core/source/binary/network-policy change, independent cryptographic algorithm, new dependency, wallet-engine replacement, separate database or unrelated infrastructure is authorized.

## Reuse and extension

Use the existing libmercatura opaque MasterSeed/SecretKey/PublicKey and encrypted WalletKey handles. SDK5 already implements MercaWeave HKDF derivation, public group keys, address nonces, tagged commitments, native ML-DSA context signing/verification and PQH384. SDK6's read-only pinned Core oracle already compares these with actual unmodified Core code. Reuse the47 reviewed exports and qualify only necessary additive operations. No private seed export is needed for routine derivation, addresses or signing. Missing seed-keyed group record authentication belongs inside the native layer.

Extend the existing SQLite WalletDatabase transaction/migration architecture and EncryptedWallet custody. Group identity, account/purpose/group coordinates, immutable public key, membership and permanent issuance belong in extension tables linked to existing address/UTXO/reservation/operation records. Existing Standard PQ remains usable. Required group migrations may precede dependent lifecycle/address acceptance; report actual accepted weights rather than sequential assumptions.

Reuse the existing public CoreBlockchainProvider, bounded WalletSynchronizer, exact balances, coin selector, fee planner, ordered transaction wire model, PSBT v0 parser, immutable approval claims, shared SubmissionJournal, reorganization recovery and authenticated full backups. Add group-specific eligibility and metadata where needed. Keep construction, private authorization/signing, local verification and broadcasting separate. Neither a provider response nor a declared group label establishes private authority or financial readiness.

No new general-purpose service or database is needed. RPC-only SDK3/4 functionality continues without libmercatura. Private, watch-only, offline and Core-backed roles have explicit capabilities; public group metadata never creates signing authority. Restoring a wallet never clears unknown financial operations or proves issuance freshness.

## Exact protocol facts

MercaWeave witness-v3 script is5320 plus32-byte tagged commitment over canonical raw genesis,1952-byte public key and32-byte nonce. Derivation is network/account/purpose/group bound, with purposes receive0/change1/mining2. Each deterministic wallet group has64 positions; consensus authorization group capacity1024 members is a separate concept. Public-child derivation is unsupported.

Group eligibility follows the actual public authorization key and every input's authoritative spent-output commitment. First input is anchor: signature3309/public key1952/nonce32. Later members have nonce32 and little-endian uint32 anchor reference. Duplicate keys across separate anchors, forward references, duplicate members, inconsistent ownership and wrapped v3 spends are rejected. Canonical manifest/body/final bytes and contexts are checked against Core before acceptance. Existing native cryptographic primitives provide the cryptographic authority; no new protocol domains are invented.

Preserve4096 grouped inputs/256 groups/1024 members where consensus permits; independently enforce transaction bytes, conventional weight, full-byte fee size, verification cost and configurable SDK budgets. Group fee estimates must include all non-witness serialization. No witness discount. Standard inputs cost4 each; grouped cost4 per group plus1 per grouped input. A v3 destination does not compress the current transaction's Standard PQ input signatures.

Core portable.pqgroup has a maximum4096 issued records and requires canonical sequential history. This is an interoperability/export-operation limit, not permission to impose an arbitrary lifetime SQLite ceiling. A full encrypted backup remains the complete SDK recovery mechanism beyond a portable format's representable scope. Reject incomplete/incompatible portable exports explicitly; never silently omit historical ownership or pretend a truncated history is complete. Core wallet record/monitoring authentication does not itself establish freshness or complete chain accounting.

## Financial, recovery and deployment gates

Exact integer MCA accounting, immutable recipient/output mapping, durable identities/claims/reservations, explicit authorization, permanent signed evidence before submission, original-only reconciliation and no blind financial retries remain mandatory. Concurrent/expired workers cannot manufacture proof of non-execution. Incomplete history, pruning, resource exhaustion, uncertain recovery or provider/network substitution fail closed.

Reuse authenticated encrypted snapshots and shared journals. Extend migration and recovery invariants for groups before exposing private-wallet issuance. Group retirement prohibits new issuance while retaining historical ownership/custody. Backups and recovery must preserve imported material and reservations, require trusted external issuance/financial evidence and replay history using durable bounded continuation. No seed-only/full-wallet equivalence, external exactly-once claim or physical-airgap certification.

SDK3-BUILD-001 remains mitigated/open under pinned restricted local builds and exact new inventories. Preserve100 consensus-candidate/101 normal-wallet coinbase maturity, the resolved ordered repeated-output SDK alternative, and deferred Core internal-history limitation. Ordinary exchange settlement remains24 confirmations, separate from consensus and finality. No unrestricted production scalability, independent cryptographic audit, public stable release, release tags or GitHub push is authorized.

Qualification uses only owned synthetic isolated regtest resources. Reuse prior stopped fixtures after verifying owner/profile and preserve the SDK6 signed-not-submitted mixed candidate without mutation/re-sign/retry. Native/source/wheel evidence is reusable only for identical relevant inputs; changed native components require sanitizer qualification. Full accumulated source/wheel/property/live/frozen/historical gates belong to SDK7.17 and final audit. Capture results and honest failed attempts durably. Stop after synchronized SDK7.18 for owner acceptance; do not begin SDK8.
