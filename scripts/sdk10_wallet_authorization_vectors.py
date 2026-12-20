#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only functional transaction interoperability; public synthetic seed."""
import hashlib,json
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,SpentOutput
from mercatura.transactions.ordered import ordered_unsigned
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
ROOT=Path(__file__).resolve().parents[1]
def main():
 lib=ROOT/'build/sdk7-native-install/lib/libmercatura.so.1.0.0'
 assert hashlib.sha256(lib.read_bytes()).hexdigest()=='d1a9045178cb86fc408885e88a63addbbe0740e336d826f18cca7c5564f413e2'
 native=NativeLibrary(lib);seed=bytes(range(32));cases=[]
 with native.master_seed(seed)as master:
  for name in ('mainnet','testnet','regtest','signet'):
   profile=network_parameters(name)
   for count in (1,3):
    secret,public=master.derive_standard(profile.genesis_bytes,0,0,0)
    with secret,public:
     commitment=public.standard_commitment();address=Address(profile,2,commitment)
     inputs=tuple(TransactionInput(OutPoint(hashlib.sha256(f'public-authority:{i}'.encode()).hexdigest(),i),4294967295-i)for i in range(count))
     outputs=(TransactionOutput(address,Amount(12345)),TransactionOutput(address,Amount(23456)),TransactionOutput(Address(profile,3,bytes(range(32))),Amount(1)))
     transaction=decode_transaction(bytes.fromhex(ordered_unsigned(profile,inputs,outputs,locktime=178)))
     spent=tuple(SpentOutput(item.outpoint,Amount(9007199254740993+i),address.script_pub_key)for i,item in enumerate(inputs))
     digests=tuple(standard_auth_digest(native,profile,transaction,spent,i)for i in range(count))
     witnesses=tuple((secret.sign(digest,context=STANDARD_CONTEXT),public.export())for digest in digests)
     signed=serialize_transaction(transaction,witnesses=witnesses)
     cases.append(dict(id=f'{name}-{count}',network=name,raw=transaction.raw,signed=signed.hex(),digests=[v.hex()for v in digests],previous=[dict(txid=v.outpoint.txid,index=v.outpoint.index,units=str(v.amount.units),script=v.script.hex())for v in spent]))
 result=dict(schema_version=1,scope='Public synthetic seed and transaction contexts; signature/format interoperability only, no chain trust or spending authority',seed=seed.hex(),cases=cases)
 out=ROOT/'sdk/go/wallet/testdata/authorization.json';out.write_text(json.dumps(result,sort_keys=True,indent=2)+'\n');print(json.dumps(dict(cases=len(cases),signatures=sum(len(c['digests'])for c in cases),sha256=hashlib.sha256(out.read_bytes()).hexdigest())))
if __name__=='__main__':main()
