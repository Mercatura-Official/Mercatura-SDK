#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned node lifecycle, block import and synthetic funding selection. Node implements the SDK exchange workflows."""
from contextlib import ExitStack
from types import SimpleNamespace
import hashlib,json,os,re,subprocess,time
from sdk8_core_fixture import ROOT,CORE,core_fixture,durable,private_directory
from sdk8_cold_fixture_prepare import sync_blocks
from mercatura.amounts import Amount
OUT=ROOT/'.qualification/sdk9/exchange-live';PACKAGE=ROOT/'.qualification/sdk9/package-11-corrected';BODY=ROOT/'sdk/typescript/tests/exchange-live.mjs'
def read(file):return json.loads(file.read_text()) if file.exists() else None
def sha(file):return hashlib.sha256(file.read_bytes()).hexdigest()
def main():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=True);private_directory(OUT)
 assert subprocess.run(['git','check-ignore','--quiet',str(OUT.relative_to(ROOT))+'/OWNER_PRIVATE'],cwd=ROOT).returncode==0
 if (read(OUT/'RESULT.json') or {}).get('status')=='PASS':raise RuntimeError('Reuse completed SDK9 exchange financial execution; do not repeat it')
 qualification=read(PACKAGE/'RESULT.json') or read(PACKAGE/'PROGRESS.json');assert qualification and qualification['source_executions']==228 and qualification['installed_executions']>=228,'Both runtime source gates and both Node22 installed formats must pass before live work'
 hashes=qualification['content_sha256'];assert all(sha(ROOT/'sdk/typescript'/file)==digest for file,digest in hashes.items())
 pipeline=read(OUT/'PIPELINE.json') or dict(stage='INITIAL',completed=[],attempts=[]);durable(OUT/'PIPELINE.json',pipeline)
 with ExitStack() as stack:
  main_root,_main_rpc,cli=stack.enter_context(core_fixture('merchant-main'));cold_root,_cold_rpc,cold_cli=stack.enter_context(core_fixture('merchant-cold'))
  owner=read(main_root/'owner.json');cold_owner=read(cold_root/'owner.json');assert owner['nonce']=='66dbf56c-98ce-47e4-8ff6-65e6ce1a36b5';assert cold_owner['nonce']=='8c2b6073-d496-4d74-b2dc-cb40bce80643'
  cold_cli('setnetworkactive','false');assert cold_cli('getnetworkinfo')['connections']==0 and cold_cli('getnetworkinfo')['networkactive'] is False
  for name in ['sdk8-faucet','sdk9-core-finance']:
   assert name in [v['name'] for v in cli('listwalletdir')['wallets']]
   if name not in cli('listwallets'):cli('loadwallet',name)
  holds=[]
  for category in ['live-transactions','live-wallets','live-groups']:
   for point in read(ROOT/f'.qualification/sdk9/{category}/RETAINED_OFFLINE_INPUTS.json')['outpoints']:
    txid,vout=point.split(':');assert cli('gettxout',txid,vout,'true') is not None;holds.append(point)
  config=read(OUT/'CONFIG.json')
  if config is None:
   preparation=read(main_root/'preparation.json');initial=cli('getblockcount');source=None
   for height in range(10,min(40,initial-99)):
    txid=cli('getblock',cli('getblockhash',str(height)),'1')['tx'][0];utxo=cli('gettxout',txid,'0','true')
    if not utxo or utxo['coinbase'] is not True or utxo['confirmations']<101:continue
    info=cli('-rpcwallet=sdk8-faucet','getaddressinfo',preparation['mining_address']);assert info['ismine'] is True and info['scriptPubKey']==utxo['scriptPubKey']['hex'];units=Amount.from_rpc(utxo['value']).units
    if units>40000:source=(height,txid,units);break
   if source is None:raise RuntimeError('No verified owned mature unused synthetic funding output; do not regenerate mature chain')
   config=dict(schema_version=1,owner='SDK9_EXCHANGE_QUALIFICATION',core_commit=CORE,fixture_nonce=owner['nonce'],cold_fixture_nonce=cold_owner['nonce'],evidence_root=str(OUT),port=owner['rpc_port'],cookie=str(main_root/'node/regtest/.cookie'),cold_port=cold_owner['rpc_port'],cold_cookie=str(cold_root/'node/regtest/.cookie'),initial_height=initial,initial_tip=cli('getbestblockhash'),source_height=source[0],source_txid=source[1],source_units=str(source[2]),faucet_wallet='sdk8-faucet',faucet_change=preparation['mining_address'],archive_sha256=qualification['archive_sha256'],package_content_sha256=hashes,retained_offline_inputs=holds,started_utc=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime()))
   durable(OUT/'CONFIG.json',config)
  assert config['fixture_nonce']==owner['nonce'] and config['cold_fixture_nonce']==cold_owner['nonce'] and config['archive_sha256']==qualification['archive_sha256'] and config['package_content_sha256']==hashes
  assert cli('getblockhash',str(config['initial_height']))==config['initial_tip'];assert cli('getblock',cli('getblockhash',str(config['source_height'])),'1')['tx'][0]==config['source_txid']
  def node(mode):
   if mode in pipeline['completed']:return
   major,version,fmt=(22,'22.24.0','cjs') if mode.startswith('cold-') else (24,'24.24.0','esm');installed=PACKAGE/f'consumer-{major}/node_modules/@mercatura/sdk';assert all(sha(installed/file)==digest for file,digest in hashes.items())
   source=BODY.read_text().replace("'../dist/esm/index.js'",repr(str(installed/f'dist/{fmt}/index.js')))
   if fmt=='cjs':source=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire as __exchangeRequire}from'node:module';const{"+m[1]+"}=__exchangeRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",source)
   index=len(pipeline['attempts'])+1;script=OUT/f'application-{index:03d}-{mode}.mjs';script.write_text(source);script.chmod(0o600);log=OUT/f'{index:03d}-{mode}.txt';attempt=dict(mode=mode,node=version,format=fmt,status='RUNNING',application_sha256=sha(script),log=str(log.relative_to(ROOT)),archive_sha256=config['archive_sha256']);pipeline['attempts'].append(attempt);pipeline['stage']='RUNNING_'+mode;durable(OUT/'PIPELINE.json',pipeline)
   executable=ROOT/f'.qualification/sdk9-10/toolchains/node-v{version}-linux-x64/bin/node'
   with log.open('w') as stream:result=subprocess.run([str(executable),str(script)],cwd=ROOT,env={**os.environ,'PATH':'/nonexistent','SDK9_EXCHANGE_CONFIG':str(OUT/'CONFIG.json'),'SDK9_EXCHANGE_MODE':mode},stdout=stream,stderr=subprocess.STDOUT,timeout=900)
   log.chmod(0o600);attempt.update(exit_code=result.returncode,status='PASS' if result.returncode==0 else 'FAIL',log_sha256=sha(log));durable(OUT/'PIPELINE.json',pipeline)
   if result.returncode:raise RuntimeError('Investigate actual preserved failure before correction or continuation: '+str(log.relative_to(ROOT)))
   pipeline['completed'].append(mode);pipeline['stage']='COMPLETE_'+mode;durable(OUT/'PIPELINE.json',pipeline);print('PASS owned exchange '+mode,flush=True)
  def mine(label,count,txids=()):
   file=OUT/(label+'-MINING.json');record=read(file)
   if record is None:record=dict(stage='BEFORE_MINING',height=cli('getblockcount'),tip=cli('getbestblockhash'),target=cli('getblockcount')+count,count=count,txids=list(txids));durable(file,record)
   assert record['count']==count and record['txids']==list(txids)
   if record['stage']=='BEFORE_MINING':
    current=cli('getblockcount')
    if current==record['height']:
     assert cli('getbestblockhash')==record['tip'];cli('generatetoaddress',str(count),config['faucet_change'],rpc_timeout=180)
    elif current!=record['target']:raise RuntimeError('Interrupted mining requires exact recorded chain reconciliation')
    assert cli('getblockcount')==record['target'];record.update(stage='MINED',block_hash=cli('getbestblockhash'));durable(file,record)
   assert cli('getblockhash',str(record['target']))==record['block_hash']
   for txid in txids:assert cli('getrawtransaction',txid,'true').get('confirmations',0)>0
  imported=sync_blocks(SimpleNamespace(cli=cli),cold_cli);pipeline['initial_imported_public_blocks']=pipeline.get('initial_imported_public_blocks',imported);durable(OUT/'PIPELINE.json',pipeline)
  node('prepare');node('cold-prepare');node('bootstrap');bootstrap=read(OUT/'online/BOOTSTRAP.json');mine('bootstrap',1,[bootstrap['txid']]);node('observe');mine('exchange-threshold',23,[bootstrap['txid']]);node('settle')
  reorg=read(OUT/'REORGANIZATION.json')
  if reorg is None:reorg=dict(stage='BEFORE_INVALIDATE',block=cli('getbestblockhash'),height=cli('getblockcount'),receipt_block=cli('getrawtransaction',bootstrap['txid'],'true')['blockhash']);durable(OUT/'REORGANIZATION.json',reorg)
  if reorg['stage']=='BEFORE_INVALIDATE':
   if cli('getbestblockhash')==reorg['block']:cli('invalidateblock',reorg['block'])
   assert cli('getblockcount')==reorg['height']-1;assert cli('getblockheader',reorg['receipt_block'])['confirmations']==23;reorg['stage']='INVALIDATED';durable(OUT/'REORGANIZATION.json',reorg)
  if reorg['stage']=='INVALIDATED':
   node('confirmation-loss');cli('reconsiderblock',reorg['block']);assert cli('getbestblockhash')==reorg['block'];reorg['stage']='RECONSIDERED';durable(OUT/'REORGANIZATION.json',reorg)
  node('withdraw');withdrawal=read(OUT/'online/uncertain-withdrawal-ORIGINAL.json');mine('withdrawal',1,[withdrawal['txid']]);node('confirm-withdrawal')
  node('batch');batch=read(OUT/'online/ordered-batch-ORIGINAL.json');mine('batch',1,[batch['txid']]);node('confirm-batch')
  node('consolidate');consolidation=read(OUT/'online/group-consolidation-ORIGINAL.json');mine('consolidation',1,[consolidation['txid']]);node('confirm-consolidation')
  node('treasury-out');outgoing=read(OUT/'online/hot-to-cold-ORIGINAL.json');mine('treasury-out',1,[outgoing['txid']]);node('confirm-treasury-out');sync_blocks(SimpleNamespace(cli=cli),cold_cli)
  node('request-replenishment');node('cold-sign');node('import-replenishment');incoming=read(OUT/'online/cold-to-hot-ORIGINAL.json');mine('replenishment',1,[incoming['txid']]);sync_blocks(SimpleNamespace(cli=cli),cold_cli);node('cold-verify-restored');node('final')
  for point in holds:
   txid,vout=point.split(':');assert cli('gettxout',txid,vout,'true') is not None
  final_package=read(PACKAGE/'RESULT.json');assert final_package and final_package['status']=='PASS' and final_package['archive_sha256']==config['archive_sha256'],'Live completion remains open until the full package matrix passes';result=read(OUT/'APPLICATION_RESULT.json');assert result and result['status']=='PASS';result.update(fixture_nonce=owner['nonce'],cold_fixture_nonce=cold_owner['nonce'],mature_chain_regenerated=False,retained_offline_inputs_unchanged=holds,main_final_tip=cli('getbestblockhash'),cold_final_height=cold_cli('getblockcount'),cold_network_active=cold_cli('getnetworkinfo')['networkactive'],actual_attempts=len(pipeline['attempts']),failed_attempts=sum(a['status']=='FAIL' for a in pipeline['attempts']),completed_modes=pipeline['completed'],node_state_after_context='STOPPED');durable(OUT/'RESULT.json',result);pipeline['stage']='QUALIFIED';durable(OUT/'PIPELINE.json',pipeline)
 print('PASS independent TypeScript exchange live financial workflows; owned nodes stopped',flush=True)
if __name__=='__main__':main()
