#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Own isolated Core lifecycle and synthetic funding; installed Node executes all SDK merchant functionality."""
from contextlib import ExitStack
from types import SimpleNamespace
import hashlib,json,os,re,subprocess,time
from sdk8_core_fixture import ROOT,CORE,core_fixture,durable,private_directory
from sdk8_cold_fixture_prepare import sync_blocks
from mercatura.amounts import Amount

OUT=ROOT/'.qualification/sdk9/merchant-live';PACKAGE=ROOT/'.qualification/sdk9/package-12';BODY=ROOT/'sdk/typescript/tests/merchant-live.mjs'
def read(path):return json.loads(path.read_text()) if path.exists() else None
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()

def main():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=True);private_directory(OUT)
 assert subprocess.run(['git','check-ignore','--quiet',str(OUT.relative_to(ROOT))+'/PRIVATE'],cwd=ROOT).returncode==0
 if (read(OUT/'RESULT.json') or {}).get('status')=='PASS':raise RuntimeError('Reuse completed original merchant financial qualification; do not repeat')
 package=read(PACKAGE/'RESULT.json') or read(PACKAGE/'PROGRESS.json');assert package and package['source_executions']>=81 and package['installed_executions']>=162,'Both Node22 installed module formats must pass before live execution'
 hashes=package['content_sha256'];assert all(sha(ROOT/'sdk/typescript'/name)==digest for name,digest in hashes.items())
 pipeline=read(OUT/'PIPELINE.json') or dict(stage='INITIAL',completed=[],attempts=[]);durable(OUT/'PIPELINE.json',pipeline)
 with ExitStack() as stack:
  main_root,_,cli=stack.enter_context(core_fixture('merchant-main'));cold_root,_,cold_cli=stack.enter_context(core_fixture('merchant-cold'));owner=read(main_root/'owner.json');cold_owner=read(cold_root/'owner.json')
  assert owner['nonce']=='66dbf56c-98ce-47e4-8ff6-65e6ce1a36b5' and cold_owner['nonce']=='8c2b6073-d496-4d74-b2dc-cb40bce80643'
  cold_cli('setnetworkactive','false');assert cold_cli('getnetworkinfo')['connections']==0 and cold_cli('getnetworkinfo')['networkactive'] is False
  for name in ['sdk8-faucet','sdk9-core-finance']:
   assert name in [v['name'] for v in cli('listwalletdir')['wallets']]
   if name not in cli('listwallets'):cli('loadwallet',name)
  holds=[]
  for category in ['live-transactions','live-wallets','live-groups']:
   for point in read(ROOT/f'.qualification/sdk9/{category}/RETAINED_OFFLINE_INPUTS.json')['outpoints']:
    txid,vout=point.split(':');assert cli('gettxout',txid,vout,'true') is not None;holds.append(point)
  cfg=read(OUT/'CONFIG.json')
  if cfg is None:
   prep=read(main_root/'preparation.json');initial=cli('getblockcount');assert initial==164,'Inspect any subsequent owned fixture continuation before initial funding'
   source=None
   for height in range(11,min(40,initial-99)):
    txid=cli('getblock',cli('getblockhash',str(height)),'1')['tx'][0];utxo=cli('gettxout',txid,'0','true')
    if not utxo or utxo['coinbase'] is not True or utxo['confirmations']<101:continue
    info=cli('-rpcwallet=sdk8-faucet','getaddressinfo',prep['mining_address']);assert info['ismine'] is True and info['scriptPubKey']==utxo['scriptPubKey']['hex']
    units=Amount.from_rpc(utxo['value']).units
    if units>20000:source=(height,txid,units);break
   if source is None:raise RuntimeError('No independently verified owned mature unused input; do not regenerate chain')
   installed=PACKAGE/'consumer-22/node_modules/@mercatura/sdk';cfg=dict(schema_version=1,owner='SDK9_MERCHANT_QUALIFICATION',core_commit=CORE,fixture_nonce=owner['nonce'],cold_fixture_nonce=cold_owner['nonce'],evidence_root=str(OUT),port=owner['rpc_port'],cookie=str(main_root/'node/regtest/.cookie'),cold_port=cold_owner['rpc_port'],cold_cookie=str(cold_root/'node/regtest/.cookie'),initial_height=initial,initial_tip=cli('getbestblockhash'),source_height=source[0],source_txid=source[1],source_units=str(source[2]),faucet_wallet='sdk8-faucet',faucet_change=prep['mining_address'],archive_sha256=package['archive_sha256'],package_content_sha256=hashes,addon_path=str(installed/'dist/native/mercatura.node'),native_library=str(ROOT/'build/sdk7-native-install/lib/libmercatura.so'),retained_offline_inputs=holds,started_utc=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime()));durable(OUT/'CONFIG.json',cfg)
  assert cfg['archive_sha256']==package['archive_sha256'] and cfg['package_content_sha256']==hashes
  assert cli('getblockhash',str(cfg['initial_height']))==cfg['initial_tip'] and cli('getblock',cli('getblockhash',str(cfg['source_height'])),'1')['tx'][0]==cfg['source_txid']
  def node(mode):
   if mode in pipeline['completed']:return
   version='22.24.0';fmt='cjs' if mode.startswith('cold-') else 'esm';installed=PACKAGE/'consumer-22/node_modules/@mercatura/sdk'
   assert all(sha(installed/file)==digest for file,digest in hashes.items())
   body=BODY.read_text().replace("'../dist/esm/index.js'",repr(str(installed/f'dist/{fmt}/index.js')))
   if fmt=='cjs':body=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire as __merchantRequire}from'node:module';const{"+m[1]+"}=__merchantRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",body)
   index=len(pipeline['attempts'])+1;app=OUT/f'application-{index:03d}-{mode}.mjs';app.write_text(body);app.chmod(0o600);log=OUT/f'{index:03d}-{mode}.txt';attempt=dict(mode=mode,node=version,format=fmt,status='RUNNING',application_sha256=sha(app),log=str(log.relative_to(ROOT)),archive_sha256=cfg['archive_sha256']);pipeline['attempts'].append(attempt);pipeline['stage']='RUNNING_'+mode;durable(OUT/'PIPELINE.json',pipeline)
   executable=ROOT/f'.qualification/sdk9-10/toolchains/node-v{version}-linux-x64/bin/node'
   with log.open('w')as stream:result=subprocess.run([str(executable),str(app)],cwd=ROOT,env={**os.environ,'PATH':'/nonexistent','SDK9_MERCHANT_CONFIG':str(OUT/'CONFIG.json'),'SDK9_MERCHANT_MODE':mode},stdout=stream,stderr=subprocess.STDOUT,timeout=1200)
   log.chmod(0o600);attempt.update(exit_code=result.returncode,status='PASS'if result.returncode==0 else'FAIL',log_sha256=sha(log));durable(OUT/'PIPELINE.json',pipeline)
   if result.returncode:raise RuntimeError('Investigate actual preserved failure before correction or continuing: '+str(log.relative_to(ROOT)))
   pipeline['completed'].append(mode);pipeline['stage']='COMPLETE_'+mode;durable(OUT/'PIPELINE.json',pipeline);print('PASS owned merchant '+mode,flush=True)
  def mine(label,count,txids=()):
   file=OUT/(label+'-MINING.json');record=read(file)
   if record is None:record=dict(stage='BEFORE_MINING',height=cli('getblockcount'),tip=cli('getbestblockhash'),target=cli('getblockcount')+count,count=count,txids=list(txids));durable(file,record)
   assert record['count']==count and record['txids']==list(txids)
   if record['stage']=='BEFORE_MINING':
    current=cli('getblockcount')
    if current==record['height']:
     assert cli('getbestblockhash')==record['tip'];cli('generatetoaddress',str(count),cfg['faucet_change'],rpc_timeout=180)
    elif current!=record['target']:raise RuntimeError('Interrupted mining requires exact original chain reconciliation')
    assert cli('getblockcount')==record['target'];record.update(stage='MINED',block_hash=cli('getbestblockhash'));durable(file,record)
   assert cli('getblockhash',str(record['target']))==record['block_hash']
   for txid in txids:assert cli('getrawtransaction',txid,'true').get('confirmations',0)>0
  sync_blocks(SimpleNamespace(cli=cli),cold_cli)
  node('prepare');node('prepare-public');node('cold-prepare');node('bootstrap');bootstrap=read(OUT/'online/BOOTSTRAP.json');mine('bootstrap',1,[bootstrap['txid']]);node('observe');mine('merchant-threshold',5,[bootstrap['txid']]);node('settle');node('public-monitor')
  reorg=read(OUT/'REORGANIZATION.json')
  if reorg is None:reorg=dict(stage='BEFORE_INVALIDATE',block=cli('getbestblockhash'),height=cli('getblockcount'),receipt_block=cli('getrawtransaction',bootstrap['txid'],'true')['blockhash']);durable(OUT/'REORGANIZATION.json',reorg)
  if reorg['stage']=='BEFORE_INVALIDATE':
   if cli('getbestblockhash')==reorg['block']:cli('invalidateblock',reorg['block'])
   assert cli('getblockcount')==reorg['height']-1 and cli('getblockheader',reorg['receipt_block'])['confirmations']==5;reorg['stage']='INVALIDATED';durable(OUT/'REORGANIZATION.json',reorg)
  if reorg['stage']=='INVALIDATED':node('confirmation-loss');cli('reconsiderblock',reorg['block']);assert cli('getbestblockhash')==reorg['block'];reorg['stage']='RECONSIDERED';durable(OUT/'REORGANIZATION.json',reorg)
  node('events');node('events-restart');node('partial-completion');mine('partial-completion',1,[read(OUT/'online/PARTIAL_COMPLETION.json')['txid']]);node('confirm-partial')
  for label in ['refund-partial','refund-rest','refund-excess','payout','consolidate','treasury-out']:
   node(label);tx=read(OUT/'online'/(label+'-TX.json'));mine(label,1,[tx['txid']]);node('confirm-'+label)
  sync_blocks(SimpleNamespace(cli=cli),cold_cli);node('request-replenishment');node('cold-sign');node('import-replenishment');mine('replenishment',1,[read(OUT/'online/replenishment-TX.json')['txid']]);node('confirm-replenishment');sync_blocks(SimpleNamespace(cli=cli),cold_cli);node('cold-verify-restored');node('events-finance');node('final')
  for point in holds:
   txid,vout=point.split(':');assert cli('gettxout',txid,vout,'true')is not None
  final_package=read(PACKAGE/'RESULT.json');assert final_package and final_package['status']=='PASS' and final_package['archive_sha256']==cfg['archive_sha256'],'Full package matrix remains mandatory'
  result=read(OUT/'APPLICATION_RESULT.json');assert result and result['status']=='PASS';result.update(fixture_nonce=owner['nonce'],cold_fixture_nonce=cold_owner['nonce'],mature_chain_regenerated=False,retained_offline_inputs_unchanged=holds,main_final_tip=cli('getbestblockhash'),cold_final_height=cold_cli('getblockcount'),cold_network_active=False,actual_attempts=len(pipeline['attempts']),failed_attempts=sum(a['status']=='FAIL'for a in pipeline['attempts']),completed_modes=pipeline['completed'],node_state_after_context='STOPPED');durable(OUT/'RESULT.json',result);pipeline['stage']='QUALIFIED';durable(OUT/'PIPELINE.json',pipeline)
 print('PASS installed independent TypeScript merchant live workflows; owned nodes stopped',flush=True)
if __name__=='__main__':main()
