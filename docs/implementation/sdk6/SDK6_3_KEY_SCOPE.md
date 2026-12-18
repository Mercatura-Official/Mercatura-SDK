# SDK6.3 Standard PQ key scope

KeyManager binds an existing native session to the same durable wallet identity
and full network configuration. Receive/change/account derivation uses SDK5's exact
Core-compatible HKDF and ML-DSA primitives. It never returns expanded private keys.
Derived public records include permanent request/record/coordinate identity; reserve
and increment the next index atomically before deriving or returning public material.
Retrying the same request rederives/verifies the same public key rather than allocating
another index. Pending interrupted derivation is recoverable under the original request.
Counter rollback/deletion, key reassignment and reuse beyond uint32 are rejected;
4294967296 is an exhausted next-index sentinel, never a native derivation argument.

Imported32-byte child seeds require explicit authorization and explicit matching
network. Native opaque-seed keypair generation avoids exporting the protected seed
back into Python. Public record persistence is atomic and idempotent for the same
request/material. Native private import handles have a configurable per-session loaded
cache (default64, configurable1..4096); this is not a database lifetime record ceiling.
Capacity failure precedes public publication. Handles are released on session close.
Required-lock policy propagates to native derivation/import operations.

This stage preserves public metadata, not encrypted private custody. Caller-provided
seed input remains caller-managed; independent encrypted private persistence, password
locking and durable imported-secret reopening require SDK6.5/6.6. No seed-only recovery
claim covers imported keys. Address distribution and financial readiness remain separate
and must not infer private recovery completeness from public key history. Raw child-seed
import is not a parser for untrusted Core portable files; authenticated .pqkey/.pqseed
handling and file-safe recovery are SDK6.15. No private data is passed to a provider.

SQLite schema2 migrates exact schema1 atomically, adds permanent Standard PQ key records
and monotonic account/branch counters, and uses explicit AUTOINCREMENT sequence for
indexed bounded pages. VACUUM does not change published identifiers. Pending rows remain
visible; enumeration is not a statement of complete wallet reconciliation. Whole external
filesystem rollback is not detectable from a copied database alone; supported restoration
must reconcile issuance/history before resuming operations, as required by SDK6.15.

For wallet developers, Standard PQ keys authorize individual v2 inputs. Eligible
MercaWeave groups can reduce repeated PQ signature overhead, transaction bytes, fees,
block-space use and congestion pressure in group-aware batching/consolidation. A v3
recipient does not group unrelated inputs. The explicit STANDARD_PQ record scheme and
separate key/selection/witness boundaries preserve SDK7 extension points; independent
group issuance/spending/backup/recovery is not implemented here. Retain seed, derivation,
issuance and applicable group recovery evidence before distributing addresses. See the
[comprehensive MercaWeave specification](../../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
