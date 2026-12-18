# Copyright (c) 2026 The Mercatura Core developers. MIT license.
import ctypes as c
import hashlib as h
import hmac
import json
from pathlib import Path
import sys
l=c.CDLL(sys.argv[1]);P=c.c_void_p;N=c.c_size_t;U=c.c_uint32
spec={'master_seed_import':[P,N,U,P],'master_seed_destroy':[P],'secret_key_destroy':[P],'public_key_destroy':[P],
      'public_key_export':[P,P,N],'mldsa65_keypair_from_seed':[P,N,U,P,P],
      'standard_keypair_derive':[P,P,N,U,U,U,U,P,P],'mercaweave_keypair_derive':[P,P,N,U,U,U,U,P,P],
      'mercaweave_address_nonce':[P,P,N,U,U,U,U,P,N],'standard_key_commitment':[P,P,N],
      'mercaweave_key_commitment':[P,P,N,P,N,P,N],'get_domain':[U,P,N,P],'validate_protocol_context':[U,P,N],'pqh384':[P,N,P,N,P,N]}
for name,args in spec.items():f=getattr(l,'mca_'+name);f.argtypes=args;f.restype=None if name.endswith('destroy') else U
root=Path(__file__).resolve().parents[2];const=json.loads((root/'specifications/NATIVE_CRYPTO_CONSTANTS.json').read_text())['wallet_derivation'];s=const['standard_pq'];g=const['mercaweave']
domains=[s['master_domain'],s['child_domain'],s['commitment_domain'],s['authorization_context'],g['master_domain'],g['group_key_domain'],g['address_nonce_domain'],g['commitment_domain'],g['authorization_context'],g['monitoring_context']]
for i,tag in enumerate(domains,1):
    b=tag.encode();out=c.create_string_buffer(100);n=N();assert l.mca_get_domain(i,out,100,c.byref(n))==0;assert out.raw[:n.value]==b
    assert l.mca_get_domain(i,out,1,c.byref(n))==4001
    assert l.mca_validate_protocol_context(i,b,len(b))==(0 if i in (4,9,10) else 4001)
    assert l.mca_validate_protocol_context(i,b+b'\0',len(b)+1)==4001
assert l.mca_get_domain(25,c.create_string_buffer(100),100,c.byref(N()))==4001
for v in json.loads((root/'test-vectors/standard-pq-v1.json').read_text())['pqh384']:
    tag=v['tag'].encode();data=bytes.fromhex(v['data_hex']);out=c.create_string_buffer(48)
    assert l.mca_pqh384(tag,len(tag),data,len(data),out,48)==0;assert out.raw.hex()==v['expected']

for length in [0,252,253,65535,65536]:
    tag=b'A'*length;data=b'abc';out=c.create_string_buffer(48)
    compact=bytes([length]) if length<253 else b'\xfd'+length.to_bytes(2,'little') if length<=65535 else b'\xfe'+length.to_bytes(4,'little')
    assert l.mca_pqh384(tag,length,data,3,out,48)==0
    assert out.raw==h.sha3_384(compact+tag+data).digest()

def child(master,genesis,account,branch,index,group=False,address=None):
    salt=(g if group else s)['master_domain'].encode();tag=(g['address_nonce_domain'] if address is not None else g['group_key_domain'] if group else s['child_domain']).encode()
    info=tag+b'\0'+genesis+account.to_bytes(4,'little')+bytes([branch])+index.to_bytes(4,'little')+(address.to_bytes(4,'little') if address is not None else b'')
    return hmac.digest(hmac.digest(salt,master,'sha3_384'),info+b'\1','sha3_384')[:32]
def pub_export(pk):
    b=c.create_string_buffer(1952);assert l.mca_public_key_export(pk,b,1952)==0;return b.raw
v=json.loads((root/'test-vectors/standard-pq-v1.json').read_text())['hkdf'][0];master=bytes.fromhex(v['master_seed_hex']);genesis=bytes.fromhex(v['genesis_raw_hex'])
assert child(master,genesis,v['account'],v['branch'],v['index']).hex()==v['expected_child_hex']
m=P();assert l.mca_master_seed_import(master,32,0,c.byref(m))==0
for group in [False,True]:
 for genesis in [bytes(range(32)),bytes(range(32))[::-1]]:
  for purpose in range(3 if group else 2):
    account=0xffffffff;index=0xfffffffe;seed=child(master,genesis,account,purpose,index,group)
    sk=P();pk=P();direct_sk=P();direct_pk=P();f=l.mca_mercaweave_keypair_derive if group else l.mca_standard_keypair_derive
    assert f(m,genesis,32,account,purpose,index,0,c.byref(sk),c.byref(pk))==0
    assert l.mca_mldsa65_keypair_from_seed(seed,32,0,c.byref(direct_sk),c.byref(direct_pk))==0
    pub=pub_export(pk);assert pub==pub_export(direct_pk);out=c.create_string_buffer(32)
    if group:
        nonce=c.create_string_buffer(32);assert l.mca_mercaweave_address_nonce(m,genesis,32,account,purpose,index,0xffffffff,nonce,32)==0
        assert nonce.raw==child(master,genesis,account,purpose,index,True,0xffffffff)
        assert l.mca_mercaweave_key_commitment(pk,genesis,32,nonce,32,out,32)==0
        tag=g['commitment_domain'].encode();payload=genesis+pub+nonce.raw
    else:
        assert l.mca_standard_key_commitment(pk,out,32)==0;tag=s['commitment_domain'].encode();payload=pub
    t=h.sha256(tag).digest();assert out.raw==h.sha256(t+t+payload).digest()
    for k in [sk,direct_sk]:l.mca_secret_key_destroy(k)
    for k in [pk,direct_pk]:l.mca_public_key_destroy(k)
sk=P();pk=P();assert l.mca_standard_keypair_derive(m,genesis,32,0,2,0,0,c.byref(sk),c.byref(pk))==4001
assert l.mca_mercaweave_keypair_derive(m,genesis,31,0,0,0,0,c.byref(sk),c.byref(pk))==4001
l.mca_master_seed_destroy(m)
print('PASS: domains, historical PQH384/HKDF vectors, Standard/MercaWeave network-bound derivation/commitments')
