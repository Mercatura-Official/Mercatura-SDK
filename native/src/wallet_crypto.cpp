// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "wallet_crypto.hpp"
#include "random.hpp"
#include <argon2.h>
#include <sodium/core.h>
#include <sodium/randombytes.h>
#include <sodium/crypto_aead_xchacha20poly1305.h>
#include <sodium/utils.h>
#include <atomic>
#include <mutex>
#include <cstdlib>
using namespace mercatura::sdk;
namespace {
constexpr size_t CONTEXT=112,WRAPPED=124,SEALED=88;
constexpr uint32_t MEMORY=65536,PASSES=3,LANES=4;
std::once_flag initialized;
std::array<uint8_t,16> init_entropy{};
bool entropy_available=false;
const char* rng_name(){return "mercatura-sdk6-init-only";}
void rng_stir(){}
uint32_t rng_random(){std::abort();}
void rng_buf(void* output,size_t n){
    if(!entropy_available || n!=init_entropy.size())std::abort();
    std::memcpy(output,init_entropy.data(),n);memory_cleanse(init_entropy.data(),n);entropy_available=false;
}
randombytes_implementation rng={rng_name,rng_random,rng_stir,nullptr,rng_buf,nullptr};
void initialize(){
    std::call_once(initialized,[]{
        random_fill(init_entropy.data(),init_entropy.size());entropy_available=true;
        require(randombytes_set_implementation(&rng)==0,9009);
        int status=sodium_init();
        memory_cleanse(init_entropy.data(),init_entropy.size());
        bool consumed=!entropy_available;entropy_available=false;
        require(status>=0 && consumed,9009);
    });
}
uint32_t le32(const uint8_t* p){return uint32_t(p[0])|(uint32_t(p[1])<<8)|(uint32_t(p[2])<<16)|(uint32_t(p[3])<<24);}
void put32(uint8_t* p,uint32_t x){for(unsigned i=0;i<4;++i)p[i]=uint8_t(x>>(8*i));}
void valid_key(const mca_wallet_key* key){require(key && key->magic==MCA_WALLET_KEY_MAGIC);}
void context(const uint8_t* p,size_t n,bool data_key){
    range(p,n);require(p && n==CONTEXT);
    require(std::memcmp(p,"SDK6CTX1",8)==0 && le32(p+108)==1);
    require(data_key ? le32(p+104)==0 : le32(p+104)==1 || le32(p+104)==2);
}
void password(const uint8_t* p,size_t n){range(p,n);require(p && n>=1 && n<=1024);}
std::atomic<unsigned> active_kdfs{0};
struct KdfBudget {
    KdfBudget(){unsigned previous=active_kdfs.fetch_add(1);if(previous>=2){active_kdfs.fetch_sub(1);throw Failure{9008};}}
    ~KdfBudget(){active_kdfs.fetch_sub(1);}
};
struct Workspace {std::unique_ptr<SecureBytes> value;uint32_t flags{},error{};};
thread_local Workspace* workspace=nullptr;
int allocate(uint8_t** p,size_t n) noexcept {
    *p=nullptr;
    try {
        require(workspace && !workspace->value && n==size_t(MEMORY)*1024,9009);
        workspace->value=std::make_unique<SecureBytes>(n,workspace->flags);*p=workspace->value->data();return 0;
    } catch(const Failure& e){if(workspace)workspace->error=e.code;}
    catch(...){if(workspace)workspace->error=9007;}
    return -1;
}
void release(uint8_t* p,size_t) noexcept {
    if(!workspace || !workspace->value || p!=workspace->value->data())std::abort();
    workspace->value.reset();
}
void derive(const uint8_t* p,size_t n,const uint8_t* salt,SecureBytes& out){
    KdfBudget budget;SecureBytes copy(n,out.policy());std::memcpy(copy.data(),p,n);
    Workspace state;state.flags=out.policy();require(workspace==nullptr,9009);workspace=&state;
    argon2_context c{};c.out=out.data();c.outlen=32;c.pwd=copy.data();c.pwdlen=static_cast<uint32_t>(n);
    c.salt=const_cast<uint8_t*>(salt);c.saltlen=32;c.t_cost=PASSES;c.m_cost=MEMORY;c.lanes=LANES;c.threads=1;
    c.version=ARGON2_VERSION_13;c.allocate_cbk=allocate;c.free_cbk=release;c.flags=ARGON2_FLAG_CLEAR_PASSWORD;
    int result=argon2_ctx(&c,Argon2_id);workspace=nullptr;
    require(result==ARGON2_OK,state.error?state.error:7004);
}
template<size_t N> std::array<uint8_t,N+CONTEXT> aad(const std::array<uint8_t,N>& header,const uint8_t* ctx){
    std::array<uint8_t,N+CONTEXT> value{};std::memcpy(value.data(),header.data(),N);std::memcpy(value.data()+N,ctx,CONTEXT);return value;
}
void encrypt(uint8_t* out,const uint8_t* secret,const uint8_t* nonce,const uint8_t* key,const uint8_t* ad,size_t n){
    initialize();unsigned long long written=0;
    require(crypto_aead_xchacha20poly1305_ietf_encrypt(out,&written,secret,32,ad,n,nullptr,nonce,key)==0 && written==48,9009);
}
void decrypt(uint8_t* out,const uint8_t* cipher,const uint8_t* nonce,const uint8_t* key,const uint8_t* ad,size_t n){
    initialize();unsigned long long written=0;
    require(crypto_aead_xchacha20poly1305_ietf_decrypt(out,&written,nullptr,cipher,48,ad,n,nonce,key)==0 && written==32,6009);
}
}
extern "C" {
uint32_t mca_wallet_crypto_profile(uint32_t p,uint32_t* memory,uint32_t* passes,uint32_t* lanes) noexcept {
    return boundary([&]()->uint32_t {require(p==1 && memory && passes && lanes);disjoint(memory,4,passes,4);disjoint(memory,4,lanes,4);disjoint(passes,4,lanes,4);*memory=MEMORY;*passes=PASSES;*lanes=LANES;return 0;});
}
uint32_t mca_wallet_key_generate(uint32_t flags,mca_wallet_key_t** output) noexcept {
    return boundary([&]()->uint32_t {creation_slot(output);auto key=std::make_unique<mca_wallet_key>(flags);random_fill(key->bytes.data(),32);*output=key.release();return 0;});
}
uint32_t mca_wallet_key_memory_status(const mca_wallet_key_t* key,uint32_t* flags) noexcept {
    return boundary([&]()->uint32_t {valid_key(key);require(flags);*flags=key->bytes.status();return 0;});
}
void mca_wallet_key_destroy(mca_wallet_key_t* key) noexcept {if(key && key->magic==MCA_WALLET_KEY_MAGIC)delete key;}
uint32_t mca_wallet_key_wrap(const mca_wallet_key_t* key,const uint8_t* pwd,size_t length,const uint8_t* ctx,size_t ctxlen,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {
        valid_key(key);password(pwd,length);context(ctx,ctxlen,true);output_buffer(output,capacity,WRAPPED);
        disjoint(output,capacity,pwd,length);disjoint(output,capacity,ctx,ctxlen);disjoint(output,capacity,key->bytes.data(),32);
        std::array<uint8_t,WRAPPED> envelope{};std::memcpy(envelope.data(),"MCA6KEY1",8);put32(envelope.data()+8,1);put32(envelope.data()+12,1);put32(envelope.data()+72,48);
        random_fill(envelope.data()+16,56);SecureBytes derived(32,key->bytes.policy());derive(pwd,length,envelope.data()+16,derived);
        std::array<uint8_t,76> header{};std::memcpy(header.data(),envelope.data(),76);auto ad=aad(header,ctx);
        encrypt(envelope.data()+76,key->bytes.data(),envelope.data()+48,derived.data(),ad.data(),ad.size());
        std::memcpy(output,envelope.data(),WRAPPED);return 0;
    });
}
uint32_t mca_wallet_key_unwrap(const uint8_t* pwd,size_t length,const uint8_t* ctx,size_t ctxlen,const uint8_t* envelope,size_t n,uint32_t flags,mca_wallet_key_t** output) noexcept {
    return boundary([&]()->uint32_t {
        password(pwd,length);context(ctx,ctxlen,true);range(envelope,n);require(envelope && n==WRAPPED);creation_slot(output);
        disjoint(output,sizeof(*output),pwd,length);disjoint(output,sizeof(*output),ctx,ctxlen);disjoint(output,sizeof(*output),envelope,n);
        require(std::memcmp(envelope,"MCA6KEY1",8)==0 && le32(envelope+8)==1 && le32(envelope+12)==1 && le32(envelope+72)==48,6008);
        auto key=std::make_unique<mca_wallet_key>(flags);SecureBytes derived(32,flags);derive(pwd,length,envelope+16,derived);
        std::array<uint8_t,76> header{};std::memcpy(header.data(),envelope,76);auto ad=aad(header,ctx);
        decrypt(key->bytes.data(),envelope+76,envelope+48,derived.data(),ad.data(),ad.size());*output=key.release();return 0;
    });
}
uint32_t mca_wallet_key_seal_seed(const mca_wallet_key_t* key,const mca_master_seed_t* seed,const uint8_t* ctx,size_t ctxlen,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {
        valid_key(key);valid(seed);context(ctx,ctxlen,false);output_buffer(output,capacity,SEALED);
        disjoint(output,capacity,ctx,ctxlen);disjoint(output,capacity,key->bytes.data(),32);disjoint(output,capacity,seed->bytes.data(),32);
        std::array<uint8_t,SEALED> envelope{};std::memcpy(envelope.data(),"MCA6SED1",8);put32(envelope.data()+8,1);put32(envelope.data()+36,48);random_fill(envelope.data()+12,24);
        std::array<uint8_t,40> header{};std::memcpy(header.data(),envelope.data(),40);auto ad=aad(header,ctx);
        encrypt(envelope.data()+40,seed->bytes.data(),envelope.data()+12,key->bytes.data(),ad.data(),ad.size());std::memcpy(output,envelope.data(),SEALED);return 0;
    });
}
uint32_t mca_wallet_key_open_seed(const mca_wallet_key_t* key,const uint8_t* ctx,size_t ctxlen,const uint8_t* envelope,size_t n,uint32_t flags,mca_master_seed_t** output) noexcept {
    return boundary([&]()->uint32_t {
        valid_key(key);context(ctx,ctxlen,false);range(envelope,n);require(envelope && n==SEALED);creation_slot(output);
        disjoint(output,sizeof(*output),ctx,ctxlen);disjoint(output,sizeof(*output),envelope,n);disjoint(output,sizeof(*output),key->bytes.data(),32);
        require(std::memcmp(envelope,"MCA6SED1",8)==0 && le32(envelope+8)==1 && le32(envelope+36)==48,6008);
        auto seed=std::make_unique<mca_master_seed>(flags|key->bytes.policy());
        std::array<uint8_t,40> header{};std::memcpy(header.data(),envelope,40);auto ad=aad(header,ctx);
        decrypt(seed->bytes.data(),envelope+40,envelope+12,key->bytes.data(),ad.data(),ad.size());*output=seed.release();return 0;
    });
}
}

namespace {
void backup_context(const uint8_t* p,size_t n){range(p,n);require(p && n==112 && std::memcmp(p,"SDK6BAK1",8)==0);}
void chunk_disjoint(const mca_wallet_key_t* key,const uint8_t* ctx,size_t n,const uint8_t* input,size_t length,uint8_t* output,size_t capacity,size_t need){
    valid_key(key);backup_context(ctx,n);range(input,length);output_buffer(output,capacity,need);
    disjoint(output,capacity,input,length);disjoint(output,capacity,ctx,n);disjoint(output,capacity,key->bytes.data(),32);
}
}
extern "C" {
uint32_t mca_wallet_key_seal_chunk(const mca_wallet_key_t* key,const uint8_t* ctx,size_t ctxlen,const uint8_t* input,size_t length,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {
        require(length<=1048576);chunk_disjoint(key,ctx,ctxlen,input,length,output,capacity,length+56);initialize();
        SecureBytes envelope(length+56,key->bytes.policy());auto* p=envelope.data();std::memcpy(p,"MCA6BLB1",8);put32(p+8,1);random_fill(p+12,24);put32(p+36,static_cast<uint32_t>(length));
        std::array<uint8_t,40> header{};std::memcpy(header.data(),p,40);auto ad=aad(header,ctx);unsigned long long written=0;
        require(crypto_aead_xchacha20poly1305_ietf_encrypt(p+40,&written,input,length,ad.data(),ad.size(),nullptr,p+12,key->bytes.data())==0 && written==length+16,9009);
        std::memcpy(output,p,length+56);return 0;
    });
}
uint32_t mca_wallet_key_open_chunk(const mca_wallet_key_t* key,const uint8_t* ctx,size_t ctxlen,const uint8_t* envelope,size_t n,uint8_t* output,size_t capacity) noexcept {
    return boundary([&]()->uint32_t {
        require(n>=56 && n<=1048576+56);chunk_disjoint(key,ctx,ctxlen,envelope,n,output,capacity,n-56);initialize();
        require(std::memcmp(envelope,"MCA6BLB1",8)==0 && le32(envelope+8)==1 && le32(envelope+36)==n-56,6008);
        SecureBytes plaintext(n==56?1:n-56,key->bytes.policy());std::array<uint8_t,40> header{};std::memcpy(header.data(),envelope,40);auto ad=aad(header,ctx);unsigned long long written=0;
        require(crypto_aead_xchacha20poly1305_ietf_decrypt(plaintext.data(),&written,nullptr,envelope+40,n-40,ad.data(),ad.size(),envelope+12,key->bytes.data())==0 && written==n-56,6009);
        if(written){std::memcpy(output,plaintext.data(),static_cast<size_t>(written));}
        return 0;
    });
}
}
