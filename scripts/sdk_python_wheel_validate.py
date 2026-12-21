#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Check the exact current SDK wheel allowlist against reviewed source."""
import email
import pathlib
import shutil
import sys
import zipfile


def python_payload():
    expected = {"mercatura/__init__.py", "mercatura/_version.py", "mercatura/py.typed",
                "mercatura/network/__init__.py", "mercatura/network/_reference.py", "mercatura/amounts/__init__.py", "mercatura/errors/__init__.py", "mercatura/errors/_registry.py", "mercatura/rpc/__init__.py", "mercatura/rpc/codec.py", "mercatura/rpc/config.py", "mercatura/rpc/transport.py", "mercatura/rpc/client.py", "mercatura/rpc/models.py", "mercatura/rpc/methods.py", "mercatura/rpc/_catalogue.py", "mercatura/blockchain/__init__.py", "mercatura/blockchain/utxo.py", "mercatura/addresses/__init__.py", "mercatura/transactions/__init__.py", "mercatura/transactions/models.py", "mercatura/transactions/journal.py", "mercatura/transactions/readiness.py", "mercatura/transactions/ordered.py", "mercatura/transactions/wire.py", "mercatura/transactions/authorization.py", "mercatura/transactions/psbt.py", "mercatura/transactions/independent.py", "mercatura/wallet/__init__.py", "mercatura/events/__init__.py", "mercatura/events/store.py", "mercatura/exchange/__init__.py", "mercatura/exchange/models.py", "mercatura/exchange/store.py", "mercatura/exchange/wallets.py", "mercatura/exchange/addresses.py", "mercatura/exchange/deposits.py", "mercatura/exchange/settlement.py", "mercatura/exchange/accounting.py", "mercatura/exchange/withdrawals.py", "mercatura/exchange/batches.py", "mercatura/exchange/fees.py", "mercatura/exchange/selection.py", "mercatura/exchange/mercaweave.py", "mercatura/exchange/reconciliation.py", "mercatura/exchange/consolidation.py", "mercatura/exchange/treasury.py", "mercatura/exchange/recovery.py", "mercatura/exchange/monitoring.py", "mercatura/exchange/history.py", "mercatura/crypto/__init__.py", "mercatura/crypto/native.py", "mercatura/wallet/independent.py", "mercatura/wallet/independent_store.py", "mercatura/wallet/keys.py", "mercatura/wallet/encryption.py", "mercatura/wallet/addresses.py", "mercatura/wallet/storage.py", "mercatura/wallet/storage_schema.py", "mercatura/wallet/storage_policy.py", "mercatura/wallet/provider.py", "mercatura/wallet/sync_schema.py", "mercatura/wallet/balance_ledger.py", "mercatura/wallet/sync.py", "mercatura/wallet/checkpoint_integrity.py", "mercatura/wallet/sync_recovery.py", "mercatura/wallet/selection.py", "mercatura/wallet/fees.py", "mercatura/wallet/signing_schema.py", "mercatura/wallet/signing_store.py", "mercatura/wallet/signing.py", "mercatura/wallet/psbt.py", "mercatura/wallet/psbt_schema.py", "mercatura/wallet/submission.py", "mercatura/wallet/submission_schema.py", "mercatura/wallet/backup.py", "mercatura/wallet/recovery.py", "mercatura/wallet/recovery_state.py"}
    expected.update(("mercatura/wallet/group_schema.py", "mercatura/wallet/group_storage.py", "mercatura/wallet/groups.py", "mercatura/wallet/group_records.py", "mercatura/wallet/group_addresses.py", "mercatura/wallet/group_balances.py", "mercatura/wallet/group_selection.py", "mercatura/transactions/mercaweave.py", "mercatura/wallet/group_fees.py", "mercatura/transactions/group_authorization.py", "mercatura/wallet/group_signing.py", "mercatura/transactions/group_psbt.py", "mercatura/wallet/group_psbt.py", "mercatura/wallet/group_recovery.py"))
    expected.add("mercatura/wallet/group_consolidation.py")
    expected.add("mercatura/merchant/refunds.py")
    expected.add("mercatura/merchant/treasury.py")
    expected.add("mercatura/merchant/consolidation.py")
    expected.add("mercatura/merchant/processor.py")
    expected.add("mercatura/merchant/api.py")
    expected.update(("mercatura/merchant/__init__.py", "mercatura/merchant/uri.py", "mercatura/exchange/merchant_schema.py", "mercatura/merchant/storage.py", "mercatura/merchant/addresses.py", "mercatura/merchant/invoices.py", "mercatura/merchant/payments.py", "mercatura/merchant/settlement.py", "mercatura/merchant/handling.py", "mercatura/merchant/events.py", "mercatura/merchant/webhook_auth.py", "mercatura/merchant/webhook_transport.py", "mercatura/merchant/webhooks.py", "mercatura/merchant/payment_sources.py"))
    return expected


def stage_sources(root, destination):
    """Stage only reviewed inputs for the restricted wheel build."""
    destination.mkdir()
    paths = {"LICENSE", "VERSION", "pyproject.toml", "sdk/python/README.md",
             "sdk/python/BECH32_LICENSE.txt"}
    paths.update("sdk/python/src/" + name for name in python_payload())
    for name in sorted(paths):
        source = root / name
        if not source.is_file() or source.is_symlink():
            raise ValueError(f"Missing or non-regular Python package input: {name}")
        target = destination / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, target)


def validate(path):
    root = pathlib.Path(__file__).resolve().parents[1]
    version = (root / "VERSION").read_text().strip().replace("-dev", ".dev0")
    with zipfile.ZipFile(path) as wheel:
        names = wheel.namelist()
        prefix = f"mercatura_sdk-{version}.dist-info/"
        expected = python_payload()
        expected.update(prefix + name for name in
                        ("METADATA", "WHEEL", "top_level.txt", "RECORD", "licenses/LICENSE", "licenses/sdk/python/BECH32_LICENSE.txt"))
        if len(names) != len(expected) or set(names) != expected:
            raise ValueError("wheel inventory differs from qualified allowlist")
        metadata = email.message_from_bytes(wheel.read(prefix + "METADATA"))
        if metadata["Name"] != "mercatura-sdk" or metadata["Version"] != version:
            raise ValueError("incorrect distribution identity")
        if metadata.get_all("Requires-Dist"):
            raise ValueError("unexpected runtime dependencies")
        for name in expected:
            if name.startswith("mercatura/"):
                if wheel.read(name) != (root / "sdk/python/src" / name).read_bytes():
                    raise ValueError("wheel SDK contents differ from reviewed source")
        if wheel.read(prefix + "licenses/sdk/python/BECH32_LICENSE.txt") != (root / "sdk/python/BECH32_LICENSE.txt").read_bytes():
            raise ValueError("incorrect third-party license contents")
        license_text = root.joinpath("LICENSE").read_bytes()
        if wheel.read(prefix + "licenses/LICENSE") != license_text:
            raise ValueError("incorrect license contents")
    print("PASS: exact wheel inventory, identity, license and runtime dependency checks")


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "--stage":
        stage_sources(pathlib.Path(__file__).resolve().parents[1], pathlib.Path(sys.argv[2]))
    elif len(sys.argv) == 2:
        validate(sys.argv[1])
    else:
        raise SystemExit("usage: sdk_python_wheel_validate.py WHEEL | --stage DIRECTORY")
