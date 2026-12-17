#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Separate online/offline workers; one pair of disposable pinned Core nodes."""
import argparse
from contextlib import ExitStack
from dataclasses import replace
import json
from pathlib import Path
import subprocess
import sqlite3
import sys
import tempfile
import time
from sdk_core_model_qualify import isolated_core,ROOT
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.rpc import RPCClient,Endpoint,CookieCredentials
from mercatura.network import network_parameters
from mercatura.transactions import SubmissionJournal,TransactionClient,TransactionOutput
from mercatura.wallet import WalletClient
from mercatura.events import SQLiteEventStore
from mercatura.exchange import Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,DepositMonitor,SettlementEngine,AccountingService,LocalBackupVerifier
from mercatura.exchange.models import OperationClaim
from mercatura.exchange.treasury import (OfflineCoreSigner,OfflineCustodyManifest,ConfiguredOfflineVerifier,
    TreasuryService,TreasuryEnvelope,LiquidityPolicy,_manifest)


def write(path,value):Path(path).write_text(json.dumps(value,indent=2)+'\n')


def worker(action,config_path):
    c=json.loads(Path(config_path).read_text());root=Path(c['root']);profile=replace(network_parameters('regtest'),mercaweave_height=0)
    with RPCClient(Endpoint(profile,port=c['port']),CookieCredentials(Path(c['cookie'])),timeout=120,maximum_retries=2) as rpc,SubmissionJournal(root/'journal') as journal:
        if action.startswith('cold-'):
            if action=='cold-setup':
                WalletClient(rpc,journal).create('cold',operation_id='create',authorize=True)
                wallet=WalletClient(rpc.for_wallet('cold'),journal)
                anchor=wallet.receive(operation_id='anchor',authorize=True)
                pq=wallet.receive(operation_id='pq',authorize=True)
                mw=wallet.receive(operation_id='mw',mercaweave=True,authorize=True)
                wallet.backup(str(root/'restore-source'),operation_id='restore-backup',authorize=True)
                write(c['public_addresses'],dict(anchor=anchor.text,pq=pq.text,mw=mw.text));return
            addresses=json.loads(Path(c['public_addresses']).read_text())
            wallet=WalletClient(rpc.for_wallet('cold'),journal)
            if action=='cold-manifest':
                WalletClient(rpc,journal).restore('restored-cold',str(root/'restore-source'),issued_ranges_reconciled=True,operation_id='restore',authorize=True)
                restored=WalletClient(rpc.for_wallet('restored-cold'),journal)
                restored.rescan(0,None,operation_id='rescan',authorize=True)
                assert restored.readiness(mercaweave=True).ready
                for text in addresses.values():assert restored.address_info(Address.parse(text,profile))['ismine'] is True
                signer=OfflineCoreSigner(wallet,assert_offline_operator=True)
                values=tuple(Address.parse(addresses[k],profile) for k in ('anchor','pq','mw'))
                manifest=signer.export_manifest('vault',values[0],values,backup_path=str(root/'manifest-backup'),
                    recovery_test_id='actual-core-restore',operation_id='manifest-backup',authorize=True)
                write(c['manifest'],manifest.to_dict());return
            manifest=_manifest(json.loads(Path(c['manifest']).read_text()),profile)
            public_hot=json.loads(Path(c['public_hot']).read_text())
            signer=OfflineCoreSigner(wallet,allowed_hot_destinations=(Address.parse(public_hot['anchor'],profile),),assert_offline_operator=True)
            request=TreasuryEnvelope.from_json(Path(c['request']).read_text())
            chosen=Address.parse(addresses['pq' if action=='cold-sign-pq' else 'mw'],profile)
            artifact=signer.sign_replenishment(request,manifest,rate=FeeRate(1,1000),backup_path=str(root/'manifest-backup'),input_addresses=(chosen,),authorize=True)
            Path(c['artifact']).write_text(artifact.to_json());return
        # Online configuration intentionally has no cold cookie, RPC port, backup
        # or private wallet path. Only public handoff files enter this branch.
        assert not any(k in c for k in ('cold_cookie','cold_port','cold_backup'))
        with SQLiteExchangeStore(root/'exchange') as store:
            exchange=Exchange(ExchangeIdentity('treasury-fixture',profile),store,rpc,node_id='node')
            registry=WalletRegistry(exchange,journal)
            if action=='online-setup':
                registry.create('hot',operation_id='create',authorize=True)
                wallet=WalletClient(rpc.for_wallet('hot'),journal);anchor=wallet.receive(operation_id='anchor',authorize=True)
                registry.register('hot','hot',anchor,roles=('hot',),authorize=True)
                registry.backup('hot',str(root/'hot-backup'),operation_id='backup',authorize=True,verifier=LocalBackupVerifier(assert_local_core=True))
                write(c['public_hot'],dict(anchor=anchor.text));return
            manifest=_manifest(json.loads(Path(c['manifest']).read_text()),profile)
            verifier=ConfiguredOfflineVerifier(c['manifest_digest'],operator_id='fixture-operator',recovery_test_id='actual-core-restore',assert_offline_isolation_verified=True)
            with SQLiteEventStore(root/'events',DepositMonitor.event_identity(registry,'hot',wallet_role='hot')) as events:
                monitor=DepositMonitor(registry,'hot',events,wallet_role='hot');accounting=AccountingService(SettlementEngine(monitor))
                service=TreasuryService(registry,accounting=accounting,custody_verifier=verifier,allowed_destinations=manifest.addresses,
                    liquidity_policy=LiquidityPolicy(Amount(100),Amount(500),Amount(1000)))
                if action=='online-register':service.register_custody(manifest,authorize=True);return
                if action.startswith('online-request'):
                    operation='pq-replenish' if action.endswith('pq') else 'mw-replenish'
                    request=service.request_replenishment(operation,custody_id='vault',amount=Amount(520),fee_limits=FeeLimits(Amount(80),FeeRate(1,1)),authorize=True)
                    claim=service.claim_replenishment(operation)
                    write(root/(operation+'-claim'),dict(operation_id=claim.operation_id,token=claim.token))
                    Path(c['request']).write_text(request.to_json());return
                if action.startswith('online-import'):
                    request=TreasuryEnvelope.from_json(Path(c['request']).read_text());operation=request['operation_id']
                    cap=json.loads((root/(operation+'-claim')).read_text());claim=OperationClaim(cap['operation_id'],cap['token'])
                    artifact=TreasuryEnvelope.from_json(Path(c['artifact']).read_text())
                    service.import_replenishment(claim,artifact,authorize=True)
                    result=service.broadcast_replenishment(claim,authorize=True)
                    assert result.state=='SUBMITTED';write(c['worker_result'],dict(state=result.state,operation=operation));return
                if action=='online-cold-transfer':
                    destination=manifest.addresses[2]
                    service.authorize('cold-transfer',custody_id='vault',destination=destination,amount=Amount(200),fee_limits=FeeLimits(Amount(80),FeeRate(1,1)),authorize=True)
                    claim=service.claim('cold-transfer');service.reserve(claim);service.construct(claim)
                    service.fund(claim,rate=FeeRate(1,1000),authorize=True);service.sign(claim,authorize=True);service.validate(claim)
                    assert service.broadcast(claim,authorize=True).state=='SUBMITTED'
                    write(root/'cold-transfer-claim',dict(operation_id=claim.operation_id,token=claim.token));return
                if action.startswith('online-confirm'):
                    operation=c['confirm_operation'];cap=json.loads((root/(operation+'-claim')).read_text());claim=OperationClaim(cap['operation_id'],cap['token'])
                    assert service.reconcile(claim).state=='CONFIRMED'
                    report=accounting.reconcile();assert report.ready
                    row=store.withdrawal(exchange.identity.instance_id,operation)
                    write(c['worker_result'],dict(operation=operation,state=row['state'],fee_units=row['fee'],hot_units=report.value['actual_wallet_units'],
                        customer_credit_requests=store._db.execute('SELECT count(*) FROM ex_credit_requests').fetchone()[0],
                        cold_private_material_in_online_api=False,liquidity=service.liquidity.observe().status));return
                raise RuntimeError('unknown qualification action')


def qualify(output):
    started=time.perf_counter();progress=output.with_suffix('.progress.json');cases=[]
    def checkpoint(stage):write(progress,dict(stage=stage,completed_cases=cases,elapsed_seconds=time.perf_counter()-started))
    checkpoint('configuration preflight; expect3–6minutes for two nodes/shared chain; no capacity benchmark')
    LiquidityPolicy(Amount(100),Amount(500),Amount(1000));TreasuryEnvelope.from_json('{"units":520}')
    with isolated_core(maximum_retries=2,mercaweave=True) as (online,online_cli),isolated_core(maximum_retries=2,mercaweave=True) as (offline,offline_cli),tempfile.TemporaryDirectory(prefix='sdk413-') as directory:
        root=Path(directory);hot=root/'online';cold=root/'offline';hot.mkdir(mode=0o700);cold.mkdir(mode=0o700)
        public=dict(public_hot=str(root/'hot-public.json'),public_addresses=str(root/'custody-addresses.json'),manifest=str(root/'public-manifest.json'),
            request=str(root/'public-request.json'),artifact=str(root/'public-signed-psbt.json'),worker_result=str(root/'worker-result.json'))
        hot_c=dict(public,root=str(hot),port=online.endpoint.port,cookie=str(online.credentials.path))
        cold_c=dict(public,root=str(cold),port=offline.endpoint.port,cookie=str(offline.credentials.path))
        hot_config=root/'online-config';cold_config=root/'offline-config'
        def run(action):
            config=cold_config if action.startswith('cold-') else hot_config
            write(config,cold_c if action.startswith('cold-') else hot_c)
            r=subprocess.run([sys.executable,__file__,'--worker',action,'--config',str(config)],cwd=ROOT,capture_output=True,text=True,timeout=180)
            if r.returncode:
                output.with_suffix('.failure.log').write_text(r.stdout+r.stderr)
                if (hot/'exchange').exists():
                    with sqlite3.connect(hot/'exchange') as db:
                        rows=db.execute('SELECT operation,state,txid IS NOT NULL,submission IS NOT NULL,raw IS NOT NULL FROM ex_withdrawals ORDER BY operation LIMIT 16').fetchall()
                    write(output.with_suffix('.failure-state.json'),dict(action=action,operations=rows,scope='synthetic fixture only; captured before cleanup'))
                raise RuntimeError('treasury worker failed: '+action+'; sanitized SDK failure saved')
        def sync_blocks():
            beginning=offline_cli('getblockcount')+1;ending=online_cli('getblockcount')
            for height in range(beginning,ending+1):
                raw=online_cli('getblock',online_cli('getblockhash',str(height)),'0')
                assert offline_cli('submitblock',raw) is None
        offline_cli('setnetworkactive','false')
        online_cli('generatetoaddress','1',Address(online.endpoint.network,2,bytes(32)).text);sync_blocks()
        run('cold-setup');run('online-setup')
        with SubmissionJournal(root/'miner-journal') as journal:
            WalletClient(online,journal).create('miner',operation_id='create',authorize=True)
            miner=WalletClient(online.for_wallet('miner'),journal)
            mining=miner.receive(operation_id='mining',authorize=True);change=miner.receive(operation_id='change',authorize=True)
            checkpoint('one shared mature synthetic chain; cold node has public block data only')
            online_cli('generatetoaddress','109',mining.text,rpc_timeout=600)
            addresses=json.loads(Path(public['public_addresses']).read_text())
            outputs=tuple(TransactionOutput(Address.parse(addresses[scheme],online.endpoint.network),Amount(200)) for scheme in ('pq','mw') for _ in range(3))
            tx=TransactionClient(miner.rpc,journal);limits=FeeLimits(Amount(1000),FeeRate(1,1));rate=FeeRate(1,1000)
            funded=tx.fund(tx.construct_ordered((),outputs),change=change,rate=rate,limits=limits,operation_id='fund',authorize=True,add_inputs=True)
            signed=tx.sign(funded.transaction.raw,limits=limits,operation_id='sign',authorize=True)
            tx.broadcast(signed.transaction.raw,limits=limits,operation_id='send',authorize=True);online_cli('generatetoaddress','1',mining.text);sync_blocks()
            checkpoint('native cold wallet backup/restore verification and public manifest export')
            run('cold-manifest')
            manifest=_manifest(json.loads(Path(public['manifest']).read_text()),online.endpoint.network)
            hot_c['manifest_digest']=manifest.digest
            run('online-register')
            for scheme in ('pq','mw'):
                checkpoint('independently authorized '+scheme+' offline PSBT replenishment')
                run('online-request-'+scheme);run('cold-sign-'+scheme);run('online-import-'+scheme)
                online_cli('generatetoaddress','1',mining.text);sync_blocks()
                hot_c['confirm_operation']=scheme+'-replenish';run('online-confirm-'+scheme)
                cases.append(json.loads(Path(public['worker_result']).read_text()))
                if scheme=='pq':
                    checkpoint('explicit allowlisted hot-to-cold MercaWeave destination; no autonomous replenishment')
                    run('online-cold-transfer');online_cli('generatetoaddress','1',mining.text);sync_blocks()
                    hot_c['confirm_operation']='cold-transfer';run('online-confirm-out')
                    cases.append(json.loads(Path(public['worker_result']).read_text()))
            assert all(c['customer_credit_requests']==0 for c in cases)
    report=dict(status='PASS',elapsed_seconds=time.perf_counter()-started,cases=cases,live_core_nodes=2,
        private_cold_rpc_credentials_supplied_to_online_worker=False,offline_native_backup_restore=True,
        signing='Native Core PSBT in separate network-disabled worker; public artifacts only',
        physical_airgap_certification=False,production_isolation='Operator provisioning and deployment audit required',
        capacity_benchmark=False,core_modified=False)
    write(output,report);checkpoint('PASS; only owned nodes/datadirs cleaned')
    print('PASS:3 actual Core treasury flows; separate offline signer; exact internal accounting')


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--output',type=Path);p.add_argument('--worker');p.add_argument('--config');args=p.parse_args()
    if args.worker:worker(args.worker,args.config)
    elif args.output:qualify(args.output)
    else:p.error('--output or --worker required')
