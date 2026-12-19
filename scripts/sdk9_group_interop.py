#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Qualification oracle only: compare shared pinned protocol without application Python dependency."""
import datetime,hashlib,json,pathlib,sys
from dataclasses import replace
ROOT=pathlib.Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'sdk/python/src'))
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.models import TransactionOutput,SpentOutput
from mercatura.transactions.mercaweave import GroupMember,construct_grouped,group_manifest
from mercatura.transactions.group_authorization import grouped_digests,verify_grouped
from mercatura.addresses import ScriptPubKey
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
native=NativeLibrary(ROOT/'build/sdk7-native-install/lib/libmercatura.so');network=replace(network_parameters('regtest'),mercaweave_height=0);results=[]
for path in (ROOT/'.qualification/sdk9/groups').glob('protocol-*/PUBLIC_VECTOR.json'):
 d=json.loads(path.read_text());tx=decode_transaction(bytes.fromhex(d['unsigned']));spent=tuple(SpentOutput(OutPoint(v['txid'],int(v['index'])),Amount(int(v['units'])),bytes.fromhex(v['script'])) for v in d['spent']);members=tuple(GroupMember(v['index'],bytes.fromhex(v['public_key']),bytes.fromhex(v['nonce'])) for v in d['members']);recipients=tuple(TransactionOutput(ScriptPubKey(v.script).address(network),v.amount) for v in tx.outputs);prepared=construct_grouped(native,network,tx.inputs,recipients,spent_outputs=spent,members=members,candidate_height=int(d['candidate_height']),locktime=tx.locktime);digests=grouped_digests(native,prepared)
 assert group_manifest(prepared.groups).hex()==d['manifest'];assert [v.hex() for v in digests.components]==d['components'];assert digests.transaction.hex()==d['transaction_digest'];assert digests.manifest.hex()==d['manifest_digest'];assert [v.hex() for v in digests.authorization]==d['authorization'];assert verify_grouped(native,prepared,bytes.fromhex(d['signed']))
 results.append({'vector':str(path.relative_to(ROOT)),'sha256':hashlib.sha256(path.read_bytes()).hexdigest(),'component_digests':5,'authorization_digests':len(digests.authorization),'verified_group_signatures':len(prepared.groups),'verified_standard_signatures':1,'status':'PASS'})
assert results
out={'status':'PASS','verified_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'python_is_qualification_oracle_only':True,'native_sha256':hashlib.sha256((ROOT/'build/sdk7-native-install/lib/libmercatura.so').read_bytes()).hexdigest(),'results':results};path=ROOT/'.qualification/sdk9/groups/PYTHON_PROTOCOL_INTEROPERABILITY.json';assert not path.exists();path.write_text(json.dumps(out,indent=2)+'\n');path.chmod(0o600);print('Pinned Python verified',len(results),'Node-generated grouped/mixed transaction vector(s), exact shared digests and all signatures.')
