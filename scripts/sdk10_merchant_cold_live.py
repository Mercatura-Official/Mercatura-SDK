#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned merchant cold handoff: two pinned nodes, public block transfer only."""
import datetime,hashlib,json,os,subprocess,sys,time
from sdk8_core_fixture import ROOT,core_fixture,durable,private_directory
from sdk10_merchant_live import OUT,source_inputs

MODES=('cold-prepare','cold-sign','treasury-request','treasury-import','treasury-send','treasury-confirm','treasury-out','treasury-out-confirm')
def now():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def main():
 if len(sys.argv)!=3 or sys.argv[1]!='--mode' or sys.argv[2]not in MODES:raise RuntimeError('Select one explicit owned merchant cold stage')
 mode=sys.argv[2];app=OUT/'application';cold=OUT/'cold';public=app/'cold-public'
 for path in (cold,public):path.mkdir(mode=0o700,parents=True,exist_ok=True);private_directory(path)
 build=json.loads((OUT/'BUILD_SOURCE_INPUTS.json').read_text());binary=OUT/'go-merchant.test';assert hashlib.sha256(binary.read_bytes()).hexdigest()==build['binary_sha256']and source_inputs()==build['sources'],'Rebuild changed qualification inputs first'
 cp=ROOT/'.qualification/sdk10/CONTINUATION.json';checkpoint=json.loads(cp.read_text());owned={v['name']:v for v in checkpoint['owned_fixtures']};config=json.loads((OUT/'owned-config.json').read_text());assert config['Owner']=='SDK10_GO_MERCHANT'
 attemptpath=OUT/'COLD_ATTEMPTS.json';attempts=json.loads(attemptpath.read_text())if attemptpath.exists()else dict(attempts=[])
 try:
  for v in owned.values():v['state']='STARTING'
  durable(cp,checkpoint)
  with core_fixture()as(mainroot,_mainrpc,maincli),core_fixture('merchant-cold')as(coldroot,_coldrpc,coldcli):
   for name,root,cli in [('merchant-main',mainroot,maincli),('merchant-cold',coldroot,coldcli)]:
    marker=json.loads((root/'owner.json').read_text());assert marker['nonce']==owned[name]['nonce']and marker['core_commit']==config['Core'];assert cli('getblockcount')==owned[name]['height']and cli('getbestblockhash')==owned[name]['tip'];owned[name].update(state='RUNNING',pid=json.loads((root/'process.json').read_text())['pid'])
   durable(cp,checkpoint)
   def sync():
    first,last=coldcli('getblockcount')+1,maincli('getblockcount');assert first-1<=last and coldcli('getblockhash',str(first-1))==maincli('getblockhash',str(first-1))
    for height in range(first,last+1):assert coldcli('submitblock',maincli('getblock',maincli('getblockhash',str(height)),'0'))is None
    return max(0,last-first+1)
   imported=sync();coldcli('setnetworkactive','false')
   for name in ('sdk8-faucet','sdk10-go-merchant-deposit-a','sdk10-go-merchant-deposit-b','sdk10-go-merchant-finance','sdk10-go-merchant-finance-qualified','sdk10-go-merchant-sweep'):
    if name not in maincli('listwallets'):maincli('loadwallet',name)
   for name in ('sdk10-go-cold-original','sdk10-go-cold-restored','sdk10-go-merchant-cold-restored'):
    if name in [v['name']for v in coldcli('listwalletdir')['wallets']]and name not in coldcli('listwallets'):coldcli('loadwallet',name)
   before={}
   for point in checkpoint['never_spend_retained_outpoints']:
    txid,index=point.split(':');v=maincli('gettxout',txid,index,'true');assert v is not None;before[point]=str(v['value'])
   state=json.loads((app/'STATE.json').read_text());coldowner=json.loads((coldroot/'owner.json').read_text());coldconfig=dict(Owner='SDK10_GO_MERCHANT_COLD',Core=config['Core'],Root=str(cold),Cookie=str(coldroot/'node/regtest/.cookie'),Port=coldowner['rpc_port'],FixtureNonce=coldowner['nonce'],HotAnchor=state['finance-qualified-anchor']);durable(OUT/'cold-config.json',coldconfig)
   if mode in ('treasury-confirm','treasury-out-confirm'):
    key='merchant-cold-in'if mode=='treasury-confirm'else'merchant-cold-out';txid=state[key+'-txid'];observed=maincli('getrawtransaction',txid,'true')
    if observed.get('confirmations',0)<1:
     mining=OUT/(key+'-confirmation-mining.json')
     if mining.exists():raise RuntimeError('Reconcile original cold-operation mining intent')
     durable(mining,dict(stage='BEFORE_MINING',txid=txid,height=maincli('getblockcount')));blocks=maincli('generatetoaddress','1',config['Change'],rpc_timeout=120);durable(mining,dict(stage='MINED',blocks=blocks,txid=txid));imported+=sync()
   for cli,wallet in [(maincli,'sdk10-go-merchant-finance-qualified'),(coldcli,'sdk10-go-cold-original')]:
    deadline=time.monotonic()+60
    while True:
     info=cli('-rpcwallet='+wallet,'getwalletinfo')
     if info.get('accounting_complete')is True and info.get('pq_group_catchup_pending')is False:break
     if info.get('pq_group_catchup_error')or time.monotonic()>deadline:raise RuntimeError('Owned native recovery incomplete')
     time.sleep(.1)
   entry=dict(mode=mode,status='RUNNING',started_utc=now(),binary_sha256=build['binary_sha256']);log=OUT/f'cold-{len(attempts["attempts"])+1:03d}-{mode}.log';entry['log']=str(log.relative_to(ROOT));attempts['attempts'].append(entry);durable(attemptpath,attempts)
   try:
    env={**os.environ,'PATH':'/nonexistent','SDK10_MERCHANT_LIVE_MODE':mode};test='TestOwnedLiveMerchant'
    if mode.startswith('cold-'):env['SDK10_MERCHANT_COLD_CONFIG']=str(OUT/'cold-config.json');test='TestOwnedLiveMerchantCold'
    else:env['SDK10_MERCHANT_LIVE_CONFIG']=str(OUT/'owned-config.json')
    with log.open('w')as stream:
     child=subprocess.Popen([str(binary),'-test.run=^'+test+'$','-test.v','-test.timeout=300s'],cwd=ROOT/'sdk/go',env=env,stdout=stream,stderr=subprocess.STDOUT);entry['pid']=child.pid;checkpoint['running_sdk10_jobs']=[dict(kind='owned merchant cold qualification',mode=mode,pid=child.pid,log=entry['log'])];durable(cp,checkpoint);durable(attemptpath,attempts)
     try:code=child.wait(timeout=310)
     except subprocess.TimeoutExpired:child.kill();child.wait();entry['status']='TIMEOUT';durable(attemptpath,attempts);raise
    entry.update(status='PASS'if code==0 else'FAIL',exit_code=code,ended_utc=now());durable(attemptpath,attempts)
    if code:raise RuntimeError('Preserve original cold evidence; no financial replay; inspect '+entry['log'])
    for point,units in before.items():
     txid,index=point.split(':')
     for cli in (maincli,coldcli):
      v=cli('gettxout',txid,index,'true');assert v is not None and str(v['value'])==units
    durable(OUT/(mode+'-receipt.json'),dict(status='PASS',mode=mode,core_commit=config['Core'],never_spend_inputs_unchanged=before,main_height=maincli('getblockcount'),cold_height=coldcli('getblockcount'),public_blocks_imported=imported,source_chain_regenerated=False,application_subprocess_dependencies=[]))
   finally:
    for name,cli in [('merchant-main',maincli),('merchant-cold',coldcli)]:owned[name].update(height=cli('getblockcount'),tip=cli('getbestblockhash'),state='STOPPING')
    checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint)
 finally:
  for name in owned:
   process=ROOT/'.qualification/sdk8/fixtures'/name/'process.json'
   if process.exists()and json.loads(process.read_text()).get('state')=='STOPPED':owned[name]['state']='STOPPED'
  checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint)
 print('PASS explicit owned merchant '+mode+'; both Core nodes stopped')
if __name__=='__main__':main()
