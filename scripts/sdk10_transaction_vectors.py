#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only accepted Python wire/PSBT vector producer. No real signing."""
import base64,dataclasses,hashlib,json,struct
from pathlib import Path
from mercatura.network import network_parameters
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,compact,vector
from mercatura.transactions.ordered import ordered_unsigned
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.transactions.psbt import StandardPSBT
ROOT=Path(__file__).resolve().parents[1]

def main():
 cases=[];network=network_parameters('regtest')
 for count in (1,2,4,16):
  for output_count in (1,2,3,7):
   for witnessed in (False,True):
    inputs=tuple(TransactionInput(OutPoint(hashlib.sha256(f'owned-vector:{count}:{i}'.encode()).hexdigest(),i),2**32-1-i)for i in range(count))
    outputs=tuple(TransactionOutput(Address(network,2 if i%3!=2 else 3,hashlib.sha256(f'owned-recipient:{i//2}'.encode()).digest()),Amount(12345+i))for i in range(output_count))
    raw=bytes.fromhex(ordered_unsigned(network,inputs,outputs,locktime=178));tx=decode_transaction(raw)
    if witnessed:raw=serialize_transaction(tx,witnesses=tuple((bytes([i%256])*3309,bytes([(i+1)%256])*1952)for i in range(count)));tx=decode_transaction(raw)
    cases.append(dict(id=f'inputs{count}-outputs{output_count}-witness{int(witnessed)}',raw=raw.hex(),txid=tx.txid.value,wtxid=tx.wtxid.value,version=str(tx.version),locktime=str(tx.locktime),inputs=[dict(txid=i.outpoint.txid,index=str(i.outpoint.index),sequence=str(i.sequence),witness=[x.hex()for x in i.witness])for i in tx.inputs],outputs=[dict(index=str(o.index),units=str(o.amount.units),script=o.script.hex())for o in tx.outputs],serialized=str(tx.metrics.serialized),stripped=str(tx.metrics.stripped),weight=str(tx.metrics.weight),effective=str(tx.metrics.effective)))
 # Full previous evidence and proprietary/unknown fields remain portable without
 # claiming these deliberately synthetic authorization bytes verify cryptographically.
 previous_raw=struct.pack('<I',2)+b'\x01'+bytes(32)+struct.pack('<I',2**32-1)+vector(b'\x01')+struct.pack('<I',2**32-1)+b'\x01'+struct.pack('<Q',50000)+vector(b'\x52\x20'+bytes(32))+bytes(4)
 previous=decode_transaction(previous_raw);point=OutPoint(previous.txid.value,0);recipient=TransactionOutput(Address(network,2,bytes(32)),Amount(49900));unsigned=bytes.fromhex(ordered_unsigned(network,(TransactionInput(point),),(recipient,)));witness_utxo=struct.pack('<Q',50000)+vector(previous.outputs[0].script)
 psbts=[]
 for extension in (False,True):
  globals_=((b'\0',unsigned),(b'\xfb',bytes(4)))+(((b'\xfa\x01',b'unknown-preserved'),)if extension else())
  container=StandardPSBT(globals_,(((b'\0',previous_raw),(b'\x01',witness_utxo)),),((),));encoded=container.encode();parsed=StandardPSBT.parse(encoded);spent=parsed.previous_outputs()
  psbts.append(dict(id='full-previous-'+str(extension).lower(),encoded=encoded,unsigned=unsigned.hex(),canonical=parsed.encode(),previous_txid=previous.txid.value,units=str(spent[0].amount.units),script=spent[0].script.hex()))
 out=ROOT/'sdk/go/transactions/wire/testdata/interop.json';out.parent.mkdir(exist_ok=True,parents=True);out.write_text(json.dumps(dict(schema_version=1,wire=cases,psbt=psbts),indent=2)+'\n');print('PASS accepted Python producer:',len(cases),'wire containers/',len(psbts),'PSBT containers; SHA256',hashlib.sha256(out.read_bytes()).hexdigest())
if __name__=='__main__':main()
