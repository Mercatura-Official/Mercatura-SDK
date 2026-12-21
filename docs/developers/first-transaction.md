# First synthetic transaction

Start with an offline transaction against synthetic previous outputs. The [Python offline signer example](../../examples/python_independent_offline.py) makes a real native signature in a disposable regtest wallet. The previous output is synthetic and the program never broadcasts. Run it on the [qualified Linux profile](compatibility.md), with the wheel installed and a verified native library:

```sh
SDK6_NATIVE_LIBRARY="$MCA_NATIVE_PREFIX/lib/libmercatura.so" python examples/python_independent_offline.py
```

The result reports two distinct outputs, 20 base units in fees and the measured serialized size. The two outputs deliberately share a destination to show how their order and identity are preserved.

The [TypeScript offline transaction example](../../examples/typescript/exact-transaction.mjs) verifies exact repeated outputs without signing. The [Go PSBT example](../../sdk/go/examples/psbt/main.go) provides a separate inspection workflow.

For a funded owned regtest wallet, prepare and validate first. Then record explicit approval, claim the original operation once, sign and validate the exact original bytes. Submit only through the journal-backed workflow. After a timeout that follows possible submission, reconcile the original operation and its signed bytes.

[Developer index](README.md) · [Wallet development](wallets.md) · [Exchange withdrawals and reconciliation](exchange.md)
