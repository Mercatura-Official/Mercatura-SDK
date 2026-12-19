#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Indispensable offline custody fixture reuses public blocks, not fresh maturity."""
from contextlib import ExitStack
import json
import time
from sdk8_core_fixture import core_fixture,durable
from sdk8_finance_context import finance_context,ready
from sdk8_live_context import ROOT
from mercatura.addresses import Address
from mercatura.transactions import SubmissionJournal
from mercatura.wallet import WalletClient
from mercatura.exchange import LocalBackupVerifier,OfflineCoreSigner,OfflineCustodyManifest
from mercatura.merchant import merchant_custody_identity

NAME='sdk8-cold-original';RESTORED='sdk8-cold-restored'


def sync_blocks(online,cold_cli):
    start=cold_cli('getblockcount')+1;end=online.cli('getblockcount')
    if start>1 and cold_cli('getblockhash',str(start-1))!=online.cli('getblockhash',str(start-1)):raise RuntimeError('offline public chain diverged')
    for height in range(start,end+1):
        block=online.cli('getblockhash',str(height))
        if cold_cli('submitblock',online.cli('getblock',block,'0')) is not None:raise RuntimeError('pinned public block import rejected')
    return max(0,end-start+1)


def main():
    started=time.monotonic()
    with finance_context() as online,core_fixture('merchant-cold') as (root,rpc,cli),ExitStack() as stack:
        ready(online)
        checkpoint=root/'custody.json';state=json.loads(checkpoint.read_text()) if checkpoint.exists() else dict(stage='INITIALIZED')
        if state['stage']=='PREPARED':raise RuntimeError('offline original fixture already prepared; reuse preserved manifest and evidence')
        durable(checkpoint,state);cli('setnetworkactive','false')
        imported=sync_blocks(online,cli)
        if cli('getblockhash','101')!=online.preparation['maturity_block']:raise RuntimeError('shared original mature chain proof missing')
        names=[v['name'] for v in cli('listwalletdir')['wallets']]
        if NAME not in names:
            state['stage']='BEFORE_COLD_CREATE';durable(checkpoint,state);cli('createwallet',NAME)
        elif NAME not in cli('listwallets'):cli('loadwallet',NAME)
        journal=stack.enter_context(SubmissionJournal(root/'cold-journal.sqlite'))
        wallet=WalletClient(rpc.for_wallet(NAME),journal)
        deadline=time.monotonic()+60
        while not wallet.readiness(mercaweave=True).ready:
            if time.monotonic()>deadline:raise RuntimeError('offline wallet background recovery not ready')
            time.sleep(.2)
        addresses=[]
        for kind in ('anchor','group'):
            operation='sdk8-cold-'+kind;label=operation
            if kind not in state:
                previous=journal.evidence(operation)
                if previous is None:address=wallet.receive(operation_id=operation,label=label,mercaweave=kind=='group',authorize=True)
                else:
                    values=wallet.rpc.call('getaddressesbylabel',[label])
                    if len(values)!=1:raise RuntimeError('original offline issuance unresolved')
                    address=Address.parse(next(iter(values)),online.network)
                    if wallet.address_info(address).get('ismine') is not True:raise RuntimeError('original offline ownership unresolved')
                    if previous['state'] not in ('COMPLETED','RECONCILED'):journal._reconcile_address_issuance(operation,wallet._operations._scope(),'getnewmercaweaveaddress' if kind=='group' else 'getnewaddress')
                state[kind]=address.text;durable(checkpoint,state)
            addresses.append(Address.parse(state[kind],online.network))
        backup=root/'restore-source.sqlite';verifier=LocalBackupVerifier(assert_local_core=True)
        if journal.evidence('sdk8-cold-restore-source') is None:wallet.backup(str(backup),operation_id='sdk8-cold-restore-source',authorize=True)
        evidence=verifier.verify(str(backup))
        names=[v['name'] for v in cli('listwalletdir')['wallets']]
        root_wallet=WalletClient(rpc,journal)
        if RESTORED not in names:
            state['stage']='BEFORE_RESTORE';durable(checkpoint,state)
            root_wallet.restore(RESTORED,str(backup),issued_ranges_reconciled=True,operation_id='sdk8-cold-restore',authorize=True)
        elif RESTORED not in cli('listwallets'):cli('loadwallet',RESTORED)
        restored=WalletClient(rpc.for_wallet(RESTORED),journal)
        prior=journal.evidence('sdk8-cold-rescan')
        if prior is None:restored.rescan(0,None,operation_id='sdk8-cold-rescan',readiness_timeout=60,authorize=True)
        elif prior['state'] not in ('COMPLETED','RECONCILED'):raise RuntimeError('original offline rescan uncertain; do not repeat')
        if not restored.readiness(mercaweave=True).ready:raise RuntimeError('actual restored offline accounting not ready')
        for address in addresses:
            if restored.address_info(address).get('ismine') is not True or online.finance_wallet.address_info(address).get('ismine') is not False:raise RuntimeError('cold ownership/online separation failed')
        state.update(stage='RESTORE_QUALIFIED',snapshot_tip=cli('getbestblockhash'),snapshot_height=cli('getblockcount'),source_backup_sha256=evidence.digest)
        durable(checkpoint,state)
        custody=merchant_custody_identity(online.identity.instance_id,'native-shop','vault')
        signer=OfflineCoreSigner(wallet,assert_offline_operator=True)
        manifest_path=root/'manifest-backup.sqlite'
        if journal.evidence('sdk8-cold-manifest-backup') is None:
            manifest=signer.export_manifest(custody,addresses[0],tuple(addresses),backup_path=str(manifest_path),recovery_test_id='sdk8-actual-original-backup-restore',operation_id='sdk8-cold-manifest-backup',authorize=True)
        else:
            manifest=OfflineCustodyManifest(custody,addresses[0],tuple(addresses),verifier.verify(str(manifest_path)).digest,
                'sdk8-actual-original-backup-restore',state['snapshot_tip'],state['snapshot_height'])
        state.update(stage='PREPARED',manifest=manifest.to_dict(),manifest_digest=manifest.digest,manifest_backup=str(manifest_path),wallet=NAME,restored_wallet=RESTORED)
        durable(checkpoint,state)
        result=dict(schema_version=1,status='PREPARED_FIXTURE_NOT_SDK8_10_ACCEPTANCE',fixture=str(root.relative_to(ROOT)),
            height=state['snapshot_height'],imported_public_blocks=imported,maturity_chain_regenerated=False,
            shared_original_maturity_block=online.preparation['maturity_block'],synthetic_keys=True,new_financial_transactions=0,
            actual_core_backup_restore_and_full_rescan=True,restored_standard_and_mercaweave_ownership=True,
            network_active=False,connections=0,manifest_digest=manifest.digest,online_wallet_has_cold_keys=False,
            physical_isolation_proven_by_sdk=False,seconds=round(time.monotonic()-started,3),nodes_state_after_context='STOPPED')
        durable(ROOT/'docs/implementation/sdk8/SDK8_COLD_FIXTURE_PREPARATION.json',result)
    print('PASS: owned offline Core fixture imported original public chain; no maturity mining; actual native backup/restore/rescan and Std/MW ownership; networkdisabled; online wallet no coldkeys; notSDK8.10acceptance')


if __name__=='__main__':main()
