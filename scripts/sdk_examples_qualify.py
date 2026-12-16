#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Run both documented examples on a disposable node and private event database."""
from pathlib import Path
import runpy
import tempfile
from sdk_core_model_qualify import isolated_core,ROOT
from mercatura.addresses import Address


def main():
    with isolated_core(maximum_retries=2) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk316-examples-') as directory:
        cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
        args=['--rpc-port',str(rpc.endpoint.port),'--cookie',str(rpc.credentials.path)]
        read=runpy.run_path(str(ROOT/'examples/python_regtest_read.py'))['main'](args)
        assert read['height']==1 and read['financially_ready'] is False
        event_main=runpy.run_path(str(ROOT/'examples/python_regtest_events.py'))['main']
        event_args=args+['--journal',str(Path(directory)/'events')]
        first=event_main(event_args);second=event_main(event_args)
        assert first['reconciled'] and first['delivered']==2 and second['delivered']==0
        assert rpc.call('getblockcount')==1
        print('PASS: two non-production examples; explicit regtest identity, no Core state mutation, durable event restart')
        return dict(examples=2,core_height_before_and_after=1,event_first_delivery=2,event_replay_after_ack=0)


if __name__=='__main__':main()
