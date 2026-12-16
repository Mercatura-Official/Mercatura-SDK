#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Live reorganization/restart/schema qualification on disposable regtest only."""
import json
from pathlib import Path
import tempfile
import subprocess
import sys
import jsonschema
from sdk_core_model_qualify import isolated_core,ROOT
from mercatura.events import SQLiteEventStore,EventPoller,stream_identity


def main():
    with isolated_core(maximum_retries=2) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk314-') as d:
        cli('createwallet','sdk314');address=cli('-rpcwallet=sdk314','getnewaddress')
        blocks=cli('generatetoaddress','3',address)
        wallet=rpc.for_wallet('sdk314');identity=stream_identity(wallet,source_id='isolated',stream_id='wallet')
        path=Path(d)/'events';schema=json.loads((ROOT/'schemas/event-envelope.schema.json').read_text())
        checkpoint_schema=json.loads((ROOT/'schemas/event-checkpoint.schema.json').read_text())
        with SQLiteEventStore(path,identity) as store:
            store.subscribe('fixture');poller=EventPoller(wallet,store,source_id='isolated',stream_id='wallet',required_confirmations=2)
            zmq=poller.zmq_capability().value
            assert zmq in ('AVAILABLE','UNAVAILABLE')
            poller.poll();initial=store.read('fixture',1000)
            for event in initial:
                jsonschema.validate(event,schema);store.acknowledge('fixture',event['sequence'])
            alternative=cli('-rpcwallet=sdk314','getnewaddress')
            cli('invalidateblock',blocks[1]);cli('generatetoaddress','3',alternative)
            checkpoint=poller.poll();assert checkpoint.ready
            jsonschema.validate(checkpoint.to_dict(),checkpoint_schema)
            events=store.read('fixture',1000)
            assert [e['payload']['height'] for e in events if e['event_type']=='BLOCK_DISCONNECTED']==[3,2]
            assert [e['payload']['height'] for e in events if e['event_type']=='BLOCK_CONNECTED']==[2,3,4]
            assert any(e['event_type']=='CONFIRMATION_THRESHOLD_LOST' for e in events)
            for event in events:jsonschema.validate(event,schema)
            ids=[e['event_id'] for e in events]
        # Abrupt child exit after durable delivery, with no graceful close or ack.
        crash=subprocess.run([sys.executable,'-c',
            "import sys,json,os;from mercatura.events import SQLiteEventStore;s=SQLiteEventStore(sys.argv[1],json.loads(sys.argv[2]));assert s.read('fixture',1000);os._exit(17)",
            str(path),json.dumps(identity)],capture_output=True,timeout=20)
        assert crash.returncode==17
        with SQLiteEventStore(path,identity) as store:
            replay=store.read('fixture',1000)
            assert [e['event_id'] for e in replay]==ids and all(e['replay'] for e in replay)
            for event in replay:store.acknowledge('fixture',event['sequence'])
            poller=EventPoller(wallet,store,source_id='isolated',stream_id='wallet',required_confirmations=2)
            sequence=store.checkpoint.value['last_event_sequence'];poller.poll()
            assert store.checkpoint.value['last_event_sequence']==sequence and store.read('fixture')==()
        print('PASS: isolated live reorganization, ordered disconnect/connect, wallet threshold loss, schemas, durable restart/replay and duplicate suppression')
        return dict(event_envelope_instances=len(initial)+len(events),checkpoint_instances=1,zmq_runtime=zmq,abrupt_process_exit=17)


if __name__=='__main__':main()
