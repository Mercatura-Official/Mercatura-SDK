// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "memory.hpp"
using namespace mercatura::sdk;
extern "C" {
uint32_t mca_master_seed_import(const uint8_t* seed,size_t length,uint32_t flags,mca_master_seed_t** output) noexcept {
    return boundary([&]()->uint32_t {
        require(length==32);range(seed,length);require(seed);
        disjoint(seed,length,output,sizeof(*output));creation_slot(output);
        auto value=std::make_unique<mca_master_seed>(flags);
        std::memcpy(value->bytes.data(),seed,length);*output=value.release();return 0;
    });
}
uint32_t mca_master_seed_export(const mca_master_seed_t* seed,uint8_t* output,size_t capacity,uint32_t consent) noexcept {
    return boundary([&]()->uint32_t {
        valid(seed);require(consent==MCA_SECRET_EXPORT_CONSENT);output_buffer(output,capacity,32);
        disjoint(seed->bytes.data(),32,output,capacity);
        std::memcpy(output,seed->bytes.data(),32);return 0;
    });
}
uint32_t mca_master_seed_memory_status(const mca_master_seed_t* seed,uint32_t* flags) noexcept {
    return boundary([&]()->uint32_t {valid(seed);require(flags);*flags=seed->bytes.status();return 0;});
}
void mca_master_seed_destroy(mca_master_seed_t* seed) noexcept { if(seed && seed->magic==MASTER_MAGIC)delete seed; }
uint32_t mca_public_key_import(const uint8_t* data,size_t length,mca_public_key_t** output) noexcept {
    return boundary([&]()->uint32_t {
        require(length==1952);range(data,length);require(data);
        disjoint(data,length,output,sizeof(*output));creation_slot(output);
        auto value=std::make_unique<mca_public_key>();std::memcpy(value->bytes.data(),data,length);
        *output=value.release();return 0;
    });
}
uint32_t mca_public_key_export(const mca_public_key_t* key,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {valid(key);output_buffer(output,capacity,1952);
        disjoint(key->bytes.data(),1952,output,capacity);std::memcpy(output,key->bytes.data(),1952);return 0;});
}
void mca_public_key_destroy(mca_public_key_t* key) noexcept {if(key && key->magic==PUBLIC_MAGIC)delete key;}
uint32_t mca_secret_key_public_key(const mca_secret_key_t* key,mca_public_key_t** output) noexcept {
    return boundary([&]()->uint32_t {valid(key);creation_slot(output);
        auto value=std::make_unique<mca_public_key>();value->bytes=key->public_bytes;*output=value.release();return 0;});
}
uint32_t mca_secret_key_export(const mca_secret_key_t* key,uint8_t* output,size_t capacity,uint32_t consent) noexcept {
    return boundary([&]()->uint32_t {valid(key);require(consent==MCA_SECRET_EXPORT_CONSENT);
        output_buffer(output,capacity,4032);disjoint(key->bytes.data(),4032,output,capacity);
        std::memcpy(output,key->bytes.data(),4032);return 0;});
}
uint32_t mca_secret_key_memory_status(const mca_secret_key_t* key,uint32_t* flags) noexcept {
    return boundary([&]()->uint32_t {valid(key);require(flags);*flags=key->bytes.status();return 0;});
}
void mca_secret_key_destroy(mca_secret_key_t* key) noexcept {if(key && key->magic==SECRET_MAGIC)delete key;}
}
