#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""SDK6 integrated live qualification using restored owned custody and existing funds."""
from pathlib import Path
import argparse,hashlib,json,os,runpy,sys,time
from unittest.mock import patch
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture
from mercatura.crypto import NativeLibrary
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.network import network_parameters
from mercatura.transactions.models import TransactionOutput
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.journal import SubmissionJournal
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.wallet.fees import WalletFeePlanner
from mercatura.wallet.submission import WalletSubmitter
from mercatura.errors import MercaturaError,FinancialSafetyError


def finish(monitor):
    for _ in range(5000):
        if monitor.step().complete:return monitor.balances()
    raise RuntimeError('bounded live synchronization incomplete')


def qualify(output):
    root=Path('/tmp/mercatura-sdk6-wallet-live-k6zy1slf');active=root/'sdk6-15-full-restored-v3';receipt=root/'sdk6-17-operation-checkpoint.json'
    if receipt.exists():raise RuntimeError('Saved original SDK6.17 operations exist; investigate/reconcile originals, never rerun financial preparation')
    native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);functions=runpy.run_path(str(ROOT/'examples/python_independent_payment.py'),run_name='sdk6_live_contract');started=time.monotonic();state=dict(status='IN_PROGRESS',operations=[]);send_calls=0
    def save():receipt.write_text(json.dumps(state,indent=2)+'\n');receipt.chmod(0o600)
    with core_fixture(root) as (_,rpc,cli),EncryptedWallet(WalletDatabase(active/'wallet.sqlite'),native) as wallet,SubmissionJournal(active/'journal.sqlite') as journal:
        wallet.unlock(b'isolated-sdk6-backup-password');provider=CoreBlockchainProvider(rpc,wallet.identity.network);monitor=WalletSynchronizer(wallet.database,provider);before=finish(monitor)
        if not before.complete_at_anchor:raise RuntimeError('restored custody not financially ready')
        height=cli('getblockcount');network=wallet.identity.network
        with wallet.database._atomic(write=False) as db:
            receiving=db.execute("SELECT address,script FROM wallet_addresses WHERE operation='fixture-receiving'").fetchone()
        address=Address.parse(receiving[0],network);mixed=Address(network,3,bytes.fromhex('22'*32))
        if rpc.call('validateaddress',[mixed.text]).get('isvalid') is not True:raise RuntimeError('Core rejected supported MercaWeave destination')
        wallet_id=wallet.identity.wallet_id;state.update(wallet_id=wallet_id,height_before=height,total_before=before.confirmed+before.unconfirmed+before.immature);save()
        fee_total=0;mixed_units=0
        for kind,recipients in [('repeated',(TransactionOutput(address,Amount(10000)),TransactionOutput(address,Amount(10001)))),('mixed',(TransactionOutput(address,Amount(10002)),TransactionOutput(mixed,Amount(10003))))]:
            operation='sdk6-17-'+kind
            if WalletSubmitter(wallet.database,provider,journal).store.operation(operation) is not None:raise RuntimeError('Original operation identity already exists; no recreation')
            change=WalletFeePlanner(wallet).issue_change(operation+'-change',authorize=True);finish(monitor);limits=FeeLimits(Amount(1000),FeeRate(1,100))
            preview=functions['prepare_payment'](wallet,provider,recipients,change,limits);ticket,signed=functions['sign_payment'](wallet,provider,operation,preview,authorize=True)
            decoded=decode_transaction(signed.raw)
            if [(item.amount,item.script) for item in decoded.outputs if item.index!=preview.prepared.change_index]!=[(item.amount,item.address.script_pub_key) for item in recipients]:raise RuntimeError('recipient/change mapping changed')
            entry=dict(operation=operation,claim=ticket.claim,txid=signed.txid,wtxid=signed.wtxid,raw_sha256=hashlib.sha256(signed.raw).hexdigest(),fee_units=signed.encoded_fee.units,serialized_bytes=len(signed.raw),recipient_indexes=list(preview.prepared.recipient_indexes),state='SIGNED');state['operations'].append(entry);save()
            submitter=WalletSubmitter(wallet.database,provider,journal)
            if kind=='repeated':
                original=rpc._controlled_call
                def accepted_then_lost(method,params,**kwargs):
                    nonlocal send_calls
                    result=original(method,params,**kwargs)
                    if method=='sendrawtransaction':
                        send_calls+=1;entry['remote_accepted_original']=result;save();raise ConnectionError('synthetic response loss after actual remote acceptance')
                    return result
                with patch.object(rpc,'_controlled_call',side_effect=accepted_then_lost):
                    try:submitter.broadcast(operation,claim=ticket.claim,authorize=True)
                    except FinancialSafetyError as error:
                        if error.sdk_code!=8008:raise
                    else:raise RuntimeError('ambiguous response not held')
                if submitter.store.operation(operation).state!='AMBIGUOUS' or not journal.has_unresolved():raise RuntimeError('ambiguous execution lacked durable holds')
                observed=submitter.reconcile(operation,claim=ticket.claim)
                if observed.state!='SUBMITTED' or journal.has_unresolved():raise RuntimeError('original actual submission not reconciled')
                entry['actual_post_execution_response_loss_reconciled']=True
            else:
                acceptance=submitter.client.test_acceptance(signed.raw.hex(),limits=limits)
                if acceptance.get('allowed') is not False or acceptance.get('reject-reason')!='mercaweave-inactive':raise RuntimeError('unexpected default-profile mixed-candidate policy')
                entry['default_profile_reject']='mercaweave-inactive'
            if kind=='repeated':
                try:submitter.broadcast(operation,claim=ticket.claim,authorize=True)
                except MercaturaError:entry['duplicate_rejected']=True
                else:raise RuntimeError('duplicate execution allowed')
                entry['state']='SUBMITTED'
            else:entry['state']='SIGNED'
            save();finish(monitor)
        if send_calls!=1:raise RuntimeError('unexpected original submission count')
        state['preparation_complete']=True;save()
    # Configuration-specific output policy is qualified in a separate owned clone.
    # The source wallet/profile and both original signed transactions stay unchanged.
    from sdk6_mercaweave_destination_qualify import qualify as qualify_destination
    qualify_destination()
    resume_default_profile(output)



def resume_default_profile(output):
    """Finish saved default-profile work; never resubmit or re-sign either original."""
    root=Path('/tmp/mercatura-sdk6-wallet-live-k6zy1slf');active=root/'sdk6-15-full-restored-v3';receipt=root/'sdk6-17-operation-checkpoint.json';state=json.loads(receipt.read_text());started=time.monotonic()
    mixed_proof=json.loads((ROOT/'docs/implementation/sdk6/SDK6_17_MERCAWEAVE_DESTINATION.json').read_text())
    if mixed_proof['status']!='PASS' or state.get('mining_intent'):raise RuntimeError('saved qualification requires explicit original evidence investigation')
    native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
    with core_fixture(root) as (_,rpc,cli),EncryptedWallet(WalletDatabase(active/'wallet.sqlite'),native) as wallet,SubmissionJournal(active/'journal.sqlite') as journal:
        provider=CoreBlockchainProvider(rpc,wallet.identity.network);monitor=WalletSynchronizer(wallet.database,provider);submitter=WalletSubmitter(wallet.database,provider,journal)
        if len(state['operations'])!=2 or wallet.identity.wallet_id!=state['wallet_id']:raise RuntimeError('saved operation scope changed')
        repeated,mixed=state['operations']
        for entry in state['operations']:
            held=submitter.store.signed_evidence(entry['operation'])
            if held is None or held[0]!=entry['txid'] or held[2]!=entry['raw_sha256']:raise RuntimeError('original signed evidence changed')
        if mixed['operation']!='sdk6-17-mixed' or submitter.store.operation(mixed['operation']).state!='SIGNED' or mixed_proof['source_signed_txid']!=mixed['txid']:raise RuntimeError('mixed original state changed')
        with wallet.database._atomic(write=False) as db:
            if db.execute('SELECT 1 FROM wallet_submissions s JOIN wallet_operations o ON o.sequence=s.operation_sequence WHERE o.operation=?',(mixed['operation'],)).fetchone():raise RuntimeError('mixed original has submission intent; no safe default continuation')
            receiving=db.execute("SELECT address,script FROM wallet_addresses WHERE operation='fixture-receiving'").fetchone()
        observed=submitter.reconcile(repeated['operation'],claim=repeated['claim'])
        if observed.state!='SUBMITTED':raise RuntimeError('original repeated payment not in mempool')
        fee=repeated['fee_units'];address=Address.parse(receiving[0],wallet.identity.network)
        state['mining_intent']=True;receipt.write_text(json.dumps(state,indent=2)+'\n')
        blocks=cli('generatetoaddress','1',address.text,rpc_timeout=180);coinbase=provider.block(blocks[0]).transaction(0);reward=sum(row.amount.units for row in coinbase.outputs if row.script==address.script_pub_key)
        after=finish(monitor)
        if after.confirmed+after.unconfirmed+after.immature!=state['total_before']-fee+reward:raise RuntimeError('exact default-profile accounting mismatch')
        if submitter.reconcile(repeated['operation'],claim=repeated['claim']).state!='CONFIRMED':raise RuntimeError('original confirmation absent')
        watch_path=root/'sdk6-17-watch.sqlite'
        if watch_path.exists():raise RuntimeError('existing watch fixture requires saved-evidence continuation')
        with WalletSession.create(WalletKind.WATCH_ONLY,wallet.identity.network) as session,WalletDatabase(watch_path,identity=session.identity) as watch:
            manager=AddressManager(watch)
            with wallet.database._atomic(write=False) as db:records=tuple(db.execute('SELECT record_id,address FROM wallet_addresses ORDER BY sequence LIMIT 1001'))
            if len(records)>1000:raise RuntimeError('small fixture budget exceeded')
            for record_id,text in records:manager.watch('mirror-'+record_id,Address.parse(text,wallet.identity.network),authorize=True)
            watched=finish(WalletSynchronizer(watch,provider))
            if watch.vault() is not None or watched.confirmed!=after.confirmed or watched.immature!=after.immature:raise RuntimeError('watch authority/accounting mismatch')
        cli('invalidateblock',blocks[0]);loss=submitter.reconcile(repeated['operation'],claim=repeated['claim'])
        if loss.state=='CONFIRMED':raise RuntimeError('confirmation loss absent')
        progress=monitor.step()
        if progress.complete or monitor.balances().available is not None:raise RuntimeError('reorganization did not close financial readiness')
        cli('reconsiderblock',blocks[0]);finish(monitor)
        if submitter.reconcile(repeated['operation'],claim=repeated['claim']).state!='CONFIRMED':raise RuntimeError('original confirmation not restored')
        final=monitor.balances()
        if not final.complete_at_anchor or final.confirmed!=after.confirmed or final.immature!=after.immature or cli('listwallets')!=[]:raise RuntimeError('final accounting/readiness/custody mismatch')
        mixed.update(state='SIGNED_NOT_SUBMITTED',default_profile_reject='mercaweave-inactive',activated_profile_validation='SDK6_17_MERCAWEAVE_DESTINATION.json',reservation_retained=True)
        repeated['state']='CONFIRMED'
        state.update(status='PASS',scope='Actual original repeated-destination submission/confirmation/reorg on default regtest; exact retained mixed candidate accepted in separately activated supported regtest clone',height_after=cli('getblockcount'),send_calls=1,blocks_mined=1,core_wallets_created=0,private_provider_material=False,active_wallet_from_authenticated_restore=True,watch_only_exact_accounting=True,repeated_destination_outputs_preserved=True,mixed_standard_mercaweave_recipients='VALIDATED_ACTIVE_PROFILE_NOT_BROADCAST',independent_mercaweave_inputs=False,fees_units=fee,confirmation_loss_states=[loss.state],reorganization_recovery=True,final_balances=final.__dict__,seconds_saved_original_continuation=round(time.monotonic()-started,3))
        receipt.write_text(json.dumps(state,indent=2)+'\n')
    state['owned_node_state']='STOPPED';output.write_text(json.dumps(state,indent=2)+'\n');print('PASS saved original confirmed/watch/reorg; exact mixed candidate activated-profile Core validation; no signature recreation or resubmission')


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--output',type=Path,required=True);p.add_argument('--resume-default-original',action='store_true');a=p.parse_args();(resume_default_profile if a.resume_default_original else qualify)(a.output)
