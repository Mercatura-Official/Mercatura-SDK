#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Core->SDK offline signing->Core finalization; zero mining/broadcast."""
import argparse
import json
import os
from pathlib import Path
import time
from sdk6_core_fixture import core_fixture
from mercatura.crypto import NativeLibrary
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.addresses import Address
from mercatura.transactions.models import TransactionOutput
from mercatura.transactions.psbt import StandardPSBT
from mercatura.transactions import TransactionClient,SubmissionJournal
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer
from mercatura.wallet.selection import WalletCoinSelector
from mercatura.wallet.fees import WalletFeePlanner
from mercatura.wallet.psbt import WalletPSBT,prepare_psbt,PSBTApproval


def qualify(preparation,output,*,resume=False):
    fixture=json.loads(preparation.read_text());root=Path(fixture['fixture_root']);path=Path(fixture['wallet_path']);native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);started=time.monotonic();operation='sdk6-13-offline-psbt'
    limits=FeeLimits(Amount(1000),FeeRate(1,100));claim_file=root/'sdk6-13-ticket.json'
    if not resume:
        with core_fixture(root) as (_,rpc,cli),EncryptedWallet(WalletDatabase(path),native) as wallet:
            wallet.unlock(b'isolated-sdk6-fixture-password');provider=CoreBlockchainProvider(rpc,wallet.identity.network);planner=WalletFeePlanner(wallet)
            change=planner.issue_change('sdk6-13-change',authorize=True);monitor=WalletSynchronizer(wallet.database,provider)
            for _ in range(1000):
                if monitor.step().complete:break
            else:raise RuntimeError('preparation synchronization incomplete')
            from mercatura.wallet.storage import WalletStateStore
            existing=WalletStateStore(wallet.database).operation(operation)
            if existing is not None:raise RuntimeError('Existing original PSBT requires explicit saved-ticket continuation; do not recreate')
            with wallet.database._atomic(write=False) as db:receiving=db.execute("SELECT address FROM wallet_addresses WHERE operation='fixture-receiving'").fetchone()[0]
            recipients=tuple(TransactionOutput(Address.parse(receiving,wallet.identity.network),Amount(units)) for units in (10000,10001))
            selection=WalletCoinSelector(wallet.database,provider).plan(Amount(20001),fee_rate=FeeRate(1,1000),base_size=139,maximum_fee=Amount(1000))
            preview=planner.preview(selection,recipients,change=change,limits=limits)
            previous=tuple(bytes.fromhex(provider.transaction(row.observation.outpoint.txid,block_hash=row.observation.block_hash).transaction.raw) for row in selection.outputs)
            supplied=prepare_psbt(bytes.fromhex(preview.prepared.transaction.raw),previous)
            core_unsigned=StandardPSBT.parse(rpc._controlled_call('converttopsbt',[preview.prepared.transaction.raw,False,False]))
            original=core_unsigned.merge(supplied);rpc.call('decodepsbt',[original.encode()])
            ticket=WalletPSBT(wallet.database,wallet=wallet).approve(operation,original,recipients,change_indexes=(preview.prepared.change_index,),limits=limits,authorize=True)
            claim_file.write_text(json.dumps(ticket.__dict__)+'\n');claim_file.chmod(0o600)
        if json.loads((root/'process.json').read_text())['state']!='STOPPED':raise RuntimeError('node not stopped before offline signing')
        with EncryptedWallet(WalletDatabase(path),native) as wallet:
            wallet.unlock(b'isolated-sdk6-fixture-password');signed=WalletPSBT(wallet.database,wallet=wallet).sign(ticket,authorize=True)
            local_raw=signed.finalize(native,wallet.identity.network,limits=limits)
    else:
        ticket=PSBTApproval(**json.loads(claim_file.read_text()))
        with EncryptedWallet(WalletDatabase(path),native) as wallet:
            engine=WalletPSBT(wallet.database,wallet=wallet);op,original,*_=engine._load(ticket)
            if op.state!='SIGNED':raise RuntimeError('saved PSBT is not signed; manual original-operation recovery required')
            signed=engine.result(ticket);local_raw=signed.finalize(native,wallet.identity.network,limits=limits)
    with core_fixture(root) as (_,rpc,cli),SubmissionJournal(root/'sdk6-13-validation.sqlite') as journal:
        core=rpc._controlled_call('finalizepsbt',[signed.encode(),True])
        if core.get('complete') is not True or bytes.fromhex(core['hex'])!=local_raw:raise RuntimeError('Core finalization differs from native SDK')
        finalized_psbt=rpc._controlled_call('finalizepsbt',[signed.encode(),False])
        reparsed=original.merge(StandardPSBT.parse(finalized_psbt['psbt']))
        if reparsed.finalize(native,network=__import__('mercatura.network',fromlist=['network_parameters']).network_parameters('regtest'),limits=limits)!=local_raw:raise RuntimeError('Core finalized PSBT import differs')
        acceptance=TransactionClient(rpc,journal).test_acceptance(local_raw.hex(),limits=limits)
        if acceptance.get('allowed') is not True:raise RuntimeError('Core rejected offline signature')
        if cli('listwallets')!=[]:raise RuntimeError('Core custody used')
        record=dict(status='PASS',operation=operation,txid=signed.unsigned.txid.value,core_to_sdk=True,sdk_to_core=True,core_finalized_psbt_import=True,node_stopped_during_signing=True,core_mempool_allowed=True,serialized_bytes=len(local_raw),actual_fee_units=Amount.from_rpc(acceptance['fees']['base']).units,recipient_units=[10000,10001],core_wallets_created=0,blocks_mined=0,transactions_broadcast=0,seconds=round(time.monotonic()-started,3))
    record['owned_node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n');print('PASS Core PSBT conversion, independent offline signing without node, Core/native finalization parity and actual Core acceptance; no mining/broadcast')


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--preparation',type=Path,required=True);p.add_argument('--output',type=Path,required=True);p.add_argument('--resume-signed',action='store_true');a=p.parse_args();qualify(a.preparation,a.output,resume=a.resume_signed)
