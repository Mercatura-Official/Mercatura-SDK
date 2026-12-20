# Go blockchain and Core transaction interfaces

SDK10.6 provides independent Go protocol containers and explicitly authorized
Core wallet workflows. The development version remains `1.0.0-dev`.

`blockchain.New` borrows a root `rpc.Client`. It exposes chain observations,
headers, decoded/raw blocks, exact difficulty and chainwork, pruning availability,
emission, activation/capacity observations, peer/mempool/mining observations,
checked confirmations and bounded client-side block-hash iteration. Confirmations
record their checked tip and remain non-atomic observations. They promise no finality.
`mining.New` composes the qualified mining, emission and capacity observations.
Catalogue entries still classified unknown remain explicitly unavailable through
public arbitrary execution; the accepted catalogue has not been expanded by guessing.

`blockchain.NewUTXO` preserves missing `gettxout` as UNKNOWN. Amount, script,
coinbase and maturity evidence remain independently optional. Wallet candidates
use a bounded Core request with a maximum-plus-one sentinel, independently
check previous outputs and tip stability, and report completeness. Complete
financial enumeration rejects an incomplete result. Normal Core coinbase selection
continues to require 101 confirmations, separately from 100-confirmation candidate
consensus eligibility. Returned collections are bounded observations, not historical
pagination or available balances. `ObservedTotal` requires known unspent evidence.

`transactions/wire` is usable with `CGO_ENABLED=0`. It owns immutable input,
output, recipient and previous-output values, distinct display/wire identifier
order, canonical CompactSize, bounded parsing and exact serialization. Ordered
recipient slices retain repeated destinations and independent indexes. Core's
constructor rejects repeated destinations; `ConstructOrdered` supplies the approved
local ordered alternative. `VerifyOrderedOutputs` checks original recipient indexes
against funding and signed identity without claiming cryptographic validity.

Wire version fields preserve the accepted unsigned 32-bit bit pattern. The
shared JSON interchange schema's signed version view is distinct. Raw transaction
bytes and PSBT are the qualified portable transaction formats here; a Go struct's
default JSON encoding is not that interchange schema.

Core's diagnostic `weight` is `3*stripped + serialized`; `FeeSize.Virtual` is its rounded
quarter, while Core RPC `vsize` reports full serialized bytes. Mercatura fee policy charges full serialized bytes and
applicable verification cost. `PolicyWeight` records four times serialized bytes;
unknown verification cost stays explicitly unknown. Authoritative acceptance
checks Core's effective `fee_size` and exact fee. These quantities are not synonyms.

`psbt.Container` parses bounded PSBTv0 maps, preserves unknown fields, rejects
noncanonical lengths/duplicate keys, and validates supplied full previous
transactions against witness UTXOs. `PreviousOutputs(true)` requires full previous
transactions. Parsing establishes neither custody nor signing authority. Independent
native Standard PQ/group signing and recovery belong to subsequent SDK10 gates.
Core may construct zero-input drafts; those are marked `DraftOnly` and rejected by
the ordinary wire parser until explicitly funded. No PSBT processing signs by default.

`transactions.NewJournal` owns a private Linux/cgo SQLite database using the
existing qualified SQLite engine. Provision its direct parent with mode 0700;
files require owner-only permissions. Schema 4 retains every accepted schema 3
object and adds immutable completed response artifacts. Historical schemas 0–3
migrate atomically; current missing evidence tables fail closed. Permanent claims,
original submission bytes, result artifacts and recovery holds have no default
lifetime record ceiling and no eviction policy. Optional deployment quotas are
separate from spending authority. This is not a claim of live database interchange
between languages, nor qualification of the later wallet/exchange schema migrations.

`transactions.New` borrows the selected RPC scope and concrete journal. Funding,
signing, PSBT processing and broadcast require explicit `FinancialOptions`, a
permanent operation ID, exact fee limits and current readiness. Metadata-only PSBT
conversion explicitly disables signing. Completed signing artifacts persist before
return, even when cancellation races completion. Journal `Close` rejects new leases
and drains accepted work. `Evidence`/`ResultEvidence` are explicit sensitive-data
exports; ordinary formatting redacts contents. A storage failure retains an unresolved
claim and returns ambiguity with any decoded result, never a false rollback claim.

Broadcast stores original signed bytes and locally established IDs before dispatch.
`Reconcile` observes that same transaction; absence never authorizes replacement.
Ambiguous execution is never automatically replayed. Wallet restoration creates a
separate durable readiness hold until original issuance obligations and a verified
full rescan have been reconciled. Reporting readiness fails closed if the final tip
check fails, changes, or is unavailable.

`wallet.NewCore` composes `transactions.NewCoreWallet`. It supplies Core inventory,
lifecycle, capabilities, balances, permanent address issuance/receipts, bounded
history, lock/unlock, backup/restore and rescan. It stores no independent private key.
An empty creation passphrase explicitly selects Core's unencrypted-wallet behavior.
Use a root controller for `ForWallet`; close its owned child scope explicitly.
Constructors borrow caller-provided root RPC/journal resources and start no workers.
Native independent local custody remains a separate later capability.

MercaWeave receiving addresses use witness version 3 and eligible shared
authorization groups; Standard PQ version 2 remains an alternative. Core-backed
receiving can explicitly request group accounts/purposes. Group membership brings
shared custody, distribution, retirement and recovery responsibilities. Appropriate
grouping can reduce serialized authorization, fees and congestion for qualified
structures; savings are not universal. Independent grouped/mixed transaction and
canonical portable group recovery acceptance remains SDK10.10.

The Go application runtime uses no Python, Node, JavaScript subprocess or hidden
application service. RPC and portable parsing use the Go standard library. Durable
controllers additionally require cgo, the qualified compiler and installed SQLite
headers/runtime. Their Core dependency is the explicitly configured node. Native
`libmercatura` Go integration remains SDK10.7. The supported development platform
is Linux amd64/WSL2 with pinned Go 1.27.5 and the recorded Ubuntu toolchain.

Qualification details and exact input/evidence hashes are in
[SDK10_6_QUALIFICATION.json](SDK10_6_QUALIFICATION.json). All six inherited matters
remain open or restricted in [SDK10_FINDINGS_REGISTER.json](SDK10_FINDINGS_REGISTER.json).
Neither development acceptance nor ordinary confirmation policy establishes stable
release, production eligibility or additional-platform qualification.
