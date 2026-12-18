#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Disposable primitive checks only; never distribute addresses or transfer funds."""
import argparse
from mercatura.crypto import NativeLibrary


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--library',required=True,help='Verified absolute native library path')
    parser.add_argument('--genesis-raw',required=True,help='32 canonical raw genesis bytes as hex; isolated test identity for this example')
    args=parser.parse_args()
    try:
        genesis=bytes.fromhex(args.genesis_raw)
    except ValueError:
        parser.error('genesis must encode32 raw bytes')
    if len(genesis)!=32:
        parser.error('genesis must encode32 raw bytes')
    native=NativeLibrary(args.library)
    with native.master_seed() as master:
        secret,public=master.derive_standard(genesis,0,0,0)
        with secret,public:
            message=b'disposable local example, not transaction authorization'
            signature=secret.sign(message)
            if not public.verify(message,signature):raise RuntimeError('primitive verification failed')
        group_secret,group_public=master.derive_mercaweave(genesis,0,0,0)
        with group_secret,group_public:
            nonce=master.address_nonce(genesis,0,0,0,0)
            commitment=group_public.mercaweave_commitment(genesis,nonce)
            if len(commitment)!=32:raise RuntimeError('commitment size mismatch')
    print('PASS: disposable Python Standard PQ/MercaWeave primitives; no addresses distributed')


if __name__=='__main__':main()
