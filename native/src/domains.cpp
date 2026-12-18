// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "memory.hpp"
#include <crypto/common.h>
#include <crypto/sha3.h>
#include <string_view>
using namespace mercatura::sdk;
namespace {
constexpr std::array<std::string_view,24> domains={
 "Mercatura/PQWalletMaster/v1","Mercatura/MLDSA65Key/v1","Mercatura/PQKeyCommitment/v1","Mercatura/PQAuth/v1",
 "Mercatura/PQGroupWalletMaster/v1","Mercatura/PQGroupMLDSA65Key/v1","Mercatura/PQGroupAddrNonce/v1","Mercatura/PQGroupKey/v1","Mercatura/PQGroupAuth/v1","Mercatura/PQGroupMonitoring/v1",
 "Mercatura/PQAuth/v1/Prevouts","Mercatura/PQAuth/v1/Amounts","Mercatura/PQAuth/v1/ScriptPubKeys","Mercatura/PQAuth/v1/Sequences","Mercatura/PQAuth/v1/Outputs","Mercatura/PQAuth/v1/Final",
 "Mercatura/PQGroupAuth/v1/Prevouts","Mercatura/PQGroupAuth/v1/Amounts","Mercatura/PQGroupAuth/v1/ScriptPubKeys","Mercatura/PQGroupAuth/v1/Sequences","Mercatura/PQGroupAuth/v1/Outputs","Mercatura/PQGroupAuth/v1/Tx","Mercatura/PQGroupAuth/v1/Manifest","Mercatura/PQGroupAuth/v1/Final"};
const uint8_t* bytes(std::string_view x){return reinterpret_cast<const uint8_t*>(x.data());}
void network(const uint8_t* genesis,size_t length){require(length==32);range(genesis,length);}
void derive(const mca_master_seed_t* master,const uint8_t* genesis,size_t length,uint32_t account,uint32_t branch,uint32_t index,bool group,bool nonce,uint32_t address,uint8_t* output){
    valid(master);network(genesis,length);require(branch<=(group?2u:1u));
    std::string_view tag=domains[group?(nonce?6:5):1],salt=domains[group?4:0];
    std::array<uint8_t,96> info{};size_t n=tag.size();std::memcpy(info.data(),bytes(tag),n);info[n++]=0;
    std::memcpy(info.data()+n,genesis,32);n+=32;WriteLE32(info.data()+n,account);n+=4;info[n++]=static_cast<uint8_t>(branch);
    WriteLE32(info.data()+n,index);n+=4;if(nonce){WriteLE32(info.data()+n,address);n+=4;}
    const auto status=mca_hkdf_sha3_384(master->bytes.data(),32,bytes(salt),salt.size(),info.data(),n,output,32,32);require(status==0,status);
}
void derive_pair(const mca_master_seed_t* master,const uint8_t* genesis,size_t length,uint32_t account,uint32_t purpose,uint32_t index,bool group,uint32_t flags,mca_secret_key_t** secret,mca_public_key_t** pub){
    valid(master);creation_slot(secret);creation_slot(pub);disjoint(secret,sizeof(*secret),pub,sizeof(*pub));
    disjoint(genesis,length,secret,sizeof(*secret));disjoint(genesis,length,pub,sizeof(*pub));
    SecureBytes seed(32,flags|master->bytes.policy());derive(master,genesis,length,account,purpose,index,group,false,0,seed.data());
    const auto status=mca_mldsa65_keypair_from_seed(seed.data(),32,flags,secret,pub);require(status==0,status);
}
}
extern "C" {
uint32_t mca_get_domain(uint32_t id,uint8_t* output,size_t capacity,size_t* written) noexcept {
    return boundary([&]()->uint32_t {require(id>=1 && id<=domains.size());require(written);range(written,sizeof(*written));
        auto tag=domains[id-1];output_buffer(output,capacity,tag.size());disjoint(output,capacity,written,sizeof(*written));
        std::memcpy(output,bytes(tag),tag.size());*written=tag.size();return 0;});
}
uint32_t mca_validate_protocol_context(uint32_t id,const uint8_t* context,size_t length) noexcept {
    return boundary([&]()->uint32_t {require(id==4 || id==9 || id==10);range(context,length);auto tag=domains[id-1];
        require(length==tag.size());require(std::memcmp(context,bytes(tag),length)==0);return 0;});
}
uint32_t mca_pqh384(const uint8_t* tag,size_t tag_length,const uint8_t* input,size_t length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {range(tag,tag_length);range(input,length);output_buffer(output,capacity,48);
        disjoint(tag,tag_length,output,capacity);disjoint(input,length,output,capacity);
        std::array<uint8_t,9> size{};size_t n;
        if(tag_length<253){size[0]=static_cast<uint8_t>(tag_length);n=1;}
        else if(tag_length<=UINT16_MAX){size[0]=253;WriteLE16(size.data()+1,static_cast<uint16_t>(tag_length));n=3;}
        else if(tag_length<=UINT32_MAX){size[0]=254;WriteLE32(size.data()+1,static_cast<uint32_t>(tag_length));n=5;}
        else{size[0]=255;WriteLE64(size.data()+1,tag_length);n=9;}
        SHA3_384 h;h.Write({size.data(),n}).Write({tag,tag_length}).Write({input,length}).Finalize({output,48});
        memory_cleanse(&h,sizeof(h));return 0;});
}
uint32_t mca_standard_keypair_derive(const mca_master_seed_t* master,const uint8_t* genesis,size_t length,uint32_t account,uint32_t branch,uint32_t index,uint32_t flags,mca_secret_key_t** secret,mca_public_key_t** pub) noexcept {
    return boundary([&]()->uint32_t {derive_pair(master,genesis,length,account,branch,index,false,flags,secret,pub);return 0;});
}
uint32_t mca_mercaweave_keypair_derive(const mca_master_seed_t* master,const uint8_t* genesis,size_t length,uint32_t account,uint32_t purpose,uint32_t group,uint32_t flags,mca_secret_key_t** secret,mca_public_key_t** pub) noexcept {
    return boundary([&]()->uint32_t {derive_pair(master,genesis,length,account,purpose,group,true,flags,secret,pub);return 0;});
}
uint32_t mca_mercaweave_address_nonce(const mca_master_seed_t* master,const uint8_t* genesis,size_t length,uint32_t account,uint32_t purpose,uint32_t group,uint32_t address,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {valid(master);output_buffer(output,capacity,32);disjoint(master->bytes.data(),32,output,capacity);disjoint(genesis,length,output,capacity);
        SecureBytes result(32,master->bytes.policy());derive(master,genesis,length,account,purpose,group,true,true,address,result.data());
        std::memcpy(output,result.data(),32);return 0;});
}
uint32_t mca_standard_key_commitment(const mca_public_key_t* key,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {valid(key);auto tag=domains[2];return mca_tagged_sha256(bytes(tag),tag.size(),key->bytes.data(),key->bytes.size(),output,capacity);});
}
uint32_t mca_mercaweave_key_commitment(const mca_public_key_t* key,const uint8_t* genesis,size_t length,const uint8_t* nonce,size_t nonce_length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {valid(key);network(genesis,length);require(nonce_length==32);range(nonce,nonce_length);output_buffer(output,capacity,32);
        disjoint(key->bytes.data(),key->bytes.size(),output,capacity);disjoint(genesis,length,output,capacity);disjoint(nonce,nonce_length,output,capacity);
        std::array<uint8_t,2016> payload{};std::memcpy(payload.data(),genesis,32);std::memcpy(payload.data()+32,key->bytes.data(),1952);std::memcpy(payload.data()+1984,nonce,32);
        auto tag=domains[7];return mca_tagged_sha256(bytes(tag),tag.size(),payload.data(),payload.size(),output,capacity);});
}
}
