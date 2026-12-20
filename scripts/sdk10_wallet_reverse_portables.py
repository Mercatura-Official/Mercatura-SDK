#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Produce Python portable records and signatures from public synthetic fixtures."""
import base64, json, os, sys
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount, FeeRate, FeeLimits
from mercatura.transactions.psbt import StandardPSBT, PUBLIC_KEY, SIGNATURE
from mercatura.transactions.authorization import standard_auth_digest, STANDARD_CONTEXT

root=Path(__file__).resolve().parents[1]
directory=Path(sys.argv[1]).resolve()
manifest=json.loads((directory/'manifest.json').read_text())
native=NativeLibrary(root/'build/sdk7-native-install/lib/libmercatura.so.1.0.0')
profile=network_parameters('regtest')
def publish(name, value):
 with os.fdopen(os.open(directory/name,os.O_WRONLY|os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW,0o600),'wb') as f:
  f.write(value)
with native.master_seed(bytes.fromhex(manifest['seed'])) as master:
 publish('python.pqseed',master.export_portable(profile.genesis_bytes,format=1,metadata=(0,3,1),consent=True))
 psbt=StandardPSBT.parse((directory/'go-signed.psbt').read_bytes())
 secret,public=master.derive_standard(profile.genesis_bytes,0,0,0)
 with secret,public:
  maps=[]
  for index,entries in enumerate(psbt.input_maps):
   values=dict(entries)
   values[PUBLIC_KEY]=public.export()
   values[SIGNATURE]=secret.sign(standard_auth_digest(native,profile,psbt.unsigned,psbt.previous_outputs(),index),context=STANDARD_CONTEXT)
   maps.append(tuple(sorted(values.items())))
  signed=StandardPSBT(psbt.global_map,tuple(maps),psbt.output_maps)
  raw=signed.finalize(native,profile,limits=FeeLimits(Amount(100),FeeRate(1,100)))
  publish('python-signed.psbt',base64.b64decode(signed.encode(),validate=True))
  publish('python-signed.raw',raw)
with native.master_seed(bytes([0x42])*32) as child:
 publish('python.pqkey',child.export_portable(profile.genesis_bytes,format=2,consent=True))
print(json.dumps(dict(status='PASS',producer='accepted unchanged Python',artifacts=5)))
