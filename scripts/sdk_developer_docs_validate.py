#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Verify the curated documentation entry points and their local links."""
import json
from pathlib import Path
import re
import subprocess
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]
GUIDES = ROOT / 'docs/developers'
LINK = re.compile(r'(?<!!)\[[^\]\n]+\]\(([^\s)]+)\)')
FENCE = re.compile(r'^ {0,3}(`{3,}|~{3,})')
HEADING = re.compile(r'^ {0,3}#{1,6}\s+(.+?)\s*#*\s*$')
REQUIRED_GUIDES = {
    'installation.md', 'first-connection.md', 'first-transaction.md', 'compatibility.md',
    'python.md', 'typescript.md', 'go.md', 'native.md', 'exchange.md', 'merchant.md',
    'wallets.md', 'mercaweave.md', 'events.md', 'security.md', 'troubleshooting.md',
    'maintainers.md',
}


def prose(path):
    fence = ''
    for line in path.read_text(encoding='utf-8').splitlines():
        marker = FENCE.match(line)
        if marker and not fence:
            fence = marker.group(1)
        elif marker and marker.group(1)[0] == fence[0] and len(marker.group(1)) >= len(fence):
            fence = ''
        elif not fence:
            yield line


def on_disk_anchors(path):
    anchors = set()
    for line in prose(path):
        match = HEADING.match(line)
        if not match:
            continue
        title = re.sub(r'\[([^]]+)\]\([^)]*\)', r'\1', match.group(1))
        stem = re.sub(r'[^\w\- ]', '', title.lower()).replace(' ', '-')
        anchor = stem
        ordinal = 1
        while anchor in anchors:
            anchor = f'{stem}-{ordinal}'
            ordinal += 1
        anchors.add(anchor)
    return anchors


def validate():
    tracked = set(subprocess.check_output(
        ['git', 'ls-files', '-z'], cwd=ROOT, text=True).split('\0'))
    documents = [ROOT / 'README.md', ROOT / 'SECURITY.md', *sorted(GUIDES.glob('*.md'))]
    root_links = {urlsplit(target).path for target in LINK.findall('\n'.join(prose(documents[0])))}
    missing = {f'docs/developers/{name}' for name in REQUIRED_GUIDES} - root_links
    if missing:
        raise ValueError(f'Root README is missing direct guide links: {sorted(missing)}')
    count = 0
    external = set()
    for document in documents:
        for target in LINK.findall('\n'.join(prose(document))):
            url = urlsplit(target)
            if url.scheme == 'https' and url.netloc:
                external.add(target)
                continue
            if url.scheme or url.netloc or url.path.startswith('/'):
                raise ValueError(f'{document.relative_to(ROOT)} links outside the repository: {target}')
            destination = (document.parent / unquote(url.path)).resolve() if url.path else document
            name = destination.relative_to(ROOT).as_posix()
            if destination.is_dir():
                if url.fragment or not any(p.startswith(name + '/') for p in tracked):
                    raise ValueError(f'{document.relative_to(ROOT)} has an invalid directory link: {target}')
            elif name not in tracked or not destination.is_file():
                raise ValueError(f'{document.relative_to(ROOT)} links to an untracked or missing file: {target}')
            elif url.fragment and unquote(url.fragment) not in on_disk_anchors(destination):
                raise ValueError(f'{document.relative_to(ROOT)} links to a missing anchor: {target}')
            count += 1
    return {'documents': len(documents), 'local_links': count, 'external_links': sorted(external)}


if __name__ == '__main__':
    print(json.dumps(validate(), indent=2))
