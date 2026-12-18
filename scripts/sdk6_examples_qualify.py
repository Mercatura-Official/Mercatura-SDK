#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Execute safe SDK6 examples and full payment helper contract with simulated Core."""
from pathlib import Path
import argparse,hashlib,json,os,subprocess,sys,time
ROOT=Path(__file__).resolve().parents[1]
PAYMENT=r'''
import sys,pathlib,runpy
sys.path.insert(0,sys.argv[2])
from unittest.mock import patch
from mercatura.rpc import RPCClient,Endpoint,Credentials,StaticCredentials
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.transactions import TransactionClient
from mercatura.transactions.journal import SubmissionJournal
from mercatura.transactions.models import TransactionOutput
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import MercaturaError
from test_wallet_signing import WalletSigningTests
from test_wallet_provider import DataTransport
functions=runpy.run_path(sys.argv[1],run_name='sdk6_doc_contract');fixture=WalletSigningTests();fixture.setUp()
try:
 with RPCClient(Endpoint(fixture.network),StaticCredentials(Credentials('synthetic','synthetic')),transport=DataTransport(),maximum_retries=0) as rpc,SubmissionJournal(pathlib.Path(fixture.temp.name)/'example.sqlite') as journal:
  provider=CoreBlockchainProvider(rpc,fixture.network)
  with patch.object(provider,'status',side_effect=fixture.provider.status),patch.object(provider,'unspent',side_effect=fixture.provider.unspent),patch.object(provider,'previous_output',side_effect=fixture.provider.previous_output):
   recipients=tuple(TransactionOutput(Address.parse(fixture.receiving.address,fixture.network),Amount(40000)) for _ in range(2));limits=FeeLimits(Amount(1000),FeeRate(1,100))
   preview=functions['prepare_payment'](fixture.wallet,provider,recipients,fixture.change,limits)
   try:functions['sign_payment'](fixture.wallet,provider,'docs-pay',preview)
   except MercaturaError:pass
   else:raise AssertionError('implicit signing authority')
   ticket,signed=functions['sign_payment'](fixture.wallet,provider,'docs-pay',preview,authorize=True)
   with patch.object(TransactionClient,'test_acceptance',return_value={'allowed':True}),patch.object(rpc,'_controlled_call',return_value=signed.txid):
    result=functions['broadcast_payment'](fixture.db,provider,journal,ticket,authorize=True);assert result.state=='SUBMITTED'
    try:functions['broadcast_payment'](fixture.db,provider,journal,ticket,authorize=True)
    except MercaturaError:pass
    else:raise AssertionError('duplicate execution')
 print('PASS real native payment helper signature, immutable repeated payouts, explicit authorization and one-time modeled submission; no live Core')
finally:fixture.tearDown()
'''

def qualify(python,output,installed=False):
    started=time.monotonic();env=os.environ.copy();env.pop('PYTHONPATH',None)
    if not installed:env['PYTHONPATH']=str(ROOT/'sdk/python/src')
    flags=['-I'] if installed else []
    examples=['python_independent_wallet.py','python_independent_offline.py','python_independent_payment.py'];records=[]
    for name in examples:
        result=subprocess.run([str(python),*flags,str(ROOT/'examples'/name)],cwd='/tmp',env=env,capture_output=True,text=True,timeout=60)
        if result.returncode:raise RuntimeError(name+' failed: '+result.stderr[-1200:])
        records.append(dict(name=name,result=json.loads(result.stdout)))
    result=subprocess.run([str(python),*flags,'-c',PAYMENT,str(ROOT/'examples/python_independent_payment.py'),str(ROOT/'sdk/python/tests')],cwd='/tmp',env=env,capture_output=True,text=True,timeout=60)
    if result.returncode:raise RuntimeError('payment helper contract failed: '+result.stderr[-1200:])
    record=dict(status='PASS',mode='fresh_installed_wheel' if installed else 'source',example_programs=3,full_payment_helper_contract=1,results=records,scope='Synthetic/no financial execution CLIs; full helper uses real native signatures and modeled Core transport, not live integration',example_sha256={name:hashlib.sha256((ROOT/'examples'/name).read_bytes()).hexdigest() for name in examples},seconds=round(time.monotonic()-started,3));output.write_text(json.dumps(record,indent=2)+'\n');print('PASS3 safe executable examples +1 complete native/modeled payment contract;',record['mode'])

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--python',type=Path,default=Path(sys.executable));p.add_argument('--installed',action='store_true');p.add_argument('--output',type=Path,required=True);a=p.parse_args();qualify(a.python,a.output,a.installed)
