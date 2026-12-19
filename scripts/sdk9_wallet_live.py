#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned pinned Core lifecycle/provisioning only; independent Node performs every tested wallet operation."""
import hashlib,json,os,re,subprocess
from pathlib import Path
from sdk8_core_fixture import ROOT,core_fixture,durable,private_directory
from mercatura.amounts import Amount
OUT=ROOT/'.qualification/sdk9/live-wallets';BODY=ROOT/'sdk/typescript/tests/wallet-live.mjs';VERSIONS={22:'22.24.0',24:'24.24.0'}
def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def read(p):return json.loads(p.read_text()) if p.exists() else None
def main():
 assert subprocess.run(['git','check-ignore','--quiet','.qualification/sdk9/live-wallets/STATE.json'],cwd=ROOT).returncode==0
 OUT.mkdir(mode=0o700,parents=True,exist_ok=True);private_directory(OUT)
 if (read(OUT/'RESULT.json') or {}).get('status')=='PASS':raise RuntimeError('Completed actual live evidence must be reused; never repeat financial qualification unnecessarily')
 package=ROOT/'.qualification/sdk9/package-9';packed=json.loads((package/'pack.json').read_text())[0];archive=package/packed['filename'];archive_sha=digest(archive);assert (package/(archive_sha+'.tgz')).is_file();installed=package/'consumer-22/node_modules/@mercatura/sdk';manifest={f['path']:digest(installed/f['path']) for f in packed['files']};assert all(digest(ROOT/'sdk/typescript'/f)==h for f,h in manifest.items());assert len(manifest)==223
 with core_fixture() as(fixture,_guard,cli):
  owner=read(fixture/'owner.json');prior=read(ROOT/'.qualification/sdk9/live-transactions/owned-config.json');assert prior['fixture_nonce']==owner['nonce'];configfile=OUT/'owned-config.json';config=read(configfile)
  for name in ('sdk8-faucet','sdk9-core-finance'):
   assert name in [w['name'] for w in cli('listwalletdir')['wallets']]
   if name not in cli('listwallets'):cli('loadwallet',name)
  if config is None:
   prep=read(fixture/'preparation.json');initial=cli('getblockcount');assert initial>=130;source=None
   for height in range(8,min(33,initial-99)):
    txid=cli('getblock',cli('getblockhash',str(height)),'1')['tx'][0];previous=cli('gettxout',txid,'0','true')
    if previous is None:continue
    if previous['coinbase'] is not True or previous['confirmations']<101:continue
    info=cli('-rpcwallet=sdk8-faucet','getaddressinfo',prep['mining_address']);assert info['ismine'] is True
    assert previous['scriptPubKey']['hex']==info['scriptPubKey'];units=Amount.from_rpc(previous['value']).units;assert units>41000;source=(height,txid,units);break
   if source is None:raise RuntimeError('No original unused owned mature funding input; never regenerate a chain automatically')
   contexts=[]
   for major in (22,24):
    for fmt in ('esm','cjs'):
     name=f'node{major}-{fmt}';label='sdk9.9-recipient-'+name;labels=cli('-rpcwallet=sdk9-core-finance','listlabels')
     if label in labels:
      addresses=list(cli('-rpcwallet=sdk9-core-finance','getaddressesbylabel',label));assert len(addresses)==1;recipient=addresses[0]
     else:recipient=cli('-rpcwallet=sdk9-core-finance','getnewaddress',label)
     contexts.append(dict(id=name,node_major=major,format=fmt,recipient=recipient,funding_index=len(contexts)))
   config=dict(schema_version=1,owner='SDK9_INDEPENDENT_WALLET_QUALIFICATION',fixture_nonce=owner['nonce'],core_commit=owner['core_commit'],port=owner['rpc_port'],cookie=str(fixture/'node/regtest/.cookie'),evidence_root=str(OUT),faucet_wallet='sdk8-faucet',faucet_change=prep['mining_address'],source_coinbase_height=source[0],source_txid=source[1],source_units=str(source[2]),initial_height=initial,initial_tip=cli('getbestblockhash'),contexts=contexts,archive_sha256=archive_sha,package_content_sha256=manifest,addon_path=str(installed/'dist/native/mercatura.node'),library_path=str(ROOT/'build/sdk7-native-install/lib/libmercatura.so'),library_sha256=digest(ROOT/'build/sdk7-native-install/lib/libmercatura.so'))
   durable(configfile,config)
  assert config['fixture_nonce']==owner['nonce'] and config['archive_sha256']==archive_sha and config['package_content_sha256']==manifest
  assert cli('getblockhash',str(config['initial_height']))==config['initial_tip'];assert cli('getblock',cli('getblockhash',str(config['source_coinbase_height'])),'1')['tx'][0]==config['source_txid']
  attempts=read(OUT/'ATTEMPTS.json') or dict(attempts=[])
  def node(mode,entry):
   context=entry['id'];major=entry['node_major'];fmt=entry['format'];index=len(attempts['attempts'])+1;source=BODY.read_text().replace("'../dist/esm/index.js'",repr(str(installed/f'dist/{fmt}/index.js')))
   if fmt=='cjs':source=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire as __walletCreateRequire}from'node:module';const {"+m[1]+"}=__walletCreateRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",source)
   script=OUT/f'application-{index:03d}-{context}-{mode}.mjs';script.write_text(source);script.chmod(0o600);log=OUT/f'{index:03d}-{context}-{mode}.txt';record=dict(context=context,mode=mode,node=VERSIONS[major],format=fmt,status='RUNNING',log=str(log.relative_to(ROOT)),application_sha256=digest(script),archive_sha256=archive_sha);attempts['attempts'].append(record);durable(OUT/'ATTEMPTS.json',attempts)
   executable=ROOT/f'.qualification/sdk9-10/toolchains/node-v{VERSIONS[major]}-linux-x64/bin/node';args=[str(executable)]+(['--no-addons'] if mode in ('watch','bootstrap') else [])+[str(script)]
   with log.open('w') as output:
    run=subprocess.run(args,cwd=ROOT,env={**os.environ,'PATH':'/nonexistent','SDK9_WALLET_LIVE_CONFIG':str(configfile),'SDK9_WALLET_LIVE_MODE':mode,'SDK9_WALLET_LIVE_CONTEXT':context},stdout=output,stderr=subprocess.STDOUT,timeout=600)
   record['exit_code']=run.returncode;record['status']='PASS' if run.returncode==0 else 'FAIL';durable(OUT/'ATTEMPTS.json',attempts)
   if run.returncode:raise RuntimeError('Independent live gate failed; inspect preserved '+str(log.relative_to(ROOT))+' and original STATE/database/journal before any correction or continuation')
   print(f'PASS: independent live {context}/{mode}',flush=True)
  bootstrap=dict(id='bootstrap',node_major=24,format='esm')
  for entry in config['contexts']:
   state=read(OUT/entry['id']/'STATE.json')
   if state is None or state['stage'] in ('INITIAL','BEFORE_WALLET_CREATE'):node('prepare',entry);state=read(OUT/entry['id']/'STATE.json')
   if 'receive' not in entry:entry.update(receive=state['receive'],change=state['change'])
  durable(configfile,config)
  node('bootstrap',bootstrap);funded=read(OUT/'bootstrap/STATE.json');config['funding_txid']=funded['txid'];durable(configfile,config)
  def mine(txids,label):
   if all(cli('getrawtransaction',txid,'true').get('confirmations',0)>=1 for txid in txids):return
   checkpoint=OUT/(label+'-mining.json');saved=read(checkpoint) or dict(stage='BEFORE_MINING',height=cli('getblockcount'),txids=txids);assert saved['txids']==txids;durable(checkpoint,saved)
   if saved['stage']!='BEFORE_MINING' or cli('getblockcount')!=saved['height']:raise RuntimeError('Owned mining interruption requires exact original-chain reconciliation')
   blocks=cli('generatetoaddress','1',config['faucet_change'],rpc_timeout=120);saved.update(stage='MINED',height_after=cli('getblockcount'),block_hash=blocks[0]);durable(checkpoint,saved)
   assert all(cli('getrawtransaction',txid,'true').get('confirmations',0)>=1 for txid in txids)
  mine([funded['txid']],'bootstrap')
  prior_reorganization=read(OUT/'REORGANIZATION.json')
  if prior_reorganization is None:
   for entry in config['contexts']:node('run',entry)
  txids=[read(OUT/e['id']/'STATE.json')['txid'] for e in config['contexts']]
  if prior_reorganization is None:
   mine(txids,'financial')
   for entry in config['contexts']:node('confirm',entry)
  target=next(e for e in config['contexts'] if e['id']=='node24-esm');reorg=read(OUT/'REORGANIZATION.json')
  if reorg is None:
   owned=read(OUT/'financial-mining.json');assert cli('getbestblockhash')==owned['block_hash'];reorg=dict(stage='BEFORE_INVALIDATE',block_hash=owned['block_hash'],height=owned['height_after'],txids=txids);durable(OUT/'REORGANIZATION.json',reorg)
  if reorg['stage']=='BEFORE_INVALIDATE':
   if cli('getbestblockhash')==reorg['block_hash']:cli('invalidateblock',reorg['block_hash'])
   assert cli('getblockcount')==reorg['height']-1;reorg['stage']='INVALIDATED';durable(OUT/'REORGANIZATION.json',reorg)
  if reorg['stage']=='INVALIDATED':
   if (read(OUT/target['id']/'REORG_RESULT.json') or {}).get('status')!='PASS':node('reorg',target)
   mine(txids,'reconfirmation');reorg['stage']='REMINED';reorg['replacement_block_hash']=cli('getbestblockhash');durable(OUT/'REORGANIZATION.json',reorg)
  for entry in config['contexts']:node('confirm',entry)
  if (read(OUT/target['id']/'RECOVERY_RESULT.json') or {}).get('status')!='PASS':node('backup-recovery',target)
  if (read(OUT/target['id']/'WATCH_RESULT.json') or {}).get('status')!='PASS':node('watch',target)
  offline=next(e for e in config['contexts'] if e['id']=='node22-cjs')
  if (read(OUT/offline['id']/'OFFLINE_RESULT.json') or {}).get('status')!='PASS':node('offline',offline)
  results=[read(OUT/e['id']/'RESULT.json') for e in config['contexts']];assert all(r['status']=='PASS' for r in results);assert cli('getblockhash',str(config['initial_height']))==config['initial_tip'];ending=cli('getblockcount')
  result=dict(schema_version=1,status='PASS',scope='Actual independent Standard PQ wallet operations in isolated pinned Core regtest using synthetic funds only',core_commit=owner['core_commit'],fixture_nonce=owner['nonce'],source_coinbase_height=config['source_coinbase_height'],source_outpoint=config['source_txid']+':0',initial_height=config['initial_height'],final_height=ending,net_new_heights=ending-config['initial_height'],owned_mining_calls=3,owned_confirmation_loss_events=1,mature_chain_regenerated=False,archive_sha256=archive_sha,node_versions=list(VERSIONS.values()),module_formats=['esm','cjs'],independent_native_wallet_workflows=results,bootstrap=read(OUT/'bootstrap/RESULT.json'),reorganization=read(OUT/target['id']/'REORG_RESULT.json'),journal_backed_recovery=read(OUT/target['id']/'RECOVERY_RESULT.json'),watch_only=read(OUT/target['id']/'WATCH_RESULT.json'),offline_psbt=read(OUT/offline['id']/'OFFLINE_RESULT.json'),permanent_offline_inputs=read(OUT/'RETAINED_OFFLINE_INPUTS.json'),original_signed_bytes_retained=True,python_role='Maintainer-only owned Core lifecycle, existing fixture checks, synthetic address provisioning and bounded mining; no application wallet implementation',node_applications_require_python=False,core_modified=False,confirmation_is_guaranteed_finality=False)
  durable(OUT/'RESULT.json',result);print('PASS: four independent installed Node wallets; actual native policy verification, exact accounting, reorganization, watch-only and journal-backed recovery; offline input retained',flush=True)
if __name__=='__main__':main()
