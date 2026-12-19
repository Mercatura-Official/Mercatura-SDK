#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Deterministic public interoperability cases; never custody randomness or spending authorization."""
import hashlib,json,random
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,SpentOutput
from mercatura.transactions.independent import construct_standard
from mercatura.transactions.authorization import standard_auth_digest
ROOT=Path(__file__).resolve().parents[1];DEST=ROOT/'sdk/typescript/tests/vectors/standard-auth.json'
def main():
 if DEST.exists():raise RuntimeError('Existing vector inventory must be verified, never silently regenerated')
 native=NativeLibrary(str(ROOT/'build/sdk7-native-install/lib/libmercatura.so'));rng=random.Random(918243);cases=[]
 for index in range(256):
  name=('mainnet','testnet','signet','regtest')[index%4];network=network_parameters(name);count=1+index%12;points=tuple(OutPoint(f'{rng.getrandbits(256):064x}',rng.choice((0,1,4294967295))) for _ in range(count));inputs=tuple(TransactionInput(p,sequence=rng.choice((0,4294967294,4294967295))) for p in points);outputs=tuple(TransactionOutput(Address(network,2+(j%2),rng.randbytes(32)),Amount(rng.choice((1,2,9007199254740993)))) for j in range(1+index%8));unsigned=construct_standard(network,inputs,outputs,locktime=rng.choice((0,1,4294967295))).transaction;spent=tuple(SpentOutput(p,Amount(rng.choice((1,100000,9007199254740993))),Address(network,2,rng.randbytes(32)).script_pub_key) for p in points);selected=sorted({0,count-1});cases.append(dict(network=name,unsigned=unsigned.raw,spent=[dict(txid=o.outpoint.txid,index=str(o.outpoint.index),units=str(o.amount.units),script=o.script.hex()) for o in spent],digests=[dict(index=i,hex=standard_auth_digest(native,network,unsigned,spent,i).hex()) for i in selected]))
 files=['transactions/authorization.py','transactions/independent.py','transactions/wire.py','network/__init__.py'];source={f:hashlib.sha256((ROOT/'sdk/python/src/mercatura'/f).read_bytes()).hexdigest() for f in files};value=dict(schema_version=1,case_count=len(cases),digest_count=sum(len(c['digests']) for c in cases),generator='scripts/sdk9_authorization_vectors.py',public_fixture_seed=918243,source_sha256=source,cases=cases);DEST.write_text(json.dumps(value,separators=(',',':'))+'\n');print(f'PASS: generated{len(cases)}public authorization cases/{value["digest_count"]}digests across4pinned networks; no private keys or financial operations')
if __name__=='__main__':main()
