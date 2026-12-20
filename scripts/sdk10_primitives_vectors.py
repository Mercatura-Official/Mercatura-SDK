#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only accepted Python vector producer; never opens custody or RPC."""
import dataclasses,json,hashlib
from pathlib import Path
from mercatura.network import network_parameters
from mercatura.addresses import Address
root=Path(__file__).resolve().parents[1]
cases=[]
for name in ['mainnet','testnet','regtest','signet']:
 n=network_parameters(name)
 options=[n]
 if name=='signet':options += [dataclasses.replace(n,signet_challenge=bytes([0x51])*size) for size in [1,252,253,1025]]
 for n in options:
  cases.append(dict(network=name,challenge=n.signet_challenge.hex()if n.signet_challenge is not None else None,genesis=n.genesis_hash,genesis_bytes=n.genesis_bytes.hex(),rpc_chain=n.rpc_chain,rpc_port=n.rpc_port,p2p_port=n.p2p_port,hrp=n.bech32_hrp,message_start=n.message_start.hex(),expected_challenge=(n.expected_signet_challenge or b'').hex(),capacity=[dict(height=str(h),capacity=str(n.capacity_bytes(h)),activation={k:n.activation(k,h)for k in ['mercahash_v2','mercaweave','witness_resource']})for h in [0,7999,8000,16999,17000,22999,23000,1051199,1051200,2102400,9223372036854775807]],addresses=[dict(version=v,program=program.hex(),text=Address(n,v,program).text,script=Address(n,v,program).script_pub_key.hex())for v in [2,3]for program in [bytes(32),bytes(range(32)),bytes([255])*32]]))
p=root/'sdk/go/network/testdata/interop.json';p.parent.mkdir(parents=True,exist_ok=True);p.write_text(json.dumps(cases,indent=2)+'\n')
print(f'PASS accepted Python producer: {len(cases)} network configurations/{sum(len(c["capacity"])for c in cases)} capacity and activation observations/{sum(len(c["addresses"])for c in cases)} addresses; sha256 {hashlib.sha256(p.read_bytes()).hexdigest()}')
