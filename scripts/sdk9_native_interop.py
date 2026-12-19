# SPDX-License-Identifier: MIT
"""Maintainer-only Python oracle, never an application or native-build dependency."""
import json,sys,os,hashlib
from pathlib import Path
from mercatura.crypto import NativeLibrary
root=Path(__file__).resolve().parents[1];out=root/'.qualification/sdk9/native';out.mkdir(mode=0o700,parents=True,exist_ok=True)
n=NativeLibrary(str(root/'build/sdk7-native-install/lib/libmercatura.so'));file=out/'interop-python.json'
if sys.argv[1]=='prepare':
    # Persist reusable disposable custody only in the ignored project directory.
    if file.exists():raise SystemExit('Existing interoperability oracle preserved; use verify instead')
    v=dict(schema_version=1,seed=os.urandom(32).hex(),genesis=bytes(range(32)).hex(),message=b'disposable SDK9 cross-language verification'.hex(),contexts=[],portable=[])
    with n.master_seed(bytes.fromhex(v['seed'])) as s:
        for kind,purpose,index,domain in [('seed',0,0,4),('standard',1,17,4),('mercaweave',2,23,9)]:
            sk,pk=s.keypair() if kind=='seed' else s.derive_standard(bytes.fromhex(v['genesis']),3,purpose,index) if kind=='standard' else s.derive_mercaweave(bytes.fromhex(v['genesis']),3,purpose,index)
            with sk,pk:v['contexts'].append(dict(kind=kind,account=3,purpose=purpose,index=index,context=n.domain(domain).hex(),public=pk.export().hex(),signature=sk.sign(bytes.fromhex(v['message']),context=n.domain(domain)).hex()))
        for fmt,meta in [(1,(3,17,29)),(2,())]:v['portable'].append(dict(format=fmt,metadata=meta,record=s.export_portable(bytes.fromhex(v['genesis']),format=fmt,metadata=meta,consent=True).hex()))
        v['group_records_mac']=s.group_records_mac(bytes.fromhex(v['genesis']),b'\x01\0\0\0\x01\0\0\0'+bytes.fromhex(v['genesis'])+b'\0').hex()
    file.write_text(json.dumps(v)+'\n');file.chmod(0o600);print('PASS: persisted private synthetic interoperability oracle; 3contexts/2portableformats')
else:
    v=json.loads(file.read_text());results=[]
    for file in sorted((out/'interop-node').glob('*.json')):
        w=json.loads(file.read_text());assert len(w['contexts'])==3
        for expected,actual in zip(v['contexts'],w['contexts'],strict=True):
            assert expected['kind']==actual['kind'] and expected['public']==actual['public']
            with n.public_key(bytes.fromhex(actual['public'])) as pk:assert pk.verify(bytes.fromhex(v['message']),bytes.fromhex(actual['signature']),context=bytes.fromhex(expected['context']))
        assert w['group_records_mac']==v['group_records_mac'];results.append(dict(file=str(file.relative_to(root)),sha256=hashlib.sha256(file.read_bytes()).hexdigest(),verified_signatures=3))
    assert results
    (out/'INTEROP_RESULT.json').write_text(json.dumps(dict(status='PASS',runs=results,python_is_qualification_oracle_only=True),indent=2)+'\n');print(f'PASS: Python independently cross-verified {len(results)*3} Node signatures across {len(results)} runs')
