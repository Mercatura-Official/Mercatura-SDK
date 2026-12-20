#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Build/run safe examples; optional owned read-only Core lifecycle is maintainer-only."""
import datetime,hashlib,json,os,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk10/documentation/examples-attempt2'
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def run():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=False);library=ROOT/'build/sdk7-native-install/lib/libmercatura.so';results=[]
 for source in sorted((ROOT/'sdk/go/examples').glob('*/main.go')):
  name=source.parent.name;binary=OUT/name;log=OUT/(name+'-build.log')
  with log.open('w')as f:subprocess.run([str(ROOT/'scripts/sdk10_go.sh'),'build','-C',str(ROOT/'sdk/go'),'-o',str(binary),'./examples/'+name],cwd=ROOT,stdout=f,stderr=subprocess.STDOUT,check=True)
  args=[str(binary)];env={**os.environ,'PATH':'/nonexistent','SDK_EXAMPLE_PASSWORD':'owned synthetic example qualification password'}
  if name in('independent-wallet','mercaweave'):
   private=OUT/(name+'-owned');private.mkdir(mode=0o700);args+=['-directory',str(private),'-library',str(library)]
  with(OUT/(name+'-execute.log')).open('w')as f:subprocess.run(args,cwd=ROOT,env=env,stdout=f,stderr=subprocess.STDOUT,check=True,timeout=60)
  results.append(dict(example=str(source.relative_to(ROOT)),source_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest(),status='PASS',network=False,financial_signing=False,application_path='/nonexistent'))
 # Explicit local-storage notification example, same already-built binary.
 with(OUT/'notifications-storage-execute.log').open('w')as f:subprocess.run([str(OUT/'notifications'),'storage',str(OUT)],env={**os.environ,'PATH':'/nonexistent'},stdout=f,stderr=subprocess.STDOUT,check=True)
 from sdk8_core_fixture import core_fixture
 state=json.loads((ROOT/'.qualification/sdk10/CONTINUATION.json').read_text());owned=next(v for v in state['owned_fixtures']if v['name']=='merchant-main');record=json.loads((ROOT/'.qualification/sdk8/fixtures/merchant-main/owner.json').read_text());assert record['nonce']==owned['nonce']
 with core_fixture()as(fixture,_guard,cli):
  height=cli('getblockcount');tip=cli('getbestblockhash');assert height==owned['height']==234 and tip==owned['tip'];before={}
  for point in state['never_spend_retained_outpoints']:
   tx,index=point.split(':');value=cli('gettxout',tx,index,'true');assert value is not None;before[point]=str(value['value'])
  with(OUT/'first-rpc-owned-read.log').open('w')as f:subprocess.run([str(OUT/'first-rpc'),'-read','-cookie',str(fixture/'node/regtest/.cookie'),'-port',str(record['rpc_port']),'-mercaweave-height','0'],env={**os.environ,'PATH':'/nonexistent'},stdout=f,stderr=subprocess.STDOUT,check=True,timeout=30)
  assert cli('getblockcount')==height and cli('getbestblockhash')==tip
  for point,value in before.items():tx,index=point.split(':');assert str(cli('gettxout',tx,index,'true')['value'])==value
 write(OUT/'RESULT.json',dict(status='PASS',utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),examples=results,actual_first_rpc_read=True,chain_height_before_after=height,tip=tip,reserved_inputs_unchanged=list(before),financial_submissions=0,go_wallets='New isolated synthetic encrypted wallets; no Core funds/private keys used',native_sha256=hashlib.sha256(library.read_bytes()).hexdigest(),fixture_stopped=True));print('PASS',len(results),'examples compiled/executed; actual owned read-only RPC; reserved inputs/tip unchanged')
if __name__=='__main__':run()
