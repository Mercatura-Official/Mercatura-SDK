# MercaWeave integration

MercaWeave is grouped post-quantum authorization for eligible witness version 3 inputs. Matching group members can share an authorization in an approved transaction. A wallet, exchange or merchant can use it when its custody and transaction policies allow grouping. Standard PQ witness version 2 provides separate authorization.

## Construct and verify

Verify the network, applicable activation and group eligibility. Preserve exact input order, group membership and destination mapping. Prepare and inspect the grouped or mixed PSBT and validate its fees and outputs against explicit approval. Measure the final bytes. The number and arrangement of eligible inputs determine any size, bandwidth or potential fee benefit.

A payment to a v3 address can be made from separate Standard PQ inputs. Group savings depend on the spending inputs. The [Go MercaWeave example](../../sdk/go/examples/mercaweave/main.go) and [Python group wallet example](../../examples/python_mercaweave_wallet.py) use the established APIs.

## Custody and recovery

Approve group creation and control how member addresses are issued and distributed. Persist the original public group record, authorized monitoring material, address ranges and retirement evidence. Reconcile any later restore against issued ownership and the chain. A portable group record carries only its declared data. Keep authenticated full backups for the complete wallet state.

SDK 1.0.1 Python exports completed groups in canonical coordinate order even when they completed in a different order. A recovered group remains subject to wallet readiness and signing controls.

Preserve the grammar and digest supplied with retirement evidence. Use `python-v1` for integer retirement values from Python or Go and `typescript-v1` for boolean values from TypeScript. Each binding keeps its historical default. To verify a digest from another binding, supply the source grammar through Python's `format` keyword, TypeScript's `format` option, or Go's `AttestGroupForFormat`. Recovery still requires independently authenticated source evidence and explicit authorization.

[Group records and address distribution](../mercaweave/GROUPS_ADDRESSES.md) · [Mixed PSBT](../mercaweave/MIXED_PSBT.md) · [Recovery and custody](../mercaweave/RECOVERY_CUSTODY.md) · [Reviewed MercaWeave API](../mercaweave/API_REFERENCE.md)

[Developer index](README.md) · [Wallet development](wallets.md) · [Exchange integration](exchange.md) · [Merchant integration](merchant.md)
