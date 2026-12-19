#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned Core lifecycle for read-only final package revalidation; no repeat financial qualification."""
import json,os,re,subprocess,hashlib
from sdk8_core_fixture import ROOT,core_fixture,durable
OUT=ROOT/'.qualification/sdk9/group-export-correction'
def read(p):return json.loads(p.read_text())
def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main():
 result=read(OUT/'RESULT.json');assert result['status']=='PASS';base=read(ROOT/'.qualification/sdk9/live-groups/RESULT.json');assert base['status']=='PASS' and base['archive_sha256']==result['original_archive_sha256'];config=read(ROOT/'.qualification/sdk9/live-groups/owned-config.json');body=(ROOT/'sdk/typescript/tests/wallet-group-correction-live.mjs').read_text();checks=[]
 assert not (OUT/'LIVE_RESULT.json').exists()
 with core_fixture() as(fixture,_guard,cli):
  assert read(fixture/'owner.json')['nonce']==config['fixture_nonce'];height=cli('getblockcount');assert height==base['final_height']==135
  for context,major,fmt,restored in [('node22-esm',22,'esm',False),('node24-cjs',24,'cjs',False),('node22-esm',24,'cjs',True)]:
   installed=OUT/f'consumer-{major}/node_modules/@mercatura/sdk';assert all(digest(installed/f)==h for f,h in result['content_sha256'].items());source=body.replace("'../dist/esm/index.js'",repr(str(installed/f'dist/{fmt}/index.js')))
   if fmt=='cjs':source=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire as __groupFinalRequire}from'node:module';const {"+m[1]+"}=__groupFinalRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",source)
   name=context+('-restored' if restored else '');script=OUT/(name+'-readonly.mjs');script.write_text(source);script.chmod(0o600);log=OUT/(name+'-readonly.txt');output=OUT/(name+'-readonly.json');node=ROOT/f'.qualification/sdk9-10/toolchains/node-v{ {22:"22.24.0",24:"24.24.0"}[major]}-linux-x64/bin/node'
   with log.open('w')as target:run=subprocess.run([str(node),str(script)],cwd=ROOT,env={**os.environ,'PATH':'/nonexistent','SDK9_CORRECTION_CONTEXT':context,'SDK9_CORRECTION_RESTORED':'1' if restored else '0','SDK9_CORRECTION_ADDON':str(installed/'dist/native/mercatura.node'),'SDK9_CORRECTION_RESULT':str(output)},stdout=target,stderr=subprocess.STDOUT,timeout=120)
   if run.returncode:raise RuntimeError('Read-only final artifact verification failed; preserve original financial evidence and inspect '+str(log.relative_to(ROOT)))
   current=read(output);assert current['status']=='PASS' and current['new_financial_signatures']==current['new_submissions']==current['new_blocks']==0;checks.append(dict(**current,log=str(log.relative_to(ROOT)),log_sha256=digest(log)));print('PASS: read-only final package '+name,flush=True)
  for record in ('live-transactions','live-wallets','live-groups'):
   for point in read(ROOT/f'.qualification/sdk9/{record}/RETAINED_OFFLINE_INPUTS.json')['outpoints']:
    txid,index=point.split(':');assert cli('gettxout',txid,index,'true') is not None
  assert cli('getblockcount')==height
 durable(OUT/'LIVE_RESULT.json',dict(status='PASS',final_archive_sha256=result['final_archive_sha256'],original_live_archive_sha256=base['archive_sha256'],original_live_evidence_reused=True,contexts=checks,total_new_financial_signatures=0,total_new_submissions=0,total_new_blocks=0,live_recovery_repeated=False,all_three_original_offline_holds_unspent=True,final_height=height,owned_fixture_stopped_after_qualification=True));print('PASS: final correction preserves original live financial/recovery evidence without repeating signatures, submissions, mining or recovery')
if __name__=='__main__':main()
