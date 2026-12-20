#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned lifecycle/mining only; independently compiled Go performs exchange work.

All financial stages are one-time durable operations. A failed stage is retained
and never automatically retried. --mode selects a saved next stage explicitly.
"""
import datetime, hashlib, json, os, subprocess, sys, time
from pathlib import Path
from sdk8_core_fixture import core_fixture, durable, private_directory, ROOT
from mercatura.amounts import Amount

OUT=ROOT/'.qualification/sdk10/exchange/live'
def now():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def main():
 OUT.mkdir(parents=True,exist_ok=True,mode=0o700);private_directory(OUT)
 app=OUT/'application';app.mkdir(exist_ok=True,mode=0o700);private_directory(app)
 binary=OUT/'go-exchange.test';configpath=OUT/'owned-config.json'
 cp=ROOT/'.qualification/sdk10/CONTINUATION.json';checkpoint=json.loads(cp.read_text());owned=next(v for v in checkpoint['owned_fixtures']if v['name']=='merchant-main')
 selected=sys.argv[2]if len(sys.argv)==3 and sys.argv[1]=='--mode'else None
 modes=('prepare','fund','settle','batch','confirm','reorg','recover','standard','final')
 if sys.argv[1:] and selected not in modes+('review-credits',):raise RuntimeError('Unknown explicit live stage')
 if selected is None and configpath.exists():raise RuntimeError('Saved live attempt exists; inspect original evidence before selecting a stage')
 if selected is not None and not configpath.exists():raise RuntimeError('No saved fixture configuration')
 attemptpath=OUT/'ATTEMPTS.json';attempts=json.loads(attemptpath.read_text())if attemptpath.exists()else dict(attempts=[])
 try:
  with core_fixture()as(fixture,_guard,cli):
   owner=json.loads((fixture/'owner.json').read_text());assert owner['nonce']==owned['nonce']
   assert cli('getblockcount')==owned['height']and cli('getbestblockhash')==owned['tip'],'Owned chain/checkpoint mismatch'
   if 'sdk8-faucet'not in cli('listwallets'):cli('loadwallet','sdk8-faucet')
   if configpath.exists():
    config=json.loads(configpath.read_text());assert config['Owner']=='SDK10_GO_EXCHANGE'and config['fixture_nonce']==owner['nonce']
   else:
    source=None
    for height in range(15,70):
     txid=cli('getblock',cli('getblockhash',str(height)),'1')['tx'][0];point=txid+':0';value=cli('gettxout',txid,'0','true')
     if point not in checkpoint['never_spend_retained_outpoints']and value is not None and value.get('coinbase')is True and value['confirmations']>=101:
      units=Amount.from_rpc(value['value']).units
      if units>20000:source=(height,txid,units);break
    assert source is not None,'No mature owned unreserved funding input'
    change=json.loads((fixture/'preparation.json').read_text())['mining_address'];assert cli('-rpcwallet=sdk8-faucet','getaddressinfo',change)['ismine']is True
    config=dict(Owner='SDK10_GO_EXCHANGE',Core=checkpoint['core']['commit'],Root=str(app),Cookie=str(fixture/'node/regtest/.cookie'),Port=owner['rpc_port'],Source=source[1],SourceUnits=str(source[2]),Change=change,source_height=source[0],fixture_nonce=owner['nonce'],initial_height=owned['height'],initial_tip=owned['tip']);durable(configpath,config)
   wallet='sdk10-go-exchange-hot'
   if (app/'STATE.json').exists()and wallet not in cli('listwallets'):cli('loadwallet',wallet)
   # Existing pinned Core schedules bounded MercaWeave catch-up once per second.
   # Read-only waiting does not manufacture readiness or relax SDK gates.
   if wallet in cli('listwallets'):
    deadline=time.monotonic()+60
    while True:
     info=cli('-rpcwallet='+wallet,'getwalletinfo')
     if info.get('accounting_complete')is True and info.get('pq_group_catchup_pending')is False:break
     if info.get('pq_group_catchup_error')or time.monotonic()>=deadline:raise RuntimeError('Owned Core recovery did not become ready')
     time.sleep(.1)
   before={}
   for point in checkpoint['never_spend_retained_outpoints']:
    txid,index=point.split(':');value=cli('gettxout',txid,index,'true');assert value is not None,point;before[point]=str(value['value'])
   def run(mode):
    entry=dict(mode=mode,status='RUNNING',started_utc=now(),binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest())
    build=json.loads((OUT/'BUILD_SOURCE_INPUTS.json').read_text());assert build['binary_sha256']==entry['binary_sha256'],'Build provenance mismatch';entry['source_sha256']=build['source_sha256']
    log=OUT/f'{len(attempts["attempts"])+1:03d}-{mode}.log';entry['log']=str(log.relative_to(ROOT));attempts['attempts'].append(entry);durable(attemptpath,attempts)
    env={**os.environ,'SDK10_EXCHANGE_LIVE_CONFIG':str(configpath),'SDK10_EXCHANGE_LIVE_MODE':mode,'PATH':'/nonexistent'}
    with log.open('w')as stream:
     process=subprocess.Popen([str(binary),'-test.run=^TestOwnedLiveExchange$','-test.v','-test.timeout=300s'],cwd=ROOT/'sdk/go',env=env,stdout=stream,stderr=subprocess.STDOUT)
     entry['pid']=process.pid;checkpoint['running_sdk10_jobs']=[dict(kind='owned Go exchange qualification',pid=process.pid,mode=mode,fixture='merchant-main',log=entry['log'])];durable(cp,checkpoint);durable(attemptpath,attempts)
     try:code=process.wait(timeout=310)
     except subprocess.TimeoutExpired:process.kill();process.wait();entry['status']='TIMEOUT';durable(attemptpath,attempts);raise
    entry.update(status='PASS'if code==0 else'FAIL',exit_code=code,ended_utc=now());checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint);durable(attemptpath,attempts)
    if code:raise RuntimeError('Owned Go stage failed; retain originals, inspect '+entry['log']+'; no automatic financial replay')
   def mine(key,count,label):
    state=json.loads((app/'STATE.json').read_text());txid=state[key+'_txid'];observed=cli('getrawtransaction',txid,'true')
    if observed.get('confirmations',0)>=count:return
    marker=OUT/(label+'-mining.json')
    if marker.exists():raise RuntimeError('Reconcile original mining intent before another block')
    durable(marker,dict(stage='BEFORE_MINING',height=cli('getblockcount'),tip=cli('getbestblockhash'),txid=txid,count=count))
    blocks=cli('generatetoaddress',str(count),config['Change'],rpc_timeout=120);durable(marker,dict(stage='MINED',blocks=blocks,height_after=cli('getblockcount'),txid=txid));assert cli('getrawtransaction',txid,'true')['confirmations']>=count
   def stage(mode):
    if mode=='settle':mine('funding',24,'deposit-settlement')
    if mode=='confirm':mine('batch',1,'batch-confirmation')
    if mode=='final':mine('standard',1,'standard-confirmation')
    if mode=='reorg':
     block=cli('getrawtransaction',json.loads((app/'STATE.json').read_text())['batch_txid'],'true')['blockhash'];marker=OUT/'reorg-intent.json'
     if marker.exists():raise RuntimeError('Reconcile original reorg intent first')
     durable(marker,dict(stage='BEFORE_INVALIDATE',block=block,height=cli('getblockcount')));cli('invalidateblock',block);durable(marker,dict(stage='INVALIDATED',block=block,height=cli('getblockcount')))
    if mode=='recover':
     marker=json.loads((OUT/'reorg-intent.json').read_text());assert marker['stage']=='INVALIDATED';cli('reconsiderblock',marker['block']);marker['stage']='RECONSIDERED';durable(OUT/'reorg-intent.json',marker)
    run(mode)
   try:
    if selected:stage(selected)
    else:
     for mode in modes:stage(mode)
    for point,units in before.items():
     txid,index=point.split(':');value=cli('gettxout',txid,index,'true');assert value is not None and str(value['value'])==units,point
    if json.loads((app/'STATE.json').read_text()).get('stage')=='COMPLETE':
     result=json.loads((app/'RESULT.json').read_text());assert result['status']=='PASS';durable(OUT/'RESULT.json',dict(status='PASS',core_commit=config['Core'],fixture_nonce=owner['nonce'],initial_height=config['initial_height'],final_height=cli('getblockcount'),source_coinbase_height=config['source_height'],reserved_inputs_unchanged=before,source_chain_regenerated=False,application=result))
   finally:
    owned.update(height=cli('getblockcount'),tip=cli('getbestblockhash'),state='STOPPING');checkpoint['running_sdk10_jobs']=[];checkpoint['updated_utc']=now();durable(cp,checkpoint)
 finally:
  process=ROOT/'.qualification/sdk8/fixtures/merchant-main/process.json'
  if process.exists()and json.loads(process.read_text()).get('state')=='STOPPED':owned['state']='STOPPED'
  checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint)
 print('PASS explicitly selected owned Go exchange stage(s); original evidence retained; Core stopped')
if __name__=='__main__':main()
