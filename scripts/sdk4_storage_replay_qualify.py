#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Qualify retained synthetic event replay; never opens Core or executes finance."""
import argparse
from contextlib import ExitStack
import hashlib
import json
from pathlib import Path
import resource
import sqlite3
import statistics
import time
from mercatura.exchange import SQLiteExchangeStore,StoragePolicy
from mercatura.exchange.models import canonical

ROOT=Path(__file__).resolve().parents[1]


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--database',type=Path,required=True)
    parser.add_argument('--skip-vacuum',action='store_true');parser.add_argument('--output',type=Path,required=True);parser.add_argument('--sizes',nargs='+',type=int,default=[100000,250000,1000000]);args=parser.parse_args()
    sizes=args.sizes
    if not sizes or sizes!=sorted(set(sizes)) or sizes[-1]>1000000 or sizes[0]<1:raise ValueError('bounded progressive sizes required')
    resources=json.loads((ROOT/'docs/implementation/sdk4/SDK4_ACTIVE_QUALIFICATION_RESOURCES.json').read_text())['resources']
    owned=[r for r in resources if r.get('retained_synthetic_fixture')==str(args.database)]
    if len(owned)!=1 or not owned[0].get('status','').startswith('COMPLETED_PASS'):raise RuntimeError('completed owned synthetic fixture required')
    previous_report=json.loads(args.output.read_text()) if args.output.exists() else None
    report=dict(schema_version=1,status='RUNNING',scope='retained synthetic SQLite historical events; no live Core throughput, financial reconciliation or external ledger execution',
        fixture_source='SDK4_STORAGE_CAPACITY_QUALIFICATION.json',page_rows=256,points=[],
        implementation_sha256=hashlib.sha256((ROOT/'sdk/python/src/mercatura/exchange/store.py').read_bytes()).hexdigest())
    if previous_report is not None:
        if previous_report['implementation_sha256']!=report['implementation_sha256']:raise RuntimeError('qualification source changed; review resume compatibility before reusing partial report')
        report=previous_report
        if report['status']=='PASS':
            print('PASS: unchanged completed qualification reused');return
    def persist():args.output.write_text(json.dumps(report,indent=2)+'\n')
    persist()
    with ExitStack() as stack:
        store=stack.enter_context(SQLiteExchangeStore(args.database,policy=StoragePolicy(page_size=256)))
        with store._read() as db:
            genesis=json.loads(db.execute("SELECT identity FROM ex_instances WHERE id='capacity'").fetchone()[0])['genesis']
        with store._read() as db:
            last_seed=db.execute("SELECT id FROM ex_deposit_events WHERE id>='storage-replay-' AND id<'storage-replay.' ORDER BY id DESC LIMIT 1").fetchone()
            previous=0 if last_seed is None else int(last_seed[0].split('-')[-1])+1
            primary=db.execute("SELECT cursor FROM ex_consumer_offsets WHERE instance='capacity' AND consumer='scale-primary'").fetchone()
            pending=db.execute("SELECT min(p.sequence) FROM ex_event_delivery d JOIN ex_event_positions p ON d.event=p.event WHERE d.instance='capacity' AND d.consumer='scale-primary' AND d.acknowledged=0").fetchone()[0]
        completed_sequence=0 if primary is None else (primary[0] if pending is None else pending-1)
        delivered=completed_sequence;last_sequence=completed_sequence
        n=max(0,delivered-3);units=7*min(3,delivered)+(n//100)*5050+sum(range(1,n%100+1))
        restarted=bool(primary)
        completed_points={point['historical_seed_events'] for point in report['points']}
        for size in sizes:
            if size in completed_points:continue
            start=time.perf_counter()
            for begin in range(previous,size,512):
                rows=[]
                for i in range(begin,min(size,begin+512)):
                    txid=f'{i:064x}'
                    rows.append((f'storage-replay-{i:010d}','capacity',genesis,txid,0,'DEPOSIT_DETECTED',canonical(dict(genesis=genesis,txid=txid,vout=0,units=1+i%100))))
                with store._atomic() as db:db.executemany('INSERT INTO ex_deposit_events(id,instance,genesis,txid,vout,kind,payload,acknowledged) VALUES (?,?,?,?,?,?,?,1)',rows)
            insert_seconds=time.perf_counter()-start
            with store._read() as db:existing_consumer=db.execute("SELECT 1 FROM ex_event_consumers WHERE instance='capacity' AND id='scale-primary'").fetchone()
            if existing_consumer is None:
                changes=store._db.total_changes
                store.subscribe_accounting('capacity','scale-primary')
                assert store._db.total_changes-changes<16  # No historical flag rewrite.
                store.subscribe_accounting('capacity','scale-independent')
                independent=store.accounting_events('capacity','scale-independent',limit=17)
                store.acknowledge_accounting_batch('capacity','scale-independent',tuple(e['event_id'] for e in independent))
            latencies=[];ack_latencies=[];started=time.perf_counter();maximum_page=0
            while True:
                before=time.perf_counter();events=store.accounting_events('capacity','scale-primary',limit=256)
                latencies.append(time.perf_counter()-before)
                if not events:break
                if not restarted:
                    identities=[e['event_id'] for e in events]
                    store.close();store=stack.enter_context(SQLiteExchangeStore(args.database))
                    replay=store.accounting_events('capacity','scale-primary',limit=256)
                    assert [e['event_id'] for e in replay]==identities and all(e['replay'] for e in replay)
                    events=replay;restarted=True
                for event in events:
                    assert event['sequence']>last_sequence
                    last_sequence=event['sequence'];units+=event['payload']['units'];delivered+=1
                before=time.perf_counter();store.acknowledge_accounting_batch('capacity','scale-primary',tuple(e['event_id'] for e in events));ack_latencies.append(time.perf_counter()-before)
                maximum_page=max(maximum_page,len(events))
            processing_seconds=time.perf_counter()-started
            expected=(size//100)*5050+sum(range(1,size%100+1))+21
            assert delivered==size+3 and units==expected
            # The independent consumer has not inherited the primary cursor/acks.
            independent=store.accounting_events('capacity','scale-independent',limit=17)
            assert independent and independent[0]['sequence']==18
            assert len(store.deposit_events('capacity',limit=100))<=100
            with store._read() as db:
                plan=[r[3] for r in db.execute('EXPLAIN QUERY PLAN SELECT p.sequence,e.id FROM ex_event_positions p JOIN ex_deposit_events e ON p.event=e.id WHERE p.instance=? AND p.sequence>? ORDER BY p.sequence LIMIT ?',('capacity',last_sequence,256))]
                assert any('ex_event_sequence' in line for line in plan) and not any('TEMP B-TREE' in line for line in plan)
            status=store.storage_status()
            report['points'].append(dict(historical_seed_events=size,event_records=status['record_counts']['ex_deposit_events'],
                total_database_records=sum(status['record_counts'].values()),database_bytes=status['database_bytes'],
                additional_event_insertion_seconds=insert_seconds,additional_replay_processing_seconds=processing_seconds,
                replay_page_median_seconds=statistics.median(latencies),replay_page_maximum_seconds=max(latencies),
                acknowledgement_batch_median_seconds=(statistics.median(ack_latencies) if ack_latencies else None),maximum_page_rows=maximum_page,resumed_processing=bool(primary),
                cumulative_events_delivered=delivered,exact_units=units,last_sequence=last_sequence,
                process_peak_rss_kib=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,query_plan=plan,
                independent_consumers='PASS',restart_redelivery='PASS'))
            persist();print('PASS replay:',size,'historical events;',delivered,'delivered exactly in sequence; bounded pages',flush=True)
            previous=size
        if args.skip_vacuum:
            report.update(status='INCOMPLETE',large_vacuum='NOT_RUN_SMOKE_ONLY')
            persist();return
        before=store._db.execute('SELECT high_water FROM ex_event_sequence_guard').fetchone()[0]
        cursor_before=store._db.execute("SELECT cursor,digest FROM ex_consumer_offsets WHERE consumer='scale-primary'").fetchone()
        started=time.perf_counter();store._db.execute('VACUUM');vacuum_seconds=time.perf_counter()-started
        assert store._db.execute('SELECT high_water FROM ex_event_sequence_guard').fetchone()[0]==before
        assert store._db.execute("SELECT cursor,digest FROM ex_consumer_offsets WHERE consumer='scale-primary'").fetchone()==cursor_before
        assert not store.accounting_events('capacity','scale-primary')
        assert store.accounting_events('capacity','scale-independent')[0]['replay']
        report.update(status='PASS',large_vacuum_seconds=vacuum_seconds,maintenance_preserved_identifiers_and_cursors=True,
            retention='all original customer/deposit/withdrawal/submission/audit rows retained; no eviction or archive backend',
            financial_reconciliation='NOT_QUALIFIED_BY_THIS_STORAGE_EVENT_BENCHMARK')
        persist()


if __name__=='__main__':main()
