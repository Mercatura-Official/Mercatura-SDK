#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Build the approved unsigned SDK candidate into an isolated directory."""
import argparse
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import subprocess
import tarfile
import zipfile

ROOT = Path(__file__).resolve().parents[1]
GO_RUNTIME_METADATA = {'LICENSE', 'README.md', 'go.mod', 'addresses/BECH32_LICENSE.txt',
                       'internal/financialdb/schema.json'}


def git(*args):
    return subprocess.check_output(['git', *args], cwd=ROOT)


def sha(path):
    digest = hashlib.sha256()
    with path.open('rb') as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b''):
            digest.update(block)
    return digest.hexdigest()


def export(revision, destination):
    paths = ['LICENSE', 'VERSION', 'pyproject.toml', 'sdk', 'native',
             'docs/implementation/sdk6/SDK6_WALLET_DEPENDENCY_MANIFEST.json',
             'scripts/sdk_python_wheel_validate.py']
    with tarfile.open(fileobj=io.BytesIO(git('archive', revision, *paths))) as archive:
        archive.extractall(destination, filter='data')


def archive_tree(destination, prefix, entries, epoch):
    with destination.open('xb') as file, gzip.GzipFile(filename='', mode='wb', fileobj=file, mtime=epoch) as content:
        with tarfile.open(fileobj=content, mode='w', format=tarfile.PAX_FORMAT) as archive:
            for name, path in sorted(entries.items()):
                info = archive.gettarinfo(str(path), arcname=f'{prefix}/{name}')
                info.uid = info.gid = 0
                info.uname = info.gname = ''
                info.mtime = epoch
                info.mode = 0o755 if info.issym() else 0o644
                if info.isfile():
                    with path.open('rb') as member:
                        archive.addfile(info, member)
                elif info.issym():
                    archive.addfile(info)
                else:
                    raise ValueError(f'Unsupported package entry {name}')


def native_files(directory):
    return {p.relative_to(directory).as_posix(): p for p in directory.rglob('*')
            if p.is_file() or p.is_symlink()}


def build(args):
    target = args.output.resolve()
    target.mkdir(parents=True)
    source = target / 'source'
    packages = target / 'artifacts'
    logs = target / 'logs'
    source.mkdir()
    packages.mkdir()
    logs.mkdir()
    revision = git('rev-parse', args.revision + '^{commit}').decode().strip()
    export(revision, source)
    epoch = int(git('show', '-s', '--format=%ct', revision))
    version = (source / 'VERSION').read_text().strip()
    temporary = target / 'tmp'
    temporary.mkdir()
    environment = {
        'PATH': str(args.node.resolve().parent) + ':/usr/bin:/bin',
        'LANG': 'C.UTF-8',
        'LC_ALL': 'C.UTF-8',
        'TZ': 'UTC',
        'SOURCE_DATE_EPOCH': str(epoch),
        'PIP_NO_INDEX': '1',
        'PIP_CONFIG_FILE': os.devnull,
        'PIP_DISABLE_PIP_VERSION_CHECK': '1',
        'TMPDIR': str(temporary),
        'NPM_CONFIG_USERCONFIG': '/dev/null',
        'NPM_CONFIG_CACHE': str(args.npm_cache.resolve()),
        'NPM_CONFIG_OFFLINE': 'true',
    }
    commands = {}

    def run(name, command, *, cwd=source, extra=None):
        command = [str(part) for part in command]
        commands[name] = {'argv': command, 'cwd': str(cwd), 'environment': extra or {}}
        (logs / 'BUILD_COMMANDS.json').write_text(json.dumps(commands, indent=2) + '\n')
        with (logs / (name + '.log')).open('xb') as output:
            subprocess.run(command, cwd=cwd, env={**environment, **(extra or {})},
                           stdout=output, stderr=subprocess.STDOUT, check=True, timeout=300)

    python = args.python.absolute()  # Keep the approved virtual environment launcher.
    run('python-builder', [python, '-c', 'import importlib.metadata as m; assert m.version("setuptools") == "84.2.1"'])
    python_source = target / 'python-source'
    # The exported verifier defines both the staged inputs and the exact wheel
    # payload for the selected revision.
    run('python-stage', [python, source / 'scripts/sdk_python_wheel_validate.py',
                         '--stage', python_source])
    run('python-build', [python, '-m', 'pip', 'wheel', '--no-index', '--no-deps',
                         '--no-build-isolation', '--wheel-dir', packages, python_source])
    wheel, = packages.glob('*.whl')
    run('python-verify', [python, source / 'scripts/sdk_python_wheel_validate.py', wheel])
    with zipfile.ZipFile(wheel) as archive:
        if any(name.startswith('mercatura/') and Path(name).suffix not in ('.py', '.typed')
               for name in archive.namelist()):
            raise ValueError('Unexpected Python package payload')

    native = {}
    prefix_map = f'-ffile-prefix-map={source}=/usr/src/mercatura-sdk'
    for platform in ('linux-x86-64', 'windows-x64'):
        install = target / (platform + '-install')
        build_dir = target / (platform + '-build')
        cc, cxx = ('gcc', 'g++')
        extra_flags = ['-DMCA_WALLET_CRYPTO=ON']
        if platform == 'windows-x64':
            cc, cxx = ('x86_64-w64-mingw32-gcc', 'x86_64-w64-mingw32-g++')
            extra_flags = ['-DCMAKE_SYSTEM_NAME=Windows', '-DMCA_WALLET_CRYPTO=OFF',
                           '-DCMAKE_SHARED_LINKER_FLAGS=-Wl,--no-insert-timestamp']
        run(platform + '-configure', [args.cmake.resolve(), '-S', source / 'native', '-B', build_dir,
            '-G', 'Ninja', '-DCMAKE_BUILD_TYPE=Release', '-DBUILD_TESTING=OFF',
            '-DMCA_WARNINGS_AS_ERRORS=ON', f'-DCMAKE_INSTALL_PREFIX={install}',
            f'-DCMAKE_C_COMPILER=/usr/bin/{cc}', f'-DCMAKE_CXX_COMPILER=/usr/bin/{cxx}', *extra_flags],
            extra={'CFLAGS': prefix_map, 'CXXFLAGS': prefix_map})
        run(platform + '-compile', [args.cmake.resolve(), '--build', build_dir, '-j', '3'])
        run(platform + '-install', [args.cmake.resolve(), '--install', build_dir])
        native[platform] = install
        entries = native_files(install)
        expected = {'include/mercatura/mercatura.h', 'share/libmercatura/licenses/CORE-COPYING',
                    'share/libmercatura/licenses/MLDSA-LICENSE', 'share/libmercatura/licenses/SDK-LICENSE'}
        if platform == 'windows-x64':
            expected |= {'bin/libmercatura.dll', 'lib/libmercatura.dll.a', 'lib/libmercatura.a'}
        else:
            expected |= {'lib/libmercatura.a', 'lib/libmercatura.so', 'lib/libmercatura.so.1',
                         f'lib/libmercatura.so.{version}', 'share/libmercatura/SDK6_WALLET_DEPENDENCY_MANIFEST.json',
                         'share/libmercatura/licenses/SODIUM-LICENSE', 'share/libmercatura/licenses/ARGON2-LICENSE'}
        if entries.keys() != expected:
            raise ValueError(f'Unexpected native inventory: {platform}')
        prefix = f'libmercatura-{version}-{platform}'
        archive_tree(packages / (prefix + '.tar.gz'), prefix, entries, epoch)

    typescript = source / 'sdk/typescript'
    npm = args.node.resolve().parent / 'npm'
    run('npm-dependencies', [npm, 'ci', '--offline', '--ignore-scripts', '--no-audit', '--no-fund'], cwd=typescript)
    run('typescript-compile', [npm, 'run', 'build'], cwd=typescript)
    run('typescript-addon', [npm, 'run', 'build:native'], cwd=typescript,
        extra={'CXX': '/usr/bin/g++', 'MCA_NATIVE_PREFIX': str(native['linux-x86-64']),
               'MCA_ADDON_BUILD_RECORD': str(logs / 'NODE_ADDON.json')})
    run('npm-pack', [npm, 'pack', '--offline', '--ignore-scripts', '--pack-destination', packages], cwd=typescript)

    go = source / 'sdk/go'
    go_entries = {name: path for name, path in native_files(go).items()
                  if name in GO_RUNTIME_METADATA or name.endswith('.h')
                  or name.endswith('.go') and not name.endswith('_test.go')}
    prefix = f'mercatura-go-{version}'
    archive_tree(packages / (prefix + '.tar.gz'), prefix, go_entries, epoch)
    files = {p.name: {'sha256': sha(p), 'bytes': p.stat().st_size} for p in sorted(packages.iterdir())}
    if len(files) != 5:
        raise ValueError('Unexpected candidate package count')
    (target / 'ARTIFACTS.json').write_text(json.dumps({
        'source': revision, 'build_version': version, 'source_date_epoch': epoch,
        'stable_target': version.removesuffix('-dev'), 'published': False, 'signed': False, 'artifacts': files,
    }, indent=2) + '\n')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--revision', required=True)
    for name in ('output', 'python', 'node', 'npm-cache', 'cmake'):
        parser.add_argument('--' + name, required=True, type=Path)
    build(parser.parse_args())
