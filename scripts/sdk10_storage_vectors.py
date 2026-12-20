#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only public identity/scope/JSON vectors from accepted Python."""
import hashlib,json,sys
from dataclasses import replace
from pathlib import Path
from mercatura.wallet.independent import WalletIdentity,WalletKind
from mercatura.wallet.independent_store import _encode,_decode
from mercatura.network import network_parameters,NetworkParameters
from mercatura.exchange.models import canonical,network_scope
ROOT=Path(__file__).resolve().parents[1]
if len(sys.argv)>1:
 export=json.loads(Path(sys.argv[1]).read_text());checks=0
 for item in export['identities']:
  assert _encode(_decode(item['encoded']))==item['encoded'];checks+=1
 for item in export['canonical']:
  assert canonical(json.loads(item['input']))==item['expected'];checks+=1
 for item in export['scopes']:
  options={'signet_challenge':bytes.fromhex(item['challenge'])}if item['challenge']else{}
  profile=network_parameters(item['network']);profile=replace(profile,**options)if options else profile
  assert canonical(network_scope(profile))==item['encoded'];checks+=1
 print('PASS accepted Python verifies actual Go public storage exports:',checks,'checks; no native secrets or financial activity');raise SystemExit()
identities=[];scopes=[]
profiles=[(n,None,network_parameters(n))for n in ['mainnet','testnet','regtest','signet']]+[('signet','51',replace(network_parameters('signet'),signet_challenge=b'\x51'))]
for name,challenge,profile in profiles:
 for kind in list(WalletKind)if challenge is None else[WalletKind.WATCH_ONLY]:
  root='ab'*32 if kind in(WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER)else None
  identity=WalletIdentity('40000000-0000-4000-8000-000000000008',kind,profile,root)
  identities.append(dict(network=name,challenge=challenge,kind=kind.value,root=root,encoded=_encode(identity)))
 scopes.append(dict(network=name,challenge=challenge,encoded=canonical(network_scope(profile))))
values=[None,True,False,0,-2**63,2**63-1,9007199254740993,'日本語😀\x7f',{'z':[1,2,None],'é':'é','a':'<>&'},[{'units':9007199254740993},True]]
vectors=dict(schema_version=1,source='Accepted Python public storage formats; no private material',identities=identities,scopes=scopes,canonical=[dict(input=json.dumps(v,ensure_ascii=False),expected=canonical(v))for v in values],source_sha256={p:hashlib.sha256((ROOT/p).read_bytes()).hexdigest()for p in['sdk/python/src/mercatura/wallet/independent.py','sdk/python/src/mercatura/wallet/independent_store.py','sdk/python/src/mercatura/exchange/models.py']})
for target in ['wallet','exchange']:
 path=ROOT/'sdk/go'/target/'testdata/storage.json';path.parent.mkdir(exist_ok=True);path.write_text(json.dumps(vectors,indent=2)+'\n')
print('PASS accepted Python public vectors:',len(identities),'identities,',len(scopes),'network scopes,',len(values),'canonical JSON values')
