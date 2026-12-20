#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Build and record the explicit owned merchant fixture; no node or funds used."""
import datetime,hashlib,json,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
OUT=ROOT/'.qualification/sdk10/merchant/live'
def main():
 OUT.mkdir(parents=True,mode=0o700,exist_ok=True);binary=OUT/'go-merchant.test'
 logs=list(OUT.glob('build-recorded-*.log'));log=OUT/f'build-recorded-{len(logs)+1:03d}.log'
 with log.open('w')as stream:
  subprocess.run([str(ROOT/'scripts/sdk10_go.sh'),'test','-C',str(ROOT/'sdk/go'),'./merchant','-c','-o',str(binary)],check=True,stdout=stream,stderr=subprocess.STDOUT)
 record=dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),compiler='go1.27.5 linux/amd64',binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest(),sources={str(p.relative_to(ROOT)):hashlib.sha256(p.read_bytes()).hexdigest()for p in sorted((ROOT/'sdk/go').rglob('*.go'))})
 path=OUT/'BUILD_SOURCE_INPUTS.json'
 if path.exists():
  history=OUT/'BUILD_HISTORY.json';rows=json.loads(history.read_text())if history.exists()else[];rows.append(json.loads(path.read_text()));history.write_text(json.dumps(rows,indent=2,sort_keys=True)+'\n')
 path.write_text(json.dumps(record,indent=2,sort_keys=True)+'\n')
 print('PASS pinned owned Go merchant build/source inventory')
if __name__=='__main__':main()
