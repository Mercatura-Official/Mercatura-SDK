# Deployment security

- Keep RPC off public listeners. Use verified certificates, a host name matching its certificate and a trusted CA for remote HTTPS. Keep scoped credentials outside logs and source. Reverify chain identity on each new connection.
- Install from trusted artifacts and check the authenticated manifest, expected native ABI and capability flags. Put libraries in administrator-controlled directories. Use the restricted wheel builder and reviewed exact file inventory.
- Separate monitoring, approval, signing and dispatch. Follow role and fee limits and require immutable approvals and one-time execution claims. Keep previews, webhooks and schedulers free of signing authority.
- Use private persistence, encrypted custody and tested authenticated backups. Exercise actual restore and reconciliation before accepting customer funds. Configure recovery holds for incomplete history and reorgs.
- Keep monetary logic in integer units or exact conversion types. Preserve repeated outputs, signed transaction identity and operation journals. Treat uncertain dispatch as a reconciliation task.

Report vulnerabilities privately under the [security reporting policy](../../SECURITY.md). Use redacted evidence and isolated regtest. The [compatibility guide](compatibility.md) documents the approved deployment scope.

[Developer index](README.md) · [Wallet development](wallets.md) · [Troubleshooting](troubleshooting.md)
