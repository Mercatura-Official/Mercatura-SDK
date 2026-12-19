#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned independent group consolidation using existing financial controllers."""
from pathlib import Path
import hashlib,json,os,sys,time
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture
from sdk7_group_live_qualify import FIXTURE,SOURCE,durable
from mercatura.crypto import NativeLibrary
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_balances import GroupMonitor
from mercatura.wallet.group_consolidation import GroupConsolidationPlanner
from mercatura.wallet.group_fees import compare_group_costs
from mercatura.wallet.group_signing import GroupWalletSigner
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.submission import WalletSubmitter
from mercatura.transactions.journal import SubmissionJournal
from mercatura.errors import MercaturaError


def qualify():
    started=time.monotonic();work=FIXTURE/'sdk7-consolidation-live';checkpoint=work/'checkpoint.json'
    if work.exists():
        if not checkpoint.is_file() or json.loads(checkpoint.read_text())!={'stage':'INITIALIZED'} or set(work.iterdir())!={checkpoint}:raise RuntimeError('Existing financial operation requires original-only reconciliation')
    else:work.mkdir(mode=0o700)
    state=dict(stage='INITIALIZED');durable(checkpoint,state)
    custody=json.loads((FIXTURE/'sdk7-active-custody.json').read_text());path=Path(custody['wallet'])
    if path!=FIXTURE/'sdk7-recovery-live/restored/wallet.sqlite':raise RuntimeError('Active custody changed')
    source_hash=hashlib.sha256(SOURCE.read_bytes()).hexdigest();native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
    with core_fixture(FIXTURE,mercaweave_height=0) as (_,rpc,cli):
        if rpc.call('getblockcount')!=111:raise RuntimeError('Qualified fixture height changed')
        provider=CoreBlockchainProvider(rpc,rpc.endpoint.network)
        with EncryptedWallet(WalletDatabase(path),native) as wallet,SubmissionJournal(FIXTURE/'sdk7-submission-live/submission.sqlite') as journal:
            wallet.unlock(b'isolated-sdk7-recovery-password');groups=GroupManager(wallet.database,wallet=wallet);monitor=GroupMonitor(groups,provider)
            target=groups.create('sdk7-live-change',purpose=1,authorize=True)
            address=GroupAddressManager(groups).allocate('sdk7-14-management-target',target,authorize=True)
            def synchronize():
                for _ in range(20000):
                    if monitor.step().complete:return
                raise RuntimeError('Bounded synchronization incomplete')
            synchronize();before=monitor.wallet_balances()
            if not before.complete_at_anchor or before.available!=1949:raise RuntimeError('Current funds not qualified')
            with wallet.database._atomic(write=False) as db:
                owned=tuple(db.execute('SELECT sequence,record_id,address FROM wallet_addresses ORDER BY sequence LIMIT 1025'))
                old_evidence=tuple(db.execute('SELECT operation_sequence,txid,sha256 FROM wallet_signed_evidence ORDER BY operation_sequence LIMIT 129'))
            planner=GroupConsolidationPlanner(groups,provider);preview=planner.preview(Address.parse(address.address,wallet.identity.network),rate=FeeRate(1,1000),limits=FeeLimits(Amount(1000),FeeRate(1,100)))
            if preview.financial_authorization or preview.reservation_created or preview.funding.change is not None or preview.funding.selection.total.units!=1949:raise RuntimeError('Incorrect consolidation preview')
            operation='sdk7-14-consolidation';state.update(stage='PREVIEWED',operation=operation,source_units=1949,fee_units=preview.funding.encoded_fee.units);durable(checkpoint,state)
            signer=GroupWalletSigner(groups,provider,selection_policy=planner.selection_policy);ticket=signer.approve(operation,preview.funding,authorize=True);signed=signer.sign(operation,claim=ticket.claim,authorize=True)
            state.update(stage='SIGNED',claim=ticket.claim,txid=signed.txid,raw_sha256=hashlib.sha256(signed.raw).hexdigest());durable(checkpoint,state)
            comparison=compare_group_costs(preview.funding.prepared,preview.funding.selection.rate,observed_raw=signed.raw)
            wallet.lock();submitter=WalletSubmitter(wallet.database,provider,journal)
            if submitter.broadcast(operation,claim=ticket.claim,authorize=True).state!='SUBMITTED':raise RuntimeError('Submission failed')
            state['stage']='SUBMITTED';durable(checkpoint,state)
            try:submitter.broadcast(operation,claim=ticket.claim,authorize=True)
            except MercaturaError:pass
            else:raise RuntimeError('Duplicate consolidation executed')
            with __import__('sqlite3').connect('file:'+str(SOURCE)+'?mode=ro',uri=True) as db:mining=db.execute('SELECT address FROM wallet_addresses ORDER BY sequence LIMIT 1').fetchone()[0]
            cli('generatetoaddress','1',mining,rpc_timeout=600);synchronize()
            if submitter.reconcile(operation,claim=ticket.claim).state!='CONFIRMED':raise RuntimeError('Original consolidation not confirmed')
            after=monitor.wallet_balances()
            if not after.complete_at_anchor or after.confirmed!=1949-signed.encoded_fee.units:raise RuntimeError('Exact consolidation accounting failed')
            with wallet.database._atomic(write=False) as db:
                actual_owned=tuple(db.execute('SELECT sequence,record_id,address FROM wallet_addresses ORDER BY sequence LIMIT 1025'))
                actual_evidence=tuple(db.execute('SELECT operation_sequence,txid,sha256 FROM wallet_signed_evidence ORDER BY operation_sequence LIMIT 129'))
            if actual_owned!=owned or actual_evidence[:-1]!=old_evidence:raise RuntimeError('Historical ownership/financial evidence changed')
            state['stage']='CONFIRMED';durable(checkpoint,state)
            report=dict(schema_version=1,status='PASS',txid=signed.txid,inputs=len(preview.funding.selection.outputs),groups=comparison.grouped.group_count,signatures=comparison.grouped.signature_count,transaction_bytes=comparison.grouped.metrics.serialized,weight=comparison.grouped.metrics.weight,verification_cost=comparison.grouped.metrics.sigop_cost,fee_units=signed.encoded_fee.units,counterfactual_standard_bytes=comparison.standard.metrics.serialized,counterfactual_standard_fee_units=comparison.standard.required_fee.units,source_units=1949,confirmed_balance=after.confirmed,owned_addresses_preserved=len(owned),prior_signed_evidence_preserved=len(old_evidence),duplicate_execution_rejected=True,automatic_sweeping=False,checkpoint=str(checkpoint),runtime_seconds=round(time.monotonic()-started,3),scope='Actual isolated Core confirmed independent consolidation into another owned authorization group using common selector/funder/signer/journal; measured container vs same-body counterfactual Standard quote,not universal savings')
    if hashlib.sha256(SOURCE.read_bytes()).hexdigest()!=source_hash:raise RuntimeError('Original SDK6 fixture changed')
    report['owned_node_state']='STOPPED';durable(ROOT/'docs/implementation/sdk7/SDK7_14_LIVE_QUALIFICATION.json',report)
    print('PASS independent group consolidation confirmed, exact fees/ownership/evidence preserved, duplicate rejected; nodeSTOPPED')


if __name__=='__main__':
    try:qualify()
    except Exception as error:
        print('FAIL group consolidation:',type(error).__name__,'SDK',getattr(error,'sdk_code',None))
        if type(error) is RuntimeError:print('Reason:',str(error)[:160])
        raise SystemExit(1)
