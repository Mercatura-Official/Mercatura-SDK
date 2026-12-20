#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned lifecycle/mining; Go independently executes grouped consolidation."""
import datetime,hashlib,json,os,subprocess,sys,time
from sdk8_core_fixture import ROOT,core_fixture,durable,private_directory
from mercatura.amounts import Amount
OUT=ROOT/'.qualification/sdk10/exchange/consolidation-live'
MODES=('prepare','fund','consolidate','confirm')
def main():
 OUT.mkdir(parents=True,mode=0o700,exist_ok=True);private_directory(OUT);public=OUT/'public';public.mkdir(mode=0o700,exist_ok=True);private_directory(public)
 app=ROOT/'.qualification/sdk10/exchange/live/application';private_directory(app)
 selected=sys.argv[2]if len(sys.argv)==3 and sys.argv[1]=='--mode'else None
 if sys.argv[1:]and selected not in MODES:raise RuntimeError('Unknown owned explicit stage')
 configpath=OUT/'owned-config.json'
 if selected is None and configpath.exists():raise RuntimeError('Preserve saved attempt; inspect original evidence before selecting a stage')
 if selected is not None and not configpath.exists():raise RuntimeError('No saved configuration')
 attemptpath=OUT/'ATTEMPTS.json';attempts=json.loads(attemptpath.read_text())if attemptpath.exists()else dict(attempts=[])
 cp=ROOT/'.qualification/sdk10/CONTINUATION.json';checkpoint=json.loads(cp.read_text());owned=next(v for v in checkpoint['owned_fixtures']if v['name']=='merchant-main')
 try:
  with core_fixture()as(root,_rpc,cli):
   owner=json.loads((root/'owner.json').read_text());assert owner['nonce']==owned['nonce'];assert cli('getblockcount')==owned['height']and cli('getbestblockhash')==owned['tip']
   for name in ('sdk8-faucet','sdk10-go-exchange-hot','sdk10-go-consolidation-target'):
    if name in [r['name']for r in cli('listwalletdir')['wallets']]and name not in cli('listwallets'):cli('loadwallet',name)
   if configpath.exists():config=json.loads(configpath.read_text());assert config['Owner']=='SDK10_GO_CONSOLIDATION'and config['fixture_nonce']==owner['nonce']
   else:
    source=None
    for h in range(17,70):
     txid=cli('getblock',cli('getblockhash',str(h)),'1')['tx'][0];v=cli('gettxout',txid,'0','true')
     if txid+':0'not in checkpoint['never_spend_retained_outpoints']and v is not None and v.get('coinbase')is True and v['confirmations']>=101 and Amount.from_rpc(v['value']).units>5000:source=(h,txid,Amount.from_rpc(v['value']).units);break
    assert source is not None
    config=dict(Owner='SDK10_GO_CONSOLIDATION',Core=checkpoint['core']['commit'],Root=str(app),Public=str(public),Cookie=str(root/'node/regtest/.cookie'),Port=owner['rpc_port'],Source=source[1],SourceUnits=str(source[2]),Change=json.loads((root/'preparation.json').read_text())['mining_address'],source_height=source[0],fixture_nonce=owner['nonce'],initial_height=owned['height']);durable(configpath,config)
   before={}
   for point in checkpoint['never_spend_retained_outpoints']:
    txid,index=point.split(':');v=cli('gettxout',txid,index,'true');assert v is not None;before[point]=str(v['value'])
   def ready():
    for name in ('sdk10-go-exchange-hot','sdk10-go-consolidation-target'):
     if name not in cli('listwallets'):continue
     deadline=time.monotonic()+60
     while True:
      v=cli('-rpcwallet='+name,'getwalletinfo')
      if v.get('accounting_complete')is True and v.get('pq_group_catchup_pending')is False:break
      if v.get('pq_group_catchup_error')or time.monotonic()>deadline:raise RuntimeError('Owned Core recovery incomplete')
      time.sleep(.1)
   def mine(file,label):
    value=json.loads((public/file).read_text());txid=value['txid']
    if cli('getrawtransaction',txid,'true').get('confirmations',0)>0:return
    marker=OUT/(label+'-mining.json')
    if marker.exists():raise RuntimeError('Review original mining intent')
    durable(marker,dict(stage='BEFORE_MINING',height=cli('getblockcount'),txid=txid));blocks=cli('generatetoaddress','1',config['Change'],rpc_timeout=120);durable(marker,dict(stage='MINED',block=blocks[0],txid=txid))
   def run(mode):
    if mode=='consolidate':mine('funding.json','funding')
    if mode=='confirm':mine('original.json','consolidation')
    ready();binary=OUT/'go-consolidation.test';digest=hashlib.sha256(binary.read_bytes()).hexdigest();build=json.loads((OUT/'BUILD_SOURCE_INPUTS.json').read_text());assert build['binary_sha256']==digest
    entry=dict(mode=mode,status='RUNNING',started_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),binary_sha256=digest,source_sha256=build['source_sha256']);log=OUT/f'{len(attempts["attempts"])+1:03d}-{mode}.log';entry['log']=str(log.relative_to(ROOT));attempts['attempts'].append(entry);durable(attemptpath,attempts)
    with log.open('w')as stream:
     env={**os.environ,'SDK10_CONSOLIDATION_LIVE_CONFIG':str(configpath),'SDK10_CONSOLIDATION_LIVE_MODE':mode,'PATH':'/nonexistent'};process=subprocess.Popen([str(binary),'-test.run=^TestOwnedLiveConsolidation$','-test.v','-test.timeout=300s'],cwd=ROOT/'sdk/go',env=env,stdout=stream,stderr=subprocess.STDOUT);entry['pid']=process.pid;checkpoint['running_sdk10_jobs']=[dict(kind='owned Go grouped consolidation',pid=process.pid,mode=mode,log=entry['log'])];durable(cp,checkpoint);durable(attemptpath,attempts)
     try:code=process.wait(timeout=310)
     except subprocess.TimeoutExpired:process.kill();process.wait();entry['status']='TIMEOUT';durable(attemptpath,attempts);raise
    entry.update(status='PASS'if code==0 else'FAIL',exit_code=code,ended_utc=datetime.datetime.now(datetime.timezone.utc).isoformat());checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint);durable(attemptpath,attempts)
    if code:raise RuntimeError('Retain original claims/signed evidence; inspect '+entry['log']+'; never automatically replay')
   try:
    if selected:run(selected)
    else:
     for mode in MODES:run(mode)
    for point,units in before.items():
     txid,index=point.split(':');v=cli('gettxout',txid,index,'true');assert v is not None and str(v['value'])==units
    if (public/'RESULT.json').exists():result=json.loads((public/'RESULT.json').read_text());assert result['status']=='PASS';durable(OUT/'RESULT.json',dict(status='PASS',core_commit=config['Core'],initial_height=config['initial_height'],final_height=cli('getblockcount'),source_coinbase_height=config['source_height'],reserved_inputs_unchanged=before,source_chain_regenerated=False,application=result))
   finally:owned.update(height=cli('getblockcount'),tip=cli('getbestblockhash'),state='STOPPING');checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint)
 finally:
  process=ROOT/'.qualification/sdk8/fixtures/merchant-main/process.json'
  if process.exists()and json.loads(process.read_text()).get('state')=='STOPPED':owned['state']='STOPPED'
  checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint)
 print('PASS explicit owned Go consolidation stage(s); Core stopped')
if __name__=='__main__':main()
