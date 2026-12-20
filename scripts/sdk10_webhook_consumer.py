#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Isolated copied-module consumer. Reference-language tools never enter runtime."""
import datetime,hashlib,json,os,shutil,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk10/events/consumer-attempt2';MODULE='git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go'
MAIN=(ROOT/'sdk/go/examples/notifications/main.go').read_text()
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def main():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=False);shutil.copytree(ROOT/'sdk/go',OUT/'sdk');(OUT/'main.go').write_text(MAIN);(OUT/'go.mod').write_text('module owned.mercatura/notification-consumer\n\ngo 1.25.0\n\nrequire '+MODULE+' v0.0.0\n\nreplace '+MODULE+' => ./sdk\n')
 inputs={str(p.relative_to(ROOT)):sha(p)for p in sorted((ROOT/'sdk/go').rglob('*'))if p.is_file()};(OUT/'INPUT_MANIFEST.json').write_text(json.dumps(inputs,indent=2,sort_keys=True)+'\n')
 for cgo in ('1','0'):
  env={**os.environ,'CGO_ENABLED':cgo,'GOPROXY':'off','GOSUMDB':'off','GOWORK':'off'};binary=OUT/('consumer-cgo'+cgo)
  with (OUT/('build-cgo'+cgo+'.log')).open('w')as stream:subprocess.run([str(ROOT/'scripts/sdk10_go.sh'),'build','-C',str(OUT),'-o',str(binary),'.'],env=env,check=True,stdout=stream,stderr=subprocess.STDOUT)
  args=[str(binary)]+(['storage',str(OUT)]if cgo=='1'else[])
  with (OUT/('execution-cgo'+cgo+'.log')).open('w')as stream:subprocess.run(args,env={**env,'PATH':'/nonexistent'},check=True,stdout=stream,stderr=subprocess.STDOUT)
 with (OUT/'module-cgo0.jsonl').open('w')as stream:subprocess.run([str(ROOT/'scripts/sdk10_go.sh'),'test','-C',str(OUT/'sdk'),'-json','./...'],env={**os.environ,'CGO_ENABLED':'0','GOPROXY':'off','GOSUMDB':'off','GOWORK':'off'},check=True,stdout=stream,stderr=subprocess.STDOUT)
 (OUT/'RESULT.json').write_text(json.dumps(dict(status='PASS',utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),module=MODULE,source_files=len(inputs),cgo1_runtime='SQLite permanent receiver dedup before/after ACK',cgo0_runtime='exact notification authentication without native operation',application_path='/nonexistent',runtime_subprocess_dependencies=[],native_installation_claim='Existing required native library remains explicit; no engine is bundled or dynamically installed by consumer',external_go_modules=[]),indent=2)+'\n');print('PASS isolated current copied-module Go notification consumers CGO1/0')
if __name__=='__main__':main()
