#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Small isolated address qualification: no mining, Core custody or user datadirs."""
import argparse
import hashlib
import json
from pathlib import Path
import tempfile
import time
from sdk_core_model_qualify import isolated_core
from mercatura.crypto import NativeLibrary
from mercatura.addresses import Address,AddressClient
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager


def qualify(library):
    start=time.monotonic();native=NativeLibrary(library)
    with tempfile.TemporaryDirectory(prefix='mercatura-sdk6-address-') as directory,isolated_core() as (rpc,cli):
        path=Path(directory)/'wallet.sqlite'
        with EncryptedWallet.create(path,rpc.endpoint.network,b'isolated-fixture-password',native=native) as wallet:
            wallet.unlock(b'isolated-fixture-password');manager=AddressManager(wallet.database,wallet=wallet)
            records=[manager.allocate('receiving'),manager.allocate('change',branch=1),manager.allocate('account',account=1)]
            imported=wallet.import_child_seed('import',bytes(range(32)),authorize=True)
            records.append(manager.allocate_imported('import-address',imported))
            for record in records:
                address=Address.parse(record.address,rpc.endpoint.network)
                assert AddressClient(rpc).validate(address).core_valid
            assert cli('listwallets')==[],'No Core private wallet belongs in this fixture'
            assert len(manager.page())==4
    return dict(status='PASS',scope='LIVE_PINNED_CORE_ISOLATED_REGTEST',issued_addresses=4,core_wallets_created=0,blocks_mined=0,core_private_key_custody=False,seconds=round(time.monotonic()-start,3),native_sha256=hashlib.sha256(Path(library).read_bytes()).hexdigest(),resources='Owned temporary datadirs, loopback RPC only, no public connections, all cleaned')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--library',type=Path,required=True);parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    result=qualify(str(args.library.resolve()));args.output.write_text(json.dumps(result,indent=2)+'\n');print('PASS four independent addresses accepted by pinned Core; no Core wallets or mining; owned fixture cleaned')
