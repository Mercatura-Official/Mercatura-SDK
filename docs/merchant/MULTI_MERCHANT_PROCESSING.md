# Payment processor and multi-merchant integration

`MerchantProcessor` provides deployment profiles and immutable `MerchantScope`
objects over the existing `MerchantStore`. It is reusable SDK infrastructure, not
a hosted processor, marketplace, regulatory platform or HTTP authorization server.
Configure profiles only from trusted administration after authenticating the
merchant and its actual ownership/custody arrangement.

`ProcessorPolicy` supports four explicit modes:

- `SINGLE_MERCHANT`: one permanent merchant per named deployment; financial roles
  additionally require an established spending policy reference.
- `NONCUSTODIAL_PROCESSOR`: public monitoring and separately authorized receiving
  integration; financial roles are unavailable to the processor profile.
- `AUTHORIZED_CUSTODIAL_PROCESSOR`: explicit per-merchant custody authorization
  and spending policy references are mandatory. These references do not themselves
  authorize any transaction.
- `WATCH_ONLY_GATEWAY`: monitoring only, with no issuance or financial wallet role.

`configure(merchant, policy, authorize=True)` establishes a profile. An existing
deployment identity recovers matching terms and rejects silent mode/policy changes.
Single-merchant admission is transactional across connections. No lifetime list of
allowed merchant IDs is materialized; configuration lookup uses an indexed key.
Merchant identities, profiles and history remain after retirement. Retirement
blocks new active authority while preserving original read-only records.

Use `assign_wallet(merchant, wallet, roles, authorize=True)` to select a subset of
the wallet binding's permanent maximum capabilities. Roles cannot acquire custody,
cross a merchant boundary, upgrade a monitoring binding, or promote a noncustodial
or watch profile into spending. Role assignments are explicit and immutable.
Keep monitoring, issuance and financial workers separate; application access
grants narrow these maximum roles further. Per-operation financial approvals,
signing authority, readiness, fees and original submission evidence remain in the
existing qualified wallet/financial controllers.

`scope(merchant)` recovers an actual configured scope rather than accepting an
unverified caller-supplied policy. `invoices()` and `payments()` return existing
merchant-scoped readers. `monitor(source)` and `settlement(source)` validate the
wallet role and existing native/Core provider contract. `events(event_store)`
requires the exact instance, genesis and merchant notification identity. Independent
merchant consumers can reuse the same external consumer label without sharing
acknowledgement state. Invoice/order identities, amounts, refunds, settlement and
reconciliation state remain separate between merchants.

Noncustodial and watch monitoring requires an actual public source: SDK6
`WATCH_ONLY` storage with no encrypted vault, or an existing qualified Core watch
wallet with private keys disabled. A private database does not become a watch
source because an integration labels it that way. A watch profile has no signing
or submission interface. Monitoring existing invoices and their authoritative
receiving assignments is distinct from authorizing new address issuance; do not
manufacture invoice rows or infer address ownership from address recognition.
Receiving/issuance integration belongs to an independently authorized owner worker
or an applicable qualified public issuance workflow. Actual Standard PQ/MercaWeave key-free gateway execution and daemon/public-ledger restart are qualified in SDK8.13; the final integrated audit reuses that recorded evidence.

The existing Core registry also enforces unique endpoint/wallet ownership. Giving
the same physical Core wallet another alias or anchor cannot create an independent
merchant custody pool. Do not create pooled merchant spending by bypassing that
guard. Custodial processing requires explicit isolated wallet bindings and policy;
noncustodial processing must keep private custody material with the merchant.
Do not sum a watch projection and its owner wallet as two sets of assets.

Metadata history has no default lifetime wallet/consumer quota. Existing
`StoragePolicy.maximum_wallets_per_instance` and
`maximum_consumers_per_instance` accept `None` for unrestricted metadata history,
or explicit positive operator provisioning budgets. Legacy `wallets()` calls fail
above `maximum_materialized` rather than truncate or allocate unbounded memory;
use existing keyset `page('wallet_bindings', ...)` and
`page('accounting_consumers', ...)` for bounded export. Point lookups remain bounded.
The prior active cold-custody default limit remains 1,000; an explicit wallet
provisioning budget retains its existing active-custody effect. Pending-event,
batch, disk, transport and financial safety budgets remain intact. Retain records
and qualification evidence durably rather than deleting ownership to free capacity.

MercaWeave can reduce signature bytes, fees, storage and network congestion when
actual eligible inputs share authorization. Configure receiving/group policies
per merchant; never group unauthorized custody or merchant inputs. Separate
custodial responsibilities, issued-address ownership, native backups, public
monitoring trust and recovery duties remain explicit. Savings depend on transaction
structure and eligibility, not the processor label. Standard PQ is an alternative.
Independent SDK7 public monitoring and group workflows must retain their qualified
ownership/authentication requirements; a watch scope cannot obtain spending rights.

Merchant settlement defaults to six configurable confirmations; exchange defaults
remain 24. Observation, consensus maturity, wallet eligibility and settlement are
separate, and ordinary confirmations do not guarantee finality. Webhooks and local
callbacks never authorize a financial operation. Production, platform, release
and inherited maintenance restrictions remain in force.
