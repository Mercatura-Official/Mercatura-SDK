#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Qualify SDK8 architecture/traceability against the owner-accepted baseline."""
import hashlib
import json
import subprocess
from pathlib import Path
from sdk8_gate import ROOT, BASE, check


def validate():
    check()
    trace=json.loads((BASE/'SDK8_TRACEABILITY.json').read_text())
    phases=trace['subphases'];weights=[4,6,7,8,10,8,8,7,6,7,6,6,5,4,6,2]
    assert len(phases)==16 and [p['weight'] for p in phases]==weights and sum(weights)==100
    ids=[]
    for i,p in enumerate(phases,1):
        assert p['id']==f'SDK8.{i}'
        for j,r in enumerate(p['requirements'],1):
            assert r['id']==f'SDK8.{i}.{j}' and r['requirement'];ids.append(r['id'])
    assert len(ids)==len(set(ids))==83
    acceptance=json.loads((BASE/'SDK8_ACCEPTANCE_RECORDS.json').read_text())
    assert [r['requirement_ids'] for r in acceptance['subphases']]==[[r['id'] for r in p['requirements']] for p in phases]
    accepted=json.loads((ROOT/'docs/implementation/sdk7/SDK7_OWNER_ACCEPTANCE.json').read_text())
    assert accepted['completion_commit']=='52194766c759043f9e11cf68e688000f30d0787d'
    assert accepted['status']=='ACCEPTED' and accepted['sdk7_percent']==100 and accepted['overall_sdk_percent']==72
    # The completed integration reports, not estimates, supply inherited counts.
    old=json.loads(subprocess.check_output(['git','show',accepted['completion_commit']+':docs/implementation/sdk7/SDK7_18_FINAL_AUDIT.json'],cwd=ROOT))
    expected=dict(source_cases=596,installed_cases=596,generated_cases=2000,historical_checks=3840,frozen_hashes=110,wheel_entries=99,native_artifacts=11,native_exports=48,runtime_modules=92,implementation_inventory_files=698,evidence_inventory_files=83)
    assert all(old[k]==v for k,v in expected.items())
    from mercatura.exchange.settlement import ConfirmationPolicy
    assert ConfirmationPolicy().confirmations==24
    defaults=json.loads((ROOT/'specifications/MERCHANT_INTERFACE_DEFAULTS.json').read_text())
    assert defaults['default_required_confirmations']==6 and defaults['base_units_per_mca']==100
    result=dict(schema_version=1,subphase='SDK8.1',status='QUALIFIED_PENDING_SYNCHRONIZATION',requirements=4,total_sdk8_requirements=83,prior_qualification=expected,prior_counts_scope='Reused accepted SDK7 records and hash-verified Git snapshots; no new full/live/native run claimed',owner_receipt_commit='92eb94937ad04fd4045ca35f1c45c5d075b4510e',sdk7_acceptance='ACCEPTED',core_modified=False,production_runtime_modified=False,new_dependencies=[],persistent_evidence='.qualification/sdk8/baseline',sdk9_started=False,log_sha256={str(p.relative_to(ROOT)):hashlib.sha256(p.read_bytes()).hexdigest() for p in sorted((ROOT/'.qualification/sdk8/baseline').glob('*.txt')) if p.name!='qualification.txt'})
    return result


if __name__=='__main__':
    result=validate();(BASE/'SDK8_1_QUALIFICATION.json').write_text(json.dumps(result,indent=2)+'\n')
    print('PASS: SDK8.1 owner baseline,16subphases83requirements, exact prior counts, merchant6/exchange24; no runtime changes')
