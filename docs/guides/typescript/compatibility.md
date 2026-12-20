# Compatibility and troubleshooting

Qualification targets pinned Core1.0.4 commit
`a2e485bfa85c621a9dbace3e6a587544ac3fafdd`, qualified Linux x86-64 Node22.24.0/
24.24.0 and the recorded libmercatura artifacts. The development version remains
1.0.0-dev. No public publication, stable release, unrestricted production or
additional-platform qualification is claimed. Core source, binaries, consensus and
wallet policy remain unchanged.

| Symptom | Correct next action |
| --- | --- |
| Network or Core compatibility error | Verify explicit profile, genesis, signet challenge, activation settings and pinned Core version; do not bypass identity checks |
| Balance is `null`/held | Complete bounded discovery, authoritative ownership/history checks and independent recovery evidence; do not substitute zero |
| Backup destination already exists | Preserve it; use the original operation for reconciliation or a distinct authorized destination for a new backup |
| Submission timed out or process stopped | Reopen original intent/journal and reconcile original bytes; do not recreate the payment |
| Refund/payout cannot reserve | Check readiness, merchant scope, outstanding claims, exact refundable/available amount and established policy |
| Watch-only facade rejects financial service | Attach genuinely watch-only monitoring components; read permission cannot justify a private wallet handle |
| Resource/queue/storage budget exhausted | Reduce bounded work or adjust a validated capacity policy; retain permanent financial records and original operations |
| Webhook rejected | Verify exact body bytes, original event identity, versioned frame, dedicated key, clock/tolerance and immutable endpoint policy |
| Node22 SQLite warning | Its built-in SQLite API is experimental on this qualified baseline; do not silently change provider/version |
| Portable restoration remains held | Authentication is insufficient; establish current issuance, financial, group and replay evidence independently |

Payment URI parsing retains the accepted SDK's fully decoded UTF-8 labels/messages.
Core Qt's pretty display can retain reserved percent escapes; do not interpret that
display difference as a changed amount or destination. Core GUI QR display limits
are separate from URI validity; the SDK QR adapter additionally enforces its
documented byte bound. No QR/image runtime dependency is introduced.

Preserve these inherited maintenance matters:

* **SDK3-BUILD-001:** restricted setuptools conditions apply to affected Python
  packaging; keep explicit package enumeration and pinned isolated builds.
* **Coinbase maturity:** 100 confirmations for candidate-block eligibility versus
  101 for normal Core wallet selection.
* **Repeated destinations:** Core RPC has a restriction; qualified SDK ordered
  construction retains distinct outputs and exact recipient indexes without merging.
* **SDK4-HISTORY-001:** bounded SDK processing does not remove Core's internal
  wallet-history count/skip costs.

Existing native sanitizer restrictions remain recorded. Node24's OpenSSL exit
allocation diagnostic also occurs using its built-in provider; the unchanged
adapter's Node22 sanitizer qualification remains separately recorded. Do not claim
that this establishes unrestricted native/platform safety.

Python, TypeScript and later Go format interoperability requires explicit vectors
and execution evidence. Randomized signatures can differ while cross-verification
proves compatibility. Supported addresses, transactions, PSBT, recovery records,
monetary representations and webhook framing do not establish live concurrent
database interchange. The accepted Python concurrent portable-group export edge
retains its serialized creation/completion restriction; full authenticated backup
preserves ownership. No language-specific qualification substitutes for another's.

MercaWeave is appropriate for eligible shared authorization, with possible size,
fee, storage and congestion benefits determined by actual transaction structure.
Configure group and consolidation policies, preserve custody boundaries and keep
namespace, distribution, retirement, backup and recovery evidence. Standard PQ is
the separate-authorization alternative. No universal savings or guaranteed finality
is promised. Default merchant6/exchange24 confirmation policies are configurable;
ordinary confirmation settlement remains distinct from consensus maturity.
