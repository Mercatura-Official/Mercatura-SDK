# Copyright (c) 2026 The Mercatura Core developers. MIT license.
"""Independent standard-library hash/HMAC/HKDF reference; no secret output."""
import ctypes as c
import hashlib as h
import hmac
import sys
lib=c.CDLL(sys.argv[1]);P=c.c_void_p;N=c.c_size_t
for name,args in {'sha256':[P,N,P,N],'sha3_384':[P,N,P,N],'double_sha256':[P,N,P,N],
                  'tagged_sha256':[P,N,P,N,P,N],'hmac_sha3_384':[P,N,P,N,P,N],
                  'hkdf_sha3_384':[P,N,P,N,P,N,P,N,N]}.items():
    f=getattr(lib,'mca_'+name);f.argtypes=args;f.restype=c.c_uint32
for message in [b'',b'abc',b'a'*103,b'a'*104,b'a'*105,b'\xff'*4097]:
    for name,size,expected in [('sha256',32,h.sha256(message).digest()),('sha3_384',48,h.sha3_384(message).digest()),('double_sha256',32,h.sha256(h.sha256(message).digest()).digest())]:
        out=c.create_string_buffer(size);f=getattr(lib,'mca_'+name)
        assert f(message,len(message),out,size)==0;assert out.raw==expected
        assert f(message,len(message),out,size-1)==4001
    tag=b'Mercatura/test';td=h.sha256(tag).digest();out=c.create_string_buffer(32)
    assert lib.mca_tagged_sha256(tag,len(tag),message,len(message),out,32)==0
    assert out.raw==h.sha256(td+td+message).digest()
    for key in [b'',b'\x0b'*20,b'k'*104,b'k'*105,b'k'*200]:
        out=c.create_string_buffer(48);assert lib.mca_hmac_sha3_384(key,len(key),message,len(message),out,48)==0
        assert out.raw==hmac.digest(key,message,'sha3_384')
for length in [0,1,32,48,49,96,12240]:
    ikm=b'\x0b'*22;salt=bytes(range(13));info=bytes(range(240,250));prk=hmac.digest(salt,ikm,'sha3_384');last=b'';expected=b''
    for i in range(1,(length+47)//48+1):last=hmac.digest(prk,last+info+bytes([i]),'sha3_384');expected+=last
    out=c.create_string_buffer(max(1,length));assert lib.mca_hkdf_sha3_384(ikm,len(ikm),salt,len(salt),info,len(info),out,length,length)==0
    assert out.raw[:length]==expected[:length]
out=c.create_string_buffer(12241);assert lib.mca_hkdf_sha3_384(b'',0,b'',0,b'',0,out,12241,12241)==4001
out=c.create_string_buffer(64);assert lib.mca_sha256(out,32,out,32)==4001
assert lib.mca_sha256(None,1,out,32)==4001
assert lib.mca_sha256(None,0,out,32)==0
print('PASS: hash, tagged hash, HMAC and HKDF independent reference/boundaries')
