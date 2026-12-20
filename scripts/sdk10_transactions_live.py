#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned fixture lifecycle/provisioning; Go independently performs SDK finance."""
import datetime,hashlib,json,os,subprocess,sys
from pathlib import Path
from sdk8_core_fixture import core_fixture,durable,private_directory,ROOT
from mercatura.amounts import Amount
OUT=ROOT/'.qualification/sdk10/blockchain/live'

def main():
 OUT.mkdir(parents=True,exist_ok=True,mode=0o700);private_directory(OUT)
 app=OUT/'application';app.mkdir(exist_ok=True,mode=0o700);private_directory(app)
 binary=ROOT/'.qualification/sdk10/blockchain/go-transactions.test'
 checkpoint_path=ROOT/'.qualification/sdk10/CONTINUATION.json';checkpoint=json.loads(checkpoint_path.read_text());owned=next(v for v in checkpoint['owned_fixtures']if v['name']=='merchant-main')
 correction=sys.argv[1:]==['--qualify-readiness-existing']
 draft=sys.argv[1:]==['--qualify-draft-existing']
 verify=sys.argv[1:]==['--verify-existing'] or draft or correction
 if sys.argv[1:] and not verify:raise RuntimeError('Unknown qualification mode')
 prior=(app/'RESULT.json').exists() and json.loads((app/'RESULT.json').read_text()).get('status')=='PASS'
 if prior and not verify:raise RuntimeError('Already qualified original live evidence exists; use --verify-existing without financial replay')
 if verify and not prior:raise RuntimeError('No prior qualified financial evidence to verify')
 if verify:binary=ROOT/'.qualification/sdk10/blockchain/go-transactions-current.test'
 try:
  with core_fixture()as(fixture,_guard,cli):
   record=json.loads((fixture/'owner.json').read_text());assert record['nonce']==owned['nonce']
   for name in ('sdk8-faucet',):
    if name not in cli('listwallets'):cli('loadwallet',name)
   configpath=OUT/'owned-config.json'
   if configpath.exists():
    config=json.loads(configpath.read_text());assert config['owner']=='SDK10_OWNED_CORE_FINANCE' and config['fixture_nonce']==record['nonce']
    if 'sdk10-core-finance' not in cli('listwallets') and any(v['name']=='sdk10-core-finance' for v in cli('listwalletdir')['wallets']):cli('loadwallet','sdk10-core-finance')
   else:
    assert cli('getblockcount')==owned['height'] and cli('getbestblockhash')==owned['tip']
    assert not any(v['name']=='sdk10-core-finance' for v in cli('listwalletdir')['wallets']),'Unknown preexisting SDK10 finance wallet; do not adopt'
    source=None
    for height in range(12,70):
     txid=cli('getblock',cli('getblockhash',str(height)),'1')['tx'][0];point=txid+':0';previous=cli('gettxout',txid,'0','true')
     if previous is not None and previous.get('coinbase')is True and previous['confirmations']>=101 and point not in checkpoint['never_spend_retained_outpoints']:
      units=Amount.from_rpc(previous['value']).units
      if units>21000:source=(height,txid,units);break
    assert source is not None,'No authoritative mature unreserved synthetic funding input'
    preparation=json.loads((fixture/'preparation.json').read_text());address_info=cli('-rpcwallet=sdk8-faucet','getaddressinfo',preparation['mining_address']);assert address_info['ismine']is True
    config=dict(owner='SDK10_OWNED_CORE_FINANCE',core_commit=checkpoint['core']['commit'],fixture_nonce=record['nonce'],port=record['rpc_port'],cookie=str(fixture/'node/regtest/.cookie'),evidence_root=str(app),source_height=source[0],source_txid=source[1],source_units=str(source[2]),faucet_change=preparation['mining_address'],initial_height=cli('getblockcount'),initial_tip=cli('getbestblockhash'))
    durable(configpath,config)
   before={}
   for point in checkpoint['never_spend_retained_outpoints']:
    txid,index=point.split(':');value=cli('gettxout',txid,index,'true');assert value is not None,point;before[point]=str(value['value'])
   attempts_path=OUT/'ATTEMPTS.json';attempts=json.loads(attempts_path.read_text())if attempts_path.exists()else dict(attempts=[])
   def run(mode):
    log=OUT/f'{len(attempts["attempts"])+1:03d}-{mode}.log';entry=dict(mode=mode,status='RUNNING',log=str(log.relative_to(ROOT)),binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest(),started_utc=datetime.datetime.now(datetime.timezone.utc).isoformat());attempts['attempts'].append(entry);durable(attempts_path,attempts)
    env={**os.environ,'SDK10_TRANSACTION_LIVE_CONFIG':str(configpath),'SDK10_TRANSACTION_LIVE_MODE':mode,'PATH':'/nonexistent'}
    with log.open('w')as stream:
     process=subprocess.Popen([str(binary),'-test.run=^TestOwnedGoTransactions$','-test.v','-test.timeout=180s'],cwd=ROOT/'sdk/go',env=env,stdout=stream,stderr=subprocess.STDOUT)
     entry['pid']=process.pid;checkpoint['running_sdk10_jobs']=[dict(kind='owned Go Core financial qualification',pid=process.pid,mode=mode,log=entry['log'],fixture='merchant-main')];durable(checkpoint_path,checkpoint);durable(attempts_path,attempts)
     try:code=process.wait(timeout=200)
     except subprocess.TimeoutExpired:process.kill();process.wait();entry['status']='TIMEOUT';durable(attempts_path,attempts);raise
    entry['exit_code']=code;entry['status']='PASS'if code==0 else'FAIL';entry['ended_utc']=datetime.datetime.now(datetime.timezone.utc).isoformat();durable(attempts_path,attempts);checkpoint['running_sdk10_jobs']=[];durable(checkpoint_path,checkpoint)
    if code:raise RuntimeError('Go financial qualification failed; inspect preserved '+entry['log']+'; no automatic financial replay')
   def mine_original(keys,label):
    state=json.loads((app/'STATE.json').read_text());txids=[state[key+'_txid']for key in keys]
    if all(cli('getrawtransaction',txid,'true').get('confirmations',0)>=1 for txid in txids):return
    marker=OUT/(label+'-mining.json');saved=json.loads(marker.read_text())if marker.exists()else dict(stage='BEFORE_MINING',height=cli('getblockcount'),tip=cli('getbestblockhash'),txids=txids)
    assert saved['txids']==txids;durable(marker,saved)
    if saved['stage']=='BEFORE_MINING':
     assert cli('getblockcount')==saved['height'] and cli('getbestblockhash')==saved['tip'],'Original mining requires chain reconciliation'
     blocks=cli('generatetoaddress','1',config['faucet_change'],rpc_timeout=120);saved.update(stage='MINED',block=blocks[0],height_after=cli('getblockcount'));durable(marker,saved)
    assert all(cli('getrawtransaction',txid,'true').get('confirmations',0)>=1 for txid in txids)
   try:
    if correction:run('correction');mine_original(['readiness'],'readiness-correction');run('confirm')
    elif draft:run('draft')
    elif verify:run('confirm')
    else:run('bootstrap');mine_original(['bootstrap'],'bootstrap');run('run');mine_original(['raw','psbt'],'finance');run('confirm')
    for point,amount in before.items():
     txid,index=point.split(':');value=cli('gettxout',txid,index,'true');assert value is not None and str(value['value'])==amount,point
    state=json.loads((app/'STATE.json').read_text());result=json.loads((app/'RESULT.json').read_text());assert result['status']=='PASS'
    durable(OUT/('VERIFICATION-'+datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%S%fZ')+'.json'if verify else'RESULT.json'),dict(status='PASS',scope='Independent Go Core-backed raw, repeated-recipient and PSBT synthetic financial workflows',core_commit=config['core_commit'],fixture_nonce=record['nonce'],source_coinbase_height=config['source_height'],initial_height=config['initial_height'],final_height=cli('getblockcount'),original_signed_bytes_retained=True,permanent_reserved_inputs_unchanged=list(before),mature_chain_regenerated=False,application_runtime='Go1.27.5 native executable/SQLite cgo; PATH=/nonexistent',maintainer_runtime='Python controls owned fixture/provisioning/bounded synthetic mining; no application subprocess dependency',transactions={key:state[key+'_txid']for key in ['bootstrap','raw','psbt','readiness']if key+'_txid'in state},fee_units={key:state[key+'_fee_units']for key in ['bootstrap','raw','psbt','readiness']if key+'_txid'in state},exact_balance_units=state['exact_balance_units'],confirmation_is_guaranteed_finality=False))
   finally:
    owned['height']=cli('getblockcount');owned['tip']=cli('getbestblockhash');owned['state']='STOPPING';checkpoint['running_sdk10_jobs']=[];checkpoint['updated_utc']=datetime.datetime.now(datetime.timezone.utc).isoformat();durable(checkpoint_path,checkpoint)
 finally:
  processrecord=ROOT/'.qualification/sdk8/fixtures/merchant-main/process.json'
  if processrecord.exists()and json.loads(processrecord.read_text()).get('state')=='STOPPED':owned['state']='STOPPED'
  checkpoint['running_sdk10_jobs']=[];durable(checkpoint_path,checkpoint)
 print('PASS owned independent Go Core transaction/PSBT financial workflows; original signed evidence retained; fixture stopped')
if __name__=='__main__':main()
