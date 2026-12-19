# SDK9.6 Core-backed transaction compatibility

The pinned Core RPC `walletprocesspsbt` can return `complete=false` when called
with finalization disabled even after adding valid native PQ authorization.
`TransactionClient.psbtProcess` preserves that value. Integrators must retain
the returned PSBT and call `psbtFinalize` separately; only its independently
validated result establishes a complete serialized transaction. Signing,
finalization, policy testing, broadcast and confirmation remain separate.

Core RPC `weight` and `FeeSize.weight` retain conventional diagnostic weight:
`3 × stripped bytes + serialized bytes`. Mercatura RPC `vsize` is the complete
serialized byte count. Full-byte fee policy weight is `4 × serialized bytes`,
with the applicable verification-cost adjustment determining effective fee size.
The frozen blockchain policy vectors and monetary specification describe these
different contexts. Never substitute conventional virtual size for the approved
full-byte fee accounting. Existing SDK7 transaction evidence uses the same
distinction. Core source and frozen specifications remain unchanged.

The live qualification preserves one failed harness assumption about PSBT
completion. Its returned PSBT was not retained before the assertion failed.
That artifact is not claimed recovered. The original raw-signed authorization
was already durable and supplied the original financial transaction unchanged.
A separate Node22 ESM offline PSBT fixture on a different confirmed owned input
provides the indispensable signing, finalization and policy evidence. It is
never broadcast, and its input remains retained with the offline authorization.
Other runtime/format financial cases retain their actual PSBT results before
checking subsequent stages. No original financial operation is replayed.

SQLite journals use the SQLite3.54.1 provider bundled with the pinned Node
runtimes. Node22 marks its API experimental. Qualification covers owned private
local files, exact integer binding, permanent evidence, safe migrations, bounded
queries, concurrent claims and restart recovery. Direct live database interchange
and unrestricted production or additional-platform qualification are excluded.
Core observed wallet balances include retained offline authorization inputs;
they must not be presented as universally available spending balances.

MercaWeave is appropriate for eligible shared authorization within an approved
custody boundary. Grouped inputs can reduce transaction size, fees, storage and
congestion; savings depend on actual eligibility and structure. A MercaWeave
recipient does not compress existing Standard PQ input signatures. Preserve
group distribution, retirement, backup and recovery evidence, configure group,
fee and selection policies explicitly, and retain Standard PQ for independent
authorization. Independent grouped signing remains subject to SDK9.10 gates.
