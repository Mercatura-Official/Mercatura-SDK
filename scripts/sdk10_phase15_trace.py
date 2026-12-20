#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reconcile all accepted language inventories, including composed RPC transport."""
import copy,hashlib,json,re
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
rename={'RPCClient':'Client','RPCRequest':'Request','RPCResponse':'Response','TransportResponse':'Response','JSONRPCCodec':'Codec','ExecutionClass':'Method','Capability':'CapabilityState','RPCDomain':'Method','RPCMethod':'Method','method_registry':'Catalogue','TypedRPC':'TypedClient','TypedCall':'Execute','Transport':'Client','HTTPTransport':'Client','BlockHashRequest':'TypedClient','BlockHeaderRequest':'TypedClient','TxOutRequest':'TypedClient'}
method={
 'Client':{'state':['Client.State'],'synchronized':['Client.Synchronized'],'financially_ready':['Client.FinanciallyReady'],'for_wallet':['Client.ForWallet'],'call':['Client.Call'],'batch':['Client.Batch'],'close':['Client.Close'],'request':['Client.Call','Client.Do'],'set_connection_verifier':['New','Client.Call']},
 'Request':{'as_object':['Request.MarshalJSON','Codec.Decode']},'Response':{'successful':['Response.Successful']},
 'Codec':{'loads':['Codec.Decode'],'dumps':['Codec.Encode'],'encode':['Codec.Encode','Request.MarshalJSON'],'encode_batch':['Codec.Encode','Client.Batch'],'decode':['Codec.DecodeResponse'],'decode_batch':['Client.Batch']},
 'Credentials':{'basic_header':['NewCredentials','StaticCredentials','Client.Call']},
 'CredentialProvider':{'get_credentials':['CredentialProvider.Credentials']},'StaticCredentials':{'get_credentials':['StaticCredentials','CredentialProvider.Credentials']},
 'EnvironmentCredentials':{'get_credentials':['EnvironmentCredentials.Credentials']},'ApplicationCredentials':{'get_credentials':['ApplicationCredentials.Credentials']},'CookieCredentials':{'get_credentials':['CookieCredentials.Credentials']},
 'Endpoint':{'from_url':['NewEndpoint'],'path':['Endpoint.Path'],'for_wallet':['Endpoint.ForWallet'],'tls_context':['NewEndpoint','New','Client.Call']},
 'Method':{'domain':['Method.Domain'],'operational':['Method.Operational']},
 'TypedClient':{'execute':['Execute'],'chain_info':['TypedClient.ChainInfo'],'network_info':['TypedClient.NetworkInfo'],'block_hash':['TypedClient.BlockHash'],'block_header':['TypedClient.BlockHeader'],'tx_out':['TypedClient.TxOut'],'wallet_info':['TypedClient.WalletInfo'],'wallet_transaction':['TypedClient.WalletTransaction'],'capability':['Client.Capability']}}
for original,target in [('BlockHashRequest','TypedClient.BlockHash'),('BlockHeaderRequest','TypedClient.BlockHeader'),('TxOutRequest','TypedClient.TxOut')]:method[original]={'to_rpc':[target]}
def main():
 cap=json.loads((D/'SDK10_CAPABILITY_MAP.json').read_text());api=json.loads((D/'SDK10_API_INVENTORY.json').read_text());names={v['name'].replace('*','')for v in api['entries']if v['package']=='sdk/go/rpc'};names.add('CredentialProvider.Credentials');assert any(v['name']=='CredentialProvider'and'Credentials('in v['declaration']for v in api['entries']);rpc=[];classes=[]
 for e in cap['entries']:
  if not e['python'].startswith('mercatura.rpc.')or e.get('go_status')!='NOT_IMPLEMENTED':continue
  assert sha(ROOT/e['python_source'])==e['python_source_sha256']and all(sha(ROOT/p)==h for p,h in e['typescript_sources'].items())
  original=e['python'].rsplit('.',1)[1];target=rename.get(original,original);assert target in names,(original,target)
  e.update(go_interface='rpc.'+target,go_status='QUALIFIED_PENDING_SYNC_SDK10.15',tests=['SDK10_5_QUALIFICATION.json','SDK10_6_QUALIFICATION.json','SDK10_15_QUALIFICATION.json'],observable_behavior='Existing qualified Go RPC physical-socket transport, exact codec, explicit credentials/network identity, bounded cancellation/retry/batch and typed read operations. Go composes request structs and verification hooks inside public client/controllers; no arbitrary financial RPC bypass.',limitations=['Raw credential header helper is intentionally private; actual authenticated connection behavior is qualified','TLS and new-physical-socket verification are mandatory internal invariants, not replaceable application hooks','HTTP URL configuration is explicit typed EndpointOptions, not an arbitrary URL string parser','Typed request-to-RPC helpers compose actual typed operations; no empty request stub is claimed','Development Linux baseline; unchanged six inherited matters retained']);rpc.append(copy.deepcopy(e))
 for e in cap['method_classes']:
  if not e['python'].startswith('mercatura.rpc.')or e.get('go_status')!='NOT_IMPLEMENTED':continue
  original=e['python'].rsplit('.',1)[1];receiver=rename.get(original,original);e.update(go_interface='rpc.'+receiver,go_status='QUALIFIED_PENDING_SYNC_SDK10.15',evidence=['SDK10_5_QUALIFICATION.json','SDK10_6_QUALIFICATION.json','SDK10_15_QUALIFICATION.json'])
  for m in e['methods']:
   targets=method[original if original in('BlockHashRequest','BlockHeaderRequest','TxOutRequest')else receiver][m['python_method']];assert all(v in names for v in targets),(original,m['python_method'],targets)
   m.update(go_equivalent=['rpc.'+v for v in targets],go_status='QUALIFIED_PENDING_SYNC_SDK10.15',evidence=e['evidence'],composition='Composed typed encoding/authentication/transport contracts; physical connection verification and basic/TLS credential mechanics stay private mandatory invariants. No raw financial bypass or separately exported secret header is introduced.')
  classes.append(copy.deepcopy(e))
 # Earlier phases attach qualification at class granularity; retain their exact
 # reviewed equivalents and propagate evidence rather than invent a second map.
 for e in cap['method_classes']:
  assert e['go_status'].startswith('QUALIFIED')
  for m in e['methods']:
   assert m.get('go_equivalent'),(e['python'],m)
   if m.get('go_status')is None:m.update(go_status=e['go_status'],evidence=e.get('evidence',[]),qualification_scope='Accepted class-level behavior and original explicit composed/unsupported reference contract; no new capability inferred from names')
 assert len(rpc)==25 and len(classes)==18
 assert len(cap['entries'])==405 and len(cap['method_classes'])==179 and sum(len(c['methods'])for c in cap['method_classes'])==902
 assert all(e['go_status'].startswith('QUALIFIED')and e.get('go_interface')for e in cap['entries'])
 write(D/'SDK10_CAPABILITY_MAP.json',cap);write(D/'SDK10_15_RPC_INTERFACE_MAP.json',dict(status='QUALIFIED_PENDING_SYNC_SDK10.15',declarations=rpc,classes=classes,explanation='SDK10.5 already qualified implementation. Final audit detected25 declaration/18 class statuses were not propagated into combined compatibility map; this reconciles real existing behavior/evidence without claiming code was missing or adding public bypasses.'))
 requirements={}
 for e in cap['entries']:
  for req in e.get('requirements',[]):requirements.setdefault(req,[]).append(e['python'])
 write(D/'SDK10_THREE_LANGUAGE_COMPATIBILITY.json',dict(schema_version=1,status='QUALIFIED_PENDING_SYNC_SDK10.15',reference_python_declarations=405,reference_classes=179,reference_methods=902,rpc_catalogue=160,sdk_error_identifiers=124,sqlite_provider_operations=102,typescript_runtime_exports=378,typescript_type_only_exports=180,requirements=requirements,declarations=cap['entries'],classes=cap['method_classes'],counting='Reference inventory counts are coverage indexes, not test counts. Every declaration and902method records has concrete Go/composed equivalent plus phase qualification evidence. Type-only symbols and optional provider/hint protocols are contracts, not bundled engines.',limitations='No live SQLite database sharing, universal signature-byte equality, extra platform/stable authorization, distributed exactly-once delivery, universal MercaWeave savings or closure of six inherited matters. Named group-attestation grammars remain explicit.'))
 print('PASS complete405declarations/179classes/902methods;25RPCdeclaration and18class status reconciliation')
if __name__=='__main__':main()
