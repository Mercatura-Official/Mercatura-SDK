// SDK6 candidate adapter qualification. Disposable synthetic material only. MIT.
#include <mercatura/mercatura.h>
#include <argon2.h>
#include <sodium/core.h>
#include <sodium/randombytes.h>
#include <sodium/crypto_aead_xchacha20poly1305.h>
#include <sodium/utils.h>
#include <array>
#include <algorithm>
#include <cassert>
#include <cerrno>
#include <cstring>
#include <thread>
#include <vector>
#include <barrier>
#include <atomic>
#include <sys/types.h>
#include <sys/mman.h>
static std::atomic<bool> fail_random{false},fail_map{false},fail_lock{false};
static std::atomic<unsigned> wiped{0},bad_wipe{0},random_calls{0};
static std::atomic<bool> fail_second_random{false};
extern "C" ssize_t __real_getrandom(void*,size_t,unsigned);
extern "C" ssize_t __wrap_getrandom(void* p,size_t n,unsigned f){if(fail_random || (fail_second_random && ++random_calls==2)){errno=EIO;return -1;}return __real_getrandom(p,n,f);}
extern "C" void* __real_mmap(void*,size_t,int,int,int,off_t);
extern "C" void* __wrap_mmap(void* p,size_t n,int prot,int flags,int fd,off_t offset){if(fail_map){errno=ENOMEM;return MAP_FAILED;}return __real_mmap(p,n,prot,flags,fd,offset);}
extern "C" int __real_mlock(const void*,size_t);
extern "C" int __wrap_mlock(const void* p,size_t n){if(fail_lock){errno=EAGAIN;return -1;}return __real_mlock(p,n);}
extern "C" int __real_munmap(void*,size_t);
extern "C" int __wrap_munmap(void* p,size_t n){if(n==32 || n==65536U*1024U){++wiped;for(size_t i=0;i<n;++i)if(static_cast<uint8_t*>(p)[i]){++bad_wipe;break;}}return __real_munmap(p,n);}
int main(){
    uint32_t m=0,t=0,p=0;assert(mca_wallet_crypto_profile(1,&m,&t,&p)==0 && m==65536 && t==3 && p==4);
    assert(mca_wallet_crypto_profile(2,&m,&t,&p)==4001);assert(mca_wallet_crypto_profile(1,&m,&m,&p)==4001);
    std::array<uint8_t,112> ctx{};std::memcpy(ctx.data(),"SDK6CTX1",8);ctx[108]=1;ctx[8]=42;
    std::array<uint8_t,124> wrapped{};std::array<uint8_t,88> sealed{};std::array<uint8_t,32> original{},restored{},derived{},dek{};original.fill(42);
    const uint8_t pwd[]={'t','e','s','t','-','o','n','l','y'};
    mca_wallet_key_t* key=nullptr;fail_random=true;assert(mca_wallet_key_generate(0,&key)==7002 && key==nullptr);fail_random=false;
    assert(mca_wallet_key_generate(0,&key)==0);
    // A seed operation initializes sodium, so entropy failures must be recoverable.
    mca_master_seed_t* seed=nullptr;assert(mca_master_seed_import(original.data(),32,0,&seed)==0);ctx[104]=1;
    fail_random=true;sealed.fill(0x55);assert(mca_wallet_key_seal_seed(key,seed,ctx.data(),112,sealed.data(),88)==7002);assert(sealed[0]==0x55);fail_random=false;
    fail_second_random=true;random_calls=0;assert(mca_wallet_key_seal_seed(key,seed,ctx.data(),112,sealed.data(),88)==7002 && sealed[0]==0x55);fail_second_random=false;
    assert(mca_wallet_key_seal_seed(key,seed,ctx.data(),112,sealed.data(),88)==0);
    mca_master_seed_t* reopened=nullptr;
    assert(mca_wallet_key_open_seed(key,ctx.data(),112,sealed.data(),88,0,&reopened)==0);
    assert(mca_master_seed_export(reopened,restored.data(),32,1)==0 && restored==original);mca_master_seed_destroy(reopened);reopened=nullptr;
    for(size_t i=0;i<sealed.size();++i){sealed[i]^=1;assert(mca_wallet_key_open_seed(key,ctx.data(),112,sealed.data(),88,0,&reopened)!=0 && reopened==nullptr);sealed[i]^=1;}
    for(size_t i: {size_t(8),size_t(24),size_t(56),size_t(88),size_t(104)}){ctx[i]^=1;assert(mca_wallet_key_open_seed(key,ctx.data(),112,sealed.data(),88,0,&reopened)!=0 && reopened==nullptr);ctx[i]^=1;}
    ctx[104]=0;
    fail_random=true;wrapped.fill(0x55);assert(mca_wallet_key_wrap(key,pwd,sizeof pwd,ctx.data(),112,wrapped.data(),124)==7002 && wrapped[0]==0x55);fail_random=false;
    assert(mca_wallet_key_wrap(key,pwd,sizeof pwd,ctx.data(),112,wrapped.data(),124)==0);
    assert(argon2id_hash_raw(3,65536,4,pwd,sizeof pwd,wrapped.data()+16,32,derived.data(),32)==ARGON2_OK);
    std::array<uint8_t,188> ad{};std::memcpy(ad.data(),wrapped.data(),76);std::memcpy(ad.data()+76,ctx.data(),112);unsigned long long n=0;
    assert(crypto_aead_xchacha20poly1305_ietf_decrypt(dek.data(),&n,nullptr,wrapped.data()+76,48,ad.data(),ad.size(),wrapped.data()+48,derived.data())==0 && n==32);
    // Independently decrypt the actual sealed seed with the independently unwrapped key.
    ctx[104]=1;std::array<uint8_t,152> sad{};std::memcpy(sad.data(),sealed.data(),40);std::memcpy(sad.data()+40,ctx.data(),112);
    assert(crypto_aead_xchacha20poly1305_ietf_decrypt(restored.data(),&n,nullptr,sealed.data()+40,48,sad.data(),sad.size(),sealed.data()+12,dek.data())==0 && restored==original);ctx[104]=0;
    mca_wallet_key_t* second=nullptr;
    assert(mca_wallet_key_unwrap(pwd,sizeof pwd,ctx.data(),112,wrapped.data(),124,0,&second)==0);mca_wallet_key_destroy(second);second=nullptr;
    uint8_t wrong=1;assert(mca_wallet_key_unwrap(&wrong,1,ctx.data(),112,wrapped.data(),124,0,&second)==6009 && !second);
    wrapped[47]^=1;assert(mca_wallet_key_unwrap(pwd,sizeof pwd,ctx.data(),112,wrapped.data(),124,0,&second)==6009 && !second);wrapped[47]^=1;
    wrapped[12]=2;assert(mca_wallet_key_unwrap(pwd,sizeof pwd,ctx.data(),112,wrapped.data(),124,0,&second)==6008 && !second);wrapped[12]=1;
    fail_map=true;assert(mca_wallet_key_unwrap(pwd,sizeof pwd,ctx.data(),112,wrapped.data(),124,0,&second)==9007 && !second);fail_map=false;
    fail_lock=true;assert(mca_wallet_key_unwrap(pwd,sizeof pwd,ctx.data(),112,wrapped.data(),124,MCA_REQUIRE_LOCK,&second)==9008 && !second);fail_lock=false;
    std::barrier start(8);std::atomic<unsigned> okay{0},busy{0};std::vector<std::thread> threads;
    for(int i=0;i<8;++i)threads.emplace_back([&]{start.arrive_and_wait();mca_wallet_key_t* local=nullptr;auto result=mca_wallet_key_unwrap(pwd,sizeof pwd,ctx.data(),112,wrapped.data(),124,0,&local);if(result==0)++okay;else if(result==9008)++busy;else assert(false);mca_wallet_key_destroy(local);});
    for(auto& thread:threads){thread.join();}
    assert(okay>=1 && busy>=1 && okay+busy==8);
    assert(mca_wallet_key_unwrap(pwd,0,ctx.data(),112,wrapped.data(),124,0,&second)==4001);
    assert(mca_wallet_key_wrap(key,pwd,sizeof pwd,ctx.data(),112,wrapped.data(),123)==4001);
    // Same qualified AEAD, fresh OS randomness; failed authentication exposes no bytes.
    std::array<uint8_t,112> backup_ctx{};std::memcpy(backup_ctx.data(),"SDK6BAK1",8);
    std::array<uint8_t,88> chunk{};std::array<uint8_t,32> chunk_plain{};
    assert(mca_wallet_key_seal_chunk(key,backup_ctx.data(),112,original.data(),32,chunk.data(),88)==0);
    assert(mca_wallet_key_open_chunk(key,backup_ctx.data(),112,chunk.data(),88,chunk_plain.data(),32)==0 && chunk_plain==original);
    for(size_t i=0;i<chunk.size();++i){chunk[i]^=1;chunk_plain.fill(0x55);assert(mca_wallet_key_open_chunk(key,backup_ctx.data(),112,chunk.data(),88,chunk_plain.data(),32)!=0 && chunk_plain[0]==0x55);chunk[i]^=1;}
    fail_random=true;chunk.fill(0x55);assert(mca_wallet_key_seal_chunk(key,backup_ctx.data(),112,original.data(),32,chunk.data(),88)==7002 && chunk[0]==0x55);fail_random=false;
    mca_master_seed_destroy(seed);mca_wallet_key_destroy(key);assert(wiped>10 && bad_wipe==0);
    sodium_memzero(dek.data(),32);sodium_memzero(derived.data(),32);sodium_memzero(original.data(),32);sodium_memzero(restored.data(),32);
}
