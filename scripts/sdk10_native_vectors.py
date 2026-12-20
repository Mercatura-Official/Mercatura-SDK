#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only accepted Python producer over unchanged native ABI. Public synthetic seeds only."""
import hashlib,json,struct
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
ROOT=Path(__file__).resolve().parents[1];LIB=ROOT/'build/sdk7-native-install/lib/libmercatura.so.1.0.0'
def main():
 assert hashlib.sha256(LIB.read_bytes()).hexdigest()=='d1a9045178cb86fc408885e88a63addbbe0740e336d826f18cca7c5564f413e2'
 native=NativeLibrary(LIB);seed=bytes(range(32));hashes=[]
 for data in [b'',b'abc',b'a'*103,b'a'*104,b'a'*105,b'\xff'*4097]:
  key=b'owned-public-test-key';tag=b'Mercatura/SDK10/public-test'
  hashes.append(dict(data=data.hex(),key=key.hex(),tag=tag.hex(),sha256=native.sha256(data).hex(),sha3=native.sha3_384(data).hex(),double=native.double_sha256(data).hex(),tagged=native.tagged_sha256(tag,data).hex(),hmac=native.hmac_sha3_384(key,data).hex(),pqh=native.pqh384(tag,data).hex()))
 hkdf=[dict(length=n,ikm=(b'\x0b'*22).hex(),salt=bytes(range(13)).hex(),info=bytes(range(240,250)).hex(),output=native.hkdf_sha3_384(b'\x0b'*22,bytes(range(13)),bytes(range(240,250)),n).hex())for n in [0,1,32,48,49,96,12240]]
 derivations=[]
 with native.master_seed(seed)as master:
  for name in ['mainnet','testnet','regtest','signet']:
   genesis=network_parameters(name).genesis_bytes
   for group,account,purpose,index in [(False,0,0,0),(False,0xffffffff,1,0xffffffff),(True,0,0,0),(True,0xffffffff,2,0xffffffff)]:
    secret,public=(master.derive_mercaweave if group else master.derive_standard)(genesis,account,purpose,index)
    with secret,public:
     nonce=master.address_nonce(genesis,account,purpose,index,63)if group else None;commit=public.mercaweave_commitment(genesis,nonce)if group else public.standard_commitment();message=b'owned SDK10 native language interoperability';context=native.domain(9 if group else 4);signature=secret.sign(message,context=context);assert public.verify(message,signature,context=context)
     derivations.append(dict(id=f'{name}-{group}-{account}-{purpose}-{index}',network=name,group=group,genesis=genesis.hex(),account=account,purpose=purpose,index=index,nonce=nonce.hex()if nonce else None,public=public.export().hex(),commitment=commit.hex(),message=message.hex(),context=context.hex(),signature=signature.hex()))
  genesis=network_parameters('regtest').genesis_bytes;portable=[]
  for format in [1,2]:
   metadata=(4,15,23)if format==1 else();record=master.export_portable(genesis,format=format,metadata=metadata,consent=True);portable.append(dict(format=format,metadata=list(metadata),record=record.hex()))
  records=[]
  for count in [0,1,252,253,4096]:
   from mercatura.transactions.models import compact
   metadata=struct.pack('<II',1,1)+genesis+compact(count)+bytes(1997*count);records.append(dict(count=count,metadata_sha256=hashlib.sha256(metadata).hexdigest(),mac=master.group_records_mac(genesis,metadata).hex()))
  binding=bytearray(112);binding[:8]=b'SDK6CTX1';binding[8:104]=bytes(range(8,104));binding[108:]=struct.pack('<I',1);seed_binding=bytearray(binding);seed_binding[104:108]=struct.pack('<I',1)
  backup=bytearray(range(112));backup[:8]=b'SDK6BAK1';password=b'SDK10 public synthetic interoperability password';plaintext=b'owned synthetic authenticated backup chunk'
  with native.wallet_key()as key:
   wrapped=key.wrap(password,bytes(binding));sealed=key.seal_seed(master,bytes(seed_binding));chunk=key.seal_chunk(plaintext,bytes(backup))
  encryption=dict(password=password.hex(),key_context=bytes(binding).hex(),seed_context=bytes(seed_binding).hex(),backup_context=bytes(backup).hex(),wrapped=wrapped.hex(),sealed=sealed.hex(),chunk=chunk.hex(),plaintext=plaintext.hex())
 vectors=dict(schema_version=1,scope='Public synthetic seeds and ciphertexts; ABI interoperability only, no production keys or financial authority',library_sha256=hashlib.sha256(LIB.read_bytes()).hexdigest(),seed=seed.hex(),genesis=genesis.hex(),hashes=hashes,hkdf=hkdf,derivations=derivations,portable=portable,records=records,encryption=encryption)
 out=ROOT/'sdk/go/native/testdata/interop.json';out.parent.mkdir(parents=True,exist_ok=True);out.write_text(json.dumps(vectors,indent=2)+'\n');print('PASS accepted Python native producer:6hash/7HKDF/16network-bound derived key-signature/2portable/5record-MAC/1authenticated-custody fixture; SHA256',hashlib.sha256(out.read_bytes()).hexdigest())
if __name__=='__main__':main()
