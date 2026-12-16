#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""SDK4 foundation node identity/async observations on disposable Core only."""
import asyncio
from pathlib import Path
import tempfile
from sdk_core_model_qualify import isolated_core
from mercatura.exchange import Exchange,ExchangeIdentity,SQLiteExchangeStore


def main():
    with isolated_core() as (rpc,cli),isolated_core() as (other_rpc,other_cli),tempfile.TemporaryDirectory(prefix='sdk41-') as directory:
        with SQLiteExchangeStore(Path(directory)/'exchange') as store:
            identity=ExchangeIdentity('first',rpc.endpoint.network)
            first=Exchange(identity,store,rpc,node_id='node1')
            second=Exchange(ExchangeIdentity('second',rpc.endpoint.network),store,rpc,node_id='node1')
            one=first.observe();two=asyncio.run(second.observe_async())
            assert one.connected and two.connected and one.tip==two.tip and one.height==0
            assert one.financially_ready is False and two.financially_ready is False
            assert cli('listwallets')==[] and cli('getblockcount')==0
            assert first.policy.deposit_confirmations==24 and not first.policy.enable_batching
            another=Exchange(identity,store,other_rpc,node_id='node2')
            assert another.observe().connected and other_cli('listwallets')==[]
            with Exchange.open(ExchangeIdentity('owned',rpc.endpoint.network),Path(directory)/'owned',rpc,node_id='node1') as owned:
                assert owned.observe().height==0
            assert first.observe().connected  # Supplied RPC/store ownership preserved.
        print('PASS: isolated Core identity, independent instances, sync/async observations and no automatic wallet/financial mutations')


if __name__=='__main__':main()
