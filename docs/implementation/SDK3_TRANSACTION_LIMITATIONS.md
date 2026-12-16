# Core-backed transaction construction limits

Pinned Core: 1.0.4, `a2e485bfa85c621a9dbace3e6a587544ac3fafdd`.

`src/rpc/rawtransaction_util.cpp`, `NormalizeOutputs`, `ParseOutputs`, `AddOutputs`
and `ConstructTransaction` preserve the supplied array order but reject repeated
decoded destinations with RPC -8. Changing address case does not bypass the
destination check. This affects `createrawtransaction`, `createpsbt` and
`walletcreatefundedpsbt`; wallet send/sendmany/sendall use the same check.

Investigated alternative: `joinpsbts` (`src/rpc/rawtransaction.cpp`) appends each
source's individual outputs, then explicitly shuffles input and output indices.
It invalidates transaction-bound authorization and rebuilds MercaWeave references.
It therefore cannot meet SDK3's caller-specified output ordering contract.
`combinepsbt`/`combinerawtransaction` merge authorization for an existing identical
transaction, rather than construct an ordered output list. `converttopsbt` and
`fundrawtransaction` accept existing serialized transactions; they do not provide
an RPC constructor for repeated destinations. Independent serialization and the
standalone transaction utility are outside the qualified SDK3 RPC construction
boundary. No qualified alternate RPC construction path has been established.

The SDK rejects repeated destinations before submission, never merges amounts,
never splits or resubmits a payment automatically, and keeps distinct destination
batch outputs in order with their exact amounts. Only the repeated-destination
construction path is unavailable. Externally constructed bytes remain subject to
the ordinary decode, accounting, signing, policy and broadcast gates.

SDK4 withdrawal batching must preserve each withdrawal's identity, amount and
output mapping. It cannot promise arbitrary repeated-destination batches using
this SDK3 constructor. Any deliberate scheduling into separate transactions needs
explicit accounting and financial authorization in SDK4; it must never silently
coalesce withdrawals or recreate an ambiguous transaction. Another construction
path requires separate implementation and compatibility qualification. Core must
remain unchanged during SDK3.
