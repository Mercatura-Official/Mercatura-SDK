# Troubleshooting

| Symptom | Check |
| --- | --- |
| Import or module resolution fails | Install the reviewed wheel or npm tarball into the active application environment. Put Node examples inside that application directory. Use a local module replacement pointing to the nested `sdk/go` module for an unpublished Go build. |
| Native library unavailable or wrong capability | Verify the absolute path, digest, architecture, runtime libraries, ABI 65536 and required mask. Check that optional functionality exists on this [platform](compatibility.md). |
| RPC authentication or TLS validation fails | Verify host name, trust root, port and the scoped credential provider. Check ownership and permissions for a Linux cookie. Windows Go RPC uses static or application credentials. |
| Chain, signet challenge or Core version mismatch | Use the authoritative network identity, genesis, signet challenge and pinned Core version. Recheck activation settings after changing the node. |
| Wallet or financial readiness stays held | Check locked custody, rescan progress, account reconciliation, historical-data availability, pending submissions and original recoverable evidence. Numeric balances alone cannot establish readiness. |
| Timeout after possible submission | Retain the original operation, claim and signed bytes. Reconcile that transaction's authoritative evidence before another financial action. |
| Restore rejects a portable group or attestation | Verify wallet identity, network, record authentication and the original named grammar. Use serialized Python completion and a full authenticated backup where complete recovery is required. |

Before Core or SDK upgrades, export and authenticate backups, rehearse restoration on isolated data, review compatibility and dependency changes, and qualify the new pair. Preserve original records, run supported schema migrations under the documented filesystem constraints, and recheck readiness before re-enabling financial actions.

[Developer index](README.md) · [Installation](installation.md) · [Engineering records](maintainers.md)
