#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Core decoder parity only: no signatures claimed valid and no transaction broadcast."""
import argparse
import json
from pathlib import Path
import time
from sdk6_core_fixture import core_fixture
from mercatura.amounts import Amount
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput
from mercatura.transactions.independent import construct_standard
from mercatura.transactions.wire import decode_transaction,serialize_transaction
from mercatura.network import network_parameters


def qualify(preparation,output):
    fixture=json.loads(preparation.read_text());network=network_parameters('regtest');started=time.monotonic();cases=0
    a=Address(network,2,bytes(32));b=Address(network,3,bytes([1])*32)
    recipients=tuple(TransactionOutput(address,Amount(units)) for address,units in ((a,100),(a,100),(a,200),(b,300),(b,301)))
    with core_fixture(fixture['fixture_root']) as (root,rpc,cli):
        for position in range(6):
            built=construct_standard(network,(TransactionInput(OutPoint(fixture['first_coinbase_txid'],0)),),recipients,change=TransactionOutput(a,Amount(50)),change_position=position,locktime=5)
            for witnesses in (None,((bytes(3309),bytes(1952)),)):
                raw=serialize_transaction(built.transaction,witnesses=witnesses);local=decode_transaction(raw)
                core=rpc.call('decoderawtransaction',[raw.hex()])
                if (local.txid.value,local.wtxid.value,local.metrics.serialized,local.metrics.weight,local.metrics.effective)!=(core['txid'],core['hash'],core['size'],core['weight'],core['vsize']):raise RuntimeError('Core container identity/size mismatch')
                if [item.script.hex() for item in local.outputs]!=[item['scriptPubKey']['hex'] for item in core['vout']]:raise RuntimeError('Core ordered scripts mismatch')
                if [item.amount.units for item in local.outputs]!=[Amount.from_rpc(item['value']).units for item in core['vout']]:raise RuntimeError('Core ordered amounts mismatch')
                if [local.outputs[i].amount.units for i in built.recipient_indexes]!=[100,100,200,300,301]:raise RuntimeError('recipient mapping mismatch')
                cases+=1
        record=dict(status='PASS',core_decoder_cases=cases,repeated_identical_and_different_outputs=True,multiple_repeated_destinations=True,mixed_v2_v3_destinations=True,change_positions=6,witness_values='Synthetic zero-filled framing only, not valid signatures or mempool acceptance',blocks_mined=0,transactions_broadcast=0,core_wallets_created=0,seconds=round(time.monotonic()-started,3))
    record['owned_node_state']='STOPPED';output.write_text(json.dumps(record,indent=2)+'\n');print('PASS12 pinned Core decoder cases: ordered repeated outputs, mixed destinations, every change position, unsigned/synthetic witness framing')


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--preparation',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args();qualify(a.preparation,a.output)
