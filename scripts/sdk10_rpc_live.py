#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned Core lifecycle only. SDK application qualification is independent Go."""
import hashlib,json,os,subprocess,sys,datetime
from pathlib import Path
from sdk8_core_fixture import core_fixture,durable,ROOT

def main():
 base=ROOT/'.qualification/sdk10/rpc/live';base.mkdir(mode=0o700,parents=True,exist_ok=True)
 out=base/('verification-'+datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%S%fZ'));out.mkdir(mode=0o700)
 checkpoint=json.loads((ROOT/'.qualification/sdk10/CONTINUATION.json').read_text())
 record=json.loads((ROOT/'.qualification/sdk8/fixtures/merchant-main/owner.json').read_text());owned=next(v for v in checkpoint['owned_fixtures']if v['name']=='merchant-main');assert record['nonce']==owned['nonce']
 with core_fixture()as(fixture,_maintainer_guard,cli):
  height=cli('getblockcount');tip=cli('getbestblockhash');assert height==owned['height'] and height>=178 and tip==owned['tip']
  wallet='sdk8-merchant-rpc'
  if wallet not in cli('listwallets'):cli('loadwallet',wallet)
  assert cli('-rpcwallet='+wallet,'getwalletinfo')['accounting_complete']is True
  before={}
  for point in checkpoint['never_spend_retained_outpoints']:
   txid,index=point.split(':');value=cli('gettxout',txid,index,'true');assert value is not None,point;before[point]=str(value['value'])
  config=out/'owned-config.json';durable(config,dict(owner='SDK10_OWNED_READ_ONLY',port=record['rpc_port'],cookie=str(fixture/'node/regtest/.cookie'),wallet=wallet,height=height,tip=tip,owner_nonce=record['nonce']))
  env={**os.environ,'SDK10_LIVE_CONFIG':str(config),'GOTOOLCHAIN':'local','GOPROXY':'off','GOSUMDB':'off','CGO_ENABLED':'0','GOCACHE':str(ROOT/'.qualification/sdk10/go-cache'),'GOMODCACHE':str(ROOT/'.qualification/sdk10/go-mod-cache'),'GOMAXPROCS':'4','PATH':str(ROOT/'.qualification/sdk10/toolchains/go1.27.5/go/bin')}
  command=[str(ROOT/'.qualification/sdk10/toolchains/go1.27.5/go/bin/go'),'test','-C',str(ROOT/'sdk/go'),'-json','./rpc','-run','^TestOwnedCoreRPC$','-count=1']
  with(out/'go-live.jsonl').open('w')as log:p=subprocess.run(command,cwd=ROOT,env=env,stdout=log,stderr=subprocess.STDOUT,timeout=120)
  assert p.returncode==0,'Go live qualification failed; inspect preserved go-live.jsonl'
  assert cli('getblockcount')==height and cli('getbestblockhash')==tip
  for point,amount in before.items():
   txid,index=point.split(':');value=cli('gettxout',txid,index,'true');assert value is not None and str(value['value'])==amount
  durable(out/'RESULT.json',dict(status='PASS',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),application_runtime='Go1.27.5 CGO_ENABLED=0; no Python/Node on application PATH',maintainer_role='Owned fixture lifecycle/ownership and authoritative chain comparison only',height_before=height,height_after=height,tip=tip,never_spend_outpoints_unchanged=list(before),mining=0,financial_signatures=0,submissions=0,address_issuance=0,log_sha256=hashlib.sha256((out/'go-live.jsonl').read_bytes()).hexdigest(),fixture=str(fixture.relative_to(ROOT))))
 print('PASS independent Go read-only owned Core RPC; original chain/tip/reserved offline outputs intact; no financial operations; fixture stopped')
if __name__=='__main__':main()
