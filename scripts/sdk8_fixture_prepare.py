#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Prepare one persistent synthetic faucet; retain it for all SDK8 live gates."""
import hashlib
import json
from pathlib import Path
import sys
import time
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / 'sdk/python/src'))
from sdk8_core_fixture import core_fixture, durable


def prepare():
    started = time.monotonic()
    with core_fixture() as (root, rpc, cli):
        checkpoint = root / 'preparation.json'
        state = json.loads(checkpoint.read_text()) if checkpoint.exists() else dict(stage='INITIALIZED', synthetic_funds=True)
        if state['stage'] == 'PREPARED':
            if cli('getblockhash', '101') != state['maturity_block']:
                raise RuntimeError('original mature faucet chain changed; reconcile before reuse')
            print('PASS: original mature SDK8 fixture reused; no mining')
            return
        if state['stage'] not in ('INITIALIZED', 'BEFORE_MINING'):
            raise RuntimeError('unknown fixture stage')
        durable(checkpoint, state)
        expected = ['sdk8-faucet', 'sdk8-merchant-rpc']
        directory = [row['name'] for row in cli('listwalletdir')['wallets']]
        if set(directory) - set(expected): raise RuntimeError('unexpected wallet in owned fixture')
        for name in expected:
            if name not in directory: cli('createwallet', name)
            elif name not in cli('listwallets'): cli('loadwallet', name)
        if 'mining_address' not in state:
            # Label-bound recovery prevents address duplication after interruption.
            labels = cli('-rpcwallet=sdk8-faucet', 'listlabels')
            if 'sdk8-mining' in labels:
                addresses = list(cli('-rpcwallet=sdk8-faucet', 'getaddressesbylabel', 'sdk8-mining'))
                if len(addresses) != 1: raise RuntimeError('ambiguous owned mining address')
                state['mining_address'] = addresses[0]
            else: state['mining_address'] = cli('-rpcwallet=sdk8-faucet', 'getnewaddress', 'sdk8-mining')
        state['stage'] = 'BEFORE_MINING'; durable(checkpoint, state)
        height = cli('getblockcount')
        if not 0 <= height <= 101: raise RuntimeError('unexpected preparation height')
        if height < 101: cli('generatetoaddress', str(101-height), state['mining_address'], rpc_timeout=600)
        first_block = cli('getblockhash', '1'); first = cli('getblock', first_block, '1')['tx'][0]
        output = cli('gettxout', first, '0')
        if output is None or output['confirmations'] != 101 or output['coinbase'] is not True:
            raise RuntimeError('mature fixture coinbase evidence inconsistent')
        state.update(stage='PREPARED', height=101, maturity_block=cli('getblockhash', '101'),
                first_coinbase_txid=first, core_version='1.0.4', mercaweave_height=0,
                seconds=round(time.monotonic()-started,3), node_state_after_context='STOPPED',
                reuse='Same pinned endpoint, chain and wallets; never regenerate after PREPARED')
        durable(checkpoint, state)
    print('PASS: prepared persistent SDK8 101-block synthetic faucet; owned node stopped')


if __name__ == '__main__': prepare()
