#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Run documented examples against installed, isolated candidate packages."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import secrets
import shutil
import socket
import subprocess
import tarfile
import time

ROOT = Path(__file__).resolve().parents[1]
MODULE = 'git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def qualify(args):
    out = args.output.resolve()
    out.mkdir(parents=True)
    artifacts = args.artifacts.resolve()
    version = json.loads((artifacts.parent / 'ARTIFACTS.json').read_text())['build_version']
    python = args.python.absolute()
    node = args.node.resolve()
    go = args.go.resolve()
    environment = {**os.environ, 'GOTOOLCHAIN': 'local', 'GOPROXY': 'off', 'GOSUMDB': 'off',
                   'GOWORK': 'off', 'PIP_NO_INDEX': '1', 'PIP_DISABLE_PIP_VERSION_CHECK': '1',
                   'NPM_CONFIG_USERCONFIG': '/dev/null'}
    environment.pop('PYTHONPATH', None)
    environment.pop('PYTHONHOME', None)
    recorded = {}

    def run(name, command, *, cwd=out, extra=None):
        path = out / (name + '.log')
        with path.open('xb') as log:
            subprocess.run(command, cwd=cwd, env={**environment, **(extra or {})},
                           stdout=log, stderr=subprocess.STDOUT, timeout=120, check=True)
        recorded[name] = sha(path)

    wheel, = artifacts.glob('*.whl')
    run('python-venv', [python, '-m', 'venv', '--without-pip', out / 'venv'])
    interpreter = out / 'venv/bin/python'
    site, = (out / 'venv/lib').glob('python*/site-packages')
    run('python-install', [python, '-m', 'pip', 'install', '--no-index', '--no-deps',
                           '--target', site, wheel])
    run('python-import', [interpreter, '-I', '-c',
        'from mercatura.amounts import Amount; '
        'import importlib.metadata,mercatura,pathlib,sys; '
        'assert pathlib.Path(mercatura.__file__).is_relative_to(sys.prefix); '
        'assert Amount.parse("1.23").units == 123; '
        'assert mercatura.__version__ == importlib.metadata.version("mercatura-sdk") == sys.argv[1]',
        version.replace('-dev', '.dev0')])
    library = args.native_prefix.resolve() / 'lib/libmercatura.so'
    for name in ('python_independent_offline', 'python_independent_wallet',
                 'python_mercaweave_wallet', 'python_merchant_checkout', 'python_exchange_workflow'):
        run(name, [interpreter, '-I', ROOT / 'examples' / (name + '.py')],
            extra={'SDK6_NATIVE_LIBRARY': str(library), 'SDK7_NATIVE_LIBRARY': str(library)})

    npm_dir = out / 'node-app'
    npm_dir.mkdir()
    (npm_dir / 'package.json').write_text('{"private":true,"type":"module"}\n')
    tgz, = artifacts.glob('*.tgz')
    node_path = {'PATH': str(node.parent) + ':' + environment['PATH']}
    run('npm-install', [node.parent / 'npm', 'install', '--offline', '--ignore-scripts',
                       '--omit=dev', '--no-audit', '--no-fund', tgz], cwd=npm_dir, extra=node_path)
    for name in ('rpc-readonly', 'exact-transaction', 'exchange-policy', 'merchant-policy', 'webhook-auth'):
        script = npm_dir / (name + '.mjs')
        shutil.copyfile(ROOT / 'examples/typescript' / script.name, script)
        run('node-' + name, [node, script], cwd=npm_dir, extra={'PATH': '/nonexistent'})
    for mode, expression in (
        ('module', 'import {Amount,SDK_VERSION} from "@mercatura/sdk";'),
        ('commonjs', 'const {Amount,SDK_VERSION}=require("@mercatura/sdk");'),
    ):
        run('node-' + mode, [node, '--input-type=' + mode, '-e',
            expression + 'if(new Amount(9007199254740993n).units!==9007199254740993n || SDK_VERSION !== process.argv[1])throw Error("identity or amount");',
            version],
            cwd=npm_dir, extra={'PATH': '/nonexistent'})
    addon = npm_dir / 'node_modules/@mercatura/sdk/dist/native/mercatura.node'
    run('node-native-addon', [node, '--input-type=module', '-e',
        'import {NativeLibrary} from "@mercatura/sdk"; '
        'const lib=await NativeLibrary.load({addonPath:process.argv[1],libraryPath:process.argv[2]}); '
        'try { if ((await lib.sha256(new Uint8Array())).length !== 32) throw Error("hash"); } '
        'finally { lib.close(); }', addon, library], cwd=npm_dir, extra={'PATH': '/nonexistent'})
    if args.typescript_compiler:
        typed = npm_dir / 'wallet-workflows.mts'
        shutil.copyfile(ROOT / 'examples/typescript/wallet-workflows.mts', typed)
        run('typescript-wallet-signatures', [node, args.typescript_compiler.resolve(), '--noEmit',
            '--target', 'ES2022', '--module', 'Node16', '--strict', '--skipLibCheck', typed], cwd=npm_dir)

    module_tar, = artifacts.glob('mercatura-go-*.tar.gz')
    with tarfile.open(module_tar) as archive:
        archive.extractall(out, filter='data')
    module, = [p for p in out.glob('mercatura-go-*') if p.is_dir()]
    application = out / 'go-app'
    application.mkdir()
    (application / 'go.mod').write_text(
        f'module example.local/mercatura-app\n\ngo 1.25.0\n\nrequire {MODULE} v0.0.0\n'
        f'\nreplace {MODULE} => ../{module.name}\n')
    shutil.copyfile(module / 'examples/first-rpc/main.go', application / 'main.go')
    (application / 'version_test.go').write_text(
        f'package main\nimport ("testing"; sdk "{MODULE}")\n'
        f'func TestVersion(t *testing.T) {{ if sdk.Version != "{version}" '
        '{ t.Fatalf("unexpected SDK version: %s", sdk.Version) } }\n')
    run('go-consumer-version', [go, 'test', '-count=1', '.'], cwd=application,
        extra={'CGO_ENABLED': '0'})
    run('go-consumer-build', [go, 'build', '-o', out / 'first-rpc', '.'],
        cwd=application, extra={'CGO_ENABLED': '0'})
    run('go-consumer', [out / 'first-rpc'], extra={'PATH': '/nonexistent'})
    for name in ('exchange', 'merchant', 'independent-wallet', 'mercaweave', 'psbt', 'notifications'):
        run('go-' + name + '-build', [go, 'build', '-o', out / ('go-' + name), './examples/' + name],
            cwd=module, extra={'CGO_ENABLED': '1'})
        arguments = [out / ('go-' + name)]
        run_env = {'PATH': '/nonexistent'}
        if name in ('independent-wallet', 'mercaweave'):
            directory = out / ('owned-' + name)
            directory.mkdir(mode=0o700)
            arguments.extend(['-directory', directory, '-library', library])
            if version.endswith('-dev'):
                arguments.extend(['-library-sha256', sha(library)])
            run_env['SDK_EXAMPLE_PASSWORD'] = secrets.token_urlsafe(32)
        run('go-' + name, arguments, extra=run_env)

    run('native-consumer-build', ['/usr/bin/gcc', '-std=c99', '-Wall', '-Wextra', '-Werror',
        '-I' + str(args.native_prefix.resolve() / 'include'), ROOT / 'native/examples/consumer.c',
        '-L' + str(library.parent), '-lmercatura', '-o', out / 'native-consumer'])
    run('native-consumer', [out / 'native-consumer'], extra={'LD_LIBRARY_PATH': str(library.parent)})
    if args.core:
        owned_reads(args.core.resolve(), out, interpreter, node, npm_dir, run, recorded, args.core_reference)
    result = {'status': 'PASS', 'artifacts': {p.name: sha(p) for p in sorted(artifacts.iterdir())},
              'build_version': version, 'example_log_sha256': recorded, 'read_only_core': args.core is not None}
    (out / 'RESULT.json').write_text(json.dumps(result, indent=2) + '\n')


def owned_reads(binary, out, interpreter, node, npm_dir, run, recorded, core_reference=None):
    baseline = json.loads((core_reference or ROOT / 'specifications/CORE_COMPATIBILITY_BASELINE.json').read_text())
    if sha(binary) != baseline['binaries']['mercaturad']['sha256']:
        raise ValueError('Core binary differs from the approved regtest reference')
    fixture = out / 'owned-regtest'
    fixture.mkdir(mode=0o700)
    with socket.socket() as socket_reservation:
        socket_reservation.bind(('127.0.0.1', 0))
        port = socket_reservation.getsockname()[1]
    cookie = fixture / 'regtest/.cookie'
    path = out / 'owned-regtest.log'
    with path.open('xb') as log:
        process = subprocess.Popen([binary, f'-datadir={fixture}', '-regtest', '-disablewallet',
            '-listen=0', '-connect=0', '-dnsseed=0', '-discover=0', '-server',
            '-rpcbind=127.0.0.1', '-rpcallowip=127.0.0.1', f'-rpcport={port}',
            '-mercaweaveheight=0', '-printtoconsole'], stdout=log, stderr=subprocess.STDOUT)
        try:
            deadline = time.monotonic() + 15
            while not cookie.is_file() or 'Done loading' not in path.read_text():
                if process.poll() is not None or time.monotonic() >= deadline:
                    raise RuntimeError('Owned regtest failed to start')
                time.sleep(.1)
            run('python-owned-read', [interpreter, '-I', ROOT / 'examples/python_regtest_read.py',
                                      '--rpc-port', str(port), '--cookie', cookie])
            run('node-owned-read', [node, npm_dir / 'rpc-readonly.mjs', '--execute'],
                cwd=npm_dir, extra={'MCA_EXAMPLE_REGTEST_PORT': str(port),
                                    'MCA_EXAMPLE_REGTEST_COOKIE': str(cookie)})
            run('go-owned-read', [out / 'first-rpc', '-read', '-port', str(port), '-cookie', cookie,
                                  '-mercaweave-height', '0'])
        finally:
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=15)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait(timeout=5)
            (out / 'OWNED_CORE.json').write_text(json.dumps({
                'core_binary_sha256': sha(binary), 'process_exit': process.returncode,
                'stopped': True, 'wallets_disabled': True, 'mined_blocks': 0,
            }, indent=2) + '\n')
        if process.returncode != 0:
            raise RuntimeError('Owned regtest did not shut down cleanly')
    recorded['owned-core'] = sha(out / 'OWNED_CORE.json')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('artifacts', 'output', 'native-prefix', 'python', 'node', 'go'):
        parser.add_argument('--' + name, required=True, type=Path)
    parser.add_argument('--core', type=Path)
    parser.add_argument('--core-reference', type=Path, help='Explicit reviewed binary reference; defaults to the historical baseline')
    parser.add_argument('--typescript-compiler', type=Path)
    qualify(parser.parse_args())
