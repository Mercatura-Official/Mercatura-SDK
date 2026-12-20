#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned fixture lifecycle/mining; independently compiled Go executes merchants.

Each explicit stage retains original intents/claims/signatures on failure. The
controller never automatically replays a failed financial stage or adopts a PID.
"""
import datetime,hashlib,json,os,subprocess,sys,time
from sdk8_core_fixture import ROOT,core_fixture,durable,private_directory
from mercatura.amounts import Amount

OUT=ROOT/'.qualification/sdk10/merchant/live'
MODES=('prepare','fund','observe','settle','watch','prepare-finance','complete-funding','settle-finance','finance-ready','refund-partial','refund-partial-resume','refund-partial-confirm','refund-full','refund-full-confirm','payout-batch','payout-confirm','consolidation-group','consolidation-confirm','merchant-reorg','merchant-recover')
def now():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def source_inputs():return {str(p.relative_to(ROOT)):hashlib.sha256(p.read_bytes()).hexdigest()for p in sorted((ROOT/'sdk/go').rglob('*.go'))}
def main():
 if len(sys.argv)!=3 or sys.argv[1]!='--mode'or sys.argv[2]not in MODES:raise RuntimeError('Select one explicit owned merchant mode')
 mode=sys.argv[2];OUT.mkdir(parents=True,mode=0o700,exist_ok=True);private_directory(OUT);app=OUT/'application';app.mkdir(mode=0o700,exist_ok=True);private_directory(app)
 binary=OUT/'go-merchant.test';build=json.loads((OUT/'BUILD_SOURCE_INPUTS.json').read_text());assert hashlib.sha256(binary.read_bytes()).hexdigest()==build['binary_sha256'];assert source_inputs()==build['sources'],'Rebuild changed owned test inputs first'
 cp=ROOT/'.qualification/sdk10/CONTINUATION.json';checkpoint=json.loads(cp.read_text());owned=next(v for v in checkpoint['owned_fixtures']if v['name']=='merchant-main')
 configpath=OUT/'owned-config.json';attemptpath=OUT/'ATTEMPTS.json';attempts=json.loads(attemptpath.read_text())if attemptpath.exists()else dict(attempts=[])
 try:
  owned['state']='STARTING';durable(cp,checkpoint)
  with core_fixture()as(root,_guard,cli):
   marker=json.loads((root/'owner.json').read_text());assert marker['nonce']==owned['nonce'];assert cli('getblockcount')==owned['height']and cli('getbestblockhash')==owned['tip'],'Owned chain/checkpoint mismatch';owned.update(state='RUNNING',pid=json.loads((root/'process.json').read_text())['pid']);durable(cp,checkpoint)
   if 'sdk8-faucet'not in cli('listwallets'):cli('loadwallet','sdk8-faucet')
   if configpath.exists():config=json.loads(configpath.read_text());assert config['Owner']=='SDK10_GO_MERCHANT'and config['FixtureNonce']==marker['nonce']
   else:
    assert mode=='prepare';source=None
    for height in range(18,70):
     txid=cli('getblock',cli('getblockhash',str(height)),'1')['tx'][0];v=cli('gettxout',txid,'0','true')
     if txid+':0'in checkpoint['never_spend_retained_outpoints']or v is None or v.get('coinbase')is not True or v['confirmations']<101:continue
     units=Amount.from_rpc(v['value']).units
     if units<=10000:continue
     script=v.get('scriptPubKey',{});addresses=script.get('addresses',[]);address=script.get('address',addresses[0]if len(addresses)==1 else None)
     assert address is not None and cli('-rpcwallet=sdk8-faucet','getaddressinfo',address)['ismine']is True,'Funding is not owned by the fixture faucet'
     source=(height,txid,units);break
    assert source is not None,'No owned mature unreserved source';change=json.loads((root/'preparation.json').read_text())['mining_address'];assert cli('-rpcwallet=sdk8-faucet','getaddressinfo',change)['ismine']is True
    config=dict(Owner='SDK10_GO_MERCHANT',Core=checkpoint['core']['commit'],Root=str(app),Cookie=str(root/'node/regtest/.cookie'),Port=marker['rpc_port'],Source=source[1],SourceUnits=str(source[2]),SourceHeight=source[0],Change=change,FixtureNonce=marker['nonce'],initial_height=owned['height'],initial_tip=owned['tip']);durable(configpath,config)
   before={}
   for point in checkpoint['never_spend_retained_outpoints']:
    txid,index=point.split(':');v=cli('gettxout',txid,index,'true');assert v is not None;before[point]=str(v['value'])
   for name in ('sdk10-go-merchant-deposit-a','sdk10-go-merchant-deposit-b','sdk10-go-merchant-finance','sdk10-go-merchant-finance-qualified','sdk10-go-merchant-sweep'):
    if name in [v['name']for v in cli('listwalletdir')['wallets']]and name not in cli('listwallets'):cli('loadwallet',name)
   if mode in ('settle','settle-finance'):
    state=json.loads((app/'STATE.json').read_text());txid=state['funding-txid'if mode=='settle'else'second-funding-txid'];observed=cli('getrawtransaction',txid,'true')
    if observed.get('confirmations',0)<6:
     mining=OUT/('six-confirmation-mining.json'if mode=='settle'else'second-six-confirmation-mining.json')
     if mining.exists():raise RuntimeError('Reconcile original mining intent first')
     count=6-max(0,observed.get('confirmations',0));durable(mining,dict(stage='BEFORE_MINING',height=cli('getblockcount'),txid=txid,count=count));blocks=cli('generatetoaddress',str(count),config['Change'],rpc_timeout=120);durable(mining,dict(stage='MINED',blocks=blocks,txid=txid));assert cli('getrawtransaction',txid,'true')['confirmations']>=6
   if mode in ('refund-partial-confirm','refund-full-confirm','payout-confirm','consolidation-confirm'):
    state=json.loads((app/'STATE.json').read_text());key={'refund-partial-confirm':'partial-refund','refund-full-confirm':'full-refund','payout-confirm':'payout-batch','consolidation-confirm':'group-consolidation'}[mode];txid=state[key+'-txid'];observed=cli('getrawtransaction',txid,'true')
    if observed.get('confirmations',0)<1:
     mining=OUT/(key+'-confirmation-mining.json')
     if mining.exists():raise RuntimeError('Reconcile original financial mining intent first')
     durable(mining,dict(stage='BEFORE_MINING',height=cli('getblockcount'),txid=txid,count=1));blocks=cli('generatetoaddress','1',config['Change'],rpc_timeout=120);durable(mining,dict(stage='MINED',blocks=blocks,txid=txid))
   if mode in ('merchant-reorg','merchant-recover'):
    state=json.loads((app/'STATE.json').read_text());reorg=OUT/'merchant-original-reorganization.json'
    if mode=='merchant-reorg':
     if reorg.exists():
      reorg_marker=json.loads(reorg.read_text());assert reorg_marker['stage']=='INVALIDATED'and cli('getblockcount')==reorg_marker['orphaned_height'],'Inspect original reorganization intent first'
     else:
      transaction=cli('getrawtransaction',state['funding-txid'],'true');block=transaction['blockhash'];reorg_marker=dict(stage='BEFORE_INVALIDATE',target_block=block,original_height=cli('getblockcount'),original_tip=cli('getbestblockhash'));durable(reorg,reorg_marker);cli('invalidateblock',block);reorg_marker.update(stage='INVALIDATED',orphaned_height=cli('getblockcount'));durable(reorg,reorg_marker)
    else:
     reorg_marker=json.loads(reorg.read_text())
     if reorg_marker['stage']=='INVALIDATED':
      reorg_marker['stage']='BEFORE_RECONSIDER';durable(reorg,reorg_marker);cli('reconsiderblock',reorg_marker['target_block']);assert cli('getblockcount')==reorg_marker['original_height']and cli('getbestblockhash')==reorg_marker['original_tip'];reorg_marker['stage']='RECOVERED';durable(reorg,reorg_marker)
     else:assert reorg_marker['stage']=='RECOVERED'and cli('getblockcount')==reorg_marker['original_height']and cli('getbestblockhash')==reorg_marker['original_tip']
   for name in ('sdk10-go-merchant-deposit-a','sdk10-go-merchant-deposit-b','sdk10-go-merchant-finance','sdk10-go-merchant-finance-qualified','sdk10-go-merchant-sweep'):
    if name not in cli('listwallets'):continue
    deadline=time.monotonic()+60
    while True:
     v=cli('-rpcwallet='+name,'getwalletinfo')
     if v.get('accounting_complete')is True and v.get('pq_group_catchup_pending')is False:break
     if v.get('pq_group_catchup_error')or time.monotonic()>=deadline:raise RuntimeError('Owned Core native recovery incomplete')
     time.sleep(.1)
   entry=dict(mode=mode,status='RUNNING',started_utc=now(),binary_sha256=build['binary_sha256'],source_inputs_sha256=hashlib.sha256(json.dumps(build['sources'],sort_keys=True,separators=(',',':')).encode()).hexdigest());log=OUT/f'{len(attempts["attempts"])+1:03d}-{mode}.log';entry['log']=str(log.relative_to(ROOT));attempts['attempts'].append(entry)
   try:
    with log.open('w')as stream:
     env={**os.environ,'SDK10_MERCHANT_LIVE_CONFIG':str(configpath),'SDK10_MERCHANT_LIVE_MODE':mode,'PATH':'/nonexistent'};process=subprocess.Popen([str(binary),'-test.run=^TestOwnedLiveMerchant$','-test.v','-test.timeout=300s'],cwd=ROOT/'sdk/go',env=env,stdout=stream,stderr=subprocess.STDOUT);entry['pid']=process.pid;checkpoint['running_sdk10_jobs']=[dict(kind='owned Go merchant qualification',pid=process.pid,mode=mode,fixture='merchant-main',log=entry['log'])];durable(cp,checkpoint);durable(attemptpath,attempts)
     try:code=process.wait(timeout=310)
     except subprocess.TimeoutExpired:process.kill();process.wait();entry['status']='TIMEOUT';durable(attemptpath,attempts);raise
    entry.update(status='PASS'if code==0 else'FAIL',exit_code=code,ended_utc=now());durable(attemptpath,attempts)
    if code:raise RuntimeError('Retain all original merchant intents/claims/signatures; inspect '+entry['log']+'; no automatic financial replay')
    for point,units in before.items():
     txid,index=point.split(':');v=cli('gettxout',txid,index,'true');assert v is not None and str(v['value'])==units
    durable(OUT/(mode+'-receipt.json'),dict(status='PASS',mode=mode,core_commit=config['Core'],fixture_nonce=marker['nonce'],initial_height=config['initial_height'],current_height=cli('getblockcount'),source_coinbase_height=config['SourceHeight'],never_spend_inputs_unchanged=before,source_chain_regenerated=False,binary_sha256=build['binary_sha256']))
   finally:owned.update(height=cli('getblockcount'),tip=cli('getbestblockhash'),state='STOPPING');checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint)
 finally:
  process=ROOT/'.qualification/sdk8/fixtures/merchant-main/process.json'
  if process.exists()and json.loads(process.read_text()).get('state')=='STOPPED':owned['state']='STOPPED'
  checkpoint['running_sdk10_jobs']=[];durable(cp,checkpoint)
 print('PASS explicit owned merchant '+mode+'; Core stopped')
if __name__=='__main__':main()
