#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Pinned Core fee policy and persistent owned change; no signing or submission."""
import argparse
import json
import os
from pathlib import Path
import time
import uuid
from sdk6_core_fixture import core_fixture
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.crypto import NativeLibrary
from mercatura.transactions.models import TransactionOutput
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.wallet.selection import WalletCoinSelector
from mercatura.wallet.fees import WalletFeePlanner,dust_threshold


def qualify(preparation,output):
    fixture=json.loads(preparation.read_text());started=time.monotonic();native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);path=Path(fixture['wallet_path'])
    with core_fixture(fixture['fixture_root']) as (root,rpc,cli):
        with EncryptedWallet(WalletDatabase(path),native) as wallet:
            wallet.unlock(b'isolated-sdk6-fixture-password');planner=WalletFeePlanner(wallet);operation='owned-change-'+str(uuid.uuid4())
            change=planner.issue_change(operation,authorize=True)
            if planner.issue_change(operation,authorize=True)!=change:raise RuntimeError('change identity was not idempotent')
            provider=CoreBlockchainProvider(rpc,wallet.identity.network);monitor=WalletSynchronizer(wallet.database,provider)
            for steps in range(1,1001):
                if monitor.step().complete:break
            else:raise RuntimeError('new change readiness incomplete')
            limits=FeeLimits(Amount(1000),FeeRate(1,100));selector=WalletCoinSelector(wallet.database,provider)
            selection=selector.plan(Amount(1000000),fee_rate=FeeRate(1,1000),base_size=96,maximum_fee=Amount(1000))
            recipients=(TransactionOutput(Address(wallet.identity.network,3,bytes([1])*32),Amount(1000000)),)
            preview=planner.preview(selection,recipients,change=change,limits=limits)
            explicit=provider.fee_quote(preview.prepared.estimated_signed_metrics.serialized,preview.prepared.verification_cost,limits=limits,rate=selection.rate)
            estimated=provider.fee_quote(preview.prepared.estimated_signed_metrics.serialized,preview.prepared.verification_cost,limits=limits)
            if not explicit.available or explicit.network_fee!=preview.encoded_fee or preview.change is None or preview.change.amount.units+preview.encoded_fee.units+1000000!=selection.total.units:raise RuntimeError('live fee/change accounting mismatch')
            record=dict(status='PASS',synchronization_steps=steps,owned_change_branch=1,change_operation=operation,change_record_id=change.record_id,change_units=preview.change.amount.units,encoded_fee_units=preview.encoded_fee.units,estimated_signed_bytes=preview.prepared.estimated_signed_metrics.serialized,core_explicit_rate_quote_available=explicit.available,core_history_estimate_available=estimated.available,dust_default_units=dust_threshold(Address.parse(change.address,wallet.identity.network)).units,dust_scope='Pinned Core formula/default, own fixture default options; custom node dust relay rate is not exposed by the qualified RPC',blocks_mined=0,transactions_broadcast=0,core_wallets_created=0,seconds=round(time.monotonic()-started,3))
        with EncryptedWallet(WalletDatabase(path),native) as reopened:
            # Private native material remains locked; public permanent ownership
            # and derivation metadata suffice to re-read the issued change record.
            with reopened.database._atomic(write=False) as db:
                row=db.execute('SELECT a.record_id,k.branch FROM wallet_addresses a JOIN wallet_keys k ON k.sequence=a.key_sequence WHERE a.operation=?',(operation,)).fetchone()
            if row!=(record['change_record_id'],1):raise RuntimeError('change recovery metadata lost')
        if cli('listwallets')!=[]:raise RuntimeError('Core custody unexpectedly used')
    record['owned_node_state']='STOPPED';record['change_retained_across_restart']=True;output.write_text(json.dumps(record,indent=2)+'\n');print('PASS live explicit Core fee quote, owned branch1 change, exact payout/fee/change and restart; no signing/broadcast/mining')


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--preparation',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args();qualify(a.preparation,a.output)
