#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Submit only the already retained SDK6.13 signature; no re-signing or recreation."""
from pathlib import Path
import argparse,json,sys,time
ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.submission import WalletSubmitter
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.transactions.journal import SubmissionJournal
from mercatura.errors import MercaturaError


def qualify(output,resume=False):
    root=Path('/tmp/mercatura-sdk6-wallet-live-k6zy1slf');ticket=json.loads((root/'sdk6-13-ticket.json').read_text());operation=ticket['operation'];claim=ticket['claim'];start=time.monotonic()
    with core_fixture(root) as (_,rpc,cli),WalletDatabase(root/'independent.sqlite') as database,SubmissionJournal(root/'sdk6-14-submission.sqlite') as journal:
        provider=CoreBlockchainProvider(rpc,database.identity.network);engine=WalletSubmitter(database,provider,journal);before=cli('getblockcount')
        if not resume:
            if engine.store.operation(operation).state!='SIGNED':raise RuntimeError('Original already attempted: use explicit reconciliation only')
            monitor=WalletSynchronizer(database,provider)
            for _ in range(300):
                if monitor.step().complete:break
            else:raise RuntimeError('wallet synchronization incomplete')
            status=engine.broadcast(operation,claim=claim,authorize=True)
            if status.state!='SUBMITTED':raise RuntimeError('Original submission not recorded')
        else:status=engine.reconcile(operation,claim=claim)
        duplicate=False
        try:engine.broadcast(operation,claim=claim,authorize=True)
        except MercaturaError:duplicate=True
        if not duplicate:raise RuntimeError('duplicate execution allowed')
        observed=engine.reconcile(operation,claim=claim)
        if observed.state!='SUBMITTED':raise RuntimeError('mempool original not observed')
        with database._atomic(write=False) as db:address=db.execute("SELECT address FROM wallet_addresses WHERE operation='fixture-receiving'").fetchone()[0]
        receipt=root/'sdk6-14-mine-intent.json'
        if receipt.exists():raise RuntimeError('Mining intent already exists: inspect original confirmation instead of repeating')
        receipt.write_text(json.dumps(dict(txid=observed.txid,height_before=before))+'\n');receipt.chmod(0o600)
        blocks=cli('generatetoaddress','1',address,rpc_timeout=180)
        confirmed=engine.reconcile(operation,claim=claim)
        if confirmed.state!='CONFIRMED' or confirmed.confirmations!=1:raise RuntimeError('original not confirmed')
        cli('invalidateblock',blocks[0]);lost=engine.reconcile(operation,claim=claim)
        if lost.state not in ('SUBMITTED','UNKNOWN','CONFLICTED'):raise RuntimeError('confirmation loss not detected')
        cli('reconsiderblock',blocks[0]);restored=engine.reconcile(operation,claim=claim)
        if restored.state!='CONFIRMED':raise RuntimeError('restored original not reconciled')
        if cli('listwallets')!=[]:raise RuntimeError('unexpected Core wallet custody')
        record=dict(status='PASS',txid=confirmed.txid,submission='SDK_PUBLIC_API',mempool_observed=True,confirmed=True,duplicate_rejected=duplicate,reorganization_detected=lost.state,reconsidered_original=True,core_wallets_created=0,blocks_mined=1,signatures_generated=0,transactions_broadcast=1,seconds=round(time.monotonic()-start,3))
    record['owned_node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n');print('PASS original SDK6.13 independent signature submitted once, confirmed, invalidated/reconsidered and reconciled; no Core wallet or new key/signature')

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--output',type=Path,required=True);p.add_argument('--resume-original',action='store_true');a=p.parse_args();qualify(a.output,a.resume_original)
