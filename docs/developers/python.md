# Python SDK

Use CPython 3.10.12 on the [qualified Linux profile](compatibility.md). Install the reviewed local wheel into a fresh environment:

```sh
python3.10 -m venv .venv
. .venv/bin/activate
python -m pip install --no-index --no-deps "$MCA_PYTHON_WHEEL"
python -c 'from mercatura.amounts import Amount; assert Amount.parse("1.23").units == 123'
```

The import namespace is `mercatura`. `network_parameters` selects identity, `Endpoint` and a credential provider configure `RPCClient`, and `TypedRPC` exposes typed blockchain reads. Use `Amount` for exact values and keep RPC errors structured by SDK code and execution state.

| Workflow | Where to start |
| --- | --- |
| Read an owned node | [First connection](first-connection.md) and [Python RPC guide](../python/INTEGRATION_GUIDE.md) |
| Use a Core-backed wallet | [Exchange wallet bindings](../exchange/WALLETS.md) and [ordered transactions](../exchange/ORDERED_TRANSACTIONS.md) |
| Use local Standard PQ or MercaWeave custody | [Wallet development](wallets.md) and [independent wallet API](../wallet/API_REFERENCE.md) |
| Prepare, sign or restore | [First transaction](first-transaction.md) and [offline PSBT and recovery](wallets.md) |
| Integrate a business workflow | [Exchange API](../exchange/API.md) and [merchant integration APIs](../merchant/INTEGRATION_APIS.md) |

For independent signing, supply an absolute trusted path to the separately verified `libmercatura` installation when creating `NativeLibrary`. RPC-only calls need no native library. Local wallets keep encrypted state in private SQLite storage and reopen held or locked as applicable. Review [custody and recovery](wallets.md#backup-and-recovery) before issuing addresses.

Handle `MercaturaError` without treating transport failure as an instruction to resubmit. The timeout and connection rules are in the [Python package guide](../../sdk/python/README.md).

[Developer index](README.md) · [Installation](installation.md) · [Troubleshooting](troubleshooting.md)
