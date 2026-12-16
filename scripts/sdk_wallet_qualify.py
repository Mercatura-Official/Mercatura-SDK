#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Wallet qualification exclusively in a fresh isolated regtest datadir."""
from pathlib import Path
import tempfile
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address
from mercatura.transactions import SubmissionJournal
from mercatura.wallet import WalletClient


def main():
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk313-') as d:
        with SubmissionJournal(Path(d)/'journal') as journal:
            root=WalletClient(rpc,journal)
            assert root.inventory()['loaded']==()
            root.create('sdk313',passphrase='fixture-only-passphrase',operation_id='create',authorize=True)
            wallet=root.for_wallet('sdk313')
            assert wallet.info().wallet_name=='sdk313'
            wallet.unlock('fixture-only-passphrase',seconds=600,operation_id='unlock',authorize=True)
            cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
            assert wallet.readiness(mercaweave=True).ready
            receiving=wallet.receive(operation_id='standard',authorize=True)
            grouped=wallet.receive(operation_id='grouped',authorize=True,mercaweave=True)
            assert receiving.witness_version==2 and grouped.witness_version==3
            assert wallet.address_info(grouped)['ismine'] is True
            cli('generatetoaddress','1',receiving.text)
            balances=wallet.balances()
            assert balances.available and balances.immature.units>0 and balances.confirmed.units==0
            assert wallet.history() and wallet.capabilities()['accounting_complete'] is True
            wallet.lock(operation_id='lock',authorize=True)
            assert not wallet.readiness().ready
            wallet.unlock('fixture-only-passphrase',seconds=600,operation_id='unlock2',authorize=True)
            wallet.rescan(0,2,operation_id='rescan',authorize=True)
            assert wallet.scan_progress() is False
            backup=str(Path(d)/'wallet-backup.dat')
            wallet.backup(backup,operation_id='backup',authorize=True)
            assert Path(backup).is_file()
            wallet.unload(operation_id='unload',authorize=True)
            root.load('sdk313',operation_id='load',authorize=True)
            wallet.unload(operation_id='unload2',authorize=True)
            root.restore('sdk313_restored',backup,issued_ranges_reconciled=True,operation_id='restore',authorize=True)
            restored=root.for_wallet('sdk313_restored')
            assert not restored.balances().available and not restored.readiness().ready
            restored.unlock('fixture-only-passphrase',seconds=60,operation_id='restored-unlock',authorize=True)
            assert restored.address_info(grouped)['ismine'] is True
            restored.rescan(0,2,operation_id='restored-rescan',authorize=True)
            restored_balance=restored.balances()
            assert restored_balance.immature==balances.immature, (restored_balance,balances)
            assert all('fixture-only-passphrase' not in str(journal.evidence(op)) for op in ('create','unlock','restored-unlock'))
        print('PASS: isolated encrypted wallet lifecycle, inventory, exact balances, Standard PQ/MercaWeave issuance, readiness, history, rescan and full backup/restore')


if __name__=='__main__':main()
