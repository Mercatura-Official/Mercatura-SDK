#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Live discovery/reorg qualification on the existing owned synthetic Core chain."""
import argparse
import json
from pathlib import Path
import time
import os
import uuid
from sdk6_core_fixture import core_fixture
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer,SyncPolicy
from mercatura.blockchain.utxo import OutPoint


def qualify(preparation,output):
    fixture=json.loads(preparation.read_text());started=time.monotonic();counts={}
    with core_fixture(fixture['fixture_root']) as (root,rpc,cli):
        provider=CoreBlockchainProvider(rpc,__import__('mercatura.network',fromlist=['network_parameters']).network_parameters('regtest'))
        database=WalletDatabase(Path(fixture['wallet_path']));sync=WalletSynchronizer(database,provider,policy=SyncPolicy(events_per_step=8))
        def finish(label,restart=False):
            nonlocal database,sync
            for step in range(1,1001):
                progress=sync.step()
                if progress.events>8:raise RuntimeError('processing budget exceeded')
                if restart and step==5:
                    database.close();database=WalletDatabase(Path(fixture['wallet_path']));sync=WalletSynchronizer(database,provider,policy=SyncPolicy(events_per_step=8))
                if progress.complete:counts[label]=step;return sync.balances()
            raise RuntimeError('live synchronization did not complete: '+label)
        tip=cli('getbestblockhash')
        try:
            before=finish('initial');first=provider.unspent(OutPoint(fixture['first_coinbase_txid'],0))
            if before.height!=101 or before.available!=first.amount.units or first.confirmations!=101:raise RuntimeError('101-confirmation wallet eligibility mismatch')
            cli('invalidateblock',tip)
            if sync.balances().available is not None:raise RuntimeError('stale chain released availability')
            at100=finish('rollback',restart=True);candidate=provider.unspent(first.outpoint)
            if at100.height!=100 or at100.available!=0 or at100.confirmed!=0 or candidate.confirmations!=100 or candidate.mature is not True:raise RuntimeError('100/101 distinction lost')
            if at100.conflicted<=0 or at100.unknown!=0:raise RuntimeError('detached coinbase evidence lost')
            cli('reconsiderblock',tip)
            after=finish('reconsider')
            if after.available!=before.available or after.confirmed!=before.confirmed or after.immature!=before.immature or after.conflicted!=0:raise RuntimeError('reconsidered accounting mismatch')
            if cli('listwallets')!=[]:raise RuntimeError('Core custody unexpectedly used')
            from mercatura.crypto import NativeLibrary
            from mercatura.wallet.encryption import EncryptedWallet
            from mercatura.wallet.addresses import AddressManager
            with EncryptedWallet(WalletDatabase(Path(fixture['wallet_path'])),NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])) as custody:
                custody.unlock(b'isolated-sdk6-fixture-password')
                AddressManager(custody.database,wallet=custody).allocate('discovery-horizon-'+str(uuid.uuid4()))
            minimum_height=101
            for steps in range(1,101):
                progress=sync.step();minimum_height=min(minimum_height,progress.height)
                if progress.complete:counts['fresh_address_horizon']=steps;break
            else:raise RuntimeError('fresh address discovery horizon did not finish')
            if minimum_height<100 or sync.balances().available!=before.available:raise RuntimeError('fresh address unnecessarily rescanned earlier history or changed balances')
            with database._atomic(write=False) as db:
                if db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0]!=101:raise RuntimeError('permanent output identities changed')
                plans={name:[row[3] for row in db.execute('EXPLAIN QUERY PLAN '+sql)] for name,sql in dict(dirty='SELECT address_sequence FROM wallet_address_scan WHERE scan_required=1 ORDER BY address_sequence LIMIT 8',maturity='SELECT sequence FROM wallet_outputs WHERE coinbase=1 AND height>0 AND height<=1 ORDER BY height,sequence LIMIT 8',history='SELECT txid FROM wallet_history WHERE height>100 ORDER BY height DESC,sequence DESC LIMIT 1').items()}
                if any('USE TEMP B-TREE' in item for plan in plans.values() for item in plan):raise RuntimeError('unbounded operational sort')
            record=dict(status='PASS',fixture_root=str(root),steps=counts,blocks_mined=0,core_wallets_created=0,retained_owned_outputs=101,confirmed_101=after.confirmed,available_100=at100.available,consensus_candidate_mature_100=candidate.mature,coinbase_conflict_units=at100.conflicted,restart_during_rollback=True,fresh_address_minimum_cursor_height=minimum_height,query_plans=plans,seconds=round(time.monotonic()-started,3))
        finally:
            # Restore only this owned fixture's tip, including after an assertion.
            cli('reconsiderblock',tip);database.close()
    record['owned_node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n');print('PASS live bounded discovery, rollback/restart,100/101 maturity and reconsider; no new mining/Core custody')


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--preparation',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args();qualify(a.preparation,a.output)
