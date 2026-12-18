# SPDX-License-Identifier: MIT
"""Exact reviewed production C ABI, excluding test/private/C++ symbols."""
import json
import ctypes
from pathlib import Path
import subprocess
import sys
root=Path(__file__).resolve().parents[2]
contract_path=Path(sys.argv[2]) if len(sys.argv)>2 else root/'docs/implementation/sdk5/SDK5_CURRENT_ABI.json'
contract=json.loads(contract_path.read_text())
library=ctypes.CDLL(sys.argv[1]);library.mca_get_capabilities.restype=ctypes.c_uint64
capabilities=library.mca_get_capabilities()
expected={row['name'] for row in contract['functions'] if not row.get('requires_capability') or capabilities & row['requires_capability'] == row['requires_capability']}
result=subprocess.check_output(['nm','-D','--defined-only',sys.argv[1]],text=True)
actual={line.split()[-1].split('@')[0] for line in result.splitlines() if line.split()[1] in ('T','W','B','D','R')}
assert actual==expected,'Public symbol inventory mismatch'
assert not any('test' in name or 'deterministic_sign' in name for name in actual)
print('PASS:',len(actual),'reviewed C exports; no test/C++ exports')
