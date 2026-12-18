#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Live UTXO reservation/cancellation only, using existing owned synthetic funds."""
import argparse
import json
import os
from pathlib import Path
import sqlite3
import time
import uuid
from sdk6_core_fixture import core_fixture
from mercatura.amounts import Amount,FeeRate
from mercatura.crypto import NativeLibrary
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.wallet.selection import WalletCoinSelector


def qualify(preparation,output):
    fixture=json.loads(preparation.read_text());started=time.monotonic();native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);path=Path(fixture['wallet_path'])
    with core_fixture(fixture['fixture_root']) as (root,rpc,cli):
        with sqlite3.connect(path) as raw:prior_schema=raw.execute('PRAGMA user_version').fetchone()[0];prior_outputs=raw.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0]
        wallet=EncryptedWallet(WalletDatabase(path),native)
        try:
            provider=CoreBlockchainProvider(rpc,wallet.identity.network);sync=WalletSynchronizer(wallet.database,provider)
            for _ in range(1000):
                if sync.step().complete:break
            else:raise RuntimeError('live readiness incomplete')
            before=sync.balances();wallet.unlock(b'isolated-sdk6-fixture-password')
            selector=WalletCoinSelector(wallet.database,provider);plan=selector.plan(Amount(1000000),fee_rate=FeeRate(1,1000),base_size=96,maximum_fee=Amount(1000))
            if len(plan.outputs)!=1 or plan.outputs[0].observation.outpoint.txid!=fixture['first_coinbase_txid']:raise RuntimeError('coin selection or101 maturity inconsistent')
            operation='live-selection-'+str(uuid.uuid4());ticket=selector.reserve(operation,plan,wallet=wallet,intent=dict(purpose='synthetic-reservation-only'),authorize=True)
            if sync.balances().available!=0:raise RuntimeError('reserved coin remained available')
            wallet.close();wallet=EncryptedWallet(WalletDatabase(path),native);selector=WalletCoinSelector(wallet.database,provider)
            recovered=selector.reservation(operation,claim=ticket.claim)
            if recovered!=ticket:raise RuntimeError('reservation changed after restart')
            selector.cancel_unsigned(recovered,authorize=True)
            after=WalletSynchronizer(wallet.database,provider).balances()
            if after.available!=before.available or after.reserved!=before.reserved:raise RuntimeError('explicit unsigned cancellation accounting mismatch')
            with wallet.database._atomic(write=False) as db:
                if db.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0]!=prior_outputs:raise RuntimeError('migration changed output identities')
                schema=db.execute('PRAGMA user_version').fetchone()[0]
            if cli('listwallets')!=[]:raise RuntimeError('unexpected Core custody')
            record=dict(status='PASS',schema_before=prior_schema,schema_after=schema,retained_output_count=prior_outputs,selected_inputs=len(plan.outputs),estimated_fee_units=plan.estimated_fee.units,estimated_signed_size=plan.estimated_signed_size,available_before=before.available,available_after=after.available,reservation_durable_across_restart=True,explicit_unsigned_cancellation=True,core_wallets_created=0,blocks_mined=0,transactions_broadcast=0,seconds=round(time.monotonic()-started,3))
        finally:wallet.close()
    record['owned_node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n');print('PASS live selection,101 maturity, reservation restart/cancellation; no signing/broadcast/mining')


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--preparation',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args();qualify(a.preparation,a.output)
