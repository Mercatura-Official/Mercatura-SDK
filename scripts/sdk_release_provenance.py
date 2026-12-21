#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate unsigned release checksums and SPDX 2.3 package relationships."""
import argparse
import base64
from datetime import datetime, timezone
import json
from pathlib import Path
import shutil
import subprocess

from sdk_release_candidate import ROOT, sha

REPOSITORY = 'https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
IMPLEMENTATION = ROOT / 'docs/implementation'


def write_json(path, data):
    path.write_text(json.dumps(data, indent=2) + '\n')


def prepare(candidate, output):
    build = json.loads((candidate / 'ARTIFACTS.json').read_text())
    qualification_file = ('SDK12_STABLE_PACKAGING.json' if build['build_version'] == build['stable_target']
                          else 'SDK12_4_QUALIFICATION.json')
    qualified = IMPLEMENTATION / 'sdk12' / qualification_file
    inventory_path = IMPLEMENTATION / 'sdk11/SDK11_DEPENDENCY_INVENTORY.json'
    audit = json.loads(qualified.read_text())
    inventory = json.loads(inventory_path.read_text())
    if build != audit['candidate'] or build['signed'] or build['published']:
        raise ValueError('Candidate metadata differs from the qualified unsigned inputs')
    archives = candidate / 'artifacts'
    if set(p.name for p in archives.iterdir()) != build['artifacts'].keys():
        raise ValueError('Candidate inventory differs')
    for name, entry in build['artifacts'].items():
        item = archives / name
        if sha(item) != entry['sha256'] or item.stat().st_size != entry['bytes']:
            raise ValueError(f'Artifact mismatch: {name}')

    version = build['build_version']
    source = build['source']
    core = (ROOT / 'specifications/CORE_REFERENCE_COMMIT').read_text().strip()
    frozen = ROOT / 'specifications/CORE_COMPATIBILITY_BASELINE.json'
    output.mkdir(parents=True)
    packages = []
    relationships = []
    artifacts = {}
    windows_rt = {}

    def relate(left, role, right):
        relationships.append({'spdxElementId': left, 'relationshipType': role,
                              'relatedSpdxElement': right})

    def package(name, version, license_id='NOASSERTION', *, digest=None, algorithm='SHA256',
                download='NOASSERTION', filename=None, comment=None):
        identifier = f'SPDXRef-Package-{len(packages) + 1}'
        record = {'SPDXID': identifier, 'name': name, 'versionInfo': version,
                  'downloadLocation': download, 'filesAnalyzed': False,
                  'licenseConcluded': 'NOASSERTION', 'licenseDeclared': license_id,
                  'copyrightText': 'NOASSERTION'}
        if digest:
            record['checksums'] = [{'algorithm': algorithm, 'checksumValue': digest}]
        if filename:
            record['packageFileName'] = filename
        if comment:
            record['comment'] = comment
        packages.append(record)
        return identifier

    sdk = package('Mercatura SDK source', version, 'MIT', comment=f'Git commit {source}')
    relate('SPDXRef-DOCUMENT', 'DESCRIBES', sdk)
    for name, record in build['artifacts'].items():
        identifier = package(name, version, 'MIT', filename=name, digest=record['sha256'])
        relate('SPDXRef-DOCUMENT', 'DESCRIBES', identifier)
        relate(identifier, 'GENERATED_FROM', sdk)
        if name.endswith('.whl'):
            artifacts['python'] = identifier
        elif name.endswith('.tgz'):
            artifacts['node'] = identifier
        elif name.startswith('mercatura-go-'):
            artifacts['go'] = identifier
        elif 'linux-x86-64' in name:
            artifacts['linux'] = identifier
        else:
            artifacts['windows'] = identifier
    for dependency in inventory['native_sources']:
        identifier = package(dependency['name'], dependency['version'], dependency['license'],
                             download=dependency.get('source', 'NOASSERTION'),
                             comment=f"Source commit {dependency['commit']}; "
                                     f"license SHA-256 {dependency['license_sha256']}")
        relate(artifacts['linux'], 'CONTAINS', identifier)
        if dependency['name'] in ('mldsa-native', 'Mercatura Core portable source subset'):
            relate(artifacts['windows'], 'CONTAINS', identifier)
    for name, version_number in (
        ('Go Bech32 attribution', version), ('TypeScript Bech32 attribution', version),
        ('Node-API interface source', inventory['typescript']['node'][0]['version']),
    ):
        identifier = package(name, version_number, 'MIT', comment='See distribution notices.')
        relate(artifacts['go' if name.startswith('Go') else 'node'], 'CONTAINS', identifier)

    for name, dependency in inventory['system'].items():
        comment = f"{dependency['role']}; version and installed file hashes in SDK11 inventory"
        identifier = package(name, dependency['version'], comment=comment)
        if name in ('libc6', 'libstdc++6', 'libgcc-s1'):
            relate(identifier, 'RUNTIME_DEPENDENCY_OF', artifacts['linux'])
        if name in ('libsqlite3-0', 'libssl3'):
            relate(identifier, 'RUNTIME_DEPENDENCY_OF', artifacts['python'])
        if name == 'libsqlite3-0':
            relate(identifier, 'RUNTIME_DEPENDENCY_OF', artifacts['go'])
        if name == 'libsqlite3-dev':
            relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['go'])
        if name in ('python3.10',):
            relate(identifier, 'RUNTIME_DEPENDENCY_OF', artifacts['python'])
        if name == 'python3-pip':
            relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['python'])
        if name in ('gcc-11', 'g++-11', 'binutils', 'ninja-build'):
            relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['linux'])
        if name == 'g++-11':
            relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['node'])
        if 'mingw' in name:
            relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['windows'])
    for name, dependency in inventory['build_utilities'].items():
        identifier = package(name, dependency['version'], comment=dependency['role'])
        relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['linux'])
        relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['windows'])
    for name, digest in audit['windows']['external_mingw_runtime_test_sha256'].items():
        windows_rt[name] = digest
        identifier = package(name, inventory['system']['g++-mingw-w64-x86-64-posix']['version'],
                             digest=digest, comment='External Windows test/runtime input, omitted from archive.')
        relate(identifier, 'RUNTIME_DEPENDENCY_OF', artifacts['windows'])
    for name in ('bcrypt.dll', 'kernel32.dll', 'msvcrt.dll'):
        identifier = package(name, 'Windows x64', comment='Operating system runtime supplied by Windows.')
        relate(identifier, 'RUNTIME_DEPENDENCY_OF', artifacts['windows'])

    builder = inventory['python']['builder']
    setuptools = package(builder['name'], builder['version'], 'MIT', digest=builder['sha256'],
                         download=builder['source'], comment='Restricted build-time use only')
    relate(setuptools, 'BUILD_DEPENDENCY_OF', artifacts['python'])
    for dependency in inventory['python']['bundled_build_components']:
        if dependency['name'] != builder['name']:
            identifier = package(dependency['name'], dependency['version'], comment=(
                f"Build-only component. Reviewed license: {dependency['license']}."))
            relate(setuptools, 'CONTAINS', identifier)
    for dependency in inventory['python']['schema_test_dependencies']:
        identifier = package(dependency['name'], dependency['version'], digest=dependency['sha256'],
                             download=dependency['source'], comment='Schema qualification only.')
        relate(identifier, 'TEST_DEPENDENCY_OF', sdk)
    for dependency in inventory['typescript']['development_packages']:
        algorithm, encoded_digest = dependency['integrity'].split('-', maxsplit=1)
        assert algorithm == 'sha512'
        identifier = package(dependency['package'].removeprefix('node_modules/'),
                             dependency['version'], dependency['license'], algorithm='SHA512',
                             digest=base64.b64decode(encoded_digest).hex(),
                             download=dependency['resolved'])
        relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['node'])
    for node in inventory['typescript']['node']:
        identifier = package('Node.js', node['version'], digest=node['sha256'], download=node['source'],
                             comment=f"Includes SQLite {node['versions']['sqlite']} and "
                                     f"OpenSSL {node['versions']['openssl']}; see Node distribution license.")
        relate(identifier, 'RUNTIME_DEPENDENCY_OF', artifacts['node'])
        if node['version'] == 'v22.24.0':
            npm = package('npm', node['release']['npm'], 'Artistic-2.0', comment='Node 22 build tool')
            relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['node'])
            relate(npm, 'BUILD_DEPENDENCY_OF', artifacts['node'])
    for consumer in ('python', 'go', 'node'):
        relate(artifacts[consumer], 'OPTIONAL_DEPENDENCY_OF', sdk)
        relate(artifacts['linux'], 'OPTIONAL_DEPENDENCY_OF', artifacts[consumer])
    go = inventory['go']
    identifier = package('Go', go['artifact']['version'], 'BSD-3-Clause',
                         digest=go['archive_sha256'], download=go['source_url'])
    relate(identifier, 'BUILD_DEPENDENCY_OF', artifacts['go'])
    core_id = package('Mercatura Core daemon', '1.0.4', 'MIT', comment=f'Core Git commit {core}')
    relate(core_id, 'TEST_DEPENDENCY_OF', sdk)
    assert len({x['SPDXID'] for x in packages}) == len(packages)
    identifiers = {x['SPDXID'] for x in packages} | {'SPDXRef-DOCUMENT'}
    assert all(x['spdxElementId'] in identifiers and x['relatedSpdxElement'] in identifiers
               for x in relationships)
    created = datetime.fromtimestamp(build['source_date_epoch'], timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
    write_json(output / 'SBOM.spdx.json', {
        'spdxVersion': 'SPDX-2.3', 'dataLicense': 'CC0-1.0', 'SPDXID': 'SPDXRef-DOCUMENT',
        'name': f'Mercatura SDK {version} candidate',
        'documentNamespace': f'{REPOSITORY}/spdx/sdk/{source}/{version}',
        'creationInfo': {'created': created, 'creators': ['Tool: Mercatura SDK release provenance generator']},
        'packages': packages, 'relationships': relationships,
    })
    shutil.copyfile(IMPLEMENTATION / 'sdk12/SDK12_DISTRIBUTION_NOTICES.md', output / 'DISTRIBUTION-NOTICES.md')
    write_json(output / 'PROVENANCE.json', {
        'candidate': build, 'core': {'version': '1.0.4', 'commit': core, 'baseline_sha256': sha(frozen)},
        'artifact_qualification_sha256': sha(qualified), 'dependency_inventory_sha256': sha(inventory_path),
        'builder': {'git_revision': source, 'source_date_epoch': build['source_date_epoch'],
                    'python': '3.10.12', 'setuptools': '84.2.1', 'node': '22.24.0', 'npm': '10.9.9',
                    'typescript': '7.1.2', 'go_consumer_compiler': '1.27.5',
                    'cmake': '3.31.10', 'ninja': '1.10.1', 'gcc': '11.4.0', 'mingw_gcc': '10.3.0',
                    'linker': 'GNU ld 2.38 Linux, MinGW --no-insert-timestamp on Windows',
                    'native_path_mapping': '-ffile-prefix-map=<source>=/usr/src/mercatura-sdk',
                    'candidate_builder_sha256': sha(ROOT / 'scripts/sdk_release_candidate.py')},
        'native': {'linux': audit['linux'], 'windows': audit['windows']['candidate_member_sha256'],
                   'windows_external_libraries': windows_rt},
        'qualification_scope_sha256': sha(IMPLEMENTATION / 'sdk11/SDK11_PLATFORM_MATRIX.md'),
        'artifact_source_tree': subprocess.check_output(
            ['git', 'rev-parse', source + '^{tree}'], cwd=ROOT, text=True).strip(),
    })
    for artifact in sorted(archives.iterdir()):
        shutil.copyfile(artifact, output / artifact.name)
    sums = [f'{sha(file)}  {file.name}' for file in sorted(output.iterdir())]
    (output / 'SHA256SUMS').write_text('\n'.join(sums) + '\n')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--candidate', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    prepare(args.candidate, args.output)
