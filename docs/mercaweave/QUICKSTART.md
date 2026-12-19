# Safe independent-wallet quickstart

Use a qualified local native artifact and reviewed Python wheel. See [restricted installation](../wallet/README.md) and [Core configuration](../exchange/CORE_SETUP.md). RPC-only functionality remains usable without a native library; independent custody explicitly loads a trusted native path. Do not download native code at runtime or automatically upgrade the pinned builder. The current native [artifact inventory](../implementation/sdk7/SDK7_NATIVE_ARTIFACTS.json) and [ABI inventory](../implementation/sdk7/SDK7_CURRENT_ABI.json) describe the qualified build.

Run the [executable offline example](../../examples/python_mercaweave_wallet.py) from a source checkout:

```sh
SDK7_NATIVE_LIBRARY=/absolute/trusted/libmercatura.so PYTHONPATH=sdk/python/src python3 examples/python_mercaweave_wallet.py
```

It uses a temporary offline-signer wallet, synthetic non-spendable previous transactions, explicit local signing and two separate repeated outputs. It starts no node and broadcasts nothing. Synthetic fixture passwords are for this disposable example only. The result is software-signing evidence, not physical-airgap certification or live transaction throughput.

Required application inputs are explicit network/genesis identity, a trusted native path, durable wallet and operation identifiers, protected custody and verified recovery evidence. Online applications additionally require a qualified public provider and shared submission journal. Optional typed policies control memory locking, automatic locking, database/processing budgets, selection strategy and fee limits. Never replace unknown readiness with assumed success.

For developers, Standard PQ is available alongside MercaWeave. The example shares authorization only across verified members of one group, reducing repeated signatures, potential total fees and block-space/congestion pressure. Actual economic benefit depends on transaction shape. Shared group compromise affects associated funds; retain complete encrypted backups and independently current issuance/financial history before deployment. Read [MercaWeave fundamentals](../native/MERCAWEAVE.md), [group issuance](GROUPS_ADDRESSES.md) and [recovery](RECOVERY_CUSTODY.md).
