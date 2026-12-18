// Copyright (c) 2026 The Mercatura Core developers. MIT license.
// Core v1.0.4 pqportable.cpp byte format; no independent cryptographic algorithm.
#include "memory.hpp"
#include <crypto/hmac_sha3_384.h>
#include <algorithm>
#include <span>
#include <string_view>
using namespace mercatura::sdk;
namespace {
uint32_t read32(const uint8_t* p){return uint32_t(p[0])|(uint32_t(p[1])<<8)|(uint32_t(p[2])<<16)|(uint32_t(p[3])<<24);}
void put32(uint8_t* p,uint32_t x){for(unsigned i=0;i<4;++i)p[i]=uint8_t(x>>(8*i));}
size_t record_size(uint32_t format){require(format==1 || format==2);return format==1?144:160;}
void mac(uint32_t format,const uint8_t* payload,uint8_t* output,uint32_t flags){
    size_t secret_offset=format==1?64:80,payload_size=format==1?96:112;
    std::string_view domain=format==1?"Mercatura/PQPortable/Seed/v1":"Mercatura/PQPortable/PrivateKey/v1";
    SecureBytes auth(48,flags);
    CHMAC_SHA3_384 first(payload+secret_offset,32);
    first.Write({reinterpret_cast<const uint8_t*>(domain.data()),domain.size()}).Write({payload+12,32}).Finalize({auth.data(),48});
    memory_cleanse(&first,sizeof(first));
    CHMAC_SHA3_384 second(auth.data(),48);second.Write({payload,payload_size}).Finalize({output,48});memory_cleanse(&second,sizeof(second));
}
void commitment(const mca_master_seed_t* seed,uint8_t* out){
    mca_secret_key_t* sk=nullptr;mca_public_key_t* pk=nullptr;
    uint32_t result=mca_master_seed_keypair(seed,seed->bytes.policy(),&sk,&pk);
    std::unique_ptr<mca_secret_key> secret(sk);std::unique_ptr<mca_public_key> pub(pk);
    require(result==0,result);result=mca_standard_key_commitment(pub.get(),out,32);require(result==0,result);
}
}
extern "C" {
uint32_t mca_portable_export(const mca_master_seed_t* seed,uint32_t format,const uint8_t* genesis,size_t genesis_length,const uint8_t* metadata,size_t metadata_length,uint8_t* output,size_t capacity,uint32_t consent) noexcept {
    return boundary([&]()->uint32_t {
        valid(seed);size_t n=record_size(format);require(consent==MCA_SECRET_EXPORT_CONSENT && genesis_length==32);range(genesis,genesis_length);require(genesis);
        range(metadata,metadata_length);require(metadata_length==(format==1?12:0));output_buffer(output,capacity,n);
        disjoint(output,capacity,genesis,32);disjoint(output,capacity,metadata,metadata_length);disjoint(output,capacity,seed->bytes.data(),32);
        SecureBytes record(n,seed->bytes.policy());auto* p=record.data();
        std::memcpy(p,format==1?"MCAPQSED":"MCAPQKEY",8);put32(p+8,1);std::memcpy(p+12,genesis,32);put32(p+44,1);
        if(format==1){put32(p+48,1);std::memcpy(p+52,metadata,12);std::memcpy(p+64,seed->bytes.data(),32);}
        else{commitment(seed,p+48);std::memcpy(p+80,seed->bytes.data(),32);}
        mac(format,p,p+n-48,seed->bytes.policy());std::memcpy(output,p,n);return 0;
    });
}
uint32_t mca_portable_import(uint32_t format,const uint8_t* genesis,size_t genesis_length,const uint8_t* record,size_t length,uint32_t flags,mca_master_seed_t** output,uint8_t* metadata,size_t metadata_capacity) noexcept {
    return boundary([&]()->uint32_t {
        size_t n=record_size(format);require(genesis_length==32 && length==n);range(genesis,32);require(genesis);range(record,n);creation_slot(output);output_buffer(metadata,metadata_capacity,12);
        disjoint(metadata,metadata_capacity,genesis,32);disjoint(metadata,metadata_capacity,record,n);disjoint(output,sizeof(*output),genesis,32);disjoint(output,sizeof(*output),record,n);disjoint(output,sizeof(*output),metadata,metadata_capacity);
        require(std::memcmp(record,format==1?"MCAPQSED":"MCAPQKEY",8)==0 && read32(record+8)==1 && read32(record+44)==1 && (format==2 || read32(record+48)==1),6008);
        require(std::memcmp(record+12,genesis,32)==0,6010);SecureBytes expected(48,flags);mac(format,record,expected.data(),flags);uint8_t difference=0;
        for(size_t i=0;i<48;++i){difference|=expected.data()[i]^record[n-48+i];}
        require(difference==0,6009);
        auto seed=std::make_unique<mca_master_seed>(flags);std::memcpy(seed->bytes.data(),record+(format==1?64:80),32);
        if(format==2){std::array<uint8_t,32> actual{};commitment(seed.get(),actual.data());require(std::memcmp(actual.data(),record+48,32)==0,6009);}
        std::array<uint8_t,12> decoded{};if(format==1)std::memcpy(decoded.data(),record+52,12);std::memcpy(metadata,decoded.data(),12);*output=seed.release();return 0;
    });
}
}
