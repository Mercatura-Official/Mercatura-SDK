#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Verify a detached Mercatura release manifest using an approved public key."""
import argparse
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory

from sdk_release_candidate import sha


def verify(bundle, signature, public_key, fingerprint, manifest_sha256):
    fingerprint = fingerprint.upper()
    if not re.fullmatch(r'(?:[0-9A-F]{40}|[0-9A-F]{64})', fingerprint):
        raise ValueError('Supply the full owner-approved primary key fingerprint')
    manifest = bundle / 'SHA256SUMS'
    if sha(manifest) != manifest_sha256.lower():
        raise ValueError('Manifest digest differs from the approved release digest')
    with public_key.open('rb') as stream:
        if stream.readline(80).strip() != b'-----BEGIN PGP PUBLIC KEY BLOCK-----':
            raise ValueError('Supply the ASCII-armored public key export')

    with TemporaryDirectory(prefix='mercatura-public-verify-') as isolated:
        gpg = ['gpg', '--no-options', '--homedir', isolated, '--batch',
               '--no-autostart', '--no-auto-key-locate', '--no-auto-key-retrieve']
        inspected = subprocess.run(
            [*gpg, '--with-colons', '--with-fingerprint', '--show-keys', '--', public_key],
            capture_output=True, text=True, check=True, timeout=30)
        found = []
        primary = False
        for line in inspected.stdout.splitlines():
            fields = line.split(':')
            kind = fields[0]
            if kind in {'sec', 'ssb'}:
                raise ValueError('Supply a public-only key export')
            if kind in {'pub', 'sub'}:
                primary = kind == 'pub'
            if kind == 'fpr' and primary:
                found.append(fields[9])
                primary = False
        if found != [fingerprint]:
            raise ValueError('Public key export does not match the approved primary fingerprint')

        keyring = Path(isolated) / 'release-public.gpg'
        subprocess.run([*gpg, '--output', keyring, '--dearmor', '--', public_key],
                       capture_output=True, check=True, timeout=30)
        result = subprocess.run(
            [*gpg, '--no-default-keyring', '--keyring', keyring, '--status-fd', '1',
             '--verify', '--', signature, manifest],
            capture_output=True, text=True, check=True, timeout=30)
        status = [line.removeprefix('[GNUPG:] ').split() for line in result.stdout.splitlines()
                  if line.startswith('[GNUPG:] ')]
        invalid = {'BADSIG', 'ERRSIG', 'NO_PUBKEY', 'EXPSIG', 'EXPKEYSIG', 'REVKEYSIG',
                   'KEYREVOKED', 'SIGEXPIRED', 'NODATA', 'FAILURE'}
        good = [item for item in status if item and item[0] == 'GOODSIG']
        valid = [item[1:] for item in status if item and item[0] == 'VALIDSIG']
        if any(item and item[0] in invalid for item in status) or len(good) != 1 or len(valid) != 1:
            raise ValueError('Expected exactly one current, valid detached signature')
        fields = valid[0]
        if len(fields) not in (9, 10) or fields[8] != '00':
            raise ValueError('Expected a detached binary-document signature over the exact manifest bytes')
        signing_fingerprint = fields[0]
        primary_fingerprint = fields[9] if len(fields) == 10 else signing_fingerprint
        if primary_fingerprint != fingerprint:
            raise ValueError('Detached signature does not belong to the approved primary key')

    subprocess.run(['sha256sum', '--strict', '--check', 'SHA256SUMS'],
                   cwd=bundle, check=True, timeout=120)
    print(f'Verified primary fingerprint {primary_fingerprint}')
    print(f'Verified signing fingerprint {signing_fingerprint}')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('bundle', 'signature', 'public-key'):
        parser.add_argument('--' + name, required=True, type=Path)
    parser.add_argument('--fingerprint', required=True)
    parser.add_argument('--manifest-sha256', required=True)
    args = parser.parse_args()
    try:
        verify(args.bundle.resolve(), args.signature.resolve(), args.public_key.resolve(),
               args.fingerprint, args.manifest_sha256)
    except (ValueError, OSError, subprocess.SubprocessError) as exc:
        parser.exit(1, f'Verification failed: {exc}\n')
