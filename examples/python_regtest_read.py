#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Non-production read-only Python RPC example. No wallet or spending mutation.

For MercaWeave-aware applications, grouped authorization reduces repeated input
authorization and fee/block-space overhead; decoding alone is not validation.
See docs/python/INTEGRATION_GUIDE.md and the complete MercaWeave specification.
"""
import argparse
import json
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient,Endpoint,CookieCredentials,TypedRPC


def main(argv=None):
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--rpc-port',required=True,type=int)
    parser.add_argument('--cookie',required=True)
    args=parser.parse_args(argv)
    with RPCClient(Endpoint(network_parameters('regtest'),port=args.rpc_port),CookieCredentials(args.cookie)) as rpc:
        chain=TypedRPC(rpc).chain_info()
        result=dict(network='regtest',height=chain.blocks,tip=chain.best_block_hash,
            synchronized=rpc.synchronized,financially_ready=rpc.financially_ready)
        print(json.dumps(result));return result


if __name__=='__main__':main()
