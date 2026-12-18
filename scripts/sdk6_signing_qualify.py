#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""One explicit synthetic native spend on the owned fixture; never automatic retry."""
import argparse
from dataclasses import replace
import hashlib
import json
import os
from pathlib import Path
import time
from sdk6_core_fixture import core_fixture
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.transactions.models import TransactionOutput,SpentOutput
from mercatura.transactions import TransactionClient,SubmissionJournal
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.wallet.addresses import WalletAddress
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.wallet.selection import WalletCoinSelector
from mercatura.wallet.fees import WalletFeePlanner
from mercatura.wallet.signing import StandardWalletSigner


def durable(path,value):
    payload=json.dumps(value,sort_keys=True).encode('ascii');fd=os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW,0o600)
    with os.fdopen(fd,'wb') as stream:stream.write(payload);stream.flush();os.fsync(stream.fileno())
    directory=os.open(path.parent,os.O_RDONLY|os.O_DIRECTORY)
    try:os.fsync(directory)
    finally:os.close(directory)


def qualify(preparation,change_evidence,output):
    fixture=json.loads(preparation.read_text());previous_change=json.loads(change_evidence.read_text());started=time.monotonic();native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);operation='sdk6-12-live-standard'
    with core_fixture(fixture['fixture_root']) as (root,rpc,cli),EncryptedWallet(WalletDatabase(Path(fixture['wallet_path'])),native) as wallet,SubmissionJournal(Path(fixture['fixture_root'])/'sdk6-12-validation.sqlite') as validation_journal:
        wallet.unlock(b'isolated-sdk6-fixture-password');provider=CoreBlockchainProvider(rpc,wallet.identity.network);monitor=WalletSynchronizer(wallet.database,provider)
        if (root/'sdk6-12-submission-intent.json').exists():raise RuntimeError('Existing submission intent requires original-operation reconciliation; no automatic rerun')
        from mercatura.wallet.storage import WalletStateStore
        existing=WalletStateStore(wallet.database).operation(operation)
        if existing is not None and existing.state!='SIGNED':raise RuntimeError('Existing operation requires explicit continuation; do not recreate it')
        for _ in range(1000):
            if monitor.step().complete:break
        else:raise RuntimeError('wallet synchronization incomplete')
        planner=WalletFeePlanner(wallet);change=planner.issue_change(previous_change['change_operation'],authorize=True)
        with wallet.database._atomic(write=False) as db:receiving=WalletAddress(*db.execute("SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM wallet_addresses WHERE operation='fixture-receiving'").fetchone())
        destination=Address.parse(receiving.address,wallet.identity.network);recipients=tuple(TransactionOutput(destination,Amount(units)) for units in (10000,10000,10001));target=Amount(30001)
        signer=StandardWalletSigner(wallet,provider)
        if existing is None:
            selection=WalletCoinSelector(wallet.database,provider).plan(target,fee_rate=FeeRate(1,1000),base_size=182,maximum_fee=Amount(1000))
            preview=planner.preview(selection,recipients,change=change,limits=FeeLimits(Amount(1000),FeeRate(1,100)))
            ticket=signer.approve(operation,preview,authorize=True);signed=signer.sign(operation,claim=ticket.claim,authorize=True)
        else:
            # Read-only continuation of the exact durable signature created before
            # a local validation guard stopped the first run. Never re-sign.
            ticket=WalletCoinSelector(wallet.database,provider).reservation(operation,claim=existing.claim)
            construction=signer.signing.construction(operation,claim=existing.claim)
            preview=signer._preview_from_request(construction);selection=preview.selection
            signed=signer.evidence(operation,claim=existing.claim)
        validation=TransactionClient(rpc,validation_journal)
        transaction=decode_transaction(signed.raw)
        if signer.evidence(operation,claim=ticket.claim).raw!=signed.raw:raise RuntimeError('signed evidence not durable')
        accepted=validation.test_acceptance(signed.raw.hex(),limits=preview.limits)
        if accepted.get('allowed') is not True:raise RuntimeError('Core rejected native Standard PQ: '+str(accepted.get('reject-reason','unknown'))[:200])
        if Amount.from_rpc(accepted['fees']['base'])!=signed.encoded_fee:raise RuntimeError('Core final actual fee mismatch')
        row=selection.outputs[0];point=row.observation.outpoint
        observed=provider.unspent(point);spent=(SpentOutput(point,observed.amount,observed.script_pub_key.raw),)
        if len(transaction.inputs)!=1:raise RuntimeError('expected one-input synthetic fixture')
        negatives={};stack=transaction.inputs[0].witness
        bad=bytearray(stack[0]);bad[-1]^=1;negatives['corrupt_signature']=serialize_transaction(transaction,witnesses=((bytes(bad),stack[1]),))
        with signer._owned_key(row.observation.address_sequence,observed.script_pub_key.raw) as (secret,public):
            for label,network,values,context in [('wrong_genesis',network_parameters('testnet'),spent,STANDARD_CONTEXT),('wrong_amount',wallet.identity.network,(replace(spent[0],amount=Amount(spent[0].amount.units+1)),),STANDARD_CONTEXT),('wrong_context',wallet.identity.network,spent,STANDARD_CONTEXT+b'\0')]:
                digest=standard_auth_digest(native,network,preview.prepared.transaction,values,0);signature=secret.sign(digest,context=context);negatives[label]=serialize_transaction(transaction,witnesses=((signature,public.export()),))
        altered=list(transaction.outputs);altered[0]=replace(altered[0],amount=Amount(10001));altered[2]=replace(altered[2],amount=Amount(10000));negatives['changed_payout_mapping']=serialize_transaction(replace(transaction,outputs=tuple(altered)))
        for label,raw in negatives.items():
            result=validation.test_acceptance(raw.hex(),limits=preview.limits)
            if result.get('allowed') is not False:raise RuntimeError('Core accepted negative authorization context: '+label)
        durable(root/'sdk6-12-submission-intent.json',dict(operation=operation,claim=ticket.claim,txid=signed.txid,wtxid=signed.wtxid,signed_sha256=hashlib.sha256(signed.raw).hexdigest(),scope='EXPLICIT_SYNTHETIC_QUALIFICATION_ONLY',state='SUBMISSION_INTENT'))
        # Owner-authorized laboratory submission only. Production native submit
        # and ambiguous recovery remain SDK6.14; no generic retry or recreation.
        try:submitted=cli('sendrawtransaction',signed.raw.hex(),rpc_timeout=30)
        except Exception:raise RuntimeError('Ambiguous lab submission; reconcile retained original evidence, never recreate/retry') from None
        if submitted!=signed.txid:raise RuntimeError('submission identity mismatch; original evidence retained')
        durable(root/'sdk6-12-submission-result.json',dict(txid=submitted,state='SUBMITTED'))
        cli('generatetoaddress','1',receiving.address,rpc_timeout=180)
        for steps in range(1,1001):
            if monitor.step().complete:break
        else:raise RuntimeError('post-spend wallet accounting incomplete')
        confirmed=provider.transaction(signed.txid)
        if confirmed.transaction is None or confirmed.transaction.additional_fields.get('confirmations',0)<1:raise RuntimeError('independently signed transaction not confirmed')
        balance=monitor.balances()
        if not balance.complete_at_anchor or balance.unknown or balance.reserved or WalletStateStore(wallet.database).output(point).observation.state!='SPENT':raise RuntimeError('post-spend wallet state inconsistent')
        if cli('listwallets')!=[]:raise RuntimeError('unexpected Core private custody')
        record=dict(status='PASS',operation=operation,txid=signed.txid,wtxid=signed.wtxid,serialized_bytes=len(signed.raw),weight=transaction.metrics.weight,actual_fee_units=signed.encoded_fee.units,recipient_units=[10000,10000,10001],recipient_indexes=list(preview.prepared.recipient_indexes),change_units=preview.change.amount.units,negative_contexts_rejected=list(negatives),confirmation_count=confirmed.transaction.additional_fields['confirmations'],post_spend_confirmed_units=balance.confirmed,post_spend_available_units=balance.available,post_spend_height=balance.height,blocks_mined=1,core_wallets_created=0,private_material_sent_to_core=False,submission_evidence_before_broadcast=True,scope='Live independent signing/validation and explicit laboratory submission; production SDK6.14 API not yet accepted',seconds=round(time.monotonic()-started,3))
        durable(root/'sdk6-12-confirmation-result.json',dict(txid=signed.txid,state='CONFIRMED',height=balance.height))
    record['owned_node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n');print('PASS independent native signing/Core acceptance/confirmation;5 negative contexts rejected; durable evidence; zero Core wallets')


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--preparation',type=Path,required=True);p.add_argument('--change-evidence',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args();qualify(a.preparation,a.change_evidence,a.output)
