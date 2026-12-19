#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Persistent, owned SDK8 regtest fixture; never opens a user's node or wallet.

The fixed endpoint survives restarts so SDK4 source bindings stay valid. Only the
Popen created by this invocation is stopped. A still-running previous invocation
requires explicit local reconciliation; it is never silently adopted or killed.
"""
from contextlib import contextmanager
from dataclasses import replace
from decimal import Decimal
import fcntl
import hashlib
import json
import os
from pathlib import Path
import socket
import stat
import subprocess
import time
import uuid
from sdk_core_model_qualify import BIN, ROOT
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient, Endpoint, CookieCredentials

BASE = ROOT / '.qualification/sdk8/fixtures'
CORE = 'a2e485bfa85c621a9dbace3e6a587544ac3fafdd'


def durable(path, value):
    """Replace and fsync a private JSON checkpoint and its directory."""
    temporary = path.with_name(path.name + '.writing-' + str(uuid.uuid4()))
    descriptor = os.open(temporary, os.O_CREAT | os.O_EXCL | os.O_WRONLY | os.O_NOFOLLOW, 0o600)
    try:
        with os.fdopen(descriptor, 'wb') as stream:
            stream.write(json.dumps(value, sort_keys=True, indent=2, allow_nan=False).encode() + b'\n')
            stream.flush(); os.fsync(stream.fileno())
        os.replace(temporary, path)
        parent = os.open(path.parent, os.O_RDONLY | os.O_DIRECTORY)
        try: os.fsync(parent)
        finally: os.close(parent)
    finally:
        temporary.unlink(missing_ok=True)


def private_directory(path):
    meta = path.lstat()
    if (path.resolve() != path or not stat.S_ISDIR(meta.st_mode)
            or meta.st_uid != os.getuid() or stat.S_IMODE(meta.st_mode) & 0o077):
        raise RuntimeError('SDK8 fixture directory identity or permissions rejected')


@contextmanager
def core_fixture(name='merchant-main'):
    if name not in ('merchant-main','merchant-cold'): raise RuntimeError('unknown SDK8 fixture')
    BASE.mkdir(mode=0o700, exist_ok=True); private_directory(BASE)
    root = BASE / name
    if not root.exists():
        root.mkdir(mode=0o700)
        with socket.socket() as probe:
            probe.bind(('127.0.0.1', 0)); port = probe.getsockname()[1]
        durable(root / 'owner.json', dict(schema_version=1, owner='SDK8_LOCAL_QUALIFICATION',
                workspace=str(ROOT.resolve()), core_commit=CORE, nonce=str(uuid.uuid4()),
                rpc_port=port, mercaweave_height=0))
        (root / 'node').mkdir(mode=0o700)
    private_directory(root); private_directory(root / 'node')
    marker = root / 'owner.json'
    meta = marker.lstat()
    if not stat.S_ISREG(meta.st_mode) or meta.st_uid != os.getuid() or meta.st_mode & 0o077 or meta.st_size > 4096:
        raise RuntimeError('SDK8 fixture marker rejected')
    owner = json.loads(marker.read_text())
    if (owner.get('schema_version') != 1 or owner.get('owner') != 'SDK8_LOCAL_QUALIFICATION'
            or owner.get('workspace') != str(ROOT.resolve()) or owner.get('core_commit') != CORE
            or owner.get('mercaweave_height') != 0 or type(owner.get('rpc_port')) is not int
            or not 1024 <= owner['rpc_port'] <= 65535 or str(uuid.UUID(owner['nonce'])) != owner['nonce']):
        raise RuntimeError('SDK8 fixture identity rejected')
    descriptor = os.open(root / 'qualification.lock', os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
    process = None
    try:
        fcntl.flock(descriptor, fcntl.LOCK_EX | fcntl.LOCK_NB)
        prior = root / 'process.json'
        if prior.exists():
            if prior.is_symlink() or prior.stat().st_size > 4096: raise RuntimeError('process record rejected')
            previous = json.loads(prior.read_text())
            if previous.get('state') == 'RUNNING':
                pid = previous.get('pid')
                if type(pid) is not int or pid < 2: raise RuntimeError('previous process record rejected')
                try: os.kill(pid, 0)
                except ProcessLookupError: pass
                else: raise RuntimeError('previous SDK8 PID still exists; reconcile its exact datadir and ownership before restart')
        baseline = json.loads((ROOT / 'specifications/CORE_COMPATIBILITY_BASELINE.json').read_text())
        for binary in ('mercaturad', 'mercatura-cli'):
            if hashlib.sha256((BIN / binary).read_bytes()).hexdigest() != baseline['binaries'][binary]['sha256']:
                raise RuntimeError('pinned Core binary rejected')
        port = owner['rpc_port']; datadir = root / 'node'
        process = subprocess.Popen([str(BIN / 'mercaturad'), '-regtest', '-datadir=' + str(datadir),
                '-server', '-listen=0', '-connect=0', '-dnsseed=0', '-rpcbind=127.0.0.1',
                '-rpcallowip=127.0.0.1', '-rpcport=' + str(port), '-txindex=1',
                '-printtoconsole=0', '-mercaweaveheight=0'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        durable(root / 'process.json', dict(state='RUNNING', pid=process.pid, port=port, owner_nonce=owner['nonce']))

        def cli(*args, rpc_timeout=30):
            result = subprocess.run([str(BIN / 'mercatura-cli'), '-regtest', '-datadir=' + str(datadir),
                    '-rpcport=' + str(port), *args], capture_output=True, text=True, timeout=rpc_timeout)
            if result.returncode: raise RuntimeError('SDK8 owned fixture RPC failed: ' + str(args[0]))
            if not result.stdout.strip(): return None
            try: return json.loads(result.stdout, parse_float=Decimal)
            except json.JSONDecodeError: return result.stdout.strip()

        deadline = time.monotonic() + 30; cookie = datadir / 'regtest/.cookie'
        while True:
            if process.poll() is not None or time.monotonic() > deadline: raise RuntimeError('owned Core startup failed')
            if cookie.is_file():
                try: cli('getblockcount'); break
                except RuntimeError: pass
            time.sleep(.1)
        network = replace(network_parameters('regtest'), mercaweave_height=0)
        with RPCClient(Endpoint(network, port=port), CookieCredentials(cookie), maximum_retries=0) as rpc:
            rpc.call('getblockcount')
            yield root, rpc, cli
    finally:
        if process is not None:
            if process.poll() is None:
                process.terminate()
                try: process.wait(timeout=15)
                except subprocess.TimeoutExpired: process.kill(); process.wait(timeout=5)
            durable(root / 'process.json', dict(state='STOPPED', pid=process.pid, exit_code=process.returncode, owner_nonce=owner['nonce']))
        os.close(descriptor)
