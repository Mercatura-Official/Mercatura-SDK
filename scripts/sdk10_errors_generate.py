#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate Go registry from the frozen numerical identities, never messages."""
import json,hashlib,sys
from pathlib import Path
root=Path(__file__).resolve().parents[1];source=root/'specifications/SDK_ERROR_CODES.json';data=json.loads(source.read_text());entries=[]
for category,record in data['categories'].items():
 for number,name in record['errors'].items():entries.append((int(number),name,category))
assert len(entries)==len({n for n,_,_ in entries})==124
entries.sort()
text='// SPDX-License-Identifier: MIT\n// Code generated from specifications/SDK_ERROR_CODES.json; DO NOT EDIT.\npackage errors\n\n// Stable registry identifiers. Codes also act as errors.Is targets.\nconst (\n'+''.join(f'\t{name} Code = {number}\n'for number,name,_ in entries)+')\n\nvar registry = map[Code]Entry{\n'+''.join(f'\t{number}: {{Code: {number}, Name: "{name}", Category: "{category}"}},\n'for number,name,category in entries)+'}\n\nconst RegistrySHA256 = "'+hashlib.sha256(source.read_bytes()).hexdigest()+'"\n'
p=root/'sdk/go/errors/registry.go'
# gofmt aligns generated columns. Compare normalized gofmt through the pinned tool.
import subprocess
text=subprocess.check_output([str(root/'.qualification/sdk10/toolchains/go1.27.5/go/bin/gofmt')],input=text,text=True)
if '--check'in sys.argv:assert p.read_text()==text
else:p.write_text(text)
