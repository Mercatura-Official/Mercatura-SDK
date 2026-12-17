#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Local storage-only synthetic workflow benchmark. No Core or financial execution.

Fixtures bulk-load normalized synthetic historical records in bounded transactions;
public SDK paths separately exercise boundary insertion, ownership, idempotency,
withdrawal claims and recovery. This is not live monitoring/reconciliation throughput.
"""
import argparse
import concurrent.futures
import hashlib
import json
from pathlib import Path
import resource
import platform
import os
import shutil
import sqlite3
import statistics
import tempfile
import time
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.exchange.store import StoragePolicy
from mercatura.exchange.models import canonical,network_scope
from mercatura.network import network_parameters
from mercatura.errors import FinancialSafetyError,ResourceError


def elapsed(call):
    started=time.perf_counter();value=call()
    return value,time.perf_counter()-started


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True)
    parser.add_argument('--sizes',type=int,nargs='+',default=[100000,250000,1000000]);args=parser.parse_args()
    sizes=args.sizes
    if sizes!=sorted(set(sizes)) or not sizes or sizes[0]<1 or sizes[-1]>2000000:raise ValueError('bounded increasing sizes required')
    if shutil.disk_usage(tempfile.gettempdir()).free<8*1024**3:raise RuntimeError('insufficient fixture disk headroom')
    policy=StoragePolicy(page_size=256)
    identity=ExchangeIdentity('capacity',network_parameters('regtest'));genesis=identity.network.genesis_hash
    observation=canonical(dict(status='CONFIRMED',confirmations=24,block_hash='b'*64,active_chain=True,conflicts=[],replaced_by=None))
    report=dict(schema_version=1,status='RUNNING',scope='synthetic SQLite storage only; no Core signatures, external ledger credits or broadcast',
        fixture='one permanent customer/address, allocation request, deposit, financial withdrawal and durable withdrawal record per workflow; SQL historical bulk loading, public boundary operations',
        page_size=policy.page_size,transaction_workflows=512,points=[],
        environment=dict(python=platform.python_version(),sqlite=sqlite3.sqlite_version,platform=platform.platform(),logical_cpus=os.cpu_count(),
            filesystem_free_bytes=shutil.disk_usage(tempfile.gettempdir()).free),
        implementation_sha256=hashlib.sha256(Path(__import__('mercatura.exchange.store',fromlist=['__file__']).__file__).read_bytes()).hexdigest(),capabilities_not_qualified=['live Core monitoring at this capacity','durable bounded full financial reconciliation','archival','production service throughput'])
    def persist():args.output.write_text(json.dumps(report,indent=2)+'\n')
    persist()
    with tempfile.TemporaryDirectory(prefix='sdk4-storage-capacity-') as directory:
        path=Path(directory)/'exchange.sqlite'
        with SQLiteExchangeStore(path,policy=policy) as store:
            store.bind_instance(identity)
            store.bind_node('capacity','node',dict(scope=network_scope(identity.network),host='127.0.0.1',port=12345,scheme='http',wallet=None))
            store.bind_wallet('capacity','wallet','node','wallet','synthetic-public-anchor',('deposit','hot'),'online_signer')
            store.bind_monitor('capacity','wallet',dict(synthetic=True));store.update_monitor('capacity','wallet',status='READY',tip='b'*64)
            previous=0;extra_deposits=0
            for size in sizes:
                started=time.perf_counter()
                for begin in range(previous,size,512):
                    end=min(size,begin+512)
                    rows=[]
                    for i in range(begin,end):
                        name=f'w{i:010d}';txid=f'{i:064x}';script='5220'+hashlib.sha256(name.encode()).hexdigest();units=1+i%100
                        details=canonical(dict(genesis=genesis,units=units,destination='synthetic-'+name,script=script,maximum_network_fee=10,wallet_alias='wallet',node='node'))
                        rows.append((name,txid,script,units,details))
                    with store._atomic() as db:
                        db.executemany('INSERT INTO ex_allocations VALUES (?,?,?,?,?,?,?,?,?,?,?,?)',(('capacity',n,'wallet',n,'standard_pq','label-'+n,'READY',genesis,s,'synthetic-'+n,None,'{}') for n,t,s,u,d in rows))
                        db.executemany('INSERT INTO ex_allocation_requests VALUES (?,?,?,?)',(('capacity',n,'{}',n) for n,t,s,u,d in rows))
                        db.executemany('INSERT INTO ex_customer_addresses VALUES (?,?,?)',(('capacity',n,n) for n,t,s,u,d in rows))
                        db.executemany('INSERT INTO ex_deposits VALUES (?,?,?,?,?,?,?,?,?)',(('capacity',genesis,t,0,'wallet',n,u,0,observation) for n,t,s,u,d in rows))
                        db.executemany("INSERT INTO ex_financial_ops VALUES (?,?,?,'WITHDRAWAL',?,'PENDING',NULL,NULL,0,0)",(('capacity',n,'wallet',d) for n,t,s,u,d in rows))
                        db.executemany("INSERT INTO ex_withdrawals(instance,operation,approved,state,raw,submission) VALUES (?,?,?,'AUTHORIZED',?,?)",(('capacity',n,d,'synthetic-signed-evidence-'+n,canonical(dict(synthetic=True,identity=n))) for n,t,s,u,d in rows))
                        db.executemany("INSERT INTO ex_operations VALUES (?,?,?,'observation',?,'COMPLETED',NULL)",(('capacity',n,'node',d) for n,t,s,u,d in rows))
                inserted_seconds=time.perf_counter()-started
                # SDK insert crosses each capacity point. Keep public operation separate
                # from future fixture keys so progressive bulk loading never collides.
                name='boundary-'+str(size)
                _,insert_latency=elapsed(lambda:store.record_operation('capacity','node',name,'observation',dict(units=size)))
                store.record_operation('capacity','node',name,'observation',dict(units=size))
                with store._read() as db:
                    assert db.execute('SELECT records FROM ex_storage_counts WHERE name=?',('ex_deposits',)).fetchone()[0]==size+extra_deposits
                # Deterministic spread, never allocate an all-history sample list.
                lookups=[];ownership=[];withdrawals=[]
                for j in range(100):
                    i=j*(size-1)//99;key=f'w{i:010d}'
                    operation,seconds=elapsed(lambda:store.financial_operation('capacity',key));lookups.append(seconds)
                    assert operation['details']['units']==1+i%100
                    owner,seconds=elapsed(lambda:store.customer_allocation('capacity',key));ownership.append(seconds)
                    assert owner['id']==key and owner['customer']==key
                    withdrawal,seconds=elapsed(lambda:store.withdrawal('capacity',key));withdrawals.append(seconds)
                    assert withdrawal['raw']=='synthetic-signed-evidence-'+key
                # Cross the former ceiling through each public storage insertion path.
                boundary='extra-'+str(size)
                allocation_details=dict(alias='wallet',customer=boundary,policy='STANDARD_PQ',rotate=False,use_preallocated=False,node='node')
                allocation,created=store.reserve_allocation('capacity',boundary,allocation_details,'label-'+boundary)
                assert created
                assert store.reserve_allocation('capacity',boundary,allocation_details,'label-'+boundary)[0]['id']==boundary
                from mercatura.addresses import Address
                address=Address(identity.network,2,hashlib.sha256(boundary.encode()).digest())
                store.associate_allocation('capacity',boundary,address.text,address.script_pub_key.hex(),None)
                boundary_tx='f'*16+hashlib.sha256(boundary.encode()).hexdigest()[16:]
                store.recognize_deposit('capacity','wallet',boundary,boundary_tx,0,7,False,json.loads(observation))
                store.recognize_deposit('capacity','wallet',boundary,boundary_tx,0,7,False,json.loads(observation))
                extra_deposits+=1
                details=dict(genesis=genesis,units=7,destination=address.text,script=address.script_pub_key.hex(),maximum_network_fee=10,wallet_alias='wallet',node='node')
                store.record_financial_operation('capacity','wallet',boundary,'WITHDRAWAL',details)
                store.record_financial_operation('capacity','wallet',boundary,'WITHDRAWAL',details)
                store.authorize_withdrawal('capacity',boundary,details)
                def claim():
                    with SQLiteExchangeStore(path,policy=policy) as worker:
                        try:worker.claim_withdrawal('capacity',boundary);return 'CLAIMED'
                        except FinancialSafetyError:return 'EXCLUDED'
                with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
                    results=list(pool.map(lambda _:claim(),range(2)))
                assert sorted(results)==['CLAIMED','EXCLUDED']
                # Immutable deposit identity and duplicate suppression at former boundary.
                last=f'w{size-1:010d}';lasttx=f'{size-1:064x}';lastunits=1+(size-1)%100
                store.recognize_deposit('capacity','wallet',last,lasttx,0,lastunits,False,json.loads(observation))
                try:store.recognize_deposit('capacity','wallet',last,lasttx,0,lastunits+1,False,json.loads(observation))
                except FinancialSafetyError:pass
                else:raise AssertionError('conflicting deposit accepted')
                # Page all deposits in deterministic indexed order and exactly sum money.
                cursor=None;count=0;units=0;maximum_page=0;scan_started=time.perf_counter()
                while True:
                    page=store.page('deposits','capacity','wallet',after=cursor)
                    if not page:break
                    for row in page:
                        if cursor is not None:assert row['cursor']>cursor
                        cursor=row['cursor'];units+=row['units'];count+=1
                    maximum_page=max(maximum_page,len(page))
                scan_seconds=time.perf_counter()-scan_started
                expected=(size//100)*5050+sum(range(1,size%100+1))+extra_deposits*7
                assert count==size+extra_deposits and units==expected and maximum_page<=policy.page_size
                # Separate connection concurrent SDK reads/writes, bounded work only.
                concurrency=dict(writes_committed=0,reads_completed=0,controlled_lock_failures=0)
                def controlled_busy(error):
                    cause=error.__context__
                    if isinstance(cause,sqlite3.OperationalError) and str(cause) in ('database is locked','database table is locked'):
                        concurrency['controlled_lock_failures']+=1
                        return
                    raise error
                def writer():
                    try:
                        with SQLiteExchangeStore(path,policy=policy) as second:
                            for k in range(20):
                                try:second.record_operation('capacity','node',f'concurrent-{size}-{k}','observation',dict(units=k))
                                except ResourceError as error:controlled_busy(error)
                                else:concurrency['writes_committed']+=1
                    except ResourceError as error:controlled_busy(error)
                def reader():
                    for k in range(100):
                        try:row=store.withdrawal('capacity',f'w{k%size:010d}')
                        except ResourceError as error:controlled_busy(error)
                        else:
                            assert row is not None
                            concurrency['reads_completed']+=1
                with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
                    futures=[pool.submit(writer),pool.submit(reader)]
                    for future in futures:future.result(timeout=60)
                assert concurrency['reads_completed']>0 and concurrency['writes_committed']>0
                with store._read() as db:
                    plans={label:[r[3] for r in db.execute('EXPLAIN QUERY PLAN '+sql,params)] for label,sql,params in (
                        ('deposit_page','SELECT txid,vout FROM ex_deposits WHERE instance=? AND alias=? AND (txid,vout)>(?,?) ORDER BY txid,vout LIMIT ?',('capacity','wallet','0',0,256)),
                        ('ownership','SELECT allocation FROM ex_customer_addresses WHERE instance=? AND customer=?',('capacity',last)),
                        ('withdrawal','SELECT raw FROM ex_withdrawals WHERE instance=? AND operation=?',('capacity',last)))}
                assert all(not any('TEMP B-TREE' in v for v in values) for values in plans.values())
                status=store.storage_status()
                report['points'].append(dict(workflows_per_affected_table=size,total_records=sum(status['record_counts'].values()),
                    added_workflows=size-previous,insertion_seconds=inserted_seconds,bulk_workflows_per_second=(size-previous)/inserted_seconds,
                    public_sdk_insert_seconds=insert_latency,lookup_median_seconds=statistics.median(lookups),
                    ownership_median_seconds=statistics.median(ownership),withdrawal_median_seconds=statistics.median(withdrawals),
                    full_deposit_page_scan_seconds=scan_seconds,deposit_count=count,exact_incoming_units=units,maximum_page_rows=maximum_page,
                    public_allocation_deposit_financial_boundary='PASS',concurrent_withdrawal_claim='one owner; other excluded',
                    database_bytes=status['database_bytes'],process_peak_rss_kib=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,
                    record_counts=status['record_counts'],query_plans=plans,concurrent_read_write=('PASS_WITH_CONTROLLED_BUSY' if concurrency['controlled_lock_failures'] else 'PASS'),concurrency=concurrency,duplicate_conflict='REJECTED',submission_evidence='PRESERVED'))
                persist();print('PASS capacity:',size,'workflows;',sum(status['record_counts'].values()),'records;',status['database_bytes'],'bytes',flush=True)
                previous=size
        with SQLiteExchangeStore(path,policy=policy) as reopened:
            last=f'w{sizes[-1]-1:010d}'
            assert reopened.customer_allocation('capacity',last)['customer']==last
            assert reopened.withdrawal('capacity',last)['raw']=='synthetic-signed-evidence-'+last
            assert reopened.storage_status()['record_counts']['ex_deposits']==sizes[-1]+extra_deposits
        # Recreate an exact version8 predecessor with the same financial records,
        # then qualify one-time counter/index migration at the largest tested size.
        # Only this owned disposable fixture is altered; production DBs are untouched.
        with sqlite3.connect(path) as predecessor:
            for name, in predecessor.execute("SELECT name FROM sqlite_master WHERE type='trigger' AND name LIKE 'ex_count_%'").fetchall():
                predecessor.execute('DROP TRIGGER '+name)
            for sql in SQLiteExchangeStore._indexes:predecessor.execute('DROP INDEX '+sql.split()[2])
            predecessor.execute('DROP TRIGGER IF EXISTS ex_event_position')
            for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v8):]):predecessor.execute('DROP TABLE '+statement.split()[2])
            predecessor.execute('PRAGMA user_version=8')
        started=time.perf_counter()
        with SQLiteExchangeStore(path,policy=policy) as migrated:
            migrated_counts=migrated.storage_status()['record_counts']
            assert migrated_counts==report['points'][-1]['record_counts']
            assert migrated.withdrawal('capacity',last)['raw']=='synthetic-signed-evidence-'+last
            assert migrated.customer_allocation('capacity',last)['customer']==last
        report.update(migration_from8_seconds=time.perf_counter()-started,migration_financial_counts_and_identity='PASS')
        report.update(status='PASS',reopen_identity_and_evidence='PASS',temporary_resources='owned fixture removed on exit')
        persist()


if __name__=='__main__':main()
