#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reuse prepared funds for staged confirmed/empty-mempool correctness only."""
import argparse
import json
from pathlib import Path
import time
from sdk6_core_fixture import core_fixture
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.blockchain.utxo import OutPoint


def qualify(preparation,output):
    fixture=json.loads(preparation.read_text());started=time.monotonic()
    with core_fixture(fixture['fixture_root']) as (root,rpc,cli),WalletDatabase(Path(fixture['wallet_path'])) as database:
        provider=CoreBlockchainProvider(rpc,database.identity.network);sync=WalletSynchronizer(database,provider)
        for steps in range(1,2001):
            progress=sync.step()
            if progress.complete:break
        else:raise RuntimeError('staged discovery did not reach captured snapshot')
        balance=sync.balances();first=provider.unspent(OutPoint(fixture['first_coinbase_txid'],0))
        if not balance.complete_at_anchor or balance.available!=first.amount.units or first.confirmations!=101:raise RuntimeError('confirmed101 aggregate or maturity inconsistent')
        if balance.unconfirmed!=0 or balance.unknown!=0 or balance.reserved!=0:raise RuntimeError('staged empty-mempool accounting inconsistent')
        if cli('listwallets')!=[]:raise RuntimeError('unexpected Core custody')
        record=dict(status='STAGED_DISCOVERY_PASS_NOT_SDK6_8_ACCEPTANCE',fixture_root=str(root),height=balance.height,steps=steps,confirmed_units=balance.confirmed,immature_units=balance.immature,available_units=balance.available,core_wallets_created=0,blocks_mined=0,remaining=['Full bounded reorg rollback and100/101 rollback recovery','Stale/replaced mempool recovery','Birth-horizon/concurrent issuance qualification','Final SDK6.8 source/wheel and acceptance gates'],seconds=round(time.monotonic()-started,3))
    record['owned_node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n')
    print('PASS staged captured-snapshot accounting and101-confirmation availability; no mining/Core wallets; SDK6.8 NOT ACCEPTED')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--preparation',type=Path,required=True);parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    qualify(args.preparation,args.output)
