#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Non-production single-batch durable chain observer; never changes Core state.

MercaWeave can reduce eligible grouped-input authorization and fee overhead.
Events do not establish valid grouping or finality. Preserve issued-range backups
and reconcile through Core; see docs/python/INTEGRATION_GUIDE.md for role guidance.
"""
import argparse
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient,Endpoint,CookieCredentials
from mercatura.events import SQLiteEventStore,EventPoller,stream_identity


def main(argv=None):
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--rpc-port',required=True,type=int);parser.add_argument('--cookie',required=True)
    parser.add_argument('--journal',required=True,help='File in a dedicated existing owner-only local directory')
    args=parser.parse_args(argv)
    with RPCClient(Endpoint(network_parameters('regtest'),port=args.rpc_port),CookieCredentials(args.cookie)) as rpc:
        identity=stream_identity(rpc,source_id='local-regtest',stream_id='example')
        with SQLiteEventStore(args.journal,identity) as store:
            store.subscribe('console')
            poller=EventPoller(rpc,store,source_id='local-regtest',stream_id='example')
            checkpoint=poller.poll();delivered=0
            for event in store.read('console',10):
                print(event['sequence'],event['event_type'],event['event_id'])
                store.acknowledge('console',event['sequence']);delivered+=1
            return dict(reconciled=checkpoint.ready,delivered=delivered)


if __name__=='__main__':main()
