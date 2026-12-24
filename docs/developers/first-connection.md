# First connection

Connect an installed SDK to an owned Mercatura Core 1.0.5 regtest node. Keep the datadir, RPC listener and credentials separate from other installations. Bind RPC to loopback. For a read-only fixture, the pinned `mercaturad` can start with `-regtest -disablewallet -listen=0 -connect=0 -dnsseed=0 -server`, an explicit fresh `-datadir` and an unused `-rpcport`. Supply a cookie path from that datadir. Keep the node running while testing and shut it down cleanly afterward.

On Linux, run the [Python read-only example](../../examples/python_regtest_read.py) using the environment where the wheel is installed:

```sh
python examples/python_regtest_read.py --rpc-port "$MCA_REGTEST_PORT" --cookie "$MCA_REGTEST_COOKIE"
```

A new regtest node reports height zero and the regtest genesis as its tip. The client verifies the chain, genesis and Core version on each physical connection. A successful chain read confirms connectivity. Wallet balance and transaction readiness require separate evidence.

Choose a network explicitly. For custom signet, configure the exact challenge. Match the fixture's activation settings when using TypeScript or Go examples. [TypeScript connection](typescript.md) · [Go connection](go.md)

Use the SDK's exact amount types. Python uses integer units, TypeScript uses `bigint`, and Go uses its exact amount and aggregate types. For example, 123 base units represent 1.23 MCA. Preserve decimal text or integer units at every external boundary.

If verification fails, check the port, cookie ownership and permissions, network, pinned version and signet challenge. For TLS, use a trusted CA and the certificate's hostname. [Troubleshooting](troubleshooting.md)

[Developer index](README.md) · [Installation](installation.md) · [First transaction](first-transaction.md)
