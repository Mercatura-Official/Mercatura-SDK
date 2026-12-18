// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "memory.hpp"
#include "random.hpp"
extern "C" {
#include <mldsa_native.h>
}
using namespace mercatura::sdk;
namespace {
void outputs(mca_secret_key_t** secret,mca_public_key_t** pub) {
    creation_slot(secret);creation_slot(pub);disjoint(secret,sizeof(*secret),pub,sizeof(*pub));
}
void keypair(const uint8_t* seed,uint32_t flags,mca_secret_key_t** secret,mca_public_key_t** pub) {
    auto sk=std::make_unique<mca_secret_key>(flags);auto pk=std::make_unique<mca_public_key>();
    const int result=PQCP_MLDSA_NATIVE_MLDSA65_keypair_internal(pk->bytes.data(),sk->bytes.data(),seed);
    require(result==0,result==MLD_ERR_OUT_OF_MEMORY?9007:7003);
    sk->public_bytes=pk->bytes;*secret=sk.release();*pub=pk.release();
}
std::array<uint8_t,257> prefix(const uint8_t* context,size_t length) {
    require(length<=255);range(context,length);std::array<uint8_t,257> p{};p[1]=static_cast<uint8_t>(length);
    if(length)std::memcpy(p.data()+2,context,length);
    return p;
}
}
extern "C" {
uint32_t mca_mldsa65_keypair_from_seed(const uint8_t* seed,size_t length,uint32_t flags,mca_secret_key_t** secret,mca_public_key_t** pub) noexcept {
    return boundary([&]()->uint32_t {require(length==32);range(seed,length);outputs(secret,pub);
        disjoint(seed,length,secret,sizeof(*secret));disjoint(seed,length,pub,sizeof(*pub));
        keypair(seed,flags,secret,pub);return 0;});
}
uint32_t mca_master_seed_keypair(const mca_master_seed_t* seed,uint32_t flags,mca_secret_key_t** secret,mca_public_key_t** pub) noexcept {
    return boundary([&]()->uint32_t {valid(seed);return mca_mldsa65_keypair_from_seed(seed->bytes.data(),32,flags|seed->bytes.policy(),secret,pub);});
}
uint32_t mca_mldsa65_keypair_generate(uint32_t flags,mca_secret_key_t** secret,mca_public_key_t** pub) noexcept {
    return boundary([&]()->uint32_t {outputs(secret,pub);SecureBytes seed(32,flags);random_fill(seed.data(),32);
        keypair(seed.data(),flags,secret,pub);return 0;});
}
uint32_t mca_mldsa65_sign(const mca_secret_key_t* key,const uint8_t* message,size_t length,const uint8_t* context,size_t context_length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {valid(key);range(message,length);auto p=prefix(context,context_length);
        output_buffer(output,capacity,3309);disjoint(message,length,output,capacity);disjoint(context,context_length,output,capacity);
        disjoint(key->bytes.data(),4032,output,capacity);
        SecureBytes rnd(32,key->bytes.policy());random_fill(rnd.data(),32);std::array<uint8_t,3309> signature{};
        const int result=PQCP_MLDSA_NATIVE_MLDSA65_signature_internal(signature.data(),message,length,p.data(),context_length+2,rnd.data(),key->bytes.data(),0);
        require(result==0,result==MLD_ERR_OUT_OF_MEMORY?9007:7008);
        std::memcpy(output,signature.data(),signature.size());return 0;});
}
uint32_t mca_mldsa65_verify(const mca_public_key_t* key,const uint8_t* message,size_t length,const uint8_t* context,size_t context_length,const uint8_t* signature,size_t signature_length) noexcept {
    return boundary([&]()->uint32_t {valid(key);range(message,length);auto p=prefix(context,context_length);
        require(signature_length==3309);range(signature,signature_length);
        const int result=PQCP_MLDSA_NATIVE_MLDSA65_verify_internal(signature,message,length,p.data(),context_length+2,key->bytes.data(),0);
        if(result==MLD_ERR_INVALID_SIGNATURE)return MCA_INVALID_SIGNATURE;
        require(result==0,result==MLD_ERR_OUT_OF_MEMORY?9007:7009);return 0;});
}
}
