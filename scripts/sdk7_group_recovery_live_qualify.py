#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Authenticated full group wallet restoration and bounded live historical recovery."""
from pathlib import Path
import hashlib,json,os,sys,time
from contextlib import nullcontext
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture
from sdk7_group_live_qualify import FIXTURE,durable
from mercatura.crypto import NativeLibrary
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase,_encode
from mercatura.wallet.backup import create_backup,restore_backup
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_recovery import GroupWalletRecovery,group_issuance_digest
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.group_balances import GroupMonitor
from mercatura.transactions.journal import SubmissionJournal


def qualify(*,stage_name='sdk7-recovery-live',source=None,source_password=b'isolated-sdk7-fixture-password',expected_height=110,expected_units=1955,journal_path=None,expected_intents=0,report_name='SDK7_15_LIVE_RECOVERY_QUALIFICATION.json',restore_password=b'isolated-sdk7-recovery-password'):
    start=time.monotonic();work=FIXTURE/stage_name
    checkpoint=work/'checkpoint.json'
    if work.exists():
        if not checkpoint.is_file() or json.loads(checkpoint.read_text())!={'stage':'INITIALIZED'} or set(work.iterdir())!={checkpoint}:raise RuntimeError('Existing recovery checkpoint requires explicit continuation')
    else:work.mkdir(mode=0o700)
    state=dict(stage='INITIALIZED');durable(checkpoint,state)
    native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);source=FIXTURE/'sdk7-group-live/wallet.sqlite' if source is None else source;destination=work/'restored';ledger_path=work/'independent-ledger.json';backup=work/'full.mcab'
    with core_fixture(FIXTURE,mercaweave_height=0) as (_,rpc,_):
        if rpc.call('getblockcount')!=expected_height:raise RuntimeError('Qualified source fixture height changed')
        provider=CoreBlockchainProvider(rpc,rpc.endpoint.network)
        with EncryptedWallet(WalletDatabase(source),native) as wallet,(nullcontext(None) if journal_path is None else SubmissionJournal(journal_path)) as journal:
            wallet.unlock(source_password);groups=GroupManager(wallet.database,wallet=wallet);monitor=GroupMonitor(groups,provider)
            balance=monitor.wallet_balances()
            if not balance.complete_at_anchor or balance.confirmed!=expected_units:raise RuntimeError('Quiescent source accounting unavailable')
            references=groups.page(limit=128)
            with wallet.database._atomic(write=False) as db:
                namespaces=tuple(db.execute('SELECT account,purpose,next_group FROM wallet_group_counters ORDER BY account,purpose LIMIT 129'))
                ranges={}
                for account,branch,target in db.execute('SELECT account,branch,next_index FROM key_counters ORDER BY account,branch LIMIT 129'):ranges.setdefault(account,[0,0])[branch]=target
                ownership=tuple(db.execute('SELECT sequence,record_id,address FROM wallet_addresses ORDER BY sequence LIMIT 1025'))
                signed=tuple(db.execute('SELECT operation_sequence,txid,sha256 FROM wallet_signed_evidence ORDER BY operation_sequence LIMIT 129'))
                intents=tuple(db.execute('SELECT operation_sequence,journal_id,raw_hash FROM wallet_submissions ORDER BY operation_sequence LIMIT 129'))
            if len(intents)!=expected_intents:raise RuntimeError('Expected original submission intents missing')
            if len(namespaces)>128 or len(ownership)>1024 or len(signed)>128:raise RuntimeError('Existing small fixture exceeds qualifier budget')
            ledger=dict(identity=_encode(wallet.identity),groups=[dict(record_id=group.record.record_id,digest=group_issuance_digest(groups,group)) for group in references],namespaces=namespaces,ranges=[(account,*targets) for account,targets in sorted(ranges.items())],ownership=ownership,signed=signed,intents=intents,expected_confirmed=balance.confirmed,height=expected_height,scope='Independent synthetic operator ledger captured from quiescent source BEFORE backup; trusted-current-ledger contract, not cryptographic freshness certification')
            durable(ledger_path,ledger);state.update(stage='SOURCE_LEDGER_CAPTURED',ledger_sha256=hashlib.sha256(ledger_path.read_bytes()).hexdigest());durable(checkpoint,state)
            create_backup(wallet,backup,restore_password,journal=journal,authorize=True)
        # Source is now inactive: no parallel financial use of the restored identity.
        restore_backup(backup,destination,restore_password,provider.network,native=native,authorize=True)
        with EncryptedWallet(WalletDatabase(destination/'wallet.sqlite'),native) as restored,(nullcontext(None) if journal_path is None else SubmissionJournal(destination/'journal.sqlite')) as restored_journal:
            restored.unlock(restore_password);groups=GroupManager(restored.database,wallet=restored);recovery=GroupWalletRecovery(groups,provider,journal=restored_journal)
            ledger=json.loads(ledger_path.read_text());evidence=hashlib.sha256(ledger_path.read_bytes()).hexdigest()
            if _encode(restored.identity)!=ledger['identity']:raise RuntimeError('Restored identity mismatch')
            if recovery.step().phase!='GROUP_RECONCILIATION_REQUIRED':raise RuntimeError('Backup authentication silently cleared freshness gate')
            recovery.attest_issuance(tuple(tuple(row) for row in ledger['ranges']),evidence_sha256=evidence,authorize=True)
            recovery.attest_financial_reconciliation(evidence_sha256=evidence,no_missing_operation_evidence=True,authorize=True)
            by_id={group.record.record_id:group for group in groups.page(limit=128)}
            for item in ledger['groups']:recovery.attest_group(by_id[item['record_id']],expected_digest=item['digest'],evidence_sha256=evidence,authorize=True)
            recovery.attest_namespaces(tuple(tuple(row) for row in ledger['namespaces']),expected_namespace_count=len(ledger['namespaces']),evidence_sha256=evidence,authorize=True)
            scanned=set();original=provider.block
            def counted(block_hash):
                data=original(block_hash);scanned.add(block_hash);return data
            provider.block=counted;state.update(stage='REPLAYING',restored_wallet=str(destination/'wallet.sqlite'));durable(checkpoint,state)
            for steps in range(20000):
                progress=recovery.step()
                if progress.complete:break
            else:raise RuntimeError('Bounded recovery did not complete')
            if len(scanned)<expected_height:raise RuntimeError('Historical replay not observed')
            balance=recovery.monitor.balances()
            if not balance.complete_at_anchor or balance.confirmed!=ledger['expected_confirmed'] or balance.available!=ledger['expected_confirmed']:raise RuntimeError('Restored balances incomplete')
            with restored.database._atomic(write=False) as db:
                actual=tuple(db.execute('SELECT sequence,record_id,address FROM wallet_addresses ORDER BY sequence LIMIT 1025'))
                records=tuple(db.execute('SELECT operation_sequence,txid,sha256 FROM wallet_signed_evidence ORDER BY operation_sequence LIMIT 129'))
                actual_intents=tuple(db.execute('SELECT operation_sequence,journal_id,raw_hash FROM wallet_submissions ORDER BY operation_sequence LIMIT 129'))
                pending=db.execute("SELECT 1 FROM wallet_operations WHERE state IN ('SIGNED','SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED') LIMIT 1").fetchone()
            if [list(row) for row in actual]!=ledger['ownership'] or [list(row) for row in records]!=ledger['signed'] or [list(row) for row in actual_intents]!=ledger['intents'] or pending is not None or restored_journal is not None and restored_journal.has_unresolved():raise RuntimeError('Permanent financial/ownership evidence not reconciled')
            for item in ledger['groups']:
                if group_issuance_digest(groups,by_id[item['record_id']])!=item['digest']:raise RuntimeError('Restored group issuance identity changed')
            report=dict(schema_version=1,status='PASS',wallet_id=restored.identity.wallet_id,groups=len(by_id),preserved_addresses=len(actual),preserved_signed_transactions=len(records),preserved_submission_intents=len(actual_intents),restored_shared_journal=restored_journal is not None,confirmed_balance=balance.confirmed,full_historical_blocks=len(scanned),steps=steps+1,external_issuance_financial_evidence=evidence,backup_sha256=hashlib.sha256(backup.read_bytes()).hexdigest(),financial_operations_reconciled_originals_only=True,new_signatures=0,new_broadcasts=0,new_blocks=0,checkpoint=str(checkpoint),runtime_seconds=round(time.monotonic()-start,3),scope='Functional authenticated full restoration and actual Core history/reconciliation, trusted external ledger; no production/airgap certification')
            state.update(stage='COMPLETE');durable(checkpoint,state)
            durable(FIXTURE/'sdk7-active-custody.json',dict(wallet=str(destination/'wallet.sqlite'),source_inactive=str(source),wallet_id=restored.identity.wallet_id,reason='Qualified full recovery; preserve one active custody instance',password_scope='Disposable SDK7 recovery fixture only'))
    report['owned_node_state']='STOPPED';durable(ROOT/'docs/implementation/sdk7'/report_name,report)
    print('PASS full group restore, exact ownership/financial evidence and bounded Core replay; no mining/sign/broadcast; nodeSTOPPED')


if __name__=='__main__':
    try:qualify()
    except Exception as error:
        print('FAIL group recovery:',type(error).__name__,'SDK',getattr(error,'sdk_code',None))
        if type(error) is RuntimeError:print('Reason:',str(error)[:160])
        raise SystemExit(1)
