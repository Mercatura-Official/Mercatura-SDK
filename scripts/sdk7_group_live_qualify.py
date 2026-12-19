#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Small owned activated-regtest spend; refuses blind replay of financial stages.

Core faucet custody uses ONLY a disposable accepted SDK6 fixture seed. New SDK7
group/private material is never exported or passed to the blockchain provider.
"""
from pathlib import Path
from decimal import Decimal
import hashlib,json,os,sqlite3,sys,time,subprocess
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from sdk6_core_fixture import core_fixture,BIN
from mercatura.crypto import NativeLibrary
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,SpentOutput
from mercatura.transactions.ordered import ordered_unsigned
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.group_authorization import verify_grouped
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.recovery import export_seed_record
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_balances import GroupMonitor
from mercatura.wallet.group_selection import GroupCoinSelector
from mercatura.wallet.group_fees import GroupFeePlanner,compare_group_costs,verify_grouped_fees
from mercatura.wallet.group_signing import GroupWalletSigner
from mercatura.wallet.provider import CoreBlockchainProvider,Availability

FIXTURE=Path('/tmp/mercatura-sdk6-wallet-live-mw-2xklhd9r')
SOURCE=Path('/tmp/mercatura-sdk6-wallet-live-k6zy1slf/sdk6-15-full-restored-v3/wallet.sqlite')


def durable(path,value):
    raw=json.dumps(value,sort_keys=True,indent=2).encode('ascii')+b'\n';temporary=path.with_suffix('.writing')
    descriptor=os.open(temporary,os.O_CREAT|os.O_EXCL|os.O_WRONLY|os.O_NOFOLLOW,0o600)
    try:
        with os.fdopen(descriptor,'wb') as stream:stream.write(raw);stream.flush();os.fsync(stream.fileno())
        os.replace(temporary,path)
        parent=os.open(path.parent,os.O_RDONLY|os.O_DIRECTORY)
        try:os.fsync(parent)
        finally:os.close(parent)
    finally:
        if temporary.exists():temporary.unlink()


def qualify(resume_pre_mutation=False,resume_faucet=False):
    start=time.monotonic();work=FIXTURE/'sdk7-group-live'
    if work.exists():
        existing=json.loads((work/'checkpoint.json').read_text())
        pre=resume_pre_mutation and existing.get('stage')=='INITIALIZED' and {path.name for path in work.iterdir()}=={'checkpoint.json'}
        faucet=resume_faucet and existing.get('stage')=='BEFORE_FAUCET_SUBMISSION' and type(existing.get('faucet_txid')) is str and (work/'wallet.sqlite').is_file()
        if not (pre or faucet):raise RuntimeError('Existing SDK7 live checkpoint: reconcile ORIGINAL recorded transactions before any rerun')
    # Validate all fixed prerequisites before starting an owned node or mining.
    if not SOURCE.is_file() or SOURCE.is_symlink():raise RuntimeError('Disposable source fixture missing')
    source_hash=hashlib.sha256(SOURCE.read_bytes()).hexdigest();native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
    if work.exists() and existing.get('source_sha256')!=source_hash:raise RuntimeError('Source fixture changed since checkpoint')
    with sqlite3.connect('file:'+str(SOURCE)+'?mode=ro',uri=True) as source:
        candidates=source.execute("SELECT txid,vout,height FROM wallet_outputs WHERE coinbase=1 AND state='CONFIRMED' AND height<=6 ORDER BY height").fetchall()
        excluded=set(source.execute('SELECT o.txid,o.vout FROM wallet_outputs o JOIN wallet_reservations r ON r.output_sequence=o.sequence WHERE r.active=1'))
        excluded.update(source.execute('SELECT txid,vout FROM wallet_psbt_reservations WHERE active=1'))
        mining=source.execute('SELECT address FROM wallet_addresses ORDER BY sequence LIMIT 1').fetchone()[0]
    candidates=[row for row in candidates if row[:2] not in excluded]
    if not candidates:raise RuntimeError('No qualified unreserved synthetic faucet candidate')
    if not work.exists():work.mkdir(mode=0o700)
    checkpoint=work/'checkpoint.json';state=existing if resume_faucet else dict(stage='INITIALIZED',source_sha256=source_hash,fixture=str(FIXTURE),mutations='EXPLICIT_SYNTHETIC_REGTEST_ONLY',sdk7_private_exported=False,pre_mutation_resume=resume_pre_mutation)
    durable(checkpoint,state)
    with core_fixture(FIXTURE,mercaweave_height=0) as (_,rpc,cli):
        network=rpc.endpoint.network;provider=CoreBlockchainProvider(rpc,network)
        if rpc.call('getblockcount')!=(104 if resume_faucet else 103):raise RuntimeError('Fixture height changed; reconcile before fixture reuse')
        wallet_name='sdk7-synthetic-faucet'
        loaded=rpc.call('listwallets');directory=rpc.call('listwalletdir')['wallets']
        if (loaded or directory) and not (resume_faucet and all(name==wallet_name for name in loaded) and [entry['name'] for entry in directory]==[wallet_name]):raise RuntimeError('Unexpected Core wallets in owned clone')
        def control(method,params,*,wallet=None,timeout=600):
            # Test-node CLI only; never weaken the public SDK generic RPC guard.
            allowed={'loadwallet','createwallet','importpqseed','rescanblockchain','generatetoaddress','fundrawtransaction','signrawtransactionwithwallet','testmempoolaccept','sendrawtransaction'}
            if method not in allowed:raise RuntimeError('Unapproved fixture command')
            if method=='sendrawtransaction' and state['stage'] not in ('BEFORE_FAUCET_SUBMISSION','BEFORE_GROUP_SUBMISSION'):raise RuntimeError('Submission evidence missing')
            arguments=[value if type(value) is str else rpc.codec.dumps(value).decode('utf-8') for value in params]
            result=subprocess.run([str(BIN/'mercatura-cli'),'-regtest','-datadir='+str(FIXTURE/'node'),'-rpcport='+str(rpc.endpoint.port)]+([] if wallet is None else ['-rpcwallet='+wallet])+[method,*arguments],capture_output=True,timeout=timeout)
            if result.returncode:raise RuntimeError('Owned test-node command failed: '+method)
            if method=='sendrawtransaction':
                from mercatura.rpc.models import hash_identifier
                return hash_identifier(result.stdout.decode('utf-8').strip())
            return None if not result.stdout.strip() else rpc.codec.loads(result.stdout)
        if resume_faucet:
            if wallet_name not in loaded:control('loadwallet',[wallet_name,False])
            # Original transaction presence proves execution. Never resubmit a
            # timed-out/unparsed financial mutation or infer absence from local state.
            original=rpc.call('getrawtransaction',[state['faucet_txid'],True])
            if original.get('txid')!=state['faucet_txid'] or original.get('hex')!=state['signed_faucet']:raise RuntimeError('Original faucet execution unresolved')
            state.update(stage='FAUCET_SUBMITTED',faucet_reconciled_original_only=True);durable(checkpoint,state)
        else:
            control('createwallet',[wallet_name,False,True,'',False,True,False])
            seed_file=work/'synthetic-faucet.pqseed';copy=work/'synthetic-faucet.sqlite'
            descriptor=os.open(copy,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600);os.close(descriptor)
            with sqlite3.connect('file:'+str(SOURCE)+'?mode=ro',uri=True) as source,sqlite3.connect(copy) as destination:source.backup(destination)
            with EncryptedWallet(WalletDatabase(copy),native) as legacy:
                legacy.unlock(b'isolated-sdk6-backup-password');export_seed_record(legacy,seed_file,authorize=True)
            try:
                imported=control('importpqseed',[str(seed_file)],wallet=wallet_name)
                if imported.get('imported') is not True:raise RuntimeError('Synthetic faucet import unavailable')
                control('rescanblockchain',[],wallet=wallet_name)
            finally:seed_file.unlink(missing_ok=True)
            # Height4 reward needs101 wallet confirmations, not merely100 candidate
            # consensus eligibility. One existing-chain block makes it selectable.
            state.update(stage='BEFORE_MATURITY_BLOCK');durable(checkpoint,state)
            control('generatetoaddress',[1,mining])
            selected=None
            for txid,vout,height in candidates:
                value=rpc.call('gettxout',[txid,vout,True])
                if value is not None and value.get('coinbase') is True and value['confirmations']>=101:
                    selected=(OutPoint(txid,vout),Amount.from_rpc(value['value']));break
            if selected is None:raise RuntimeError('No mature unreserved synthetic faucet input')
        context=EncryptedWallet(WalletDatabase(work/'wallet.sqlite'),native) if resume_faucet else EncryptedWallet.create(work/'wallet.sqlite',network,b'isolated-sdk7-fixture-password',native=native)
        with context as wallet:
            wallet.unlock(b'isolated-sdk7-fixture-password');groups=GroupManager(wallet.database,wallet=wallet)
            receiving=groups.create('sdk7-live-receiving',authorize=True);change_group=groups.create('sdk7-live-change',purpose=1,authorize=True)
            addresses=GroupAddressManager(groups);allocated=[addresses.allocate('sdk7-live-address-'+str(i),receiving,authorize=True) for i in range(3)]
            fee_planner=GroupFeePlanner(groups);change=fee_planner.issue_change('sdk7-live-change-0',change_group,authorize=True)
            if not resume_faucet:
                outputs=tuple(TransactionOutput(Address.parse(address.address,network),Amount(1000)) for address in allocated[:2])
                unsigned=ordered_unsigned(network,(TransactionInput(selected[0]),),outputs)
                state.update(stage='BEFORE_FAUCET_FUNDING',wallet_id=wallet.identity.wallet_id,faucet_input=dict(txid=selected[0].txid,vout=selected[0].index),unsigned_faucet=unsigned);durable(checkpoint,state)
                funded=control('fundrawtransaction',[unsigned,dict(changeAddress=mining,fee_rate=Decimal('0.001'),add_inputs=False,lockUnspents=False,replaceable=False,spending_mode='v2')],wallet=wallet_name)
                signed=control('signrawtransactionwithwallet',[funded['hex']],wallet=wallet_name)
                if signed.get('complete') is not True:raise RuntimeError('Faucet signing incomplete')
                decoded=decode_transaction(bytes.fromhex(signed['hex']))
                if tuple(item.outpoint for item in decoded.inputs)!=(selected[0],):raise RuntimeError('Faucet input substitution')
                payout=[output for output in decoded.outputs if output.script!=Address.parse(mining,network).script_pub_key]
                if [(output.amount,output.script) for output in payout]!=[(output.amount,output.address.script_pub_key) for output in outputs]:raise RuntimeError('Faucet output substitution')
                fee=selected[1].units-sum(output.amount.units for output in decoded.outputs)
                if not 0<=fee<=1000 or fee!=Amount.from_rpc(funded['fee']).units:raise RuntimeError('Faucet fee outside authorization')
                state.update(stage='BEFORE_FAUCET_SUBMISSION',faucet_txid=decoded.txid.value,signed_faucet=signed['hex'],faucet_fee_units=fee);durable(checkpoint,state)
                if control('sendrawtransaction',[signed['hex']])!=decoded.txid.value:raise RuntimeError('Faucet submission identity mismatch')
                state.update(stage='FAUCET_SUBMITTED');durable(checkpoint,state)
            control('generatetoaddress',[1,mining])
            monitor=GroupMonitor(groups,provider)
            def synchronize():
                for step in range(20000):
                    progress=monitor.step()
                    if progress.complete:return step+1
                raise RuntimeError('Bounded live discovery unfinished')
            funding_steps=synchronize();before=monitor.wallet_balances()
            if before.available!=2000 or before.confirmed!=2000:raise RuntimeError('Live funding accounting incomplete')
            recipients=tuple(TransactionOutput(Address.parse(allocated[2].address,network),Amount(750)) for _ in range(2))
            plan=GroupCoinSelector(groups,provider).plan(Amount(1500),fee_rate=FeeRate(1,1000),base_size=139,maximum_fee=Amount(1000))
            spent=[]
            for row in plan.outputs:
                old=row.observation;evidence=provider.previous_output(old.outpoint,block_hash=old.block_hash)
                if evidence.availability!=Availability.PRESENT:raise RuntimeError('Previous-output evidence unavailable')
                spent.append(SpentOutput(old.outpoint,evidence.output.amount,evidence.output.script))
            preview=fee_planner.preview(plan,recipients,spent_outputs=tuple(spent),change=change,limits=FeeLimits(Amount(1000),FeeRate(1,100)))
            signer=GroupWalletSigner(groups,provider);ticket=signer.approve('sdk7-live-grouped-spend',preview,authorize=True)
            payment=signer.sign(ticket.operation,claim=ticket.claim,authorize=True)
            if not verify_grouped(native,preview.prepared,payment.raw) or verify_grouped_fees(preview,payment.raw)!=payment.encoded_fee:raise RuntimeError('Local verification failed')
            accepted=control('testmempoolaccept',[[payment.raw.hex()]])
            if len(accepted)!=1 or accepted[0].get('allowed') is not True:raise RuntimeError('Pinned Core rejected grouped spend')
            measured=rpc.call('decoderawtransaction',[payment.raw.hex()]);quote=compare_group_costs(preview.prepared,plan.rate,observed_raw=payment.raw)
            if (measured['size'],measured['weight'],measured['vsize'])!=(quote.grouped.metrics.serialized,quote.grouped.metrics.weight,quote.grouped.metrics.effective):raise RuntimeError('Core resource measurement mismatch')
            state.update(stage='BEFORE_GROUP_SUBMISSION',operation=ticket.operation,claim=ticket.claim,txid=payment.txid,raw_sha256=hashlib.sha256(payment.raw).hexdigest());durable(checkpoint,state)
            if control('sendrawtransaction',[payment.raw.hex()])!=payment.txid:raise RuntimeError('Grouped submission identity mismatch')
            state.update(stage='GROUP_SUBMITTED');durable(checkpoint,state)
            control('generatetoaddress',[1,mining])
            spend_steps=synchronize();confirmed=rpc.call('getrawtransaction',[payment.txid,True]);after=monitor.wallet_balances()
            if confirmed.get('confirmations',0)<1 or after.confirmed!=2000-payment.encoded_fee.units or after.available!=after.confirmed:raise RuntimeError('Confirmed group accounting failed')
            report=dict(schema_version=1,status='PASS',fixture=str(FIXTURE),wallet_id=wallet.identity.wallet_id,txid=payment.txid,confirmations=confirmed['confirmations'],grouped_inputs=len(plan.outputs),groups=len(preview.prepared.groups),signatures=quote.grouped.signature_count,repeated_outputs=2,recipient_units=[750,750],fee_units=payment.encoded_fee.units,serialized_bytes=quote.grouped.metrics.serialized,weight=quote.grouped.metrics.weight,verification_cost=quote.grouped.metrics.sigop_cost,quoted_standard_fee_units=quote.standard.required_fee.units,quoted_group_fee_units=quote.grouped.required_fee.units,standard_comparison='COUNTERFACTUAL_ONLY',funding_sync_steps=funding_steps,spend_sync_steps=spend_steps,confirmed_balance=after.confirmed,mined_blocks=3,seed_scope='Only disposable SDK6 faucet seed imported into isolated Core; SDK7 private custody never exported',durable_original_submission_evidence=str(checkpoint),runtime_seconds=round(time.monotonic()-start,3),source_fixture_unchanged=hashlib.sha256(SOURCE.read_bytes()).hexdigest()==source_hash)
            if not report['source_fixture_unchanged']:raise RuntimeError('Source fixture changed unexpectedly')
            state.update(stage='CONFIRMED',txid=payment.txid);durable(checkpoint,state)
    report['owned_node_state']='STOPPED';durable(ROOT/'docs/implementation/sdk7/SDK7_10_LIVE_QUALIFICATION.json',report)
    print('PASS live Core grouped spend, repeated outputs, exact fee/confirmed balance; owned node STOPPED')


if __name__=='__main__':
    try:
        if sys.argv[1:] not in ([],['--resume-pre-mutation'],['--resume-faucet-submitted']):raise RuntimeError('Unsupported qualification arguments')
        qualify(resume_pre_mutation=sys.argv[1:]==['--resume-pre-mutation'],resume_faucet=sys.argv[1:]==['--resume-faucet-submitted'])
    except Exception as error:
        # No traceback/source excerpts: fixtures contain disposable passwords.
        print('FAIL live qualification:',type(error).__name__,'SDK',getattr(error,'sdk_code',None))
        if type(error) is RuntimeError:print('Reason:',str(error)[:160])
        raise SystemExit(1)
