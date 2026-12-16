#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Explicit exchange wallet-role qualification on disposable encrypted wallets."""
import json
from pathlib import Path
import tempfile
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address
from mercatura.errors import FinancialSafetyError,CompatibilityError
from mercatura.transactions import SubmissionJournal
from mercatura.wallet import WalletClient
from mercatura.exchange import Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,UnlockPolicy,LocalBackupVerifier


def main():
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk42-') as directory:
        root=Path(directory)
        with SQLiteExchangeStore(root/'exchange') as store,SubmissionJournal(root/'journal') as journal:
            exchange=Exchange(ExchangeIdentity('fixture',rpc.endpoint.network),store,rpc,node_id='node')
            registry=WalletRegistry(exchange,journal,unlock_policy=UnlockPolicy(True,600))
            registry.create('sdk42',passphrase='fixture-only-passphrase',operation_id='create',authorize=True)
            registry.create('sdk42_other',operation_id='create-other',authorize=True)
            cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
            wallet=WalletClient(rpc.for_wallet('sdk42'),journal)
            wallet.unlock('fixture-only-passphrase',seconds=600,operation_id='fixture-bootstrap-unlock',authorize=True)
            anchor=wallet.receive(operation_id='fixture-identity',authorize=True)
            other=WalletClient(rpc.for_wallet('sdk42_other'),journal)
            other_anchor=other.receive(operation_id='fixture-other-identity',authorize=True)
            registry.register('deposit_hot','sdk42',anchor,roles=('deposit','hot'),authorize=True)
            registry.register('other_hot','sdk42_other',other_anchor,roles=('hot','monitoring'),authorize=True)
            assert len(registry.wallets_for_role('hot'))==2
            try:registry.register('substitution','sdk42_other',anchor,roles=('hot',),authorize=True)
            except CompatibilityError:pass
            else:raise AssertionError('wallet identity substitution accepted')
            assert registry.select('deposit','deposit_hot')['wallet']=='sdk42'
            assert not registry.health('deposit_hot',mercaweave=True).withdrawal_ready
            backup=root/'wallet-backup.dat'
            registry.backup('deposit_hot',str(backup),operation_id='backup',authorize=True,verifier=LocalBackupVerifier(assert_local_core=True))
            assert registry.health('deposit_hot',mercaweave=True).withdrawal_ready
            registry.lock('deposit_hot',operation_id='lock',authorize=True)
            assert not registry.health('deposit_hot').withdrawal_ready
            restricted=WalletRegistry(exchange,journal)
            try:restricted.unlock('deposit_hot','fixture-only-passphrase',seconds=60,operation_id='unauthorized-policy',authorize=True)
            except FinancialSafetyError:pass
            else:raise AssertionError('default unlocking policy permitted a mutation')
            registry.unlock('deposit_hot','fixture-only-passphrase',seconds=600,operation_id='unlock',authorize=True)
            blocks=cli('generatetoaddress','101',anchor.text,rpc_timeout=600)
            health=registry.health('deposit_hot',mercaweave=True)
            assert health.balances.confirmed.units>0 and health.balances.immature.units>0
            txid=cli('getblock',blocks[0],'1')['tx'][0]
            point=json.dumps([dict(txid=txid,vout=0)])
            cli('-rpcwallet=sdk42','lockunspent','false',point)
            locked=registry.health('deposit_hot')
            assert locked.balances.locked.units>0 and locked.balances.available<health.balances.available
            cli('-rpcwallet=sdk42','lockunspent','true',point)
            # Dedicated restore verifies the fixture backup without claiming hash alone proves recovery.
            wallet.unload(operation_id='fixture-unload',authorize=True)
            registry.load('sdk42',operation_id='load-existing',authorize=True)
            assert registry.select('hot','deposit_hot')['wallet']=='sdk42'
            wallet.unload(operation_id='fixture-unload2',authorize=True)
            WalletClient(rpc,journal).restore('sdk42_recovered',str(backup),issued_ranges_reconciled=True,operation_id='fixture-restore',authorize=True)
            registry.register('recovered_hot','sdk42_recovered',anchor,roles=('hot',),authorize=True)
            assert not registry.health('recovered_hot').withdrawal_ready
            registry.unlock('recovered_hot','fixture-only-passphrase',seconds=600,operation_id='restore-unlock',authorize=True)
            recovered=WalletClient(rpc.for_wallet('sdk42_recovered'),journal)
            recovered.rescan(0,None,operation_id='fixture-full-rescan',authorize=True)
            registry.backup('recovered_hot',str(root/'recovered-backup.dat'),operation_id='recovered-backup',authorize=True,verifier=LocalBackupVerifier(assert_local_core=True))
            assert registry.health('recovered_hot',mercaweave=True).withdrawal_ready
            recovered_path=root/'recovered-backup.dat'
            saved=recovered_path.with_suffix('.saved');recovered_path.rename(saved)
            assert not registry.health('recovered_hot').withdrawal_ready
            saved.rename(recovered_path)
            assert registry.health('recovered_hot').withdrawal_ready
            journal.prepare('fixture-uncertain','broadcast',{})
            held=registry.health('recovered_hot')
            assert not held.withdrawal_ready and held.balances.available is None and 'journal_reconciliation_required' in held.reasons
        print('PASS: encrypted multi-wallet roles, public-anchor identity, explicit unlock policy, verified backup/restore, recovery gate and exact mature/immature/locked/available balances')


if __name__=='__main__':main()
