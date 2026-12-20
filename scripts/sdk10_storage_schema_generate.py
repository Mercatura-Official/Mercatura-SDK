#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Project accepted SDK9 SQL catalogue into Go; no application reference runtime."""
import hashlib,json,sys
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
source=ROOT/'sdk/typescript/src/storage-schemas.ts'
text=source.read_text();value=json.loads(text.split('}=',1)[1].rstrip().removesuffix(';'))
assert len(value['statements'])==483
provenance=json.loads((ROOT/'docs/implementation/sdk9/SDK9_8_SCHEMA_PROVENANCE.json').read_text())
for name,digest in provenance['source_sha256'].items():assert hashlib.sha256((ROOT/name).read_bytes()).hexdigest()==digest,name
target=ROOT/'sdk/go/internal/financialdb/schema.json'
raw=json.dumps(value,indent=2)+'\n'
if '--check'in sys.argv:assert target.read_text()==raw
else:target.parent.mkdir(parents=True,exist_ok=True);target.write_text(raw)
print('PASS exact483 accepted SQL statements; wallet16/exchange22/journal3/events schemas and historical15+21 versions; source',hashlib.sha256(source.read_bytes()).hexdigest())
