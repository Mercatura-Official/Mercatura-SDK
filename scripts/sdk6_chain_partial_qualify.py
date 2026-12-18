#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Qualify staged chain/aggregate paths only; never accepts SDK6.8 or spendability."""
import argparse
import hashlib
import json
from pathlib import Path
import time
from sdk6_core_fixture import core_fixture
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer,SyncPolicy
from mercatura.blockchain.utxo import OutPoint


def qualify(preparation,output):
    fixture=json.loads(preparation.read_text());started=time.monotonic()
    if fixture['status']!='PREPARED_FIXTURE_NOT_SUBPHASE_ACCEPTANCE':raise RuntimeError('fixture preparation incomplete')
    progress_record=dict(status='IN_PROGRESS_NOT_ACCEPTED',scope='SDK6.8 staged chain/aggregate path only',fixture_root=fixture['fixture_root'])
    output.write_text(json.dumps(progress_record,indent=2)+'\n')
    with core_fixture(fixture['fixture_root']) as (root,rpc,cli),WalletDatabase(Path(fixture['wallet_path'])) as database:
        provider=CoreBlockchainProvider(rpc,database.identity.network);controller=WalletSynchronizer(database,provider,policy=SyncPolicy(events_per_step=128,mempool=False))
        maximum_events=0;steps=0
        while steps<2000:
            progress=controller.step();maximum_events=max(maximum_events,progress.events);steps+=1
            if progress.state=='CHAIN_COMPLETE_AWAITING_MEMPOOL':break
        else:raise RuntimeError('bounded chain controller did not reach the prepared anchor')
        if maximum_events>128:raise RuntimeError('processing budget exceeded')
        snapshot=controller.balances();first=provider.unspent(OutPoint(fixture['first_coinbase_txid'],0))
        if first.confirmations!=101 or snapshot.confirmed!=first.amount.units:raise RuntimeError('coinbase101 aggregate inconsistent')
        with database._atomic(write=False) as db:
            amounts=tuple(db.execute("SELECT amount FROM wallet_outputs WHERE state='CONFIRMED' AND coinbase=1"))
            if len(amounts)!=101:raise RuntimeError('owned coinbase identity count inconsistent')
            expected=sum(row[0] for row in amounts)
        if snapshot.immature!=expected-first.amount.units:raise RuntimeError('immature aggregate inconsistent')
        if snapshot.available is not None or snapshot.complete_at_anchor:raise RuntimeError('unfinished discovery released spendability')
        if cli('listwallets')!=[]:raise RuntimeError('unexpected Core custody')
        progress_record.update(status='STAGED_CHAIN_PATH_PASS_NOT_SDK6_8_ACCEPTANCE',steps=steps,maximum_step_events=maximum_events,height=snapshot.height,owned_coinbases=len(amounts),confirmed_units=snapshot.confirmed,immature_units=snapshot.immature,available=None,financial_ready=False,remaining=['mempool snapshot/recovery','bounded reorg rollback','birthday-anchor/cycle qualification','full source/wheel/integratedSDK6.8 gates'],seconds=round(time.monotonic()-started,3),core_wallets_created=0)
    progress_record['owned_node_state']='STOPPED';output.write_text(json.dumps(progress_record,indent=2)+'\n')
    print('PASS staged101-block owned-output/aggregate path; incomplete discovery correctly keeps availability unknown; SDK6.8 NOT ACCEPTED')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--preparation',type=Path,required=True);parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    qualify(args.preparation,args.output)
