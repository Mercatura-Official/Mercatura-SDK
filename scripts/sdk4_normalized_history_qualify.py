#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""New normalized history path only; reuse prior million-workflow evidence.

Expected runtime 1-3 minutes. A 100003-payment SQLite fixture crosses the former
lifetime ceiling and tests the new indexes/continuation without repeating the
unchanged seven-million-record foundation benchmark. No Core throughput claim.
"""
import argparse
import json
from pathlib import Path
import resource
import statistics
import tempfile
import time
from mercatura.addresses import Address
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity,SourceReconciliation
from mercatura.exchange.models import canonical,network_scope
from mercatura.network import network_parameters


def main(output,count=100003):
    if type(count) is not int or not 1<=count<=100003:raise ValueError('qualification count')
    started=time.monotonic();batch=1000;latencies=[]
    with tempfile.TemporaryDirectory(prefix='sdk417-normalized-capacity-') as directory:
        path=Path(directory)/'exchange';network=network_parameters('regtest')
        observation=canonical(dict(status='CONFIRMED',confirmations=200,active_chain=True))
        address=Address(network,2,b'\x01'*32);script=address.script_pub_key.hex()
        with SQLiteExchangeStore(path) as store:
            store.bind_instance(ExchangeIdentity('exchange',network))
            store.bind_node('exchange','node',dict(scope=network_scope(network),host='127.0.0.1',port=12345,scheme='http',wallet=None))
            store.bind_wallet('exchange','deposit','node','synthetic',address.text,('deposit','hot'),'online_signer')
            store.reserve_allocation('exchange','allocation',dict(alias='deposit',customer='opaque',policy='STANDARD_PQ',rotate=False,use_preallocated=False,node='node'),'synthetic')
            store.associate_allocation('exchange','allocation',address.text,script,None)
            store.finish_allocation('exchange','allocation',dict(synthetic=True));store.begin_history('exchange','deposit')
            insertion=time.monotonic()
            for first in range(1,count+1,batch):
                ids=[f'{index:064x}' for index in range(first,min(first+batch,count+1))]
                with store._atomic() as db:
                    db.executemany('INSERT INTO ex_history_transactions VALUES (?,?,?,?,?,?,?)',(('exchange','deposit',txid,observation,1,0,'CONFIRMED') for txid in ids))
                    db.executemany('INSERT INTO ex_history_outputs VALUES (?,?,?,?,?,?,?)',(('exchange','deposit',txid,0,script,7,0) for txid in ids))
                    db.executemany('INSERT INTO ex_deposits(genesis,txid,vout,instance,alias,allocation,units,coinbase,observation) VALUES (?,?,?,?,?,?,?,?,?)',((network.genesis_hash,txid,0,'exchange','deposit','allocation',7,0,observation) for txid in ids))
            insertion=time.monotonic()-insertion
            with store._atomic() as db:db.execute('UPDATE ex_history_state SET known=?,count_digest=?',(count,store._history_digest('exchange','deposit',count)))
            source=SourceReconciliation(store,'exchange','deposit')
            steps=0;reconciliation=time.monotonic()
            while True:
                one=time.monotonic();local=source.advance(maximum_rows=batch)
                audit=store.advance_core_audit('exchange','deposit',maximum_rows=batch)
                latencies.append(time.monotonic()-one);steps+=1
                if local.local_complete and audit['complete']:break
                if steps>1000:raise AssertionError('bounded continuation did not complete')
            reconciliation=time.monotonic()-reconciliation
            assert int(local.totals['incoming'])==count*7 and all(audit['value'][key]==0 for key in ('unexpected','missing','unknown'))
            after='';seen=0
            while True:
                page=store.history_page('exchange','deposit',after=after,limit=batch)
                assert len(page)<=batch;seen+=len(page)
                if len(page)<batch:break
                after=page[-1]['txid']
            assert seen==count
            plans={}
            queries={
                'keyset':("SELECT txid FROM ex_history_transactions WHERE instance=? AND alias=? AND txid>? ORDER BY txid LIMIT ?",('exchange','deposit',f'{50000:064x}',batch)),
                'address':("SELECT txid,vout FROM ex_history_outputs WHERE instance=? AND alias=? AND script=? AND (txid,vout)>(?,?) ORDER BY txid,vout LIMIT ?",('exchange','deposit',script,'',-1,batch)),
                'dirty':("SELECT txid FROM ex_core_audit_work WHERE instance=? AND alias=? ORDER BY sequence LIMIT ?",('exchange','deposit',batch)),
            }
            for name,(query,params) in queries.items():
                plans[name]=[row[3] for row in store._db.execute('EXPLAIN QUERY PLAN '+query,params)]
                assert all('SCAN ' not in detail and 'TEMP B-TREE' not in detail for detail in plans[name])
            token=store.history_claim('exchange','deposit')
            state=store.history_state('exchange','deposit');state['value'].update(phase='HEAD',offset=0,last_count=count,tip='b'*64,height=200)
            store.history_save('exchange','deposit',token,state['revision'],state['value']);store.history_release('exchange','deposit',token)
            assert store.history_ready('exchange','deposit',count)
            size=path.stat().st_size
        with SQLiteExchangeStore(path) as store:
            assert store.history_ready('exchange','deposit',count)
            assert SourceReconciliation(store,'exchange','deposit').state.totals['incoming']==str(count*7)
            assert store.allocation('exchange','allocation')['customer']=='opaque'
        report=dict(status='PASS',live_core=False,synthetic_payments=count,linked_new_path_records=count*6,
            batch_size=batch,source_and_core_audit_complete=True,exact_incoming_base_units=count*7,
            pagination_identities=seen,restart_preserved=True,query_plans=plans,database_bytes=size,
            bulk_insertion_seconds=insertion,bulk_payments_per_second=count/insertion,
            reconciliation_seconds=reconciliation,reconciliation_calls=steps,
            maximum_batch_seconds=max(latencies),median_batch_seconds=statistics.median(latencies),
            peak_process_rss_kib=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,
            elapsed_seconds=time.monotonic()-started,
            scope='Bounded SQL-loaded linked payment fixture; not public insertion or live Core throughput. Public insertion beyond100000 and larger foundation/event replay evidence retained separately.',
            prior_capacity_evidence=['SDK4_STORAGE_CAPACITY_QUALIFICATION.json','SDK4_STORAGE_REPLAY_QUALIFICATION.json'],
            owned_resources_cleaned=True)
    output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS:',count,'new-path payments; exact bounded reconciliation; indexed pages; restart')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True)
    parser.add_argument('--records',type=int,default=100003);args=parser.parse_args()
    main(args.output,args.records)
