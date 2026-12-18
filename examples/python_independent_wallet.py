#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Disposable regtest lifecycle/watch/backup demonstration. No node or payments."""
import json,os
from pathlib import Path
from tempfile import TemporaryDirectory
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.addresses import Address
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.backup import create_backup,restore_backup


def main():
    native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);network=network_parameters('regtest')
    with TemporaryDirectory(prefix='mercatura-wallet-example-') as temporary:
        root=Path(temporary)
        with EncryptedWallet.create(root/'private.sqlite',network,b'disposable-example-password',native=native) as wallet:
            wallet.unlock(b'disposable-example-password');receiving=AddressManager(wallet.database,wallet=wallet).allocate('example-receiving')
            with WalletSession.create(WalletKind.WATCH_ONLY,network) as public,WalletDatabase(root/'watch.sqlite',identity=public.identity) as watch:
                AddressManager(watch).watch('public-ownership',Address.parse(receiving.address,network),authorize=True)
                assert watch.vault() is None
            create_backup(wallet,root/'backup.mcab',b'disposable-backup-password',authorize=True)
            wallet.lock()
        restored=restore_backup(root/'backup.mcab',root/'restored',b'disposable-backup-password',network,native=native,authorize=True)
        with WalletDatabase(restored/'wallet.sqlite') as database:
            from mercatura.wallet.recovery_state import recovery_state
            with database._atomic(write=False) as db:phase=recovery_state(db)['phase']
        print(json.dumps(dict(network='regtest',watch_only=True,restored_phase=phase,financial_operations=0)))

if __name__=='__main__':main()
