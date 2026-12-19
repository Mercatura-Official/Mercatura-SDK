# MercaWeave groups for independent wallet developers

This guide describes the SDK7 lifecycle/address layer over the qualified SDK6 wallet engine. Complete independent grouped payments, group-aware selection and full group recovery still have later SDK7 acceptance gates. Version1.0.0-dev is restricted development software, not a public stable release or independent security certification. Keep private files in owned0700 directories and load only explicitly trusted native artifacts.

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

## Existing Core custody

For RPC_BACKED roles, pass the qualified SDK3 WalletClient as `core_wallet`. `receive_core(operation, account=0, purpose="receive", label="", authorize=True)` delegates the existing journaled `getnewmercaweaveaddress` path, preserving recovery readiness and ambiguity protection. The local database pins the explicit endpoint/network/wallet binding before delegated execution. No independent seed is sent to Core.

Core controls its own group allocation. This facade does not invent a group-creation/retirement/enumeration RPC or promise that a local retirement flag can control other Core operators. Capability reporting distinguishes supported delegation from independent management; unsupported enumeration fails closed rather than reporting an empty Core wallet. Existing Core wallet APIs and recovery limitations remain authoritative.

## MercaWeave economics and custody choices

Standard PQ normally carries one post-quantum authorization per spending input. MercaWeave allows eligible inputs sharing the actual group authorization key to use one anchor signature and compact per-input references. Wallet labels or arbitrary post-quantum keys cannot establish eligibility; each nonce/key must match its authoritative previous output on the correct network.

The reference authorization witness is5301 bytes for an anchor and39 per additional member, compared with5268 per Standard PQ input. These are witness components, not complete transaction sizes or universal measured savings. A one-input group can be less economical. Eligible high-volume payments, batching and consolidation can reduce total transaction bytes, full-byte network fees, block-space use and congestion; future SDK7 comparison APIs must use final measured transactions. Paying a MercaWeave destination alone does not compress the current transaction's Standard PQ inputs.

Shared authorization increases the possible impact of compromised group authorization material across associated funds. Choose groups according to custody separation and operational risk, not compression alone. Protect master/child material, public monitoring metadata, immutable issuance histories, backups and submission journals. A seed-only record does not restore every imported key, issuance decision or financial operation. Never silently recreate a signed/uncertain payment or release reservations because a worker expired.

Use meaningful typed policies for resource budgets and explicit role choices. Preserve exact integer amounts,24-confirmation ordinary exchange policy separately from100/101 coinbase maturity, and fail-closed incomplete history. Read [comprehensive MercaWeave guidance](../native/MERCAWEAVE.md), the [frozen specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md), [backup/recovery guidance](BACKUP_RECOVERY.md) and the [current SDK7 architecture](../implementation/sdk7/SDK7_ARCHITECTURE.md).
