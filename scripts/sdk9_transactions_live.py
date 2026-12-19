#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned fixture provisioning only; installed Node independently performs finance."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import time
from sdk8_core_fixture import core_fixture,durable,private_directory,ROOT
from mercatura.amounts import Amount

OUT=ROOT/'.qualification/sdk9/live-transactions'
BODY=ROOT/'sdk/typescript/tests/transactions-live.mjs'
VERSIONS={22:'22.24.0',24:'24.24.0'}

def main():
    assert subprocess.run(['git','check-ignore','--quiet','.qualification/sdk9/live-transactions/STATE.json'],cwd=ROOT).returncode==0
    OUT.mkdir(parents=True,exist_ok=True,mode=0o700)
    private_directory(OUT)
    package=json.loads((ROOT/'docs/implementation/sdk9/SDK9_6_PACKAGE_QUALIFICATION.json').read_text())
    assert package['status']=='PASS' and package['package_inventory_count']==97
    prior=OUT/'RESULT.json'
    if prior.exists() and json.loads(prior.read_text()).get('status')=='PASS':
        raise RuntimeError('Existing qualified live evidence must be verified/reused; do not recreate financial tests')
    with core_fixture() as(fixture,_fixture_guard,cli):
        owner=json.loads((fixture/'owner.json').read_text());configfile=OUT/'owned-config.json'
        config=json.loads(configfile.read_text()) if configfile.exists() else None
        names=[w['name'] for w in cli('listwalletdir')['wallets']]
        finance='sdk9-core-finance'
        if config is not None:
            assert config['fixture_nonce']==owner['nonce'] and config['finance_wallet']==finance and config['owner']=='SDK9_LOCAL_QUALIFICATION'
            if finance not in names:raise RuntimeError('Preserved SDK9 finance wallet missing; restoration required, never recreate identity')
        elif finance not in names:
            cli('createwallet',finance)
        for name in ('sdk8-faucet',finance):
            if name not in cli('listwallets'):cli('loadwallet',name)
        if config is None:
            block=cli('getblockhash','7');source=cli('getblock',block,'1')['tx'][0];previous=cli('gettxout',source,'0','true')
            if previous is None or previous['coinbase'] is not True or previous['confirmations']<101:raise RuntimeError('Original unused mature SDK9 funding input unavailable; reconcile before proceeding')
            source_units=Amount.from_rpc(previous['value']).units
            if source_units<=41000:raise RuntimeError('Synthetic funding value does not satisfy explicit financial budget')
            preparation=json.loads((fixture/'preparation.json').read_text())
            def address(label):
                labels=cli('-rpcwallet='+finance,'listlabels')
                if label in labels:
                    addresses=list(cli('-rpcwallet='+finance,'getaddressesbylabel',label))
                    if len(addresses)!=1:raise RuntimeError('Ambiguous preserved SDK9 address allocation')
                    return addresses[0]
                return cli('-rpcwallet='+finance,'getnewaddress',label)
            contexts=[]
            for major in (22,24):
                for mode in ('esm','cjs'):
                    identity=f'node{major}-{mode}'
                    contexts.append(dict(id=identity,node_major=major,format=mode,funding_index=len(contexts),funding_address=address('sdk9.6-fund-'+identity),recipient=address('sdk9.6-recipient-'+identity)))
            config=dict(schema_version=1,owner='SDK9_LOCAL_QUALIFICATION',fixture_nonce=owner['nonce'],core_commit=owner['core_commit'],port=owner['rpc_port'],cookie=str(fixture/'node/regtest/.cookie'),evidence_root=str(OUT),faucet_wallet='sdk8-faucet',finance_wallet=finance,faucet_change=preparation['mining_address'],finance_change=address('sdk9.6-change'),source_txid=source,source_units=str(source_units),context_funding_units='10000',contexts=contexts,initial_height=cli('getblockcount'))
            durable(configfile,config)
        else:
            assert cli('getblock',cli('getblockhash','7'),'1')['tx'][0]==config['source_txid']
        attempts=OUT/'ATTEMPTS.json';counter=json.loads(attempts.read_text()) if attempts.exists() else {'attempts':[]}
        def run_node(mode,context,major,format):
            version=VERSIONS[major];installed=ROOT/f'.qualification/sdk9/package-6/consumer-{major}/node_modules/@mercatura/sdk'
            body=BODY.read_text().replace("'../dist/esm/index.js'",repr(str(installed/'dist/esm/index.js')))
            if format=='cjs':body=re.sub(r"import\{([^}]+)\}from'[^']+index.js';",lambda m:"import{createRequire}from'node:module';const {"+m[1]+"}=createRequire(import.meta.url)("+repr(str(installed/'dist/cjs/index.js'))+");",body)
            script=OUT/f'application-{context}-{mode}.mjs';script.write_text(body)
            index=len(counter['attempts'])+1;log=OUT/f'{index:03d}-{context}-{mode}.txt'
            record=dict(context=context,mode=mode,node=version,format=format,log=str(log.relative_to(ROOT)),status='RUNNING');counter['attempts'].append(record);durable(attempts,counter)
            node=ROOT/f'.qualification/sdk9-10/toolchains/node-v{version}-linux-x64/bin/node'
            with log.open('w') as output:
                process=subprocess.run([str(node),'--no-addons',str(script)],cwd=ROOT,env={**os.environ,'SDK9_LIVE_CONFIG':str(configfile),'SDK9_FINANCIAL_MODE':mode,'SDK9_FINANCIAL_CONTEXT':context,'PATH':'/nonexistent'},stdout=output,stderr=subprocess.STDOUT,timeout=120)
            record['status']='PASS' if process.returncode==0 else 'FAIL';record['exit_code']=process.returncode;durable(attempts,counter)
            if process.returncode:raise RuntimeError('Node financial gate failed; inspect '+str(log.relative_to(ROOT))+' and original persistent STATE/journal; never automatically recreate')
        def mine_if_needed(txids,label):
            for txid in txids:
                value=cli('getrawtransaction',txid,'true')
                if value.get('confirmations',0)>=1:continue
                break
            else:return
            checkpoint=OUT/(label+'-mining.json');state=json.loads(checkpoint.read_text()) if checkpoint.exists() else dict(stage='BEFORE_MINING',height=cli('getblockcount'),txids=txids)
            if state['txids']!=txids:raise RuntimeError('Preserved mining checkpoint has different original transaction identities')
            durable(checkpoint,state)
            # Recovery checks existing confirmations first; never regenerate a chain.
            if state['stage']=='BEFORE_MINING':
                if cli('getblockcount')!=state['height']:raise RuntimeError('Interrupted owned mining requires exact chain reconciliation')
                cli('generatetoaddress','1',config['faucet_change'],rpc_timeout=120);state['stage']='MINED';state['height_after']=cli('getblockcount');durable(checkpoint,state)
            for txid in txids:assert cli('getrawtransaction',txid,'true').get('confirmations',0)>=1
        run_node('bootstrap','bootstrap',24,'esm')
        bootstrap=json.loads((OUT/'bootstrap/STATE.json').read_text());assert bootstrap['stage'] in ('SUBMITTED','QUALIFIED');config['funding_txid']=bootstrap['txid'];durable(configfile,config)
        mine_if_needed([bootstrap['txid']],'bootstrap')
        run_node('confirm','bootstrap',24,'esm')
        results=[]
        for entry in config['contexts']:
            statefile=OUT/entry['id']/'STATE.json'
            if entry['id']=='node22-esm' and statefile.exists() and json.loads(statefile.read_text())['stage']=='BEFORE_PSBT_SIGN':
                run_node('recover-existing-raw',entry['id'],entry['node_major'],entry['format'])
            run_node('run',entry['id'],entry['node_major'],entry['format'])
            state=json.loads((OUT/entry['id']/'STATE.json').read_text());assert state['stage'] in ('SUBMITTED','QUALIFIED');results.append(state['txid'])
        mine_if_needed(results,'financial')
        for entry in config['contexts']:run_node('confirm',entry['id'],entry['node_major'],entry['format'])
        run_node('offline','node22-esm',22,'esm')
        supplement=json.loads((OUT/'node22-esm/offline/RESULT.json').read_text());assert supplement['status']=='PASS' and supplement['financial_submission'] is False
        reports=[json.loads((OUT/c/'RESULT.json').read_text()) for c in ['bootstrap']+[e['id'] for e in config['contexts']]]
        assert all(r['status']=='PASS' for r in reports)
        end=cli('getblockcount');funding_fee=int(bootstrap['fee_units']);finance_fees=sum(int(r['fee_units']) for r in reports if r['context']!='bootstrap')
        current=Amount.from_rpc(cli('-rpcwallet='+finance,'getbalance')).units
        assert current==4*10000-finance_fees
        record=dict(schema_version=1,status='PASS',scope='Independent installed Node Core-backed financial interfaces; isolated synthetic regtest only',node_versions=list(VERSIONS.values()),formats=['esm','cjs'],wallet=finance,source_coinbase_height=7,source_outpoint=config['source_txid']+':0',initial_height=config['initial_height'],final_height=end,new_blocks=end-config['initial_height'],mature_chain_regenerated=False,financial_workflows=reports,supplemental_offline_psbt=supplement,original_missing_psbt_response_recovered=False,original_signing_operation_replayed=False,bootstrap_fee_units=str(funding_fee),finance_fee_units=str(finance_fees),exact_finance_wallet_observed_balance_units=str(current),observed_balance_is_available_balance=False,retained_offline_input=supplement['source_outpoint_retained_for_offline_authorization'],original_signed_bytes_retained=True,raw_and_psbt_authorization_verified_by_pinned_core=True,confirmation_is_guaranteed_finality=False,package_archive_sha256=package['archive_sha256'],node_application_requires_python=False,python_role='Maintainer-only owned Core lifecycle, synthetic wallet/address setup and bounded mining',core_source_or_binary_modified=False)
        durable(prior,record)
        print('PASS:5owned live financial workflows;4Node runtime/format contexts; exactfee/balance reconciliation; original signed evidence retained')

if __name__=='__main__':main()
