#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate current API/listing facts from qualified SDK and frozen references."""
import argparse
import inspect
import json
from pathlib import Path
import mercatura.exchange as exchange
from mercatura.errors import REGISTRY

ROOT=Path(__file__).resolve().parents[1]
BASE=ROOT/'docs/implementation/sdk4'


def signature(value):
    try:return str(inspect.signature(value))
    except (ValueError,TypeError):return None


def inventories():
    exports={}
    for name in sorted(exchange.__all__):
        value=getattr(exchange,name)
        methods={method:signature(item) for method,item in inspect.getmembers(value)
            if inspect.isclass(value) and not method.startswith('_') and callable(item)}
        exports[name]=dict(module=value.__module__,signature=signature(value),methods=methods)
    api=dict(schema_version=1,module='mercatura.exchange',exports=exports,
        errors={str(code):dict(name=name,category=category) for code,(name,category) in sorted(REGISTRY.items())},
        note='Current SDK4 interfaces; null signature denotes an inherited/builtin interface without inspectable signature. No financial retry or authorization is implied.')
    protocol=json.loads((ROOT/'specifications/PROTOCOL_CONSTANTS.json').read_text())
    core=json.loads((ROOT/'specifications/CORE_COMPATIBILITY_BASELINE.json').read_text())
    listing=dict(schema_version=1,project=protocol['currency']['name'],ticker=protocol['currency']['ticker'],
        decimal_places=protocol['currency']['decimal_places'],base_units_per_coin=protocol['currency']['base_units_per_coin'],
        target_block_seconds=protocol['consensus']['target_block_seconds'],
        ordinary_exchange_confirmations=24,nominal_confirmation_seconds=24*protocol['consensus']['target_block_seconds'],
        irreversible_finality=False,coinbase_consensus_next_candidate_confirmations=100,coinbase_normal_wallet_confirmations=101,
        sdk_version='1.0.0-dev',stable_target='1.0.0',python_minimum='3.10',mandatory_runtime_dependencies=[],
        core=protocol['core_reference'],binaries={k:v['sha256'] for k,v in sorted(core['binaries'].items())},
        native_addresses=protocol['address_encoding'],signature_algorithm=protocol['cryptography']['signature_algorithm'],
        ownership='Native post-quantum Standard PQ v2 and MercaWeave v3; no inherited Bitcoin ECDSA/Schnorr ownership authorization',
        networks={name:{k:record[k] for k in ('rpc_chain','genesis_hash','bech32_hrp','p2p_port','rpc_port','mercahash_v2_height','mercaweave_height','witness_resource_height')}
            for name,record in protocol['networks'].items()},
        explorer=dict(url='https://explorer.mercaturacore.com/?network=mainnet',verification_date='2026-12-17',
            evidence='SDK4_EXPLORER_VERIFICATION.json',optional=True,settlement_authority=False,availability_sla_qualified=False),
        live_sdk4_qualification='Owned isolated synthetic regtest; explicit MercaWeave activation override0; not a mainnet financial/deployment qualification',
        restrictions=['SDK4-STORAGE-001 closure evidence and deployment limits: SDK4_STORAGE_CLOSURE.json; Core history RPC costs remain deferred under SDK4-HISTORY-001',
            'SDK3-BUILD-001 restricted local build only; exact artifact inventory/provenance; sdist/public distribution unqualified',
            'No stable production release, automatic financial mutation retry, native independent cryptography or mandatory hosted service'])
    return {'SDK4_PUBLIC_API.json':api,'SDK4_LISTING_FACTS.json':listing}


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--check',action='store_true');args=parser.parse_args()
    for name,value in inventories().items():
        path=BASE/name
        if args.check:
            if json.loads(path.read_text())!=value:raise RuntimeError('current documentation inventory differs: '+name)
        else:path.write_text(json.dumps(value,indent=2)+'\n')
    print('PASS: current public API and pinned network/currency/listing facts')


if __name__=='__main__':main()
