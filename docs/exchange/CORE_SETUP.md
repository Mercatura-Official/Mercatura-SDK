# Core installation and configuration for exchange node operators

The qualified target is Mercatura Core 1.0.4 at commit
`a2e485bfa85c621a9dbace3e6a587544ac3fafdd`. Obtain operator-approved binaries/build
provenance and compare them with the [pinned compatibility baseline](../../specifications/CORE_COMPATIBILITY_BASELINE.json).
This SDK work order does not install/upgrade Core or alter consensus/wallet policy.
Do not replace an existing node's binaries, datadir or wallet to run an SDK example.

For the qualified Linux development build, SHA256 is
`283cb22238939e0d32a06e2607ff3e13397bc2417a6ec6328224af9cdf940b28` for `mercaturad`
and `a60b9f4c40d05be2f90bad04b9d5dc82157548831325123d937dd2203575b739` for
`mercatura-cli`. These identify this exact build; a different build needs provenance,
dependency and joint Core/SDK qualification rather than automatic acceptance.

```sh
CORE_BIN=/absolute/path/to/qualified/bin
"$CORE_BIN/mercaturad" --version
sha256sum "$CORE_BIN/mercaturad" "$CORE_BIN/mercatura-cli"
```

## Isolated development configuration

The [working example](../../examples/python_exchange_workflow.py) defaults to no RPC.
Its explicit owned-regtest mode reuses the pinned fixture launcher: private temporary
datadir, dynamically chosen loopback port, `-regtest -server -listen=0 -connect=0
-dnsseed=0 -rpcbind=127.0.0.1 -rpcallowip=127.0.0.1`, synthetic wallets/funds and
process ownership tracking. The qualified MercaWeave test profile explicitly sets
`-mercaweaveheight=0`; match the SDK's regtest activation identity to that override.
Do not apply this override to a production network.

For a separately provisioned node, select the intended network explicitly and verify
genesis/activation identity through the SDK. Testnet/signet/regtest sharing an address
HRP does not make their identities interchangeable. Custom signet requires its exact
challenge; SDK3-NET-002 rechecks it on each connection. Default RPC ports and genesis
identities are in the [listing package](LISTING.md), not guessed from Bitcoin.

## Exchange operational requirements

Keep required historical block bodies available: current recovery starts at height
zero and fails closed if required history was pruned. Core and each wallet must be
fully synchronized, with complete native PQ accounting/authentication/catch-up.
Use a dedicated RPC identity/cookie, loopback-only access where colocated, restricted
filesystem permissions and qualified encrypted remote transport when applicable.
Do not expose RPC publicly or put cookies/passphrases in command lines or logs.

Explicitly create/load/register wallets under [wallet procedures](WALLETS.md).
Connectivity alone proves neither ownership nor spend readiness. Encrypted wallets
remain locked until an approved unlock policy authorizes a bounded unlock. Keep
private cold wallets on separately controlled offline systems; see [treasury](TREASURY.md).
Monitor disk capacity, synchronization and wallet recovery with the
[operations guide](SECURITY_OPERATIONS.md). Do not auto-retry financial RPC calls.

## MercaWeave for exchange node operators

MercaWeave is native grouped post-quantum authorization. When an exchange later
spends compatible deposit UTXOs together, shared signatures reduce authorization
overhead, serialized block-space demand, congestion pressure and potentially fees.
Core authenticates groups and performs signing/validation; the SDK supplies no native
cryptographic engine. Merely receiving into a v3 address does not group current inputs.

Operators must preserve the correct activation profile, group-state backups, issued
ranges and complete recovery flags. A connected node with pending group catch-up is
not ready for financial operations. Keep Core group information available for qualified
UTXO selection, batching and consolidation; never infer one group from a common wallet
label. Review measured economics and workload limits in [MercaWeave optimization](MERCAWEAVE.md),
follow [backup/recovery](BACKUP_RECOVERY.md), and consult the
[complete specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
