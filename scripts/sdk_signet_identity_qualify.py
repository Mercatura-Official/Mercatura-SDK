#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Read-only signet identity qualification on temporary pinned Core nodes."""
from contextlib import contextmanager
from dataclasses import replace
import hashlib
import json
from pathlib import Path
import socket
import subprocess
import tempfile
import time
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient,Endpoint,CookieCredentials,ConnectionState
from mercatura.errors import CompatibilityError

ROOT=Path(__file__).resolve().parents[1]
BIN=ROOT.parent/'mercatura/build-v1.0.4-release/bin'


@contextmanager
def signet_node(challenge=None):
    records=json.loads((ROOT/'specifications/CORE_COMPATIBILITY_BASELINE.json').read_text())['binaries']
    for name in ('mercaturad','mercatura-cli'):
        if hashlib.sha256((BIN/name).read_bytes()).hexdigest()!=records[name]['sha256']:raise RuntimeError('Core binary mismatch')
    with tempfile.TemporaryDirectory(prefix='mercatura-net002-') as directory:
        with socket.socket() as probe:probe.bind(('127.0.0.1',0));port=probe.getsockname()[1]
        args=[str(BIN/'mercaturad'),'-signet','-datadir='+directory,'-server','-listen=0',
              '-connect=0','-dnsseed=0','-rpcbind=127.0.0.1','-rpcallowip=127.0.0.1',
              '-rpcport='+str(port),'-printtoconsole=0']
        if challenge is not None:args.append('-signetchallenge='+challenge.hex())
        process=subprocess.Popen(args,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        try:
            end=time.monotonic()+20
            while True:
                result=subprocess.run([str(BIN/'mercatura-cli'),'-signet','-datadir='+directory,
                    '-rpcport='+str(port),'getblockcount'],capture_output=True,timeout=5)
                if result.returncode==0:break
                if process.poll() is not None or time.monotonic()>end:raise RuntimeError('temporary signet startup failed')
                time.sleep(.1)
            yield port,CookieCredentials(Path(directory)/'signet/.cookie')
        finally:
            if process.poll() is None:
                process.terminate()
                try:process.wait(timeout=15)
                except subprocess.TimeoutExpired:process.kill();process.wait(timeout=5)


def main():
    default=network_parameters('signet');custom=replace(default,signet_challenge=b'\x51')
    with signet_node() as (port,credentials):
        with RPCClient(Endpoint(default,port=port),credentials,maximum_retries=0) as client:
            assert client.call('getblockcount')==0 and client.state==ConnectionState.READY
        with RPCClient(Endpoint(custom,port=port),credentials,maximum_retries=0) as client:
            try:client.call('getblockcount')
            except CompatibilityError:pass
            else:raise AssertionError('custom profile accepted default node')
    with signet_node(b'\x51') as (port,credentials):
        with RPCClient(Endpoint(custom,port=port),credentials,maximum_retries=0) as client:
            assert client.call('getblockcount')==0 and client.state==ConnectionState.READY
        for profile in (default,replace(default,signet_challenge=b'\x52')):
            with RPCClient(Endpoint(profile,port=port),credentials,maximum_retries=0) as client:
                try:client.call('getblockcount')
                except CompatibilityError:pass
                else:raise AssertionError('wrong expected signet challenge accepted')
    print('PASS: 5 default/custom signet identity scenarios; temporary nodes and datadirs cleaned')


if __name__=='__main__':main()
