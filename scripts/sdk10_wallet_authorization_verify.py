#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only accepted Python verification of actual Go transaction bytes."""
import json,sys
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import SpentOutput
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
root=Path(__file__).resolve().parents[1];vectors=json.loads((root/'sdk/go/wallet/testdata/authorization.json').read_text());by_id={v['id']:v for v in vectors['cases']};native=NativeLibrary(root/'build/sdk7-native-install/lib/libmercatura.so.1.0.0');checks=0;signatures=0
for file in sys.argv[1:]:
 for exported in json.loads(Path(file).read_text())['cases']:
  v=by_id[exported['id']];profile=network_parameters(v['network']);tx=decode_transaction(bytes.fromhex(exported['signed']));assert serialize_transaction(tx,witnesses=tuple(()for _ in tx.inputs)).hex()==v['raw'];checks+=1
  spent=tuple(SpentOutput(OutPoint(p['txid'],p['index']),Amount(int(p['units'])),bytes.fromhex(p['script']))for p in v['previous'])
  for i,item in enumerate(tx.inputs):
   digest=standard_auth_digest(native,profile,tx,spent,i);assert digest.hex()==v['digests'][i];assert len(item.witness)==2
   with native.public_key(item.witness[1])as key:
    assert b'\x52\x20'+key.standard_commitment()==spent[i].script;assert key.verify(digest,item.witness[0],context=STANDARD_CONTEXT)
   checks+=3;signatures+=1
print(json.dumps(dict(status='PASS',checks=checks,signatures=signatures,files=len(sys.argv)-1)))
