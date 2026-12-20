#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Run installed Node notification applications against copied preserved financial evidence; never starts Core."""
import hashlib,json,os,re,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];PACKAGE=ROOT/'.qualification/sdk9/package-13-corrected';OUT=ROOT/'.qualification/sdk9/webhook-live';BODY=ROOT/'sdk/typescript/tests/merchant-webhook-live.mjs'
def read(path):return json.loads(path.read_text())
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def main():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=True)
 assert subprocess.run(['git','check-ignore','--quiet',str(OUT.relative_to(ROOT))+'/PRIVATE'],cwd=ROOT).returncode==0
 assert not(OUT/'RESULT.json').exists(),'Reuse completed notification integration evidence'
 package=read(PACKAGE/'RESULT.json');assert package['status']=='PASS' and package['unique_cases']==34 and package['source_executions']==68 and package['installed_executions']==136
 for name,digest in package['content_sha256'].items():assert sha(ROOT/'sdk/typescript'/name)==digest
 for node in['merchant-main','merchant-cold']:assert read(ROOT/'.qualification/sdk8/fixtures'/node/'process.json')['state']=='STOPPED'
 original=ROOT/'.qualification/sdk9/merchant-live/online/exchange.sqlite';before=sha(original);audit=read(ROOT/'.qualification/sdk9/merchant-live/READONLY_FINAL_AUDIT.json');assert before==audit['input_sha256']['.qualification/sdk9/merchant-live/online/exchange.sqlite']
 reports=[]
 for version,fmt in[('22.24.0','esm'),('24.24.0','cjs')]:
  major=version.split('.')[0];context=major+'-'+fmt;directory=OUT/context;directory.mkdir(mode=0o700,exist_ok=True)
  result=directory/'RESULT.json'
  if not result.exists():
   resume=(directory/'sender.sqlite').exists()
   if resume:assert sha(directory/'sender.sqlite')==before,'Copied state changed; inspect original delivery state before resuming'
   installed=PACKAGE/f'consumer-{major}/node_modules/@mercatura/sdk';assert all(sha(installed/file)==digest for file,digest in package['content_sha256'].items());body=BODY.read_text().replace("'../dist/esm/index.js'",repr(str(installed/f'dist/{fmt}/index.js')))
   helper=installed/f'dist/{fmt}/exchange-store.js'
   if fmt=='cjs':
    body=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire as __webhookCreateRequire}from'node:module';const __webhookRequire=__webhookCreateRequire(import.meta.url);const{"+m[1]+"}=__webhookRequire("+repr(str(installed/'dist/cjs/index.js'))+");",body)
    body=body.replace("await import('../dist/esm/exchange-store.js')","await Promise.resolve(__webhookRequire("+repr(str(helper))+"))")
   else:body=body.replace("await import('../dist/esm/exchange-store.js')","await import("+repr(str(helper))+")")
   assert '../dist/esm/'not in body;attempt=1
   while(directory/('application.mjs'if attempt==1 else'application-'+str(attempt)+'.mjs')).exists():attempt+=1
   app=directory/('application.mjs'if attempt==1 else'application-'+str(attempt)+'.mjs');app.write_text(body);app.chmod(0o600);log=directory/('application-first.txt'if attempt==1 else'application-'+str(attempt)+'.txt')
   with log.open('w')as stream:run=subprocess.run([str(ROOT/f'.qualification/sdk9-10/toolchains/node-v{version}-linux-x64/bin/node'),'--no-addons',str(app)],cwd=ROOT,env={**os.environ,'PATH':'/nonexistent','SDK_REPOSITORY_ROOT':str(ROOT),'SDK9_WEBHOOK_LIVE_OUTPUT':str(directory),'SDK9_WEBHOOK_LIVE_CONTEXT':context,'SDK9_WEBHOOK_RESUME_COPY':'1'if resume else'0'},stdout=stream,stderr=subprocess.STDOUT,timeout=180)
   log.chmod(0o600);assert run.returncode==0,'Inspect actual preserved notification integration log before correcting or resuming'
   execution=dict(status='PASS',application=str(app.relative_to(ROOT)),log=str(log.relative_to(ROOT)),exit_code=run.returncode,attempt=attempt,application_sha256=sha(app),log_sha256=sha(log),resumed_unchanged_sender_copy=resume);(directory/'EXECUTION.json').write_text(json.dumps(execution,indent=2)+'\n');(directory/'EXECUTION.json').chmod(0o600)
  execution=read(directory/'EXECUTION.json')if(directory/'EXECUTION.json').exists()else dict(status='PASS',application=str((directory/'application.mjs').relative_to(ROOT)),log=str((directory/'application-first.txt').relative_to(ROOT)),attempt=1,reused_completed_original_attempt=True)
  value=read(result);assert value['status']=='PASS' and value['native_addons_disabled']is True and value['no_core_node_start']is True and value['receiver_financial_records']==0 and value['source_financial_records_unchanged']is True and value['original_sdk9_12_database_unchanged']is True
  assert value['first_event_attempts']==2 and value['actual_tls_requests']==value['unique_events']+1
  reports.append(dict(context=context,result=str(result.relative_to(ROOT)),sha256=sha(result),application_sha256=sha(ROOT/execution['application']),log_sha256=sha(ROOT/execution['log']),execution=execution,events=value['unique_events'],actual_tls_requests=value['actual_tls_requests'],event_kinds=value['event_kinds']))
 assert sha(original)==before
 for node in['merchant-main','merchant-cold']:assert read(ROOT/'.qualification/sdk8/fixtures'/node/'process.json')['state']=='STOPPED'
 record=dict(schema_version=1,status='PASS',package_archive_sha256=package['archive_sha256'],contexts=reports,original_sdk9_12_database_sha256=before,original_sdk9_12_evidence_unchanged=True,core_nodes_started=0,new_blocks=0,new_financial_signatures_or_submissions=0,native_addons_disabled=True,python_runtime_required_by_node_application=False,production_qualified=False);target=OUT/'RESULT.json';target.write_text(json.dumps(record,indent=2)+'\n');target.chmod(0o600);print('PASS installed Node22ESM/Node24CommonJS actual financial-event HTTPS delivery; original financial evidence unchanged and zero new Core/mining/signing/submission work')
if __name__=='__main__':main()
