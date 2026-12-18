#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Validate retained Standard-PQ-signed mixed recipients on supported activated regtest.

No independent MercaWeave keys/groups, signature recreation, broadcast or mining.
"""
from pathlib import Path
import fcntl,hashlib,json,os,shutil,sys,tempfile,time,uuid
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.storage import WalletStateStore
from mercatura.transactions import TransactionClient
from mercatura.transactions.journal import SubmissionJournal
from mercatura.amounts import Amount,FeeRate,FeeLimits


def qualify():
    source=Path('/tmp/mercatura-sdk6-wallet-live-k6zy1slf');started=time.monotonic();fd=os.open(source/'qualification.lock',os.O_RDWR)
    try:
        fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        if json.loads((source/'process.json').read_text())['state']!='STOPPED':raise RuntimeError('source fixture not stopped')
        clone=Path(tempfile.mkdtemp(prefix='mercatura-sdk6-wallet-live-mw-'))
        owner=json.loads((source/'owner.json').read_text());owner.update(nonce=str(uuid.uuid4()),mercaweave_height=0);(clone/'owner.json').write_text(json.dumps(owner)+'\n');shutil.copytree(source/'node',clone/'node')
    finally:os.close(fd)
    with WalletDatabase(source/'sdk6-15-full-restored-v3/wallet.sqlite') as wallet:
        held=WalletStateStore(wallet).signed_evidence('sdk6-17-mixed')
        if WalletStateStore(wallet).operation('sdk6-17-mixed').state!='SIGNED':raise RuntimeError('original mixed candidate state changed')
    with core_fixture(clone,mercaweave_height=0) as (_,rpc,cli),SubmissionJournal(clone/'validation.sqlite') as journal:
        result=TransactionClient(rpc,journal).test_acceptance(held[1].hex(),limits=FeeLimits(Amount(1000),FeeRate(1,100)))
        if result.get('allowed') is not True:raise RuntimeError('activated-profile rejection: '+str(result.get('reject-reason')))
        if cli('listwallets')!=[]:raise RuntimeError('unexpected Core custody')
        record=dict(status='PASS',baseline_core='1.0.4',default_regtest_result='mercaweave-inactive; fail-closed before broadcast',qualified_profile=dict(network='regtest',mercaweave_height=0,configuration='existing supported Core CLI; unchanged source/binaries'),source_signed_txid=held[0],original_raw_sha256=hashlib.sha256(held[1]).hexdigest(),core_allowed=True,mixed_standard_mercaweave_recipients=True,independent_mercaweave_spending=False,clone_directory=str(clone),reused_existing_103_block_chain=True,transactions_broadcast=0,signatures_generated=0,blocks_mined=0,seconds=round(time.monotonic()-started,3))
    record['owned_clone_node_state']='STOPPED';(ROOT/'docs/implementation/sdk6/SDK6_17_MERCAWEAVE_DESTINATION.json').write_text(json.dumps(record,indent=2)+'\n');print('PASS retained mixed recipient signature accepted by unmodified Core in explicitly activated regtest clone;0 sends/signatures/mining')

if __name__=='__main__':qualify()
