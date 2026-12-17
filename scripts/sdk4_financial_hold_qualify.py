#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Targeted migration/constant-work hold proof on the retained synthetic fixture."""
import argparse
import hashlib
import json
from pathlib import Path
import resource
import sqlite3
import time
from mercatura.exchange import SQLiteExchangeStore

ROOT=Path(__file__).resolve().parents[1]


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    manifest=json.loads((ROOT/'docs/implementation/sdk4/SDK4_ACTIVE_QUALIFICATION_RESOURCES.json').read_text())
    owned=next(row for row in manifest['resources'] if row['script']=='scripts/sdk4_storage_capacity_qualify.py')
    if not owned['status'].startswith('COMPLETED_PASS'):raise RuntimeError('owned fixture not ready')
    path=Path(owned['retained_synthetic_fixture'])
    report=dict(status='RUNNING',scope='targeted existing-fixture schema/hold proof; no seeding, Core, full replay or VACUUM',
        expected_runtime='5–30s; existing million-operation hold/migration behavior genuinely changed',owned_fixture=str(path),
        source_sha256=hashlib.sha256((ROOT/'sdk/python/src/mercatura/exchange/store.py').read_bytes()).hexdigest())
    args.output.write_text(json.dumps(report,indent=2)+'\n')
    with sqlite3.connect('file:'+str(path)+'?mode=ro',uri=True) as before:
        version=before.execute('PRAGMA user_version').fetchone()[0]
        counts=dict(before.execute('SELECT name,records FROM ex_storage_counts'))
        examples=[row[0] for row in before.execute("SELECT id FROM ex_financial_ops WHERE instance='capacity' AND alias='wallet' ORDER BY id LIMIT 3")]
        fingerprints={op:hashlib.sha256(before.execute("SELECT details FROM ex_financial_ops WHERE instance='capacity' AND id=?",(op,)).fetchone()[0].encode()).hexdigest() for op in examples}
    started=time.perf_counter()
    with SQLiteExchangeStore(path) as store:
        migration_seconds=time.perf_counter()-started
        financial_rows=counts['ex_financial_ops'];assert financial_rows>=1000000
        changes=store._db.total_changes;started=time.perf_counter()
        store.record_accounting_report('capacity','wallet',dict(status='RECONCILIATION_REQUIRED',reasons=['synthetic_hold_qualification']))
        hold_seconds=time.perf_counter()-started;changes=store._db.total_changes-changes
        assert changes<=4
        for op in examples:
            assert store.financial_operation('capacity',op)['state']=='RECONCILIATION_REQUIRED'
            with store._read() as db:
                row=db.execute("SELECT state,details FROM ex_financial_ops WHERE instance='capacity' AND id=?",(op,)).fetchone()
                assert row[0]=='PENDING' and hashlib.sha256(row[1].encode()).hexdigest()==fingerprints[op]
        store.record_accounting_report('capacity','wallet',dict(status='READY'))
        assert store.financial_hold_exists('capacity','wallet')
        for op in examples:assert store.financial_operation('capacity',op)['state']=='RECONCILIATION_REQUIRED'
        after=store.storage_status()['record_counts']
        assert all(after[name]==value for name,value in counts.items() if name!='ex_accounting_gates')
        assert counts['ex_accounting_gates']<=after['ex_accounting_gates']<=counts['ex_accounting_gates']+1
        with store._read() as db:
            plan=[row[3] for row in db.execute("EXPLAIN QUERY PLAN SELECT 1 FROM ex_financial_ops WHERE instance=? AND alias=? AND reconciliation_epoch<? AND state IN ('PENDING','SETTLED') LIMIT 1",('capacity','wallet',1))]
        assert any('ex_financial_held_epoch' in line for line in plan)
    with SQLiteExchangeStore(path) as store:
        assert store.financial_hold_exists('capacity','wallet')
        for op in examples:assert store.financial_operation('capacity',op)['state']=='RECONCILIATION_REQUIRED'
    report.update(status='PASS',from_schema=version,to_schema=11,financial_operations=financial_rows,open_or_migration_seconds=migration_seconds,large_migration_timing_claim='No fresh10->11 timing when from_schema is11; initial attempt upgraded but its timing was not retained',
        hold_seconds=hold_seconds,changed_rows=changes,original_history_record_counts_preserved=True,accounting_gate_bookkeeping_may_add_one=True,sampled_immutable_financial_details='PRESERVED',
        readiness_does_not_clear_prior_holds=True,restart='PASS',query_plan=plan,process_peak_rss_kib=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,
        deferred='Full live/resumable reconciliation remains unqualified; no new throughput/full-scan claim')
    args.output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS: retained',financial_rows,'operations;',changes,'hold bookkeeping writes; open/migration',round(migration_seconds,3),'s')


if __name__=='__main__':main()
