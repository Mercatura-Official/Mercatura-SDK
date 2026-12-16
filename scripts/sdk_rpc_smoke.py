#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Read-only smoke qualification against explicitly selected isolated regtest."""
import argparse
from pathlib import Path
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient, RPCRequest, Endpoint, CookieCredentials


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--network',required=True,choices=['regtest'])
    parser.add_argument('--rpc-port',required=True,type=int)
    parser.add_argument('--cookie',required=True,type=Path)
    args=parser.parse_args()
    with RPCClient(Endpoint(network_parameters(args.network),port=args.rpc_port),CookieCredentials(args.cookie),maximum_retries=0) as client:
        height=client.call('getblockcount')
        responses=client.batch([RPCRequest('getblockcount'),RPCRequest('getblockhash',[0])])
        if any(r.error is not None for r in responses):raise RuntimeError('regtest batch smoke failed')
        if responses[1].result!=client.endpoint.network.genesis_hash:raise RuntimeError('regtest genesis mismatch')
        print('PASS: read-only regtest RPC interoperability; height',height,
              'state',client.state.value,'synchronized',client.synchronized,
              'financially_ready',client.financially_ready)


if __name__=='__main__':main()
