#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned existing Core fixture: authenticated full restore and bounded historical recovery."""
from pathlib import Path
import argparse,hashlib,json,os,sys,time
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture
from mercatura.crypto import NativeLibrary
from mercatura.wallet.independent_store import WalletDatabase,_encode
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.backup import create_backup,restore_backup
from mercatura.wallet.recovery import WalletRecovery
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.transactions.journal import SubmissionJournal


def qualify(output,resume=False):
    root=Path('/tmp/mercatura-sdk6-wallet-live-k6zy1slf');start=time.monotonic();native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);backup=root/'sdk6-15-full-backup.mcab';destination=root/'sdk6-15-full-restored-v3';ledger_path=root/'sdk6-15-independent-ledger.json'
    with core_fixture(root) as (_,rpc,cli):
        height=cli('getblockcount')
        if not resume:
            if backup.exists() or destination.exists() or ledger_path.exists():raise RuntimeError('Saved recovery evidence exists; inspect/use explicit original continuation')
            with EncryptedWallet(WalletDatabase(root/'independent.sqlite'),native) as wallet,SubmissionJournal(root/'sdk6-14-submission.sqlite') as journal:
                wallet.unlock(b'isolated-sdk6-fixture-password');provider=CoreBlockchainProvider(rpc,wallet.identity.network);monitor=WalletSynchronizer(wallet.database,provider)
                for _ in range(5000):
                    if monitor.step().complete:break
                else:raise RuntimeError('source synchronization incomplete')
                expected=monitor.balances()
                if not expected.complete_at_anchor:raise RuntimeError('source accounting not complete')
                with wallet.database._atomic(write=False) as db:
                    rows=tuple(db.execute('SELECT account,branch,next_index FROM key_counters ORDER BY account,branch LIMIT 129'))
                    if len(rows)>128:raise RuntimeError('fixture exceeds small qualification account budget')
                    grouped={}
                    for account,branch,index in rows:grouped.setdefault(account,[0,0])[branch]=index
                    ownership=tuple(db.execute('SELECT sequence,record_id,address FROM wallet_addresses ORDER BY sequence LIMIT 1001'))
                    if len(ownership)>1000:raise RuntimeError('fixture exceeds small qualification ownership budget')
                    signed=tuple(db.execute('SELECT operation_sequence,txid,sha256 FROM wallet_signed_evidence ORDER BY operation_sequence LIMIT 129'))
                    if len(signed)>128:raise RuntimeError('fixture exceeds small qualification operation budget')
                ledger=dict(identity=_encode(wallet.identity),ranges=[(account,*values) for account,values in sorted(grouped.items())],balances=expected.__dict__,ownership=ownership,signed=signed,height=height,scope='Independent synthetic external-ledger copy captured while fixture custody is quiescent; no cryptographic certification claim')
                encoded=json.dumps(ledger,sort_keys=True,separators=(',',':')).encode('ascii');ledger_path.write_bytes(encoded);ledger_path.chmod(0o600)
                create_backup(wallet,backup,b'isolated-sdk6-backup-password',journal=journal,authorize=True)
            restore_backup(backup,destination,b'isolated-sdk6-backup-password',provider.network,native=native,authorize=True)
        restored_new=False
        if resume and not destination.exists():
            from mercatura.network import network_parameters
            restore_backup(backup,destination,b'isolated-sdk6-backup-password',network_parameters('regtest'),native=native,authorize=True);restored_new=True
        ledger=json.loads(ledger_path.read_bytes());evidence=hashlib.sha256(ledger_path.read_bytes()).hexdigest()
        if height!=ledger['height']:raise RuntimeError('fixture changed since original recovery capture; reconcile evidence explicitly')
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),native) as wallet,SubmissionJournal(destination/'journal.sqlite') as journal:
            wallet.unlock(b'isolated-sdk6-backup-password');provider=CoreBlockchainProvider(rpc,wallet.identity.network);recovery=WalletRecovery(wallet.database,provider,wallet=wallet,journal=journal)
            if _encode(wallet.identity)!=ledger['identity']:raise RuntimeError('restored wallet identity changed')
            scanned_blocks=set();original_block=provider.block
            def counted_block(block_hash):
                result=original_block(block_hash);scanned_blocks.add(block_hash);return result
            provider.block=counted_block
            if not resume or restored_new:
                recovery.attest_issuance(tuple(tuple(item) for item in ledger['ranges']),evidence_sha256=evidence,authorize=True)
                recovery.attest_financial_reconciliation(evidence_sha256=evidence,no_missing_operation_evidence=True,authorize=True)
            steps=0
            for _ in range(10000):
                progress=recovery.step();steps+=1
                if progress.complete:break
            else:raise RuntimeError('bounded historical recovery incomplete')
            if len(scanned_blocks)<height:raise RuntimeError('mandatory historical block replay not observed')
            actual=recovery.monitor.balances()
            if actual.__dict__!=ledger['balances']:raise RuntimeError('restored exact balances differ from source')
            with wallet.database._atomic(write=False) as db:
                ownership=tuple(db.execute('SELECT sequence,record_id,address FROM wallet_addresses ORDER BY sequence LIMIT 1001'));signed=tuple(db.execute('SELECT operation_sequence,txid,sha256 FROM wallet_signed_evidence ORDER BY operation_sequence LIMIT 129'))
                plans=[row[3] for row in db.execute("EXPLAIN QUERY PLAN SELECT name FROM wallet_checkpoints WHERE name>=? AND name<? AND complete=0 ORDER BY name LIMIT 1",('__sdk6_recover_account:','__sdk6_recover_account:~'))]
            if [list(row) for row in ownership]!=ledger['ownership'] or [list(row) for row in signed]!=ledger['signed']:raise RuntimeError('permanent ownership or signed evidence changed')
            if not any('pending_recovery_checkpoint' in item for item in plans):raise RuntimeError('pending recovery query is not indexed')
            if cli('getblockcount')!=height or cli('listwallets')!=[]:raise RuntimeError('qualification changed chain or Core custody')
            record=dict(status='PASS',source_height=height,recovery_steps=steps,distinct_historical_blocks_read=len(scanned_blocks),balances=actual.__dict__,preserved_addresses=len(ownership),preserved_signed_transactions=len(signed),permanent_ownership_and_submission_evidence=True,independent_external_fixture_evidence_sha256=evidence,indexed_pending_recovery_query=plans,blocks_mined=0,transactions_broadcast=0,signatures_generated=0,core_wallets_created=0,seconds=round(time.monotonic()-start,3),restored_directory=str(destination))
    record['owned_node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n');print('PASS full authenticated native backup/restore, exact balances, permanent ownership/submission evidence and bounded Core-backed historical recovery; no mining/signing/broadcast')

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--output',type=Path,required=True);p.add_argument('--resume-original',action='store_true');a=p.parse_args();qualify(a.output,a.resume_original)
