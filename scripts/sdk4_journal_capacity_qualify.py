#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned synthetic submission history; no Core, keys, signatures or financial RPC."""
import argparse
import concurrent.futures
import hashlib
import json
from pathlib import Path
import resource
import sqlite3
import statistics
import tempfile
import time
from mercatura.transactions import SubmissionJournal
from mercatura.errors import FinancialSafetyError

ROOT=Path(__file__).resolve().parents[1]


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True)
    parser.add_argument('--sizes',nargs='+',type=int,default=[100000,250000,1000000]);args=parser.parse_args()
    sizes=args.sizes
    if not sizes or sizes!=sorted(set(sizes)) or sizes[0]<1 or sizes[-1]>1000000:raise ValueError('bounded increasing sizes required')
    fingerprint=hashlib.sha256((ROOT/'sdk/python/src/mercatura/transactions/journal.py').read_bytes()).hexdigest()
    report=json.loads(args.output.read_text()) if args.output.exists() else None
    if report is not None:
        if report['source_sha256']!=fingerprint:raise RuntimeError('qualification source changed; review partial compatibility before resume')
        if report['status']=='PASS':print('PASS: unchanged completed journal qualification reused');return
        path=Path(report['owned_fixture']);directory=path.parent
        marker=json.loads((directory/'OWNER.json').read_text())
        if marker.get('database')!=str(path) or not directory.name.startswith('sdk4-journal-capacity-'):raise RuntimeError('owned fixture mismatch')
    else:
        directory=Path(tempfile.mkdtemp(prefix='sdk4-journal-capacity-'));path=directory/'journal.sqlite'
        marker=dict(scope='owned synthetic SDK4 qualification, never production financial data',database=str(path))
        (directory/'OWNER.json').write_text(json.dumps(marker))
        report=dict(schema_version=1,status='RUNNING',scope='synthetic stored signing/submission metadata only; no Core execution or genuine signed transactions',
            historical_loading='SQL bulk fixture in512-row transactions, public journal prepare/record/duplicate and unresolved checks separately',
            source_sha256=fingerprint,owned_fixture=str(path),points=[],retention='all synthetic evidence retained for reuse; no deletion or archival')
    def persist():args.output.write_text(json.dumps(report,indent=2)+'\n')
    persist()
    with SubmissionJournal(path) as journal:
        last=journal._db.execute("SELECT id FROM operations WHERE id>='j' AND id<'k' ORDER BY id DESC LIMIT 1").fetchone()
        previous=0 if last is None else int(last[0][1:])+1
        completed={row['historical_operations'] for row in report['points']}
        for size in sizes:
            if size in completed:continue
            started=time.perf_counter()
            for begin in range(previous,size,512):
                rows=[]
                for i in range(begin,min(size,begin+512)):
                    name=f'j{i:010d}'
                    payload=json.dumps(dict(raw='synthetic-public-fixture-'+name+':'+'x'*1024,txid=f'{i:064x}',scope=dict(wallet='synthetic')),sort_keys=True,separators=(',',':'))
                    rows.append((name,'sign',payload,hashlib.sha256(payload.encode()).hexdigest(),'COMPLETED'))
                with journal._db:
                    journal._db.execute('BEGIN IMMEDIATE');journal._db.executemany('INSERT INTO operations VALUES (?,?,?,?,?)',rows)
            seconds=time.perf_counter()-started
            boundary='boundary-'+str(size)
            started=time.perf_counter()
            old=journal.evidence(boundary)
            if old is None:journal.prepare(boundary,'sign',dict(raw='synthetic-boundary'));journal.record(boundary,'COMPLETED')
            elif old['state']!='COMPLETED' or old['evidence']!=dict(raw='synthetic-boundary'):raise RuntimeError('boundary claim requires inspection; never automatically replay it')
            public_seconds=time.perf_counter()-started if old is None else None
            try:journal.prepare(boundary,'sign',{})
            except FinancialSafetyError:pass
            else:raise AssertionError('duplicate operation accepted')
            lookups=[];probes=[]
            for k in range(100):
                index=k*(size-1)//99;started=time.perf_counter();evidence=journal.evidence(f'j{index:010d}');lookups.append(time.perf_counter()-started)
                assert evidence['evidence']['txid']==f'{index:064x}'
                started=time.perf_counter();assert journal.has_unresolved() is False;probes.append(time.perf_counter()-started)
            plan=[row[3] for row in journal._db.execute("EXPLAIN QUERY PLAN SELECT 1 FROM operations WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR') LIMIT 1")]
            assert any('journal_unresolved' in line for line in plan)
            status=journal.storage_status()
            report['points'].append(dict(historical_operations=size,retained_operations=status['operations'],database_bytes=status['database_bytes'],
                additional_insertion_seconds=seconds,bulk_operations_per_second=max(0,size-previous)/seconds,public_prepare_and_record_seconds=public_seconds,
                lookup_median_seconds=statistics.median(lookups),unresolved_probe_median_seconds=statistics.median(probes),
                process_peak_rss_kib=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,query_plan=plan,
                duplicate_identity='REJECTED',evidence_digest='VERIFIED',crossed_former_operation_ceiling=size>=100000,
                crossed_former_database_byte_ceiling=status['database_bytes']>1073741824))
            persist();print('PASS journal capacity:',size,'historical operations;',status['database_bytes'],'bytes',flush=True)
            previous=size
    def claim():
        with SubmissionJournal(path) as worker:
            try:worker.prepare('one-worker-only','broadcast',dict(raw='synthetic-never-submitted'));return 'CLAIMED'
            except FinancialSafetyError:return 'EXCLUDED'
    with SubmissionJournal(path) as check:existing=check.evidence('one-worker-only')
    if existing is None:
        with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:claims=list(pool.map(lambda _:claim(),range(2)))
        assert sorted(claims)==['CLAIMED','EXCLUDED']
    elif existing['state']!='PREPARED' or existing['evidence']!=dict(raw='synthetic-never-submitted'):raise RuntimeError('existing synthetic claim requires inspection')
    with SubmissionJournal(path) as reopened:
        assert reopened.has_unresolved()
        assert reopened.evidence('one-worker-only')['state']=='PREPARED'
        assert reopened.evidence('j0000000000')['evidence']['txid']=='0'*64
        before=reopened.storage_status()['operations']
    # Exact version2 predecessor reconstruction only in this owned synthetic fixture.
    with sqlite3.connect(path) as db:
        db.execute('BEGIN IMMEDIATE')
        for statement in SubmissionJournal._auxiliary:
            pieces=statement.split();db.execute('DROP '+pieces[1]+' '+pieces[2])
        db.execute('DROP TABLE journal_capacity');db.execute('PRAGMA user_version=2')
    started=time.perf_counter()
    with SubmissionJournal(path) as migrated:
        assert migrated.storage_status()['operations']==before and migrated.has_unresolved()
        assert migrated.evidence('one-worker-only')['evidence']['raw']=='synthetic-never-submitted'
        assert migrated.evidence('j0000000000')['evidence']['txid']=='0'*64
    report.update(status='PASS',large_version2_migration_seconds=time.perf_counter()-started,concurrent_claim='one owner; other excluded',
        restart_and_migration_pending_hold='PRESERVED; no operation expiry or remote non-execution inferred')
    persist()


if __name__=='__main__':main()
