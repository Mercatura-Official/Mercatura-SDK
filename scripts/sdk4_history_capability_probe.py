#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Tiny owned Core history-discovery probe; never an existing wallet or node."""
import argparse
import hashlib
import json
from pathlib import Path
import tempfile
import time
from sdk_core_model_qualify import isolated_core,ROOT
from mercatura.addresses import Address
from mercatura.wallet import WalletClient
from mercatura.transactions import SubmissionJournal


def main(output):
    started=time.monotonic()
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk417-history-probe-') as directory:
        with SubmissionJournal(Path(directory)/'journal') as journal:
            WalletClient(rpc,journal).create('history-probe',operation_id='create',authorize=True)
            cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
            wallet=WalletClient(rpc.for_wallet('history-probe'),journal)
            mining=wallet.receive(operation_id='mining',authorize=True)
            block=cli('generatetoaddress','1',mining.text)[0]
            transaction=rpc.call('getblock',[block,1])['tx'][0]
            before=wallet.rpc.call('gettransaction',[transaction])
            assert before['confirmations']==1
            cli('invalidateblock',block)
            retained=wallet.rpc.call('gettransaction',[transaction])
            assert retained['confirmations']<=0
            active=set()
            for height in range(rpc.call('getblockcount')+1):
                active.update(rpc.call('getblock',[rpc.call('getblockhash',[height]),1])['tx'])
            mempool=rpc.call('getrawmempool')
            listed=wallet.rpc.call('listtransactions',['*',10,0,False])
            assert transaction not in active and transaction not in mempool
            assert any(value['txid']==transaction for value in listed)
            observations=dict(wallet_retains_transaction=True,wallet_confirmations=retained['confirmations'],
                wallet_transaction_count=wallet.rpc.call('getwalletinfo')['txcount'],
                found_in_active_chain=False,found_in_mempool=False,found_in_wallet_history_rpc=True,
                active_height=rpc.call('getblockcount'),orphan_block_height=2)
    files={}
    for name in ('src/wallet/rpc/transactions.cpp','src/rpc/blockchain.cpp'):
        files[name]=hashlib.sha256((ROOT.parent/'mercatura'/name).read_bytes()).hexdigest()
    report=dict(status='PASS_CAPABILITY_COUNTEREXAMPLE',elapsed_seconds=time.monotonic()-started,
        core_commit='a2e485bfa85c621a9dbace3e6a587544ac3fafdd',observations=observations,
        conclusion='Active-chain plus mempool discovery is not complete wallet-history discovery; known-txid gettransaction cannot discover unknown identities',
        offset_rpc='listtransactions uses count+skip and accumulates a prefix vector before slicing; source transactions.cpp496-519',
        incremental_rpc='listsinceblock iterates all mapWallet and has no count/end-height/keyset parameter; source transactions.cpp598-659',
        fork_discovery='getchaintips scans complete BlockIndex and constructs orphan/tip sets; source blockchain.cpp1806-1828',
        source_sha256=files,financial_transfers=0,synthetic_blocks_mined=2,core_modified=False,owned_resources_cleaned=True)
    output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS: retained wallet transaction absent from active chain and mempool; two-block isolated counterexample')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);args=parser.parse_args();main(args.output)
