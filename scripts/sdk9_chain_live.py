#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Independent installed Node blockchain/UTXO/PSBT observation on the existing fixture."""
import json
import os
import re
import subprocess
from sdk8_core_fixture import core_fixture,durable,private_directory,ROOT

def main():
    out=ROOT/'.qualification/sdk9/live-chain';out.mkdir(parents=True,exist_ok=True,mode=0o700);private_directory(out)
    original=json.loads((ROOT/'.qualification/sdk9/live-transactions/owned-config.json').read_text());finance=json.loads((ROOT/'.qualification/sdk9/live-transactions/RESULT.json').read_text());assert finance['status']=='PASS'
    with core_fixture() as(fixture,_guard,cli):
        owner=json.loads((fixture/'owner.json').read_text());assert owner['nonce']==original['fixture_nonce']
        if original['finance_wallet'] not in cli('listwallets'):cli('loadwallet',original['finance_wallet'])
        height=cli('getblockcount');config={**original,'retained_offline_input':finance['retained_offline_input'],'expected_height':height,'expected_observed_units':finance['exact_finance_wallet_observed_balance_units']};configfile=out/'owned-config.json';durable(configfile,config)
        runs=[];body=(ROOT/'sdk/typescript/tests/blockchain-live.mjs').read_text()
        for major,version in ((22,'22.24.0'),(24,'24.24.0')):
            installed=ROOT/f'.qualification/sdk9/package-6/consumer-{major}/node_modules/@mercatura/sdk'
            for format in ('esm','cjs'):
                code=body.replace("'../dist/esm/index.js'",repr(str(installed/'dist/esm/index.js')))
                if format=='cjs':code=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire}from'node:module';const {"+m[1]+"}=createRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",code)
                script=out/f'application-{major}-{format}.mjs';script.write_text(code);log=out/f'node{major}-{format}.txt';node=ROOT/f'.qualification/sdk9-10/toolchains/node-v{version}-linux-x64/bin/node'
                with log.open('w') as stream:result=subprocess.run([str(node),'--no-addons','--test','--test-timeout=30000',str(script)],cwd=ROOT,env={**os.environ,'SDK9_LIVE_CONFIG':str(configfile),'SDK9_CHAIN_EVIDENCE':str(out),'SDK9_CHAIN_CONTEXT':f'node{major}-{format}','PATH':'/nonexistent'},stdout=stream,stderr=subprocess.STDOUT,timeout=60)
                if result.returncode:raise RuntimeError('Live blockchain qualification failed; inspect '+str(log.relative_to(ROOT)))
                text=log.read_text();assert 'tests 7' in text and 'fail 0' in text
                runs.append(dict(node=version,format=format,tests=7,log=str(log.relative_to(ROOT))))
        assert cli('getblockcount')==height
        durable(out/'RESULT.json',dict(schema_version=1,status='PASS',test_executions=28,runs=runs,initial_height=height,final_height=height,new_blocks=0,financial_submissions=0,retained_offline_input_unchanged=True,scope='Owned pinned regtest; installed Node applications; bounded chain/UTXO observations, stateless PSBT construction/analysis and explicitly authorized UTXO scans'))
        print('PASS:28installed live blockchain/UTXO/PSBT observation executions;0mining;0financialsubmissions')

if __name__=='__main__':main()
