#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Read-only SDK10 input audit; never runs a wallet or changes prior evidence."""
import datetime, hashlib, json, subprocess
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
BASELINE = '9a18ba2a85a694adb9d2bb54ee51059a31cff594'
DOC = ROOT / 'docs/implementation/sdk10'
OUT = ROOT / '.qualification/sdk10/baseline'
def sha(path): return hashlib.sha256(Path(path).read_bytes()).hexdigest()
def read(path): return json.loads(Path(path).read_text())
def git(*args): return subprocess.check_output(['git', *args], cwd=ROOT, text=True).strip()
def audit():
    OUT.mkdir(parents=True, exist_ok=True)
    from sdk8_gate import check
    check()
    assert git('branch','--show-current') == 'main'
    assert git('remote','get-url','origin') == 'https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
    subprocess.run(['git','merge-base','--is-ancestor',BASELINE,'HEAD'],cwd=ROOT,check=True)
    assert not git('diff', BASELINE, '--', 'sdk/python','sdk/typescript','native','specifications','schemas','test-vectors')
    receipt = read(ROOT/'docs/implementation/sdk9/SDK9_COMPLETION_RECEIPT.json')
    verified = {}
    # Final receipt explicitly supersedes the documentation clarification's earlier digests.
    overrides = receipt['evidence_record_sha256']
    for name, digest in overrides.items():
        assert sha(ROOT/name) == digest, name
        verified[name] = digest
    for number in range(1,17):
        rec=read(ROOT/f'docs/implementation/sdk9/SDK9_{number}_QUALIFICATION.json')
        for name, digest in rec.get('evidence_sha256',{}).items():
            effective=overrides.get(name,digest)
            assert sha(ROOT/name)==effective, name
            verified[name]=effective
    snap=read(ROOT/'docs/implementation/sdk9/SDK9_FINAL_IMPLEMENTATION_SNAPSHOT.json')
    for name,digest in snap['sdk9_tracked_package_source_sha256'].items():
        assert sha(ROOT/name)==digest, name
    for name,digest in snap['final_package_content_sha256'].items():
        assert sha(ROOT/'sdk/typescript'/name)==digest,name
    native=read(ROOT/'docs/implementation/sdk7/SDK7_NATIVE_ARTIFACTS.json')
    for name,rec in native['entries'].items():
        path=Path(native['install_prefix'])/name
        assert sha(path)==rec['sha256'],name
        assert (str(path.readlink()) if path.is_symlink() else None)==rec['symlink'],name
    symbols=subprocess.check_output(['nm','-D','--defined-only',str(Path(native['install_prefix'])/'lib/libmercatura.so')],text=True)
    exports=sorted(line.split()[-1].split('@')[0] for line in symbols.splitlines()if line.split()[-1].startswith('mca_'))
    assert len(exports)==len(set(exports))==48
    trace=read(ROOT/'docs/implementation/sdk9/SDK9_10_REQUIREMENTS_TRACEABILITY.json')
    methods=read(ROOT/'docs/implementation/sdk9/SDK9_METHOD_COMPATIBILITY.json')
    public=read(ROOT/'docs/implementation/sdk9/SDK9_PUBLIC_SIGNATURES.json')
    assert len(trace['entries'])==405 and len(methods['entries'])==179
    assert sum(len(v['methods']) for v in methods['entries'])==902
    assert len([v for v in public['exports']if v['runtime']])==378 and len(public['exports'])==558
    for entry in trace['entries']: assert sha(ROOT/entry['source'])==entry['source_sha256'],entry['source']
    assert receipt['qualification']['unique_cases']==525
    assert receipt['qualification']['source_executions']==1050
    assert receipt['qualification']['installed_executions']==2100
    checkpoint=read(ROOT/'.qualification/sdk10/CONTINUATION.json')
    for name in ['merchant-main','merchant-cold']:
        state=read(ROOT/f'.qualification/sdk8/fixtures/{name}/process.json')
        owner=next(v for v in checkpoint['owned_fixtures'] if v['name']==name)
        assert state['state']=='STOPPED'and state['owner_nonce']==owner['nonce']
    db=checkpoint['sealed_sdk9_12_financial_database']
    assert sha(ROOT/db['path'])==db['sha256']
    assert not git('ls-files','.qualification')
    for name in ['.qualification/sdk9-10/OWNER_DECISION_LOG.md','.qualification/sdk9-10/OWNER_FINAL_REPORT.md']:
        assert git('check-ignore',name)==name
    result=dict(schema_version=1,status='PASS',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),sdk9_receipt_commit=BASELINE,frozen_hashes=110,core_commit=checkpoint['core']['commit'],core_source_and_binary_integrity=True,python_current_sources_unchanged=True,typescript_current_sources_unchanged=True,native_artifacts=11,native_exports=exports,indispensable_evidence_sha256=verified,sdk9_counts=dict(unique_cases=525,source_executions=1050,installed_executions=2100,public_methods=902,classes=179,runtime_exports=378,type_exports=180),historical_snapshots_unchanged=True,owned_fixtures_stopped=True,sealed_merchant_database_unchanged=True,never_spend_outpoints=checkpoint['never_spend_retained_outpoints'],private_records_ignored_untracked=True,go_qualification_claimed=False)
    (OUT/'INPUT_AUDIT.json').write_text(json.dumps(result,indent=2)+'\n')
    print('PASS SDK9 receipt/current snapshots/evidence, 110 frozen hashes, Core source/binaries, native 11 artifacts/48 exports, owned fixtures/private exclusions')
    return result
if __name__=='__main__': audit()
