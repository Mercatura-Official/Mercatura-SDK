# SDK6 independent Standard PQ architecture and acceptance scope

SDK5 is formally owner-accepted at96671a0. SDK6 uses the owner-approved18-phase
work order, weights and revised50+0.12*accepted-percent accounting. Frozen SDK2
planning estimates are historical; do not rewrite them to match revised weights.
Version stays1.0.0-dev. No SDK7 or stable/public release is authorized.

## Boundaries and reuse

Native libmercatura owns seeds/expanded secret material, secure randomness,
ML-DSA-65, hashes/KDFs and exact private Standard PQ derivation. Reuse its approved
opaque handles, Core parity, explicit lifetime/export and truthful locking controls.
Independent wallet orchestration must not export seeds to providers. Encryption
and portable private-record handling should enter native APIs through reviewed ABI
extensions with old consumers retained, rather than implementing new crypto in Python.

The wallet orchestrator owns identities, readiness, accounts and receive/change
issuance, immutable signing authorization and transaction lifecycle. Existing
mercatura.wallet.WalletClient remains the distinct Core-backed adapter. Independent
wallet implementation belongs in mercatura.wallet modules without changing RPC-only
import/native-absence behavior. Watch-only wallets hold public records only; there
is no public-child derivation. Offline signers require authenticated previous-output
context but no provider connection. A wallet label alone does not establish custody,
synchronization, recovery readiness or financial permission.

SQLite storage owns public wallet records, encrypted private records, durable
issuance, ownership, UTXOs, observations, reservations, signed evidence and recovery
checkpoints. Use versioned transactional migrations, indexed keyset pages and
configurable per-operation budgets. Retain permanent identities/evidence; no lifetime
record ceiling or general archival subsystem. Reserve derivation coordinates before
publishing addresses, never wrap uint32, and hold uncertain operations for explicit
reconciliation. The exhaustion sentinel4294967296 is not a derivation index.
Backups/restoration must preserve issuance high-water evidence and never claim that
an old snapshot alone proves no later addresses or submissions existed.

Blockchain providers accept public query/broadcast data only. Reuse SDK3 network,
RPC transport, blockchain data and durable event interfaces. Verify explicit genesis,
network configuration, activation/signet identity and synchronization. Bounded
block scans/checkpoints can discover independently held outputs without a Core
private wallet. Pruned/unavailable history prevents complete accounting; absence
and inability remain distinct. SDK budgets do not promise bounded Core internals.
No new indexing server or consensus client is introduced.

Reuse SDK3 monetary types, transaction decode/metrics and submission journal;
SDK4 ordered raw construction preserves repeated outputs and recipient mappings.
Keep recipient/change/input ordering, serialized bytes, weight, fee size and
verification cost distinct. Independent Standard PQ witness is signature3309 then
public1952, with no scriptSig or appended sighash byte. Authorization hashes require
complete ordered previous-output amounts/scripts and exact Core domains/genesis.
Do not treat provider-supplied witnessUTXO data as independent proof of current
existence. Separate construction, funding, approval, signing, verification and
broadcast. Persist exact signed identity before submission; ambiguous execution
never triggers recreation or reservation release merely through expiration.

## Encryption and recovery decision gate

The frozen recovery specification requires Argon2id/XChaCha20-Poly1305 with
salt32/key32/nonce24/tag16. It leaves resource parameters, envelope and associated
encoding for implementation-stage approval/qualification. Canonical authenticated
identity must bind wallet, network, format and record identity; no unauthenticated
plaintext may escape. Default parameters/envelopes are not yet selected or qualified.

Owner conditionally approves qualifying libsodium1.0.22/77e1ce5 for AEAD and official
Argon2reference20190702/62358ba for full-length-salt Argon2id. Vendor only after source,
security/license, vector, native, failure/cleanup and symbol-conflict qualification.
libsodium public Argon2id salt16 cannot replace required salt32; no truncation,
folding or silent downgrade. The installed1.0.18 is an observation, not approval.
Approved candidates do not imply full dependency or SDK6.6 acceptance.

Core portable pqseed144 and pqkey160 records use exact existing offsets and
HMAC-SHA3-384 consistency checks. They contain plaintext secrets and require explicit
safe-file/export handling; embedded-secret MAC is not independent origin proof.
Master-only restoration does not recover imported child seeds or all wallet state.
Do not report complete recovery before authenticated restoration, discovery and
reconciliation finish. No Core wallet-format modification is permitted.

## SDK7 boundary and MercaWeave considerations

Standard PQ uses independently authorized witness-v2 inputs. MercaWeave can reduce
repeated post-quantum signature overhead, transaction size, fees, block-space use
and congestion pressure when spending inputs genuinely share an authorization group.
Preserve scheme-tagged public records, extensible selection policy inputs and
witness/PSBT validation dispatch. Reject unsupported spending schemes rather than
silently treating v3 inputs as v2. SDK6 may recognize/pay v3 destinations; independent
v3 issuance, manifests, group spending, mixed-input signing and group recovery are
SDK7. No speculative group engine is built here. Group-aware metadata, backups and
recovery readiness remain essential; grouping is not inferred from destination type.
See the [comprehensive MercaWeave specification](../../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [native boundaries](../../native/MERCAWEAVE.md).

## Qualification and release boundaries

Qualify focused changes before source/wheel integration; retain valid SDK5 crypto
and SDK4 capacity evidence. Use shared small owned loopback regtest fixtures with
synthetic funds for actual independent signing, PSBT, reorg and recovery tests.
No existing node/datadir is destructive-test material. Complete full relevant
regression,3840 historical checks,110 frozen hashes and prior snapshots at final
acceptance. Test actual crashes, migrations, concurrent reservations and failure
paths; do not count skipped/timed-out cases as passed. Record every18 acceptance
and push only authoritative main after qualification. Existing buildMEDIUM,
100/101maturity, legacy RPC repeated-output and internal history limitations persist.
No independent audit/certification or unrestricted production-readiness claim.
