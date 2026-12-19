#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Three owned regtest cases reusing SDK7 custody/chain; no new faucet or seed export."""
from pathlib import Path
import hashlib,json,os,subprocess,sys,time
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture,BIN
from sdk7_group_live_qualify import durable,FIXTURE,SOURCE
from mercatura.crypto import NativeLibrary
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.rpc.models import hash_identifier
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_balances import GroupMonitor
from mercatura.wallet.group_selection import GroupCoinSelector,GroupSelectionPolicy
from mercatura.wallet.group_fees import GroupFeePlanner,compare_group_costs,verify_grouped_fees
from mercatura.wallet.group_signing import GroupWalletSigner
from mercatura.wallet.provider import CoreBlockchainProvider,Availability
from mercatura.transactions.models import TransactionOutput,SpentOutput
from mercatura.transactions.wire import decode_transaction


def qualify():
    start=time.monotonic();work=FIXTURE/'sdk7-mixed-live'
    if work.exists():raise RuntimeError('Existing live operation checkpoint: reconcile recorded originals, never blindly replay')
    prior=json.loads((FIXTURE/'sdk7-group-live/checkpoint.json').read_text())
    if prior.get('stage')!='CONFIRMED':raise RuntimeError('Original grouped fixture unresolved')
    source_sha=hashlib.sha256(SOURCE.read_bytes()).hexdigest();native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
    work.mkdir(mode=0o700);checkpoint=work/'checkpoint.json';state=dict(stage='INITIALIZED',original_grouped_txid=prior['txid'],source_sha256=source_sha,completed=[])
    durable(checkpoint,state)
    with core_fixture(FIXTURE,mercaweave_height=0) as (_,rpc,_):
        if rpc.call('getblockcount')!=106:raise RuntimeError('Fixture moved beyond qualified starting height')
        provider=CoreBlockchainProvider(rpc,rpc.endpoint.network)
        with EncryptedWallet(WalletDatabase(FIXTURE/'sdk7-group-live/wallet.sqlite'),native) as wallet:
            if wallet.identity.network!=provider.network:raise RuntimeError('Wallet/node identity mismatch')
            wallet.unlock(b'isolated-sdk7-fixture-password');groups=GroupManager(wallet.database,wallet=wallet)
            receiving=groups.create('sdk7-live-receiving',authorize=True);change_group=groups.create('sdk7-live-change',purpose=1,authorize=True)
            addresses=GroupAddressManager(groups);mw=addresses.allocate('sdk7-mixed-destination',receiving,authorize=True)
            standard=AddressManager(wallet.database,wallet=wallet).allocate('sdk7-mixed-standard')
            monitor=GroupMonitor(groups,provider);planner=GroupFeePlanner(groups)
            with __import__('sqlite3').connect('file:'+str(SOURCE)+'?mode=ro',uri=True) as db:mining=db.execute('SELECT address FROM wallet_addresses ORDER BY sequence LIMIT 1').fetchone()[0]
            def control(method,params):
                if method not in ('testmempoolaccept','sendrawtransaction','generatetoaddress'):raise RuntimeError('Unapproved owned test-node operation')
                if method=='sendrawtransaction' and state['stage']!='BEFORE_SUBMISSION':raise RuntimeError('Durable submission evidence missing')
                arguments=[item if type(item) is str else rpc.codec.dumps(item).decode() for item in params]
                result=subprocess.run([str(BIN/'mercatura-cli'),'-regtest','-datadir='+str(FIXTURE/'node'),'-rpcport='+str(rpc.endpoint.port),method,*arguments],capture_output=True,timeout=600)
                if result.returncode:raise RuntimeError('Owned test-node operation failed: '+method)
                return hash_identifier(result.stdout.decode().strip()) if method=='sendrawtransaction' else rpc.codec.loads(result.stdout)
            def synchronize():
                for step in range(20000):
                    if monitor.step().complete:return step+1
                raise RuntimeError('Bounded live scan incomplete')
            def run_case(name,points,recipients,policy):
                change=planner.issue_change('sdk7-11-change-'+name,change_group,authorize=True)
                synchronize();target=Amount(sum(output.amount.units for output in recipients))
                plan=GroupCoinSelector(groups,provider,policy=policy).plan(target,fee_rate=FeeRate(1,1000),base_size=10+43*(len(recipients)+1),maximum_fee=Amount(1000),explicit_inputs=points)
                spent=[]
                for point in points:
                    row=monitor.sync.store.output(point)
                    if row is None:raise RuntimeError('Required owned input not recognized')
                    previous=provider.previous_output(point,block_hash=row.observation.block_hash)
                    if previous.availability!=Availability.PRESENT:raise RuntimeError('Trusted previous output unavailable')
                    spent.append(SpentOutput(point,previous.output.amount,previous.output.script))
                preview=planner.preview(plan,recipients,spent_outputs=tuple(spent),change=change,limits=FeeLimits(Amount(1000),FeeRate(1,100)))
                signer=GroupWalletSigner(groups,provider,selection_policy=policy);operation='sdk7-11-'+name
                state.update(stage='BEFORE_APPROVAL',operation=operation,inputs=[dict(txid=p.txid,vout=p.index) for p in points]);durable(checkpoint,state)
                ticket=signer.approve(operation,preview,authorize=True);signed=signer.sign(operation,claim=ticket.claim,authorize=True)
                if verify_grouped_fees(preview,signed.raw)!=signed.encoded_fee:raise RuntimeError('Final fee mismatch')
                accepted=control('testmempoolaccept',[[signed.raw.hex()]])
                if len(accepted)!=1 or accepted[0].get('allowed') is not True:raise RuntimeError('Core did not accept '+name)
                quote=compare_group_costs(preview.prepared,plan.rate,observed_raw=signed.raw)
                decoded=decode_transaction(signed.raw)
                state.update(stage='BEFORE_SUBMISSION',operation=operation,claim=ticket.claim,txid=signed.txid,raw_sha256=hashlib.sha256(signed.raw).hexdigest());durable(checkpoint,state)
                if control('sendrawtransaction',[signed.raw.hex()])!=signed.txid:raise RuntimeError('Submission identity mismatch')
                state.update(stage='SUBMITTED');durable(checkpoint,state)
                control('generatetoaddress',[1,mining]);synchronize()
                chain=rpc.call('getrawtransaction',[signed.txid,True])
                if chain.get('confirmations',0)<1:raise RuntimeError('Required confirmation missing')
                row=dict(name=name,operation=operation,txid=signed.txid,confirmations=chain['confirmations'],inputs=len(points),grouped_inputs=len(plan.group_inputs),groups=quote.grouped.group_count,signatures=quote.grouped.signature_count,fee_units=signed.encoded_fee.units,bytes=quote.grouped.metrics.serialized,weight=quote.grouped.metrics.weight,verification_cost=quote.grouped.metrics.sigop_cost,recipient_units=[output.amount.units for output in recipients],remaining_confirmed=monitor.wallet_balances().confirmed)
                state['completed'].append(row);state.update(stage='CONFIRMED');durable(checkpoint,state)
                return decoded,preview
            synchronize()
            old=rpc.call('getrawtransaction',[prior['txid'],True]);old_decoded=decode_transaction(bytes.fromhex(old['hex']))
            first=OutPoint(prior['txid'],0);second=OutPoint(prior['txid'],2)
            if old_decoded.outputs[0].amount.units!=750 or old_decoded.outputs[2].amount.units!=494:raise RuntimeError('Original output mapping changed')
            targets=(TransactionOutput(Address.parse(standard.address,wallet.identity.network),Amount(600)),TransactionOutput(Address.parse(mw.address,wallet.identity.network),Amount(600)))
            a,a_preview=run_case('two-groups',(first,second),targets,GroupSelectionPolicy())
            if len(a_preview.prepared.groups)!=2:raise RuntimeError('Two-group case collapsed authorities')
            standard_point=OutPoint(a.txid.value,a_preview.prepared.recipient_indexes[0]);group_point=OutPoint(a.txid.value,a_preview.prepared.recipient_indexes[1])
            repeated=tuple(TransactionOutput(Address.parse(standard.address,wallet.identity.network),Amount(500)) for _ in range(2))
            b,b_preview=run_case('mixed',(standard_point,group_point),repeated,GroupSelectionPolicy())
            if len(b_preview.selection.group_inputs)!=1 or b_preview.prepared.groups[0].anchor!=1:raise RuntimeError('Mixed authority layout incorrect')
            points=tuple(OutPoint(b.txid.value,index) for index in b_preview.prepared.recipient_indexes)
            c,c_preview=run_case('standard-only',points,(TransactionOutput(Address.parse(mw.address,wallet.identity.network),Amount(800)),),GroupSelectionPolicy(strategy='standard_only'))
            if c_preview.selection.group_inputs:raise RuntimeError('Standard-only policy overridden')
            fees=sum(case['fee_units'] for case in state['completed']);balance=monitor.wallet_balances()
            if balance.available!=1994-fees or balance.confirmed!=balance.available:raise RuntimeError('Unified financial accounting mismatch')
            report=dict(schema_version=1,status='PASS',cases=state['completed'],final_height=rpc.call('getblockcount'),confirmed_balance=balance.confirmed,mined_blocks=3,private_material_sent_to_core=False,source_fixture_unchanged=hashlib.sha256(SOURCE.read_bytes()).hexdigest()==source_sha,checkpoint=str(checkpoint),runtime_seconds=round(time.monotonic()-start,3))
            if not report['source_fixture_unchanged']:raise RuntimeError('Source fixture changed')
    report['owned_node_state']='STOPPED';durable(ROOT/'docs/implementation/sdk7/SDK7_11_LIVE_QUALIFICATION.json',report)
    print('PASS Core-confirmed two-group/mixed/Standard-only spending, exact accounting; owned node STOPPED')


if __name__=='__main__':
    try:qualify()
    except Exception as error:
        print('FAIL live qualification:',type(error).__name__,'SDK',getattr(error,'sdk_code',None))
        if type(error) is RuntimeError:print('Reason:',str(error)[:160])
        raise SystemExit(1)
