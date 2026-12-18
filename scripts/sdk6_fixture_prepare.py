#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Prepare synthetic independently owned coinbases once for subsequent SDK6 gates."""
import argparse
import hashlib
import json
from pathlib import Path
import time
from sdk6_core_fixture import core_fixture
from mercatura.crypto import NativeLibrary
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager


def prepare(library,output):
    started=time.monotonic()
    with core_fixture() as (root,rpc,cli):
        record=dict(status='IN_PROGRESS',fixture_root=str(root),wallet_path=str(root/'independent.sqlite'),core_version='1.0.4',native_sha256=hashlib.sha256(library.read_bytes()).hexdigest(),purpose='SDK6 maturity/signing/PSBT/recovery qualification; synthetic funds only')
        output.write_text(json.dumps(record,indent=2)+'\n')
        with EncryptedWallet.create(root/'independent.sqlite',rpc.endpoint.network,b'isolated-sdk6-fixture-password',native=NativeLibrary(library)) as wallet:
            wallet.unlock(b'isolated-sdk6-fixture-password');receiving=AddressManager(wallet.database,wallet=wallet).allocate('fixture-receiving')
        blocks=cli('generatetoaddress','101',receiving.address,rpc_timeout=600)
        first=cli('getblock',blocks[0],'1')['tx'][0]
        observed=cli('gettxout',first,'0',rpc_timeout=30)
        if type(observed) is not dict or observed['confirmations']!=101 or observed['coinbase'] is not True:raise RuntimeError('prepared coinbase evidence inconsistent')
        if cli('listwallets')!=[]:raise RuntimeError('unexpected Core wallet in isolated fixture')
        record.update(status='PREPARED_FIXTURE_NOT_SUBPHASE_ACCEPTANCE',blocks_mined=len(blocks),height=cli('getblockcount'),first_coinbase_txid=first,confirmations=observed['confirmations'],core_wallets_created=0,seconds=round(time.monotonic()-started,3),restart='Use scripts.sdk6_core_fixture.core_fixture(record.fixture_root); owned marker/flock and pinned binaries checked; node is stopped after preparation')
    record['node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n')
    print('PASS: prepared101 synthetic independently owned coinbases; no Core wallets; owned node stopped; reusable fixture retained')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--library',type=Path,required=True);parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    prepare(args.library.resolve(),args.output.resolve())
