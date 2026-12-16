#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Qualify typed RPC models on a temporary isolated pinned Core instance."""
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
from mercatura.rpc import (RPCClient, Endpoint, CookieCredentials, TypedRPC,
                          BlockHashRequest, BlockHeaderRequest, TxOutRequest)

ROOT=Path(__file__).resolve().parents[1]
BIN=ROOT.parent/'mercatura/build-v1.0.4-release/bin'


@contextmanager
def isolated_core(*,maximum_retries=0,mercaweave=False):
    baseline=json.loads((ROOT/'specifications/CORE_COMPATIBILITY_BASELINE.json').read_text())
    for name in ('mercaturad','mercatura-cli'):
        if hashlib.sha256((BIN/name).read_bytes()).hexdigest()!=baseline['binaries'][name]['sha256']:
            raise RuntimeError('pinned Core binary digest mismatch')
    with tempfile.TemporaryDirectory(prefix='mercatura-sdk39-models-') as directory:
        path=Path(directory)
        with socket.socket() as probe:
            probe.bind(('127.0.0.1',0));port=probe.getsockname()[1]
        daemon=subprocess.Popen([str(BIN/'mercaturad'),'-regtest','-datadir='+directory,
            '-server','-listen=0','-connect=0','-dnsseed=0','-rpcbind=127.0.0.1',
            '-rpcallowip=127.0.0.1','-rpcport='+str(port),'-txindex=1','-printtoconsole=0']+
            (['-mercaweaveheight=0'] if mercaweave else []),
            stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        def cli(*args,rpc_timeout=15):
            result=subprocess.run([str(BIN/'mercatura-cli'),'-regtest','-datadir='+directory,
                                   '-rpcport='+str(port),*args],capture_output=True,text=True,timeout=rpc_timeout)
            if result.returncode:raise RuntimeError('isolated Core fixture RPC failed: '+args[0])
            if not result.stdout.strip():return None
            try:return json.loads(result.stdout)
            except json.JSONDecodeError:return result.stdout.strip()
        try:
            cookie=path/'regtest/.cookie'
            deadline=time.monotonic()+20
            while not cookie.is_file():
                if daemon.poll() is not None or time.monotonic()>deadline:raise RuntimeError('isolated Core startup failed')
                time.sleep(.1)
            profile=network_parameters('regtest')
            if mercaweave:profile=replace(profile,mercaweave_height=0)
            with RPCClient(Endpoint(profile,port=port),CookieCredentials(cookie),maximum_retries=maximum_retries) as client:
                while True:
                    try:client.call('getblockcount');break
                    except Exception:
                        if daemon.poll() is not None or time.monotonic()>deadline:raise
                        time.sleep(.1)
                yield client,cli
        finally:
            if daemon.poll() is None:
                daemon.terminate()
                try:daemon.wait(timeout=15)
                except subprocess.TimeoutExpired:daemon.kill();daemon.wait(timeout=5)


def main():
    with isolated_core() as (client,cli):
        typed=TypedRPC(client)
        chain=typed.chain_info();network=typed.network_info()
        genesis=typed.block_hash(BlockHashRequest(0))
        header=typed.block_header(BlockHeaderRequest(genesis))
        if chain.chain!='regtest' or network.version!=10004 or header.height!=0:
            raise RuntimeError('typed Core model qualification failed')
        if typed.tx_out(TxOutRequest('0'*64,0)) is not None:raise RuntimeError('unexpected fixture UTXO')
        # Explicit fixture wallet creation only in this temporary datadir.
        cli('createwallet','sdk39_model_qualification')
        wallet=TypedRPC(client.for_wallet('sdk39_model_qualification')).wallet_info()
        if wallet.wallet_name!='sdk39_model_qualification':raise RuntimeError('wallet scope mismatch')
        address=cli('-rpcwallet=sdk39_model_qualification','getnewaddress')
        blocks=cli('generatetoaddress','1',address)
        block=cli('getblock',blocks[0],'1')
        txid=block['tx'][0]
        transaction=TypedRPC(client.for_wallet('sdk39_model_qualification')).wallet_transaction(txid)
        utxo=typed.tx_out(TxOutRequest(txid,0))
        if transaction.confirmations!=1 or utxo is None:raise RuntimeError('typed mined fixture transaction mismatch')
        import jsonschema
        contracts={r['method']:r for r in json.loads((ROOT/'packaging/python-rpc-methods.json').read_text())}
        for method,params,scope in (('getblockchaininfo',[],client),('getnetworkinfo',[],client),
                                   ('getblockhash',[0],client),('getblockheader',[genesis],client),
                                   ('gettxout',[txid,0],client),('getwalletinfo',[],client.for_wallet('sdk39_model_qualification')),
                                   ('gettransaction',[txid],client.for_wallet('sdk39_model_qualification'))):
            value=scope.call(method,params)
            jsonschema.Draft202012Validator(contracts[method]['result']['schema']).validate(value)
        print('PASS: 8 typed RPC model integrations and 7 result-schema instances against pinned isolated Core; temporary daemon stopped on exit')


if __name__=='__main__':main()
