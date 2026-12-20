#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Accepted Python verifies public Go formats; no application runtime dependency."""
import hashlib,json,sys
from dataclasses import replace
from pathlib import Path
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.network import network_parameters
from mercatura.exchange.fees import allocate_network_fee
from mercatura.exchange.settlement import ConfirmationPolicy
from mercatura.exchange.treasury import OfflineCustodyManifest,TreasuryEnvelope
from mercatura.exchange.models import canonical
from mercatura.events.store import encode
from mercatura.transactions.psbt import StandardPSBT
from mercatura.transactions.wire import decode_transaction

def main():
 root=Path(sys.argv[1]).resolve();go=json.loads((root/'GO_PUBLIC.json').read_text());profile=replace(network_parameters('regtest'),mercaweave_height=0);checks=0
 policy=ConfirmationPolicy();assert policy.to_dict()==go['policy'];checks+=1
 for v in go['fee_vectors']:
  result=allocate_network_fee(Amount(v['fee']),v['members'],v['method']);assert{k:n.units for k,n in result.items()}==v['shares'];checks+=1
 for v in go['evaluations']:
  result=policy.evaluate(Amount(1000),v['observation'],coinbase=v['coinbase'],accounting_ready=True)
  for key,value in result.items():assert go['evaluations'][go['evaluations'].index(v)]['evaluation'][key]==value,(key,value)
  checks+=1
 m=json.loads((root/'manifest.json').read_text());manifest=OfflineCustodyManifest(m['custody_id'],Address.parse(m['owner_anchor'],profile),tuple(Address.parse(a,profile)for a in m['addresses']),m['backup_sha256'],m['recovery_test_id'],m['snapshot_tip'],m['snapshot_height']);assert manifest.digest==go['manifest_digest'];checks+=1
 original=json.loads((root/'imported-original.json').read_text());tx=decode_transaction(bytes.fromhex(original['raw']));assert tx.txid.value==go['original_txid']and tx.wtxid.value==go['original_wtxid'];assert tx.metrics.serialized==go['original_serialized_bytes']and tx.metrics.weight==go['original_weight'];checks+=2
 signed=json.loads((root/'signed-psbt.json').read_text());psbt=StandardPSBT.parse(signed['psbt']);assert psbt.encode()==signed['psbt']and psbt.unsigned.txid.value==go['unsigned_psbt_txid'];checks+=1
 envelope=TreasuryEnvelope.from_json(go['treasury_envelope_canonical']);assert envelope.to_dict()==signed and envelope.to_json()==go['treasury_envelope_canonical'];checks+=1
 event=json.loads(go['event_body']);assert encode(event)==go['event_body']and event['payload']['exact_units']==9007199254740993;checks+=1
 members=[dict(operation_id='reverse-a',units=471),dict(operation_id='reverse-b',units=829),dict(operation_id='reverse-c',units=1)];shares=allocate_network_fee(Amount(37),members,'proportional')
 reverse=TreasuryEnvelope(dict(exact_units=9007199254740993,note='MercaWeave café 🌐 <>&\n',financial_authorization=False)).to_json()
 value=dict(status='PASS',producer='Python',checks=checks,fee_vectors=len(go['fee_vectors']),settlement_vectors=len(go['evaluations']),policy=policy.to_dict(),manifest_digest=manifest.digest,original_txid=tx.txid.value,reverse_fee=dict(fee=37,members=members,shares={k:v.units for k,v in shares.items()}),reverse_envelope=reverse,event_body=encode(event),scope='Public protocol/accounting/portable PSBT parsing and original byte identity; actual signatures were independently accepted by owned pinned Core')
 (root/'PYTHON_PUBLIC.json').write_text(json.dumps(value,sort_keys=True,indent=2)+'\n');print('PASS Python',checks,'checks; public formats only')
if __name__=='__main__':main()
