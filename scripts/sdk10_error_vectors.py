#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only accepted Python error wire-vector producer."""
import json
from pathlib import Path
from mercatura.errors import REGISTRY,MercaturaError,CoreRPCError,ExecutionState
root=Path(__file__).resolve().parents[1]
vectors=[dict(code=code,options={},record=MercaturaError(code,'secret-untrusted').to_dict())for code in REGISTRY]
for code in [-2147483648,-28,-18,-5,0,2147483647]:
 for sensitive in [False,True]:vectors.append(dict(code=3010,options=dict(core_rpc_code=code,financially_sensitive=sensitive,execution_state='RPC_ERROR'),record=CoreRPCError(code,'secret-untrusted',financially_sensitive=sensitive).to_dict()))
for state in ExecutionState:
 vectors.append(dict(code=1005,options=dict(execution_state=state.value),record=MercaturaError(1005,execution_state=state).to_dict()))
(root/'sdk/go/errors/testdata/interop.json').write_text(json.dumps(vectors,indent=2)+'\n')
print(f'PASS accepted Python producer {len(vectors)} sanitized error records')
