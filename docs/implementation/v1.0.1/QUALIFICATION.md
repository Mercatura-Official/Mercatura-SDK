# SDK 1.0.1 local release qualification

The Core production reference is v1.0.5, commit `d5fdf07a8d4e984533f267ae2212fe5a034e7919`. The final binary identities are recorded in [CORE_REFERENCE.json](CORE_REFERENCE.json). Historical frozen specifications continue to identify the original 1.0.4 protocol and ABI scopes.

The local qualification and artifact inventory will be recorded here after the final checks. No remote publication is authorized. Release notes and tags belong to the founder.

## Supported transaction and history boundaries

Use ordered transaction construction followed by funding, PSBT conversion and processing for repeated destinations. Generic SDK constructors keep their Core 1.0.4 compatibility guard and reject duplicate destinations. Never combine payments or infer payment identity from an address alone. Core 1.0.5 itself also accepts ordered repeated outputs through its raw, PSBT and wallet send RPCs.

Core-backed coinbase selection uses the connected node's observed eligibility (100 confirmations in 1.0.5); independent custody and exchange settlement retain the conservative 101-confirmation guard.

`getprivatebroadcastinfo` is inspection of a local queue, not mempool acceptance or confirmation. Follow opaque page cursors to completion. Restart on Core error -8 when the snapshot expires; error -38 means the inspection budget or reservation was exceeded. Error -37 is a submission admission rejection, never an instruction for automatic financial retry. SDK parsers reject malformed fields, empty or oversized continuation cursors and nonterminal pages without progress; financial workflows preserve ambiguous outcomes for reconciliation.

`listtransactions` response construction is bounded by the requested page. Deep offsets still scan preceding history and `listsinceblock` still has its existing traversal. The SDK does not invent a streaming history RPC. Missing/pruned evidence, unfinished accounting and incomplete histories retain financial holds.

Python source distributions, Windows custody/Python/TypeScript, simultaneous cross-language writers to a live SQLite store and unqualified platform runtimes remain outside this release's qualified scope. Historical vectors retain their original artifacts and hashes. External Node 24/OpenSSL process-exit allocation and SQLite WAL observations remain recorded in the inherited qualification.
