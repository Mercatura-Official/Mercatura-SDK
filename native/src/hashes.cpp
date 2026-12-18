// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "memory.hpp"
#include <crypto/sha256.h>
#include <crypto/sha3.h>
#include <crypto/hmac_sha3_384.h>
#include <algorithm>
#include <span>
using namespace mercatura::sdk;
namespace {
void check(const uint8_t* input,size_t length,uint8_t* output,size_t capacity,size_t need){
    range(input,length);output_buffer(output,capacity,need);disjoint(input,length,output,capacity);
}
void sha256(const uint8_t* input,size_t length,uint8_t* output){
    CSHA256 h;if(length)h.Write(input,length);h.Finalize(output);memory_cleanse(&h,sizeof(h));
}
}
extern "C" {
uint32_t mca_sha256(const uint8_t* input,size_t length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {check(input,length,output,capacity,32);sha256(input,length,output);return 0;});
}
uint32_t mca_sha3_384(const uint8_t* input,size_t length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {check(input,length,output,capacity,48);SHA3_384 h;
        h.Write({input,length}).Finalize({output,48});memory_cleanse(&h,sizeof(h));return 0;});
}
uint32_t mca_double_sha256(const uint8_t* input,size_t length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {check(input,length,output,capacity,32);SecureBytes first(32);
        sha256(input,length,first.data());sha256(first.data(),32,output);return 0;});
}
uint32_t mca_tagged_sha256(const uint8_t* tag,size_t tag_length,const uint8_t* input,size_t length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {check(input,length,output,capacity,32);range(tag,tag_length);disjoint(tag,tag_length,output,capacity);
        SecureBytes t(32);sha256(tag,tag_length,t.data());CSHA256 h;
        h.Write(t.data(),32).Write(t.data(),32);if(length)h.Write(input,length);h.Finalize(output);memory_cleanse(&h,sizeof(h));return 0;});
}
uint32_t mca_hmac_sha3_384(const uint8_t* key,size_t key_length,const uint8_t* input,size_t length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {check(input,length,output,capacity,48);range(key,key_length);disjoint(key,key_length,output,capacity);
        CHMAC_SHA3_384(key,key_length).Write({input,length}).Finalize({output,48});return 0;});
}
uint32_t mca_hkdf_sha3_384(const uint8_t* ikm,size_t ikm_length,const uint8_t* salt,size_t salt_length,const uint8_t* info,size_t info_length,uint8_t* output,size_t output_length,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {require(output_length<=MCA_HKDF_MAX_BYTES);
        check(ikm,ikm_length,output,capacity,output_length);range(salt,salt_length);range(info,info_length);
        disjoint(salt,salt_length,output,capacity);disjoint(info,info_length,output,capacity);
        SecureBytes temporary(96);auto* prk=temporary.data();auto* t=prk+48;
        CHMAC_SHA3_384(salt,salt_length).Write({ikm,ikm_length}).Finalize({prk,48});
        size_t done=0,previous=0;uint16_t counter=1;
        while(done<output_length){
            const auto c=static_cast<uint8_t>(counter++);
            CHMAC_SHA3_384(prk,48).Write({t,previous}).Write({info,info_length}).Write({&c,1}).Finalize({t,48});
            size_t take=std::min<size_t>(48,output_length-done);std::memcpy(output+done,t,take);done+=take;previous=48;
        }return 0;});
}
}
