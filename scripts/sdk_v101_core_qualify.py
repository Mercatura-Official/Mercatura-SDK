#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Local-only v1.0.1 regression against the final Core v1.0.5 Linux package.

Creates a fresh owned regtest. Never connects to an existing node. Mining stays
local; do not invoke this script on hosted CI. Keep the output directory private.
"""
import argparse
from dataclasses import replace
from decimal import Decimal
import hashlib
import json
import os
from pathlib import Path
import socket
import subprocess
import time

from mercatura.addresses import Address
from mercatura.amounts import Amount, FeeLimits, FeeRate
from mercatura.errors import CoreRPCError
from mercatura.network import network_parameters
from mercatura.rpc import CookieCredentials, Endpoint, RPCClient
from mercatura.rpc.methods import TypedRPC, Capability
from mercatura.transactions import SubmissionJournal, TransactionClient, TransactionOutput, TransactionState
from mercatura.wallet import WalletClient

CORE_COMMIT = 'd5fdf07a8d4e984533f267ae2212fe5a034e7919'
DAEMON_SHA256 = '82ff0252ed822cbf270596ced7915882253b98867d46b259253828f8c12dcb9b'
CLI_SHA256 = 'c075a061cd441fb3b339cffe40937de75b63638735d646f2148ef8d463697fd7'
ROOT = Path(__file__).resolve().parents[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--core-bin', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--node', type=Path, required=True)
    parser.add_argument('--go', type=Path, required=True)
    args = parser.parse_args()
    binaries = args.core_bin.resolve()
    for name, expected in [('mercaturad', DAEMON_SHA256), ('mercatura-cli', CLI_SHA256)]:
        if hashlib.sha256((binaries / name).read_bytes()).hexdigest() != expected:
            raise ValueError('Final Core package identity mismatch: ' + name)
    out = args.output.resolve()
    out.mkdir(mode=0o700)
    data = out / 'node'
    data.mkdir(mode=0o700)
    with socket.socket() as guard:
        guard.bind(('127.0.0.1', 0))
        port = guard.getsockname()[1]
    cookie = data / 'regtest/.cookie'
    process = None
    checks = []
    network = replace(network_parameters('regtest'), mercaweave_height=0)

    def cli(method, params=None, wallet=False):
        cmd = [str(binaries / 'mercatura-cli'), '-regtest', f'-datadir={data}', f'-rpcport={port}']
        if wallet:
            cmd += ['-rpcwallet=qualification']
        cmd += [method, *[json.dumps(v) if not isinstance(v, str) else v for v in (params or [])]]
        text = subprocess.check_output(cmd, timeout=180, text=True, stderr=subprocess.PIPE)
        try:
            return json.loads(text, parse_float=Decimal)
        except json.JSONDecodeError:
            return text.strip()

    def stop():
        nonlocal process
        if process is not None and process.poll() is None:
            try:
                cli('stop')
                process.wait(timeout=30)
            finally:
                if process.poll() is None:
                    process.terminate()
                    process.wait(timeout=15)

    def start(private):
        nonlocal process
        log = (out / ('private.log' if private else 'public.log')).open('xb')
        process = subprocess.Popen([str(binaries / 'mercaturad'), '-regtest', f'-datadir={data}',
            '-server=1', '-listen=0', *(['-maxconnections=0'] if private else ['-connect=0']), '-dnsseed=0', '-fixedseeds=0', '-discover=0',
            '-listenonion=0', '-natpmp=0', '-networkactive=0', '-onion=127.0.0.1:1',
            '-rpcbind=127.0.0.1', f'-rpcport={port}', '-mercaweaveheight=0', '-keypool=5',
            '-par=2', '-privatebroadcast=' + str(int(private)), '-printtoconsole=1'],
            stdout=log, stderr=subprocess.STDOUT)
        log.close()
        for _ in range(300):
            if process.poll() is not None:
                raise RuntimeError('Owned Core exited during startup')
            if cookie.exists():
                try:
                    if cli('getblockchaininfo')['chain'] == 'regtest':
                        return
                except subprocess.CalledProcessError:
                    pass
            time.sleep(.1)
        raise RuntimeError('Owned Core startup timed out')

    def connect():
        return RPCClient(Endpoint(network, port=port), CookieCredentials(cookie), maximum_retries=0)

    def probes(stage):
        config = {'port': port, 'cookie': str(cookie), 'wallet': 'qualification',
                  'height': cli('getblockcount'), 'private': stage == 'private', 'raw': signed_raw}
        path = out / (stage + '-config.json')
        path.write_text(json.dumps(config) + '\n')
        path.chmod(0o600)
        env = {**os.environ, 'GOTOOLCHAIN': 'local', 'GOPROXY': 'off', 'GOSUMDB': 'off', 'GOWORK': 'off'}
        commands = [('typescript', [str(args.node.resolve()), str(ROOT / 'scripts/sdk_v101_core_probe.mjs'), str(path)]),
                    ('go', [str(args.go.resolve()), 'run', str(ROOT / 'scripts/sdk_v101_core_probe.go'), str(path)])]
        for language, cmd in commands:
            with (out / (stage + '-' + language + '.log')).open('xb') as log:
                subprocess.run(cmd, cwd=ROOT / 'sdk/go', env=env, stdout=log, stderr=subprocess.STDOUT,
                               check=True, timeout=180)
            checks.append(stage + '-' + language)

    try:
        start(False)
        cli('createwallet', ['qualification'])
        mine = cli('getnewaddress', wallet=True)
        cli('generatetoaddress', [99, mine])
        with connect() as rpc, rpc.for_wallet('qualification') as wallet, SubmissionJournal(out / 'journal.sqlite') as journal:
            typed = TypedRPC(rpc)
            assert typed.network_info().version == 10005
            for method in ['getprivatebroadcastinfo', 'listtransactions', 'createrawtransaction', 'createpsbt']:
                assert typed.capability(method) == Capability.AVAILABLE
            checks.append('rpc-version-and-discovery')
            assert not wallet.call('listunspent')
            cli('generatetoaddress', [1, mine])
            coins = wallet.call('listunspent')
            assert len(coins) == 1 and coins[0]['confirmations'] == 100
            checks.append('core-next-block-maturity-99-to-100')
            cli('generatetoaddress', [2, mine])
            dest = Address.parse(cli('getnewaddress', wallet=True), network)
            change = Address.parse(cli('getrawchangeaddress', wallet=True), network)
            outputs = (TransactionOutput(dest, Amount(100)), TransactionOutput(dest, Amount(200)))
            tx = TransactionClient(wallet, journal)
            duplicate = [{dest.text: '1.00'}, {dest.text: '2.00'}]
            raw = cli('createrawtransaction', [[], duplicate])
            assert [o['value'] for o in cli('decoderawtransaction', [raw])['vout']] == [Decimal('1.00'), Decimal('2.00')]
            assert cli('decodepsbt', [cli('createpsbt', [[], duplicate])])['tx']['vout'][1]['value'] == Decimal('2.00')
            limits = FeeLimits(Amount(10000), FeeRate(10, 1))
            rate = FeeRate(1, 1000)
            raw = tx.construct_ordered((), outputs)
            funded = tx.fund(raw, change=change, rate=rate, limits=limits,
                             operation_id='fund', authorize=True, add_inputs=True, change_position=2)
            signed = tx.sign(funded.transaction.raw, limits=limits, operation_id='sign', authorize=True)
            assert signed.complete and tx.test_acceptance(signed.transaction.raw, limits=limits)['allowed']
            assert [(o.amount.units, o.script) for o in signed.transaction.outputs[:2]] == [(100, dest.script_pub_key), (200, dest.script_pub_key)]
            signed_raw = signed.transaction.raw
            first = tx.broadcast(signed_raw, limits=limits, operation_id='broadcast', authorize=True)
            assert tx.reconcile('broadcast') == TransactionState.MEMPOOL_OBSERVED
            cli('generatetoaddress', [1, mine])
            assert tx.reconcile('broadcast') == TransactionState.CONFIRMED
            checks.append('mldsa-raw-repeated-destination-sign-broadcast-reconcile')
            funded_psbt = tx.fund(tx.construct_ordered((), outputs), change=change, rate=rate, limits=limits,
                                  operation_id='psbt-fund', authorize=True, add_inputs=True)
            psbt = tx.psbt_convert(funded_psbt.transaction.raw, limits=limits,
                                   operation_id='psbt-convert', authorize=True)
            processed = tx.psbt_process(psbt.psbt, limits=limits, operation_id='psbt-sign', authorize=True)
            final = tx.psbt_finalize(processed.psbt)
            assert final.complete and tx.test_acceptance(final.transaction.raw, limits=limits)['allowed']
            checks.append('mldsa-psbt-sign-finalize-accept')
            wc = WalletClient(wallet, journal)
            full = wc.history(count=1000)
            # Core pages are chronological within newest-first selected windows.
            pages = []
            for offset in range(0, len(full), 7):
                pages = list(wc.history(count=7, skip=offset)) + pages
            assert [dict(v.additional_fields) for v in pages] == [dict(v.additional_fields) for v in full]
            assert wc.info().additional_fields['accounting_complete'] is True
            assert wc.balances().confirmed is not None
            checks.append('wallet-history-pages-and-authoritative-accounting')
            assert not typed.private_broadcast_info().transactions
        probes('public')
        stop()
        start(True)
        cli('loadwallet', ['qualification'])
        with connect() as rpc, rpc.for_wallet('qualification') as wallet, SubmissionJournal(out / 'private-journal.sqlite') as journal:
            tx = TransactionClient(wallet, journal)
            raws = []
            # Explicit inputs avoid two private transactions spending the same coin.
            from mercatura.blockchain.utxo import OutPoint
            from mercatura.transactions import TransactionInput
            eligible = [coin for coin in wallet.call('listunspent') if coin['amount'] >= Decimal('10.00') and coin['confirmations'] >= 100]
            assert len(eligible) >= 2
            for i, coin in enumerate(eligible[:2]):
                inputs = (TransactionInput(OutPoint(coin['txid'], coin['vout'])),)
                raw = tx.construct_ordered(inputs, outputs)
                funded = tx.fund(raw, change=change, rate=rate, limits=limits,
                                 operation_id=f'private-fund-{i}', authorize=True, change_position=2)
                signed = tx.sign(funded.transaction.raw, limits=limits, operation_id=f'private-sign-{i}', authorize=True)
                tx.broadcast(signed.transaction.raw, limits=limits, operation_id=f'private-send-{i}', authorize=True)
                raws.append(signed.transaction.raw)
            assert len(raws) == 2
            typed = TypedRPC(rpc)
            first = typed.private_broadcast_info(limit=1)
            assert len(first.transactions) == 1 and first.next_cursor
            second = typed.private_broadcast_info(limit=1, cursor=first.next_cursor)
            assert len(second.transactions) == 1 and not second.next_cursor
            assert first.transactions[0].txid != second.transactions[0].txid
            assert all(v.status in ('queued', 'in_flight', 'waiting', 'exhausted') for v in (*first.transactions, *second.transactions))
            checks.append('private-broadcast-two-pages-no-mempool-inference')
            signed_raw = raws[0]
            probes('private')
            cli('abortprivatebroadcast', [first.transactions[0].txid])
            try:
                typed.private_broadcast_info(limit=1, cursor=first.next_cursor)
            except CoreRPCError as error:
                assert error.core_rpc_code == -8
            else:
                raise AssertionError('stale cursor unexpectedly accepted')
            checks.append('private-expired-cursor-fails-closed')
        result = {'status': 'PASS', 'core_commit': CORE_COMMIT, 'daemon_sha256': DAEMON_SHA256,
                  'checks': checks, 'network': 'isolated-regtest', 'external_connections': False,
                  'mining': 'local only', 'height': cli('getblockcount')}
        (out / 'RESULT.json').write_text(json.dumps(result, indent=2) + '\n')
        print(json.dumps(result, indent=2))
    finally:
        stop()
        (out / 'TEARDOWN.json').write_text(json.dumps({'owned_pid': process.pid if process else None,
            'stopped': process is None or process.poll() is not None}) + '\n')


if __name__ == '__main__':
    main()
