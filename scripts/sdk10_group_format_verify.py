#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only verification of Go's public synthetic portable group outputs.

Accepted reference sources are unchanged. These fixtures use the inherited
public byte119 seed, no live funds/network and no Go application dependency.
"""
import hashlib,json,sys
from dataclasses import replace
from pathlib import Path

ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'sdk/python/src'))
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.group_records import GroupRecords,MonitoringCertificate
from mercatura.transactions.group_psbt import GroupPSBT
from mercatura.amounts import Amount,FeeRate,FeeLimits

directory=Path(sys.argv[1]).resolve()
native=NativeLibrary(ROOT/'build/sdk7-native-install/lib/libmercatura.so')
profile=replace(network_parameters('regtest'),mercaweave_height=0)
results=[]
for file in sorted(directory.glob('GO-*-PUBLIC.json')):
    data=json.loads(file.read_text())
    assert data['financial_authorization'] is False
    assert data['synthetic_public_seed_fixture_byte']==119
    records=GroupRecords.parse(bytes.fromhex(data['group_records']),profile)
    certificate=MonitoringCertificate.parse(bytes.fromhex(data['monitoring_certificate']))
    certificate.verify(records,native,trusted_commitment=bytes.fromhex(data['trusted_monitoring_commitment']))
    with native.master_seed(bytes([119])*32) as master:
        records.verify_private(master)
    assert len(records.entries)==128
    container=GroupPSBT.parse(data['signed_psbt'])
    raw=container.finalize(native,profile,limits=FeeLimits(Amount(2000),FeeRate(1,1)),candidate_height=201)
    assert raw.hex()==data['raw']
    assert container.unsigned.txid.value==data['txid']
    inspection=container.inspect(native,profile,candidate_height=201)
    assert all(inspection.complete) and len(inspection.prepared.groups)==2
    assert container.encode()==data['signed_psbt']
    results.append(dict(file=file.name,sha256=hashlib.sha256(file.read_bytes()).hexdigest(),records=128,group_signatures=2,standard_signatures=1,monitoring_signature=True,exact_original_bytes=True,status='PASS'))
assert len(results)==4
print(json.dumps(dict(status='PASS',source='accepted unchanged Python',results=results),sort_keys=True))
