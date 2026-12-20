#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned two-node lifecycle and public block transfer; financial work is all Go."""
import datetime,hashlib,json,os,subprocess,sys,time
from sdk8_core_fixture import ROOT,core_fixture,durable,private_directory
from mercatura.amounts import Amount
OUT=ROOT/'.qualification/sdk10/exchange/treasury-live'
MODES=('cold-prepare','online-fund','online-request','cold-sign','online-import','online-send','online-confirm','online-out','online-final')
def now():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def main():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=True);private_directory(OUT)
 coldroot=OUT/'cold';coldroot.mkdir(mode=0o700,exist_ok=True);private_directory(coldroot)
 public=OUT/'public';public.mkdir(mode=0o700,exist_ok=True);private_directory(public)
 cp=ROOT/'.qualification/sdk10/CONTINUATION.json';checkpoint=json.loads(cp.read_text());owned={v['name']:v for v in checkpoint['owned_fixtures']}
 selected=sys.argv[2]if len(sys.argv)==3 and sys.argv[1]=='--mode'else None
 if sys.argv[1:]and selected not in MODES:raise RuntimeError('Unknown explicit owned stage')
 configpath=OUT/'online-config.json'
 if selected is None and configpath.exists():raise RuntimeError('Previous owned attempt exists; select only an inspected next stage')
 if selected is not None and not configpath.exists():raise RuntimeError('No saved owned attempt')
 attemptpath=OUT/'ATTEMPTS.json';attempts=json.loads(attemptpath.read_text())if attemptpath.exists()else dict(attempts=[])
 try:
  with core_fixture()as(mainroot,_mainrpc,maincli),core_fixture('merchant-cold')as(coldfixture,_coldrpc,coldcli):
   owners={name:json.loads((root/'owner.json').read_text())for name,root in (('merchant-main',mainroot),('merchant-cold',coldfixture))}
   for name,cli in (('merchant-main',maincli),('merchant-cold',coldcli)):
    assert owners[name]['nonce']==owned[name]['nonce'];assert cli('getblockcount')==owned[name]['height']and cli('getbestblockhash')==owned[name]['tip'],'Owned chain/checkpoint mismatch'
   def sync():
    first=coldcli('getblockcount')+1;last=maincli('getblockcount');assert coldcli('getblockhash',str(first-1))==maincli('getblockhash',str(first-1)),'Owned public chains diverged'
    for h in range(first,last+1):
     assert coldcli('submitblock',maincli('getblock',maincli('getblockhash',str(h)),'0'))is None,'Original public block rejected'
    return max(0,last-first+1)
   imported=sync()
   for name in ('sdk8-faucet','sdk10-go-exchange-hot'):
    if name not in maincli('listwallets'):maincli('loadwallet',name)
   for name in ('sdk10-go-cold-original','sdk10-go-cold-restored'):
    if name in [v['name']for v in coldcli('listwalletdir')['wallets']]and name not in coldcli('listwallets'):coldcli('loadwallet',name)
   # Explicitly disabled P2P; blocks cross only the maintainer's public transport.
   coldcli('setnetworkactive','false')
   hotroot=ROOT/'.qualification/sdk10/exchange/live/application';hot=json.loads((hotroot/'STATE.json').read_text());assert hot['stage']=='COMPLETE'
   if configpath.exists():config=json.loads(configpath.read_text());assert config['Owner']=='SDK10_GO_TREASURY'and config['fixture_nonce']==owners['merchant-main']['nonce']
   else:
    source=None
    for h in range(16,70):
     txid=maincli('getblock',maincli('getblockhash',str(h)),'1')['tx'][0];v=maincli('gettxout',txid,'0','true')
     if txid+':0'not in checkpoint['never_spend_retained_outpoints']and v is not None and v.get('coinbase')is True and v['confirmations']>=101 and Amount.from_rpc(v['value']).units>20000:source=(h,txid,Amount.from_rpc(v['value']).units);break
    assert source is not None
    config=dict(Owner='SDK10_GO_TREASURY',Core=checkpoint['core']['commit'],Root=str(hotroot),Public=str(public),Cookie=str(mainroot/'node/regtest/.cookie'),Port=owners['merchant-main']['rpc_port'],HotAnchor=hot['anchor'],Cold=False,Source=source[1],SourceUnits=str(source[2]),Change=json.loads((mainroot/'preparation.json').read_text())['mining_address'],source_height=source[0],fixture_nonce=owners['merchant-main']['nonce'],initial_height=maincli('getblockcount'));durable(configpath,config)
    coldconfig=dict(Owner=config['Owner'],Core=config['Core'],Root=str(coldroot),Public=str(public),Cookie=str(coldfixture/'node/regtest/.cookie'),Port=owners['merchant-cold']['rpc_port'],HotAnchor=hot['anchor'],Cold=True,fixture_nonce=owners['merchant-cold']['nonce']);durable(OUT/'cold-config.json',coldconfig)
   before={}
   for point in checkpoint['never_spend_retained_outpoints']:
    txid,index=point.split(':');v=maincli('gettxout',txid,index,'true');assert v is not None;before[point]=str(v['value'])
   def ready(cli,wallet):
    if wallet not in cli('listwallets'):return
    deadline=time.monotonic()+60
    while True:
     v=cli('-rpcwallet='+wallet,'getwalletinfo')
     if v.get('accounting_complete')is True and v.get('pq_group_catchup_pending')is False:return
     if v.get('pq_group_catchup_error')or time.monotonic()>deadline:raise RuntimeError('Owned Core catchup unavailable')
     time.sleep(.1)
   def mine(file,label):
    v=json.loads((public/file).read_text());txid=v['txid'];observation=maincli('getrawtransaction',txid,'true')
    if observation.get('confirmations',0)>0:return
    marker=OUT/(label+'-mining.json')
    if marker.exists():raise RuntimeError('Review original mining intent')
    durable(marker,dict(stage='BEFORE_MINING',txid=txid,height=maincli('getblockcount')));blocks=maincli('generatetoaddress','1',config['Change'],rpc_timeout=120);durable(marker,dict(stage='MINED',txid=txid,block=blocks[0]));sync()
   def run(mode):
    if mode=='online-request':mine('funding.json','cold-funding')
    if mode=='online-confirm':mine('imported-original.json','offline-original')
    if mode=='online-final':mine('out-original.json','cold-recipient')
    ready(maincli,'sdk10-go-exchange-hot');ready(coldcli,'sdk10-go-cold-original')
    binary=OUT/'go-treasury.test';digest=hashlib.sha256(binary.read_bytes()).hexdigest();build=json.loads((OUT/'BUILD_SOURCE_INPUTS.json').read_text());assert build['binary_sha256']==digest
    entry=dict(mode=mode,status='RUNNING',started_utc=now(),binary_sha256=digest,source_sha256=build['source_sha256']);log=OUT/f'{len(attempts["attempts"])+1:03d}-{mode}.log';entry['log']=str(log.relative_to(ROOT));attempts['attempts'].append(entry);durable(attemptpath,attempts)
    nodeconfig=OUT/'cold-config.json'if mode.startswith('cold-')else configpath;env={**os.environ,'SDK10_TREASURY_LIVE_CONFIG':str(nodeconfig),'SDK10_TREASURY_LIVE_MODE':mode,'PATH':'/nonexistent'}
    with log.open('w')as stream:
     process=subprocess.Popen([str(binary),'-test.run=^TestOwnedLiveTreasury$','-test.v','-test.timeout=300s'],cwd=ROOT/'sdk/go',env=env,stdout=stream,stderr=subprocess.STDOUT);entry['pid']=process.pid;checkpoint['running_sdk10_jobs']=[v for v in checkpoint.get('running_sdk10_jobs',[])if v.get('kind')!='owned Go offline treasury']+[dict(kind='owned Go offline treasury',pid=process.pid,mode=mode,log=entry['log'])];durable(cp,checkpoint);durable(attemptpath,attempts)
     try:code=process.wait(timeout=310)
     except subprocess.TimeoutExpired:process.kill();process.wait();entry['status']='TIMEOUT';durable(attemptpath,attempts);raise
    entry.update(status='PASS'if code==0 else'FAIL',exit_code=code,ended_utc=now());checkpoint['running_sdk10_jobs']=[v for v in checkpoint.get('running_sdk10_jobs',[])if v.get('kind')!='owned Go offline treasury'];durable(cp,checkpoint);durable(attemptpath,attempts)
    if code:raise RuntimeError('Preserve original treasury evidence and inspect '+entry['log']+'; no automatic replay')
   try:
    if selected:run(selected)
    else:
     for mode in MODES:run(mode)
    for point,units in before.items():
     txid,index=point.split(':')
     for cli in (maincli,coldcli):
      v=cli('gettxout',txid,index,'true');assert v is not None and str(v['value'])==units,point
    if (public/'RESULT.json').exists():
     result=json.loads((public/'RESULT.json').read_text());assert result['status']=='PASS';durable(OUT/'RESULT.json',dict(status='PASS',core_commit=config['Core'],source_coinbase_height=config['source_height'],initial_height=config['initial_height'],final_height=maincli('getblockcount'),reserved_inputs_unchanged=before,public_blocks_imported=imported,source_chain_regenerated=False,application=result))
   finally:
    for name,cli in (('merchant-main',maincli),('merchant-cold',coldcli)):owned[name].update(height=cli('getblockcount'),tip=cli('getbestblockhash'),state='STOPPING')
    checkpoint['running_sdk10_jobs']=[v for v in checkpoint.get('running_sdk10_jobs',[])if v.get('kind')!='owned Go offline treasury'];checkpoint['updated_utc']=now();durable(cp,checkpoint)
 finally:
  for name in owned:
   process=ROOT/'.qualification/sdk8/fixtures'/name/'process.json'
   if process.exists()and json.loads(process.read_text()).get('state')=='STOPPED':owned[name]['state']='STOPPED'
  checkpoint['running_sdk10_jobs']=[v for v in checkpoint.get('running_sdk10_jobs',[])if v.get('kind')!='owned Go offline treasury'];durable(cp,checkpoint)
 print('PASS explicitly selected owned treasury stage(s); both Core nodes stopped')
if __name__=='__main__':main()
