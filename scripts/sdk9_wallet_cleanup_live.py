#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned lifecycle only; final Node package independently rechecks original evidence without financial replay."""
import json,os,re,subprocess,hashlib
from pathlib import Path
from sdk8_core_fixture import ROOT,core_fixture,durable
OUT=ROOT/'.qualification/sdk9/wallet-cleanup'
def main():
 qualifier=json.loads((OUT/'RESULT.json').read_text());assert qualifier['status']=='PASS';config=json.loads((ROOT/'.qualification/sdk9/live-wallets/owned-config.json').read_text());base=json.loads((ROOT/'.qualification/sdk9/live-wallets/RESULT.json').read_text());assert base['status']=='PASS' and base['archive_sha256']==qualifier['original_live_archive_sha256'];body=(ROOT/'sdk/typescript/tests/wallet-cleanup-live.mjs').read_text();results=[]
 with core_fixture() as(fixture,_guard,cli):
  owner=json.loads((fixture/'owner.json').read_text());assert owner['nonce']==config['fixture_nonce'];height=cli('getblockcount');assert height==base['final_height']
  for context in config['contexts']:
   major=context['node_major'];fmt=context['format'];version={22:'22.24.0',24:'24.24.0'}[major];installed=OUT/f'consumer-{major}/node_modules/@mercatura/sdk';source=body.replace("'../dist/esm/index.js'",repr(str(installed/f'dist/{fmt}/index.js')))
   if fmt=='cjs':source=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire as __sdkRequireFactory}from'node:module';const {"+m[1]+"}=__sdkRequireFactory(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",source)
   application=OUT/(context['id']+'-live.mjs');application.write_text(source);application.chmod(0o600);log=OUT/(context['id']+'-live.txt');node=ROOT/f'.qualification/sdk9-10/toolchains/node-v{version}-linux-x64/bin/node'
   with log.open('w') as out:run=subprocess.run([str(node),str(application)],cwd=ROOT,env={**os.environ,'PATH':'/nonexistent','SDK_REPOSITORY_ROOT':str(ROOT),'SDK9_CLEANUP_CONTEXT':context['id'],'SDK9_CLEANUP_ADDON':str(installed/'dist/native/mercatura.node')},stdout=out,stderr=subprocess.STDOUT,timeout=120)
   if run.returncode:raise RuntimeError('Read-only final-package revalidation failed; preserve original financial evidence and inspect '+str(log.relative_to(ROOT)))
   result=json.loads((OUT/(context['id']+'-live.json')).read_text());assert result['status']=='PASS' and result['financial_signatures_created']==result['financial_submissions']==result['new_blocks']==0;results.append(result)
  assert cli('getblockcount')==height
 durable(OUT/'LIVE_RESULT.json',dict(status='PASS',final_archive_sha256=qualifier['final_archive_sha256'],original_live_archive_sha256=base['archive_sha256'],original_live_evidence_reused=True,contexts=results,total_new_signatures=0,total_new_submissions=0,total_new_blocks=0,owned_fixture_stopped_after_qualification=True));print('PASS: final installed correction verified all4original wallet records, native custody roots and exact accounting; original offline fee measured by Core; no new signatures/submissions/blocks')
if __name__=='__main__':main()
