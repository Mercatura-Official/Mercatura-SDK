#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reproducible temporary candidate review; never vendors or installs dependencies."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

ROOT=Path(__file__).resolve().parents[1]
PINS={'sodium':'77e1ce5d6dee871c49ef211222ba18ef0c486bda','argon2':'62358ba2123abd17fccf2a108a301d4b52c01a7c'}


def run(args,**kw):return subprocess.check_output([str(x) for x in args],text=True,**kw)
def symbols(path):
    return {r.split()[-1] for r in run(['nm','-g','--defined-only',path]).splitlines() if len(r.split())==3}
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()


def qualify(directory):
    sources={}
    for name,pin in PINS.items():
        root=directory/name
        assert run(['git','-C',root,'rev-parse','HEAD']).strip()==pin
        assert not run(['git','-C',root,'diff','--name-only','HEAD','--','src','include','LICENSE']).strip(),'Candidate source changed'
        names=run(['git','-C',root,'ls-files']).splitlines()
        selected=[n for n in names if n.endswith(('.c','.h','.h.in')) or n.startswith('LICENSE')]
        hashes={}
        for n in selected:
            original=subprocess.check_output(['git','-C',str(root),'show',pin+':'+n])
            assert (root/n).read_bytes()==original,n
            hashes[n]=hashlib.sha256(original).hexdigest()
        sources[name]={'commit':pin,'tree':run(['git','-C',root,'rev-parse','HEAD^{tree}']).strip(),'source_sha256':hashes,'license_sha256':sha(root/'LICENSE')}
    sodium=directory/'sodium/src/libsodium/.libs/libsodium.a';argon=directory/'argon2/libargon2.a'
    original=symbols(argon);overlap=original&symbols(sodium)
    namespace=directory/'argon2-namespace.h'
    namespace.write_text('/* Private candidate namespace only; no algorithm change. */\n'+''.join('#define '+n+' mercatura_sdk6_argon2_'+n+'\n' for n in sorted(original)))
    build=directory/'argon2-private';build.mkdir(exist_ok=True)
    for name in ['argon2.c','core.c','blake2/blake2b.c','thread.c','encoding.c','ref.c']:
        subprocess.run(['/usr/bin/gcc','-std=c99','-O2','-fPIC','-pthread','-fvisibility=hidden','-include',str(namespace),'-I'+str(directory/'argon2/include'),'-I'+str(directory/'argon2/src'),'-c',str(directory/'argon2/src'/name),'-o',str(build/(name.replace('/','_')+'.o'))],check=True)
    private=build/'libargon2-private.a';subprocess.run(['ar','rcs',str(private),*[str(f) for f in sorted(build.glob('*.o'))]],check=True)
    assert not (symbols(private)&symbols(sodium)),'Dependency symbol overlap'
    assert not (symbols(private)&symbols(ROOT/'build/sdk5-install/lib/libmercatura.a')),'SDK5 symbol overlap'
    executable=directory/'candidate-tests'
    subprocess.run(['/usr/bin/gcc','-std=c99','-O2','-pthread','-include',str(namespace),'-I'+str(directory/'argon2/include'),'-I'+str(directory/'sodium/src/libsodium/include'),str(ROOT/'native/tests/sdk6/dependency_candidates.c'),str(private),str(sodium),'-o',str(executable)],check=True)
    output=run([executable]);assert output.startswith('PASS:')
    return {'status':'PRELIMINARY_PASS_NOT_ACCEPTED_NOT_VENDORED','source_directory':str(directory),'sources':sources,'original_symbol_overlaps':sorted(overlap),'private_symbol_overlaps':0,'namespace_sha256':sha(namespace),'harness_sha256':sha(ROOT/'native/tests/sdk6/dependency_candidates.c'),'executable_sha256':sha(executable),'specific_harness':output.strip(),'usage':'Argon2id/XChaCha20-Poly1305 only; broader upstream code is tested temporarily but not adopted','remaining':['Native wallet API integration and boundary cleanup/auth failure qualification','Sanitizers and final minimal source/license/patch manifest','Bounded production KDF profiles and authenticated envelope','Packaging/ABI/installed-Python acceptance'],'vendored':False,'installed':False}


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--source-root',type=Path,required=True);parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    args.output.write_text(json.dumps(qualify(args.source_root.resolve()),indent=2)+'\n')
    print('PASS: exact source provenance, RFC9106/salt32/cleanup/authentication and private namespace candidate tests; final adoption pending')
