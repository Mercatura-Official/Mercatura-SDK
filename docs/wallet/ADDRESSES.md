# Independent Standard PQ addresses

SDK6 address management uses an explicitly unlocked encrypted wallet, native
Standard PQ derivation and the qualified witness-v2 Bech32m encoder. It does not
send private keys to Core. Use the Linux x86-64 native profile and Python3.10+;
Core1.0.4 can validate public addresses, but issuance itself requires no node.
See [encrypted custody](ENCRYPTED_CUSTODY.md) for safe creation/unlocking and limits.

```python
from mercatura.wallet.addresses import AddressManager

# wallet is your explicitly unlocked EncryptedWallet, bound to a verified network.
addresses = AddressManager(wallet.database, wallet=wallet)
receiving = addresses.allocate('receive-0001', account=0, branch=0)
change = addresses.allocate('change-0001', account=0, branch=1)
assert addresses.allocate('receive-0001') == receiving
assert addresses.lookup(receiving.script) == receiving
```

An operation ID is1..128 ASCII letters, digits, underscore, dot, colon or hyphen.
Account/index coordinates are uint32 and branches are0/1. Key coordinates are
reserved durably before native derivation. The address association is committed
before it is returned. A crash or storage failure never makes that coordinate
available to another operation. Reusing an operation with different account or
branch fails. Imported child keys use `allocate_imported(operation, key_record)`
after the encrypted import has been persisted; a RAM-only key is insufficient.

Address records carry stable sequence/UUID, operation, key association, canonical
address, script and origin. They cannot be deleted, reassigned or updated through
the storage API. Reissuing the same address under a new operation is rejected.
Mainnet, testnet, signet and regtest have explicit full network identities; sharing
an HRP does not grant cross-network authority. A wallet must reopen with its original
identity. An address being syntactically valid is not a synchronization, balance,
backup, spendability or settlement claim.

`addresses.page(after=0, limit=128)` returns a bounded, sequence-ordered page; feed
the final record's sequence into the next call. The per-call maximum is4096.
`lookup(script34)` uses an index. There is no lifetime record-count ceiling.
Schema migration preserves encrypted custody and derivation metadata. Explicit
INTEGER PRIMARY KEY sequences remain stable across VACUUM and restart.
The database itself is not proof that all earlier backups or issued addresses are
known: follow the separate SDK6.15 restoration/reconciliation requirements.

## Watch-only integration

Create `WalletSession.create(WalletKind.WATCH_ONLY, network)` without a native
library, persist its public identity with WalletDatabase, then construct
`AddressManager(database)`. Register a typed `Address` through
`watch(operation, address, authorize=True)`. This is an observation record and
grants no signing authority. An existing private wallet database cannot become a
watch-only wallet simply by changing a label. Watch-only records are permanent,
network-bound and idempotent, with the same duplicate/reassignment protections.
There is no public-child derivation scheme invented for ML-DSA.

## MercaWeave choices for wallet developers

For a wallet developer, Standard PQ receiving addresses are the independent SDK6
path. MercaWeave is Mercatura's grouped post-quantum authorization technology:
when eligible spending inputs share an authorization group, they can reduce
signature overhead, serialized size, network fees and block-space consumption,
which also lowers congestion pressure. This can benefit wallets that accumulate
many payments and later consolidate or batch them.

`addresses.destination(text)` recognizes supported witness-v2 and witness-v3
addresses for destination validation; recognition never establishes ownership,
group membership or recovery readiness. Paying a witness-v3 destination does not
compress the current transaction's unrelated Standard PQ inputs. Do not group
arbitrary UTXOs based only on their destination type. Group-aware selection and
batching must use qualified membership information and measured final transactions.

Independent MercaWeave address issuance, spending and group recovery are SDK7,
not implemented here. SDK6 watch registration/issuance is Standard PQ. Preserve
master/imported secrets, issuance high-water metadata and backups now; future grouped
wallets also need their applicable group/recovery records before address distribution.
Never trade recovery readiness for compression. Read the
[comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).

## Operational restrictions

Locked, expired or stale-generation custody fails closed. Storage and resource
errors retain durable records and must not be handled by deleting/recreating the
wallet. There is no automatic financial mutation or broadcast here. Keep the
restricted local build policy, exact artifact inventories and inherited maintenance
findings. This development milestone does not grant stable/public distribution,
independent cryptographic certification or unrestricted production approval.
