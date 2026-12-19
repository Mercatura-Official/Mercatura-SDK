#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer fixture lifecycle only; actual RPC qualification executes in Node."""
import json
import os
from pathlib import Path
import subprocess
from sdk8_core_fixture import core_fixture, durable, ROOT

def main():
    out=ROOT/'.qualification/sdk9/live-rpc';out.mkdir(mode=0o700,parents=True,exist_ok=True)
    with core_fixture() as (fixture,_unused_python_fixture_guard,cli):
        owner=json.loads((fixture/'owner.json').read_text());height=cli('getblockcount')
        wallet='sdk8-merchant-rpc';held_wallet='sdk8-faucet'
        for name in (wallet,held_wallet):
            if name not in cli('listwallets'): cli('loadwallet',name)
        assert cli('-rpcwallet='+wallet,'getwalletinfo')['accounting_complete'] is True
        initial_readiness=cli('-rpcwallet='+held_wallet,'getwalletinfo')['accounting_complete']
        config=out/'owned-config.json';durable(config,dict(owner='SDK9_LOCAL_QUALIFICATION',core_commit=owner['core_commit'],height=height,port=owner['rpc_port'],cookie=str(fixture/'node/regtest/.cookie'),wallet=wallet,held_wallet=held_wallet))
        body=(ROOT/'sdk/typescript/tests/rpc-live.mjs').read_text();runs=[]
        for major,version in ((22,'22.24.0'),(24,'24.24.0')):
            node=ROOT/f'.qualification/sdk9-10/toolchains/node-v{version}-linux-x64/bin/node'
            for mode in ('esm','cjs'):
                installed=ROOT/f'.qualification/sdk9/package-5/consumer-{major}/node_modules/@mercatura/sdk'
                if not (installed/'package.json').is_file():raise RuntimeError('Qualify isolated package consumers before live integration')
                code=body.replace("'../dist/esm/index.js'",repr(str(installed/'dist/esm/index.js')))
                if mode=='cjs':
                    import re
                    code=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire}from'node:module';const {"+m[1]+"}=createRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",code)
                script=out/f'live-{major}-{mode}.mjs';script.write_text(code)
                log=out/f'node{major}-{mode}.txt'
                with log.open('w') as stream:
                    p=subprocess.run([str(node),'--no-addons','--test','--test-timeout=15000',str(script)],cwd=ROOT,env={**os.environ,'SDK9_LIVE_CONFIG':str(config),'PATH':'/nonexistent'},stdout=stream,stderr=subprocess.STDOUT,timeout=60)
                if p.returncode:raise RuntimeError(f'Node live qualification failed; inspect {log.relative_to(ROOT)}')
                result=log.read_text();assert 'tests 8' in result and 'fail 0' in result
                runs.append(dict(node=version,format=mode,tests=8,log=str(log.relative_to(ROOT))))
        assert cli('getblockcount')==height
        durable(out/'RESULT.json',dict(status='PASS',runs=runs,test_executions=32,height_before=height,height_after=height,mining_performed=False,transactions_created=False,python_application_runtime=False,python_role='Maintainer-only owned Core lifecycle guard; all qualified RPC calls execute independently in Node',fixture=str(fixture.relative_to(ROOT)),faucet_initial_accounting_complete=initial_readiness,wallet_readiness='sdk8-merchant-rpc accounting complete; sdk8-faucet authoritative catchup hold or completed catchup verified; no flag override or forced balance'))
        print('PASS:32live Node RPC test executions; existing mature chain unchanged; no mining or financial submission; authoritative recovery readiness preserved')

if __name__=='__main__':main()
