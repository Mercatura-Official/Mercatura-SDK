#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Core PSBT conversion/enrichment/finalization with independent native custody."""
from pathlib import Path
import base64,hashlib,json,os,subprocess,sys,time
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture,BIN
from sdk7_group_live_qualify import FIXTURE,SOURCE,durable
from mercatura.crypto import NativeLibrary
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.rpc.models import hash_identifier
from mercatura.transactions.models import TransactionOutput,SpentOutput
from mercatura.transactions.psbt import StandardPSBT
from mercatura.transactions.group_psbt import GroupPSBT,prepare_group_psbt
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_selection import GroupCoinSelector
from mercatura.wallet.group_fees import GroupFeePlanner
from mercatura.wallet.group_psbt import GroupWalletPSBT
from mercatura.wallet.group_balances import GroupMonitor
from mercatura.wallet.provider import CoreBlockchainProvider,Availability


def qualify():
    start=time.monotonic();work=FIXTURE/'sdk7-psbt-live'
    if work.exists():raise RuntimeError('Existing PSBT operation requires original-only reconciliation; no replay')
    prior=json.loads((ROOT/'docs/implementation/sdk7/SDK7_11_LIVE_QUALIFICATION.json').read_text())
    if prior['status']!='PASS' or prior['final_height']!=109:raise RuntimeError('Qualified prior fixture unavailable')
    work.mkdir(mode=0o700);checkpoint=work/'checkpoint.json';state=dict(stage='INITIALIZED',source_sha256=hashlib.sha256(SOURCE.read_bytes()).hexdigest());durable(checkpoint,state)
    native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
    with core_fixture(FIXTURE,mercaweave_height=0) as (_,rpc,_):
        if rpc.call('getblockcount')!=109:raise RuntimeError('Core fixture changed')
        def control(method,params,*,wallet=None):
            if method not in ('loadwallet','converttopsbt','walletprocesspsbt','finalizepsbt','testmempoolaccept','sendrawtransaction','generatetoaddress'):raise RuntimeError('Unapproved owned node method')
            if method=='sendrawtransaction' and state['stage']!='BEFORE_SUBMISSION':raise RuntimeError('Durable submission evidence missing')
            values=[value if type(value) is str else rpc.codec.dumps(value).decode() for value in params]
            result=subprocess.run([str(BIN/'mercatura-cli'),'-regtest','-datadir='+str(FIXTURE/'node'),'-rpcport='+str(rpc.endpoint.port)]+([] if wallet is None else ['-rpcwallet='+wallet])+[method,*values],capture_output=True,timeout=600)
            if result.returncode:raise RuntimeError('Owned node method failed: '+method)
            if method=='sendrawtransaction':return hash_identifier(result.stdout.decode().strip())
            if method=='converttopsbt':return result.stdout.decode().strip()
            return rpc.codec.loads(result.stdout)
        provider=CoreBlockchainProvider(rpc,rpc.endpoint.network)
        with EncryptedWallet(WalletDatabase(FIXTURE/'sdk7-group-live/wallet.sqlite'),native) as wallet:
            wallet.unlock(b'isolated-sdk7-fixture-password');groups=GroupManager(wallet.database,wallet=wallet)
            receiving=groups.create('sdk7-live-receiving',authorize=True);change_group=groups.create('sdk7-live-change',purpose=1,authorize=True)
            destination=GroupAddressManager(groups).allocate('sdk7-12-destination',receiving,authorize=True)
            planner=GroupFeePlanner(groups);change=planner.issue_change('sdk7-12-change',change_group,authorize=True);monitor=GroupMonitor(groups,provider)
            def synchronize():
                for step in range(20000):
                    if monitor.step().complete:return step+1
                raise RuntimeError('Live scan incomplete')
            synchronize()
            original=json.loads((FIXTURE/'sdk7-group-live/checkpoint.json').read_text())
            last=prior['cases'][2]
            points=(OutPoint(original['txid'],1),OutPoint(last['txid'],0))
            plan=GroupCoinSelector(groups,provider).plan(Amount(1000),fee_rate=FeeRate(1,1000),base_size=139,maximum_fee=Amount(1000),explicit_inputs=points)
            spent=[];parents=[]
            for point in points:
                row=monitor.sync.store.output(point);evidence=provider.previous_output(point,block_hash=row.observation.block_hash)
                if evidence.availability!=Availability.PRESENT:raise RuntimeError('Trusted previous output missing')
                spent.append(SpentOutput(point,evidence.output.amount,evidence.output.script));parents.append(bytes.fromhex(evidence.transaction.raw))
            recipients=tuple(TransactionOutput(Address.parse(destination.address,wallet.identity.network),Amount(500)) for _ in range(2))
            limits=FeeLimits(Amount(1000),FeeRate(1,100));preview=planner.preview(plan,recipients,spent_outputs=tuple(spent),change=change,limits=limits)
            unsigned=bytes.fromhex(preview.prepared.transaction.raw)
            core_base=control('converttopsbt',[unsigned.hex(),False,False]);parsed=StandardPSBT.parse(core_base)
            if bytes.fromhex(parsed.unsigned.raw)!=unsigned:raise RuntimeError('Core unsigned PSBT changed')
            public=prepare_group_psbt(unsigned,tuple(parents),members=tuple(member for group in preview.prepared.groups for member in group.members))
            if 'sdk7-synthetic-faucet' not in rpc.call('listwallets'):control('loadwallet',['sdk7-synthetic-faucet',False])
            enriched=control('walletprocesspsbt',[public.encode(),False,'DEFAULT',False,False],wallet='sdk7-synthetic-faucet')
            public=public.merge(GroupPSBT.parse(enriched['psbt']))
            partial=control('finalizepsbt',[public.encode(),True])
            if partial.get('complete') is not False:raise RuntimeError('Unsigned PSBT falsely complete')
            decoded=rpc.call('decodepsbt',[public.encode()])
            if decoded['tx']['txid']!=preview.prepared.transaction.txid.value:raise RuntimeError('Core decode changed identity')
            controller=GroupWalletPSBT(groups,candidate_height=110)
            state.update(stage='BEFORE_APPROVAL',unsigned_txid=public.unsigned.txid.value,public_psbt_sha256=hashlib.sha256(base64.b64decode(public.encode())).hexdigest());durable(checkpoint,state)
            ticket=controller.approve('sdk7-12-native-psbt',public,recipients,change_indexes=(preview.prepared.change_index,),limits=limits,authorize=True)
            signed=controller.sign(ticket,authorize=True);raw=signed.finalize(native,wallet.identity.network,limits=limits,candidate_height=110)
            finalized=control('finalizepsbt',[signed.encode(),True])
            if finalized.get('complete') is not True or bytes.fromhex(finalized['hex'])!=raw:raise RuntimeError('Core/SDK finalized bytes differ')
            if control('testmempoolaccept',[[raw.hex()]])[0].get('allowed') is not True:raise RuntimeError('Core rejected independently signed PSBT transaction')
            state.update(stage='BEFORE_SUBMISSION',operation=ticket.operation,claim=ticket.claim,txid=signed.unsigned.txid.value,raw_sha256=hashlib.sha256(raw).hexdigest());durable(checkpoint,state)
            if control('sendrawtransaction',[raw.hex()])!=state['txid']:raise RuntimeError('Submission identity mismatch')
            state.update(stage='SUBMITTED');durable(checkpoint,state)
            import sqlite3
            with sqlite3.connect('file:'+str(SOURCE)+'?mode=ro',uri=True) as source:mining=source.execute('SELECT address FROM wallet_addresses ORDER BY sequence LIMIT 1').fetchone()[0]
            control('generatetoaddress',[1,mining]);synchronize();chain=rpc.call('getrawtransaction',[state['txid'],True]);balance=monitor.wallet_balances()
            if chain.get('confirmations',0)<1 or balance.confirmed!=1955 or balance.available!=1955:raise RuntimeError('Confirmed PSBT accounting incorrect')
            state.update(stage='CONFIRMED');durable(checkpoint,state)
            report=dict(schema_version=1,status='PASS',txid=state['txid'],confirmations=chain['confirmations'],core_to_sdk_unsigned_conversion=True,core_wallet_enrichment_sign_false=True,unsigned_core_finalization_complete=False,sdk_native_signature=True,core_sdk_finalized_bytes_equal=True,core_mempool_acceptance=True,repeated_recipient_units=[500,500],fee_units=6,confirmed_balance=balance.confirmed,mined_blocks=1,custody='Existing independent private wallet; no private material sent to Core. Offline role/no provider separately unit-qualified; not airgap certification.',checkpoint=str(checkpoint),source_fixture_unchanged=hashlib.sha256(SOURCE.read_bytes()).hexdigest()==state['source_sha256'],runtime_seconds=round(time.monotonic()-start,3))
            if not report['source_fixture_unchanged']:raise RuntimeError('Source fixture changed')
    report['owned_node_state']='STOPPED';durable(ROOT/'docs/implementation/sdk7/SDK7_12_CORE_PSBT_QUALIFICATION.json',report)
    print('PASS Core PSBT conversion/enrichment/finalization and confirmed native spend; owned node STOPPED')


if __name__=='__main__':
    try:qualify()
    except Exception as error:
        print('FAIL PSBT qualification:',type(error).__name__,'SDK',getattr(error,'sdk_code',None))
        if type(error) is RuntimeError:print('Reason:',str(error)[:160])
        raise SystemExit(1)
