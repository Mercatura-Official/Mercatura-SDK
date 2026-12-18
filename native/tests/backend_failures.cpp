// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include <array>
#include <cassert>
static int failure=0;
extern "C" {
int __real_PQCP_MLDSA_NATIVE_MLDSA65_keypair_internal(uint8_t*,uint8_t*,const uint8_t*);
int __wrap_PQCP_MLDSA_NATIVE_MLDSA65_keypair_internal(uint8_t* p,uint8_t* s,const uint8_t* seed){return failure?failure:__real_PQCP_MLDSA_NATIVE_MLDSA65_keypair_internal(p,s,seed);}
int __real_PQCP_MLDSA_NATIVE_MLDSA65_signature_internal(uint8_t*,const uint8_t*,size_t,const uint8_t*,size_t,const uint8_t*,const uint8_t*,int);
int __wrap_PQCP_MLDSA_NATIVE_MLDSA65_signature_internal(uint8_t* sig,const uint8_t* m,size_t ml,const uint8_t* p,size_t pl,const uint8_t* r,const uint8_t* s,int mu){return failure?failure:__real_PQCP_MLDSA_NATIVE_MLDSA65_signature_internal(sig,m,ml,p,pl,r,s,mu);}
int __real_PQCP_MLDSA_NATIVE_MLDSA65_verify_internal(const uint8_t*,const uint8_t*,size_t,const uint8_t*,size_t,const uint8_t*,int);
int __wrap_PQCP_MLDSA_NATIVE_MLDSA65_verify_internal(const uint8_t* sig,const uint8_t* m,size_t ml,const uint8_t* p,size_t pl,const uint8_t* k,int mu){return failure?failure:__real_PQCP_MLDSA_NATIVE_MLDSA65_verify_internal(sig,m,ml,p,pl,k,mu);}
}
int main(){
    std::array<uint8_t,32> seed{};mca_secret_key_t* sk=nullptr;mca_public_key_t* pk=nullptr;
    for(int f:{-1,-2,-7}){failure=f;assert(mca_mldsa65_keypair_from_seed(seed.data(),32,0,&sk,&pk)==(f==-2?9007u:7003u));assert(!sk&&!pk);}
    failure=0;assert(mca_mldsa65_keypair_from_seed(seed.data(),32,0,&sk,&pk)==0);std::array<uint8_t,3309> sig{};
    assert(mca_mldsa65_sign(sk,nullptr,0,nullptr,0,sig.data(),sig.size())==0);
    for(int f:{-1,-2,-6,-9}){failure=f;
        assert(mca_mldsa65_verify(pk,nullptr,0,nullptr,0,sig.data(),sig.size())==(f==-2?9007u:f==-6?7007u:7009u));
        sig.fill(0x42);assert(mca_mldsa65_sign(sk,nullptr,0,nullptr,0,sig.data(),sig.size())==(f==-2?9007u:7008u));for(auto b:sig)assert(b==0x42);
    }
    mca_secret_key_destroy(sk);mca_public_key_destroy(pk);
}
