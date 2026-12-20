#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate exact reference totals and compare Node URIs with the retained pinned Qt adapter; no native rebuild."""
import hashlib,json,os,subprocess
from urllib.parse import unquote
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk9/merchant-properties'
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def main():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=True)
 assert subprocess.run(['git','check-ignore','--quiet',str(OUT.relative_to(ROOT))+'/PRIVATE'],cwd=ROOT).returncode==0
 vectors=[]
 for i in range(128):
  requested=9007199254740993+i if i<4 else 1+(i*7919)%1000000;kind=i%6
  receipts=[]if kind==0 else[requested//2]if kind==1 else[requested]if kind==2 else[requested+17]if kind==3 else[requested//3,requested-requested//3]if kind==4 else[requested//2,requested//2,1+requested%2]
  receipts=[n for n in receipts if n>0];observed=sum(receipts);funding='UNPAID'if not observed else'PARTIAL'if observed<requested else'EXACT'if observed==requested else'EXCESS'
  vectors.append(dict(id='property-'+str(i).zfill(3),requested=str(requested),receipts=[str(n)for n in receipts],observed=str(observed),excess=str(max(0,observed-requested)),funding=funding,late=i%9==0))
 target=OUT/'VECTORS.json';data=json.dumps(vectors,indent=2)+'\n'
 if target.exists():assert target.read_text()==data
 else:target.write_text(data);target.chmod(0o600)
 oracle=ROOT/'.qualification/sdk8/uri/core_uri_oracle';assert sha(oracle)=='7060d0770b107f36708c8c83b981abc2f524e2a7d946275cfb64483c84dbc406'
 logs=[]
 for version in ['22.24.0','24.24.0']:
  major=version.split('.')[0];result=OUT/('RESULT-'+major+'.json')
  if not result.exists():
   log=OUT/('node-'+major+'-first.txt')
   assert not log.exists(),'Preserve and investigate the original attempt instead of overwriting it'
   with log.open('w')as stream:r=subprocess.run([str(ROOT/f'.qualification/sdk9-10/toolchains/node-v{version}-linux-x64/bin/node'),str(ROOT/'scripts/sdk9_merchant_properties.mjs')],cwd=ROOT,env={**os.environ,'PATH':'/nonexistent'},stdout=stream,stderr=subprocess.STDOUT,timeout=900)
   assert r.returncode==0,'Inspect actual property log before correction'
  data=json.loads(result.read_text());assert data['status']=='PASS' and data['unique_cases']==128 and data['vector_sha256']==sha(target)
  uris=json.loads((OUT/('URIS-'+major+'.json')).read_text());run=subprocess.run([str(oracle)],input='\n'.join(u['text']for u in uris)+'\n',text=True,capture_output=True,timeout=30,check=True);observed=[json.loads(line)for line in run.stdout.splitlines()];assert len(observed)==len(uris)==128
  for actual,expected in zip(observed,uris):
   semantic={**actual,'label':unquote(actual['label'],encoding='utf-8',errors='strict'),'message':unquote(actual['message'],encoding='utf-8',errors='strict')}
   assert semantic==dict(valid=True,address=expected['destination'],amount=expected['amount'],label=expected['label'],message=expected['message'])
  evidence=OUT/('CORE_URI_RESULT-'+major+'.json');evidence.write_text(json.dumps(dict(status='PASS',cases=128,oracle_binary_sha256=sha(oracle),rebuilt=False,uris_sha256=sha(OUT/('URIS-'+major+'.json')),observations=observed,core_qt_pretty_decoded_reserved_escapes='Retained raw observations; semantic text comparison decodes reserved escapes as documented by accepted SDK8 PAYMENT_URIS.md; destination and exact amount compared unchanged'),indent=2)+'\n');evidence.chmod(0o600);logs.append(dict(node=version,status='PASS',result_sha256=sha(result),core_uri_evidence_sha256=sha(evidence)))
 report=OUT/'RESULT.json';report.write_text(json.dumps(dict(status='PASS',unique_generated_cases=128,financial_observations_per_runtime=512,core_uri_cases_per_runtime=128,vector_sha256=sha(target),runtimes=logs,core_oracle_rebuilt=False),indent=2)+'\n');report.chmod(0o600)
 print('PASS128 exact merchant ledger cases per runtime,512 financial observations and128 actual pinned Core URI comparisons per runtime')
if __name__=='__main__':main()
