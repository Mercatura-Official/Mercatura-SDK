// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include <crypto/sha256.h>
#include <sys/types.h>
#include <cassert>
#include <cstring>
#include <array>
#include <cerrno>
#include "mldsa_kat.h"
static int rng_mode=0;
extern "C" ssize_t __real_getrandom(void*,size_t,unsigned int);
extern "C" ssize_t __wrap_getrandom(void* p,size_t n,unsigned int flags){
    if(rng_mode==1){assert(n==32);std::memcpy(p,test_vector_rnd,32);return 32;}
    if(rng_mode==2){errno=EIO;return -1;}return __real_getrandom(p,n,flags);
}
static bool digest(const uint8_t* p,size_t n,const uint8_t* expected){uint8_t d[32];CSHA256().Write(p,n).Finalize(d);return std::memcmp(d,expected,32)==0;}
int main(){
    mca_secret_key_t* sk=nullptr;mca_public_key_t* pk=nullptr;
    assert(mca_mldsa65_keypair_from_seed(test_vector_rnd,31,0,&sk,&pk)==4001);assert(!sk&&!pk);
    assert(mca_mldsa65_keypair_from_seed(test_vector_rnd,32,0,&sk,&pk)==0);
    std::array<uint8_t,1952> pub{};std::array<uint8_t,4032> sec{};std::array<uint8_t,3309> sig{};
    assert(mca_public_key_export(pk,pub.data(),pub.size())==0);assert(digest(pub.data(),pub.size(),test_vector_pk_sha256));
    assert(mca_secret_key_export(sk,sec.data(),sec.size(),1)==0);assert(digest(sec.data(),sec.size(),test_vector_sk_sha256));
    const auto* msg=reinterpret_cast<const uint8_t*>("This is a test message for ML-DSA digital signature algorithm!");size_t len=std::strlen(reinterpret_cast<const char*>(msg));
    const auto* ctx=reinterpret_cast<const uint8_t*>("test_context_123");size_t clen=std::strlen(reinterpret_cast<const char*>(ctx));
    rng_mode=1;assert(mca_mldsa65_sign(sk,msg,len,ctx,clen,sig.data(),sig.size())==0);assert(digest(sig.data(),sig.size(),test_vector_sig_sha256));
    assert(mca_mldsa65_verify(pk,msg,len,ctx,clen,sig.data(),sig.size())==0);
    sig[0]^=1;assert(mca_mldsa65_verify(pk,msg,len,ctx,clen,sig.data(),sig.size())==7007);sig[0]^=1;
    assert(mca_mldsa65_verify(pk,msg,len,ctx,clen,sig.data(),sig.size()-1)==4001);
    std::array<uint8_t,256> context{};
    assert(mca_mldsa65_sign(sk,nullptr,0,context.data(),256,sig.data(),sig.size())==4001);
    rng_mode=0;assert(mca_mldsa65_sign(sk,nullptr,0,context.data(),255,sig.data(),sig.size())==0);
    assert(mca_mldsa65_verify(pk,nullptr,0,context.data(),255,sig.data(),sig.size())==0);
    assert(mca_mldsa65_verify(pk,nullptr,0,context.data(),254,sig.data(),sig.size())==7007);
    rng_mode=2;sig.fill(0x42);assert(mca_mldsa65_sign(sk,msg,len,ctx,clen,sig.data(),sig.size())==7002);for(auto b:sig)assert(b==0x42);
    mca_secret_key_destroy(sk);mca_public_key_destroy(pk);sk=nullptr;pk=nullptr;
    assert(mca_mldsa65_keypair_generate(0,&sk,&pk)==7002);assert(!sk&&!pk);
    rng_mode=0;assert(mca_mldsa65_keypair_generate(0,&sk,&pk)==0);mca_public_key_t* extracted=nullptr;
    assert(mca_secret_key_public_key(sk,&extracted)==0);mca_public_key_destroy(extracted);mca_secret_key_destroy(sk);mca_public_key_destroy(pk);
}
