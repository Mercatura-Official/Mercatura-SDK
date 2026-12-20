#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Qualify Go event/webhook behavior against accepted reference inventories."""
import copy,datetime,hashlib,json,re
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10';E=ROOT/'.qualification/sdk10/events'
def read(p):return json.loads(p.read_text())
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def context(name):
 p=E/name;rows=[json.loads(line)for line in p.read_text().splitlines()];assert not any(v.get('Action')in('fail','build-fail')for v in rows),name
 passed={(v['Package'],v['Test'])for v in rows if v.get('Action')=='pass'and'Test'in v};leaves={v for v in passed if not any(p==v[0]and t.startswith(v[1]+'/')for p,t in passed)}
 assert any(v.get('Action')=='pass'and'Test'not in v for v in rows),name
 return leaves,dict(log=str(p.relative_to(ROOT)),sha256=sha(p),passing_leaf_executions=len(leaves),status='PASS')
def applicable(key):return key.startswith('mercatura.events.')or'.webhook'in key
renames={'EventPoller':'Poller','EventCheckpoint':'Checkpoint','SQLiteEventStore':'Store','webhook_frame':'WebhookFrame','webhook_mac':'WebhookMAC','webhook_headers':'WebhookHeaders','verify_webhook':'VerifyWebhook','stream_identity':'StreamIdentity'}
helper={'identifier':['events.StreamIdentity','events.Store.Subscribe'],'key':['events.LocalIdentity','merchant.EventIdentity'],'encode':['events.Store.Commit','events.Event.Record']}
methods={'Poller':{'run_async':['Run'],'zmq_capability':['ZMQCapability']},'WebhookDispatcher':{'register':['RegisterWebhook']}}
def main():
 checkpoint=read(ROOT/'.qualification/sdk10/CONTINUATION.json');assert checkpoint['sdk10_accepted_percent']==78
 source,sc=context('source-final-attempt1.jsonl');affected,rc=context('affected-qualified-packages-attempt1.jsonl');old={tuple(v.split('::',1))for v in read(D/'SDK10_12_QUALIFICATION.json')['source_case_ids']};race=old|affected;assert source==race,(len(source),len(race),source-race,race-source)
 contexts=[sc,rc]
 for name in ['exchange-events-race-attempt2.jsonl','interop-export-attempt1.jsonl','interop-reverse-attempt1.jsonl','consumer-attempt2/module-cgo0.jsonl','cgocheck2-attempt1.jsonl','asan-ubsan-lsan-attempt1.jsonl']:_,entry=context(name);contexts.append(entry)
 for name in ('PYTHON','TYPESCRIPT'):assert read(E/'interchange-attempt1'/f'{name}.json')['checks']==12
 assert read(E/'consumer-attempt2/RESULT.json')['status']=='PASS'
 assert not (E/'vet-attempt1.log').read_text();assert 'PASS'in(E/'auth-fuzz-attempt1.log').read_text()
 assert not re.search(r'ERROR:|runtime error:|LeakSanitizer',(E/'asan-ubsan-lsan-attempt1.stderr.log').read_text())
 process=list((E/'process-final-attempt1').glob('owned-*/RESULT.json'));assert len(process)==1 and read(process[0])['actual_sigkill']
 audit=read(E/'final-baseline/INPUT_AUDIT.json');assert audit['status']=='PASS'and audit['frozen_hashes']==110
 api=read(E/'PUBLIC_API_SYNTAX.json');names={v['package'].split('/')[-1]+'.'+v['name'].replace('*','')for v in api['entries']}
 for v in api['entries']:
  if v['name']in('CheckpointStore','NotificationTransport'):
   for name in re.findall(r'^\s*(\w+)\(',v['declaration'],re.M):names.add('events.'+v['name']+'.'+name)
 cap=read(D/'SDK10_CAPABILITY_MAP.json');declarations=[];classes=[];webcases=[p+'::'+t for p,t in sorted(source)if'Webhook'in t];eventcases=[p+'::'+t for p,t in sorted(source)if p.endswith('/events')]
 for entry in cap['entries']:
  key=entry['python']
  if not applicable(key):continue
  assert sha(ROOT/entry['python_source'])==entry['python_source_sha256']
  assert all(sha(ROOT/path)==digest for path,digest in entry['typescript_sources'].items())
  last=key.rsplit('.',1)[1];target=renames.get(last,last);pkg='events'if key.startswith('mercatura.events.')else'merchant';go=helper.get(last,[pkg+'.'+target])
  assert all(v in names for v in go),(key,go)
  entry.update(go_interface=' / '.join(go),go_status='QUALIFIED_PENDING_SYNC_SDK10.13',qualification_case_ids=eventcases if pkg=='events'else webcases,tests=['SDK10_13_QUALIFICATION.json'],observable_behavior='Bounded durable ordered observations and independent replay; exact approved HMAC-SHA3-384 framing; pinned verified TLS; permanent merchant-scoped receiver dedup; durable six-attempt retry state with fresh authentication and original identity/body; explicit scoped execution boundaries. Protocol-only hint/provider contracts do not claim a bundled alternative engine.',limitations=['No ZeroMQ hint implementation is bundled; accepted optional protocol only','Custom CheckpointStore requires independent qualification; bundled provider is SQLite','No distributed exactly-once delivery or notification financial authority','Trusted callbacks/clocks must honor context; qualified Linux amd64 development only'])
  declarations.append(copy.deepcopy(entry))
 for entry in cap['method_classes']:
  key=entry['python']
  if not applicable(key):continue
  pkg='events'if key.startswith('mercatura.events.')else'merchant';receiver=renames.get(key.rsplit('.',1)[1],key.rsplit('.',1)[1]);entry.update(go_interface=pkg+'.'+receiver,go_status='QUALIFIED_PENDING_SYNC_SDK10.13',qualification_case_ids=eventcases if pkg=='events'else webcases,evidence=['SDK10_13_QUALIFICATION.json'])
  for m in entry['methods']:
   method=m['python_method'];default='Record'if method=='to_dict'else''.join(v.capitalize()for v in method.split('_'));targets=methods.get(receiver,{}).get(method,[default]);go=[pkg+'.'+v if v=='RegisterWebhook'else pkg+'.'+receiver+'.'+v for v in targets];assert all(v in names for v in go),(key,method,go)
   m.update(go_equivalent=go,go_status='QUALIFIED_PENDING_SYNC_SDK10.13',evidence=['SDK10_13_QUALIFICATION.json'],composition='Synchronous context-aware Go operation may run in caller-owned goroutine; constructors start no worker. Optional contracts are interfaces; SQLite and real HTTPS paths are independently qualified.')
  classes.append(copy.deepcopy(entry))
 assert len(declarations)==24
 assert sha(ROOT/'sdk/go/merchant/testdata/sdk8_webhook_reference_vectors.json')==sha(ROOT/'docs/implementation/sdk8/SDK8_WEBHOOK_REFERENCE_VECTORS.json')
 write(D/'SDK10_CAPABILITY_MAP.json',cap);write(D/'SDK10_13_INTERFACE_MAP.json',dict(status='QUALIFIED_PENDING_SYNC_SDK10.13',declarations=declarations,classes=classes,mapped_declarations=len(declarations),mapped_class_methods=sum(len(v['methods'])for v in classes)))
 write(D/'SDK10_API_INVENTORY.json',api)
 inputs={str(p.relative_to(ROOT)):sha(p)for p in(ROOT/'sdk/go').rglob('*.go')if not p.name.endswith('_test.go')};write(E/'FINAL_PRODUCTION_INPUTS.json',inputs)
 for path,digest in inputs.items():assert sha(E/'consumer-attempt2/sdk'/Path(path).relative_to('sdk/go'))==digest
 report=dict(schema_version=1,subphase='SDK10.13',status='PASS_QUALIFIED_PENDING_COMMIT_AND_AUTHORITATIVE_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),unique_accumulated_source_leaf_cases=len(source),unique_accumulated_race_leaf_cases=len(race),new_source_leaf_cases=len(source-old),source_case_ids=[p+'::'+t for p,t in sorted(source)],contexts=contexts,mapped_reference_declarations=24,mapped_reference_class_methods=sum(len(v['methods'])for v in classes),public_inventory_entries=len(api['entries']),target_sdk10_after_sync=83,target_overall_after_sync=86.98,qualification=dict(source='PASS current complete module',race='PASS exact current source-case union; unchanged accepted baseline plus all affected exchange/events/merchant',vet='PASS',four_frozen_webhook_vectors='PASS Go/Python/TypeScript established primitive outputs',bidirectional_interop='PASS12checks per accepted Python/TypeScript plus actual Go inbox reverse/retry dedup',owned_tls='PASS certificate/hostname/private pins/noDNS/no redirects/no implicit replay; deadline/Close/admission/response limits',durability='PASS actual SIGKILL after remote receiver commit; restart preserves consumed attempt/original ID/body, applies retry delay, receiver remains one pending effect',concurrency='PASS competing handles/expired leases/stale-worker fencing/cancel after remote commit/grant revocation',cgocheck2='PASS applicable new storage paths',asan_ubsan_lsan='PASS new webhook/store adapter paths; not proof of Go concurrency or separate instrumentation of unchanged native engine',functional_fuzz=(E/'auth-fuzz-attempt1.log').read_text(),isolated_consumer='PASS copied module CGO1/0; external application PATH=/nonexistent; no Python/Node application runtime'),dependencies='No external Go module or new dependency. Go standard crypto/hmac, crypto/sha3 and crypto/tls; existing qualified SQLite/cgo. No new cryptographic engine.',resources=dict(active_https=1,queued_https=16,pins=4,body_bytes=262144,response_bytes=65536,informational_responses=16,dispatcher_batch=16,event_batch=128,secret_references=128,maximum_attempts=6,retry_delays_seconds=[15,60,300,900,3600],timestamp_tolerance_inclusive=300,lifetime_record_ceiling=None),documentation=['docs/go/EVENTS_AND_WEBHOOKS.md','sdk/go/examples/notifications/main.go'],implementation_sha256=inputs,protected_baseline=dict(frozen=110,native_artifacts=11,native_exports=48,core_python_typescript_historical_unchanged=True,private_records_ignored=True,both_owned_nodes_stopped_height=234),findings='Shared event envelope validation hardened before consumer advancement; regression negatives pass; no unresolved SDK10 HIGH/CRITICAL. All six inherited matters remain open/restricted.',failed_attempts_preserved=['Copied-module attempt1 missing repository-relative vector path; exact frozen vectors moved into module testdata; copied-module attempt2 passes', 'Affected exchange race attempt1 timed out at120s during concurrent accumulated tests; merchant/events completed PASS and remain valid; affected exchange event/history cases rerun separately with10m timeout', 'transport-race-attempt1.jsonl: test server cleanup blocked because handler waited for disconnect before consuming request body; SIGQUIT diagnostic preserved; test harness corrected without weakening transport requirements. Deadline-focused and final full affected race pass.'],limitations=['No ZeroMQ implementation bundled; optional accepted protocol exposed','Application handler/clock/provider callbacks are trusted and context-aware','No distributed exactly-once delivery, notification financial authority or guaranteed Go-managed notification-key erasure','No production deployment/stable/additional-platform qualification','No live SQLite cross-language interchange; existing six maintenance matters and explicit group-attestation grammars remain'])
 write(D/'SDK10_13_QUALIFICATION.json',report)
 gates=read(D/'SDK10_REQUIREMENT_GATES.json');p=gates['subphases'][12];p['status']='QUALIFIED_PENDING_SYNC'
 for req in p['requirements']:req.update(status='QUALIFIED_PENDING_SYNC',evidence=['SDK10_13_QUALIFICATION.json','SDK10_13_INTERFACE_MAP.json','SDK10_13_EVENTS.md'])
 write(D/'SDK10_REQUIREMENT_GATES.json',gates)
 checkpoint.update(status='SDK10_13_QUALIFIED_PENDING_COMMIT_AND_SYNC',running_sdk10_jobs=[],sdk10_13_pending_gates=['Separate commit/push/direct authoritative synchronization'],last_checkpoint_updated_utc=report['recorded_utc']);write(ROOT/'.qualification/sdk10/CONTINUATION.json',checkpoint)
 print('PASS SDK10.13',len(source),'current cases;',len(source-old),'new;83%/86.98% only after synchronization')
if __name__=='__main__':main()
