#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Verify the original restored cold copy against the completed funded workflow, without another backup, restore or spend."""
import hashlib,json,os,re,subprocess
from sdk8_core_fixture import ROOT,core_fixture,durable
OUT=ROOT/'.qualification/sdk9/exchange-live';PACKAGE=ROOT/'.qualification/sdk9/package-11-corrected'
def read(p):return json.loads(p.read_text())
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main():
 if (OUT/'RESTORED_FUNDED_AUDIT.json').exists():raise RuntimeError('Reuse completed original restored-copy audit')
 result=read(OUT/'RESULT.json');qualified=read(PACKAGE/'RESULT.json');assert result['status']==qualified['status']=='PASS' and result['source_archive_sha256']==qualified['archive_sha256']
 installed=PACKAGE/'consumer-22/node_modules/@mercatura/sdk';assert all(sha(installed/f)==h for f,h in qualified['content_sha256'].items())
 body=(ROOT/'sdk/typescript/tests/exchange-live.mjs').read_text().replace("'../dist/esm/index.js'",repr(str(installed/'dist/cjs/index.js')));body=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire as __restoreRequire}from'node:module';const{"+m[1]+"}=__restoreRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",body);script=OUT/'restored-funded-audit-application.mjs';script.write_text(body);script.chmod(0o600);log=OUT/'restored-funded-audit-attempt1.txt'
 with core_fixture('merchant-cold') as(folder,_rpc,cli):
  assert read(folder/'owner.json')['nonce']==result['cold_fixture_nonce'];cli('setnetworkactive','false');height=cli('getblockcount');tip=cli('getbestblockhash');assert height==164 and tip==result['main_final_tip']
  with log.open('w') as output:run=subprocess.run([str(ROOT/'.qualification/sdk9-10/toolchains/node-v22.24.0-linux-x64/bin/node'),str(script)],cwd=ROOT,env={**os.environ,'PATH':'/nonexistent','SDK9_EXCHANGE_CONFIG':str(OUT/'CONFIG.json'),'SDK9_EXCHANGE_MODE':'cold-verify-restored'},stdout=output,stderr=subprocess.STDOUT,timeout=180)
  log.chmod(0o600);assert run.returncode==0,'Inspect '+str(log.relative_to(ROOT));assert cli('getblockcount')==height and cli('getbestblockhash')==tip
  evidence=read(OUT/'cold/RESTORED-FUNDED-BALANCES.json');assert evidence['status']=='PASS' and evidence['confirmed_base_units']=='1494';assert all(evidence[k]==0 for k in ['new_backups','new_restore_operations','new_signatures','new_submissions']);assert cli('getnetworkinfo')['networkactive'] is False and cli('getnetworkinfo')['connections']==0
 assert read(OUT.parent.parent/'sdk8/fixtures/merchant-cold/process.json')['state']=='STOPPED'
 durable(OUT/'RESTORED_FUNDED_AUDIT.json',dict(status='PASS',archive_sha256=qualified['archive_sha256'],application_sha256=sha(script),log_sha256=sha(log),evidence=evidence,unchanged_height=height,unchanged_tip=tip,node_after_context='STOPPED',fresh_mature_chain=False,financial_workflow_repeated=False))
 print('PASS original restored cold copy:1494exactunits, originalStd/MWownership, zero new backup/restore/sign/submission/mining; owned node stopped')
if __name__=='__main__':main()
