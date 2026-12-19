# MercaWeave groups for independent wallet developers

This guide describes the SDK7 group lifecycle, monitoring, selection, funding and grouped signing layers over the qualified SDK6 wallet engine. Offline workflows and full group recovery still have later SDK7 acceptance gates. Version1.0.0-dev is restricted development software, not a public stable release or independent security certification. Keep private files in owned0700 directories and load only explicitly trusted native artifacts.

## Create and inspect a private or offline group

Use an unlocked EncryptedWallet and the existing WalletDatabase. Its identity binds the network/genesis and wallet role. The optional trusted native library must provide the reviewed SDK7 capability512 addition; existing Standard PQ/RPC functionality remains available with its older qualified native baseline.

```python
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.groups import GroupManager, WalletGroup

def prepare_group(wallet: EncryptedWallet) -> WalletGroup:
    groups = GroupManager(wallet.database, wallet=wallet)
    return groups.create("receiving-group-0", account=0, purpose=0,
                         label="receiving", authorize=True)
```

Purpose0 is receiving,1 change and2 mining. Group indexes are uint32; exhaustion fails instead of wrapping. Creation derives the exact Core-compatible key/nonces using opaque native handles and persists all64 deterministic positions before readiness. There is no public-child derivation. Preallocation does not assign an address to an exchange customer or make it safe to bypass an allocation controller.

Reuse the same operation identifier after an interrupted local creation to retrieve its original group. Different immutable account/purpose details are rejected. A locked or cross-wallet controller cannot create groups. Offline-signer wallets can prepare custody without a node; that says nothing about current spendability.

## Allocate a permanent address from an explicit group

```python
from mercatura.wallet.group_addresses import GroupAddressManager

def receiving_address(groups: GroupManager, group: WalletGroup) -> str:
    issued = GroupAddressManager(groups).allocate("receiving-address-0", group,
                                                authorize=True)
    return issued.address
```

The allocation records an immutable operation-to-address association before returning. Retry the same operation/group to retrieve that address after interruption; a different group is rejected. Concurrent operations cannot receive the same position. Exhausted/retired groups do not silently create or choose another group. Private allocation verifies native group key, nonce and commitment; inconsistent ownership creates a reconciliation hold instead of returning an unsafe address.

`GroupAddressManager.page(group, after=-1, limit=None)` lists known positions in bounded order. A returned GroupAddress includes wallet/genesis/group binding, position, public nonce, permanent WalletAddress record and optional `distribution_operation`. An undistributed preallocated record is not a customer allocation. Exchanges must additionally persist permanent customer ownership through their accounting/address-allocation contracts before returning it to a customer. Watch-only imports remain held until the mandatory recovery gates establish readiness; they never derive private child material. Functional offline address generation is not proof of network activation or spendability.

`GroupManager.page(after=0, limit=None, account=None, purpose=None, active_only=False)` uses bounded indexed pages; provide account and purpose together for a scoped query. `inspect(group)` returns current metadata for the same immutable wallet-bound group. `label(operation, group, label, authorize=True)` and `retire(operation, group, authorize=True)` are durable, idempotent local actions. Retirement stops new distribution; it never destroys custody, historical addresses, reservations or recovery evidence. Existing funds remain owned and require the normal future signing/financial gates.

## Public monitoring and explicit trust

`public_records(authorize=True)` produces the exact Core public record container, including its seed-keyed MAC, within the Core4096-record export limit. It contains privacy-sensitive public keys/nonces and issuance metadata, not a private seed. A valid MAC by itself is not proof of deterministic ownership or freshness. Full encrypted backups remain necessary for complete wallet state and histories beyond the portable format.

`monitoring_certificate(records, authorize=True)` signs Core's exact serialized records with the native monitoring context and an explicitly persisted Standard PQ signer locator. It returns the certificate and `(account, branch, index)` locator. Preserve that locator's recovery highwater. Core verifies against an independently known native PQ key commitment; it does not trust an arbitrary signer included by the certificate.

A watch-only GroupManager needs a trusted NativeLibrary for verification. Enroll the signer commitment through an independent authenticated channel before `trust_monitoring_signer(operation, commitment, evidence_sha256=..., authorize=True)`. Do not calculate the trust decision solely from the incoming certificate. Explicit rotation additionally requires the exact `replace_current` commitment and new independently verified evidence; no silent rotation occurs.

`import_records(operation, data, certificate=..., authorize=True)` or `restore_groups(...)` verifies the current trusted monitoring signer, exact network/canonical records and native commitments before retaining metadata. Private wallets instead verify the MAC and regenerate every supplied key/nonce from native custody. Shorter/conflicting authoritative histories are rejected. Imports retain permanent identities and an explicit reconciliation hold; they do not grant a watch-only wallet private authority.

**Group recovery is not complete at this subphase.** The existing Standard-only WalletRecovery returns capability-unavailable for group-containing recovery/offline-readiness completion until SDK7.15 implements and qualifies group-specific issuance freshness, cryptographic custody, financial reconciliation and bounded historical replay. Do not bypass this hold, invent external evidence or assume successful file authentication proves completeness.

GroupPolicy defaults to at most64 distinct groups and4096 records per import operation; operators can explicitly configure supported limits up to the Core4096-record envelope. These budgets do not limit lifetime SQLite records. Native64-position allocation, consensus1024 members/group, portable4096 records and transaction bytes/weight/cost are different measures.

## Discover funds and read bounded group balances

Use `GroupMonitor(groups, provider)` with the existing public-only blockchain provider.
`step()` uses the shared bounded chain/mempool scanner, including reorganization
holds, repeated payments and durable restart. No seed or group secret goes to the
provider. Its configured Core node remains trusted for chain data; this SDK does
not independently validate consensus or bound Core's internal RPC work.

`balances(group)` advances a durable exact report for that group;
`balances(group, address=issued)` scopes it to one member, and `balances()` reports
all MercaWeave funds, excluding unrelated Standard PQ addresses.
`wallet_balances()` includes both systems. `GroupBalancePolicy(records_per_step=128)`
bounds output processing and member transitions per call and must fit the wallet's
mutation budget. Continue while state is `SCANNING`; a ledger change returns
`STALE_RESTART_REQUIRED`, requiring explicit `restart=True` and another bounded
pass. A continuously changing wallet can require repeated snapshots; completion
and latency are not guaranteed under arbitrary update rates.

Reports distinguish confirmed, unconfirmed, immature, unknown, conflicted and
reserved funds. `available` is absent until the report is complete, unchanged and
global chain, accounting and recovery holds are cleared. Normal coinbase selection
still requires101 confirmations;100 candidate-block consensus maturity is separate.
An old complete report cannot bypass an ambiguous submission or recovery hold.
Historical ownership and financial evidence remain retained. A report is neither
signing authorization nor an external customer-ledger credit instruction.

This per-group view lets wallet developers compare eligible holdings before later
selection and consolidation. Balance membership alone does not prove that inputs
can share authorization; exact key/nonce/previous-output eligibility is still
required. Preserve independent custody/recovery boundaries rather than combining
groups solely for theoretical fee savings. See the economics discussion below and
the [comprehensive MercaWeave guide](../native/MERCAWEAVE.md).

## Plan eligible inputs without authorizing spending

`GroupCoinSelector(groups, provider, policy=GroupSelectionPolicy(...))` extends the
shared wallet selection/reservation controller. `plan(target, fee_rate=...,
base_size=..., maximum_fee=..., explicit_inputs=None)` returns a public immutable
estimate. Supply exact integer `Amount`/`FeeRate` values and a conservative unsigned
base size including intended output/change framing; the later funding/signing
stages must verify the actual transaction and final fees.

Policies are `automatic`, `prefer_mercaweave`, `lowest_estimated_fee`,
`standard_only`, `selected_groups`, `manual` and `consolidation`. Selected-group
policy requires explicit permanent group UUIDs and never falls back to other
groups or Standard PQ. Manual inputs retain caller order and every requested
input; unaffordable/unsupported requests are rejected rather than shortened.
Consolidation planning alone does not move funds or change customer accounting.

Default budgets are4096 examined candidates,128 inputs,128 records/page,16 strategy
trials and one confirmation for ordinary outputs. Coinbase selection still requires
at least101 confirmations. Input, transaction byte, weight, verification-cost and
storage mutation limits remain independent. `candidate_limit_reached` discloses
bounded search; inability to find funds within a truncated candidate set is a
resource failure, not proof that the entire wallet lacks funds.

Automatic and lowest-fee policies compare deterministic bounded candidate orders,
including Standard-only and eligible group strategies. They do not solve global
coin-selection optimization. Reducing strategy/candidate budgets can increase fees
or prevent finding an otherwise affordable plan. MercaWeave preference remains
subject to exact eligibility and economic checks; a group of individually small
outputs may jointly pay one authorization overhead. Retired groups can still spend
owned funds. A destination label never establishes shared authorization eligibility.

Planning verifies each group's native public-key/nonce commitment against its stored
owned script. `reserve(operation, plan, wallet=wallet, intent=..., authorize=True)`
additionally checks private derivation, live unspent evidence, captured chain/revision,
financial readiness and exact immutable metadata, then uses the existing one-time
claim and atomic reservation architecture. A reservation grants no signing or
broadcast authority. Watch-only planning never acquires private authority. Never
release uncertain reservations or recreate signed operations after a timeout.

For wallet/exchange integrators this makes eligible grouped spending an explicit
economic choice while preserving separate custody and recovery responsibilities.
Read [comprehensive MercaWeave guidance](../native/MERCAWEAVE.md) before selecting
group boundaries or consolidating funds. Grouped signing and supported mixed/Standard-only paths now have actual isolated Core
confirmation evidence; offline/recovery and integrated release gates remain separate.

## Construct an ordered public transaction

`mercatura.transactions.mercaweave.construct_grouped(native, network, inputs,
recipients, spent_outputs=..., members=..., candidate_height=...)` uses the same
ordered container and resource policy as Standard PQ. `GroupMember` binds an exact
input index to a public authorization key and nonce. Previous outputs must be in
input order with exact outpoints, amounts and supported native scripts; obtain
trusted evidence rather than accepting an untrusted caller's spending claims.

The constructor verifies commitments, assigns each actual public key its earliest
input as anchor and produces a canonical manifest. Distinct keys remain distinct
groups. It preserves every repeated destination/amount, input sequence and recipient
index, including explicitly positioned change. It checks total values and separate
byte, weight, verification-cost and input/output budgets. The configured network
must have MercaWeave active at the explicit candidate height. A regtest activation
override is an isolated test profile, never a change to public-network constants.

The result reports estimated final signed resources; its unsigned bytes and group
manifest carry no authorization. A successful public layout check cannot establish
private custody, valid signatures, current spendability, Core policy acceptance or
confirmation. Mixed Standard PQ/MercaWeave inputs and multiple distinct groups are supported and
qualified against actual Core, including their separate signature verification. Compare eligible group
strategies for actual holdings rather than assuming that a MercaWeave recipient
compresses Standard PQ input authorization. Preserve group recovery and custody
boundaries described in the [MercaWeave guide](../native/MERCAWEAVE.md).

## Fund, compare fees and verify exact accounting

`GroupFeePlanner(groups).issue_change(operation, change_group, authorize=True)`
requires an explicit purpose1 group and durably allocates its owned change address.
`preview(selection, recipients, spent_outputs=..., change=issued, limits=...)`
uses the shared dust/change/fee safety engine. It reads authoritative wallet address
and distribution records, verifies the native commitment and rejects substituted
change. A copied or manually edited address object cannot establish ownership.
The pure `fund_grouped(...)` primitive also accepts supported Standard PQ change
under the caller's separately established ownership contract.

`compare_group_costs(preview.prepared, selection.rate)` reports separate complete
transaction bytes, full-byte fee-accounting size, conventional weight, verification
cost, authorization bytes, group count, signature count and required network fee.
Savings percentages are exact rational `Fraction` values; all monetary amounts stay
integer base units. Its Standard PQ quote is a same-container counterfactual, not
a valid alternate spend of the same MercaWeave UTXOs. A one-input group can cost
33 more authorization bytes; eligible additional members can reduce size and fees.
Savings depend on actual input grouping, output framing, policy and fee rounding.

An optional `observed_raw` verifies the observed container's exact body, key/nonce/
reference layout and measured dimensions. Its evidence explicitly says
`MEASURED_CONTAINER_NOT_AUTHORIZATION`: synthetic or malformed signatures are not
made valid by a correct size. `verify_grouped_fees(preview, raw)` separately verifies
the exact encoded network fee, authorized recipients and limits, including the
final signed-size framing. Cryptographic verification and live Core policy checks
remain independent gates before authorized broadcast.

`required_fee` is the quote at the approved rate; `encoded_fee` is the transaction's
actual input/output difference. They may differ only through explicitly authorized
remainder handling. Below-dust surplus is rejected by default; setting
`allow_fee_remainder=True` permits the bounded excess fee. Neither function silently
deducts a fee from a recipient or overrides the approved absolute/rate/resource caps.
Group addresses do not compress the current spending authorization when all inputs
are Standard PQ. See the [MercaWeave economics and recovery guide](../native/MERCAWEAVE.md).

## Authorize and sign with independent group custody

`GroupWalletSigner(groups, provider)` extends the existing wallet signing lifecycle.
`approve(operation, preview, authorize=True)` retains immutable transaction intent
and exact input/change/fee evidence before obtaining the one-time claim and durable
reservations. `sign(operation, claim=ticket.claim, authorize=True)` independently
reconstructs that request, verifies trusted public previous-output evidence and
uses opaque native group keys. Every signature must succeed and verify locally
before signed bytes become durable transaction evidence.

At this checkpoint the controller supports MercaWeave spending inputs and Standard
PQ or MercaWeave recipients, including repeated outputs and owned change. Mixed
spending inputs and multiple groups are qualified through SDK7.11; a Standard-only
GroupSelectionPlan safely uses the preserved Standard PQ engine. The exact
transaction/body/manifest/final digests and signatures match unmodified Core;
isolated activated regtest accepted and confirmed an actual two-input, one-group
transaction with two separate750-unit outputs and a6-unit fee. This is a specific
measured fixture, not a universal fee or throughput guarantee.

`evidence(operation, claim=...)` retrieves the original signed artifact while locked.
Unknown previous outputs stop before signing starts. Native failure after signing
begins retains an explicit financial hold; expired callers cannot obtain another
claim or silently cancel/recreate the payment. Concurrent workers cannot sign the
same claim twice. Custody revocation during signing quarantines durable evidence.
Treat local signature validity, Core policy acceptance, submission and confirmation
as distinct facts. Generic RPC financial mutations remain guarded; the independent
submission/reconciliation integration has its own SDK7.13 qualification gate.

Choose actual eligible groups according to custody risk and recovery boundaries.
Shared-key compromise can affect associated funds; keep master/child material in
qualified native handles, retain all issuance/financial evidence and never trade
recovery readiness for compression. Paying a grouped destination alone does not
reduce Standard PQ input signatures. Read the [comprehensive MercaWeave guide](../native/MERCAWEAVE.md)
and the outstanding recovery limitations above before integrating signing.

## Existing Core custody

For RPC_BACKED roles, pass the qualified SDK3 WalletClient as `core_wallet`. `receive_core(operation, account=0, purpose="receive", label="", authorize=True)` delegates the existing journaled `getnewmercaweaveaddress` path, preserving recovery readiness and ambiguity protection. The local database pins the explicit endpoint/network/wallet binding before delegated execution. No independent seed is sent to Core.

Core controls its own group allocation. This facade does not invent a group-creation/retirement/enumeration RPC or promise that a local retirement flag can control other Core operators. Capability reporting distinguishes supported delegation from independent management; unsupported enumeration fails closed rather than reporting an empty Core wallet. Existing Core wallet APIs and recovery limitations remain authoritative.

## MercaWeave economics and custody choices

Standard PQ normally carries one post-quantum authorization per spending input. MercaWeave allows eligible inputs sharing the actual group authorization key to use one anchor signature and compact per-input references. Wallet labels or arbitrary post-quantum keys cannot establish eligibility; each nonce/key must match its authoritative previous output on the correct network.

The reference authorization witness is5301 bytes for an anchor and39 per additional member, compared with5268 per Standard PQ input. These are witness components, not complete transaction sizes or universal measured savings. A one-input group can be less economical. Eligible high-volume payments, batching and consolidation can reduce total transaction bytes, full-byte network fees, block-space use and congestion; future SDK7 comparison APIs must use final measured transactions. Paying a MercaWeave destination alone does not compress the current transaction's Standard PQ inputs.

Shared authorization increases the possible impact of compromised group authorization material across associated funds. Choose groups according to custody separation and operational risk, not compression alone. Protect master/child material, public monitoring metadata, immutable issuance histories, backups and submission journals. A seed-only record does not restore every imported key, issuance decision or financial operation. Never silently recreate a signed/uncertain payment or release reservations because a worker expired.

Use meaningful typed policies for resource budgets and explicit role choices. Preserve exact integer amounts,24-confirmation ordinary exchange policy separately from100/101 coinbase maturity, and fail-closed incomplete history. Read [comprehensive MercaWeave guidance](../native/MERCAWEAVE.md), the [frozen specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md), [backup/recovery guidance](BACKUP_RECOVERY.md) and the [current SDK7 architecture](../implementation/sdk7/SDK7_ARCHITECTURE.md).

## Supported interoperability

SDK7.11 qualified actual Core-confirmed separate-group, mixed-input and Standard-only
payments on the existing isolated fixture. The measured two-input transactions cost
11 base units each:10825 bytes for two independent groups,10792 for one Standard PQ
and one MercaWeave input, and10716 for two Standard PQ inputs. These particular
workloads demonstrate that unrelated groups and a single grouped input do not
necessarily save fees. Compression requires actual eligible shared authorization.
All recipient amounts, repeated outputs, change, fees and the unified wallet balance
were preserved; no new private custody material was passed to Core.

The grouped verifier checks every Standard PQ signature with its exact input-index
and complete previous-output context. It accepts no caller-provided bypass callback.
The Core parity oracle uses Core's actual Standard witness/digest functions and
ML-DSA verification as the non-v3 verifier, rather than treating an existing grouped
signature as authority over Standard inputs. Partial signing failures publish no
partial financial transaction and retain the original one-time claim.

A Standard-only selection through GroupCoinSelector/GroupWalletSigner retains the
same durable operation/approval identity and dispatches to the existing Standard
engine. It never substitutes another operation or silently changes input policy.
Public resource quotes report zero authorization groups for this path. Ordinary
wallet developers may continue using the existing Standard-specific interfaces.
Read [MercaWeave guidance](../native/MERCAWEAVE.md) when choosing group boundaries,
Standard-only policy or mixed inputs; offline/PSBT and complete recovery remain their
separate mandatory SDK7 gates.

## PSBT and offline signing

The SDK7.12 checkpoint adds `prepare_group_psbt`, `GroupPSBT` and
`GroupWalletPSBT(groups, candidate_height=...)` over the shared PSBTv0 parser and
offline operation tables. The Core namespace is `MercaWeave`: subtype1 nonce32,
2 backward anchor reference4,3 public key1952 and4 signature3309. Group metadata
does not activate a network feature. Complete previous transactions and matching
witness-UTXO records remain required; partial signatures, references, namespaces,
final witnesses, merges and resource budgets are validated explicitly.

Public preparation needs no private custody or running node. The offline controller
uses `approve`, `export`, `sign`, `accept`, `result` and `cancel_unsigned` with the
same durable reservation and one-time lifecycle as Standard PQ. An exported or
started operation cannot be silently re-signed or cancelled. A real process-exit
test preserves the original exported artifact and hold after restart. This is
functional software/file-handoff evidence, not physical airgap certification.

Core conversion, public wallet enrichment with signing disabled, SDK native signing
and Core finalization produced identical bytes and a confirmed synthetic spend.
Watch-only import, independently attested group recovery and an actual offline-signer
file handoff are qualified separately. Imported watch-only groups cannot bypass
recovery holds or acquire private authority. Use GroupWalletRecovery as described
in [group recovery](BACKUP_RECOVERY.md); authentication alone is insufficient.
Keep private group material in the offline custody process; pass only public
metadata and signed artifacts to online services. Shared authorization can reduce
eligible input costs but increases the importance of group custody and backup
completeness. Read the [MercaWeave guide](../native/MERCAWEAVE.md).
These tests do not establish physical airgap certification or unrestricted
production readiness.
