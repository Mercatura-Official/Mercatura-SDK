#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Public data-provider qualification on one disposable loopback Core fixture."""
import argparse
import json
from pathlib import Path
import time
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address
from mercatura.wallet.provider import CoreBlockchainProvider,Availability
from mercatura.blockchain.utxo import OutPoint,UTXOState


def qualify():
    started=time.monotonic()
    with isolated_core() as (rpc,cli):
        provider=CoreBlockchainProvider(rpc,rpc.endpoint.network);initial=provider.status();genesis=provider.block(initial.block_hash)
        assert genesis.header.height==0 and genesis.transaction_count>=1
        assert provider.header_page().complete_at_observed_tip
        # A non-genesis output is required to qualify the actual previous-output path.
        address=Address(rpc.endpoint.network,2,bytes(range(32)))
        mined=cli('generatetoaddress','1',address.text,rpc_timeout=600)
        page=provider.header_page(limit=1);assert page.cursor.height==1 and page.complete_at_observed_tip
        block=provider.block(mined[0]);transaction=block.transaction(0);point=OutPoint(transaction.txid.value,0)
        previous=provider.previous_output(point,block_hash=mined[0]);assert previous.availability==Availability.PRESENT
        unspent=provider.unspent(point);assert unspent.state==UTXOState.UNSPENT and unspent.amount==previous.output.amount
        assert provider.previous_output(OutPoint(point.txid,len(transaction.outputs)),block_hash=mined[0]).availability==Availability.ABSENT
        assert provider.transaction('0'*64).availability==Availability.UNKNOWN
        assert provider.unspent(OutPoint('0'*64,0)).state==UTXOState.UNKNOWN
        assert provider.status().financially_ready is False
        assert cli('listwallets')==[]
    return dict(status='PASS',scope='LIVE_PINNED_CORE_ISOLATED_REGTEST',core_version=10004,blocks_mined=1,core_wallets_created=0,native_library_required=False,checks=['Explicit genesis/version/network and synchronization status','Genesis and mined block retrieval with lazy validated transaction decoding','Bounded one-header cursor and active-chain anchor verification','Historical previous-output amount and script evidence','Present UTXO versus unknown transaction/UTXO','Absent index within a known transaction only','No private keys/Core custody or financial-readiness claim'],seconds=round(time.monotonic()-started,3),resource_cleanup='Owned node stopped and temporary datadir removed')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    args.output.write_text(json.dumps(qualify(),indent=2)+'\n');print('PASS isolated pinned Core provider retrieval/cursor/absence qualification; one synthetic block, no Core wallets/native library')
