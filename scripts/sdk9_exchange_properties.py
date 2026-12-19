#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate exact noncryptographic financial interoperability properties from accepted Python behavior."""
import hashlib,json,random,subprocess
from pathlib import Path
from mercatura.amounts import Amount
from mercatura.exchange.fees import allocate_network_fee
from mercatura.exchange.settlement import ConfirmationPolicy,ConfirmationTier
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk9/exchange-properties'
def main():
 OUT.mkdir(parents=True,mode=0o700,exist_ok=True)
 if (OUT/'VECTORS.json').exists():raise RuntimeError('Preserve original vectors; reuse verified input digest')
 assert subprocess.run(['git','check-ignore','--quiet',str(OUT.relative_to(ROOT))+'/VECTORS.json'],cwd=ROOT).returncode==0
 rng=random.Random(911);cases=[]
 for i in range(256):
  n=1+i%31;members=[dict(operation_id='op-'+str(j).zfill(4),units=rng.randrange(1,10**14)) for j in range(n)];rng.shuffle(members);fee=rng.choice([0,1,9007199254740993,999999999999999999,rng.randrange(1,10**17)])
  expected={method:{k:str(v.units) for k,v in allocate_network_fee(Amount(fee),members,method).items()} for method in ['equal','proportional']}
  baseline=[1,6,24,100,101,1000000][i%6];threshold=9007199254740993;tiers=(ConfirmationTier(Amount(threshold),max(baseline,101)),);minimum=rng.randrange(0,100);units=rng.choice([0,minimum,threshold-1,threshold,999999999999999999]);count=rng.choice([None,-1,0,1,6,23,24,99,100,101,1000000]);active=rng.choice([None,False,True]);status=rng.choice(['UNKNOWN','CONFIRMED','UNCONFIRMED','CONFLICTED','REPLACED']);coinbase=bool(i%2);ready=bool(i%3);observation=dict(status=status,confirmations=count,active_chain=active)
  policy=ConfirmationPolicy(baseline,tiers,Amount(minimum));result=policy.evaluate(Amount(units),observation,coinbase=coinbase,accounting_ready=ready)
  for key in ['units','required_confirmations','observed_confirmations']:
   if result[key] is not None:result[key]=str(result[key])
  cases.append(dict(id=i,fee=str(fee),members=[dict(operationId=m['operation_id'],units=str(m['units'])) for m in members],allocation=expected,confirmations=baseline,threshold=str(threshold),minimum=str(minimum),units=str(units),observation=observation,coinbase=coinbase,ready=ready,evaluation=result))
 body=json.dumps(dict(schema_version=1,seed=911,unique_cases=256,financial_observations_per_case=3,cases=cases),sort_keys=True,separators=(',',':'))+'\n';file=OUT/'VECTORS.json';file.write_text(body);file.chmod(0o600)
 sources=['sdk/python/src/mercatura/exchange/fees.py','sdk/python/src/mercatura/exchange/settlement.py','sdk/typescript/src/exchange-fee-policy.ts','sdk/typescript/src/exchange-settlement.ts'];record=dict(status='GENERATED_EXPECTATIONS_NOT_TYPESCRIPT_QUALIFICATION',vector_sha256=hashlib.sha256(body.encode()).hexdigest(),source_sha256={f:hashlib.sha256((ROOT/f).read_bytes()).hexdigest() for f in sources},unique_cases=256,observations=768);(OUT/'INPUTS.json').write_text(json.dumps(record,indent=2)+'\n');print('Generated 256 exact financial cases/768 observations; TypeScript execution required')
if __name__=='__main__':main()
