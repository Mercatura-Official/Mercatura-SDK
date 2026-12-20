#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reuse accepted catalogue classifications; metadata is not execution authority."""
import json,sys,hashlib,subprocess
from pathlib import Path
root=Path(__file__).resolve().parents[1];sys.path.insert(0,str(root/'sdk/python/src'))
from mercatura.rpc.client import METHODS
assert len(METHODS)==160
text='// SPDX-License-Identifier: MIT\n// Code generated from the accepted SDK9/Python RPC classification; DO NOT EDIT.\npackage rpc\n\nvar catalogue = map[string]Method{\n'
for name,m in sorted(METHODS.items()):text+='\t'+json.dumps(name)+': {Name: '+json.dumps(name)+', Category: '+json.dumps(m.category)+', WalletScope: '+json.dumps(m.wallet_scope)+', ExecutionClass: '+json.dumps(m.execution_class.value)+', Source: '+json.dumps(m.source)+', SourceLine: '+str(m.source_line)+', TypedResult: '+str(m.typed_result).lower()+'},\n'
text+='}\n';text=subprocess.check_output([str(root/'.qualification/sdk10/toolchains/go1.27.5/go/bin/gofmt')],input=text,text=True)
p=root/'sdk/go/rpc/catalogue.go'
if '--check'in sys.argv:assert p.read_text()==text
else:p.write_text(text)
