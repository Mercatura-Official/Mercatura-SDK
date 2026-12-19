#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""One owned synthetic spend: lost response, original reconciliation and reorg.

Never blindly restart an existing financial checkpoint.
"""
from pathlib import Path
import hashlib,json,os,sys,time
from unittest.mock import patch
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
from mercatura.wallet.group_selection import GroupCoinSelector,GroupSelectionPolicy
from mercatura.wallet.group_fees import GroupFeePlanner
from mercatura.wallet.group_signing import GroupWalletSigner
from mercatura.wallet.provider import CoreBlockchainProvider,Availability
from mercatura.wallet.submission import WalletSubmitter
from mercatura.transactions.models import TransactionOutput,SpentOutput
from mercatura.transactions.journal import SubmissionJournal
from mercatura.errors import FinancialSafetyError,MercaturaError


def qualify():
    start=time.monotonic();work=FIXTURE/'sdk7-submission-live';checkpoint=work/'checkpoint.json'
    if work.exists():
        if not checkpoint.is_file() or json.loads(checkpoint.read_text())!={'stage':'INITIALIZED'} or set(work.iterdir())!={checkpoint}:raise RuntimeError('Existing financial checkpoint requires original-only reconciliation')
    else:work.mkdir(mode=0o700)
    state=dict(stage='INITIALIZED');durable(checkpoint,state)
    custody=json.loads((FIXTURE/'sdk7-active-custody.json').read_text());path=Path(custody['wallet'])
    if path!=FIXTURE/'sdk7-recovery-live/restored/wallet.sqlite':raise RuntimeError('Active custody changed')
    native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);source_hash=hashlib.sha256(SOURCE.read_bytes()).hexdigest()
    with core_fixture(FIXTURE,mercaweave_height=0) as (_,rpc,cli):
        if rpc.call('getblockcount')!=110:raise RuntimeError('Fixture height changed')
        provider=CoreBlockchainProvider(rpc,rpc.endpoint.network)
        with EncryptedWallet(WalletDatabase(path),native) as wallet,SubmissionJournal(work/'submission.sqlite') as journal:
            wallet.unlock(b'isolated-sdk7-recovery-password');groups=GroupManager(wallet.database,wallet=wallet);monitor=GroupMonitor(groups,provider)
            receiving=groups.create('sdk7-live-receiving',authorize=True);change_group=groups.create('sdk7-live-change',purpose=1,authorize=True)
            destination=GroupAddressManager(groups).allocate('sdk7-13-destination',receiving,authorize=True)
            planner=GroupFeePlanner(groups);change=planner.issue_change('sdk7-13-change',change_group,authorize=True)
            def synchronize():
                for _ in range(20000):
                    if monitor.step().complete:return
                raise RuntimeError('Bounded live scan incomplete')
            synchronize();before=monitor.wallet_balances()
            if not before.complete_at_anchor or before.available!=1955:raise RuntimeError('Qualified accounting unavailable')
            policy=GroupSelectionPolicy(strategy='selected_groups',selected_groups=(receiving.record.record_id,))
            plan=GroupCoinSelector(groups,provider,policy=policy).plan(Amount(900),fee_rate=FeeRate(1,1000),base_size=96,maximum_fee=Amount(1000))
            if len(plan.outputs)<2:raise RuntimeError('Shared group spend fixture missing')
            spent=[]
            for item in plan.outputs:
                old=item.observation;previous=provider.previous_output(old.outpoint,block_hash=old.block_hash)
                if previous.availability!=Availability.PRESENT:raise RuntimeError('Previous output unavailable')
                spent.append(SpentOutput(old.outpoint,previous.output.amount,previous.output.script))
            preview=planner.preview(plan,(TransactionOutput(Address.parse(destination.address,wallet.identity.network),Amount(900)),),spent_outputs=tuple(spent),change=change,limits=FeeLimits(Amount(1000),FeeRate(1,100)))
            signer=GroupWalletSigner(groups,provider,selection_policy=policy);operation='sdk7-13-ambiguous'
            state.update(stage='BEFORE_APPROVAL',operation=operation);durable(checkpoint,state)
            ticket=signer.approve(operation,preview,authorize=True);signed=signer.sign(operation,claim=ticket.claim,authorize=True)
            state.update(stage='SIGNED',claim=ticket.claim,txid=signed.txid,raw_sha256=hashlib.sha256(signed.raw).hexdigest());durable(checkpoint,state)
            wallet.lock();engine=WalletSubmitter(wallet.database,provider,journal);controlled=rpc._controlled_call;calls=0
            def lost(method,params):
                nonlocal calls
                if method!='sendrawtransaction':return controlled(method,params)
                calls+=1;state['stage']='BEFORE_SUBMISSION';durable(checkpoint,state)
                result=controlled(method,params)
                if result!=signed.txid:raise RuntimeError('Unexpected submitted identity')
                state['stage']='REMOTE_ACCEPTED_RESPONSE_LOST';durable(checkpoint,state)
                raise ConnectionError('Synthetic lost response after actual Core acceptance')
            with patch.object(rpc,'_controlled_call',side_effect=lost):
                try:engine.broadcast(operation,claim=ticket.claim,authorize=True)
                except FinancialSafetyError:pass
                else:raise RuntimeError('Lost response not held')
                try:engine.broadcast(operation,claim=ticket.claim,authorize=True)
                except MercaturaError:pass
                else:raise RuntimeError('Duplicate financial execution permitted')
            if calls!=1 or engine.store.operation(operation).state!='AMBIGUOUS' or not journal.has_unresolved():raise RuntimeError('Ambiguous original not retained')
            if engine.reconcile(operation,claim=ticket.claim).state!='SUBMITTED' or journal.has_unresolved():raise RuntimeError('Original mempool reconciliation failed')
            with __import__('sqlite3').connect('file:'+str(SOURCE)+'?mode=ro',uri=True) as db:mining=db.execute('SELECT address FROM wallet_addresses ORDER BY sequence LIMIT 1').fetchone()[0]
            state['stage']='RECONCILED_MEMPOOL';durable(checkpoint,state)
            blocks=cli('generatetoaddress','1',mining,rpc_timeout=600)
            if engine.reconcile(operation,claim=ticket.claim).state!='CONFIRMED':raise RuntimeError('Original confirmation failed')
            synchronize();confirmed=monitor.wallet_balances()
            if not confirmed.complete_at_anchor or confirmed.confirmed!=1955-signed.encoded_fee.units:raise RuntimeError('Confirmed exact accounting failed')
            cli('invalidateblock',blocks[0]);lost_confirmation=engine.reconcile(operation,claim=ticket.claim)
            if lost_confirmation.state not in ('SUBMITTED','UNKNOWN'):raise RuntimeError('Confirmation loss not recognized')
            synchronize();cli('reconsiderblock',blocks[0]);synchronize()
            if engine.reconcile(operation,claim=ticket.claim).state!='CONFIRMED':raise RuntimeError('Original reconfirmation failed')
            if engine.store.signed_evidence(operation)[1]!=signed.raw or calls!=1:raise RuntimeError('Original evidence changed')
            state.update(stage='CONFIRMED',journal=str(work/'submission.sqlite'),block=blocks[0]);durable(checkpoint,state)
            report=dict(schema_version=1,status='PASS',txid=signed.txid,fee_units=signed.encoded_fee.units,confirmed_balance=monitor.wallet_balances().confirmed,actual_send_attempts=calls,lost_response_after_actual_core_acceptance=True,duplicate_execution_rejected=True,reconciled_original_mempool=True,reorganized_original_state=lost_confirmation.state,reconfirmed_original=True,private_wallet_locked_for_submission=True,checkpoint=str(checkpoint),runtime_seconds=round(time.monotonic()-start,3),scope='Actual owned pinned Core regtest; synthetic lost response after successful submission; invalidate/reconsider only new owned block; no recreation/re-sign/retry')
    if hashlib.sha256(SOURCE.read_bytes()).hexdigest()!=source_hash:raise RuntimeError('Original SDK6 source fixture changed')
    report['owned_node_state']='STOPPED';durable(ROOT/'docs/implementation/sdk7/SDK7_13_LIVE_QUALIFICATION.json',report)
    print('PASS grouped original-only ambiguous submission, duplicate exclusion, confirmation/reorg/reconfirmation; nodeSTOPPED')


if __name__=='__main__':
    try:qualify()
    except Exception as error:
        print('FAIL group submission:',type(error).__name__,'SDK',getattr(error,'sdk_code',None))
        if type(error) is RuntimeError:print('Reason:',str(error)[:160])
        raise SystemExit(1)
