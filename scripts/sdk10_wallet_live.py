#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Own fixture lifecycle only; the Go executable independently controls wallets.

Default starts one new qualification. --mode runs one explicitly selected saved
stage; it never changes the Go controllers' one-time claims or replays signatures.
"""
import datetime, hashlib, json, os, subprocess, sys
from pathlib import Path
from sdk8_core_fixture import core_fixture, durable, private_directory, ROOT
from mercatura.amounts import Amount

OUT=ROOT/'.qualification/sdk10/wallet/live'
def main():
 OUT.mkdir(parents=True,exist_ok=True,mode=0o700);private_directory(OUT)
 app=OUT/'application';app.mkdir(exist_ok=True,mode=0o700);private_directory(app)
 binary=OUT/'go-independent-wallet.test'
 configpath=OUT/'owned-config.json'
 checkpointpath=ROOT/'.qualification/sdk10/CONTINUATION.json'
 checkpoint=json.loads(checkpointpath.read_text())
 owned=next(v for v in checkpoint['owned_fixtures']if v['name']=='merchant-main')
 selected=sys.argv[2]if len(sys.argv)==3 and sys.argv[1]=='--mode'else None
 if sys.argv[1:] and selected is None:raise RuntimeError('Unknown explicit qualification mode')
 if selected not in (None,'prepare','fund','online','offline','confirm','restore'):raise RuntimeError('Unknown owned Go stage')
 if selected is None and configpath.exists():raise RuntimeError('Preserve prior live attempt; inspect original state and use an explicit --mode')
 if selected is not None and not configpath.exists():raise RuntimeError('No saved owned fixture configuration')
 attempts_path=OUT/'ATTEMPTS.json'
 attempts=json.loads(attempts_path.read_text())if attempts_path.exists()else dict(attempts=[])
 try:
  with core_fixture()as(fixture,_guard,cli):
   owner=json.loads((fixture/'owner.json').read_text());assert owner['nonce']==owned['nonce']
   assert cli('getblockcount')==owned['height'] and cli('getbestblockhash')==owned['tip'],'Checkpoint/actual owned chain differ; reconcile before financial work'
   if 'sdk8-faucet'not in cli('listwallets'):cli('loadwallet','sdk8-faucet')
   if configpath.exists():
    config=json.loads(configpath.read_text());assert config['owner']=='SDK10_INDEPENDENT_STANDARD_WALLETS'and config['fixture_nonce']==owner['nonce']
   else:
    source=None
    for height in range(13,70):
     txid=cli('getblock',cli('getblockhash',str(height)),'1')['tx'][0]
     point=txid+':0';value=cli('gettxout',txid,'0','true')
     if point not in checkpoint['never_spend_retained_outpoints']and value is not None and value.get('coinbase')is True and value['confirmations']>=101:
      units=Amount.from_rpc(value['value']).units
      if units>21000:source=(height,txid,units);break
    assert source is not None,'No unspent mature unreserved owned funding input'
    address=json.loads((fixture/'preparation.json').read_text())['mining_address']
    assert cli('-rpcwallet=sdk8-faucet','getaddressinfo',address)['ismine']is True
    config=dict(owner='SDK10_INDEPENDENT_STANDARD_WALLETS',core_commit=checkpoint['core']['commit'],fixture_nonce=owner['nonce'],port=owner['rpc_port'],cookie=str(fixture/'node/regtest/.cookie'),evidence_root=str(app),source_height=source[0],source_txid=source[1],source_units=str(source[2]),faucet_change=address,initial_height=owned['height'],initial_tip=owned['tip'])
    durable(configpath,config)
   before={}
   for point in checkpoint['never_spend_retained_outpoints']:
    txid,index=point.split(':');value=cli('gettxout',txid,index,'true');assert value is not None,point;before[point]=str(value['value'])
   def run(mode):
    entry=dict(mode=mode,status='RUNNING',started_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest())
    log=OUT/f'{len(attempts["attempts"])+1:03d}-{mode}.log';entry['log']=str(log.relative_to(ROOT));attempts['attempts'].append(entry);durable(attempts_path,attempts)
    env={**os.environ,'SDK10_WALLET_LIVE_CONFIG':str(configpath),'SDK10_WALLET_LIVE_MODE':mode,'SDK10_WALLET_NATIVE_LIBRARY':str(ROOT/'build/sdk7-native-install/lib/libmercatura.so'),'PATH':'/nonexistent'}
    with log.open('w')as stream:
     process=subprocess.Popen([str(binary),'-test.run=^TestOwnedIndependentStandardWallets$','-test.v','-test.timeout=300s'],cwd=ROOT/'sdk/go',env=env,stdout=stream,stderr=subprocess.STDOUT)
     entry['pid']=process.pid;checkpoint['running_sdk10_jobs']=[dict(kind='owned independent Go Standard PQ qualification',pid=process.pid,mode=mode,log=entry['log'],fixture='merchant-main')];durable(checkpointpath,checkpoint);durable(attempts_path,attempts)
     try:code=process.wait(timeout=310)
     except subprocess.TimeoutExpired:process.kill();process.wait();entry['status']='TIMEOUT';durable(attempts_path,attempts);raise
    entry.update(exit_code=code,status='PASS'if code==0 else'FAIL',ended_utc=datetime.datetime.now(datetime.timezone.utc).isoformat());durable(attempts_path,attempts);checkpoint['running_sdk10_jobs']=[];durable(checkpointpath,checkpoint)
    if code:raise RuntimeError('Owned Go stage failed; preserve original signed evidence and inspect '+entry['log']+'; no automatic financial replay')
   def mine(keys,label):
    state=json.loads((app/'STATE.json').read_text());txids=[state[key+'_txid']for key in keys]
    if all(cli('getrawtransaction',txid,'true').get('confirmations',0)>=1 for txid in txids):return
    marker=OUT/(label+'-mining.json')
    if marker.exists():raise RuntimeError('Reconcile saved mining intent before any further block')
    durable(marker,dict(stage='BEFORE_MINING',height=cli('getblockcount'),tip=cli('getbestblockhash'),txids=txids))
    blocks=cli('generatetoaddress','1',config['faucet_change'],rpc_timeout=120)
    durable(marker,dict(stage='MINED',block=blocks[0],height_after=cli('getblockcount'),txids=txids))
    assert all(cli('getrawtransaction',txid,'true').get('confirmations',0)>=1 for txid in txids)
   try:
    if selected:
     if selected=='online':mine(['funding'],'funding')
     if selected=='confirm':mine(['online','offline'],'independent')
     run(selected)
    else:
     run('prepare');run('fund');mine(['funding'],'funding');run('online');run('offline');mine(['online','offline'],'independent');run('confirm');run('restore')
    for point,units in before.items():
     txid,index=point.split(':');value=cli('gettxout',txid,index,'true');assert value is not None and str(value['value'])==units,point
    state=json.loads((app/'STATE.json').read_text())
    if state.get('stage')=='RESTORED_RECONCILED':
     result=json.loads((app/'RESULT.json').read_text());recovery=json.loads((app/'RECOVERY_RESULT.json').read_text());assert result['status']==recovery['status']=='PASS'
     durable(OUT/'RESULT.json',dict(status='PASS',scope='Independent Standard PQ online/watch-only/offline Go wallets; no Core wallet custody for independent addresses',core_commit=config['core_commit'],fixture_nonce=owner['nonce'],source_coinbase_height=config['source_height'],initial_height=config['initial_height'],final_height=cli('getblockcount'),reserved_inputs_unchanged=before,source_chain_regenerated=False,original_signed_transactions_retained=True,application_subprocess_dependencies=[],application=result,historical_recovery=recovery))
   finally:
    owned.update(height=cli('getblockcount'),tip=cli('getbestblockhash'),state='STOPPING');checkpoint['running_sdk10_jobs']=[];checkpoint['updated_utc']=datetime.datetime.now(datetime.timezone.utc).isoformat();durable(checkpointpath,checkpoint)
 finally:
  process=ROOT/'.qualification/sdk8/fixtures/merchant-main/process.json'
  if process.exists()and json.loads(process.read_text()).get('state')=='STOPPED':owned['state']='STOPPED'
  checkpoint['running_sdk10_jobs']=[];durable(checkpointpath,checkpoint)
 print('PASS owned explicitly selected Go wallet stage(s); original evidence retained; owned Core stopped')
if __name__=='__main__':main()
