#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Owned reusable Linux regtest fixture. Stops only its own Popen; never user nodes."""
from contextlib import contextmanager
from dataclasses import replace
import fcntl
import hashlib
import json
import os
from pathlib import Path
import socket
import stat
import subprocess
import tempfile
import time
import uuid
from sdk_core_model_qualify import BIN,ROOT
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient,Endpoint,CookieCredentials


@contextmanager
def core_fixture(root=None,*,mercaweave_height=None):
    if mercaweave_height is not None and (type(mercaweave_height) is not int or mercaweave_height!=0):raise RuntimeError('unqualified fixture activation profile')
    if root is None:
        root=Path(tempfile.mkdtemp(prefix='mercatura-sdk6-wallet-live-'))
        owner=dict(schema_version=1,owner='SDK6_LOCAL_QUALIFICATION',workspace=str(ROOT.resolve()),core_commit='a2e485bfa85c621a9dbace3e6a587544ac3fafdd',nonce=str(uuid.uuid4()),mercaweave_height=mercaweave_height)
        (root/'owner.json').write_text(json.dumps(owner,sort_keys=True)+'\n');(root/'node').mkdir(mode=0o700)
    else:root=Path(root)
    if root.parent!=Path('/tmp') or not root.name.startswith('mercatura-sdk6-wallet-live-') or root.resolve()!=root:raise RuntimeError('owned fixture path rejected')
    metadata=root.lstat()
    if not stat.S_ISDIR(metadata.st_mode) or metadata.st_uid!=os.getuid() or stat.S_IMODE(metadata.st_mode)&0o077:raise RuntimeError('owned fixture permissions rejected')
    marker=root/'owner.json'
    if marker.is_symlink() or marker.stat().st_size>4096:raise RuntimeError('owned fixture marker rejected')
    owner=json.loads(marker.read_text())
    if owner.get('owner')!='SDK6_LOCAL_QUALIFICATION' or owner.get('workspace')!=str(ROOT.resolve()) or owner.get('core_commit')!='a2e485bfa85c621a9dbace3e6a587544ac3fafdd':raise RuntimeError('owned fixture identity rejected')
    if str(uuid.UUID(owner['nonce']))!=owner['nonce']:raise RuntimeError('owned fixture nonce rejected')
    if owner.get('mercaweave_height')!=mercaweave_height:raise RuntimeError('fixture activation profile mismatch')
    datadir=root/'node'
    if datadir.is_symlink() or not datadir.is_dir():raise RuntimeError('owned datadir rejected')
    lock_fd=os.open(root/'qualification.lock',os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
    process=None
    try:
        fcntl.flock(lock_fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        baseline=json.loads((ROOT/'specifications/CORE_COMPATIBILITY_BASELINE.json').read_text())
        for name in ('mercaturad','mercatura-cli'):
            if hashlib.sha256((BIN/name).read_bytes()).hexdigest()!=baseline['binaries'][name]['sha256']:raise RuntimeError('pinned Core binary rejected')
        with socket.socket() as probe:probe.bind(('127.0.0.1',0));port=probe.getsockname()[1]
        process=subprocess.Popen([str(BIN/'mercaturad'),'-regtest','-datadir='+str(datadir),'-server','-listen=0','-connect=0','-dnsseed=0','-rpcbind=127.0.0.1','-rpcallowip=127.0.0.1','-rpcport='+str(port),'-txindex=1','-printtoconsole=0']+([] if mercaweave_height is None else ['-mercaweaveheight=0']),stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        run=dict(state='RUNNING',pid=process.pid,port=port,owner_nonce=owner['nonce']);(root/'process.json').write_text(json.dumps(run)+'\n')
        def cli(*args,rpc_timeout=15):
            result=subprocess.run([str(BIN/'mercatura-cli'),'-regtest','-datadir='+str(datadir),'-rpcport='+str(port),*args],capture_output=True,text=True,timeout=rpc_timeout)
            if result.returncode:raise RuntimeError('owned fixture RPC failed: '+args[0])
            if not result.stdout.strip():return None
            try:return json.loads(result.stdout)
            except json.JSONDecodeError:return result.stdout.strip()
        deadline=time.monotonic()+30;cookie=datadir/'regtest/.cookie'
        while True:
            if process.poll() is not None or time.monotonic()>deadline:raise RuntimeError('owned fixture startup failed')
            if cookie.is_file():
                try:cli('getblockcount');break
                except RuntimeError:pass
            time.sleep(.1)
        with RPCClient(Endpoint(replace(network_parameters('regtest'),mercaweave_height=mercaweave_height),port=port),CookieCredentials(cookie),maximum_retries=0) as rpc:
            rpc.call('getblockcount')
            yield root,rpc,cli
    finally:
        if process is not None:
            if process.poll() is None:
                process.terminate()
                try:process.wait(timeout=15)
                except subprocess.TimeoutExpired:process.kill();process.wait(timeout=5)
            (root/'process.json').write_text(json.dumps(dict(state='STOPPED',pid=process.pid,exit_code=process.returncode,owner_nonce=owner['nonce']))+'\n')
        os.close(lock_fd)
