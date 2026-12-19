#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Independently verify generated public TypeScript grouped protocol cases using accepted Python behavior."""
import datetime,hashlib,json,pathlib,sys
from dataclasses import replace
ROOT=pathlib.Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.models import TransactionOutput,SpentOutput
from mercatura.transactions.mercaweave import GroupMember,construct_grouped,group_manifest
from mercatura.transactions.group_authorization import grouped_digests
from mercatura.addresses import ScriptPubKey
from mercatura.amounts import Amount
OUT=ROOT/'.qualification/sdk9/groups/format-interop';file=OUT/'PROPERTY_VECTORS.json';data=json.loads(file.read_text());assert len(data['vectors'])==data['cases']==256;native=NativeLibrary(ROOT/'build/sdk7-native-install/lib/libmercatura.so');network=replace(network_parameters('regtest'),mercaweave_height=0);authorizations=0
for v in data['vectors']:
 tx=decode_transaction(bytes.fromhex(v['unsigned']));spent=tuple(SpentOutput(tx.inputs[i].outpoint,Amount(int(o['units'])),bytes.fromhex(o['script'])) for i,o in enumerate(v['spent']));members=tuple(GroupMember(m['input_index'],bytes.fromhex(m['public_key']),bytes.fromhex(m['nonce'])) for m in v['members']);recipients=tuple(TransactionOutput(ScriptPubKey(o.script).address(network),o.amount) for o in tx.outputs);prepared=construct_grouped(native,network,tx.inputs,recipients,spent_outputs=spent,members=members,candidate_height=201,locktime=tx.locktime);digests=grouped_digests(native,prepared);assert prepared.transaction.raw==v['unsigned'];assert group_manifest(prepared.groups).hex()==v['manifest'];assert digests.transaction.hex()==v['transaction_digest'];assert digests.manifest.hex()==v['manifest_digest'];assert [h.hex() for h in digests.authorization]==v['authorization'];assert str(prepared.estimated_signed_metrics.serialized)==v['serialized'];assert str(prepared.estimated_signed_metrics.stripped)==v['stripped'];assert str(prepared.verification_cost)==v['verification_cost'];authorizations+=len(digests.authorization)
output=OUT/'PROPERTY-PYTHON-RESULT.json';assert not output.exists();output.write_text(json.dumps(dict(status='PASS',completed_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),cases=256,authorization_digests=authorizations,vector_sha256=hashlib.sha256(file.read_bytes()).hexdigest(),financial_authorization=False),indent=2)+'\n');output.chmod(0o600);print('PASS: Python independently reproduced all256 Node grouped/mixed cases and',authorizations,'authorization digests')
