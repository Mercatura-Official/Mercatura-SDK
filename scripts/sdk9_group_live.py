#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned Core lifecycle and synthetic fixture orchestration. Node implements every tested wallet operation."""
import hashlib,json,os,re,subprocess
from sdk8_core_fixture import ROOT,core_fixture,durable,private_directory
from mercatura.amounts import Amount
OUT=ROOT/'.qualification/sdk9/live-groups';BODY=ROOT/'sdk/typescript/tests/wallet-group-live.mjs';VERSIONS={22:'22.24.0',24:'24.24.0'}
def read(p):return json.loads(p.read_text()) if p.exists() else None
def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main():
 assert subprocess.run(['git','check-ignore','--quiet','.qualification/sdk9/live-groups/STATE.json'],cwd=ROOT).returncode==0
 OUT.mkdir(mode=0o700,parents=True,exist_ok=True);private_directory(OUT)
 if (read(OUT/'RESULT.json') or {}).get('status')=='PASS':raise RuntimeError('Reuse completed financial group qualification; never repeat its transactions or recovery')
 package=ROOT/'.qualification/sdk9/package-10';qualified=read(package/'RESULT.json');assert qualified and qualified['status']=='PASS';archive_sha=qualified['archive_sha256'];manifest=qualified['content_sha256'];assert all(digest(ROOT/'sdk/typescript'/f)==h for f,h in manifest.items());assert len(manifest)==279
 with core_fixture() as(fixture,_guard,cli):
  owner=read(fixture/'owner.json');assert owner['nonce']=='66dbf56c-98ce-47e4-8ff6-65e6ce1a36b5';prior=read(ROOT/'.qualification/sdk9/live-wallets/RESULT.json');assert prior['status']=='PASS';assert cli('getblockhash',str(prior['final_height'])) is not None
  for name in ('sdk8-faucet','sdk9-core-finance'):
   assert name in [w['name'] for w in cli('listwalletdir')['wallets']]
   if name not in cli('listwallets'):cli('loadwallet',name)
  configfile=OUT/'owned-config.json';config=read(configfile)
  if config is None:
   preparation=read(fixture/'preparation.json');initial=cli('getblockcount');assert initial>=132;source=None
   for height in range(9,min(34,initial-99)):
    txid=cli('getblock',cli('getblockhash',str(height)),'1')['tx'][0];utxo=cli('gettxout',txid,'0','true')
    if utxo is None or utxo['coinbase'] is not True or utxo['confirmations']<101:continue
    info=cli('-rpcwallet=sdk8-faucet','getaddressinfo',preparation['mining_address']);assert info['ismine'] is True and utxo['scriptPubKey']['hex']==info['scriptPubKey'];units=Amount.from_rpc(utxo['value']).units
    if units>71000:source=(height,txid,units);break
   if source is None:raise RuntimeError('No original owned mature unused funding input; do not regenerate the mature chain')
   config=dict(schema_version=1,owner='SDK9_MERCAWEAVE_QUALIFICATION',fixture_nonce=owner['nonce'],core_commit=owner['core_commit'],port=owner['rpc_port'],cookie=str(fixture/'node/regtest/.cookie'),evidence_root=str(OUT),faucet_wallet='sdk8-faucet',faucet_change=preparation['mining_address'],source_coinbase_height=source[0],source_txid=source[1],source_units=str(source[2]),initial_height=initial,initial_tip=cli('getbestblockhash'),contexts=[dict(id='node22-esm',node_major=22,format='esm',mixed=False,group_receipts=4,funding_start=0),dict(id='node24-cjs',node_major=24,format='cjs',mixed=True,group_receipts=2,funding_start=4)],archive_sha256=archive_sha,package_content_sha256=manifest,addon_path=str(package/'consumer-22/node_modules/@mercatura/sdk/dist/native/mercatura.node'),library_path=str(ROOT/'build/sdk7-native-install/lib/libmercatura.so'),library_sha256=digest(ROOT/'build/sdk7-native-install/lib/libmercatura.so'))
   durable(configfile,config)
  assert config['fixture_nonce']==owner['nonce'] and config['archive_sha256']==archive_sha and config['package_content_sha256']==manifest;assert cli('getblockhash',str(config['initial_height']))==config['initial_tip'];assert cli('getblock',cli('getblockhash',str(config['source_coinbase_height'])),'1')['tx'][0]==config['source_txid']
  # Existing offline evidence is authoritative and must stay independently unspent.
  prior_holds=[]
  for record in ('live-transactions','live-wallets'):
   saved=read(ROOT/f'.qualification/sdk9/{record}/RETAINED_OFFLINE_INPUTS.json');assert saved
   for point in saved['outpoints']:
    txid,vout=point.split(':');assert cli('gettxout',txid,vout,'true') is not None;prior_holds.append(point)
  attempts=read(OUT/'ATTEMPTS.json') or dict(attempts=[])
  def node(mode,entry):
   index=len(attempts['attempts'])+1;major=entry['node_major'];fmt=entry['format'];context=entry['id'];installed=package/f'consumer-{major}/node_modules/@mercatura/sdk';assert all(digest(installed/f)==h for f,h in manifest.items());source=BODY.read_text().replace("'../dist/esm/index.js'",repr(str(installed/f'dist/{fmt}/index.js')))
   if fmt=='cjs':source=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire as __groupRequire}from'node:module';const {"+m[1]+"}=__groupRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",source)
   script=OUT/f'application-{index:03d}-{context}-{mode}.mjs';script.write_text(source);script.chmod(0o600);log=OUT/f'{index:03d}-{context}-{mode}.txt';record=dict(context=context,mode=mode,node=VERSIONS[major],format=fmt,status='RUNNING',log=str(log.relative_to(ROOT)),application_sha256=digest(script),archive_sha256=archive_sha);attempts['attempts'].append(record);durable(OUT/'ATTEMPTS.json',attempts)
   executable=ROOT/f'.qualification/sdk9-10/toolchains/node-v{VERSIONS[major]}-linux-x64/bin/node'
   with log.open('w') as output:run=subprocess.run([str(executable),str(script)],cwd=ROOT,env={**os.environ,'PATH':'/nonexistent','SDK9_GROUP_LIVE_CONFIG':str(configfile),'SDK9_GROUP_LIVE_MODE':mode,'SDK9_GROUP_LIVE_CONTEXT':context},stdout=output,stderr=subprocess.STDOUT,timeout=900)
   record['exit_code']=run.returncode;record['status']='PASS' if run.returncode==0 else 'FAIL';record['log_sha256']=digest(log);durable(OUT/'ATTEMPTS.json',attempts)
   if run.returncode:raise RuntimeError('Live gate failed: inspect original database, journal, signed bytes and preserved '+str(log.relative_to(ROOT))+' before any correction or continuation')
   print(f'PASS: group live {context}/{mode}',flush=True)
  def mine(txids,label):
   if all(cli('getrawtransaction',txid,'true').get('confirmations',0)>=1 for txid in txids):return
   path=OUT/(label+'-mining.json');saved=read(path) or dict(stage='BEFORE_MINING',height=cli('getblockcount'),txids=txids);assert saved['txids']==txids;durable(path,saved)
   if saved['stage']!='BEFORE_MINING' or cli('getblockcount')!=saved['height']:raise RuntimeError('Interrupted mining requires exact original-chain reconciliation')
   blocks=cli('generatetoaddress','1',config['faucet_change'],rpc_timeout=120);saved.update(stage='MINED',height_after=cli('getblockcount'),block_hash=blocks[0]);durable(path,saved);assert all(cli('getrawtransaction',txid,'true').get('confirmations',0)>=1 for txid in txids)
  for entry in config['contexts']:
   state=read(OUT/entry['id']/'STATE.json')
   if state is None or state['stage'] in ('INITIAL','BEFORE_CREATE'):node('prepare',entry);state=read(OUT/entry['id']/'STATE.json')
   entry['funding_addresses']=state['funding_addresses'];entry['recipient']=state['recipient']
  durable(configfile,config);bootstrap=dict(id='bootstrap',node_major=24,format='esm');node('bootstrap',bootstrap);funded=read(OUT/'bootstrap/STATE.json');config['funding_txid']=funded['txid'];durable(configfile,config);mine([funded['txid']],'bootstrap')
  for entry in config['contexts']:
   if not read(OUT/entry['id']/'RESULT.json'):node('payment',entry)
  payments=[read(OUT/e['id']/'PAYMENT_STATE.json')['txid'] for e in config['contexts']];mine(payments,'payments')
  for entry in config['contexts']:
   if not read(OUT/entry['id']/'RESULT.json'):node('confirm',entry)
  target=config['contexts'][0];consolidation=read(OUT/target['id']/'CONSOLIDATION_STATE.json')
  if not consolidation or consolidation['stage']!='SUBMITTED':node('consolidate',target);consolidation=read(OUT/target['id']/'CONSOLIDATION_STATE.json')
  reorg=read(OUT/'REORGANIZATION.json')
  if reorg is None:
   mine([consolidation['txid']],'consolidation');node('confirm-consolidation',target);mined=read(OUT/'consolidation-mining.json');assert cli('getbestblockhash')==mined['block_hash'];reorg=dict(stage='BEFORE_INVALIDATE',block_hash=mined['block_hash'],height=mined['height_after'],txid=consolidation['txid']);durable(OUT/'REORGANIZATION.json',reorg)
  if reorg['stage']=='BEFORE_INVALIDATE':
   if cli('getbestblockhash')==reorg['block_hash']:cli('invalidateblock',reorg['block_hash'])
   assert cli('getblockcount')==reorg['height']-1;reorg['stage']='INVALIDATED';durable(OUT/'REORGANIZATION.json',reorg)
  if reorg['stage']=='INVALIDATED':
   if not read(OUT/target['id']/'REORG_RESULT.json'):node('reorg',target)
   mine([consolidation['txid']],'reconfirmation');reorg.update(stage='REMINED',replacement_block_hash=cli('getbestblockhash'));durable(OUT/'REORGANIZATION.json',reorg);node('confirm-consolidation',target)
  for mode,entry,file in [('watch',target,'WATCH_RESULT.json'),('backup-recovery',target,'RECOVERY_RESULT.json'),('offline',config['contexts'][1],'OFFLINE_RESULT.json')]:
   if not read(OUT/entry['id']/file):node(mode,entry)
  for point in prior_holds:
   txid,vout=point.split(':');assert cli('gettxout',txid,vout,'true') is not None
  result=dict(schema_version=1,status='PASS',archive_sha256=archive_sha,core_commit=owner['core_commit'],fixture_nonce=owner['nonce'],initial_height=config['initial_height'],final_height=cli('getblockcount'),mature_chain_regenerated=False,source_coinbase_height=config['source_coinbase_height'],source_outpoint=config['source_txid']+':0',owned_mining_calls=4,owned_confirmation_loss_events=1,independent_native_payments=[read(OUT/e['id']/'RESULT.json') for e in config['contexts']],consolidation=read(OUT/target['id']/'CONSOLIDATION_RESULT.json'),reorganization=read(OUT/target['id']/'REORG_RESULT.json'),watch_only=read(OUT/target['id']/'WATCH_RESULT.json'),journal_backed_recovery=read(OUT/target['id']/'RECOVERY_RESULT.json'),offline_psbt=read(OUT/config['contexts'][1]['id']/'OFFLINE_RESULT.json'),permanent_offline_inputs=read(OUT/'RETAINED_OFFLINE_INPUTS.json'),prior_offline_inputs_preserved_unspent=prior_holds,original_signed_bytes_retained=True,node_applications_require_python=False,python_role='Owned fixture lifecycle, pinned integrity and bounded synthetic mining only',core_modified=False,confirmation_is_guaranteed_finality=False);assert result['final_height']==config['initial_height']+3;durable(OUT/'RESULT.json',result);print('PASS: pinned live independent grouped/mixed payments, consolidation, reorganization, watch-only, retirement-aware recovery and offline PSBT',flush=True)
if __name__=='__main__':main()
