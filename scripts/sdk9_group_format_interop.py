#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only bidirectional portable group/monitoring/mixed PSBT interoperability oracle."""
import datetime,hashlib,json,pathlib,sys
from dataclasses import replace
ROOT=pathlib.Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.group_records import GroupRecords,MonitoringCertificate,MONITORING_CONTEXT
from mercatura.transactions.group_psbt import GroupPSBT,GROUP_SIGNATURE
from mercatura.transactions.psbt import SIGNATURE
from mercatura.transactions.group_authorization import grouped_digests,GROUP_CONTEXT
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
from mercatura.amounts import FeeLimits,Amount,FeeRate
OUT=ROOT/'.qualification/sdk9/groups/format-interop';native=NativeLibrary(ROOT/'build/sdk7-native-install/lib/libmercatura.so');network=replace(network_parameters('regtest'),mercaweave_height=0);results=[]
for file in sorted(OUT.glob('NODE-*-PUBLIC.json')):
 d=json.loads(file.read_text());records=GroupRecords.parse(bytes.fromhex(d['group_records']),network);certificate=MonitoringCertificate.parse(bytes.fromhex(d['monitoring_certificate']));certificate.verify(records,native,trusted_commitment=bytes.fromhex(d['trusted_monitoring_commitment']));assert records.encode().hex()==d['group_records'];assert len(records.entries)==128
 with native.master_seed(bytes([119])*32) as master:
  records.verify_private(master)
  source=GroupPSBT.parse(d['unsigned_psbt']);signed=GroupPSBT.parse(d['signed_psbt']);limits=FeeLimits(Amount(2000),FeeRate(1,1));assert signed.finalize(native,network,limits=limits,candidate_height=201).hex()==d['raw'];prepared=source.prepared(native,network,candidate_height=201);digests=grouped_digests(native,prepared);maps=[dict(entries) for entries in source.input_maps]
  for group,digest in zip(prepared.groups,digests.authorization):
   group_index=0 if group.anchor==0 else 1;secret,public=master.derive_mercaweave(network.genesis_bytes,0,0,group_index)
   with secret,public:
    assert public.export()==group.public_key;maps[group.anchor][GROUP_SIGNATURE]=secret.sign(digest,context=GROUP_CONTEXT)
  secret,public=master.derive_standard(network.genesis_bytes,0,0,0)
  with secret,public:
   assert public.export()==certificate.public_key;maps[3][SIGNATURE]=secret.sign(standard_auth_digest(native,network,prepared.transaction,prepared.spent_outputs,3),context=STANDARD_CONTEXT);reverse_certificate=MonitoringCertificate(public.export(),secret.sign(records.serialized,context=MONITORING_CONTEXT))
  reverse=GroupPSBT(source.global_map,tuple(tuple(sorted(values.items())) for values in maps),source.output_maps);raw=reverse.finalize(native,network,limits=limits,candidate_height=201);output=OUT/('PYTHON-'+d['format']+'-PUBLIC.json');assert not output.exists();value=dict(schema_version=1,format=d['format'],group_records=d['group_records'],monitoring_certificate=reverse_certificate.encode().hex(),trusted_monitoring_commitment=d['trusted_monitoring_commitment'],signed_psbt=reverse.encode(),raw=raw.hex(),txid=reverse.unsigned.txid.value,financial_authorization=False);output.write_text(json.dumps(value,indent=2)+'\n');output.chmod(0o600)
 results.append(dict(status='PASS',node_vector=str(file.relative_to(ROOT)),node_sha256=hashlib.sha256(file.read_bytes()).hexdigest(),python_vector=str(output.relative_to(ROOT)),python_sha256=hashlib.sha256(output.read_bytes()).hexdigest(),records_verified=128,group_signatures_verified=2,standard_signatures_verified=1,monitoring_signature_verified=True,exact_psbt_finalization=True))
assert len(results)==2
receipt=OUT/'PYTHON_RESULT.json';assert not receipt.exists();receipt.write_text(json.dumps(dict(status='PASS',completed_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),results=results),indent=2)+'\n');receipt.chmod(0o600);print('PASS: Python verified both Node portable group records, monitoring certificates and signed mixed PSBTs; reverse randomized signatures retained for Node verification')
